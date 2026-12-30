package p25

import (
	base "github.com/rin2yh/go-react-wasm2go/internal/enginedev/base"
	_ "github.com/rin2yh/go-react-wasm2go/internal/enginedev/p24"
	"unsafe"
)

func Fn17(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn580(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var e5, b, e6, e7, e8, e9, bm, fa, bn, fb, p, fc, fd, fe, ff, fg int32
	var fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, bo, bp, bq, fs, ay int32
	var ft, fu, fv, fw, fx, fy, br, fz, fA, q, fB, fC, fD, fE, fF, fG int32
	var fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, bs, bt, fR, fS, az, fT int32
	var fU, r, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8 int32
	var f9, ga, gb, gc, gd, ge, gf, bu, gg, gh, gi, aA, aB, aC, gj, gk int32
	var gl, aD, af, gm, gn, gp, gq, gr, bv, N, bw, aE, gs, gt, gu, gv int32
	var gw, gx, gy, gz, gA, aF, gB, gC, gD, aG, gE, gF, gG, s, gH, gI int32
	var gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY int32
	var gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, bx, g9, ha, by, hb, hc int32
	var hd, he, aH, bz, k, ac, bA, ag, hf, hg, hh, hi, hj, hk, ah, hl int32
	var hm, hn, ho, hp, hq, hr, bB, aI, aJ, ai, hs, bC, t, u, aK, aL int32
	var ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, v, hE, hF, hG, hH int32
	var hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, w, hW int32
	var hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic int32
	var x, id, ie, ig, ih, ii, ij, ik, il, im, in, io, ip, iq, ir, is int32
	var it, aM, iu, iv, iw, ix, iy, f, bD, bE, iz, aN, iA, bF, bG, y int32
	var iB, iC, iD, iE, iF, iG, iH, iI, iJ, iK, iL, iM, iN, iO, iP, iQ int32
	var bH, O, bI, aO, iR, iS, iT, iU, iV, iW, iX, iY, aj, iZ, i0, i1 int32
	var i2, bJ, i3, i4, i5, aP, i6, z, i7, i8, i9, ja, jb, jc, jd, je int32
	var jf, jg, jh, ji, jj, jk, jl, jm, jn, jo, aQ, jp, jq, jr, js, bK int32
	var jt, aR, ju, jv, jw, A, jx, jy, jz, jA, jB, jC, jD, jE, jF, jG int32
	var jH, jI, jJ, jK, jL, jM, jN, jO, jP, jQ, jR, jS, jT, jU, jV, jW int32
	var jX, jY, jZ, j0, aS, j1, j2, j3, j4, j5, j6, j7, bL, P, j8, j9 int32
	var ka, kb, kc, kd, ke, bM, bN, Q, bO, aT, kf, kg, kh, ki, kj, kk int32
	var kl, km, bP, bQ, kn, ko, bR, kp, bS, kq, kr, B, ks, kt, ku, kv int32
	var kw, kx, ky, kz, kA, kB, kC, kD, kE, kF, kG, kH, kI, bT, kJ, bU int32
	var kK, kL, C, kM, kN, kO, kP, kQ, kR, kS, kT, kU, kV, kW, kX, kY int32
	var kZ, k0, k1, k2, k3, k4, k5, k6, k7, k8, bV, k9, la, aU, lb, lc int32
	var ld, le, lf, bW, lg, lh, ak, li, lj, lk, ll, lm, bX, R, bY, aV int32
	var ln, lo, lp, lq, lr, ls, lt, D, lu, lv, lw, lx, ly, lz, lA, lB int32
	var lC, lD, lE, lF, lG, lH, lI, lJ, lK, lL, bZ, lM, lN, aW, lO, E int32
	var lP, lQ, lR, lS, lT, lU, lV, lW, lX, lY, lZ, l7, l8, l9, ma, mb int32
	var mc, md, me, mf, mg, mh, mi, F, mj, mk, ml, mm, mn, mo, mp, mq int32
	var mr, ms, mt, mu, mv, mw, mx, my, mz, G, mA, mB, mC, mD, mE, mF int32
	var mG, mH, mI, mJ, mK, mL, mM, mN, mO, mP, mQ, mR, aX, aY, aZ int32
	var c, H, b0, mS, mT, mU, mV, mW, I, a0, mX, mY, mZ, m0, m1, m2 int64
	var m3, m4, m5, m6, m7, m8, m9, na, nb, nc, b1, b2, nd, ne, b3, nf int64
	var ng, nh, ni, nj, nk, b4, nl, b5, b6, nm, nn, no, np, nq, nr, b7 int64
	var b8, ns, nt, nu, nv, nw, b9, ca, nx, ny, J, nz, nA, nB, nC, nD int64
	var nE, nF, nG, nH, nI, nJ, nK, nL, nM, nN, nO, nP, nQ, nR, nS, nT int64
	var nU, cb, cc, al, cd, nV, nW, am, ce, nX, nY, nZ, n0, n1, n2, n3 int64
	var n4, n5, n6, S, n7, n8, n9, oa, ob, oc, od, oe, of, og, oh, oi int64
	var oj, ok, ol, om, on, oo, cf, cg, op, ch, oq, or, os, ot, ou, a1 int64
	var ci, cj, ov, ow, ck, ox, cl, oy, oz, cm, oA, oB, cn, oC, oD, co int64
	var oE, oF, oG, oH, cp, oI, oJ, cq, oK, oL, cr, oM, oN, cs, ct, oO int64
	var oP, oQ, oR, oS, oT, oU, oV, oW, oX, a2, oY, oZ, o0, o1, o2, o3 int64
	var o4, cu, o5, o6, o7, o8, cv, cw, cx, cy, o9, pa, cz, cA, cB, pb int64
	var pc, pd, cC, cD, pe, pf, pg, ph, pi, pj, pk, pl, pm, pn, po, pp int64
	var cE, cF, cG, cH, pq, pr, cI, ps, pt, cJ, pu, pv, pw, px, cK, py int64
	var pz, pA, pB, cL, cM, pC, pD, pE, pF, pG, pH, g, T, cN, cO, pI int64
	var pJ, pK, pL, pM, pN, cP, pO, pP, pQ, pR, cQ, cR, cS, cT, e, pS int64
	var pT, pU, pV, pW, a3, pX, pY, pZ, p0, p1, p2, ad, cU, p3, p4, p5 int64
	var p6, p7, U, p8, p9, qa, qb, qc, qd, qe, qf, qg, qh, qi, qj, qk int64
	var ql, qm, qn, cV, cW, qo, cX, qp, qq, qr, qs, qt, cY, qu, qv, cZ int64
	var qw, qx, qy, qz, qA, qB, c0, qC, qD, qE, qF, qG, qH, qI, qJ, c1 int64
	var qK, c2, c3, qL, qM, c4, qN, qO, qP, c5, c6, qQ, qR, qS, qT, c7 int64
	var c8, qU, qV, qW, qX, qY, qZ, c9, da, q0, q1, q2, q3, q4, q5, db int64
	var dc, q6, q7, dd, q8, de, df, q9, ra, rb, rc, rd, re, dg, dh, rf int64
	var rg, di, rh, dj, ri, rj, rk, rl, rm, a4, rn, ro, rp, rq, rr, rs int64
	var rt, ru, rv, a5, l, rw, rx, dk, ry, dl, dm, rz, rA, rB, rC, rD int64
	var rE, dn, do, rF, rG, dp, rH, rI, rJ, rK, rL, rM, rN, an, rO, rP int64
	var rQ, dq, rR, rS, rT, dr, ds, rU, rV, rW, rX, rY, rZ, r0, r1, dt int64
	var du, r2, r3, dv, r4, r5, r6, a6, a7, a8, a9, dw, dx, r7, r8, r9 int64
	var sa, sb, sc, dy, dz, sd, se, sf, sg, sh, si, sj, sk, sl, sm, dA int64
	var dB, sn, so, sp, sq, sr, ss, dC, st, dD, dE, su, sv, sw, sx, sy int64
	var sz, dF, dG, sA, sB, sC, sD, sE, sF, sG, sH, dH, sI, sJ, dI, dJ int64
	var dK, dL, dM, ba, V, bb, ao, ap, dN, sK, sL, sM, sN, sO, sP, dO int64
	var sQ, sR, sS, sT, sU, sV, sW, sX, sY, sZ, s0, s1, dP, s2, W, s3 int64
	var s4, s5, s6, s7, s8, s9, ta, tb, tc, td, te, tf, tg, th, ti, tj int64
	var tk, dQ, dR, tl, dS, tm, tn, to, tp, tq, tr, ts, bc, tt, dT, tu int64
	var tv, tw, tx, ty, tz, K, tA, tB, tC, tD, bd, tE, tF, tG, tH, tI int64
	var tJ, tK, tL, tM, tN, tO, tP, tQ, be, tR, dU, dV, dW, tS, tT, L int64
	var tU, tV, tW, tX, bf, tY, tZ, t0, t1, t2, t3, t4, t5, t6, t7, t8 int64
	var t9, ua, ub, aq, dX, dY, dZ, d0, uc, ud, d1, d2, ue, bg, uf, ug int64
	var uh, ui, d3, uj, uk, ul, um, un, d4, uo, up, uq, ur, us, bh, ut int64
	var uu, uv, uw, ux, d5, uy, d6, d7, uz, uA, uB, uC, uD, uE, d8, d9 int64
	var uF, uG, bi, uH, uI, uJ, uK, uL, uM, uN, uO, uP, uQ, uR, uS, uT int64
	var uU, uV, uW, uX, ea, eb, uY, uZ, ec, u0, u1, u2, u3, u4, ed, u5 int64
	var u6, u7, u8, u9, va, vb, vc, vd, ve, X, vf, vg, vh, vi, vj, vk int64
	var vl, vm, vn, vo, vp, vq, vr, vs, vt, vu, vv, vw, ee, ef, vx, eg int64
	var vy, vz, vA, vB, vC, eh, vD, ae, ei, vE, vF, vG, vH, vI, vJ, vK int64
	var vL, vM, vN, vO, vP, vQ, vR, vS, ej, vT, ek, el, vU, vV, vW, vX int64
	var vY, vZ, em, en, v0, v1, eo, ep, v2, v3, eq, er, v4, v5, v6, v7 int64
	var v8, v9, wa, wb, wc, wd, we, wf, wg, es, et, wh, wi, eu, wj, wk int64
	var wl, wm, wn, wo, wp, wq, wr, ws, wt, ar, wu, wv, ww, wx, wy, wz int64
	var wA, as, wB, wC, wD, wE, wF, wG, wH, wI, wJ, wK, wL, wM, wN, wO int64
	var wP int64
	var h, wQ, wR, wS, ev, wT, ew, ex, wU, wV, wW, wX, wY, ey, ez, Y float64
	var wZ, w0, w1, eA, w2, w3, w4, w5, w6, w7, w8, eB, w9, xa, eC, xb float64
	var eD, eE, xc, xd, xe, i, j, xf, eF, eG, d, eH, eI, xg, xh, eJ float64
	var xi, xj, xk, xl, xm, xn, xo, eK, xp, xq, xr, xs, xt, bj, n, o float64
	var xu, xv, at, xw, xx, xy, xz, xA, xB, xC, xD, eL, Z, bk, au, av float64
	var eM, eN, xE, xF, xG, eO, eP, eQ, xH, xI, xJ, xK, bl, eR, xL, xM float64
	var eS, eT, eU, eV, eW, eX, eY, xN, xO, eZ, e0, xP, xQ, xR, xS, e1 float64
	var xT, aa, xU, xV, xW, ab, e2, e3, xX, xY, xZ, x0, x1, x2, e4, aw float64
	var x3, ax, x4, x5 float64
	_, _, _, _, _, _ = gm, hh, ho, hD, j7, li
	e5 = m.G0
	b = e5 - 6992
	m.G0 = b
	if 33030144 <= uint32(b+4912) {
		goto S
	}
	e6 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(e6-(b+4912)) < 131073 {
		goto S
	}
	Fn1427(m, b+4912)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
S:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = c
	e8 = 0
	e9 = *(*int32)(unsafe.Add(a, _consts[45]))
	bm = Fn3674(m, e8, 6)
	a = m.M
	fa = *(*int32)(unsafe.Add(a, _consts[46]))
	bn = bm + fa
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(bn))) = e9 + 329
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = base.F64_convert_i32_u(bm)
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = H
	b0 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = H
	mS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = mS
	mT = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = mT
	mU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = mU
	mV = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = mV
	mW = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = mW
	Fn565(m, b+4896, b+3872, l2, b+3856, b+3840, b+3824, b+3808)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	I = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	a0 = I & -129
	if a0 != 67 {
		goto aW
	}
	p = base.I32_trunc_sat_f64_u(h)
	fc = *(*int32)(unsafe.Add(a, _consts[55]))
	if fc != p {
		goto aX
	}
	fd = 0
	*(*int32)(unsafe.Add(a, _consts[56])) = fd
aX:
	fe = *(*int32)(unsafe.Add(a, _consts[57]))
	if fe != p {
		goto aY
	}
	ff = 0
	*(*int32)(unsafe.Add(a, _consts[58])) = ff
aY:
	fg = *(*int32)(unsafe.Add(a, _consts[59]))
	if fg != p {
		goto aZ
	}
	fh = 0
	*(*int32)(unsafe.Add(a, _consts[60])) = fh
aZ:
	fi = *(*int32)(unsafe.Add(a, _consts[61]))
	if fi != p {
		goto a0
	}
	fj = 0
	*(*int32)(unsafe.Add(a, _consts[62])) = fj
a0:
	fk = *(*int32)(unsafe.Add(a, _consts[63]))
	if fk != p {
		goto a1
	}
	fl = 0
	*(*int32)(unsafe.Add(a, _consts[64])) = fl
a1:
	fm = *(*int32)(unsafe.Add(a, _consts[65]))
	if fm != p {
		goto a2
	}
	fn = 0
	*(*int32)(unsafe.Add(a, _consts[66])) = fn
a2:
	fo = *(*int32)(unsafe.Add(a, _consts[67]))
	if fo != p {
		goto a3
	}
	fp = 0
	*(*int32)(unsafe.Add(a, _consts[68])) = fp
a3:
	fq = *(*int32)(unsafe.Add(a, _consts[69]))
	if fq != p {
		goto a4
	}
	fr = 0
	*(*int32)(unsafe.Add(a, _consts[70])) = fr
a4:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = h
	mX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = mX
	mY = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = mY
a5:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	bq = base.I32_wrap_i64(I)
	if bq&-129 != 67 {
		goto T
	}
	if bp&-129 != 67 {
		goto T
	}
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = m2
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = m3
	m4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = m4
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = m5
	fs = Fn3787(m, b+3792, b+3776)
	a = m.M
	if fs != 0 {
		goto c
	}
U:
	ay = 1
V:
	m6 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = m6
	m7 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = m7
	Fn3806(m, b+4864, b+3760, 90728, 1176992)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	fu = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	if fu != 72 {
		goto a6
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 1
	fv = 0
	fw = *(*int32)(unsafe.Add(a, _consts[46]))
	wS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	fx = *(*int32)(unsafe.Add(a, uint32(fw+base.I32_trunc_sat_f64_u(wS))))
	ev = base.F64_convert_i32_u(fx)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ev
	br = fv
	ew = ev
a7:
	if br != 0 {
		goto e
	}
	if base.F64_ne(ew, float64(1)) != 0 {
		goto e
	}
	nb = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = nb
	nc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = nc
	Fn3806(m, b+4832, b+3728, 90728, 1177064)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	b1 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = b1
	b2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = b1
	nd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = nd
	ne = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = ne
	Fn2471(m, b+4480, b+3712, b+3696)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	if a0 != 67 {
		goto W
	}
	q = base.I32_trunc_sat_f64_u(h)
	fB = *(*int32)(unsafe.Add(a, _consts[55]))
	if fB != q {
		goto a8
	}
	fC = 0
	*(*int32)(unsafe.Add(a, _consts[56])) = fC
a8:
	fD = *(*int32)(unsafe.Add(a, _consts[57]))
	if fD != q {
		goto a9
	}
	fE = 0
	*(*int32)(unsafe.Add(a, _consts[58])) = fE
a9:
	fF = *(*int32)(unsafe.Add(a, _consts[59]))
	if fF != q {
		goto ba
	}
	fG = 0
	*(*int32)(unsafe.Add(a, _consts[60])) = fG
ba:
	fH = *(*int32)(unsafe.Add(a, _consts[61]))
	if fH != q {
		goto bb
	}
	fI = 0
	*(*int32)(unsafe.Add(a, _consts[62])) = fI
bb:
	fJ = *(*int32)(unsafe.Add(a, _consts[63]))
	if fJ != q {
		goto bc
	}
	fK = 0
	*(*int32)(unsafe.Add(a, _consts[64])) = fK
bc:
	fL = *(*int32)(unsafe.Add(a, _consts[65]))
	if fL != q {
		goto bd
	}
	fM = 0
	*(*int32)(unsafe.Add(a, _consts[66])) = fM
bd:
	fN = *(*int32)(unsafe.Add(a, _consts[67]))
	if fN != q {
		goto be
	}
	fO = 0
	*(*int32)(unsafe.Add(a, _consts[68])) = fO
be:
	fP = *(*int32)(unsafe.Add(a, _consts[69]))
	if fP != q {
		goto W
	}
	fQ = 0
	*(*int32)(unsafe.Add(a, _consts[70])) = fQ
W:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = h
	ex = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	if b3 != 1 {
		goto bf
	}
	if ay|base.F64_ne(ex, h) == 0 {
		goto c
	}
e:
	nj = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = nj
	nk = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = nk
	Fn566(m, b+6976, b+240)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = b4
	nl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = nl
	az = base.I32_wrap_i64(b4)
	if az < 6 {
		goto l
	}
	wU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if base.B2i32(az == 7)&base.B2i32(base.I32_trunc_sat_f64_u(wU) == 0) != 0 {
		goto l
	}
	if az|128 == 195 {
		goto l
	}
	b5 = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = b5
	b6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = b6
	nm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = nm
	nn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = nn
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b6
	Fn1765(m, b+6976, b+224, b+208)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	no = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = no
	np = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = np
bg:
	b7 = 4684400020907098112
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = b7
	b8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = b8
	ns = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ns
	nt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = nt
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b8
	Fn1710(m, b+6976, b+192, b+176)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	nu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = nu
	nv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = nv
	if a0 != 67 {
		goto X
	}
	r = base.I32_trunc_sat_f64_u(h)
	fV = *(*int32)(unsafe.Add(a, _consts[55]))
	if fV != r {
		goto bh
	}
	fW = 0
	*(*int32)(unsafe.Add(a, _consts[56])) = fW
bh:
	fX = *(*int32)(unsafe.Add(a, _consts[57]))
	if fX != r {
		goto bi
	}
	fY = 0
	*(*int32)(unsafe.Add(a, _consts[58])) = fY
bi:
	fZ = *(*int32)(unsafe.Add(a, _consts[59]))
	if fZ != r {
		goto bj
	}
	f0 = 0
	*(*int32)(unsafe.Add(a, _consts[60])) = f0
bj:
	f1 = *(*int32)(unsafe.Add(a, _consts[61]))
	if f1 != r {
		goto bk
	}
	f2 = 0
	*(*int32)(unsafe.Add(a, _consts[62])) = f2
bk:
	f3 = *(*int32)(unsafe.Add(a, _consts[63]))
	if f3 != r {
		goto bl
	}
	f4 = 0
	*(*int32)(unsafe.Add(a, _consts[64])) = f4
bl:
	f5 = *(*int32)(unsafe.Add(a, _consts[65]))
	if f5 != r {
		goto bm
	}
	f6 = 0
	*(*int32)(unsafe.Add(a, _consts[66])) = f6
bm:
	f7 = *(*int32)(unsafe.Add(a, _consts[67]))
	if f7 != r {
		goto bn
	}
	f8 = 0
	*(*int32)(unsafe.Add(a, _consts[68])) = f8
bn:
	f9 = *(*int32)(unsafe.Add(a, _consts[69]))
	if f9 != r {
		goto X
	}
	ga = 0
	*(*int32)(unsafe.Add(a, _consts[70])) = ga
X:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	nw = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if nw != 1 {
		goto bo
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = 1
	wV = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = base.F64_add(wV, float64(1))
bp:
	gc = 0
	gd = *(*int32)(unsafe.Add(a, _consts[45]))
	ge = Fn3674(m, gc, 6)
	a = m.M
	gf = *(*int32)(unsafe.Add(a, _consts[46]))
	bu = ge + gf
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(bu))) = gd + 345
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = J
	nz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = nz
	nA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = nA
	nB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = nB
	nC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = nC
	nD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = nD
	nE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = nE
	Fn580(m, b+4768, b+128, l2, b+112, b+96, b+80, b+64)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	nF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	if nF != 1 {
		goto Y
	}
	nG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	if nG != 1 {
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = 1
	wW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	wX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = base.F64_add(wW, wX)
bq:
	gi = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if gi == 0 {
		goto br
	}
	nL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = nL
	nM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = nM
	nN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = nN
	nO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = nO
	aA = b + 16
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	if aB < 6 {
		goto Z
	}
	if aB&2147483519 == 67 {
		goto Z
	}
	wY = *(*float64)(unsafe.Add(a, uint32(aA)))
	if base.B2i32(aB != 7)|base.B2i32(base.I32_trunc_sat_f64_u(wY) != 0) != 0 {
		aC = aA
		goto bs
	}
Z:
	aC = b
bs:
	nP = *(*int64)(unsafe.Add(a, uint32(aC)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = nP
	nQ = *(*int64)(unsafe.Add(a, uint32(aC)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = nQ
m:
	m.G0 = b + 6992
	return
a:
	return
c:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = 0
	nT = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = nT
	nU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = nU
	Fn3806(m, b+6976, b+3648, 150032, 1177136)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = cb
	Fn3806(m, b+6976, b+3632, 88368, 1177208)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = al
	cd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = al
	if 1 < uint64(al+-1) {
		goto bt
	}
	ey = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	ez = float64(0)
	if base.F64_gt(ey, ez)|base.F64_lt(ey, ez) == 1 {
		goto aa
	}
g:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = 0
	o7 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = o7
	o8 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = o8
	Fn3806(m, b+6976, b+3168, 150032, 1177352)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = cv
	Fn3806(m, b+6976, b+3152, 150192, 1177424)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = cx
	o9 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = o9
	pa = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = pa
	Fn3806(m, b+6976, b+3136, 150032, 1177496)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = cz
	Fn3806(m, b+6976, b+3120, 86328, 1177568)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = cB
	pb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = pb
	if cB != 1 {
		goto ab
	}
	w9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	if base.F64_ne(w9, float64(6)) != 0 {
		goto ab
	}
	pc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = pc
	pd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = pd
	Fn3806(m, b+6976, b+3104, 150048, 1177712)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = cD
	pe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = pe
	pf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = pf
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = cC
	pg = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = pg
	ph = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = ph
	Fn571(m, b+4736, l2, b+3088, b+3072, b+3056)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if g5 == 1 {
		goto bu
	}
	pi = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = pi
	pj = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = pj
	Fn1523(m, b+6976, b+3040)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	pk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = pk
	pl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(l6))) = pl
bu:
	pm = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = 1
	pn = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = pn
	xa = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*float64)(unsafe.Add(a, uint32(l6))) = base.F64_add(xa, float64(1))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = pm
h:
	dH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 0
	sI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = sI
	sJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = sJ
	Fn3806(m, b+6976, b+1680, 150032, 1179800)
	a = m.M
	j5 = m.ExcPending
	if j5 != 0 {
		goto a
	}
	dI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = dI
	Fn3806(m, b+6976, b+1664, 146088, 1179872)
	a = m.M
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
	dK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = dL
	dM = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = dM
	ba = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = dK
	j7 = 0
	bL = *(*int32)(unsafe.Add(a, _consts[45]))
	P = *(*int32)(unsafe.Add(a, _consts[46]))
	xC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	xD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	eL = float64(0)
	Z = eL
	V = dH
	bk = eL
	bb = dM
	au = xC
	ao = ba
	ap = ba
	av = xD
bv:
	dN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	if 1 < uint64(dN+-1) {
		goto bw
	}
	eM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	eN = float64(0)
	if base.F64_gt(eM, eN)|base.F64_lt(eM, eN) == 1 {
		goto ac
	}
i:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ap
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = av
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = au
	ue = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ue
	bg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = bg
	if 1 < uint64(bg+-1) {
		goto bx
	}
	eX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	eY = float64(0)
	if base.F64_gt(eX, eY)|base.F64_lt(eX, eY) == 1 {
		goto ad
	}
n:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = bh
	ut = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ut
	if 1 < uint64(bh+-1) {
		goto by
	}
	eZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	e0 = float64(0)
	if base.F64_gt(eZ, e0)|base.F64_lt(eZ, e0) == 1 {
		goto ae
	}
o:
	uW = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = uW
	uX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = uX
	Fn3806(m, b+6976, b+848, 150064, 1180448)
	a = m.M
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	ea = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ea
	uY = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = uY
	uZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = uZ
	Fn3806(m, b+6976, b+832, 150048, 1180520)
	a = m.M
	lf = m.ExcPending
	if lf != 0 {
		goto a
	}
	ec = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ec
	u0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = u0
	if base.I32_wrap_i64(ec) == 7 {
		goto bz
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 0
af:
	*(*int64)(unsafe.Add(a, uint32(l5))) = 0
	ak = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	li = base.B2i32(ak != 72)
	aa = float64(0)
bA:
	ed = 1
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ed
	u5 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = u5
	if ak != 72 {
		goto bB
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 1
	xU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	lj = *(*int32)(unsafe.Add(a, uint32(P+base.I32_trunc_sat_f64_u(xU))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = base.F64_convert_i32_u(lj)
bC:
	va = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	if va != 1 {
		goto bD
	}
	xV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	if base.F64_lt(aa, xV) != 0 {
		goto ag
	}
bE:
	aw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	ar = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	if ar&-129 != 67 {
		goto bF
	}
	F = base.I32_trunc_sat_f64_u(aw)
	mj = *(*int32)(unsafe.Add(a, _consts[55]))
	if mj != F {
		goto bG
	}
	mk = 0
	*(*int32)(unsafe.Add(a, _consts[56])) = mk
bG:
	ml = *(*int32)(unsafe.Add(a, _consts[57]))
	if ml != F {
		goto bH
	}
	mm = 0
	*(*int32)(unsafe.Add(a, _consts[58])) = mm
bH:
	mn = *(*int32)(unsafe.Add(a, _consts[59]))
	if mn != F {
		goto bI
	}
	mo = 0
	*(*int32)(unsafe.Add(a, _consts[60])) = mo
bI:
	mp = *(*int32)(unsafe.Add(a, _consts[61]))
	if mp != F {
		goto bJ
	}
	mq = 0
	*(*int32)(unsafe.Add(a, _consts[62])) = mq
bJ:
	mr = *(*int32)(unsafe.Add(a, _consts[63]))
	if mr != F {
		goto bK
	}
	ms = 0
	*(*int32)(unsafe.Add(a, _consts[64])) = ms
bK:
	mt = *(*int32)(unsafe.Add(a, _consts[65]))
	if mt != F {
		goto bL
	}
	mu = 0
	*(*int32)(unsafe.Add(a, _consts[66])) = mu
bL:
	mv = *(*int32)(unsafe.Add(a, _consts[67]))
	if mv != F {
		goto bM
	}
	mw = 0
	*(*int32)(unsafe.Add(a, _consts[68])) = mw
bM:
	mx = *(*int32)(unsafe.Add(a, _consts[69]))
	if mx != F {
		goto bN
	}
	my = 0
	*(*int32)(unsafe.Add(a, _consts[70])) = my
bN:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ar
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aw
ah:
	wv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = wv
	ww = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ww
	wx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = wx
	wy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = wy
	Fn1974(m, b+6976, b+752, b+736)
	a = m.M
	mz = m.ExcPending
	if mz != 0 {
		goto a
	}
	wz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = wz
	wA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = wA
bO:
	ax = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	as = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	if as&-129 != 67 {
		goto bP
	}
	G = base.I32_trunc_sat_f64_u(ax)
	mA = *(*int32)(unsafe.Add(a, _consts[55]))
	if mA != G {
		goto bQ
	}
	mB = 0
	*(*int32)(unsafe.Add(a, _consts[56])) = mB
bQ:
	mC = *(*int32)(unsafe.Add(a, _consts[57]))
	if mC != G {
		goto bR
	}
	mD = 0
	*(*int32)(unsafe.Add(a, _consts[58])) = mD
bR:
	mE = *(*int32)(unsafe.Add(a, _consts[59]))
	if mE != G {
		goto bS
	}
	mF = 0
	*(*int32)(unsafe.Add(a, _consts[60])) = mF
bS:
	mG = *(*int32)(unsafe.Add(a, _consts[61]))
	if mG != G {
		goto bT
	}
	mH = 0
	*(*int32)(unsafe.Add(a, _consts[62])) = mH
bT:
	mI = *(*int32)(unsafe.Add(a, _consts[63]))
	if mI != G {
		goto bU
	}
	mJ = 0
	*(*int32)(unsafe.Add(a, _consts[64])) = mJ
bU:
	mK = *(*int32)(unsafe.Add(a, _consts[65]))
	if mK != G {
		goto bV
	}
	mL = 0
	*(*int32)(unsafe.Add(a, _consts[66])) = mL
bV:
	mM = *(*int32)(unsafe.Add(a, _consts[67]))
	if mM != G {
		goto bW
	}
	mN = 0
	*(*int32)(unsafe.Add(a, _consts[68])) = mN
bW:
	mO = *(*int32)(unsafe.Add(a, _consts[69]))
	if mO != G {
		goto bX
	}
	mP = 0
	*(*int32)(unsafe.Add(a, _consts[70])) = mP
bX:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ax
ai:
	wC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = wC
	wD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = wD
	wE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = wE
	wF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = wF
	Fn1974(m, b+6976, b+720, b+704)
	a = m.M
	mQ = m.ExcPending
	if mQ != 0 {
		goto a
	}
	wG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = wG
	wH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = wH
bY:
	mR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if mR == 0 {
		goto bZ
	}
	wI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = wI
	wJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = wJ
	wK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = wK
	wL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = wL
	aX = b + 688
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	if aY < 6 {
		goto aj
	}
	if aY&2147483519 == 67 {
		goto aj
	}
	x5 = *(*float64)(unsafe.Add(a, uint32(aX)))
	if base.B2i32(aY != 7)|base.B2i32(base.I32_trunc_sat_f64_u(x5) != 0) != 0 {
		aZ = aX
		goto b0
	}
aj:
	aZ = b + 672
b0:
	wM = *(*int64)(unsafe.Add(a, uint32(aZ)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = wM
	wN = *(*int64)(unsafe.Add(a, uint32(aZ)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = wN
	goto m
aW:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = h
	mZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = mZ
	m0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = m0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = I
	if I != 1 {
		goto a5
	}
	bo = 0
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	if m1 != 1 {
		ay = bo
		goto V
	}
	wQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	if base.F64_ne(h, wQ) != 0 {
		ay = bo
		goto V
	}
	goto c
T:
	if bq != bp {
		goto U
	}
	wR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	if base.I32_trunc_sat_f64_u(h) == base.I32_trunc_sat_f64_u(wR) {
		goto c
	}
	goto U
a6:
	m8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = m8
	m9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = m9
	Fn2465(m, b+4848, b+3744)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	na = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	wT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	br = base.B2i32(na != 1)
	ew = wT
	goto a7
bf:
	bs = base.I32_wrap_i64(b3)
	bt = base.I32_wrap_i64(I)
	if bt&-129 != 67 {
		goto b1
	}
	if bs&-129 == 67 {
		goto b2
	}
b1:
	if bs != bt {
		goto e
	}
	if base.I32_trunc_sat_f64_u(ex) == base.I32_trunc_sat_f64_u(h) {
		goto c
	}
	goto e
b2:
	nf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = nf
	ng = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = ng
	nh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = nh
	ni = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = ni
	fR = Fn3787(m, b+3680, b+3664)
	a = m.M
	if fR != 0 {
		goto c
	}
	goto e
l:
	nq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = nq
	nr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = nr
	goto bg
bo:
	b9 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = b9
	ca = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = ca
	nx = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = nx
	ny = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ny
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b9
	Fn1974(m, b+4800, b+160, b+144)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	goto bp
Y:
	nH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = nH
	nI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = nI
	nJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = nJ
	nK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = nK
	Fn1974(m, b+4752, b+48, b+32)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	goto bq
br:
	nR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = nR
	nS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = nS
	goto m
aa:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = 0
	aD = *(*int32)(unsafe.Add(a, _consts[46]))
	af = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	gm = base.B2i32(af != 72)
	Y = float64(0)
	am = 195
b3:
	ce = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ce
	nX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = nX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ce
	if af != 72 {
		goto b4
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 1
	wZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	gn = *(*int32)(unsafe.Add(a, uint32(aD+base.I32_trunc_sat_f64_u(wZ))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = base.F64_convert_i32_u(gn)
b5:
	n2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	if n2 != 1 {
		goto b6
	}
	w0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	if base.F64_lt(Y, w0) == 0 {
		goto g
	}
b7:
	if af != 72 {
		goto b8
	}
	if base.F64_gt(Y, float64(-1)) == 0 {
		goto ak
	}
	if base.F64_lt(Y, float64(4.294967296e+09)) == 0 {
		goto ak
	}
	N = base.I32_trunc_sat_f64_u(Y)
b9:
	if 2147483646 < uint32(N) {
		goto al
	}
	if base.F64_ne(Y, base.F64_convert_i32_u(N)) != 0 {
		goto al
	}
	w1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	bw = base.I32_trunc_sat_f64_u(w1)
	aE = aD + bw
	gs = *(*int32)(unsafe.Add(a, uint32(aE)))
	if uint32(gs) <= uint32(N) {
		goto p
	}
	gt = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	if uint32(gt) <= uint32(N) {
		goto p
	}
	gu = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	S = *(*int64)(unsafe.Add(a, uint32(aD+gu+N<<3)))
	if S == 0 {
		goto p
	}
	if 18444492273895866367 < uint64(S) {
		goto ca
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = S
q:
	cg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = cg
	op = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = op
	if base.I32_wrap_i64(cg) != 0 {
		goto cb
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = base.F64_convert_i32_u(bw)
	ch = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = ch
	oq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = oq
	Fn2157(m, b+4816, b+3456, N)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
cb:
	or = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = or
	os = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = os
r:
	ot = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = ot
	ou = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = ou
	Fn3806(m, b+6976, b+3440, 368, 1177280)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = a1
	ci = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = a1
	cj = a1 & 4294967167
	if cj == 67 {
		goto cc
	}
	eA = float64(0)
cd:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = eA
	if cj != 67 {
		cu = am
		goto ce
	}
	ov = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = ov
	ow = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = ow
	Fn566(m, b+6976, b+3424)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ck
	ox = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ox
	aF = base.I32_wrap_i64(ck)
	if aF < 6 {
		goto s
	}
	w2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	if base.B2i32(aF == 7)&base.B2i32(base.I32_trunc_sat_f64_u(w2) == 0) != 0 {
		goto s
	}
	if aF|128 == 195 {
		goto s
	}
	cl = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = cl
	oy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = oy
	oz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = oz
	cm = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = cl
	Fn1765(m, b+4800, b+3408, b+3392)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
cf:
	cn = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = cn
	oC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = oC
	oD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = oD
	co = 4680688619407540224
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = co
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = cn
	Fn1710(m, b+4768, b+3376, b+3360)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	oE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = oE
	oF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = oF
	oG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = oG
	oH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = oH
	Fn1974(m, b+4752, b+3344, b+3328)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if aG < 6 {
		goto t
	}
	w3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if base.B2i32(aG == 7)&base.B2i32(base.I32_trunc_sat_f64_u(w3) == 0) != 0 {
		goto t
	}
	if aG|128 == 195 {
		goto t
	}
	cp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = cp
	oI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = oI
	oJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = oJ
	cq = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = cp
	Fn1765(m, b+4688, b+3312, b+3296)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
cg:
	cr = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = cr
	oM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = oM
	oN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = oN
	cs = 4684400295785005056
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = cr
	Fn1710(m, b+4672, b+3280, b+3264)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	if am&4294967167 != 67 {
		goto ch
	}
	if ct&4294967167 != 67 {
		goto u
	}
	oO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = oO
	oP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = oP
	oQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = oQ
	oR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = oR
	Fn3780(m, b+4656, b+3216, b+3200)
	a = m.M
am:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = a2
	oY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = oY
	if a2&-129 != 67 {
		goto an
	}
	w6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	s = base.I32_trunc_sat_f64_u(w6)
	gH = *(*int32)(unsafe.Add(a, _consts[55]))
	if gH != s {
		goto ci
	}
	gI = 0
	*(*int32)(unsafe.Add(a, _consts[56])) = gI
ci:
	gJ = *(*int32)(unsafe.Add(a, _consts[57]))
	if gJ != s {
		goto cj
	}
	gK = 0
	*(*int32)(unsafe.Add(a, _consts[58])) = gK
cj:
	gL = *(*int32)(unsafe.Add(a, _consts[59]))
	if gL != s {
		goto ck
	}
	gM = 0
	*(*int32)(unsafe.Add(a, _consts[60])) = gM
ck:
	gN = *(*int32)(unsafe.Add(a, _consts[61]))
	if gN != s {
		goto cl
	}
	gO = 0
	*(*int32)(unsafe.Add(a, _consts[62])) = gO
cl:
	gP = *(*int32)(unsafe.Add(a, _consts[63]))
	if gP != s {
		goto cm
	}
	gQ = 0
	*(*int32)(unsafe.Add(a, _consts[64])) = gQ
cm:
	gR = *(*int32)(unsafe.Add(a, _consts[65]))
	if gR != s {
		goto cn
	}
	gS = 0
	*(*int32)(unsafe.Add(a, _consts[66])) = gS
cn:
	gT = *(*int32)(unsafe.Add(a, _consts[67]))
	if gT != s {
		goto co
	}
	gU = 0
	*(*int32)(unsafe.Add(a, _consts[68])) = gU
co:
	gV = *(*int32)(unsafe.Add(a, _consts[69]))
	if gV != s {
		goto an
	}
	gW = 0
	*(*int32)(unsafe.Add(a, _consts[70])) = gW
an:
	gX = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if gX == 1 {
		goto cp
	}
	oZ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = oZ
	o0 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = o0
	Fn1523(m, b+6976, b+3184)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	o1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = o1
	o2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(l6))) = o2
cp:
	o3 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = 1
	o4 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = o4
	w7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*float64)(unsafe.Add(a, uint32(l6))) = base.F64_add(w7, float64(1))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o3
	cu = a2
ce:
	o5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o5
	o6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = o6
	w8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	eB = base.F64_add(w8, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = eB
	Y = eB
	am = cu
	goto b3
bt:
	if al == 0 {
		goto g
	}
	nV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = nV
	nW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = nW
	gl = Fn3680(m, b+3616)
	a = m.M
	if gl == 0 {
		goto g
	}
	goto aa
b4:
	nY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = nY
	nZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = nZ
	Fn2465(m, b+6976, b+3600)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	n0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = n0
	n1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n1
	goto b5
b6:
	n3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = n3
	n4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = n4
	n5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = n5
	n6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = n6
	gq = Fn3800(m, b+3584, b+3568)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	if gq != -1 {
		goto g
	}
	goto b7
p:
	cf = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = cf
	goto q
b8:
	if af&-129 != 67 {
		goto cq
	}
	od = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = od
	oe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = oe
	of = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = of
	og = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = og
	Fn1679(m, b+6976, b+3520, b+3504)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	oh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = oh
	oi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = oi
	goto r
ak:
	if base.F64_gt(Y, float64(0)) != 0 {
		goto cr
	}
	bv = 0
cs:
	N = bv
	goto b9
cr:
	bv = -1
	goto cs
al:
	n7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = n7
	n8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = n8
	n9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = n9
	oa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = oa
	Fn2471(m, b+6976, b+3488, b+3472)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	ob = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ob
	oc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = oc
	goto r
ca:
	if S&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(S)), float64(2.251799813685248e+15))
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = int64(uint64(S)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = base.F64_convert_i32_u(base.I32_wrap_i64(S))
	goto q
cq:
	oj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = oj
	ok = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = ok
	ol = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = ol
	om = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = om
	Fn2471(m, b+6976, b+3552, b+3536)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	on = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = on
	oo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = oo
	goto r
cc:
	eA = float64(1)
	goto cd
s:
	oA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = oA
	oB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = oB
	goto cf
t:
	oK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = oK
	oL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = oL
	goto cg
u:
	oS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = oS
	oT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = oT
	oU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = oU
	oV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = oV
	Fn1593(m, b+6976, b+3248, b+3232)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	oW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = oW
	oX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = oX
	goto am
ch:
	if am != 1 {
		goto u
	}
	if ct != 1 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = 1
	w4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	w5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = base.F64_add(w4, w5)
	goto am
ab:
	po = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = po
	pp = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = pp
	Fn3806(m, b+6976, b+3024, 150032, 1178648)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = cE
	Fn569(m, b+4704, b+3008)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	eC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	bx = base.I32_trunc_sat_f64_u(eC)
	cG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	cH = cG & 4294967295
	if cH != 7 {
		goto ct
	}
	if bx == 0 {
		goto h
	}
ct:
	pq = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = pq
	pr = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = pr
	Fn3806(m, b+6976, b+2992, 150048, 1178720)
	a = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = cI
	ps = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ps
	if base.I32_wrap_i64(cI) != 0 {
		goto ao
	}
	xb = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	if base.I32_trunc_sat_f64_u(xb) != 0 {
		goto ao
	}
	pt = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = pt
	cJ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = cJ
	if cJ == 1 {
		by = b + 4736
		goto cu
	}
	pu = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = pu
	pv = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = pv
	Fn1523(m, b+6976, b+2688)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	by = b + 6976
cu:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = 1
	eD = *(*float64)(unsafe.Add(a, uint32(by)))
	eE = base.F64_sub(float64(120), base.F64_add(eD, eD))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = eE
	if cH != 72 {
		goto cv
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = 1
	hb = *(*int32)(unsafe.Add(a, _consts[46]))
	hc = *(*int32)(unsafe.Add(a, uint32(hb+bx)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = base.F64_convert_i32_u(hc)
	aH = b + 4768
ap:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = 0
	pB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = pB
	cL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = cL
	xc = *(*float64)(unsafe.Add(a, uint32(aH)))
	bz = 0
	k = *(*int32)(unsafe.Add(a, _consts[46]))
	cM = cL & 4294967295
	if cM != 7 {
		ah = bz
		goto v
	}
	xd = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	ac = base.I32_trunc_sat_f64_u(xd)
	bA = k + ac
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(bA)+6)))
	if ag == 0 {
		ah = ac
		goto v
	}
	pC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = pC
	pD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = pD
	hf = Fn1796(m, b+2640)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	if hf != 0 {
		ah = ac
		goto v
	}
	hh = 0
	hi = *(*int32)(unsafe.Add(a, _consts[46]))
	hj = *(*int32)(unsafe.Add(a, _consts[99]))
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(hi+hj+ag*24)+22)))
	if hk == 0 {
		goto cw
	}
	ah = ac
v:
	pE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = pE
	pF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = pF
	Fn1594(m, b+6976, b+2624)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	pG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = pG
	pH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = pH
	xe = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	hm = *(*int32)(unsafe.Add(a, uint32(k+base.I32_trunc_sat_f64_u(xe))))
	bB = bz
	aI = hm
	aJ = ah
	ai = 65536
cx:
	hs = *(*int32)(unsafe.Add(a, _consts[100]))
	if aI == 0 {
		goto aq
	}
	bC = k + aJ
	t = 0
	u = bB + k + 9
	aK = k
	i = base.F64_add(base.F64_sub(eE, xc), float64(-2))
	j = float64(0)
	g = 195
cy:
	if ai != 65536 {
		goto cz
	}
	xf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	aL = k + base.I32_trunc_sat_f64_u(xf)
	ht = *(*int32)(unsafe.Add(a, uint32(aL)))
	if uint32(ht) <= uint32(t) {
		goto w
	}
	hu = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	if uint32(hu) <= uint32(t) {
		goto w
	}
	hv = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	T = *(*int64)(unsafe.Add(a, uint32(aK+hv)))
	if T == 0 {
		goto w
	}
	if 18444492273895866367 < uint64(T) {
		goto cA
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = T
x:
	pI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = pI
	pJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = pJ
cB:
	hy = int32(*(*uint16)(unsafe.Add(a, uint32(bC)+6)))
	if ai == hy {
		goto j
	}
	if cM != 7 {
		goto cC
	}
	hz = *(*int32)(unsafe.Add(a, _consts[100]))
	if hz == hs {
		goto j
	}
cC:
	pK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = pK
	pL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = pL
	pM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = pM
	pN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = pN
	Fn1877(m, b+4288, b+2608, b+2592)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	if 1 < uint64(cP+-1) {
		goto cD
	}
	eF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	eG = float64(0)
	if base.F64_gt(eF, eG)|base.F64_lt(eF, eG) == 1 {
		goto j
	}
	n = i
	o = j
	l = g
b:
	bK = t + 1
	if aI != bK {
		t = bK
		u = u + 12
		aK = aK + 8
		i = n
		j = o
		g = l
		goto cy
	}
aq:
	rw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = rw
	rx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = rx
	Fn566(m, b+6976, b+1904)
	a = m.M
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
	dk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = dk
	ry = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ry
	aR = base.I32_wrap_i64(dk)
	if aR < 6 {
		goto y
	}
	xu = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	if base.B2i32(aR == 7)&base.B2i32(base.I32_trunc_sat_f64_u(xu) == 0) != 0 {
		goto y
	}
	if aR|128 == 195 {
		goto y
	}
	dl = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = dl
	dm = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = dm
	rz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = rz
	rA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = rA
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = dm
	Fn1765(m, b+6976, b+1888, b+1872)
	a = m.M
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
	rB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = rB
	rC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = rC
cE:
	dn = 4680688619407540224
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = dn
	do = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = do
	rF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = rF
	rG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = rG
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = do
	Fn1710(m, b+6976, b+1856, b+1840)
	a = m.M
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	dp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = dp
	rH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = rH
	if dp != 1 {
		goto ar
	}
	if cG != 1 {
		goto ar
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = 1
	xv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = base.F64_add(xv, eC)
cF:
	at = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	an = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	if an&-129 != 67 {
		goto cG
	}
	A = base.I32_trunc_sat_f64_u(at)
	jx = *(*int32)(unsafe.Add(a, _consts[55]))
	if jx != A {
		goto cH
	}
	jy = 0
	*(*int32)(unsafe.Add(a, _consts[56])) = jy
cH:
	jz = *(*int32)(unsafe.Add(a, _consts[57]))
	if jz != A {
		goto cI
	}
	jA = 0
	*(*int32)(unsafe.Add(a, _consts[58])) = jA
cI:
	jB = *(*int32)(unsafe.Add(a, _consts[59]))
	if jB != A {
		goto cJ
	}
	jC = 0
	*(*int32)(unsafe.Add(a, _consts[60])) = jC
cJ:
	jD = *(*int32)(unsafe.Add(a, _consts[61]))
	if jD != A {
		goto cK
	}
	jE = 0
	*(*int32)(unsafe.Add(a, _consts[62])) = jE
cK:
	jF = *(*int32)(unsafe.Add(a, _consts[63]))
	if jF != A {
		goto cL
	}
	jG = 0
	*(*int32)(unsafe.Add(a, _consts[64])) = jG
cL:
	jH = *(*int32)(unsafe.Add(a, _consts[65]))
	if jH != A {
		goto cM
	}
	jI = 0
	*(*int32)(unsafe.Add(a, _consts[66])) = jI
cM:
	jJ = *(*int32)(unsafe.Add(a, _consts[67]))
	if jJ != A {
		goto cN
	}
	jK = 0
	*(*int32)(unsafe.Add(a, _consts[68])) = jK
cN:
	jL = *(*int32)(unsafe.Add(a, _consts[69]))
	if jL != A {
		goto cO
	}
	jM = 0
	*(*int32)(unsafe.Add(a, _consts[70])) = jM
cO:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = an
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = at
as:
	sp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = sp
	sq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = sq
	sr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = sr
	ss = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = ss
	Fn1974(m, b+6976, b+1792, b+1776)
	a = m.M
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	dC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = dC
	st = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = st
	aS = base.I32_wrap_i64(dC)
	if aS < 6 {
		goto k
	}
	xA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	if base.B2i32(aS == 7)&base.B2i32(base.I32_trunc_sat_f64_u(xA) == 0) != 0 {
		goto k
	}
	if aS|128 == 195 {
		goto k
	}
	dD = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = dD
	dE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = dE
	su = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = su
	sv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = sv
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = dE
	Fn1765(m, b+6976, b+1760, b+1744)
	a = m.M
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
	sw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = sw
	sx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = sx
cP:
	dF = 4684400295785005056
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = dF
	dG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = dG
	sA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = sA
	sB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = sB
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = dG
	Fn1710(m, b+6976, b+1728, b+1712)
	a = m.M
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	sC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = sC
	sD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = sD
	j3 = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if j3 == 1 {
		goto cQ
	}
	sE = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = sE
	sF = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = sF
	Fn1523(m, b+6976, b+1696)
	a = m.M
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	sG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = sG
	sH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(l6))) = sH
cQ:
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = 1
	xB = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(l6))) = base.F64_add(xB, float64(1))
	goto h
k:
	sy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = sy
	sz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = sz
	goto cP
ao:
	rP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = rP
	rQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = rQ
	Fn3806(m, b+6976, b+2976, 150048, 1179224)
	a = m.M
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = dq
	rR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = rR
	if base.I32_wrap_i64(dq) != 7 {
		goto at
	}
	xx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	if base.I32_trunc_sat_f64_u(xx) != 0 {
		goto at
	}
	rS = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = rS
	rT = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = rT
	Fn567(m, b+6976, b+2768)
	a = m.M
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ds
	rU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = rU
	rV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = rV
	rW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = rW
	rX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = rX
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = dr
	Fn575(m, b+4736, l2, b+2752, b+2736, b+2720)
	a = m.M
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if jQ == 1 {
		goto cR
	}
	rY = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = rY
	rZ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = rZ
	Fn1523(m, b+6976, b+2704)
	a = m.M
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	r0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = r0
	r1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(l6))) = r1
cR:
	dt = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = 1
	du = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = du
	xy = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*float64)(unsafe.Add(a, uint32(l6))) = base.F64_add(xy, float64(1))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = du
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = dt
	goto h
cv:
	pw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = pw
	px = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = px
	Fn2465(m, b+6976, b+2672)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = cK
	py = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = py
	if cK == 1 {
		aH = b + 4768
		goto ap
	}
	pz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = pz
	pA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = pA
	Fn1523(m, b+6976, b+2656)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	aH = b + 6976
	goto ap
cw:
	hn = int32(*(*uint16)(unsafe.Add(a, uint32(bA))))
	ho = 0
	hp = *(*int32)(unsafe.Add(a, _consts[46]))
	hq = *(*int32)(unsafe.Add(a, _consts[99]))
	hr = *(*int32)(unsafe.Add(a, uint32(hp+hq+ag*24)+8))
	bB = hr + 8
	aI = hn
	aJ = ac
	ai = ag
	goto cx
w:
	cO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = cO
	goto x
cz:
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(u+-1))))
	if hw&4 == 0 {
		n = i
		o = j
		l = g
		goto b
	}
	cN = int64(*(*uint8)(unsafe.Add(a, uint32(u))))
	if cN == 5 {
		n = i
		o = j
		l = g
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = cN
	hx = *(*int32)(unsafe.Add(a, uint32(u+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = base.F64_convert_i32_u(hx)
	goto cB
cA:
	if T&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(T)), float64(2.251799813685248e+15))
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = int64(uint64(T)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = base.F64_convert_i32_u(base.I32_wrap_i64(T))
	goto x
j:
	pQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = pQ
	pR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = pR
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = cR
	Fn3806(m, b+6976, b+2560, 84000, 1673504)
	a = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = cS
	d = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	e = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	hD = base.B2i32(e&-129 != 67)
	if e&-129 != 67 {
		goto au
	}
	v = base.I32_trunc_sat_f64_u(d)
	hE = *(*int32)(unsafe.Add(a, _consts[55]))
	if hE != v {
		goto cS
	}
	hF = 0
	*(*int32)(unsafe.Add(a, _consts[56])) = hF
cS:
	hG = *(*int32)(unsafe.Add(a, _consts[57]))
	if hG != v {
		goto cT
	}
	hH = 0
	*(*int32)(unsafe.Add(a, _consts[58])) = hH
cT:
	hI = *(*int32)(unsafe.Add(a, _consts[59]))
	if hI != v {
		goto cU
	}
	hJ = 0
	*(*int32)(unsafe.Add(a, _consts[60])) = hJ
cU:
	hK = *(*int32)(unsafe.Add(a, _consts[61]))
	if hK != v {
		goto cV
	}
	hL = 0
	*(*int32)(unsafe.Add(a, _consts[62])) = hL
cV:
	hM = *(*int32)(unsafe.Add(a, _consts[63]))
	if hM != v {
		goto cW
	}
	hN = 0
	*(*int32)(unsafe.Add(a, _consts[64])) = hN
cW:
	hO = *(*int32)(unsafe.Add(a, _consts[65]))
	if hO != v {
		goto cX
	}
	hP = 0
	*(*int32)(unsafe.Add(a, _consts[66])) = hP
cX:
	hQ = *(*int32)(unsafe.Add(a, _consts[67]))
	if hQ != v {
		goto cY
	}
	hR = 0
	*(*int32)(unsafe.Add(a, _consts[68])) = hR
cY:
	hS = *(*int32)(unsafe.Add(a, _consts[69]))
	if hS != v {
		goto au
	}
	hT = 0
	*(*int32)(unsafe.Add(a, _consts[70])) = hT
au:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	pS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = pS
	pT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = pT
	pU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = pU
	pV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = pV
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = e
	pW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = pW
	Fn2464(m, b+6976, b+2544, b+2528, b+2512)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = a3
	pX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = pX
	if 1 < uint64(a3+-1) {
		goto cZ
	}
	eH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	eI = float64(0)
	if base.F64_gt(eH, eI)|base.F64_lt(eH, eI) == 1 {
		goto av
	}
	n = i
	o = j
	l = g
	goto b
cD:
	if cP == 0 {
		n = i
		o = j
		l = g
		goto b
	}
	pO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = pO
	pP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = pP
	hB = Fn3680(m, b+2576)
	a = m.M
	if hB == 0 {
		n = i
		o = j
		l = g
		goto b
	}
	goto j
av:
	if e&-129 != 67 {
		goto aw
	}
	w = base.I32_trunc_sat_f64_u(d)
	hW = *(*int32)(unsafe.Add(a, _consts[55]))
	if hW != w {
		goto c0
	}
	hX = 0
	*(*int32)(unsafe.Add(a, _consts[56])) = hX
c0:
	hY = *(*int32)(unsafe.Add(a, _consts[57]))
	if hY != w {
		goto c1
	}
	hZ = 0
	*(*int32)(unsafe.Add(a, _consts[58])) = hZ
c1:
	h0 = *(*int32)(unsafe.Add(a, _consts[59]))
	if h0 != w {
		goto c2
	}
	h1 = 0
	*(*int32)(unsafe.Add(a, _consts[60])) = h1
c2:
	h2 = *(*int32)(unsafe.Add(a, _consts[61]))
	if h2 != w {
		goto c3
	}
	h3 = 0
	*(*int32)(unsafe.Add(a, _consts[62])) = h3
c3:
	h4 = *(*int32)(unsafe.Add(a, _consts[63]))
	if h4 != w {
		goto c4
	}
	h5 = 0
	*(*int32)(unsafe.Add(a, _consts[64])) = h5
c4:
	h6 = *(*int32)(unsafe.Add(a, _consts[65]))
	if h6 != w {
		goto c5
	}
	h7 = 0
	*(*int32)(unsafe.Add(a, _consts[66])) = h7
c5:
	h8 = *(*int32)(unsafe.Add(a, _consts[67]))
	if h8 != w {
		goto c6
	}
	h9 = 0
	*(*int32)(unsafe.Add(a, _consts[68])) = h9
c6:
	ia = *(*int32)(unsafe.Add(a, _consts[69]))
	if ia != w {
		goto aw
	}
	ib = 0
	*(*int32)(unsafe.Add(a, _consts[70])) = ib
aw:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = e
	p0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = p0
	ic = Fn3786(m, b+2480, 90728, 8)
	a = m.M
	if ic != 0 {
		n = i
		o = j
		l = g
		goto b
	}
	if e&-129 != 67 {
		goto ax
	}
	x = base.I32_trunc_sat_f64_u(d)
	id = *(*int32)(unsafe.Add(a, _consts[55]))
	if id != x {
		goto c7
	}
	ie = 0
	*(*int32)(unsafe.Add(a, _consts[56])) = ie
c7:
	ig = *(*int32)(unsafe.Add(a, _consts[57]))
	if ig != x {
		goto c8
	}
	ih = 0
	*(*int32)(unsafe.Add(a, _consts[58])) = ih
c8:
	ii = *(*int32)(unsafe.Add(a, _consts[59]))
	if ii != x {
		goto c9
	}
	ij = 0
	*(*int32)(unsafe.Add(a, _consts[60])) = ij
c9:
	ik = *(*int32)(unsafe.Add(a, _consts[61]))
	if ik != x {
		goto da
	}
	il = 0
	*(*int32)(unsafe.Add(a, _consts[62])) = il
da:
	im = *(*int32)(unsafe.Add(a, _consts[63]))
	if im != x {
		goto db
	}
	in = 0
	*(*int32)(unsafe.Add(a, _consts[64])) = in
db:
	io = *(*int32)(unsafe.Add(a, _consts[65]))
	if io != x {
		goto dc
	}
	ip = 0
	*(*int32)(unsafe.Add(a, _consts[66])) = ip
dc:
	iq = *(*int32)(unsafe.Add(a, _consts[67]))
	if iq != x {
		goto dd
	}
	ir = 0
	*(*int32)(unsafe.Add(a, _consts[68])) = ir
dd:
	is = *(*int32)(unsafe.Add(a, _consts[69]))
	if is != x {
		goto ax
	}
	it = 0
	*(*int32)(unsafe.Add(a, _consts[70])) = it
ax:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	aM = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	if aM != 7 {
		goto d
	}
	xg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	if aJ != base.I32_trunc_sat_f64_u(xg) {
		goto d
	}
	iu = int32(*(*uint16)(unsafe.Add(a, uint32(bC)+6)))
	if ai != iu {
		goto d
	}
	iv = *(*int32)(unsafe.Add(a, uint32(u+-5)))
	if iv != base.I32_trunc_sat_f64_u(d) {
		goto d
	}
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if base.I32_wrap_i64(e) != iw {
		goto d
	}
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(u+-1))))
	if ix&1 != 0 {
		goto d
	}
	p1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = p1
	p2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = p2
	iy = m.G0
	f = iy - 48
	m.G0 = f
	bD = *(*int32)(unsafe.Add(a, _consts[46]))
	xh = *(*float64)(unsafe.Add(a, uint32(b+2352)))
	bE = bD + base.I32_trunc_sat_f64_u(xh)
	iz = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	aN = bD + iz
	iA = int32(*(*uint16)(unsafe.Add(a, uint32(bE)+6)))
	if iA != 0 {
		goto de
	}
	bF = aN + t*20
	eJ = *(*float64)(unsafe.Add(a, uint32(bF)+8))
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(bF)+17)))
	if ad != 58 {
		goto df
	}
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = ad
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = eJ
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = ad
	cU = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = cU
	*(*int64)(unsafe.Add(a, uint32(f))) = cU
	Fn3784(m, f+32, f)
	a = m.M
	p3 = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = p3
	p4 = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = p4
ay:
	m.G0 = f + 48
	p6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = p6
	p7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = p7
dg:
	cY = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = cY
	qu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = qu
	qv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = qv
	cZ = 4624633867356078080
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = cY
	Fn574(m, b+4592, l2, b+2336, b+2320)
	a = m.M
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	aj = base.I32_wrap_i64(e)
	if aj != 72 {
		goto dh
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = 1
	iZ = *(*int32)(unsafe.Add(a, uint32(k+base.I32_trunc_sat_f64_u(d))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = base.F64_convert_i32_u(iZ)
di:
	qA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = qA
	qB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = qB
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	if base.I32_wrap_i64(c0) != 72 {
		goto dj
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = 1
	xk = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	i1 = *(*int32)(unsafe.Add(a, uint32(k+base.I32_trunc_sat_f64_u(xk))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = base.F64_convert_i32_u(i1)
	bJ = 1
dk:
	qF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	if qF != 1 {
		goto az
	}
	if bJ == 0 {
		goto az
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 1
	xl = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	xm = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = base.F64_add(xl, xm)
dl:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = 1
	xn = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = base.F64_add(xn, float64(2))
	aP = b + 4560
aA:
	xo = *(*float64)(unsafe.Add(a, uint32(aP)))
	eK = base.F64_sub(i, xo)
	if base.F64_lt(eK, float64(0)) == 0 {
		goto dm
	}
	if g&4294967167 != 67 {
		goto dn
	}
	c5 = 4684405793343143936
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = c5
	c6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = c6
	qQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = qQ
	qR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = qR
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = c6
	Fn3780(m, b+6976, b+1936, b+1920)
	a = m.M
	qS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = qS
	qT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = qT
do:
	qY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = qY
	qZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = qZ
	goto aq
cZ:
	if a3 == 0 {
		n = i
		o = j
		l = g
		goto b
	}
	pY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = pY
	pZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = pZ
	hV = Fn3680(m, b+2496)
	a = m.M
	if hV == 0 {
		n = i
		o = j
		l = g
		goto b
	}
	goto av
d:
	if e&-129 != 67 {
		goto aB
	}
	y = base.I32_trunc_sat_f64_u(d)
	iB = *(*int32)(unsafe.Add(a, _consts[55]))
	if iB != y {
		goto dp
	}
	iC = 0
	*(*int32)(unsafe.Add(a, _consts[56])) = iC
dp:
	iD = *(*int32)(unsafe.Add(a, _consts[57]))
	if iD != y {
		goto dq
	}
	iE = 0
	*(*int32)(unsafe.Add(a, _consts[58])) = iE
dq:
	iF = *(*int32)(unsafe.Add(a, _consts[59]))
	if iF != y {
		goto dr
	}
	iG = 0
	*(*int32)(unsafe.Add(a, _consts[60])) = iG
dr:
	iH = *(*int32)(unsafe.Add(a, _consts[61]))
	if iH != y {
		goto ds
	}
	iI = 0
	*(*int32)(unsafe.Add(a, _consts[62])) = iI
ds:
	iJ = *(*int32)(unsafe.Add(a, _consts[63]))
	if iJ != y {
		goto dt
	}
	iK = 0
	*(*int32)(unsafe.Add(a, _consts[64])) = iK
dt:
	iL = *(*int32)(unsafe.Add(a, _consts[65]))
	if iL != y {
		goto du
	}
	iM = 0
	*(*int32)(unsafe.Add(a, _consts[66])) = iM
du:
	iN = *(*int32)(unsafe.Add(a, _consts[67]))
	if iN != y {
		goto dv
	}
	iO = 0
	*(*int32)(unsafe.Add(a, _consts[68])) = iO
dv:
	iP = *(*int32)(unsafe.Add(a, _consts[69]))
	if iP != y {
		goto aB
	}
	iQ = 0
	*(*int32)(unsafe.Add(a, _consts[70])) = iQ
aB:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = d
	if aM != 72 {
		goto dw
	}
	if e != 1 {
		goto z
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto aC
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto aC
	}
	O = base.I32_trunc_sat_f64_u(d)
dx:
	if 2147483646 < uint32(O) {
		goto aD
	}
	if base.F64_ne(d, base.F64_convert_i32_u(O)) != 0 {
		goto aD
	}
	xj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	bI = base.I32_trunc_sat_f64_u(xj)
	aO = k + bI
	iR = *(*int32)(unsafe.Add(a, uint32(aO)))
	if uint32(iR) <= uint32(O) {
		goto A
	}
	iS = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	if uint32(iS) <= uint32(O) {
		goto A
	}
	iT = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	U = *(*int64)(unsafe.Add(a, uint32(k+iT+O<<3)))
	if U == 0 {
		goto A
	}
	if 18444492273895866367 < uint64(U) {
		goto dy
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = U
B:
	cW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = cW
	qo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = qo
	if base.I32_wrap_i64(cW) != 0 {
		goto dz
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = base.F64_convert_i32_u(bI)
	cX = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = cX
	qp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = qp
	Fn2157(m, b+4560, b+2368, O)
	a = m.M
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
dz:
	qq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = qq
	qr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = qr
C:
	qs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = qs
	qt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = qt
	goto dg
de:
	bG = t << 3
	p5 = int64(*(*uint8)(unsafe.Add(a, uint32(aN+t+bG&-64))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = p5
	xi = *(*float64)(unsafe.Add(a, uint32(aN+bG+t&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = xi
	goto ay
df:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = ad
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = eJ
	goto ay
A:
	cV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = cV
	goto B
z:
	qi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = qi
	qj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = qj
	qk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = qk
	ql = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = ql
	Fn2471(m, b+6976, b+2432, b+2416)
	a = m.M
	iW = m.ExcPending
	if iW != 0 {
		goto a
	}
	qm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = qm
	qn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = qn
	goto C
dw:
	if e != 1 {
		goto z
	}
	if aM&-129 != 67 {
		goto z
	}
	qc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = qc
	qd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = qd
	qe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = qe
	qf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = qf
	Fn1679(m, b+6976, b+2464, b+2448)
	a = m.M
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	qg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = qg
	qh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = qh
	goto C
aC:
	if base.F64_gt(d, float64(0)) != 0 {
		goto dA
	}
	bH = 0
dB:
	O = bH
	goto dx
dA:
	bH = -1
	goto dB
aD:
	p8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = p8
	p9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = p9
	qa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = qa
	qb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = qb
	Fn2471(m, b+4576, b+2400, b+2384)
	a = m.M
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	goto C
dy:
	if U&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(U)), float64(2.251799813685248e+15))
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = int64(uint64(U)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = base.F64_convert_i32_u(base.I32_wrap_i64(U))
	goto B
dh:
	qw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = qw
	qx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = qx
	Fn2465(m, b+6976, b+2304)
	a = m.M
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	qy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = qy
	qz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = qz
	goto di
dj:
	qC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = qC
	qD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = qD
	Fn2465(m, b+4640, b+2288)
	a = m.M
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
	qE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	bJ = base.B2i32(qE == 1)
	goto dk
dC:
	c2 = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = c2
	c3 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = c3
	qL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = qL
	qM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = qM
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = c3
	Fn1974(m, b+6976, b+2240, b+2224)
	a = m.M
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = c4
	qN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = qN
	if c4 == 1 {
		aP = b + 4560
		goto aA
	}
	qO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = qO
	qP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = qP
	Fn1523(m, b+6976, b+2208)
	a = m.M
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
	aP = b + 6976
	goto aA
az:
	qG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = qG
	qH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = qH
	qI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = qI
	qJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = qJ
	Fn1974(m, b+6976, b+2272, b+2256)
	a = m.M
	i3 = m.ExcPending
	if i3 != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = c1
	qK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = qK
	if c1 != 1 {
		goto dC
	}
	goto dl
dm:
	if e&-129 != 67 {
		goto aE
	}
	z = base.I32_trunc_sat_f64_u(d)
	i7 = *(*int32)(unsafe.Add(a, _consts[55]))
	if i7 != z {
		goto dD
	}
	i8 = 0
	*(*int32)(unsafe.Add(a, _consts[56])) = i8
dD:
	i9 = *(*int32)(unsafe.Add(a, _consts[57]))
	if i9 != z {
		goto dE
	}
	ja = 0
	*(*int32)(unsafe.Add(a, _consts[58])) = ja
dE:
	jb = *(*int32)(unsafe.Add(a, _consts[59]))
	if jb != z {
		goto dF
	}
	jc = 0
	*(*int32)(unsafe.Add(a, _consts[60])) = jc
dF:
	jd = *(*int32)(unsafe.Add(a, _consts[61]))
	if jd != z {
		goto dG
	}
	je = 0
	*(*int32)(unsafe.Add(a, _consts[62])) = je
dG:
	jf = *(*int32)(unsafe.Add(a, _consts[63]))
	if jf != z {
		goto dH
	}
	jg = 0
	*(*int32)(unsafe.Add(a, _consts[64])) = jg
dH:
	jh = *(*int32)(unsafe.Add(a, _consts[65]))
	if jh != z {
		goto dI
	}
	ji = 0
	*(*int32)(unsafe.Add(a, _consts[66])) = ji
dI:
	jj = *(*int32)(unsafe.Add(a, _consts[67]))
	if jj != z {
		goto dJ
	}
	jk = 0
	*(*int32)(unsafe.Add(a, _consts[68])) = jk
dJ:
	jl = *(*int32)(unsafe.Add(a, _consts[69]))
	if jl != z {
		goto aE
	}
	jm = 0
	*(*int32)(unsafe.Add(a, _consts[70])) = jm
aE:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = e
	if aj < 6 {
		goto D
	}
	if base.B2i32(base.I32_trunc_sat_f64_u(d) == 0)&base.B2i32(aj == 7) != 0 {
		goto D
	}
	if aj|128 == 195 {
		goto D
	}
	c9 = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = c9
	da = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = da
	q0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = q0
	q1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = q1
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = da
	Fn1765(m, b+6976, b+2192, b+2176)
	a = m.M
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	q2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = q2
	q3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q3
dK:
	db = 4677078372977737728
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = db
	dc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = dc
	q6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = q6
	q7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = q7
	Fn1710(m, b+6976, b+2160, b+2144)
	a = m.M
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = dd
	q8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = q8
	aQ = base.I32_wrap_i64(dd)
	if aQ < 6 {
		goto E
	}
	xp = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	if base.B2i32(aQ == 7)&base.B2i32(base.I32_trunc_sat_f64_u(xp) == 0) != 0 {
		goto E
	}
	if aQ|128 == 195 {
		goto E
	}
	de = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = de
	df = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = df
	q9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = q9
	ra = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = ra
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = df
	Fn1765(m, b+6976, b+2128, b+2112)
	a = m.M
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	rb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = rb
	rc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = rc
dL:
	dg = 4680776030581948416
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = dg
	dh = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = dh
	rf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = rf
	rg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = rg
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = dh
	Fn1710(m, b+6976, b+2096, b+2080)
	a = m.M
	jq = m.ExcPending
	if jq != 0 {
		goto a
	}
	di = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = di
	rh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = rh
	if c0 != 1 {
		goto aF
	}
	if di != 1 {
		goto aF
	}
	dj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = dj
	xq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	xr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = base.F64_add(xq, xr)
	a4 = dj
dM:
	if g&4294967167 != 67 {
		goto dN
	}
	if a4&4294967167 != 67 {
		goto F
	}
	rn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = rn
	ro = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = ro
	rp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = rp
	rq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = rq
	Fn3780(m, b+6976, b+2000, b+1984)
	a = m.M
dO:
	rv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	xt = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	bj = xt
	a5 = rv
dP:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = a5
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = bj
	n = eK
	o = bj
	l = a5
	goto b
dn:
	c7 = 4684405793343143936
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = c7
	c8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = c8
	qU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = qU
	qV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = qV
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = c8
	Fn1593(m, b+6976, b+1968, b+1952)
	a = m.M
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	qW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = qW
	qX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = qX
	goto do
D:
	q4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = q4
	q5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q5
	goto dK
E:
	rd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = rd
	re = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = re
	goto dL
aF:
	ri = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = ri
	rj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = rj
	rk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = rk
	rl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = rl
	Fn1974(m, b+4544, b+2064, b+2048)
	a = m.M
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	rm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	a4 = rm
	goto dM
F:
	rr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = rr
	rs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = rs
	rt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = rt
	ru = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = ru
	Fn1593(m, b+6976, b+2032, b+2016)
	a = m.M
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	goto dO
dN:
	if g != 1 {
		goto F
	}
	if a4 != 1 {
		goto F
	}
	xs = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	bj = base.F64_add(j, xs)
	a5 = 1
	goto dP
y:
	rD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = rD
	rE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = rE
	goto cE
ar:
	rI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = rI
	rJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = rJ
	rK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = rK
	rL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = rL
	Fn1974(m, b+6976, b+1824, b+1808)
	a = m.M
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
	rM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = rM
	rN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = rN
	goto cF
cG:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = at
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = an
	if an != 1 {
		goto as
	}
	rO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	if rO != 1 {
		goto as
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = 1
	xw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = base.F64_add(at, xw)
	goto k
at:
	r2 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = r2
	r3 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = r3
	Fn3806(m, b+6976, b+2960, 150048, 1179368)
	a = m.M
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = dv
	r4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = r4
	if dv&4294967167 != 67 {
		goto dQ
	}
	r5 = *(*int64)(unsafe.Add(a, _consts[127]))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = r5
	r6 = *(*int64)(unsafe.Add(a, _consts[128]))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = r6
	Fn3806(m, b+6976, b+2848, 84560, 1179440)
	a = m.M
	jT = m.ExcPending
	if jT != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = a6
	Fn3806(m, b+6976, b+2832, 84576, 1179512)
	a = m.M
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = a8
	dw = 4684406068221050880
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = dw
	dx = 195
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = a8
	r7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = r7
	r8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = r8
	Fn2464(m, b+6976, b+2816, b+2800, b+2784)
	a = m.M
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
	r9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = r9
	sa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = sa
dR:
	sn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = sn
	so = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = so
	goto h
dQ:
	sb = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = sb
	sc = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = sc
	Fn3806(m, b+6976, b+2944, 150048, 1179728)
	a = m.M
	jW = m.ExcPending
	if jW != 0 {
		goto a
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = dz
	sd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = sd
	se = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = se
	sf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = sf
	sg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = sg
	sh = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = sh
	si = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = si
	Fn577(m, b+4736, l2, b+2928, b+2912, b+2896, b+2880)
	a = m.M
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
	jY = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if jY == 1 {
		goto dS
	}
	sj = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = sj
	sk = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = sk
	Fn1523(m, b+6976, b+2864)
	a = m.M
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	sl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = sl
	sm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(l6))) = sm
dS:
	dA = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = 1
	dB = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = dB
	xz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*float64)(unsafe.Add(a, uint32(l6))) = base.F64_add(xz, float64(1))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = dA
	goto dR
ac:
	sM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = sM
	sN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = sN
	sO = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = sO
	sP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = sP
	Fn3806(m, b+6976, b+1632, 90728, 1179944)
	a = m.M
	j9 = m.ExcPending
	if j9 != 0 {
		goto a
	}
	dO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = dO
	sQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = sQ
	if base.I32_wrap_i64(dO) != 72 {
		goto dT
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = 1
	xE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	ka = *(*int32)(unsafe.Add(a, uint32(P+base.I32_trunc_sat_f64_u(xE))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = base.F64_convert_i32_u(ka)
dU:
	if bb != 1 {
		goto aG
	}
	sV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	if sV != 1 {
		goto aG
	}
	xF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	if base.F64_lt(bk, xF) == 0 {
		goto i
	}
dV:
	s0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = s0
	s1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = s1
	Fn3806(m, b+6976, b+1568, 90728, 1180016)
	a = m.M
	ke = m.ExcPending
	if ke != 0 {
		goto a
	}
	dP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = dP
	s2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s2
	bM = base.I32_wrap_i64(dP)
	if bM != 72 {
		goto dW
	}
	if base.F64_gt(Z, float64(-1)) == 0 {
		goto aH
	}
	if base.F64_lt(Z, float64(4.294967296e+09)) == 0 {
		goto aH
	}
	Q = base.I32_trunc_sat_f64_u(Z)
dX:
	if 2147483646 < uint32(Q) {
		goto aI
	}
	if base.F64_ne(Z, base.F64_convert_i32_u(Q)) != 0 {
		goto aI
	}
	xG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	bO = base.I32_trunc_sat_f64_u(xG)
	aT = P + bO
	kf = *(*int32)(unsafe.Add(a, uint32(aT)))
	if uint32(kf) <= uint32(Q) {
		goto G
	}
	kg = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	if uint32(kg) <= uint32(Q) {
		goto G
	}
	kh = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	W = *(*int64)(unsafe.Add(a, uint32(P+kh+Q<<3)))
	if W == 0 {
		goto G
	}
	if 18444492273895866367 < uint64(W) {
		goto dY
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = W
H:
	dR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = dR
	tl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = tl
	if base.I32_wrap_i64(dR) != 0 {
		goto dZ
	}
	*(*float64)(unsafe.Add(a, uint32(b)+4032)) = base.F64_convert_i32_u(bO)
	dS = 72
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = dS
	tm = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = tm
	Fn2157(m, b+6976, b+1456, Q)
	a = m.M
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	tn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = tn
	to = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = to
dZ:
	tp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = tp
	tq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = tq
I:
	tr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = tr
	ts = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ts
	Fn3806(m, b+6976, b+1440, 150032, 1180088)
	a = m.M
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = bc
	tt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = tt
	dT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	eO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	eP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	if bc != 1 {
		goto d0
	}
	if dT != 1 {
		goto f
	}
	if base.F64_ne(eP, eO) != 0 {
		goto f
	}
aJ:
	if ap == 6 {
		eQ = av
		goto d1
	}
	ko = 0
	bR = Fn3674(m, ko, 6)
	a = m.M
	kp = *(*int32)(unsafe.Add(a, _consts[46]))
	bS = bR + kp
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(bS))) = bL + 345
	eQ = base.F64_convert_i32_u(bR)
d1:
	ty = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ty
	tz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = tz
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = K
	tA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = tA
	tB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = tB
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = K
	tC = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = tC
	tD = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = tD
	Fn580(m, b+6976, b+1392, l2, b+1376, b+1360, b+1344, b+1328)
	a = m.M
	kq = m.ExcPending
	if kq != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = bd
	tE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = tE
	if V&4294967167 != 67 {
		goto d2
	}
	if bd&4294967167 != 67 {
		goto J
	}
	tF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = tF
	tG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = tG
	tH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = tH
	tI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = tI
	Fn3780(m, b+6976, b+1280, b+1264)
	a = m.M
	tJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = tJ
	tK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = tK
aK:
	be = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = be
	tR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = tR
	if be&-129 != 67 {
		goto aL
	}
	xJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	B = base.I32_trunc_sat_f64_u(xJ)
	ks = *(*int32)(unsafe.Add(a, _consts[55]))
	if ks != B {
		goto d3
	}
	kt = 0
	*(*int32)(unsafe.Add(a, _consts[56])) = kt
d3:
	ku = *(*int32)(unsafe.Add(a, _consts[57]))
	if ku != B {
		goto d4
	}
	kv = 0
	*(*int32)(unsafe.Add(a, _consts[58])) = kv
d4:
	kw = *(*int32)(unsafe.Add(a, _consts[59]))
	if kw != B {
		goto d5
	}
	kx = 0
	*(*int32)(unsafe.Add(a, _consts[60])) = kx
d5:
	ky = *(*int32)(unsafe.Add(a, _consts[61]))
	if ky != B {
		goto d6
	}
	kz = 0
	*(*int32)(unsafe.Add(a, _consts[62])) = kz
d6:
	kA = *(*int32)(unsafe.Add(a, _consts[63]))
	if kA != B {
		goto d7
	}
	kB = 0
	*(*int32)(unsafe.Add(a, _consts[64])) = kB
d7:
	kC = *(*int32)(unsafe.Add(a, _consts[65]))
	if kC != B {
		goto d8
	}
	kD = 0
	*(*int32)(unsafe.Add(a, _consts[66])) = kD
d8:
	kE = *(*int32)(unsafe.Add(a, _consts[67]))
	if kE != B {
		goto d9
	}
	kF = 0
	*(*int32)(unsafe.Add(a, _consts[68])) = kF
d9:
	kG = *(*int32)(unsafe.Add(a, _consts[69]))
	if kG != B {
		goto aL
	}
	kH = 0
	*(*int32)(unsafe.Add(a, _consts[70])) = kH
aL:
	dU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = dV
	dW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = dV
	xK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	bl = base.F64_add(xK, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = bl
	eT = bl
	dX = be
	eU = bl
	dY = dW
	eV = au
	dZ = ao
	d0 = 6
	eW = eQ
ea:
	uc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = uc
	ud = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ud
	Fn3806(m, b+6976, b+1104, 149136, 1180304)
	a = m.M
	k2 = m.ExcPending
	if k2 != 0 {
		goto a
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = d1
	Z = eT
	V = dX
	bk = eU
	bb = dY
	au = eV
	ao = dZ
	ap = d0
	av = eW
	goto bv
bw:
	if dN == 0 {
		goto i
	}
	sK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = sK
	sL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = sL
	j8 = Fn3680(m, b+1648)
	a = m.M
	if j8 == 0 {
		goto i
	}
	goto ac
dT:
	sR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = sR
	sS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = sS
	Fn2465(m, b+6976, b+1616)
	a = m.M
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
	sT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = sT
	sU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = sU
	goto dU
aG:
	sW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = sW
	sX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = sX
	sY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = sY
	sZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = sZ
	kc = Fn3800(m, b+1600, b+1584)
	a = m.M
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	if kc != -1 {
		goto i
	}
	goto dV
G:
	dQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = dQ
	goto H
dW:
	if bM&-129 != 67 {
		goto eb
	}
	s9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = s9
	ta = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = ta
	tb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = tb
	tc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = tc
	Fn1679(m, b+6976, b+1520, b+1504)
	a = m.M
	kj = m.ExcPending
	if kj != 0 {
		goto a
	}
	td = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = td
	te = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = te
	goto I
aH:
	if base.F64_gt(Z, float64(0)) != 0 {
		goto ec
	}
	bN = 0
ed:
	Q = bN
	goto dX
ec:
	bN = -1
	goto ed
aI:
	s3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = s3
	s4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = s4
	s5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = s5
	s6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = s6
	Fn2471(m, b+6976, b+1488, b+1472)
	a = m.M
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
	s7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = s7
	s8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = s8
	goto I
dY:
	if W&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(W)), float64(2.251799813685248e+15))
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = int64(uint64(W)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = base.F64_convert_i32_u(base.I32_wrap_i64(W))
	goto H
eb:
	tf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = tf
	tg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = tg
	th = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = th
	ti = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ti
	Fn2471(m, b+6976, b+1552, b+1536)
	a = m.M
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	tj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = tj
	tk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = tk
	goto I
f:
	if ao == 6 {
		eR = au
		goto ee
	}
	kI = 0
	bT = Fn3674(m, kI, 6)
	a = m.M
	kJ = *(*int32)(unsafe.Add(a, _consts[46]))
	bU = bT + kJ
	*(*int32)(unsafe.Add(a, uint32(bU)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(bU))) = bL + 344
	eR = base.F64_convert_i32_u(bT)
ee:
	tS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = tS
	tT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = tT
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = L
	tU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = tU
	tV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = tV
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = L
	tW = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = tW
	tX = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = tX
	Fn579(m, b+6976, b+1248, l2, b+1232, b+1216, b+1200, b+1184)
	a = m.M
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = bf
	tY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = tY
	if V&4294967167 != 67 {
		goto ef
	}
	if bf&4294967167 != 67 {
		goto K
	}
	tZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = tZ
	t0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = t0
	t1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = t1
	t2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = t2
	Fn3780(m, b+6976, b+1136, b+1120)
	a = m.M
	t3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = t3
	t4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = t4
aM:
	ub = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = ub
	aq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aq
	eS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	if aq&-129 != 67 {
		goto aN
	}
	C = base.I32_trunc_sat_f64_u(eS)
	kM = *(*int32)(unsafe.Add(a, _consts[55]))
	if kM != C {
		goto eg
	}
	kN = 0
	*(*int32)(unsafe.Add(a, _consts[56])) = kN
eg:
	kO = *(*int32)(unsafe.Add(a, _consts[57]))
	if kO != C {
		goto eh
	}
	kP = 0
	*(*int32)(unsafe.Add(a, _consts[58])) = kP
eh:
	kQ = *(*int32)(unsafe.Add(a, _consts[59]))
	if kQ != C {
		goto ei
	}
	kR = 0
	*(*int32)(unsafe.Add(a, _consts[60])) = kR
ei:
	kS = *(*int32)(unsafe.Add(a, _consts[61]))
	if kS != C {
		goto ej
	}
	kT = 0
	*(*int32)(unsafe.Add(a, _consts[62])) = kT
ej:
	kU = *(*int32)(unsafe.Add(a, _consts[63]))
	if kU != C {
		goto ek
	}
	kV = 0
	*(*int32)(unsafe.Add(a, _consts[64])) = kV
ek:
	kW = *(*int32)(unsafe.Add(a, _consts[65]))
	if kW != C {
		goto el
	}
	kX = 0
	*(*int32)(unsafe.Add(a, _consts[66])) = kX
el:
	kY = *(*int32)(unsafe.Add(a, _consts[67]))
	if kY != C {
		goto em
	}
	kZ = 0
	*(*int32)(unsafe.Add(a, _consts[68])) = kZ
em:
	k0 = *(*int32)(unsafe.Add(a, _consts[69]))
	if k0 != C {
		goto aN
	}
	k1 = 0
	*(*int32)(unsafe.Add(a, _consts[70])) = k1
aN:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aq
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = eS
	eT = Z
	dX = aq
	eU = bk
	dY = bb
	eV = eR
	dZ = 6
	d0 = ap
	eW = av
	goto ea
d0:
	bP = base.I32_wrap_i64(dT)
	bQ = base.I32_wrap_i64(bc)
	if bQ&-129 != 67 {
		goto en
	}
	if bP&-129 == 67 {
		goto eo
	}
en:
	if bQ != bP {
		goto f
	}
	if base.I32_trunc_sat_f64_u(eP) == base.I32_trunc_sat_f64_u(eO) {
		goto aJ
	}
	goto f
eo:
	tu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = tu
	tv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = tv
	tw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = tw
	tx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = tx
	kn = Fn3787(m, b+1424, b+1408)
	a = m.M
	if kn == 0 {
		goto f
	}
	goto aJ
J:
	tL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = tL
	tM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = tM
	tN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = tN
	tO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = tO
	Fn1593(m, b+6976, b+1312, b+1296)
	a = m.M
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
	tP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = tP
	tQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = tQ
	goto aK
d2:
	if V != 1 {
		goto J
	}
	if bd != 1 {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = 1
	xH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	xI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = base.F64_add(xH, xI)
	goto aK
K:
	t5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = t5
	t6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = t6
	t7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = t7
	t8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = t8
	Fn1593(m, b+6976, b+1168, b+1152)
	a = m.M
	kL = m.ExcPending
	if kL != 0 {
		goto a
	}
	t9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = t9
	ua = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ua
	goto aM
ef:
	if V != 1 {
		goto K
	}
	if bf != 1 {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = 1
	xL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	xM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = base.F64_add(xL, xM)
	goto aM
ad:
	uh = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = uh
	ui = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ui
	Fn3806(m, b+6976, b+1072, 90728, 1180376)
	a = m.M
	k4 = m.ExcPending
	if k4 != 0 {
		goto a
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d3
	uj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = uj
	if base.I32_wrap_i64(d3) != 72 {
		goto ep
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = 1
	xN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	k5 = *(*int32)(unsafe.Add(a, uint32(P+base.I32_trunc_sat_f64_u(xN))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = base.F64_convert_i32_u(k5)
eq:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = 0
	d4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = d4
	uo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	if uo != d4 {
		goto er
	}
	xO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	bV = base.F64_gt(xO, float64(0))
es:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = base.F64_convert_i32_u(bV)
	goto n
bx:
	if bg == 0 {
		goto n
	}
	uf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = uf
	ug = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ug
	k3 = Fn3680(m, b+1088)
	a = m.M
	if k3 == 0 {
		goto n
	}
	goto ad
ep:
	uk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = uk
	ul = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ul
	Fn2465(m, b+6976, b+1056)
	a = m.M
	k6 = m.ExcPending
	if k6 != 0 {
		goto a
	}
	um = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = um
	un = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = un
	goto eq
er:
	up = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = up
	uq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = uq
	ur = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ur
	us = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = us
	k7 = Fn3800(m, b+1040, b+1024)
	a = m.M
	k8 = m.ExcPending
	if k8 != 0 {
		goto a
	}
	bV = base.B2i32(k7 == -1)
	goto es
ae:
	uw = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = uw
	ux = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ux
	Fn566(m, b+6976, b+992)
	a = m.M
	la = m.ExcPending
	if la != 0 {
		goto a
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d5
	uy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uy
	aU = base.I32_wrap_i64(d5)
	if aU < 6 {
		goto L
	}
	xP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	if base.B2i32(aU == 7)&base.B2i32(base.I32_trunc_sat_f64_u(xP) == 0) != 0 {
		goto L
	}
	if aU|128 == 195 {
		goto L
	}
	d6 = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = d6
	d7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = d7
	uz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = uz
	uA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = uA
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = d7
	Fn1765(m, b+6976, b+976, b+960)
	a = m.M
	lb = m.ExcPending
	if lb != 0 {
		goto a
	}
	uB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = uB
	uC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uC
et:
	d8 = 4684400020907098112
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = d8
	d9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = d9
	uF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = uF
	uG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = uG
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = d9
	Fn1710(m, b+6976, b+944, b+928)
	a = m.M
	lc = m.ExcPending
	if lc != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = bi
	uH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uH
	if V&4294967167 != 67 {
		goto eu
	}
	if bi&4294967167 != 67 {
		goto M
	}
	uI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = uI
	uJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = uJ
	uK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = uK
	uL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = uL
	Fn3780(m, b+6976, b+880, b+864)
	a = m.M
	uM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = uM
	uN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = uN
aO:
	uU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = uU
	uV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = uV
	goto o
by:
	if bh == 0 {
		goto o
	}
	uu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = uu
	uv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = uv
	k9 = Fn3680(m, b+1008)
	a = m.M
	if k9 == 0 {
		goto o
	}
	goto ae
L:
	uD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = uD
	uE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uE
	goto et
M:
	uO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = uO
	uP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = uP
	uQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = uQ
	uR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = uR
	Fn1593(m, b+6976, b+912, b+896)
	a = m.M
	ld = m.ExcPending
	if ld != 0 {
		goto a
	}
	uS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = uS
	uT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = uT
	goto aO
eu:
	if V != 1 {
		goto M
	}
	if bi != 1 {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = 1
	xQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	xR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = base.F64_add(xQ, xR)
	goto aO
bz:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 2
	xS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	bW = base.I32_trunc_sat_f64_u(xS)
	if bW != 0 {
		goto ev
	}
	e1 = float64(1)
ew:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e1
	if bW != 0 {
		goto af
	}
	lg = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if lg == 1 {
		goto ex
	}
	u1 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = u1
	u2 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = u2
	Fn1523(m, b+6976, b+816)
	a = m.M
	lh = m.ExcPending
	if lh != 0 {
		goto a
	}
	u3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = u3
	u4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(l6))) = u4
ex:
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = 1
	xT = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(l6))) = base.F64_add(xT, float64(-1))
	goto af
ev:
	e1 = float64(0)
	goto ew
bB:
	u6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = u6
	u7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = u7
	Fn2465(m, b+6976, b+800)
	a = m.M
	lk = m.ExcPending
	if lk != 0 {
		goto a
	}
	u8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = u8
	u9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u9
	goto bC
ag:
	if ak != 72 {
		goto ey
	}
	if base.F64_gt(aa, float64(-1)) == 0 {
		goto aP
	}
	if base.F64_lt(aa, float64(4.294967296e+09)) == 0 {
		goto aP
	}
	R = base.I32_trunc_sat_f64_u(aa)
ez:
	if 2147483646 < uint32(R) {
		goto aQ
	}
	if base.F64_ne(aa, base.F64_convert_i32_u(R)) != 0 {
		goto aQ
	}
	xW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	bY = base.I32_trunc_sat_f64_u(xW)
	aV = P + bY
	ln = *(*int32)(unsafe.Add(a, uint32(aV)))
	if uint32(ln) <= uint32(R) {
		goto N
	}
	lo = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	if uint32(lo) <= uint32(R) {
		goto N
	}
	lp = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	X = *(*int64)(unsafe.Add(a, uint32(P+lp+R<<3)))
	if X == 0 {
		goto N
	}
	if 18444492273895866367 < uint64(X) {
		goto eA
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = X
O:
	ef = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ef
	vx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = vx
	if base.I32_wrap_i64(ef) != 0 {
		goto eB
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3920)) = base.F64_convert_i32_u(bY)
	eg = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = eg
	vy = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = vy
	Fn2157(m, b+6976, b+560, R)
	a = m.M
	lt = m.ExcPending
	if lt != 0 {
		goto a
	}
	vz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = vz
	vA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = vA
eB:
	vB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = vB
	vC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = vC
P:
	eh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = eh
	vD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = vD
	ae = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	ei = ae & -129
	ab = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	if eh&4294967167 != 67 {
		goto eC
	}
	if ei != 67 {
		goto aR
	}
	D = base.I32_trunc_sat_f64_u(ab)
	lu = *(*int32)(unsafe.Add(a, _consts[55]))
	if lu != D {
		goto eD
	}
	lv = 0
	*(*int32)(unsafe.Add(a, _consts[56])) = lv
eD:
	lw = *(*int32)(unsafe.Add(a, _consts[57]))
	if lw != D {
		goto eE
	}
	lx = 0
	*(*int32)(unsafe.Add(a, _consts[58])) = lx
eE:
	ly = *(*int32)(unsafe.Add(a, _consts[59]))
	if ly != D {
		goto eF
	}
	lz = 0
	*(*int32)(unsafe.Add(a, _consts[60])) = lz
eF:
	lA = *(*int32)(unsafe.Add(a, _consts[61]))
	if lA != D {
		goto eG
	}
	lB = 0
	*(*int32)(unsafe.Add(a, _consts[62])) = lB
eG:
	lC = *(*int32)(unsafe.Add(a, _consts[63]))
	if lC != D {
		goto eH
	}
	lD = 0
	*(*int32)(unsafe.Add(a, _consts[64])) = lD
eH:
	lE = *(*int32)(unsafe.Add(a, _consts[65]))
	if lE != D {
		goto eI
	}
	lF = 0
	*(*int32)(unsafe.Add(a, _consts[66])) = lF
eI:
	lG = *(*int32)(unsafe.Add(a, _consts[67]))
	if lG != D {
		goto eJ
	}
	lH = 0
	*(*int32)(unsafe.Add(a, _consts[68])) = lH
eJ:
	lI = *(*int32)(unsafe.Add(a, _consts[69]))
	if lI != D {
		goto aR
	}
	lJ = 0
	*(*int32)(unsafe.Add(a, _consts[70])) = lJ
aR:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ab
	vE = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = vE
	vF = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = vF
	Fn568(m, b+6976, b+416)
	a = m.M
	lK = m.ExcPending
	if lK != 0 {
		goto a
	}
	vG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = vG
	vH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = vH
	vI = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if vI == 1 {
		bZ = l6
		goto eK
	}
	vJ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = vJ
	vK = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = vK
	Fn1523(m, b+6976, b+400)
	a = m.M
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
	bZ = b + 6976
eK:
	e2 = *(*float64)(unsafe.Add(a, uint32(bZ)))
	e3 = base.F64_sub(float64(120), base.F64_add(e2, e2))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = e3
	vL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = vL
	vM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = vM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = 1
	Fn570(m, b+4688, l2, b+384, e3)
	a = m.M
	lM = m.ExcPending
	if lM != 0 {
		goto a
	}
	vN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	if vN != 1 {
		goto aS
	}
	vO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	if vO != 1 {
		goto aS
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = 1
	xX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	xY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = base.F64_add(xX, xY)
Q:
	wf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = wf
	wg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = wg
eL:
	es = 4684238942453628928
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = es
	et = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = et
	wh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = wh
	wi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = wi
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = et
	Fn1710(m, b+6976, b+304, b+288)
	a = m.M
	mh = m.ExcPending
	if mh != 0 {
		goto a
	}
	eu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = eu
	wj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = wj
	if ae != 1 {
		goto aT
	}
	if eu != 1 {
		goto aT
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = 1
	x1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = base.F64_add(ab, x1)
R:
	wq = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = wq
	x2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	e4 = base.F64_add(x2, float64(1))
	*(*float64)(unsafe.Add(a, uint32(l5))) = e4
	wr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = wr
	ws = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = ws
	wt = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = wt
	aa = e4
	goto bA
bD:
	vb = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = vb
	vc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = vc
	vd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = vd
	ve = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ve
	ll = Fn3800(m, b+784, b+768)
	a = m.M
	lm = m.ExcPending
	if lm != 0 {
		goto a
	}
	if ll != -1 {
		goto bE
	}
	goto ag
N:
	ee = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = ee
	goto O
ey:
	if ak&-129 != 67 {
		goto eM
	}
	vl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = vl
	vm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = vm
	vn = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = vn
	vo = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = vo
	Fn1679(m, b+6976, b+624, b+608)
	a = m.M
	lr = m.ExcPending
	if lr != 0 {
		goto a
	}
	vp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = vp
	vq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = vq
	goto P
aP:
	if base.F64_gt(aa, float64(0)) != 0 {
		goto eN
	}
	bX = 0
eO:
	R = bX
	goto ez
eN:
	bX = -1
	goto eO
aQ:
	vf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = vf
	vg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = vg
	vh = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = vh
	vi = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = vi
	Fn2471(m, b+6976, b+592, b+576)
	a = m.M
	lq = m.ExcPending
	if lq != 0 {
		goto a
	}
	vj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = vj
	vk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = vk
	goto P
eA:
	if X&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(X)), float64(2.251799813685248e+15))
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = int64(uint64(X)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = base.F64_convert_i32_u(base.I32_wrap_i64(X))
	goto O
eM:
	vr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = vr
	vs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = vs
	vt = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = vt
	vu = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = vu
	Fn2471(m, b+6976, b+656, b+640)
	a = m.M
	ls = m.ExcPending
	if ls != 0 {
		goto a
	}
	vv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = vv
	vw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = vw
	goto P
eC:
	if ei != 67 {
		goto aU
	}
	E = base.I32_trunc_sat_f64_u(ab)
	lP = *(*int32)(unsafe.Add(a, _consts[55]))
	if lP != E {
		goto eP
	}
	lQ = 0
	*(*int32)(unsafe.Add(a, _consts[56])) = lQ
eP:
	lR = *(*int32)(unsafe.Add(a, _consts[57]))
	if lR != E {
		goto eQ
	}
	lS = 0
	*(*int32)(unsafe.Add(a, _consts[58])) = lS
eQ:
	lT = *(*int32)(unsafe.Add(a, _consts[59]))
	if lT != E {
		goto eR
	}
	lU = 0
	*(*int32)(unsafe.Add(a, _consts[60])) = lU
eR:
	lV = *(*int32)(unsafe.Add(a, _consts[61]))
	if lV != E {
		goto eS
	}
	lW = 0
	*(*int32)(unsafe.Add(a, _consts[62])) = lW
eS:
	lX = *(*int32)(unsafe.Add(a, _consts[63]))
	if lX != E {
		goto eT
	}
	lY = 0
	*(*int32)(unsafe.Add(a, _consts[64])) = lY
eT:
	lZ = *(*int32)(unsafe.Add(a, _consts[65]))
	if lZ != E {
		goto eU
	}
	l7 = 0
	*(*int32)(unsafe.Add(a, _consts[66])) = l7
eU:
	l8 = *(*int32)(unsafe.Add(a, _consts[67]))
	if l8 != E {
		goto eV
	}
	l9 = 0
	*(*int32)(unsafe.Add(a, _consts[68])) = l9
eV:
	ma = *(*int32)(unsafe.Add(a, _consts[69]))
	if ma != E {
		goto aU
	}
	mb = 0
	*(*int32)(unsafe.Add(a, _consts[70])) = mb
aU:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ab
	vY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = vY
	vZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = vZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ae
	Fn3806(m, b+6976, b+544, 86568, 1180592)
	a = m.M
	mc = m.ExcPending
	if mc != 0 {
		goto a
	}
	em = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = en
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = en
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = em
	v0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = v0
	v1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = v1
	Fn3806(m, b+6976, b+528, 85032, 1180664)
	a = m.M
	md = m.ExcPending
	if md != 0 {
		goto a
	}
	eo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = eo
	v2 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = v2
	v3 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = v3
	Fn568(m, b+6976, b+512)
	a = m.M
	me = m.ExcPending
	if me != 0 {
		goto a
	}
	eq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = er
	v4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = v4
	v5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = v5
	v6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = v6
	v7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = v7
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = eq
	Fn575(m, b+4640, l2, b+496, b+480, b+464)
	a = m.M
	mf = m.ExcPending
	if mf != 0 {
		goto a
	}
	if ae != 1 {
		goto aV
	}
	v8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	if v8 != 1 {
		goto aV
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = 1
	x0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = base.F64_add(ab, x0)
	goto R
aS:
	vP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = vP
	vQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = vQ
	vR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = vR
	vS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = vS
	Fn1974(m, b+6976, b+368, b+352)
	a = m.M
	lN = m.ExcPending
	if lN != 0 {
		goto a
	}
	ej = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ej
	vT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = vT
	aW = base.I32_wrap_i64(ej)
	if aW < 6 {
		goto Q
	}
	xZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	if base.B2i32(aW == 7)&base.B2i32(base.I32_trunc_sat_f64_u(xZ) == 0) != 0 {
		goto Q
	}
	if aW|128 == 195 {
		goto Q
	}
	ek = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = ek
	el = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = el
	vU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = vU
	vV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = vV
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = el
	Fn1765(m, b+6976, b+336, b+320)
	a = m.M
	lO = m.ExcPending
	if lO != 0 {
		goto a
	}
	vW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = vW
	vX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = vX
	goto eL
aV:
	v9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = v9
	wa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = wa
	wb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = wb
	wc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = wc
	Fn1974(m, b+6976, b+448, b+432)
	a = m.M
	mg = m.ExcPending
	if mg != 0 {
		goto a
	}
	wd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = wd
	we = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = we
	goto R
aT:
	wk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = wk
	wl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = wl
	wm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = wm
	wn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = wn
	Fn1974(m, b+6976, b+272, b+256)
	a = m.M
	mi = m.ExcPending
	if mi != 0 {
		goto a
	}
	wo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = wo
	wp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = wp
	goto R
bF:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ar
	if ar != 1 {
		goto ah
	}
	wu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if wu != 1 {
		goto ah
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 1
	x3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = base.F64_add(aw, x3)
	goto bO
bP:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = as
	if as != 1 {
		goto ai
	}
	wB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	if wB != 1 {
		goto ai
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = 1
	x4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = base.F64_add(ax, x4)
	goto bY
bZ:
	wO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = wO
	wP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = wP
	goto m
}
func Fn1371(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var ht, b, hu, hv, hw, hx, hy, bu, bv, bw, hz, f, c, ay, hA, hB int32
	var az, hC, hD, bx, hE, hF, by, hG, aA, hH, hI, hJ, hK, bz, hL, hM int32
	var hN, hO, aB, hP, hQ, hR, bA, bB, bC, hS, hT, hU, hV, bD, bE, bF int32
	var hW, hX, hY, bG, bH, aC, aa, hZ, h0, h1, h2, l, h3, bI, ab, bJ int32
	var h4, bK, k, h5, bL, h6, h7, h8, h9, ia, bM, bN, aD, ac, ib, ic int32
	var id, ie, n, ig, bO, ad, bP, ih, ii, ij, ik, il, im, aE, in, io int32
	var ip, iq, ir, is, aF, it, iu, iv, iw, ix, iy, iz, aG, iA, iB, iC int32
	var bQ, bR, bS, bT, bU, iD, iE, bV, bW, bX, iF, iG, iH, bY, bZ, b0 int32
	var iI, iJ, ae, b1, b2, iK, b3, af, iL, b4, iM, iN, iO, iP, iQ, ag int32
	var b5, iR, ah, iS, b6, iT, iU, iV, iW, iX, iY, iZ, i0, i1, b7, b8 int32
	var b9, i2, i3, ca, cb, cc, i4, cd, ce, cf, i5, i6, cg, ch, ci, cj int32
	var ck, i7, i8, i9, ja, jb, ai, aj, cl, jc, cm, aH, jd, je, jf, jg int32
	var jh, ji, ak, jj, cn, jk, jl, jm, jn, aI, co, cp, aJ, al, jo, jp int32
	var jq, jr, o, js, cq, am, cr, jt, ju, jv, jw, cs, ct, cu, aK, an int32
	var jx, jy, jz, Q, ao, cv, jA, jB, jC, ap, aq, cw, jD, cx, aL, jE int32
	var jF, jG, aM, jH, jI, jJ, jK, jL, cy, jM, jN, jO, cz, cA, cB, jP int32
	var jQ, cC, cD, cE, jR, cF, cG, cH, jS, jT, cI, cJ, cK, cL, cM, jU int32
	var jV, jW, jX, jY, jZ, cN, j0, j1, j2, cO, cP, cQ, cR, j3, cS, j4 int32
	var j5, j6, cT, j7, j8, j9, ar, ka, kb, cU, cV, cW, kc, kd, cX, cY int32
	var cZ, ke, c0, c1, c2, kf, kg, c3, c4, c5, c6, c7, kh, ki, kj, kk int32
	var c8, c9, kl, km, kn, ko, kp, kq, kr, ks, kt, ku, da, kv, kw, aN int32
	var kx, ky, db, dc, dd, kz, kA, kB, de, df, dg, kC, kD, as, dh, kE int32
	var kF, kG, di, dj, dk, kH, kI, kJ, kK, dl, dm, aO, at, kL, kM, kN int32
	var kO, p, kP, dn, au, do, kQ, kR, kS, kT, kU int32
	var d, dp, dq, kV, kW, kX, kY, kZ, dr, k0, k1, k2, k3, k4, k5, k6 int64
	var k7, k8, ds, k9, la, lb, lc, ld, le, dt, lf, lg, lh, li, lj, lk int64
	var ll, aP, du, dv, dw, lm, ln, lo, lp, lq, lr, ls, lt, dx, lu, dy int64
	var lv, aQ, lw, lx, R, ly, dz, lz, lA, dA, dB, lB, lC, dC, lD, lE int64
	var dD, lF, dE, dF, lG, lH, lI, lJ, dG, lK, lL, dH, lM, lN, lO, dI int64
	var lP, lQ, lR, lS, lT, dJ, lU, lV, lW, dK, dL, lX, lY, dM, lZ, l7 int64
	var l8, dN, l9, ma, mb, mc, md, dO, dP, dQ, dR, me, mf, dS, dT, dU int64
	var dV, dW, mg, mh, dX, dY, mi, mj, mk, ml, mm, mn, mo, mp, mq, mr int64
	var ms, dZ, d0, mt, mu, mv, mw, mx, my, d1, d2, d3, d4, d5, mz, mA int64
	var mB, mC, mD, mE, mF, mG, mH, mI, mJ, d6, mK, mL, mM, mN, mO, mP int64
	var mQ, mR, d7, d8, mS, mT, d9, mU, ea, eb, mV, mW, mX, mY, mZ, m0 int64
	var ec, ed, m1, m2, ee, ef, g, m3, m4, m5, m6, m7, m8, m9, na, nb int64
	var nc, eg, eh, nd, aR, ei, ej, ne, nf, ng, nh, ni, ek, el, em, en int64
	var eo, ep, nj, nk, nl, nm, nn, no, np, nq, nr, ns, nt, nu, nv, eq int64
	var nw, nx, er, ny, nz, nA, es, nB, nC, nD, et, eu, ev, ew, nE, nF int64
	var ex, nG, nH, nI, ey, nJ, nK, nL, nM, nN, nO, nP, nQ, nR, ez, nS int64
	var nT, nU, nV, nW, nX, nY, eA, nZ, n0, n1, h, eB, eC, n2, n3, n4 int64
	var n5, n6, n7, n8, n9, eD, oa, ob, oc, od, oe, of, og, eE, oh, oi int64
	var oj, i, eF, eG, ok, ol, eH, eI, om, on, oo, op, oq, or, eJ, eK int64
	var aS, eL, eM, os, ot, eN, ou, ov, ow, eO, ox, oy, oz, oA, oB, oC int64
	var eP, oD, oE, oF, oG, eQ, eR, oH, oI, eS, oJ, oK, oL, eT, oM, oN int64
	var oO, oP, oQ, oR, oS, oT, oU, oV, oW, oX, oY, oZ, o0, o1, o2, o3 int64
	var o4, o5, o6, o7, o8, eU, o9, pa, pb, pc, pd, pe, pf, pg, ph, eV int64
	var pi, pj, pk, j, eW, eX, pl, pm, eY, eZ, pn, po, e0, pp, pq, e1 int64
	var e2, e3, pr, ps, pt, pu, pv, pw, px, e4, py, pz, pA, pB, pC, pD int64
	var pE, e5, e6, e7, e8, pF, pG, pH, pI, pJ, pK, e9, pL, pM, pN, pO int64
	var fa, pP, pQ, pR, pS, pT, pU, pV, pW, pX, pY, q, pZ, p0, p1, fb int64
	var p2, fc, fd, p3, p4, fe, p5, p6, p7, ff, fg, p8, p9, fh, qa, qb int64
	var qc, fi, qd, qe, qf, qg, qh, qi, fj, qj, qk, ql, qm, fk, fl, qn int64
	var qo, fm, qp, qq, qr, fn, qs, qt, qu, qv, qw, qx, qy, fo, fp, qz int64
	var qA, qB, qC, qD, qE, qF, qG, qH, qI, qJ, qK, fq, fr, qL, qM, fs int64
	var ft, fu, qN, qO, qP, qQ, qR, qS, qT, qU, qV, qW, qX, qY, qZ, fv int64
	var q0, q1, q2, q3, q4, q5, q6, fw, q7, q8, q9, ra, rb, aT, rc, rd int64
	var re, fx, rf, rg, fy, fz, rh, ri, fA, rj, rk, rl, fB, rm, rn, ro int64
	var rp, rq, rr, fC, rs, rt, ru, rv, fD, fE, rw, rx, fF, ry, rz, rA int64
	var fG, rB, rC, rD, rE, rF, rG, rH, fH, rI, rJ, rK, rL, rM, rN, rO int64
	var rP, rQ, rR, rS, rT, fI, rU, rV, rW, rX, rY, aU, fJ, rZ, r0, r1 int64
	var r2, fK, fL, fM, r3, r4, aV, r5, r6, r7, r8, r9, sa, sb, fN, fO int64
	var sc, sd, se, sf, sg, fP, sh, si, sj, sk, sl, fQ, fR, sm, sn, so int64
	var sp, sq, fS, sr, ss, st, su, sv, sw, sx, sy, sz, sA, sB, fT, sC int64
	var sD, sE, sF, fU, fV, sG, sH, sI, sJ, sK, fW, sL, sM, sN, sO, sP int64
	var fX, sQ, sR, sS, sT, sU, sV, sW, sX, sY, fY, fZ, f0, f1, f2, sZ int64
	var s0, s1, s2, s3, s4, s5, s6, s7, s8, s9, ta, tb int64
	var r, f3, aW, f4, e, tc, f5, f6, td, aX, f7, aY, te, f8, tf, f9 float64
	var ga, tg, th, aZ, ti, s, gb, a0, gc, tj, t, gd, a1, ge, tk, tl float64
	var tm, tn, gf, to, a2, gg, tp, tq, tr, u, gh, a3, gi, v, gj, a4 float64
	var gk, w, gl, a5, gm, S, av, gn, gp, gq, gr, ts, tt, a6, gs, tu float64
	var tv, x, gt, a7, gu, y, gv, a8, gw, gx, T, gy, a9, gz, z, A float64
	var gA, ba, gB, gC, bb, gD, U, V, gE, gF, gG, gH, gI, tw, tx, aw float64
	var gJ, ty, W, X, gK, gL, gM, tz, ax, tA, B, C, gN, bc, gO, D float64
	var gP, bd, gQ, gR, Y, gS, be, gT, E, F, gU, bf, gV, gW, bg, gX float64
	var G, gY, bh, gZ, g0, bi, tB, g1, bj, g2, g3, g4, H, g5, bk, g6 float64
	var I, g7, bl, g8, g9, Z, ha, bm, hb, J, K, hc, bn, hd, he, bo float64
	var hf, hg, bp, hh, tC, tD, tE, hi, tF, tG, hj, hk, hl, L, hm, bq float64
	var hn, N, ho, br, hp, bs, hq, O, hr, bt, hs, tH, P float64
	_, _, _, _, _ = hL, iK, jc, jD, jH
	ht = m.G0
	b = ht - 7776
	m.G0 = b
	if 33030144 <= uint32(b+5696) {
		goto v
	}
	hu = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(hu-(b+5696)) < 131073 {
		goto v
	}
	Fn1427(m, b+5696)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
v:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = d
	hw = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if hw == 0 {
		goto M
	}
	dp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = dp
	dq = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = dq
	kV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = kW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = dp
	Fn1777(m, b+5664, b+4240, b+4224, -1554927784)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	kX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	if kX == 1 {
		bu = b + 5664
		goto N
	}
	kY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = kZ
	Fn1523(m, b+7760, b+4208)
	a = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	bu = b + 7760
N:
	r = *(*float64)(unsafe.Add(a, uint32(bu)))
	if base.F64_lt(base.F64_abs(r), float64(9.223372036854776e+18)) == 0 {
		goto O
	}
	bw = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(r))
P:
	dr = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = dr
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = base.F64_convert_i32_s(bw | 32768)
	k0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = k2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = dr
	Fn1559(m, b+5680, b+4192, 48512, b+4176, 1519136, 1)
	a = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = 37
	e = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = e
	f = *(*int32)(unsafe.Add(a, _consts[46]))
	c = f + l1
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1120)))
	tc = *(*float64)(unsafe.Add(a, uint32(c)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = tc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = base.I64_extend_i32_u(ay) & 255
	if 1 < uint32((ay+-1)&255) {
		goto Q
	}
	f5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	f6 = float64(0)
	if base.F64_gt(f5, f6)|base.F64_lt(f5, f6) == 1 {
		goto w
	}
l:
	ds = int64(*(*uint32)(unsafe.Add(a, uint32(l5)+8)))
	if ds != 7 {
		goto R
	}
	td = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(td) == 0 {
		goto m
	}
R:
	az = base.I32_wrap_i64(ds)
	if az != 33 {
		goto S
	}
	k9 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = k9
	la = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = la
	Fn1896(m, b+5360, b+4112)
	a = m.M
	lb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = lc
	hC = Fn3786(m, b+4096, 26712, 6)
	a = m.M
	aX = base.F64_convert_i32_s(hC)
T:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = aX
	if base.F64_eq(aX, float64(0)) != 0 {
		goto m
	}
	ld = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = ld
	le = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = le
	Fn3806(m, b+7760, b+4080, 47120, 1519208)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	dt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = dt
	lf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = lf
	bx = base.I32_wrap_i64(dt)
	if bx != 33 {
		goto U
	}
	lg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = lh
	Fn1896(m, b+5344, b+4064)
	a = m.M
	li = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = lj
	hE = Fn3786(m, b+4048, 26696, 8)
	a = m.M
	aY = base.F64_convert_i32_s(hE)
V:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = aY
	if base.F64_eq(aY, float64(0)) != 0 {
		goto m
	}
	lk = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = lk
	ll = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = ll
	Fn3806(m, b+7760, b+4032, 147936, 1519280)
	a = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = aP
	du = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = du
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = aP
	*(*int64)(unsafe.Add(a, uint32(l3))) = du
	if base.I32_wrap_i64(aP) == 7 {
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = 4607182418800017408
X:
	dv = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = dv
	dw = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = dw
	lm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = lm
	ln = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = ln
	lo = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = lo
	lp = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = lp
	lq = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	lr = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = lr
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = lq
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = dw
	Fn1104(m, b+7760, l1, b+4016, b+4000, b+3984, b+3968)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
Y:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = e
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3600)))
	tf = *(*float64)(unsafe.Add(a, uint32(c)+3592))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = tf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = base.I64_extend_i32_u(aA) & 255
	if 1 < uint32((aA+-1)&255) {
		goto Z
	}
	f9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	ga = float64(0)
	if base.F64_gt(f9, ga)|base.F64_lt(f9, ga) == 1 {
		goto x
	}
n:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = e
	dx = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[177]))))
	tg = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[178])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = tg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = dx
	lu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = lu
	Fn3806(m, b+5648, b+3936, 91560, 1523672)
	a = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = dy
	lv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(l4))) = lv
	aQ = dy & 4294967295
	if aQ != 7 {
		goto aa
	}
	th = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(th) == 0 {
		goto ab
	}
aa:
	lw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = lw
	lx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = lx
	Fn3806(m, b+7760, b+3920, 86328, 1523744)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = R
	ly = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = ly
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	if R != 1 {
		goto ac
	}
	if base.F64_eq(aZ, float64(31)) != 0 {
		goto g
	}
	if base.F64_ne(aZ, float64(13)) != 0 {
		goto o
	}
g:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = e
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))))
	if kr != 7 {
		goto y
	}
	tD = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[180])))
	if base.I32_trunc_sat_f64_u(tD) != 0 {
		goto y
	}
	Fn665(m, b+7760, l1)
	a = m.M
	ks = m.ExcPending
	if ks != 0 {
		goto a
	}
	rZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = rZ
	r0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = r0
ad:
	if aQ == 0 {
		goto ae
	}
	fN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = fN
	fO = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = fO
	sc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = sc
	sd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = sd
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = fO
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = fN
	Fn1777(m, b+5616, b+2960, b+2944, -1554927784)
	a = m.M
	kx = m.ExcPending
	if kx != 0 {
		goto a
	}
	se = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	if se == 1 {
		db = b + 5616
		goto af
	}
	sf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = sf
	sg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = sg
	Fn1523(m, b+7744, b+2928)
	a = m.M
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	db = b + 7744
af:
	L = *(*float64)(unsafe.Add(a, uint32(db)))
	if base.F64_lt(base.F64_abs(L), float64(9.223372036854776e+18)) == 0 {
		goto ag
	}
	dd = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(L))
ah:
	fP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = fP
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = base.F64_convert_i32_s(dd & -257)
	sh = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = sh
	si = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = si
	sj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = sj
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = fP
	Fn1559(m, b+7760, b+2912, 48512, b+2896, 1523960, 1)
	a = m.M
	kz = m.ExcPending
	if kz != 0 {
		goto a
	}
	sk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = sk
	sl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = sl
	fQ = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = fQ
	fR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = fR
	sm = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = sm
	sn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = sn
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = fQ
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = fR
	Fn1777(m, b+5600, b+2880, b+2864, -1554927784)
	a = m.M
	kA = m.ExcPending
	if kA != 0 {
		goto a
	}
	so = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139])))
	if so == 1 {
		de = b + 5600
		goto ai
	}
	sp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = sp
	sq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = sq
	Fn1523(m, b+7744, b+2848)
	a = m.M
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
	de = b + 7744
ai:
	N = *(*float64)(unsafe.Add(a, uint32(de)))
	if base.F64_lt(base.F64_abs(N), float64(9.223372036854776e+18)) == 0 {
		goto aj
	}
	dg = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(N))
ak:
	fS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187]))) = fS
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = base.F64_convert_i32_s(dg | 65536)
	sr = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = sr
	ss = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = ss
	st = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = st
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = fS
	Fn1559(m, b+7760, b+2832, 48512, b+2816, 1524032, 1)
	a = m.M
	kC = m.ExcPending
	if kC != 0 {
		goto a
	}
	su = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = su
	sv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = sv
	sw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = sw
	sx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = sx
	sy = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = sy
	sz = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = sz
	Fn1559(m, b+7760, b+2800, 148216, b+2784, 1524104, 1)
	a = m.M
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	sA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = sA
	sB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = sB
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))) = 37
	bs = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[188])))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[189]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = base.I64_extend_i32_u(as)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = bs
	hq = *(*float64)(unsafe.Add(a, uint32(l5)))
	fT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if fT != 1 {
		goto al
	}
	if as != 1 {
		goto d
	}
	if base.F64_ne(hq, bs) != 0 {
		goto d
	}
z:
	fU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = fU
	fV = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = fV
	sG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = sG
	sH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = sH
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = fV
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = fU
	Fn1777(m, b+5552, b+2736, b+2720, -1554927784)
	a = m.M
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	sI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	if sI == 1 {
		di = b + 5552
		goto am
	}
	sJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = sJ
	sK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = sK
	Fn1523(m, b+7760, b+2704)
	a = m.M
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
	di = b + 7760
am:
	O = *(*float64)(unsafe.Add(a, uint32(di)))
	if base.F64_lt(base.F64_abs(O), float64(9.223372036854776e+18)) == 0 {
		goto an
	}
	dk = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(O))
ao:
	fW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = fW
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[190]))) = base.F64_convert_i32_s(dk | 16384)
	sL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = sL
	sM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = sM
	sN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[190])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = sN
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = fW
	Fn1559(m, b+5568, b+2688, 48512, b+2672, 1524176, 1)
	a = m.M
	kH = m.ExcPending
	if kH != 0 {
		goto a
	}
b:
	P = float64(0)
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = P
	m.G0 = b + 7776
	return
a:
	return
ap:
	Fn3694(m, 42, 85048)
	a = m.M
	kU = m.ExcPending
	if kU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	pd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = pd
	pe = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = pe
	Fn1511(m, b+7760, 2)
	a = m.M
	pf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = pf
	pg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = pg
	tw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	ak = f + base.I32_trunc_sat_f64_u(tw)
	tx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*float64)(unsafe.Add(a, uint32(ak)+24)) = tx
	ph = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*uint8)(unsafe.Add(a, uint32(ak)+16)) = uint8(ph)
	jj = 1
	*(*uint16)(unsafe.Add(a, uint32(ak))) = uint16(jj)
	cn = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[191])))
	if cn != 0 {
		goto aq
	}
	jk = Fn3774(m, 211544)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = base.F64_convert_i32_u(jk)
	eV = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = eV
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = eV
	pi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = pi
	pj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = pj
	pk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = pk
	Fn2020(m, b+7760, b+1312, 1082960, b+1296)
	a = m.M
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
ar:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = j
	eW = 4686503936406847488
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = eW
	eX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = eX
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = eW
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = eX
	pl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = pl
	pm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = pm
	Fn1509(m, b+7760, b+1280, b+1264, b+1248, b+1232)
	a = m.M
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	eY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = eZ
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = eZ
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = eY
	pn = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = pn
	po = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = po
	Fn235(m, b+5408, l1, b+1216, b+1200)
	a = m.M
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = e
	aw = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[192])))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[193]))))
	e0 = base.I64_extend_i32_u(aI)
	if aI != 7 {
		goto as
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = e
	if base.I32_trunc_sat_f64_u(aw) == 0 {
		goto at
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = e0
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = aw
au:
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = e6
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = e6
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = e5
	Fn3806(m, b+5456, b+1072, 88560, 1696544)
	a = m.M
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = e8
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = e8
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = e7
	pF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = pF
	pG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = pG
	pH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = pH
	pI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = pI
	Fn2464(m, b+7760, b+1056, b+1040, b+1024)
	a = m.M
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
	pJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = pJ
	pK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = pK
A:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = e
	e9 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = e9
	W = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[194])))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[195]))))
	X = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[196])))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[197]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198]))) = base.I64_extend_i32_u(aq)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))) = X
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = base.I64_extend_i32_u(ap) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = W
	if aq != 1 {
		goto av
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = 2
	cw = base.B2i32(ap&255 != 1) | base.F64_ne(X, W)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = base.F64_convert_i32_u(cw)
	if cw != 0 {
		goto h
	}
i:
	jE = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if jE != 7 {
		goto B
	}
	tz = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(tz) != 0 {
		goto B
	}
	P = float64(1)
	goto e
aw:
	Fn3694(m, 42, 85048)
	a = m.M
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	Fn3694(m, 42, 85048)
	a = m.M
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	Fn3694(m, 42, 85048)
	a = m.M
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
az:
	Fn3694(m, 42, 85048)
	a = m.M
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	Fn3694(m, 42, 85048)
	a = m.M
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	Fn3694(m, 42, 85048)
	a = m.M
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	if 9218868437227405311 < base.I64_reinterpret_f64(r)&9223372036854775807 {
		bv = 0
		goto aB
	}
	f3 = float64(4.294967296e+09)
	aW = base.F64_copysign(base.F64_sub(r, base.F64_mul(base.F64_trunc(base.F64_mul(r, float64(2.3283064365386963e-10))), f3)), r)
	if base.F64_lt(aW, float64(0)) != 0 {
		goto aC
	}
	f4 = aW
aD:
	bv = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f4))
aB:
	bw = bv
	goto P
aC:
	f4 = base.F64_add(aW, f3)
	goto aD
w:
	k5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = k5
	k6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = k6
	k7 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = k7
	k8 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = k8
	Fn251(m, b+7760, l1, b+4144, b+4128)
	a = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	goto l
Q:
	if ay&255 == 0 {
		goto l
	}
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = k3
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = k4
	hA = Fn3680(m, b+4160)
	a = m.M
	if hA == 0 {
		goto l
	}
	goto w
m:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = e
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3600)))
	a2 = *(*float64)(unsafe.Add(a, uint32(c)+3592))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = base.I64_extend_i32_u(aF) & 255
	if 1 < uint32((aF+-1)&255) {
		goto aE
	}
	gg = float64(0)
	if base.F64_gt(a2, gg)|base.F64_lt(a2, gg) == 1 {
		goto C
	}
	goto p
S:
	aX = base.F64_convert_i32_u(base.B2i32(2 < uint32(az&-5)) & base.B2i32(az&-129 != 67))
	goto T
U:
	if bx == 6 {
		goto aF
	}
	f7 = float64(0)
aG:
	aY = f7
	goto V
aF:
	f7 = float64(1)
	goto aG
W:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = 2
	te = *(*float64)(unsafe.Add(a, uint32(l3)))
	by = base.I32_trunc_sat_f64_u(te)
	if by != 0 {
		goto aH
	}
	f8 = float64(0)
aI:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = f8
	if by == 0 {
		goto Y
	}
	goto X
aH:
	f8 = float64(1)
	goto aI
x:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = e
	hI = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+3648)) = uint8(hI)
	*(*int64)(unsafe.Add(a, uint32(c)+3640)) = 4607182418800017408
	goto n
Z:
	if aA&255 == 0 {
		goto n
	}
	ls = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = lt
	hH = Fn3680(m, b+3952)
	a = m.M
	if hH == 0 {
		goto n
	}
	goto x
ab:
	m5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = m5
	m6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = m6
	m7 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = m7
	m8 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = m8
	m9 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = m9
	na = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = na
	Fn265(m, b+7760, l1, b+2464, b+2448, b+2432)
	a = m.M
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	Fn665(m, b+7760, l1)
	a = m.M
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	goto b
o:
	dz = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200]))) = dz
	lz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = lz
	lA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = lA
	dA = 4626041242239631360
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[201]))) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = dz
	hM = Fn3804(m, b+3904, b+3888)
	a = m.M
	if hM != 0 {
		goto g
	}
	dB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[202]))) = dB
	lB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = lB
	lC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = lC
	dC = 4626885667169763328
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203]))) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = dB
	hN = Fn3804(m, b+3872, b+3856)
	a = m.M
	if hN != 0 {
		goto aJ
	}
	lD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = lE
	Fn3806(m, b+7760, b+3248, 86328, 1525544)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = dD
	lF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = lF
	aB = base.I32_wrap_i64(dD)
	if aB < 6 {
		goto q
	}
	ti = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	if base.B2i32(aB == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ti) == 0) != 0 {
		goto q
	}
	if aB|128 == 195 {
		goto q
	}
	dE = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = dE
	dF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = dF
	lG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = lG
	lH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = lH
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = dF
	Fn1765(m, b+7760, b+3232, b+3216)
	a = m.M
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	lI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = lJ
aK:
	d7 = 4685160058319798272
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = d7
	d8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[207]))) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = d8
	mS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = mS
	mT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = mT
	Fn1710(m, b+7760, b+3200, b+3184)
	a = m.M
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = d9
	mU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = mU
	aE = base.I32_wrap_i64(d9)
	if aE < 6 {
		goto r
	}
	to = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	if base.B2i32(aE == 7)&base.B2i32(base.I32_trunc_sat_f64_u(to) == 0) != 0 {
		goto r
	}
	if aE|128 == 195 {
		goto r
	}
	ea = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = ea
	eb = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = eb
	mV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = mV
	mW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = mW
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = ea
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = eb
	Fn1765(m, b+7760, b+3168, b+3152)
	a = m.M
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	mX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = mX
	mY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = mY
aL:
	ec = 4685161432709332992
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = ec
	ed = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = ed
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = m1
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = m2
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = ed
	Fn1710(m, b+7760, b+3136, b+3120)
	a = m.M
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	ee = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = ef
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = g
	Fn1509(m, b+4864, b+3104, b+3088, b+3072, b+3056)
	a = m.M
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = m3
	m4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = m4
	Fn3692(m, b+3040)
	a = m.M
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	bz = base.I32_trunc_sat_f64_u(aZ)
	hL = base.B2i32(base.I32_wrap_i64(R) != 1)
	if base.I32_wrap_i64(R) != 1 {
		goto aM
	}
	if bz == 31 {
		goto g
	}
aM:
	if base.I32_wrap_i64(R) != 1 {
		goto o
	}
	if bz == 13 {
		goto g
	}
	goto o
q:
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = mQ
	mR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = mR
	goto aK
aJ:
	if aQ == 0 {
		goto aA
	}
	dG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208]))) = dG
	lK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = lK
	lL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = lL
	dH = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209]))) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = dG
	Fn1777(m, b+5472, b+3840, b+3824, -1554927784)
	a = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	lM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	if lM == 1 {
		bA = b + 5472
		goto aN
	}
	lN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = lO
	Fn1523(m, b+7744, b+3808)
	a = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	bA = b + 7744
aN:
	s = *(*float64)(unsafe.Add(a, uint32(bA)))
	if base.F64_lt(base.F64_abs(s), float64(9.223372036854776e+18)) == 0 {
		goto aO
	}
	bC = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(s))
aP:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[210]))) = base.F64_convert_i32_s(bC | 65536)
	dI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211]))) = dI
	lP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = lP
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = lQ
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = dI
	lR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[210])))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = lR
	Fn1559(m, b+7760, b+3792, 48512, b+3776, 1525112, 1)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	lS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = lT
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = 37
	tj = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[188])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[212]))) = tj
	dJ = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[189]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[213]))) = dJ
	lU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	lV = *(*int64)(unsafe.Add(a, uint32(l5)))
	lW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = lW
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = lV
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = lU
	hT = Fn3804(m, b+3760, b+3744)
	a = m.M
	if hT == 0 {
		goto aQ
	}
	dK = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[214]))) = dK
	dL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215]))) = dL
	lX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = lX
	lY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = lY
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = dL
	Fn1777(m, b+7760, b+3728, b+3712, -1554927784)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	dM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = dM
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = lZ
	if dM == 1 {
		bD = b + 5472
		goto aR
	}
	l7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = l7
	l8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = l8
	Fn1523(m, b+7744, b+3696)
	a = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	bD = b + 7744
aR:
	t = *(*float64)(unsafe.Add(a, uint32(bD)))
	if base.F64_lt(base.F64_abs(t), float64(9.223372036854776e+18)) == 0 {
		goto aS
	}
	bF = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(t))
aT:
	dN = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[216]))) = dN
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[217]))) = base.F64_convert_i32_s(bF | 16384)
	l9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = l9
	ma = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = ma
	mb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = mb
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = dN
	Fn1559(m, b+7760, b+3680, 48512, b+3664, 1525184, 1)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	goto b
aO:
	if 9218868437227405311 < base.I64_reinterpret_f64(s)&9223372036854775807 {
		bB = 0
		goto aU
	}
	gb = float64(4.294967296e+09)
	a0 = base.F64_copysign(base.F64_sub(s, base.F64_mul(base.F64_trunc(base.F64_mul(s, float64(2.3283064365386963e-10))), gb)), s)
	if base.F64_lt(a0, float64(0)) != 0 {
		goto aV
	}
	gc = a0
aW:
	bB = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(gc))
aU:
	bC = bB
	goto aP
aV:
	gc = base.F64_add(a0, gb)
	goto aW
aQ:
	mc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = mc
	md = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = md
	Fn3806(m, b+7760, b+3648, 147224, 1525256)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	dO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = dP
	dQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[218]))) = dQ
	dR = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[219]))) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = dO
	hY = Fn3804(m, b+3632, b+3616)
	a = m.M
	if hY == 0 {
		goto aX
	}
	bG = int32(*(*uint8)(unsafe.Add(a, _consts[220])))
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(bG<<1)+uint32(_consts[221]))))
	aC = bG * 12
	aa = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[222])))
	hZ = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[223])))
	if uint32(hZ) <= uint32(aa) {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[222]))) = aa + bH
	h0 = *(*int32)(unsafe.Add(a, _consts[224]))
	h1 = 72
	*(*uint8)(unsafe.Add(a, uint32(h0+int32(uint32(aa)>>4)))) = uint8(h1)
	l = aa
aZ:
	h3 = 0
	bI = *(*int32)(unsafe.Add(a, _consts[46]))
	ab = bI + l
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = h3
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = 4
	bJ = l + 16
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = bJ
	*(*int32)(unsafe.Add(a, uint32(ab))) = 0
	base.MemoryFill(m, bI+bJ, int32(0), int32(32))
	me = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = me
	mf = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = mf
	Fn3768(m, l, 0, b+3600)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+l))) = 1
	dS = 4679808460349505536
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[225]))) = dS
	dT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[226]))) = dT
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = base.F64_convert_i32_u(l)
	dU = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))) = dU
	dV = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = dV
	dW = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = dT
	mg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = mg
	Fn2095(m, b+7760, b+3584, b+3568, b+3552)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	tk = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	mh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	bK = 3
	Fn1511(m, b+5568, bK)
	a = m.M
	tl = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	k = f + base.I32_trunc_sat_f64_u(tl)
	h5 = 1799
	*(*uint16)(unsafe.Add(a, uint32(k)+16)) = uint16(h5)
	*(*uint8)(unsafe.Add(a, uint32(k)+18)) = uint8(mh)
	dX = 0
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = dX
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = dX
	*(*float64)(unsafe.Add(a, uint32(k)+40)) = tk
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(bK)
	bL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[229])))
	if bL != 0 {
		goto a0
	}
	h6 = Fn3774(m, 210872)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = base.F64_convert_i32_u(h6)
	dY = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = dY
	mi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = mj
	mk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[230])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = mk
	Fn2020(m, b+7760, b+3536, 1082600, b+3520)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
a1:
	ml = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = ml
	mm = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = mm
	mn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = mn
	mo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = mo
	Fn1559(m, b+5552, b+3504, 147224, b+3488, 1525328, 1)
	a = m.M
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	mp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = mp
	mq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = mq
a2:
	mK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = mK
	mL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = mM
	mN = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = mN
	mO = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = mO
	mP = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = mP
	Fn265(m, b+7760, l1, b+3296, b+3280, b+3264)
	a = m.M
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	goto b
aS:
	if 9218868437227405311 < base.I64_reinterpret_f64(t)&9223372036854775807 {
		bE = 0
		goto a3
	}
	gd = float64(4.294967296e+09)
	a1 = base.F64_copysign(base.F64_sub(t, base.F64_mul(base.F64_trunc(base.F64_mul(t, float64(2.3283064365386963e-10))), gd)), t)
	if base.F64_lt(a1, float64(0)) != 0 {
		goto a4
	}
	ge = a1
a5:
	bE = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ge))
a3:
	bF = bE
	goto aT
a4:
	ge = base.F64_add(a1, gd)
	goto a5
aX:
	mr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = ms
	Fn3806(m, b+5584, b+3472, 172640, 1525400)
	a = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	dZ = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = dZ
	d0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = dZ
	mt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = mt
	mu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = mu
	ia = Fn3804(m, b+3456, b+3440)
	a = m.M
	if ia == 0 {
		goto a6
	}
	mv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = mv
	mw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = mw
	bM = int32(*(*uint8)(unsafe.Add(a, _consts[220])))
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(bM<<1)+uint32(_consts[221]))))
	aD = bM * 12
	ac = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[222])))
	ib = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[223])))
	if uint32(ib) <= uint32(ac) {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[222]))) = ac + bN
	ic = *(*int32)(unsafe.Add(a, _consts[224]))
	id = 72
	*(*uint8)(unsafe.Add(a, uint32(ic+int32(uint32(ac)>>4)))) = uint8(id)
	n = ac
a8:
	ig = 0
	bO = *(*int32)(unsafe.Add(a, _consts[46]))
	ad = bO + n
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = ig
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = 4
	bP = n + 16
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = bP
	*(*int32)(unsafe.Add(a, uint32(ad))) = 0
	base.MemoryFill(m, bO+bP, int32(0), int32(32))
	mx = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = mx
	my = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = my
	Fn3768(m, n, 0, b+3424)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+n))) = 1
	d1 = 4679808460349505536
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = d1
	d2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = d2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = base.F64_convert_i32_u(n)
	d3 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = d3
	d4 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = d4
	d5 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = d2
	mz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = mz
	Fn2095(m, b+5536, b+3408, b+3392, b+3376)
	a = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	ii = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	if ii == 0 {
		goto az
	}
	mA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = mA
	mB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = mB
	mC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = mC
	mD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = mD
	Fn1559(m, b+5520, b+3360, 172640, b+3344, 1525472, 1)
	a = m.M
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	mE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	tm = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	gf = tm
	d6 = mE
a9:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = d6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = gf
	goto a2
aY:
	h2 = Fn3696(m, bH, 72)
	a = m.M
	l = h2
	goto aZ
a0:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(bL)
	goto a1
a6:
	mF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = mF
	mG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = mG
	mH = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = mI
	Fn2492(m, b+7760, b+3328, b+3312)
	a = m.M
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	mJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	tn = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	gf = tn
	d6 = mJ
	goto a9
a7:
	ie = Fn3696(m, bN, 72)
	a = m.M
	n = ie
	goto a8
r:
	mZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = mZ
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = m0
	goto aL
C:
	eg = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = eg
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = e
	iu = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+3648)) = uint8(iu)
	*(*int64)(unsafe.Add(a, uint32(c)+3640)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = eg
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = e
	eh = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[177]))))
	tp = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[178])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = tp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = eh
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = eh
	nd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = nd
	Fn3806(m, b+7760, b+2400, 91560, 1525616)
	a = m.M
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = aR
	ei = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = ei
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = aR
	*(*int64)(unsafe.Add(a, uint32(l3))) = ei
	ej = aR & 4294967295
	if ej != 7 {
		goto ba
	}
	tq = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(tq) == 0 {
		goto bb
	}
ba:
	ne = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = ne
	nf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = nf
	Fn3806(m, b+5584, b+2384, 86328, 1525688)
	a = m.M
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	ng = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141])))
	if ng != 1 {
		goto D
	}
	tr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	if base.F64_ne(tr, float64(19)) != 0 {
		goto D
	}
	nh = *(*int64)(unsafe.Add(a, _consts[128]))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = nh
	ni = *(*int64)(unsafe.Add(a, _consts[127]))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = ni
	Fn3806(m, b+5568, b+2368, 84560, 1525760)
	a = m.M
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	ek = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = el
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = el
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = ek
	Fn3806(m, b+5536, b+2352, 84576, 1525832)
	a = m.M
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	em = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = en
	eo = 4686486893976616960
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = eo
	ep = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = en
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = em
	nj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = nj
	nk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = nk
	Fn2464(m, b+7760, b+2336, b+2320, b+2304)
	a = m.M
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
D:
	aG = base.I32_wrap_i64(ej)
	if aG != 9 {
		goto bc
	}
	nl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = nl
	nm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = nm
	Fn1996(m, b+7760, b+2272)
	a = m.M
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	nn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = nn
	no = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = no
bd:
	nt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	if nt == 1 {
		bQ = b + 5568
		goto be
	}
	nu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = nu
	nv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = nv
	Fn1523(m, b+7760, b+2256)
	a = m.M
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	bQ = b + 7760
be:
	u = *(*float64)(unsafe.Add(a, uint32(bQ)))
	if base.F64_lt(base.F64_abs(u), float64(9.223372036854776e+18)) == 0 {
		goto bf
	}
	bS = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(u))
bg:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = 2
	bT = int32(uint32(bS) >> 16)
	bU = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = base.F64_convert_i32_u((bT ^ -1) & bU)
	if bT&bU != 0 {
		goto bh
	}
	if aG == 0 {
		goto ay
	}
	eq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = eq
	nw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = nw
	nx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = nx
	er = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = er
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = eq
	Fn1777(m, b+5472, b+2240, b+2224, -1554927784)
	a = m.M
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	ny = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	if ny == 1 {
		bV = b + 5472
		goto bi
	}
	nz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = nz
	nA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = nA
	Fn1523(m, b+7744, b+2208)
	a = m.M
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	bV = b + 7744
bi:
	v = *(*float64)(unsafe.Add(a, uint32(bV)))
	if base.F64_lt(base.F64_abs(v), float64(9.223372036854776e+18)) == 0 {
		goto bj
	}
	bX = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(v))
bk:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = base.F64_convert_i32_s(bX | 256)
	es = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = es
	nB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = nB
	nC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = nC
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = es
	nD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = nD
	Fn1559(m, b+7760, b+2192, 48512, b+2176, 1525976, 1)
	a = m.M
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	et = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = et
bl:
	ev = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ev
	ew = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ew
	nE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = nE
	nF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = nF
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = ew
	Fn1777(m, b+7760, b+2160, b+2144, -1554927784)
	a = m.M
	iG = m.ExcPending
	if iG != 0 {
		goto a
	}
	ex = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = ex
	nG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = nG
	if ex == 1 {
		bY = b + 5472
		goto bm
	}
	nH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = nH
	nI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = nI
	Fn1523(m, b+7744, b+2128)
	a = m.M
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	bY = b + 7744
bm:
	w = *(*float64)(unsafe.Add(a, uint32(bY)))
	if base.F64_lt(base.F64_abs(w), float64(9.223372036854776e+18)) == 0 {
		goto bn
	}
	b0 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(w))
bo:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = base.F64_convert_i32_s(b0 | 65536)
	ey = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ey
	nJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = nJ
	nK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = nK
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = ey
	nL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = nL
	Fn1559(m, b+7760, b+2112, 48512, b+2096, 1526048, 1)
	a = m.M
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	nM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = nM
	nN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = nN
	nO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = nO
	nP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = nP
	nQ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = nQ
	nR = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = nR
	Fn1559(m, b+5520, b+2080, 148216, b+2064, 1526120, 1)
	a = m.M
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = 37
	S = *(*float64)(unsafe.Add(a, uint32(c)+3656))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3664)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = base.I64_extend_i32_u(ae)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = S
	av = *(*float64)(unsafe.Add(a, uint32(l5)))
	ez = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if ez != 1 {
		goto bp
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))) = 2
	b1 = base.B2i32(ae != 1) | base.F64_ne(av, S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = base.F64_convert_i32_u(b1)
	if b1 != 0 {
		goto j
	}
	goto b
aE:
	if aF&255 == 0 {
		goto p
	}
	nb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = nb
	nc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = nc
	it = Fn3680(m, b+2416)
	a = m.M
	if it == 0 {
		goto p
	}
	goto C
bb:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))) = 37
	a6 = *(*float64)(unsafe.Add(a, uint32(c)+3656))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3664)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = base.I64_extend_i32_u(ag)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = a6
	gs = *(*float64)(unsafe.Add(a, uint32(l5)))
	eD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if eD != 1 {
		goto bq
	}
	if ag != 1 {
		goto f
	}
	if base.F64_ne(gs, a6) != 0 {
		goto f
	}
s:
	oq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = oq
	or = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = or
	Fn3806(m, b+7760, b+1696, 91560, 1526192)
	a = m.M
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = eK
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = eK
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = eJ
	Fn3806(m, b+7760, b+1680, 147936, 1526264)
	a = m.M
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = aS
	eL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = eL
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = aS
	*(*int64)(unsafe.Add(a, uint32(l2))) = eL
	if base.I32_wrap_i64(aS) == 0 {
		goto aw
	}
	eM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = eM
	os = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = os
	ot = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = ot
	eN = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = eM
	Fn1777(m, b+5472, b+1664, b+1648, -1554927784)
	a = m.M
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	ou = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	if ou == 1 {
		b7 = b + 5472
		goto br
	}
	ov = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = ov
	ow = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = ow
	Fn1523(m, b+7744, b+1632)
	a = m.M
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	b7 = b + 7744
br:
	x = *(*float64)(unsafe.Add(a, uint32(b7)))
	if base.F64_lt(base.F64_abs(x), float64(9.223372036854776e+18)) == 0 {
		goto bs
	}
	b9 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(x))
bt:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = base.F64_convert_i32_s(b9 | 65536)
	eO = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = eO
	ox = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = ox
	oy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = oy
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = eO
	oz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = oz
	Fn1559(m, b+7760, b+1616, 48512, b+1600, 1526336, 1)
	a = m.M
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
	oA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = oA
	oB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = oB
	oC = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = oC
	eP = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = eP
	if eP == 1 {
		ca = b + 5520
		goto bu
	}
	oD = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = oD
	oE = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = oE
	Fn1523(m, b+7760, b+1584)
	a = m.M
	i3 = m.ExcPending
	if i3 != 0 {
		goto a
	}
	ca = b + 7760
bu:
	y = *(*float64)(unsafe.Add(a, uint32(ca)))
	if base.F64_lt(base.F64_abs(y), float64(9.223372036854776e+18)) == 0 {
		goto bv
	}
	cc = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(y))
bw:
	oF = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = oF
	oG = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = oG
	Fn1523(m, b+7744, b+1568)
	a = m.M
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	gx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[199])))
	T = base.F64_neg(gx)
	if base.F64_lt(base.F64_abs(gx), float64(9.223372036854776e+18)) == 0 {
		goto bx
	}
	ce = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(T))
by:
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = 1
	cf = ce & cc
	z = base.F64_convert_i32_s(cf)
	*(*float64)(unsafe.Add(a, uint32(l6))) = z
	eQ = 4684332675819896832
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = eQ
	eR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = eR
	oH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = oH
	oI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = oI
	Fn1777(m, b+7760, b+1552, b+1536, -1595575382)
	a = m.M
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
	eS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = eS
	oJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = oJ
	if eS == 1 {
		cg = b + 5472
		goto bz
	}
	oK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = oK
	oL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = oL
	Fn1523(m, b+7760, b+1520)
	a = m.M
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	cg = b + 7760
bz:
	A = *(*float64)(unsafe.Add(a, uint32(cg)))
	if base.F64_lt(base.F64_abs(A), float64(9.223372036854776e+18)) == 0 {
		goto bA
	}
	ci = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(A))
bB:
	if base.F64_lt(base.F64_abs(z), float64(9.223372036854776e+18)) != 0 {
		ck = cf
		goto bC
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(z)&9223372036854775807 {
		cj = 0
		goto bD
	}
	gC = float64(4.294967296e+09)
	bb = base.F64_copysign(base.F64_sub(z, base.F64_mul(base.F64_trunc(base.F64_mul(z, float64(2.3283064365386963e-10))), gC)), z)
	if base.F64_lt(bb, float64(0)) != 0 {
		goto bE
	}
	gD = bb
bF:
	cj = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(gD))
bD:
	ck = cj
bC:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = base.F64_convert_i32_s(ck | ci)
	eT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = eT
	oM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = oM
	oN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = oN
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = eT
	oO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = oO
	Fn1559(m, b+5504, b+1504, 148216, b+1488, 1526408, 1)
	a = m.M
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	oP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = oP
	oQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = oQ
	oR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = oR
	oS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = oS
	Fn235(m, b+7760, l1, b+1472, b+1456)
	a = m.M
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
	oT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = oT
	oU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(l5))) = oU
	oV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = oV
	oW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = oW
	Fn3806(m, b+5488, b+1440, 147208, 1526480)
	a = m.M
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
	oX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = oX
	oY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = oY
	oZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = oZ
	o0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = o0
	o1 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = o1
	o2 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = o2
	Fn310(m, b+7760, l1, b+1424, b+1408, b+1392)
	a = m.M
	ja = m.ExcPending
	if ja != 0 {
		goto a
	}
	o3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = o3
	o4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(l6))) = o4
	o5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = o5
	o6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = o6
	o7 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = o7
	o8 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = o8
	Fn912(m, b+7760, b+1376, b+1360)
	a = m.M
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = e
	eU = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = eU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = eU
	U = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[194])))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[195]))))
	V = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[196])))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[197]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198]))) = base.I64_extend_i32_u(aj)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = base.I64_extend_i32_u(ai) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = U
	if aj != 1 {
		goto bG
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = 2
	cl = base.B2i32(ai&255 != 1) | base.F64_ne(V, U)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = base.F64_convert_i32_u(cl)
	if cl != 0 {
		goto k
	}
	goto b
bc:
	np = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = np
	nq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = nq
	Fn3806(m, b+7760, b+2288, 48512, 1525904)
	a = m.M
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	nr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = nr
	ns = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = ns
	goto bd
bf:
	if 9218868437227405311 < base.I64_reinterpret_f64(u)&9223372036854775807 {
		bR = 0
		goto bH
	}
	gh = float64(4.294967296e+09)
	a3 = base.F64_copysign(base.F64_sub(u, base.F64_mul(base.F64_trunc(base.F64_mul(u, float64(2.3283064365386963e-10))), gh)), u)
	if base.F64_lt(a3, float64(0)) != 0 {
		goto bI
	}
	gi = a3
bJ:
	bR = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(gi))
bH:
	bS = bR
	goto bg
bI:
	gi = base.F64_add(a3, gh)
	goto bJ
bh:
	if aG == 0 {
		goto ax
	}
	goto bl
bj:
	if 9218868437227405311 < base.I64_reinterpret_f64(v)&9223372036854775807 {
		bW = 0
		goto bK
	}
	gj = float64(4.294967296e+09)
	a4 = base.F64_copysign(base.F64_sub(v, base.F64_mul(base.F64_trunc(base.F64_mul(v, float64(2.3283064365386963e-10))), gj)), v)
	if base.F64_lt(a4, float64(0)) != 0 {
		goto bL
	}
	gk = a4
bM:
	bW = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(gk))
bK:
	bX = bW
	goto bk
bL:
	gk = base.F64_add(a4, gj)
	goto bM
bn:
	if 9218868437227405311 < base.I64_reinterpret_f64(w)&9223372036854775807 {
		bZ = 0
		goto bN
	}
	gl = float64(4.294967296e+09)
	a5 = base.F64_copysign(base.F64_sub(w, base.F64_mul(base.F64_trunc(base.F64_mul(w, float64(2.3283064365386963e-10))), gl)), w)
	if base.F64_lt(a5, float64(0)) != 0 {
		goto bO
	}
	gm = a5
bP:
	bZ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(gm))
bN:
	b0 = bZ
	goto bo
bO:
	gm = base.F64_add(a5, gl)
	goto bP
j:
	nW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = nW
	nX = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = nX
	Fn1511(m, b+5456, 2)
	a = m.M
	ts = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	af = f + base.I32_trunc_sat_f64_u(ts)
	tt = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*float64)(unsafe.Add(a, uint32(af)+24)) = tt
	nY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*uint8)(unsafe.Add(a, uint32(af)+16)) = uint8(nY)
	iL = 1
	*(*uint16)(unsafe.Add(a, uint32(af))) = uint16(iL)
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[238])))
	if b4 != 0 {
		goto bQ
	}
	iM = Fn3774(m, 211128)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = base.F64_convert_i32_u(iM)
	eA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = eA
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = eA
	nZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = nZ
	n0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = n0
	n1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = n1
	Fn2020(m, b+7760, b+2016, 1082672, b+2000)
	a = m.M
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
bR:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	eB = 4686489642755686400
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = eB
	eC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = eC
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = eC
	n2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = n2
	n3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = n3
	Fn1509(m, b+5440, b+1984, b+1968, b+1952, b+1936)
	a = m.M
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	n4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = n4
	n5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = n5
	n6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = n6
	n7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = n7
	Fn235(m, b+5424, l1, b+1920, b+1904)
	a = m.M
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	n8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = n8
	n9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = n9
	Fn237(m, b+5488, l1, b+1888)
	a = m.M
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	goto b
bp:
	b2 = base.I32_wrap_i64(ez)
	if b2&-129 != 67 {
		goto bS
	}
	if ae&127 == 67 {
		goto bT
	}
bS:
	if b2 == ae {
		goto bU
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = 4607182418800017408
	goto j
bT:
	nS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = nS
	nT = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = nT
	nU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = nU
	nV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = nV
	b3 = Fn3787(m, b+2048, b+2032)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))) = 2
	gq = float64(0)
	if b3 != 0 {
		goto bV
	}
	gr = float64(1)
bW:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = gr
	if b3 != 0 {
		P = gq
		goto e
	}
	goto j
bU:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))) = 2
	gn = float64(0)
	iK = base.B2i32(base.I32_trunc_sat_f64_u(av) != base.I32_trunc_sat_f64_u(S))
	if base.I32_trunc_sat_f64_u(av) != base.I32_trunc_sat_f64_u(S) {
		goto bX
	}
	gp = gn
bY:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = gp
	if base.I32_trunc_sat_f64_u(av) != base.I32_trunc_sat_f64_u(S) {
		goto j
	}
	P = gn
	goto e
bX:
	gp = float64(1)
	goto bY
bV:
	gr = gq
	goto bW
bQ:
	*(*uint16)(unsafe.Add(a, uint32(af)+6)) = uint16(b4)
	goto bR
f:
	oe = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = oe
	of = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = of
	Fn1511(m, b+5552, 2)
	a = m.M
	tu = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	ah = f + base.I32_trunc_sat_f64_u(tu)
	tv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*float64)(unsafe.Add(a, uint32(ah)+24)) = tv
	og = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*uint8)(unsafe.Add(a, uint32(ah)+16)) = uint8(og)
	iS = 1
	*(*uint16)(unsafe.Add(a, uint32(ah))) = uint16(iS)
	b6 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[239])))
	if b6 != 0 {
		goto bZ
	}
	iT = Fn3774(m, 211272)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = base.F64_convert_i32_u(iT)
	eE = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = eE
	oh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = oh
	oi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = oi
	oj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = oj
	Fn2020(m, b+7760, b+1840, 1082744, b+1824)
	a = m.M
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
b0:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	eF = 4686495140313825280
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = eF
	eG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = eG
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = eF
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = eG
	ok = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = ok
	ol = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ol
	Fn1509(m, b+7760, b+1808, b+1792, b+1776, b+1760)
	a = m.M
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	eH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = eH
	om = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = om
	on = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = on
	Fn235(m, b+5520, l1, b+1744, b+1728)
	a = m.M
	iW = m.ExcPending
	if iW != 0 {
		goto a
	}
	oo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = oo
	op = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = op
	Fn237(m, b+7760, l1, b+1712)
	a = m.M
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	goto s
bq:
	b5 = base.I32_wrap_i64(eD)
	if b5&-129 != 67 {
		goto b1
	}
	if ag&127 == 67 {
		goto b2
	}
b1:
	if b5 != ag {
		goto f
	}
	if base.I32_trunc_sat_f64_u(gs) != base.I32_trunc_sat_f64_u(a6) {
		goto f
	}
	goto s
b2:
	oa = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = oa
	ob = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = ob
	oc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = oc
	od = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = od
	iR = Fn3787(m, b+1872, b+1856)
	a = m.M
	if iR != 0 {
		goto s
	}
	goto f
bZ:
	*(*uint16)(unsafe.Add(a, uint32(ah)+6)) = uint16(b6)
	goto b0
bs:
	if 9218868437227405311 < base.I64_reinterpret_f64(x)&9223372036854775807 {
		b8 = 0
		goto b3
	}
	gt = float64(4.294967296e+09)
	a7 = base.F64_copysign(base.F64_sub(x, base.F64_mul(base.F64_trunc(base.F64_mul(x, float64(2.3283064365386963e-10))), gt)), x)
	if base.F64_lt(a7, float64(0)) != 0 {
		goto b4
	}
	gu = a7
b5:
	b8 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(gu))
b3:
	b9 = b8
	goto bt
b4:
	gu = base.F64_add(a7, gt)
	goto b5
bv:
	if 9218868437227405311 < base.I64_reinterpret_f64(y)&9223372036854775807 {
		cb = 0
		goto b6
	}
	gv = float64(4.294967296e+09)
	a8 = base.F64_copysign(base.F64_sub(y, base.F64_mul(base.F64_trunc(base.F64_mul(y, float64(2.3283064365386963e-10))), gv)), y)
	if base.F64_lt(a8, float64(0)) != 0 {
		goto b7
	}
	gw = a8
b8:
	cb = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(gw))
b6:
	cc = cb
	goto bw
b7:
	gw = base.F64_add(a8, gv)
	goto b8
bx:
	if 9218868437227405311 < base.I64_reinterpret_f64(T)&9223372036854775807 {
		cd = 0
		goto b9
	}
	gy = float64(4.294967296e+09)
	a9 = base.F64_copysign(base.F64_sub(T, base.F64_mul(base.F64_trunc(base.F64_mul(T, float64(2.3283064365386963e-10))), gy)), T)
	if base.F64_lt(a9, float64(0)) != 0 {
		goto ca
	}
	gz = a9
cb:
	cd = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(gz))
b9:
	ce = cd
	goto by
ca:
	gz = base.F64_add(a9, gy)
	goto cb
bA:
	if 9218868437227405311 < base.I64_reinterpret_f64(A)&9223372036854775807 {
		ch = 0
		goto cc
	}
	gA = float64(4.294967296e+09)
	ba = base.F64_copysign(base.F64_sub(A, base.F64_mul(base.F64_trunc(base.F64_mul(A, float64(2.3283064365386963e-10))), gA)), A)
	if base.F64_lt(ba, float64(0)) != 0 {
		goto cd
	}
	gB = ba
ce:
	ch = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(gB))
cc:
	ci = ch
	goto bB
cd:
	gB = base.F64_add(ba, gA)
	goto ce
bE:
	gD = base.F64_add(bb, gC)
	goto bF
k:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[240]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[197]))) = uint8(aH)
	gI = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[241])))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[196]))) = gI
	if uint32(aH) < 3 {
		goto cf
	}
	Fn3723(m, l1)
	a = m.M
cf:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = base.I64_extend_i32_u(aH)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = gI
	goto b
bG:
	if aj&127 != 67 {
		goto cg
	}
	if ai&127 == 67 {
		goto ch
	}
cg:
	if aj == ai&255 {
		goto ci
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = 4607182418800017408
	goto k
ch:
	o9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198])))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = o9
	pa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199])))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = pa
	pb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = pb
	pc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = pc
	cm = Fn3787(m, b+1344, b+1328)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = 2
	gG = float64(0)
	if cm != 0 {
		goto cj
	}
	gH = float64(1)
ck:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = gH
	if cm != 0 {
		P = gG
		goto e
	}
	goto k
ci:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = 2
	gE = float64(0)
	jc = base.B2i32(base.I32_trunc_sat_f64_u(V) != base.I32_trunc_sat_f64_u(U))
	if base.I32_trunc_sat_f64_u(V) != base.I32_trunc_sat_f64_u(U) {
		goto cl
	}
	gF = gE
cm:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = gF
	if base.I32_trunc_sat_f64_u(V) != base.I32_trunc_sat_f64_u(U) {
		goto k
	}
	P = gE
	goto e
cl:
	gF = float64(1)
	goto cm
cj:
	gH = gG
	goto ck
aq:
	*(*uint16)(unsafe.Add(a, uint32(ak)+6)) = uint16(cn)
	goto ar
as:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = e0
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = aw
	if aI != 72 {
		goto au
	}
	ju = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(aw))+12))
	if ju == 0 {
		goto cn
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = e2
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = e2
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = e1
	Fn3806(m, b+7760, b+1184, 88560, 1527848)
	a = m.M
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	ty = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = ty
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = e3
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = e3
	pr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = pr
	ps = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ps
	pt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = pt
	pu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = pu
	pv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = pv
	Fn2464(m, b+5600, b+1168, b+1152, b+1136)
	a = m.M
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
co:
	pD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = pD
	pE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = pE
	goto A
at:
	co = int32(*(*uint8)(unsafe.Add(a, _consts[220])))
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(co<<1)+uint32(_consts[221]))))
	aJ = co * 12
	al = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[222])))
	jo = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[223])))
	if uint32(jo) <= uint32(al) {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[222]))) = al + cp
	jp = *(*int32)(unsafe.Add(a, _consts[224]))
	jq = 72
	*(*uint8)(unsafe.Add(a, uint32(jp+int32(uint32(al)>>4)))) = uint8(jq)
	o = al
cq:
	js = 0
	cq = *(*int32)(unsafe.Add(a, _consts[46]))
	am = cq + o
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = js
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = 4
	cr = o + 16
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = cr
	*(*int32)(unsafe.Add(a, uint32(am))) = 0
	base.MemoryFill(m, cq+cr, int32(0), int32(32))
	pp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = pp
	pq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = pq
	Fn3768(m, o, 0, b+1008)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+o))) = 1
	gJ = base.F64_convert_i32_u(o)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = gJ
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[192]))) = gJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = 72
	jt = 72
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[193]))) = uint8(jt)
	Fn3723(m, l1)
	a = m.M
	goto A
cp:
	jr = Fn3696(m, cp, 72)
	a = m.M
	o = jr
	goto cq
cn:
	cs = int32(*(*uint8)(unsafe.Add(a, _consts[242])))
	ct = 72
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(cs<<1)+uint32(_consts[221]))))
	aK = cs * 12
	an = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[222])))
	jx = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[223])))
	if uint32(jx) <= uint32(an) {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[222]))) = an + cu
	jy = *(*int32)(unsafe.Add(a, _consts[224]))
	*(*uint8)(unsafe.Add(a, uint32(jy+int32(uint32(an)>>4)))) = uint8(ct)
	Q = an
cs:
	ao = f + Q
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = Q + 16
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(ao))) = cv
	pw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = pw
	px = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = px
	Fn3768(m, Q, cv, b+1120)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = base.F64_convert_i32_u(Q)
	e4 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = e4
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = e4
	py = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = py
	pz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = pz
	pA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = pA
	Fn1774(m, b+7760, b+1104, b+1088)
	a = m.M
	jA = m.ExcPending
	if jA != 0 {
		goto a
	}
	pB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = pB
	pC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = pC
	goto co
cr:
	jz = Fn3696(m, cu, ct)
	a = m.M
	Q = jz
	goto cs
h:
	fa = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = fa
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = fa
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = e
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[240]))))
	gM = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[241])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = gM
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[196]))) = gM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = base.I64_extend_i32_u(aL)
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[197]))) = uint8(aL)
	if uint32(aL) < 3 {
		goto i
	}
	Fn3723(m, l1)
	a = m.M
	goto i
av:
	if aq&127 != 67 {
		goto ct
	}
	if ap&127 == 67 {
		goto cu
	}
ct:
	if aq == ap&255 {
		goto cv
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = 4607182418800017408
	goto h
cu:
	pL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198])))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = pL
	pM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199])))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = pM
	pN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = pN
	pO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = pO
	cx = Fn3787(m, b+992, b+976)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = 2
	if cx != 0 {
		goto cw
	}
	gL = float64(1)
cx:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = gL
	if cx != 0 {
		goto i
	}
	goto h
cv:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = 2
	jD = base.B2i32(base.I32_trunc_sat_f64_u(X) != base.I32_trunc_sat_f64_u(W))
	if base.I32_trunc_sat_f64_u(X) != base.I32_trunc_sat_f64_u(W) {
		goto cy
	}
	gK = float64(0)
cz:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = gK
	if base.I32_trunc_sat_f64_u(X) != base.I32_trunc_sat_f64_u(W) {
		goto h
	}
	goto i
cy:
	gK = float64(1)
	goto cz
cw:
	gL = float64(0)
	goto cx
B:
	pP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = pP
	pQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = pQ
	pR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = pR
	pS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = pS
	Fn235(m, b+7760, l1, b+960, b+944)
	a = m.M
	jF = m.ExcPending
	if jF != 0 {
		goto a
	}
	pT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = pT
	pU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(l5))) = pU
	pV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = pV
	pW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l4))) = pW
E:
	pX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = pX
	pY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = pY
	Fn3806(m, b+7760, b+928, 86328, 1527920)
	a = m.M
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = q
	pZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = pZ
	ax = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	if q != 1 {
		goto cA
	}
	if base.F64_eq(ax, float64(3)) != 0 {
		goto F
	}
	if base.F64_eq(ax, float64(1)) != 0 {
		goto G
	}
	if base.F64_eq(ax, float64(22)) != 0 {
		goto H
	}
c:
	rX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = rX
	rY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = rY
	Fn3806(m, b+7760, b+592, 5712, 1528856)
	a = m.M
	kq = m.ExcPending
	if kq != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = aU
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = fJ
	*(*int64)(unsafe.Add(a, uint32(l4))) = fJ
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = aU
	if base.I32_wrap_i64(aU) != 7 {
		goto E
	}
	tC = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(tC) != 0 {
		goto E
	}
	goto b
cB:
	Fn3694(m, 42, 85048)
	a = m.M
	kp = m.ExcPending
	if kp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cC:
	Fn3694(m, 42, 85048)
	a = m.M
	ko = m.ExcPending
	if ko != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cD:
	Fn3694(m, 42, 85048)
	a = m.M
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cE:
	Fn3694(m, 42, 85048)
	a = m.M
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	fI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = fI
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = base.F64_convert_i32_s(c9 | 65536)
	rU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = rU
	rV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = rV
	rW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = rW
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = fI
	Fn1559(m, b+7760, b+848, 48512, b+832, 1528784, 1)
	a = m.M
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	goto b
cF:
	if 9218868437227405311 < base.I64_reinterpret_f64(B)&9223372036854775807 {
		c8 = 0
		goto cG
	}
	hg = float64(4.294967296e+09)
	bp = base.F64_copysign(base.F64_sub(B, base.F64_mul(base.F64_trunc(base.F64_mul(B, float64(2.3283064365386963e-10))), hg)), B)
	if base.F64_lt(bp, float64(0)) != 0 {
		goto cH
	}
	hh = bp
cI:
	c8 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(hh))
cG:
	c9 = c8
	goto I
G:
	qJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = qJ
	qK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = qK
	Fn3806(m, b+7760, b+816, 86568, 1528208)
	a = m.M
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	fq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = fr
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = fq
	*(*int64)(unsafe.Add(a, uint32(l3))) = fr
	qL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = qL
	qM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = qM
	Fn3806(m, b+7760, b+800, 147208, 1528280)
	a = m.M
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	fs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = ft
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = ft
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = fs
	fu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	cN = base.I32_wrap_i64(fu)
	if cN != 9 {
		goto cJ
	}
	qN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = qN
	qO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = qO
	Fn1996(m, b+7760, b+768)
	a = m.M
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	qP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = qP
	qQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = qQ
cK:
	qV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	if qV == 1 {
		cO = b + 5664
		goto cL
	}
	qW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = qW
	qX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = qX
	Fn1523(m, b+7760, b+752)
	a = m.M
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	cO = b + 7760
cL:
	G = *(*float64)(unsafe.Add(a, uint32(cO)))
	if base.F64_lt(base.F64_abs(G), float64(9.223372036854776e+18)) == 0 {
		goto cM
	}
	cQ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(G))
cN:
	cR = cQ & 128
	if cR == 0 {
		goto cO
	}
	ar = int32(uint32(cR)>>7) ^ 1
t:
	if ar == 0 {
		goto c
	}
J:
	if cN == 0 {
		goto cD
	}
	fy = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = fy
	fz = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = fz
	rh = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = rh
	ri = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ri
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fy
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = fz
	Fn1777(m, b+7760, b+576, b+560, -1554927784)
	a = m.M
	ka = m.ExcPending
	if ka != 0 {
		goto a
	}
	fA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = fA
	rj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = rj
	if fA == 1 {
		cU = b + 5472
		goto cP
	}
	rk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = rk
	rl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = rl
	Fn1523(m, b+7744, b+544)
	a = m.M
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
	cU = b + 7744
cP:
	H = *(*float64)(unsafe.Add(a, uint32(cU)))
	if base.F64_lt(base.F64_abs(H), float64(9.223372036854776e+18)) == 0 {
		goto cQ
	}
	cW = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(H))
cR:
	fB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = fB
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = base.F64_convert_i32_s(cW | 65536)
	rm = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = rm
	rn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = rn
	ro = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ro
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fB
	Fn1559(m, b+7760, b+528, 48512, b+512, 1528568, 1)
	a = m.M
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
	rp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = rp
	rq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = rq
	rr = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = rr
	fC = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = fC
	if fC == 1 {
		cX = b + 5632
		goto cS
	}
	rs = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = rs
	rt = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = rt
	Fn1523(m, b+7760, b+496)
	a = m.M
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	cX = b + 7760
cS:
	I = *(*float64)(unsafe.Add(a, uint32(cX)))
	if base.F64_lt(base.F64_abs(I), float64(9.223372036854776e+18)) == 0 {
		goto cT
	}
	cZ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(I))
cU:
	ru = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ru
	rv = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = rv
	Fn1523(m, b+7744, b+480)
	a = m.M
	ke = m.ExcPending
	if ke != 0 {
		goto a
	}
	g9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[199])))
	Z = base.F64_neg(g9)
	if base.F64_lt(base.F64_abs(g9), float64(9.223372036854776e+18)) == 0 {
		goto cV
	}
	c1 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Z))
cW:
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = 1
	c2 = c1 & cZ
	J = base.F64_convert_i32_s(c2)
	*(*float64)(unsafe.Add(a, uint32(l6))) = J
	if fu&4294967295 == 0 {
		goto cC
	}
	fD = 4684332675819896832
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = fD
	fE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = fE
	rw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = rw
	rx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = rx
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fD
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fE
	Fn1777(m, b+7760, b+464, b+448, -1595575382)
	a = m.M
	kf = m.ExcPending
	if kf != 0 {
		goto a
	}
	fF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = fF
	ry = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = ry
	if fF == 1 {
		c3 = b + 5472
		goto cX
	}
	rz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = rz
	rA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = rA
	Fn1523(m, b+7744, b+432)
	a = m.M
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	c3 = b + 7744
cX:
	K = *(*float64)(unsafe.Add(a, uint32(c3)))
	if base.F64_lt(base.F64_abs(K), float64(9.223372036854776e+18)) == 0 {
		goto cY
	}
	c5 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(K))
cZ:
	if base.F64_lt(base.F64_abs(J), float64(9.223372036854776e+18)) != 0 {
		c7 = c2
		goto c0
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(J)&9223372036854775807 {
		c6 = 0
		goto c1
	}
	he = float64(4.294967296e+09)
	bo = base.F64_copysign(base.F64_sub(J, base.F64_mul(base.F64_trunc(base.F64_mul(J, float64(2.3283064365386963e-10))), he)), J)
	if base.F64_lt(bo, float64(0)) != 0 {
		goto c2
	}
	hf = bo
c3:
	c6 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(hf))
c1:
	c7 = c6
c0:
	fG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = fG
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = base.F64_convert_i32_s(c7 | c5)
	rB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = rB
	rC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = rC
	rD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = rD
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fG
	Fn1559(m, b+7760, b+416, 148216, b+400, 1528640, 1)
	a = m.M
	kh = m.ExcPending
	if kh != 0 {
		goto a
	}
	rE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = rE
	rF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = rF
	rG = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = rG
	rH = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = rH
	Fn1370(m, b+7760, l1, b+384)
	a = m.M
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
	fH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = fH
	rI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(l6))) = rI
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fH
	rJ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = rJ
	rK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = rK
	rL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = rL
	rM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = rM
	rN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = rN
	rO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = rO
	rP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = rP
	Fn1038(m, b+7760, l1, b+368, b+352, b+336, b+320)
	a = m.M
	kj = m.ExcPending
	if kj != 0 {
		goto a
	}
	rQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = rQ
	rR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = rR
	rS = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = rS
	rT = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = rT
	Fn912(m, b+7760, b+304, b+288)
	a = m.M
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	goto b
F:
	jM = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if jM == 0 {
		goto cE
	}
	ff = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = ff
	fg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = fg
	p8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = p8
	p9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = p9
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ff
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fg
	Fn1777(m, b+7760, b+272, b+256, -1554927784)
	a = m.M
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
	fh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = fh
	qa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = qa
	if fh == 1 {
		cz = b + 5472
		goto c4
	}
	qb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = qb
	qc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = qc
	Fn1523(m, b+7744, b+240)
	a = m.M
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	cz = b + 7744
c4:
	C = *(*float64)(unsafe.Add(a, uint32(cz)))
	if base.F64_lt(base.F64_abs(C), float64(9.223372036854776e+18)) == 0 {
		goto c5
	}
	cB = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(C))
c6:
	fi = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = fi
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = base.F64_convert_i32_s(cB | 65536)
	qd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = qd
	qe = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = qe
	qf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = qf
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fi
	Fn1559(m, b+7760, b+224, 48512, b+208, 1527992, 1)
	a = m.M
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
	qg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = qg
	qh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = qh
	qi = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = qi
	fj = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = fj
	if fj == 1 {
		cC = b + 5648
		goto c7
	}
	qj = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = qj
	qk = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = qk
	Fn1523(m, b+7760, b+192)
	a = m.M
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	cC = b + 7760
c7:
	D = *(*float64)(unsafe.Add(a, uint32(cC)))
	if base.F64_lt(base.F64_abs(D), float64(9.223372036854776e+18)) == 0 {
		goto c8
	}
	cE = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(D))
c9:
	ql = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ql
	qm = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = qm
	Fn1523(m, b+7744, b+176)
	a = m.M
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	gR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[199])))
	Y = base.F64_neg(gR)
	if base.F64_lt(base.F64_abs(gR), float64(9.223372036854776e+18)) == 0 {
		goto da
	}
	cG = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Y))
db:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 1
	cH = cG & cE
	E = base.F64_convert_i32_s(cH)
	*(*float64)(unsafe.Add(a, uint32(l2))) = E
	fk = 4684332675819896832
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = fk
	fl = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = fl
	qn = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = qn
	qo = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = qo
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fk
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fl
	Fn1777(m, b+7760, b+160, b+144, -1595575382)
	a = m.M
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	fm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = fm
	qp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = qp
	if fm == 1 {
		cI = b + 5472
		goto dc
	}
	qq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = qq
	qr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = qr
	Fn1523(m, b+7744, b+128)
	a = m.M
	jT = m.ExcPending
	if jT != 0 {
		goto a
	}
	cI = b + 7744
dc:
	F = *(*float64)(unsafe.Add(a, uint32(cI)))
	if base.F64_lt(base.F64_abs(F), float64(9.223372036854776e+18)) == 0 {
		goto dd
	}
	cK = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(F))
de:
	if base.F64_lt(base.F64_abs(E), float64(9.223372036854776e+18)) != 0 {
		cM = cH
		goto df
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(E)&9223372036854775807 {
		cL = 0
		goto dg
	}
	gW = float64(4.294967296e+09)
	bg = base.F64_copysign(base.F64_sub(E, base.F64_mul(base.F64_trunc(base.F64_mul(E, float64(2.3283064365386963e-10))), gW)), E)
	if base.F64_lt(bg, float64(0)) != 0 {
		goto dh
	}
	gX = bg
di:
	cL = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(gX))
dg:
	cM = cL
df:
	fn = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = fn
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = base.F64_convert_i32_s(cM | cK)
	qs = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = qs
	qt = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = qt
	qu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = qu
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fn
	Fn1559(m, b+7760, b+112, 148216, b+96, 1528064, 1)
	a = m.M
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	qv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = qv
	qw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = qw
	qx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = qx
	qy = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = qy
	Fn3806(m, b+7760, b+80, 147208, 1528136)
	a = m.M
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
	fo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = fp
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fp
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fo
	qz = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = qz
	qA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = qA
	qB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = qB
	qC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = qC
	Fn310(m, b+7760, l1, b+64, b+48, b+32)
	a = m.M
	jW = m.ExcPending
	if jW != 0 {
		goto a
	}
	qD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = qD
	qE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(l2))) = qE
	qF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = qF
	qG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = qG
	qH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = qH
	qI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = qI
	Fn912(m, b+7760, b+16, b)
	a = m.M
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
	goto b
H:
	p0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = p0
	p1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = p1
	Fn3806(m, b+7760, b+912, 149152, 1528712)
	a = m.M
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	fb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = fb
	p2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = p2
	if base.I32_wrap_i64(fb) != 7 {
		goto dj
	}
	tA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	if base.I32_trunc_sat_f64_u(tA) == 0 {
		goto c
	}
dj:
	jJ = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if jJ == 0 {
		goto cB
	}
	fc = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = fc
	fd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = fd
	p3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = p3
	p4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = p4
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = fc
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = fd
	Fn1777(m, b+7760, b+896, b+880, -1554927784)
	a = m.M
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
	fe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = fe
	p5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = p5
	if fe == 1 {
		cy = b + 5472
		goto dk
	}
	p6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = p6
	p7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = p7
	Fn1523(m, b+7744, b+864)
	a = m.M
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	cy = b + 7744
dk:
	B = *(*float64)(unsafe.Add(a, uint32(cy)))
	if base.F64_lt(base.F64_abs(B), float64(9.223372036854776e+18)) == 0 {
		goto cF
	}
	c9 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(B))
	goto I
cA:
	aM = base.I32_trunc_sat_f64_u(ax)
	jH = base.B2i32(base.I32_wrap_i64(q) != 1)
	if base.I32_wrap_i64(q) != 1 {
		goto dl
	}
	if aM == 3 {
		goto F
	}
dl:
	if base.I32_wrap_i64(q) != 1 {
		goto dm
	}
	if aM == 1 {
		goto G
	}
dm:
	if base.I32_wrap_i64(q) != 1 {
		goto c
	}
	if aM != 22 {
		goto c
	}
	goto H
c5:
	if 9218868437227405311 < base.I64_reinterpret_f64(C)&9223372036854775807 {
		cA = 0
		goto dn
	}
	gN = float64(4.294967296e+09)
	bc = base.F64_copysign(base.F64_sub(C, base.F64_mul(base.F64_trunc(base.F64_mul(C, float64(2.3283064365386963e-10))), gN)), C)
	if base.F64_lt(bc, float64(0)) != 0 {
		goto do
	}
	gO = bc
dp:
	cA = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(gO))
dn:
	cB = cA
	goto c6
do:
	gO = base.F64_add(bc, gN)
	goto dp
c8:
	if 9218868437227405311 < base.I64_reinterpret_f64(D)&9223372036854775807 {
		cD = 0
		goto dq
	}
	gP = float64(4.294967296e+09)
	bd = base.F64_copysign(base.F64_sub(D, base.F64_mul(base.F64_trunc(base.F64_mul(D, float64(2.3283064365386963e-10))), gP)), D)
	if base.F64_lt(bd, float64(0)) != 0 {
		goto dr
	}
	gQ = bd
ds:
	cD = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(gQ))
dq:
	cE = cD
	goto c9
dr:
	gQ = base.F64_add(bd, gP)
	goto ds
da:
	if 9218868437227405311 < base.I64_reinterpret_f64(Y)&9223372036854775807 {
		cF = 0
		goto dt
	}
	gS = float64(4.294967296e+09)
	be = base.F64_copysign(base.F64_sub(Y, base.F64_mul(base.F64_trunc(base.F64_mul(Y, float64(2.3283064365386963e-10))), gS)), Y)
	if base.F64_lt(be, float64(0)) != 0 {
		goto du
	}
	gT = be
dv:
	cF = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(gT))
dt:
	cG = cF
	goto db
du:
	gT = base.F64_add(be, gS)
	goto dv
dd:
	if 9218868437227405311 < base.I64_reinterpret_f64(F)&9223372036854775807 {
		cJ = 0
		goto dw
	}
	gU = float64(4.294967296e+09)
	bf = base.F64_copysign(base.F64_sub(F, base.F64_mul(base.F64_trunc(base.F64_mul(F, float64(2.3283064365386963e-10))), gU)), F)
	if base.F64_lt(bf, float64(0)) != 0 {
		goto dx
	}
	gV = bf
dy:
	cJ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(gV))
dw:
	cK = cJ
	goto de
dx:
	gV = base.F64_add(bf, gU)
	goto dy
dh:
	gX = base.F64_add(bg, gW)
	goto di
cJ:
	qR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = qR
	qS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = qS
	Fn3806(m, b+7760, b+784, 48512, 1528352)
	a = m.M
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
	qT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = qT
	qU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = qU
	goto cK
cM:
	if 9218868437227405311 < base.I64_reinterpret_f64(G)&9223372036854775807 {
		cP = 0
		goto dz
	}
	gY = float64(4.294967296e+09)
	bh = base.F64_copysign(base.F64_sub(G, base.F64_mul(base.F64_trunc(base.F64_mul(G, float64(2.3283064365386963e-10))), gY)), G)
	if base.F64_lt(bh, float64(0)) != 0 {
		goto dA
	}
	gZ = bh
dB:
	cP = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(gZ))
dz:
	cQ = cP
	goto cN
dA:
	gZ = base.F64_add(bh, gY)
	goto dB
cO:
	qY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = qY
	qZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = qZ
	Fn3806(m, b+7760, b+736, 177776, 1528424)
	a = m.M
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
	fv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = fv
	q0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = q0
	cS = base.I32_wrap_i64(fv)
	if cS != 33 {
		goto dC
	}
	q1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = q1
	q2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = q2
	Fn1896(m, b+4384, b+720)
	a = m.M
	q3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = q3
	q4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = q4
	j4 = Fn3786(m, b+704, 26696, 8)
	a = m.M
	bi = base.F64_convert_i32_s(j4)
dD:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = bi
	if base.F64_ne(bi, float64(0)) != 0 {
		goto J
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[163])))
	if j5 != 7 {
		goto dE
	}
	tB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	if base.I32_trunc_sat_f64_u(tB) == 0 {
		goto c
	}
dE:
	q5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = q5
	q6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = q6
	Fn3806(m, b+7760, b+688, 177808, 1528496)
	a = m.M
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
	fw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = fw
	q7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = q7
	cT = base.I32_wrap_i64(fw)
	if cT != 33 {
		goto dF
	}
	q8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = q8
	q9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = q9
	Fn1896(m, b+4368, b+672)
	a = m.M
	ra = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ra
	rb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = rb
	j7 = Fn3786(m, b+656, 26696, 8)
	a = m.M
	bj = base.F64_convert_i32_s(j7)
dG:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = bj
	if base.F64_eq(bj, float64(0)) != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = e
	g2 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[243])))
	aT = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[244]))))
	if aT != 7 {
		goto dH
	}
	if base.I32_trunc_sat_f64_u(g2) == 0 {
		goto J
	}
dH:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = g2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aT
	rc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = rc
	rd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = rd
	re = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = re
	Fn2483(m, b+4352, b+640, b+624)
	a = m.M
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	fx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	if 1 < uint64(fx+-1) {
		goto dI
	}
	g3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	g4 = float64(0)
	ar = base.F64_gt(g3, g4) | base.F64_lt(g3, g4) ^ 1
	goto t
dC:
	if cS == 6 {
		goto dJ
	}
	g0 = float64(0)
dK:
	bi = g0
	goto dD
dJ:
	g0 = float64(1)
	goto dK
dF:
	if cT == 6 {
		goto dL
	}
	g1 = float64(0)
dM:
	bj = g1
	goto dG
dL:
	g1 = float64(1)
	goto dM
dI:
	if base.B2i32(fx == 0) != 0 {
		ar = 1
		goto t
	}
	rf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = rf
	rg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = rg
	j9 = Fn3680(m, b+608)
	a = m.M
	ar = base.B2i32(j9 == 0)
	goto t
cQ:
	if 9218868437227405311 < base.I64_reinterpret_f64(H)&9223372036854775807 {
		cV = 0
		goto dN
	}
	g5 = float64(4.294967296e+09)
	bk = base.F64_copysign(base.F64_sub(H, base.F64_mul(base.F64_trunc(base.F64_mul(H, float64(2.3283064365386963e-10))), g5)), H)
	if base.F64_lt(bk, float64(0)) != 0 {
		goto dO
	}
	g6 = bk
dP:
	cV = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g6))
dN:
	cW = cV
	goto cR
dO:
	g6 = base.F64_add(bk, g5)
	goto dP
cT:
	if 9218868437227405311 < base.I64_reinterpret_f64(I)&9223372036854775807 {
		cY = 0
		goto dQ
	}
	g7 = float64(4.294967296e+09)
	bl = base.F64_copysign(base.F64_sub(I, base.F64_mul(base.F64_trunc(base.F64_mul(I, float64(2.3283064365386963e-10))), g7)), I)
	if base.F64_lt(bl, float64(0)) != 0 {
		goto dR
	}
	g8 = bl
dS:
	cY = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g8))
dQ:
	cZ = cY
	goto cU
dR:
	g8 = base.F64_add(bl, g7)
	goto dS
cV:
	if 9218868437227405311 < base.I64_reinterpret_f64(Z)&9223372036854775807 {
		c0 = 0
		goto dT
	}
	ha = float64(4.294967296e+09)
	bm = base.F64_copysign(base.F64_sub(Z, base.F64_mul(base.F64_trunc(base.F64_mul(Z, float64(2.3283064365386963e-10))), ha)), Z)
	if base.F64_lt(bm, float64(0)) != 0 {
		goto dU
	}
	hb = bm
dV:
	c0 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(hb))
dT:
	c1 = c0
	goto cW
dU:
	hb = base.F64_add(bm, ha)
	goto dV
cY:
	if 9218868437227405311 < base.I64_reinterpret_f64(K)&9223372036854775807 {
		c4 = 0
		goto dW
	}
	hc = float64(4.294967296e+09)
	bn = base.F64_copysign(base.F64_sub(K, base.F64_mul(base.F64_trunc(base.F64_mul(K, float64(2.3283064365386963e-10))), hc)), K)
	if base.F64_lt(bn, float64(0)) != 0 {
		goto dX
	}
	hd = bn
dY:
	c4 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(hd))
dW:
	c5 = c4
	goto cZ
dX:
	hd = base.F64_add(bn, hc)
	goto dY
c2:
	hf = base.F64_add(bo, he)
	goto c3
cH:
	hh = base.F64_add(bp, hg)
	goto cI
y:
	r1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = r1
	r2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = r2
	Fn3806(m, b+5632, b+3024, 147936, 1523888)
	a = m.M
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	ku = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	if ku == 7 {
		goto dZ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = 0
K:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = aV
	r5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = r5
	if 1 < uint64(aV+-1) {
		goto d0
	}
	hj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	hk = float64(0)
	if base.F64_gt(hj, hk)|base.F64_lt(hj, hk) == 1 {
		goto L
	}
u:
	sa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = sa
	sb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = sb
	goto ad
dZ:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = 2
	tE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	da = base.I32_trunc_sat_f64_u(tE)
	if da != 0 {
		goto d1
	}
	hi = float64(1)
d2:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = hi
	if da != 0 {
		goto K
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = e
	fK = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))) = fK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = fK
	tF = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[196])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[245]))) = tF
	tG = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[246])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[247]))) = tG
	fL = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[197]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248]))) = fL
	fM = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[249]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = fL
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = fM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[250]))) = fM
	r3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245])))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = r3
	r4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247])))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = r4
	kv = Fn3804(m, b+3008, b+2992)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = base.F64_convert_i32_s(kv)
	goto K
d1:
	hi = float64(0)
	goto d2
L:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = e
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[251]))))
	hl = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[252])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = hl
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[196]))) = hl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = base.I64_extend_i32_u(aN)
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[197]))) = uint8(aN)
	if uint32(aN) < 3 {
		goto d3
	}
	Fn3723(m, l1)
	a = m.M
d3:
	r8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = r8
	r9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = r9
	goto u
d0:
	if aV == 0 {
		goto u
	}
	r6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = r6
	r7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = r7
	kw = Fn3680(m, b+2976)
	a = m.M
	if kw == 0 {
		goto u
	}
	goto L
d:
	sO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = sO
	sP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = sP
	Fn3806(m, b+5568, b+2656, 147224, 1524248)
	a = m.M
	kJ = m.ExcPending
	if kJ != 0 {
		goto a
	}
	fX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = fX
	sQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(l3))) = sQ
	if base.I32_wrap_i64(fX) != 7 {
		goto d4
	}
	tH = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(tH) == 0 {
		goto d5
	}
d4:
	sR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = sR
	sS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = sS
	sT = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = sT
	sU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = sU
	Fn2492(m, b+5552, b+2640, b+2624)
	a = m.M
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
d6:
	s6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = s6
	s7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = s7
	s8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = s8
	s9 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = s9
	ta = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = ta
	tb = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = tb
	Fn265(m, b+7760, l1, b+2512, b+2496, b+2480)
	a = m.M
	kT = m.ExcPending
	if kT != 0 {
		goto a
	}
	goto b
ae:
	Fn3694(m, 42, 85048)
	a = m.M
	kI = m.ExcPending
	if kI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	if 9218868437227405311 < base.I64_reinterpret_f64(L)&9223372036854775807 {
		dc = 0
		goto d7
	}
	hm = float64(4.294967296e+09)
	bq = base.F64_copysign(base.F64_sub(L, base.F64_mul(base.F64_trunc(base.F64_mul(L, float64(2.3283064365386963e-10))), hm)), L)
	if base.F64_lt(bq, float64(0)) != 0 {
		goto d8
	}
	hn = bq
d9:
	dc = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(hn))
d7:
	dd = dc
	goto ah
d8:
	hn = base.F64_add(bq, hm)
	goto d9
aj:
	if 9218868437227405311 < base.I64_reinterpret_f64(N)&9223372036854775807 {
		df = 0
		goto ea
	}
	ho = float64(4.294967296e+09)
	br = base.F64_copysign(base.F64_sub(N, base.F64_mul(base.F64_trunc(base.F64_mul(N, float64(2.3283064365386963e-10))), ho)), N)
	if base.F64_lt(br, float64(0)) != 0 {
		goto eb
	}
	hp = br
ec:
	df = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(hp))
ea:
	dg = df
	goto ak
eb:
	hp = base.F64_add(br, ho)
	goto ec
al:
	dh = base.I32_wrap_i64(fT)
	if dh&-129 != 67 {
		goto ed
	}
	if as&127 == 67 {
		goto ee
	}
ed:
	if dh != as {
		goto d
	}
	if base.I32_trunc_sat_f64_u(hq) == base.I32_trunc_sat_f64_u(bs) {
		goto z
	}
	goto d
ee:
	sC = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = sC
	sD = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = sD
	sE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = sE
	sF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = sF
	kE = Fn3787(m, b+2768, b+2752)
	a = m.M
	if kE == 0 {
		goto d
	}
	goto z
an:
	if 9218868437227405311 < base.I64_reinterpret_f64(O)&9223372036854775807 {
		dj = 0
		goto ef
	}
	hr = float64(4.294967296e+09)
	bt = base.F64_copysign(base.F64_sub(O, base.F64_mul(base.F64_trunc(base.F64_mul(O, float64(2.3283064365386963e-10))), hr)), O)
	if base.F64_lt(bt, float64(0)) != 0 {
		goto eg
	}
	hs = bt
eh:
	dj = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(hs))
ef:
	dk = dj
	goto ao
eg:
	hs = base.F64_add(bt, hr)
	goto eh
d5:
	sV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = sV
	sW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = sW
	dl = int32(*(*uint8)(unsafe.Add(a, _consts[220])))
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(dl<<1)+uint32(_consts[221]))))
	aO = dl * 12
	at = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[222])))
	kL = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[223])))
	if uint32(kL) <= uint32(at) {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[222]))) = at + dm
	kM = *(*int32)(unsafe.Add(a, _consts[224]))
	kN = 72
	*(*uint8)(unsafe.Add(a, uint32(kM+int32(uint32(at)>>4)))) = uint8(kN)
	p = at
ej:
	kP = 0
	dn = *(*int32)(unsafe.Add(a, _consts[46]))
	au = dn + p
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = kP
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = 4
	do = p + 16
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = do
	*(*int32)(unsafe.Add(a, uint32(au))) = 0
	base.MemoryFill(m, dn+do, int32(0), int32(32))
	sX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = sX
	sY = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = sY
	Fn3768(m, p, 0, b+2608)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+p))) = 1
	fY = 4679808460349505536
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253]))) = fY
	fZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254]))) = fZ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = base.F64_convert_i32_u(p)
	f0 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = f0
	f1 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255]))) = f1
	f2 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256]))) = f2
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = f1
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = f2
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = f0
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = fY
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = fZ
	sZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = sZ
	Fn2095(m, b+5504, b+2592, b+2576, b+2560)
	a = m.M
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	kR = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[147])))
	if kR == 0 {
		goto ap
	}
	s0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = s0
	s1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = s1
	s2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = s2
	s3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = s3
	Fn1559(m, b+5488, b+2544, 147224, b+2528, 1524320, 1)
	a = m.M
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	s4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = s4
	s5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = s5
	goto d6
ei:
	kO = Fn3696(m, dm, 72)
	a = m.M
	p = kO
	goto ej
}
func Fn1393(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var fc, b, fd, fe, ff, e, d, fg, fh, fi, fj, fk, aL, aM, aN, fl int32
	var fm, fn, fo, aO, aP, aQ, fp, fq, fr, fs, aR, ft, aS, aT, aU, fu int32
	var aV, aW, fv, fw, fx, aX, aY, aZ, fy, V, fz, fA, fB, a0, a1, a2 int32
	var fC, fD, a3, a4, a5, fE, fF, W, fG, fH, fI, fJ, X, fK, fL, fM int32
	var fN, fO, fP, fQ, fR, fS, fT, fU, fV, a6, k, fW, a7, fX, fY, fZ int32
	var f0, f1, a8, a9, ba, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, bb int32
	var bc, bd, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, be, l, bf int32
	var gn, gp, gq, gr, gs, bg, bh, gt, bi, n, bj, gu, gv, o, gw, gx int32
	var gy, bk, bl, bm, gz, bn, bo, bp, bq, p, gA, br, gB, gC, gD, gE int32
	var gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU int32
	var gV, gW, bs, bt, bu, gX, gY, gZ, bv, bw, bx, g0, by, bz, bA, g1 int32
	var g2, g3, g4, g5, g6, g7, g8, g9, bB, q, ha, bC, hb, hc, hd, he int32
	var hf, hg, hh, bD, hi, bE, bF, bG, Y, K, hj, hk, hl, hm, r, hn int32
	var bH, L, bI, bJ, ho, hp, hq, hr, bK, bL, bM, hs, ht, hu, hv, bN int32
	var bO, bP, Z, N, hw, hx, hy, I, O, bQ, hz, hA, hB, hC, hD, hE int32
	var hF, hG, hH, hI, hJ, hK, hL, aa, hM, hN, hO, hP, P, bR, hQ, bS int32
	var hR, bT, g, hS, bU, hT, hU, hV, hW, hX, hY, hZ, h0, h1, h2, h3 int32
	var h4, h5, h6, h7, h8, h9, ia, bV, bW, bX, ab, Q, ib, ic, id, J int32
	var R, bY, ie, ig, ih, ii, ij, ik, il, im, in, io, bZ, s, ip, b0 int32
	var iq, ir, is, it, iu, iv, iw, ix, iy, iz, iA, iB, iC, iD, iE, iF int32
	var iG, iH, b1, t, b2, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS int32
	var iT, iU, iV, iW, iX, iY, iZ int32
	var c, i0, i1, i2, i3, b3, S, i4, i5, i6, b4, i7, i8, b5, b6, i9 int64
	var ja, jb, jc, jd, b7, je, jf, jg, f, jh, ji, jj, jk, jl, jm, jn int64
	var jo, jp, jq, jr, ac, b8, js, jt, b9, ju, ca, jv, jw, jx, jy, jz int64
	var jA, jB, ad, jC, jD, jE, cb, cc, jF, jG, jH, jI, jJ, cd, jK, jL int64
	var jM, jN, jO, jP, jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ, ce, cf int64
	var j0, j1, cg, j2, j3, j4, ch, j5, j6, j7, j8, j9, ka, kb, ci, kc int64
	var kd, ke, kf, kg, kh, ae, cj, ck, ki, kj, cl, kk, kl, km, kn, ko int64
	var kp, kq, kr, ks, kt, ku, kv, kw, kx, ky, kz, kA, cm, kB, kC, af int64
	var kD, kE, kF, kG, kH, kI, kJ, ag, kK, cn, co, kL, kM, kN, kO, kP int64
	var kQ, cp, cq, kR, kS, cr, cs, kT, kU, ah, ai, ct, kV, kW, kX, cu int64
	var cv, kY, cw, kZ, k0, k1, k2, k3, k4, k5, k6, k7, k8, k9, la, lb int64
	var lc, ld, le, lf, lg, lh, li, lj, lk, ll, lm, ln, lo, lp, cx, cy int64
	var lq, lr, ls, lt, lu, lv, lw, lx, ly, lz, cz, lA, cA, cB, lB, lC int64
	var cC, lD, lE, lF, cD, lG, lH, lI, lJ, lK, cE, lL, lM, lN, lO, lP int64
	var lQ, lR, lS, lT, lU, lV, lW, lX, lY, lZ, l5, l6, l7, cF, cG, l8 int64
	var l9, ma, mb, mc, md, me, mf, cH, cI, cJ, mg, mh, mi, cK, mj, mk int64
	var ml, mm, mn, mo, mp, cL, mq, cM, mr, aj, ms, mt, cN, mu, mv, mw int64
	var mx, cO, cP, my, mz, cQ, mA, mB, mC, cR, cS, mD, mE, mF, mG, mH int64
	var mI, mJ, mK, mL, mM, mN, cT, mO, mP, mQ, mR, mS, mT, mU, mV, mW int64
	var mX, mY, mZ, m0, m1, m2, m3, m4, m5, m6, m7, m8, m9, na, cU, nb int64
	var nc, nd, ne, nf, ng, nh, ni, nj, cV, nk, nl, ak, nm, nn, no, np int64
	var nq, nr, ns, nt, nu, nv, nw, nx, ny, nz, nA, al, nB, nC, nD, nE int64
	var nF, cW, nG, nH, cX, nI, nJ, nK, nL, cY, cZ, nM, nN, c0, c1, nO int64
	var nP, nQ, nR, c2, c3, nS, nT, nU, c4, nV, nW, nX, nY, nZ, n0, n1 int64
	var n2, n3, n4, n5, n6, n7, n8, n9, c5, c6, oa, ob, oc, od, oe, of int64
	var am, c7, og, oh, oi, oj, ok, ol, om, on, oo, op, c8, c9, oq, or int64
	var os, ot, ou, da, ov, ow, ox, db, dc, dd, de, df, dg, oy, oz, oA int64
	var oB, oC, oD, oE, oF, dh, oG, oH, oI, oJ, oK, oL, oM, di, dj, oN int64
	var oO, oP, oQ, oR, oS, oT, oU, oV, oW, oX, oY, oZ, o0, o1, o2, dk int64
	var dl, o3, o4, o5, o6, an, o7, o8, o9, pa, pb, pc, pd, ao, pe, dm int64
	var dn, pf, pg, ph, pi, pj, pk, do, pl, pm, pn, po, pp, ap, pq, pr int64
	var ps, pt, pu, pv, pw, px, dp, dq, py, pz, pA, pB, dr, pC, pD, pE int64
	var ds, dt, pF, pG, T, du, dv, U, dw, pH, pI, pJ, pK, pL, dx, pM int64
	var pN, pO, pP, pQ, pR, pS, pT, pU, dy, pV, pW, pX, pY, dz, pZ, p0 int64
	var dA, dB, p1, p2, dC, dD, p3, p4, dE, dF, p5, p6, p7, p8, p9, qa int64
	var h, dG, qb, qc, qd, qe, qf, qg, qh, dH, dI, qi, qj, dJ, dK, dL int64
	var qk, ql, aq, qm, qn, qo, qp, qq, qr, qs, ar, qt, dM, dN, qu, qv int64
	var qw, qx, qy, qz, dO, dP, qA, qB, qC, qD, qE, dQ, qF, qG, qH, dR int64
	var dS, dT, dU, dV, dW, qI, qJ, dX, dY, qK, qL, qM, qN, qO, qP, dZ int64
	var d0, qQ, qR, qS, qT, qU, qV, qW, qX, qY, qZ, q0, q1, q2, q3, q4 int64
	var q5, q6, q7, q8, q9, ra, rb, rc, rd, re, rf, rg, rh, ri, rj, rk int64
	var rl, rm, rn, ro, rp, d1, d2, rq, rr, d3, rs, rt, ru, rv, rw, rx int64
	var ry, rz, rA, rB, rC, rD, rE, rF, rG, rH, rI, rJ, rK, rL, rM, d4 int64
	var rN, rO, rP, d5, d6, rQ, rR, rS, rT, rU, rV, rW, rX int64
	var i, rY, d7, d8, u, d9, as, ea, v, eb, at, ec, au, ed, rZ, r0 float64
	var r1, ee, w, ef, av, eg, r2, j, eh, aw, ei, ej, ek, el, x, em float64
	var ax, en, y, eo, ay, ep, z, eq, az, er, r3, aA, es, et, eu, r4 float64
	var r5, ev, ew, ex, ey, r6, r7, r8, A, ez, aB, eA, B, eB, aC, eC float64
	var r9, sa, sb, sc, sd, se, aD, eD, sf, sg, sh, C, eE, aE, eF, D float64
	var eG, aF, eH, eI, si, sj, sk, eJ, E, eK, aG, eL, sl, eM, eN, F float64
	var eO, aH, eP, G, eQ, aI, eR, eS, eT, eU, sm, sn, so, sp, sq, sr float64
	var eV, eW, H, eX, aJ, eY, eZ, e0, ss, e1, e2, st, su, aK, e3, e4 float64
	var e5, sv, sw, sx, sy, sz, e6, e7, e8, e9, fa, fb, sA, sB, sC, sD float64
	var sE, sF float64
	fc = m.G0
	b = fc - 9184
	m.G0 = b
	if 33030144 <= uint32(b+5024) {
		goto n
	}
	fd = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(fd-(b+5024)) < 131073 {
		goto n
	}
	Fn1427(m, b+5024)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
n:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[207]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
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
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = c
	i0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = i1
	Fn3806(m, b+4992, b+4064, 150192, 1587104)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[230])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[226]))) = i3
	i = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = i
	e = *(*int32)(unsafe.Add(a, _consts[46]))
	d = e + l1
	b3 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[257]))))
	rY = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[258])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = rY
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = S
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233])))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = i6
	Fn2464(m, b+4960, b+4048, b+4032, b+4016)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[236])))
	if 1 < uint64(b4+-1) {
		goto L
	}
	d7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[234])))
	d8 = float64(0)
	if base.F64_gt(d7, d8)|base.F64_lt(d7, d8) == 1 {
		goto o
	}
h:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = 0
	f = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if f != 9 {
		goto M
	}
	jh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = ji
	Fn1996(m, b+7120, b+3888)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	jj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = jk
N:
	jp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231])))
	if jp == 1 {
		aO = b + 4992
		goto O
	}
	jq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[230])))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = jr
	Fn1523(m, b+7120, b+3872)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	aO = b + 7120
O:
	v = *(*float64)(unsafe.Add(a, uint32(aO)))
	if base.F64_lt(base.F64_abs(v), float64(9.223372036854776e+18)) == 0 {
		goto P
	}
	aQ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(v))
Q:
	ac = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[207]))) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = ac
	au = base.F64_convert_i32_u(int32(uint32(aQ)>>7) & 1)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = au
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = b8
	ed = float64(0)
	if base.F64_gt(au, ed)|base.F64_lt(au, ed) != 0 {
		goto R
	}
	fp = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if fp != 7 {
		goto S
	}
	rZ = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(rZ) == 0 {
		goto i
	}
S:
	js = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = jt
	Fn3806(m, b+4976, b+3856, 149152, 1587320)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	fr = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232])))
	if fr != 7 {
		goto i
	}
	r0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[233])))
	if base.I32_trunc_sat_f64_u(r0) != 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = 0
T:
	jA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = jB
R:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = ad
	jC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = jC
	if 1 < uint64(ad+-1) {
		goto U
	}
	ek = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	el = float64(0)
	if base.F64_gt(ek, el)|base.F64_lt(ek, el) == 1 {
		goto p
	}
j:
	V = base.I32_wrap_i64(f)
	if V != 9 {
		goto V
	}
	jP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = jQ
	Fn1996(m, b+7120, b+3680)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	jR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = jS
W:
	jX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231])))
	if jX == 1 {
		a0 = b + 4992
		goto X
	}
	jY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[230])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = jZ
	Fn1523(m, b+7120, b+3664)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	a0 = b + 7120
X:
	y = *(*float64)(unsafe.Add(a, uint32(a0)))
	if base.F64_lt(base.F64_abs(y), float64(9.223372036854776e+18)) == 0 {
		goto Y
	}
	a2 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(y))
Z:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = base.F64_convert_i32_u(int32(uint32(a2)>>5) & 1)
	if V == 0 {
		goto aa
	}
	ce = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = ce
	cf = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = cf
	j0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = j1
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = cf
	Fn1777(m, b+7120, b+3648, b+3632, -1554927784)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = cg
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = j2
	if cg == 1 {
		a3 = b + 4864
		goto ab
	}
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = j4
	Fn1523(m, b+9168, b+3616)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	a3 = b + 9168
ab:
	z = *(*float64)(unsafe.Add(a, uint32(a3)))
	if base.F64_lt(base.F64_abs(z), float64(9.223372036854776e+18)) == 0 {
		goto ac
	}
	a5 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(z))
ad:
	ch = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = ch
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = base.F64_convert_i32_s(a5 & -33)
	j5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = j7
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = ch
	Fn1559(m, b+7120, b+3600, 48512, b+3584, 1587608, 1)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = j9
	fF = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if fF != 7 {
		goto q
	}
	r3 = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(r3) != 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = i
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3600)))
	aA = *(*float64)(unsafe.Add(a, uint32(d)+3592))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[260]))) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = base.I64_extend_i32_u(W) & 255
	if 1 < uint32((W+-1)&255) {
		goto ae
	}
	es = float64(0)
	if base.F64_gt(aA, es)|base.F64_lt(aA, es) == 1 {
		goto r
	}
s:
	qg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = qg
	qh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228])))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = qh
	Fn3806(m, b+7120, b+800, 90728, 1588904)
	a = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	dH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[207]))) = dH
	qi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = qi
	qj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228])))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = qj
	Fn3806(m, b+7120, b+784, 205672, 1588976)
	a = m.M
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[226]))) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = dJ
	dL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205])))
	if 1 < uint64(dL+-1) {
		goto af
	}
	e8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[204])))
	e9 = float64(0)
	if base.F64_gt(e8, e9)|base.F64_lt(e8, e9) == 1 {
		goto t
	}
u:
	rS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = rS
	rT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = rT
	Fn429(m, b+7120, l1, b+32)
	a = m.M
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	rU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = rU
	rV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = rV
	rW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b))) = rW
	rX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[207])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = rX
	Fn1174(m, l0, l1, b+16, b)
	a = m.M
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
c:
	m.G0 = b + 9184
	return
a:
	return
v:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = i
	ss = *(*float64)(unsafe.Add(a, uint32(d)+3752))
	*(*float64)(unsafe.Add(a, uint32(l2))) = ss
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = 37
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3760)))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = base.I64_extend_i32_u(aa) & 255
	if 1 < uint32((aa+-1)&255) {
		goto ag
	}
	e1 = *(*float64)(unsafe.Add(a, uint32(l2)))
	e2 = float64(0)
	if base.F64_gt(e1, e2)|base.F64_lt(e1, e2) == 1 {
		goto w
	}
x:
	dE = 7
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = dE
	dF = 0
	*(*int64)(unsafe.Add(a, uint32(l4))) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = dE
ah:
	p5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = p5
	p6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = p6
	p7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = p7
	p8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = p8
	Fn472(m, b+7120, l1, b+928, b+912)
	a = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	bV = 72
	bW = int32(*(*uint8)(unsafe.Add(a, _consts[242])))
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(bW<<1)+uint32(_consts[221]))))
	ab = bW * 12
	Q = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[222])))
	ib = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[223])))
	if uint32(ib) <= uint32(Q) {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[222]))) = Q + bX
	ic = *(*int32)(unsafe.Add(a, _consts[224]))
	*(*uint8)(unsafe.Add(a, uint32(ic+int32(uint32(Q)>>4)))) = uint8(bV)
	J = Q
aj:
	R = e + J
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = J + 16
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(R))) = bY
	p9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = p9
	qa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = qa
	Fn3768(m, J, bY, b+896)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R))) = 1
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = base.F64_convert_i32_u(J)
	dG = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = h
	qb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	qc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dG
	qd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = qd
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = qc
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = qb
	Fn236(m, b+4400, l1, b+880, b+864, b+848, b+832)
	a = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	qe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = qe
	qf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = qf
	Fn3692(m, b+816)
	a = m.M
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eZ = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[256])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[261]))) = eZ
	an = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[253]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = an
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[260]))) = eZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = an
	o7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = o7
	Fn3806(m, b+7104, b+1472, 91560, 1587680)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	o8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = o8
	o9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = o9
	pa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = pa
	pb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = pb
	pc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = pc
	pd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = pd
	Fn401(m, b+7088, l1, b+1456, b+1440, b+1424)
	a = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	e0 = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[178])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[261]))) = e0
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[177]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = ao
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[260]))) = e0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ao
	pe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = pe
	Fn3806(m, b+7088, b+1408, 91560, 1587752)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	dm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[264]))) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263]))) = dn
	pf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = pf
	pg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = pg
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = dm
	ph = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = ph
	pi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = pi
	Fn401(m, b+7088, l1, b+1392, b+1376, b+1360)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	goto v
l:
	if ck == 7 {
		goto ak
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = 4607182418800017408
al:
	cV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if cV == 1 {
		bs = l4
		goto am
	}
	nk = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = nk
	nl = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = nl
	Fn1523(m, b+7120, b+2224)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	bs = b + 7120
am:
	E = *(*float64)(unsafe.Add(a, uint32(bs)))
	if base.F64_lt(base.F64_abs(E), float64(9.223372036854776e+18)) == 0 {
		goto an
	}
	bu = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(E))
ao:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = 2
	sl = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = base.F64_convert_i32_u(base.B2i32(cV == 1) & base.F64_eq(sl, base.F64_convert_i32_u(bu&62914560)))
ap:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = ak
	nm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[230])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = nm
	if 1 < uint64(ak+-1) {
		goto aq
	}
	eM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[230])))
	eN = float64(0)
	if base.F64_gt(eM, eN)|base.F64_lt(eM, eN) == 1 {
		goto y
	}
m:
	al = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = al
	nB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = nB
	if 1 < uint64(al+-1) {
		goto ar
	}
	eT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[233])))
	eU = float64(0)
	if base.F64_gt(eT, eU)|base.F64_lt(eT, eU) == 1 {
		goto z
	}
b:
	nI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = nI
	nJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = nJ
	Fn429(m, b+7120, l1, b+2096)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	nK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = nK
	nL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = nL
	Fn3806(m, b+7120, b+2080, 146088, 1596104)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	cY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = cZ
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = cY
	*(*int64)(unsafe.Add(a, uint32(l4))) = cZ
	nM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[230])))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = nM
	nN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = nN
	Fn3806(m, b+7120, b+2064, 149136, 1596176)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = c1
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = c0
	*(*int64)(unsafe.Add(a, uint32(l2))) = c1
	nO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = nO
	nP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = nP
	nQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228])))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = nQ
	nR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = nR
	Fn3806(m, b+7120, b+2048, 90728, 1596248)
	a = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = c2
	bB = 2
	Fn1511(m, b+7120, bB)
	a = m.M
	nS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = nS
	nT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = nT
	sp = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[235])))
	q = e + base.I32_trunc_sat_f64_u(sp)
	ha = 195
	*(*uint8)(unsafe.Add(a, uint32(q)+16)) = uint8(ha)
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = 4686335711127797760
	sq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[234])))
	*(*float64)(unsafe.Add(a, uint32(q)+32)) = sq
	nU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[236])))
	*(*uint8)(unsafe.Add(a, uint32(q)+17)) = uint8(nU)
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(bB)
	bC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[267])))
	if bC != 0 {
		goto as
	}
	hb = Fn3774(m, 218056)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = base.F64_convert_i32_u(hb)
	c4 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = c4
	nV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = nV
	nW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[237])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = nW
	nX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = nX
	Fn2020(m, b+7120, b+2032, 1084760, b+2016)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
at:
	nY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = nY
	nZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = nZ
	n0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235])))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = n0
	n1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[237])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = n1
	Fn1154(m, b+7120, l1, b+2000, b+1984)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	n2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = n2
	n3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(l4))) = n3
	he = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if he == 0 {
		goto au
	}
	n4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = n4
	n5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = n5
	n6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = n6
	n7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = n7
	Fn1559(m, b+7120, b+1968, 5712, b+1952, 1596320, 1)
	a = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	n8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = n8
	n9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = n9
	c5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = c5
	c6 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = c6
	oa = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = oa
	ob = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = ob
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = c6
	Fn1559(m, b+7120, b+1936, 149136, b+1920, 1596392, 1)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	oc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = oc
	od = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = od
	hh = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if hh == 7 {
		goto av
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = 4607182418800017408
aw:
	oe = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = oe
	of = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = of
	Fn3806(m, b+7120, b+1904, 148912, 1596464)
	a = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = am
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = am
	eW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	bE = base.I32_wrap_i64(am)
	if bE == 72 {
		goto ax
	}
	if bE != 7 {
		goto A
	}
	if base.I32_trunc_sat_f64_u(eW) != 0 {
		goto A
	}
	og = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = og
	oh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = oh
	bF = int32(*(*uint8)(unsafe.Add(a, _consts[220])))
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(bF<<1)+uint32(_consts[221]))))
	Y = bF * 12
	K = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[222])))
	hj = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[223])))
	if uint32(hj) <= uint32(K) {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[222]))) = K + bG
	hk = *(*int32)(unsafe.Add(a, _consts[224]))
	hl = 72
	*(*uint8)(unsafe.Add(a, uint32(hk+int32(uint32(K)>>4)))) = uint8(hl)
	r = K
az:
	hn = 0
	bH = *(*int32)(unsafe.Add(a, _consts[46]))
	L = bH + r
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = hn
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = 4
	bI = r + 16
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	base.MemoryFill(m, bH+bI, int32(0), int32(32))
	oi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = oi
	oj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = oj
	bJ = 0
	Fn3768(m, r, bJ, b+1776)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+r))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = base.F64_convert_i32_u(r)
	ho = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237])))
	if ho == bJ {
		goto aA
	}
	ok = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = ok
	ol = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ol
	om = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = om
	on = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = on
	Fn1559(m, b+7120, b+1760, 148912, b+1744, 1596536, 1)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	oo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = oo
	op = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = op
	if f == 0 {
		goto aB
	}
	c8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = c8
	c9 = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = c9
	oq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = oq
	or = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = or
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = c8
	Fn1777(m, b+4576, b+1728, b+1712, -1554927784)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	os = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	if os == 1 {
		bK = b + 4576
		goto aC
	}
	ot = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ot
	ou = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = ou
	Fn1523(m, b+9168, b+1696)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	bK = b + 9168
aC:
	H = *(*float64)(unsafe.Add(a, uint32(bK)))
	if base.F64_lt(base.F64_abs(H), float64(9.223372036854776e+18)) == 0 {
		goto aD
	}
	bM = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(H))
aE:
	da = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = da
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = base.F64_convert_i32_s(bM | 16)
	ov = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = ov
	ow = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ow
	ox = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = ox
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = da
	Fn1559(m, b+7120, b+1680, 48512, b+1664, 1596608, 1)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = db
aF:
	oX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = oX
	oY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = oY
	oZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = oZ
	o0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = o0
	Fn1559(m, b+7120, b+1584, 146088, b+1568, 1596752, 1)
	a = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	o1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = o1
	o2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = o2
	dk = 7
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = dk
	dl = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = dl
	o3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	o4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = o4
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = o3
	Fn1559(m, b+7120, b+1552, 149152, b+1536, 1596824, 1)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	o5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o5
	o6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = o6
	goto c
aG:
	Fn3694(m, 42, 85048)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	Fn3694(m, 42, 85048)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	Fn3694(m, 42, 85048)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	Fn3694(m, 42, 85048)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	Fn3694(m, 42, 85048)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	Fn3694(m, 42, 85048)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	Fn3694(m, 42, 85048)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	Fn3694(m, 42, 85048)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	Fn3694(m, 42, 85048)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	Fn3694(m, 42, 85048)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	Fn3694(m, 42, 85048)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	fi = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fi == 0 {
		goto aP
	}
	b5 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = b5
	b6 = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = b6
	i9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = ja
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = b5
	Fn1777(m, b+4880, b+3984, b+3968, -1554927784)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	jb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	if jb == 1 {
		aL = b + 4880
		goto aQ
	}
	jc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = jd
	Fn1523(m, b+7120, b+3952)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	aL = b + 7120
aQ:
	u = *(*float64)(unsafe.Add(a, uint32(aL)))
	if base.F64_lt(base.F64_abs(u), float64(9.223372036854776e+18)) == 0 {
		goto aR
	}
	aN = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(u))
aS:
	b7 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = b7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = base.F64_convert_i32_s(aN | 128)
	je = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = jg
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = b7
	Fn1559(m, b+4944, b+3936, 48512, b+3920, 1587176, 1)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	goto h
L:
	if b4 == 0 {
		goto h
	}
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[236])))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = i8
	fh = Fn3680(m, b+4000)
	a = m.M
	if fh == 0 {
		goto h
	}
	goto o
aR:
	if 9218868437227405311 < base.I64_reinterpret_f64(u)&9223372036854775807 {
		aM = 0
		goto aT
	}
	d9 = float64(4.294967296e+09)
	as = base.F64_copysign(base.F64_sub(u, base.F64_mul(base.F64_trunc(base.F64_mul(u, float64(2.3283064365386963e-10))), d9)), u)
	if base.F64_lt(as, float64(0)) != 0 {
		goto aU
	}
	ea = as
aV:
	aM = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ea))
aT:
	aN = aM
	goto aS
aU:
	ea = base.F64_add(as, d9)
	goto aV
M:
	jl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = jm
	Fn3806(m, b+7120, b+3904, 48512, 1587248)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	jn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = jo
	goto N
P:
	if 9218868437227405311 < base.I64_reinterpret_f64(v)&9223372036854775807 {
		aP = 0
		goto aW
	}
	eb = float64(4.294967296e+09)
	at = base.F64_copysign(base.F64_sub(v, base.F64_mul(base.F64_trunc(base.F64_mul(v, float64(2.3283064365386963e-10))), eb)), v)
	if base.F64_lt(at, float64(0)) != 0 {
		goto aX
	}
	ec = at
aY:
	aP = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ec))
aW:
	aQ = aP
	goto Q
aX:
	ec = base.F64_add(at, eb)
	goto aY
i:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = i
	b9 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[253]))))
	r1 = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[256])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = r1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = b9
	ju = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235])))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = ju
	Fn3806(m, b+7120, b+3840, 91560, 1587392)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = ca
	jv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = jv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[268]))))
	ee = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[269])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = base.I64_extend_i32_u(aR) & 255
	if ca == 1 {
		aS = b + 4880
		goto aZ
	}
	jw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = jx
	Fn1523(m, b+7120, b+3824)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	aS = b + 7120
aZ:
	w = *(*float64)(unsafe.Add(a, uint32(aS)))
	if base.F64_lt(base.F64_abs(w), float64(9.223372036854776e+18)) == 0 {
		goto a0
	}
	aU = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(w))
a1:
	if aR&255 == 1 {
		j = ee
		goto a2
	}
	jy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = jz
	Fn1523(m, b+9168, b+3808)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	r2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	j = r2
a2:
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto a3
	}
	aW = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
a4:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = 2
	if aW&aU != 0 {
		goto a5
	}
	ej = float64(0)
a6:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = ej
	goto T
a0:
	if 9218868437227405311 < base.I64_reinterpret_f64(w)&9223372036854775807 {
		aT = 0
		goto a7
	}
	ef = float64(4.294967296e+09)
	av = base.F64_copysign(base.F64_sub(w, base.F64_mul(base.F64_trunc(base.F64_mul(w, float64(2.3283064365386963e-10))), ef)), w)
	if base.F64_lt(av, float64(0)) != 0 {
		goto a8
	}
	eg = av
a9:
	aT = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(eg))
a7:
	aU = aT
	goto a1
a8:
	eg = base.F64_add(av, ef)
	goto a9
a3:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		aV = 0
		goto ba
	}
	eh = float64(4.294967296e+09)
	aw = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), eh)), j)
	if base.F64_lt(aw, float64(0)) != 0 {
		goto bb
	}
	ei = aw
bc:
	aV = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ei))
ba:
	aW = aV
	goto a4
bb:
	ei = base.F64_add(aw, eh)
	goto bc
a5:
	ej = float64(1)
	goto a6
p:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = 4607182418800017408
	if f == 0 {
		goto aO
	}
	cb = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = cb
	cc = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = cc
	jF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = jG
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = cb
	Fn1777(m, b+4864, b+3776, b+3760, -1554927784)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	jH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	if jH == 1 {
		aX = b + 4864
		goto bd
	}
	jI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = jJ
	Fn1523(m, b+9168, b+3744)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	aX = b + 9168
bd:
	x = *(*float64)(unsafe.Add(a, uint32(aX)))
	if base.F64_lt(base.F64_abs(x), float64(9.223372036854776e+18)) == 0 {
		goto be
	}
	aZ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(x))
bf:
	cd = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = cd
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = base.F64_convert_i32_s(aZ & -129)
	jK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = jM
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = cd
	Fn1559(m, b+7120, b+3728, 48512, b+3712, 1587464, 1)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	jN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = jO
	goto j
U:
	if ad == 0 {
		goto j
	}
	jD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = jE
	fv = Fn3680(m, b+3792)
	a = m.M
	if fv == 0 {
		goto j
	}
	goto p
be:
	if 9218868437227405311 < base.I64_reinterpret_f64(x)&9223372036854775807 {
		aY = 0
		goto bg
	}
	em = float64(4.294967296e+09)
	ax = base.F64_copysign(base.F64_sub(x, base.F64_mul(base.F64_trunc(base.F64_mul(x, float64(2.3283064365386963e-10))), em)), x)
	if base.F64_lt(ax, float64(0)) != 0 {
		goto bh
	}
	en = ax
bi:
	aY = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(en))
bg:
	aZ = aY
	goto bf
bh:
	en = base.F64_add(ax, em)
	goto bi
V:
	jT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = jU
	Fn3806(m, b+7120, b+3696, 48512, 1587536)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	jV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = jW
	goto W
Y:
	if 9218868437227405311 < base.I64_reinterpret_f64(y)&9223372036854775807 {
		a1 = 0
		goto bj
	}
	eo = float64(4.294967296e+09)
	ay = base.F64_copysign(base.F64_sub(y, base.F64_mul(base.F64_trunc(base.F64_mul(y, float64(2.3283064365386963e-10))), eo)), y)
	if base.F64_lt(ay, float64(0)) != 0 {
		goto bk
	}
	ep = ay
bl:
	a1 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ep))
bj:
	a2 = a1
	goto Z
bk:
	ep = base.F64_add(ay, eo)
	goto bl
ac:
	if 9218868437227405311 < base.I64_reinterpret_f64(z)&9223372036854775807 {
		a4 = 0
		goto bm
	}
	eq = float64(4.294967296e+09)
	az = base.F64_copysign(base.F64_sub(z, base.F64_mul(base.F64_trunc(base.F64_mul(z, float64(2.3283064365386963e-10))), eq)), z)
	if base.F64_lt(az, float64(0)) != 0 {
		goto bn
	}
	er = az
bo:
	a4 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(er))
bm:
	a5 = a4
	goto ad
bn:
	er = base.F64_add(az, eq)
	goto bo
q:
	kg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = kh
	Fn3806(m, b+7120, b+3568, 149152, 1590560)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = ae
	cj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ae
	r4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	X = base.I32_trunc_sat_f64_u(r4)
	ck = ae & 4294967295
	if ck != 7 {
		goto bp
	}
	if X == 0 {
		goto B
	}
bp:
	ki = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[230])))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = kj
	Fn3806(m, b+7120, b+3552, 155488, 1590632)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = cl
	kk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = kk
	if base.I32_wrap_i64(cl) != 7 {
		goto bq
	}
	r5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[230])))
	if base.I32_trunc_sat_f64_u(r5) == 0 {
		goto B
	}
bq:
	kl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[207])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228])))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[230])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = kA
	Fn1175(m, l0, l1, b+3536, b+3520, b+3504, b+3488, b+3472, b+3456, b+3440, b+3424)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	goto c
r:
	ci = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205])))
	if 1 < uint64(ci+-1) {
		goto br
	}
	et = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[204])))
	eu = float64(0)
	if base.F64_gt(et, eu)|base.F64_lt(et, eu) == 1 {
		goto C
	}
	goto k
ae:
	if W&255 == 0 {
		goto s
	}
	ka = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = kb
	fG = Fn3680(m, b+1520)
	a = m.M
	if fG == 0 {
		goto s
	}
	goto r
C:
	ke = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = kf
	Fn429(m, b+7120, l1, b+1488)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	goto v
br:
	if ci == 0 {
		goto k
	}
	kc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205])))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204])))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = kd
	fH = Fn3680(m, b+1504)
	a = m.M
	if fH == 0 {
		goto k
	}
	goto C
B:
	cm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205])))
	if 1 < uint64(cm+-1) {
		goto bs
	}
	ev = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[204])))
	ew = float64(0)
	if base.F64_gt(ev, ew)|base.F64_lt(ev, ew) != 1 {
		goto l
	}
bt:
	ex = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[256])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[261]))) = ex
	af = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[253]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = af
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[260]))) = ex
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = af
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = af
	kD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = kD
	Fn3806(m, b+7104, b+3392, 91560, 1587680)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	kE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = kJ
	Fn401(m, b+7088, l1, b+3376, b+3360, b+3344)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	ey = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[178])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[261]))) = ey
	ag = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[177]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = ag
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[260]))) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = ag
	kK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = kK
	Fn3806(m, b+7088, b+3328, 91560, 1587752)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[264]))) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263]))) = co
	kL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = kM
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = cn
	kN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = kN
	kO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = kO
	Fn401(m, b+7088, l1, b+3312, b+3296, b+3280)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	kP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228])))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = kQ
	Fn3806(m, b+7120, b+3264, 205672, 1594376)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = cp
	kR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = kS
	Fn3806(m, b+7120, b+3248, 123240, 1594448)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[207]))) = cr
	kT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = kU
	Fn3806(m, b+7120, b+3232, 146088, 1594520)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = ah
	Fn3806(m, b+7120, b+3216, 149136, 1594592)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = ct
	kV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228])))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = kX
	r6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[235])))
	Fn3806(m, b+7120, b+3200, 90728, 1594664)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = cu
	a6 = 2
	Fn1511(m, b+4848, a6)
	a = m.M
	r7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	k = e + base.I32_trunc_sat_f64_u(r7)
	fW = 195
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(fW)
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 4681728757407416320
	r8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*float64)(unsafe.Add(a, uint32(k)+32)) = r8
	kY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*uint8)(unsafe.Add(a, uint32(k)+17)) = uint8(kY)
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(a6)
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[270])))
	if a7 != 0 {
		goto bu
	}
	fX = Fn3774(m, 217960)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = base.F64_convert_i32_u(fX)
	cw = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = cw
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = k1
	Fn2020(m, b+7120, b+3184, 1084544, b+3168)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
bv:
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[236])))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = k3
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = k4
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = k5
	Fn1154(m, b+5008, l1, b+3152, b+3136)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = k6
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = k7
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = k8
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[236])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = k9
	Fn3806(m, b+4816, b+3120, 148856, 1594736)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	la = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	if la == 1 {
		a8 = b + 4816
		goto bw
	}
	lb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = lc
	Fn1523(m, b+7120, b+3104)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	a8 = b + 7120
bw:
	A = *(*float64)(unsafe.Add(a, uint32(a8)))
	if base.F64_lt(base.F64_abs(A), float64(9.223372036854776e+18)) == 0 {
		goto bx
	}
	ba = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(A))
by:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = base.F64_convert_i32_u(ba & 1206910976)
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	if f2 == 0 {
		goto aN
	}
	ld = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = ld
	le = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = le
	lf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = lf
	lg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = lg
	Fn1559(m, b+7120, b+3088, 148856, b+3072, 1594808, 1)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	if ct&4294967295 != 7 {
		goto bz
	}
	if base.I32_trunc_sat_f64_u(r6) == 0 {
		goto bA
	}
bz:
	lh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[237])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = lh
	li = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[230])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = lk
	Fn1154(m, b+4928, l1, b+3056, b+3040)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	ll = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ll
	lm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = lm
	ln = int64(*(*uint32)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))))
	cE = ln
bB:
	if base.I32_wrap_i64(cE) == 0 {
		goto aK
	}
	lL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204])))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205])))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = lO
	Fn1559(m, b+7120, b+2848, 5712, b+2832, 1594952, 1)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	lP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = lP
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = lQ
	ge = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228])))
	if ge == 0 {
		goto aJ
	}
	lR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = lR
	lS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = lT
	lU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = lU
	Fn1559(m, b+7120, b+2816, 5712, b+2800, 1595024, 1)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	lV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = lV
	lW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228])))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = lW
	lX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204])))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = lX
	lY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205])))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = lY
	Fn1559(m, b+7120, b+2784, 149136, b+2768, 1595096, 1)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	if f == 0 {
		goto aI
	}
	lZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = lZ
	l5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = l5
	l6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = l6
	l7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228])))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = l7
	Fn1559(m, b+4752, b+2752, 146088, b+2736, 1595168, 1)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	cF = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = cF
	cG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = cF
	l8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = l8
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228])))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = l9
	Fn979(m, b+7120, l1, b+2720, b+2704)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	ma = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = ma
	mb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = mb
	Fn3806(m, b+4736, b+2688, 146088, 1595240)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	mc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = mc
	md = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[226]))) = md
	me = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = me
	mf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = mf
	Fn3806(m, b+7120, b+2672, 146088, 1595312)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = cH
	Fn3806(m, b+4688, b+2656, 149152, 1595384)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = cJ
	mg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = mg
	if base.I32_wrap_i64(cJ) != 7 {
		goto D
	}
	r9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[204])))
	if base.I32_trunc_sat_f64_u(r9) != 0 {
		goto D
	}
	sa = *(*float64)(unsafe.Add(a, uint32(l4)))
	mh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	Fn418(m, b+7120, l1)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	sb = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	mi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	be = 2
	Fn1511(m, b+7104, be)
	a = m.M
	sc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[263])))
	l = e + base.I32_trunc_sat_f64_u(sc)
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(mh)
	*(*uint8)(unsafe.Add(a, uint32(l)+17)) = uint8(mi)
	*(*float64)(unsafe.Add(a, uint32(l)+32)) = sb
	*(*float64)(unsafe.Add(a, uint32(l)+24)) = sa
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(be)
	bf = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[271])))
	if bf != 0 {
		goto bC
	}
	gn = Fn3774(m, 217480)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[260]))) = base.F64_convert_i32_u(gn)
	cK = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = cK
	mj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = mj
	mk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = mk
	ml = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = ml
	Fn2020(m, b+9168, b+2448, 1084184, b+2432)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
bD:
	mm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = mm
	mn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = mn
bE:
	gD = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228])))
	if gD == 0 {
		goto aH
	}
	mT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = mT
	mU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = mU
	mV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = mV
	mW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = mW
	Fn1559(m, b+7120, b+2416, 149152, b+2400, 1595744, 1)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	mX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = mX
	mY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = mY
	gF = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228])))
	mZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = mZ
	m0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = m0
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = m1
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = m2
	m3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = m3
	m4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = m4
	Fn1173(m, b+7120, l1, b+2384, b+2368, b+2352)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = m5
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = m6
	if gF == 0 {
		goto aG
	}
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = m7
	m8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = m8
	m9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = m9
	na = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = na
	Fn1559(m, b+4640, b+2336, 148232, b+2320, 1595816, 1)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	cU = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[272]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = cU
	sk = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[273])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = sk
	nb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = nb
	nc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = nc
	nd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = nd
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = cU
	Fn1559(m, b+4608, b+2304, 149152, b+2288, 1595888, 1)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	ne = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = ne
	nf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = nf
	Fn3806(m, b+4592, b+2272, 146088, 1595960)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	ng = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = ng
	nh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = nh
	ni = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = ni
	nj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = nj
	Fn979(m, l0, l1, b+2256, b+2240)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	goto c
bs:
	if cm == 0 {
		goto l
	}
	kB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205])))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204])))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = kC
	fM = Fn3680(m, b+3408)
	a = m.M
	if fM == 0 {
		goto l
	}
	goto bt
bu:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(a7)
	goto bv
bx:
	if 9218868437227405311 < base.I64_reinterpret_f64(A)&9223372036854775807 {
		a9 = 0
		goto bF
	}
	ez = float64(4.294967296e+09)
	aB = base.F64_copysign(base.F64_sub(A, base.F64_mul(base.F64_trunc(base.F64_mul(A, float64(2.3283064365386963e-10))), ez)), A)
	if base.F64_lt(aB, float64(0)) != 0 {
		goto bG
	}
	eA = aB
bH:
	a9 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(eA))
bF:
	ba = a9
	goto by
bG:
	eA = base.F64_add(aB, ez)
	goto bH
bA:
	lo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274]))) = lo
	lp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275]))) = lp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265]))) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266]))) = 0
	if 33030144 <= uint32(b+7120) {
		goto E
	}
	f5 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(f5-(b+7120)) < 131073 {
		goto E
	}
	Fn1427(m, b+7120)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
E:
	cx = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = cx
	cy = 4619567317775286272
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261]))) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = cx
	lq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204])))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = lq
	lr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205])))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = lr
	ls = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266])))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265])))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = lt
	lu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233])))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = lu
	lv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = lv
	Fn1151(m, b+7072, l1, b+3024, b+3008, b+2992, b+2976)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[275])))
	if f8 == 0 {
		goto aM
	}
	lw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = lw
	lx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275])))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = ly
	lz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = lz
	Fn1559(m, b+7104, b+2960, 148216, b+2944, 1368080, 1)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = cz
	lA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = lA
	cA = cz & 4294967295
	if cA == 0 {
		goto aL
	}
	cB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = cB
	lB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = lB
	lC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = lC
	cC = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = cB
	Fn1777(m, b+4704, b+2928, b+2912, -1554927784)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	lD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	if lD == 1 {
		bb = b + 4704
		goto bI
	}
	lE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = lF
	Fn1523(m, b+7120, b+2896)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	bb = b + 7120
bI:
	B = *(*float64)(unsafe.Add(a, uint32(bb)))
	if base.F64_lt(base.F64_abs(B), float64(9.223372036854776e+18)) == 0 {
		goto bJ
	}
	bd = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(B))
bK:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = base.F64_convert_i32_s(bd | 2)
	cD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = cD
	lG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204])))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = lG
	lH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205])))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = lH
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = cD
	lI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = lI
	Fn1559(m, b+4768, b+2880, 48512, b+2864, 1594880, 1)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = lK
	cE = cA
	goto bB
bJ:
	if 9218868437227405311 < base.I64_reinterpret_f64(B)&9223372036854775807 {
		bc = 0
		goto bL
	}
	eB = float64(4.294967296e+09)
	aC = base.F64_copysign(base.F64_sub(B, base.F64_mul(base.F64_trunc(base.F64_mul(B, float64(2.3283064365386963e-10))), eB)), B)
	if base.F64_lt(aC, float64(0)) != 0 {
		goto bM
	}
	eC = aC
bN:
	bc = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(eC))
bL:
	bd = bc
	goto bK
bM:
	eC = base.F64_add(aC, eB)
	goto bN
D:
	mo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = mo
	mp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = mp
	Fn3806(m, b+4672, b+2640, 176368, 1595456)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[207]))) = cL
	mq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = mq
	if base.I32_wrap_i64(cL) != 7 {
		goto bO
	}
	sd = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[206])))
	if base.I32_trunc_sat_f64_u(sd) == 0 {
		goto bP
	}
bO:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = i
	cM = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[36]))))
	se = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[37])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = se
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = cM
	mr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = mr
	Fn3806(m, b+7120, b+2624, 90768, 1595528)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aj
	aD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = aD
	ms = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = ms
	mt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = mt
	Fn3806(m, b+4624, b+2608, 217416, 1595600)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	eD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	cN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	if cN != 1 {
		goto bQ
	}
	if aj != 1 {
		goto d
	}
	if base.F64_ne(eD, aD) != 0 {
		goto d
	}
	o = b + 4672
e:
	cR = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[207]))) = cR
bR:
	mD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = mD
	mE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204])))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = mE
	Fn3806(m, b+4656, b+2528, 217464, 1595672)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	mF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	if mF == 1 {
		bk = b + 4656
		goto bS
	}
	mG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = mG
	mH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = mH
	Fn1523(m, b+7120, b+2512)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	bk = b + 7120
bS:
	C = *(*float64)(unsafe.Add(a, uint32(bk)))
	if base.F64_lt(base.F64_abs(C), float64(9.223372036854776e+18)) == 0 {
		goto bT
	}
	bm = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(C))
bU:
	mI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if mI == 1 {
		bn = l4
		goto bV
	}
	mJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = mJ
	mK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = mK
	Fn1523(m, b+9168, b+2496)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	bn = b + 9168
bV:
	D = *(*float64)(unsafe.Add(a, uint32(bn)))
	if base.F64_lt(base.F64_abs(D), float64(9.223372036854776e+18)) == 0 {
		goto bW
	}
	bp = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(D))
bX:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = 1
	eI = base.F64_convert_i32_s(bp | bm)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = eI
	si = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[206])))
	mL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[207])))
	bq = 2
	Fn1511(m, b+7120, bq)
	a = m.M
	mM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = mM
	mN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = mN
	sj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	p = e + base.I32_trunc_sat_f64_u(sj)
	gA = 1
	*(*uint8)(unsafe.Add(a, uint32(p)+16)) = uint8(gA)
	*(*uint8)(unsafe.Add(a, uint32(p)+17)) = uint8(mL)
	*(*float64)(unsafe.Add(a, uint32(p)+32)) = si
	*(*float64)(unsafe.Add(a, uint32(p)+24)) = eI
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(bq)
	br = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[276])))
	if br != 0 {
		goto bY
	}
	gB = Fn3774(m, 218024)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = base.F64_convert_i32_u(gB)
	cT = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = cT
	mO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = mO
	mP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = mP
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = mQ
	Fn2020(m, b+7120, b+2480, 1084688, b+2464)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
bZ:
	mR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = mR
	mS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = mS
	goto bE
bC:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(bf)
	goto bD
bP:
	Fn418(m, b+4912, l1)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	goto bR
d:
	cO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = cO
	bi = 2
	Fn1511(m, b+4560, bi)
	a = m.M
	sf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	n = e + base.I32_trunc_sat_f64_u(sf)
	sg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*float64)(unsafe.Add(a, uint32(n)+24)) = sg
	my = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(my)
	sh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*float64)(unsafe.Add(a, uint32(n)+32)) = sh
	mz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*uint8)(unsafe.Add(a, uint32(n)+17)) = uint8(mz)
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(bi)
	bj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[277])))
	if bj != 0 {
		goto b0
	}
	gu = Fn3774(m, 217992)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = base.F64_convert_i32_u(gu)
	cQ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = cQ
	mA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = mA
	mB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = mB
	mC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = mC
	Fn2020(m, b+7120, b+2560, 1084616, b+2544)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	o = b + 4560
	goto e
bQ:
	bg = base.I32_wrap_i64(aj)
	bh = base.I32_wrap_i64(cN)
	if bh&-129 != 67 {
		goto b1
	}
	if bg&-129 == 67 {
		goto b2
	}
b1:
	if bh != bg {
		goto d
	}
	if base.I32_trunc_sat_f64_u(eD) != base.I32_trunc_sat_f64_u(aD) {
		goto d
	}
	o = b + 4672
	goto e
b2:
	mu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = mu
	mv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = mv
	mw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = mw
	mx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = mx
	gt = Fn3787(m, b+2592, b+2576)
	a = m.M
	if gt == 0 {
		goto d
	}
	o = b + 4672
	goto e
b0:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(bj)
	o = b + 4560
	goto e
bT:
	if 9218868437227405311 < base.I64_reinterpret_f64(C)&9223372036854775807 {
		bl = 0
		goto b3
	}
	eE = float64(4.294967296e+09)
	aE = base.F64_copysign(base.F64_sub(C, base.F64_mul(base.F64_trunc(base.F64_mul(C, float64(2.3283064365386963e-10))), eE)), C)
	if base.F64_lt(aE, float64(0)) != 0 {
		goto b4
	}
	eF = aE
b5:
	bl = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(eF))
b3:
	bm = bl
	goto bU
b4:
	eF = base.F64_add(aE, eE)
	goto b5
bW:
	if 9218868437227405311 < base.I64_reinterpret_f64(D)&9223372036854775807 {
		bo = 0
		goto b6
	}
	eG = float64(4.294967296e+09)
	aF = base.F64_copysign(base.F64_sub(D, base.F64_mul(base.F64_trunc(base.F64_mul(D, float64(2.3283064365386963e-10))), eG)), D)
	if base.F64_lt(aF, float64(0)) != 0 {
		goto b7
	}
	eH = aF
b8:
	bo = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(eH))
b6:
	bp = bo
	goto bX
b7:
	eH = base.F64_add(aF, eG)
	goto b8
bY:
	*(*uint16)(unsafe.Add(a, uint32(p)+6)) = uint16(br)
	goto bZ
ak:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = 2
	if X != 0 {
		goto b9
	}
	eJ = float64(0)
ca:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = eJ
	if X == 0 {
		goto ap
	}
	goto al
b9:
	eJ = float64(1)
	goto ca
an:
	if 9218868437227405311 < base.I64_reinterpret_f64(E)&9223372036854775807 {
		bt = 0
		goto cb
	}
	eK = float64(4.294967296e+09)
	aG = base.F64_copysign(base.F64_sub(E, base.F64_mul(base.F64_trunc(base.F64_mul(E, float64(2.3283064365386963e-10))), eK)), E)
	if base.F64_lt(aG, float64(0)) != 0 {
		goto cc
	}
	eL = aG
cd:
	bt = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(eL))
cb:
	bu = bt
	goto ao
cc:
	eL = base.F64_add(aG, eK)
	goto cd
y:
	np = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = np
	nq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = nq
	nr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = nr
	ns = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = ns
	Fn3806(m, b+7120, b+2192, 148216, 1596032)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	nt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = nt
	nu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = nu
	nv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[236])))
	if nv == 1 {
		bv = b + 4960
		goto ce
	}
	nw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = nw
	nx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = nx
	Fn1523(m, b+7120, b+2176)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	bv = b + 7120
ce:
	F = *(*float64)(unsafe.Add(a, uint32(bv)))
	if base.F64_lt(base.F64_abs(F), float64(9.223372036854776e+18)) == 0 {
		goto cf
	}
	bx = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(F))
cg:
	ny = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[237])))
	if ny == 1 {
		by = b + 4944
		goto ch
	}
	nz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[237])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = nz
	nA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = nA
	Fn1523(m, b+9168, b+2160)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	by = b + 9168
ch:
	G = *(*float64)(unsafe.Add(a, uint32(by)))
	if base.F64_lt(base.F64_abs(G), float64(9.223372036854776e+18)) == 0 {
		goto ci
	}
	bA = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(G))
cj:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = 2
	if bA&bx != 0 {
		goto ck
	}
	eS = float64(0)
cl:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = eS
	goto m
aq:
	if ak == 0 {
		goto m
	}
	nn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = nn
	no = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[230])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = no
	gX = Fn3680(m, b+2208)
	a = m.M
	if gX == 0 {
		goto m
	}
	goto y
cf:
	if 9218868437227405311 < base.I64_reinterpret_f64(F)&9223372036854775807 {
		bw = 0
		goto cm
	}
	eO = float64(4.294967296e+09)
	aH = base.F64_copysign(base.F64_sub(F, base.F64_mul(base.F64_trunc(base.F64_mul(F, float64(2.3283064365386963e-10))), eO)), F)
	if base.F64_lt(aH, float64(0)) != 0 {
		goto cn
	}
	eP = aH
co:
	bw = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(eP))
cm:
	bx = bw
	goto cg
cn:
	eP = base.F64_add(aH, eO)
	goto co
ci:
	if 9218868437227405311 < base.I64_reinterpret_f64(G)&9223372036854775807 {
		bz = 0
		goto cp
	}
	eQ = float64(4.294967296e+09)
	aI = base.F64_copysign(base.F64_sub(G, base.F64_mul(base.F64_trunc(base.F64_mul(G, float64(2.3283064365386963e-10))), eQ)), G)
	if base.F64_lt(aI, float64(0)) != 0 {
		goto cq
	}
	eR = aI
cr:
	bz = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(eR))
cp:
	bA = bz
	goto cj
cq:
	eR = base.F64_add(aI, eQ)
	goto cr
ck:
	eS = float64(1)
	goto cl
z:
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[278]))))
	if g2 != 7 {
		goto b
	}
	sm = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[279])))
	if base.I32_trunc_sat_f64_u(sm) != 0 {
		goto b
	}
	nE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = nE
	nF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = nF
	Fn3806(m, b+7120, b+2128, 88496, 1592576)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	if cW == 0 {
		goto cs
	}
	if cW != 7 {
		goto F
	}
	sn = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	if base.I32_trunc_sat_f64_u(sn) != 0 {
		goto F
	}
cs:
	g4 = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[278]))) = uint8(g4)
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[279]))) = 0
ct:
	Fn3723(m, l1)
	a = m.M
	goto b
ar:
	if al == 0 {
		goto b
	}
	nC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = nC
	nD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = nD
	g1 = Fn3680(m, b+2144)
	a = m.M
	if g1 == 0 {
		goto b
	}
	goto z
F:
	nG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = nG
	nH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = nH
	Fn3806(m, b+7120, b+2112, 88496, 1592648)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	so = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	cX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[278]))) = uint8(cX)
	*(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[279]))) = so
	if uint32(base.I32_wrap_i64(cX)) < 3 {
		goto b
	}
	goto ct
as:
	*(*uint16)(unsafe.Add(a, uint32(q)+6)) = uint16(bC)
	goto at
cu:
	Fn3694(m, 42, 85048)
	a = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	Fn3694(m, 42, 85048)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	Fn3694(m, 42, 85048)
	a = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
au:
	Fn3694(m, 42, 85048)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	if f == 0 {
		goto cu
	}
	goto aF
av:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = 2
	sr = *(*float64)(unsafe.Add(a, uint32(l2)))
	bD = base.I32_trunc_sat_f64_u(sr)
	if bD != 0 {
		goto cv
	}
	eV = float64(0)
cw:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = eV
	if bD == 0 {
		goto G
	}
	goto aw
cv:
	eV = float64(1)
	goto cw
H:
	oV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[237])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = oV
	oW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = oW
	goto G
A:
	di = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = di
	Fn3806(m, b+4560, b+1648, 88560, 1697480)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	oN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = oN
	oO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = oO
	oP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233])))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = oP
	oQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = oQ
	oR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = oR
	oS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = oS
	Fn2464(m, b+7120, b+1632, b+1616, b+1600)
	a = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	oT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = oT
	oU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = oU
	goto H
ax:
	ht = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(eW))+12))
	if ht == 0 {
		goto cx
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = de
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = dd
	Fn3806(m, b+7120, b+1888, 88560, 1596680)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	df = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = df
	oy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233])))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = oy
	oz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = oz
	oA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = oA
	oB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = oB
	Fn2464(m, b+7120, b+1872, b+1856, b+1840)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	oC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = oC
	oD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = oD
cy:
	oL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = oL
	oM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = oM
	goto H
ay:
	hm = Fn3696(m, bG, 72)
	a = m.M
	r = hm
	goto az
aD:
	if 9218868437227405311 < base.I64_reinterpret_f64(H)&9223372036854775807 {
		bL = 0
		goto cz
	}
	eX = float64(4.294967296e+09)
	aJ = base.F64_copysign(base.F64_sub(H, base.F64_mul(base.F64_trunc(base.F64_mul(H, float64(2.3283064365386963e-10))), eX)), H)
	if base.F64_lt(aJ, float64(0)) != 0 {
		goto cA
	}
	eY = aJ
cB:
	bL = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(eY))
cz:
	bM = bL
	goto aE
cA:
	eY = base.F64_add(aJ, eX)
	goto cB
cx:
	bN = int32(*(*uint8)(unsafe.Add(a, _consts[242])))
	bO = 72
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(bN<<1)+uint32(_consts[221]))))
	Z = bN * 12
	N = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[222])))
	hw = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[223])))
	if uint32(hw) <= uint32(N) {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[222]))) = N + bP
	hx = *(*int32)(unsafe.Add(a, _consts[224]))
	*(*uint8)(unsafe.Add(a, uint32(hx+int32(uint32(N)>>4)))) = uint8(bO)
	I = N
cD:
	O = e + I
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = I + 16
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(O))) = bQ
	oE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = oE
	oF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = oF
	Fn3768(m, I, bQ, b+1824)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = base.F64_convert_i32_u(I)
	dh = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = dh
	oG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233])))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = oG
	oH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = oH
	oI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = oI
	Fn1774(m, b+7120, b+1808, b+1792)
	a = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	oJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = oJ
	oK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = oK
	goto cy
cC:
	hy = Fn3696(m, bP, bO)
	a = m.M
	I = hy
	goto cD
w:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = i
	do = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3744)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = do
	st = *(*float64)(unsafe.Add(a, uint32(d)+3736))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = st
	pl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = pl
	pm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = pm
	pn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = pn
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = do
	Fn1170(m, l4, l1, b+1328, b+1312)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	hO = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if hO != 7 {
		goto cE
	}
	su = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(su) == 0 {
		goto f
	}
cE:
	po = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = po
	pp = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = pp
	Fn3806(m, b+7120, b+1296, 101320, 1588184)
	a = m.M
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ap
	pq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = pq
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 37
	aK = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[280])))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[281]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = base.I64_extend_i32_u(P)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[260]))) = aK
	e3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if ap != 1 {
		goto cF
	}
	if P != 1 {
		goto g
	}
	if base.F64_eq(e3, aK) != 0 {
		goto f
	}
g:
	pv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = pv
	pw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = pw
cG:
	px = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(l4))) = px
	dp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = dp
	e4 = *(*float64)(unsafe.Add(a, uint32(l4)))
	dq = dp & 4294967295
	if dq == 7 {
		goto cH
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 4607182418800017408
cI:
	py = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = py
	pz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = pz
	Fn410(m, b+4816, l1)
	a = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	bT = 4
	Fn1511(m, b+4800, bT)
	a = m.M
	sv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	g = e + base.I32_trunc_sat_f64_u(sv)
	sw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = sw
	pA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(pA)
	sx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = sx
	pB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(pB)
	hS = 1793
	*(*uint16)(unsafe.Add(a, uint32(g)+18)) = uint16(hS)
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = 4737786807993761792
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = 0
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(bT)
	bU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[282])))
	if bU != 0 {
		goto cJ
	}
	hT = Fn3774(m, 217336)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = base.F64_convert_i32_u(hT)
	dr = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dr
	pC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = pC
	pD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = pD
	pE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = pE
	Fn2020(m, b+7120, b+1248, 1083968, b+1232)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
cK:
	ds = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = dt
	pF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = pF
	pG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = pG
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ds
	Fn1559(m, b+7120, b+1216, 149152, b+1200, 1588256, 1)
	a = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266]))) = T
	du = 4625759767262920704
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261]))) = du
	dv = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = dv
	U = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[264]))) = U
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265]))) = U
	dw = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3424)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = dw
	sy = *(*float64)(unsafe.Add(a, uint32(d)+3416))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[260]))) = sy
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = dw
	pH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = pH
	Fn1151(m, b+4416, l1, b+1184, b+1168, b+1152, b+1136)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	hX = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	if hX == 0 {
		goto cL
	}
	pI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = pI
	pJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = pJ
	pK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = pK
	pL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = pL
	Fn1559(m, b+7072, b+1120, 147208, b+1104, 1588328, 1)
	a = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = dx
	pM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = pM
	if base.I32_wrap_i64(dx) == 0 {
		goto cM
	}
	pN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = pN
	pO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = pO
	pP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = pP
	pQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = pQ
	Fn1559(m, b+4784, b+1088, 5712, b+1072, 1588400, 1)
	a = m.M
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	pR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = pR
	pS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = pS
	pT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = pT
	pU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = pU
	Fn1559(m, b+4768, b+1056, 146088, b+1040, 1588472, 1)
	a = m.M
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+3728)) = uint8(f)
	sz = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(d)+3720)) = sz
	if uint32(V) < 3 {
		goto cN
	}
	Fn3723(m, l1)
	a = m.M
cN:
	h1 = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+3760)) = uint8(h1)
	dy = 0
	*(*int64)(unsafe.Add(a, uint32(d)+3752)) = dy
	Fn3723(m, l1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = dy
cO:
	pV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = pV
	pW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = pW
	if dq != 7 {
		goto cP
	}
	if base.I32_trunc_sat_f64_u(e4) == 0 {
		goto ah
	}
cP:
	pX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = pX
	pY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = pY
	Fn1143(m, b+4336, l1, b+1024)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	dz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	if 1 < uint64(dz+-1) {
		goto cQ
	}
	e6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	e7 = float64(0)
	if base.F64_gt(e6, e7)|base.F64_lt(e6, e7) == 1 {
		goto I
	}
J:
	if f == 0 {
		goto cR
	}
	dC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = dC
	dD = 4737786807993761792
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = dD
	p3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	p4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = p4
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = p3
	Fn1559(m, b+7120, b+960, 148216, b+944, 1588832, 1)
	a = m.M
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
cS:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
ag:
	if aa&255 == 0 {
		goto x
	}
	pj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = pj
	pk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = pk
	hM = Fn3680(m, b+1344)
	a = m.M
	if hM == 0 {
		goto x
	}
	goto w
f:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 0
	goto cG
cF:
	bR = base.I32_wrap_i64(ap)
	if bR&-129 != 67 {
		goto cT
	}
	if P&127 == 67 {
		goto cU
	}
cT:
	if bR != P {
		goto g
	}
	if base.I32_trunc_sat_f64_u(e3) != base.I32_trunc_sat_f64_u(aK) {
		goto g
	}
	goto f
cU:
	pr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = pr
	ps = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ps
	pt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = pt
	pu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = pu
	hQ = Fn3787(m, b+1280, b+1264)
	a = m.M
	if hQ != 0 {
		goto f
	}
	goto g
cR:
	Fn3694(m, 42, 85048)
	a = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cV:
	Fn3694(m, 42, 85048)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cM:
	Fn3694(m, 42, 85048)
	a = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cL:
	Fn3694(m, 42, 85048)
	a = m.M
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cH:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 2
	bS = base.I32_trunc_sat_f64_u(e4)
	if bS != 0 {
		goto cW
	}
	e5 = float64(0)
cX:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e5
	if bS == 0 {
		goto cO
	}
	goto cI
cW:
	e5 = float64(1)
	goto cX
cJ:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(bU)
	goto cK
I:
	if f == 0 {
		goto cV
	}
	dA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = dA
	dB = 4629700416936869888
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = dB
	p1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	p2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = p2
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = p1
	Fn1559(m, b+7120, b+992, 148216, b+976, 1588760, 1)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	goto cS
cQ:
	if dz == 0 {
		goto J
	}
	pZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = pZ
	p0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = p0
	h3 = Fn3680(m, b+1008)
	a = m.M
	if h3 == 0 {
		goto J
	}
	goto I
ai:
	id = Fn3696(m, bX, bV)
	a = m.M
	J = id
	goto aj
t:
	fa = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[256])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[261]))) = fa
	aq = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[253]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = aq
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[260]))) = fa
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aq
	qm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = qm
	Fn3806(m, b+7104, b+752, 91560, 1587680)
	a = m.M
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	qn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = qn
	qo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = qo
	qp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = qp
	qq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = qq
	qr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = qr
	qs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = qs
	Fn401(m, b+7088, l1, b+736, b+720, b+704)
	a = m.M
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	fb = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[178])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[261]))) = fb
	ar = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[177]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = ar
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[260]))) = fb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ar
	qt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = qt
	Fn3806(m, b+7088, b+688, 91560, 1587752)
	a = m.M
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	dM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[264]))) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263]))) = dN
	qu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = qu
	qv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = qv
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dM
	qw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = qw
	qx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = qx
	Fn401(m, b+7088, l1, b+672, b+656, b+640)
	a = m.M
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	qy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = qy
	qz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = qz
	Fn3806(m, b+7120, b+624, 123240, 1589048)
	a = m.M
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	dO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = dO
	qA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = qA
	qB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[207])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = qB
	bZ = 2
	Fn1511(m, b+7120, bZ)
	a = m.M
	qC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = qC
	qD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = qD
	sA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[234])))
	s = e + base.I32_trunc_sat_f64_u(sA)
	ip = 195
	*(*uint8)(unsafe.Add(a, uint32(s)+16)) = uint8(ip)
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = 4681728757407416320
	sB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[233])))
	*(*float64)(unsafe.Add(a, uint32(s)+32)) = sB
	qE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232])))
	*(*uint8)(unsafe.Add(a, uint32(s)+17)) = uint8(qE)
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(bZ)
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[283])))
	if b0 != 0 {
		goto cY
	}
	iq = Fn3774(m, 217384)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = base.F64_convert_i32_u(iq)
	dQ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dQ
	qF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = qF
	qG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[236])))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = qG
	qH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = qH
	Fn2020(m, b+7120, b+608, 1084040, b+592)
	a = m.M
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
cZ:
	dR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274]))) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[236])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275]))) = dS
	dT = 4626885667169763328
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dT
	dU = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260]))) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = dU
	dV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261]))) = dV
	dW = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dV
	qI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = qI
	qJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[230])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = qJ
	Fn1151(m, b+7072, l1, b+576, b+560, b+544, b+528)
	a = m.M
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	it = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[275])))
	if it == 0 {
		goto c0
	}
	dX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266]))) = dX
	dY = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265]))) = dY
	qK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = qK
	qL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = qL
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dY
	Fn1559(m, b+7104, b+512, 148216, b+496, 1589120, 1)
	a = m.M
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	qM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = qM
	qN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[207]))) = qN
	qO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274]))) = qO
	qP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275]))) = qP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265]))) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266]))) = 0
	if 33030144 <= uint32(b+7120) {
		goto K
	}
	iv = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(iv-(b+7120)) < 131073 {
		goto K
	}
	Fn1427(m, b+7120)
	a = m.M
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
K:
	dZ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = dZ
	d0 = 4619567317775286272
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261]))) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dZ
	qQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = qQ
	qR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228])))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = qR
	qS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266])))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = qS
	qT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265])))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = qT
	qU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[230])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = qU
	qV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = qV
	Fn1151(m, b+7072, l1, b+480, b+464, b+448, b+432)
	a = m.M
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	iy = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[275])))
	if iy == 0 {
		goto c1
	}
	qW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = qW
	qX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = qX
	qY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = qY
	qZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = qZ
	Fn1559(m, b+7104, b+416, 148216, b+400, 1368080, 1)
	a = m.M
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	q0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[226]))) = q0
	q1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = q1
	iA = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[207])))
	if iA == 0 {
		goto c2
	}
	q2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = q2
	q3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[207])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q3
	q4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = q4
	q5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = q5
	Fn1559(m, b+7120, b+384, 5712, b+368, 1589192, 1)
	a = m.M
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	q6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = q6
	q7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = q7
	iC = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228])))
	if iC == 0 {
		goto c3
	}
	q8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = q8
	q9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = q9
	ra = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ra
	rb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = rb
	Fn1559(m, b+7120, b+352, 5712, b+336, 1589264, 1)
	a = m.M
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	rc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = rc
	rd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = rd
	re = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = re
	rf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[207])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = rf
	rg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = rg
	rh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = rh
	Fn1559(m, b+7120, b+320, 149136, b+304, 1589336, 1)
	a = m.M
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	ri = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ri
	rj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = rj
	if f == 0 {
		goto c4
	}
	rk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = rk
	rl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = rl
	rm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = rm
	rn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[207])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = rn
	Fn1559(m, b+4848, b+288, 146088, b+272, 1589408, 1)
	a = m.M
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	ro = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ro
	rp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = rp
	Fn3806(m, b+4832, b+256, 146088, 1589480)
	a = m.M
	iG = m.ExcPending
	if iG != 0 {
		goto a
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[226]))) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d1
	sC = *(*float64)(unsafe.Add(a, uint32(l4)))
	rq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	Fn418(m, b+7120, l1)
	a = m.M
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	sD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	rr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	b1 = 2
	Fn1511(m, b+7104, b1)
	a = m.M
	sE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[263])))
	t = e + base.I32_trunc_sat_f64_u(sE)
	*(*uint8)(unsafe.Add(a, uint32(t)+16)) = uint8(rq)
	*(*uint8)(unsafe.Add(a, uint32(t)+17)) = uint8(rr)
	*(*float64)(unsafe.Add(a, uint32(t)+32)) = sD
	*(*float64)(unsafe.Add(a, uint32(t)+24)) = sC
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(b1)
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[271])))
	if b2 != 0 {
		goto c5
	}
	iI = Fn3774(m, 217480)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[260]))) = base.F64_convert_i32_u(iI)
	d3 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d3
	rs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = rs
	rt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = rt
	ru = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ru
	Fn2020(m, b+9168, b+240, 1084184, b+224)
	a = m.M
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
c6:
	rv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = rv
	rw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = rw
	iK = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	if iK == 0 {
		goto c7
	}
	rx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = rx
	ry = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ry
	rz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = rz
	rA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = rA
	Fn1559(m, b+7120, b+208, 149152, b+192, 1589768, 1)
	a = m.M
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	rB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = rB
	rC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = rC
	rD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	rE = *(*int64)(unsafe.Add(a, uint32(l2)))
	rF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = rF
	rG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = rG
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = rE
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = rD
	rH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = rH
	rI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = rI
	Fn1173(m, b+4768, l1, b+176, b+160, b+144)
	a = m.M
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	iN = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	if iN == 0 {
		goto c8
	}
	rJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = rJ
	rK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = rK
	rL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = rL
	rM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = rM
	Fn1559(m, b+7120, b+128, 148232, b+112, 1589912, 1)
	a = m.M
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	d4 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[272]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = d4
	sF = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[273])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = sF
	rN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = rN
	rO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = rO
	rP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = rP
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d4
	Fn1559(m, b+4736, b+96, 149152, b+80, 1589984, 1)
	a = m.M
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	d5 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = d5
	d6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d5
	rQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = rQ
	rR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = rR
	Fn979(m, l0, l1, b+64, b+48)
	a = m.M
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	goto c
af:
	if dL == 0 {
		goto u
	}
	qk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205])))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = qk
	ql = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204])))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ql
	ij = Fn3680(m, b+768)
	a = m.M
	if ij == 0 {
		goto u
	}
	goto t
cY:
	*(*uint16)(unsafe.Add(a, uint32(s)+6)) = uint16(b0)
	goto cZ
c8:
	Fn3694(m, 42, 85048)
	a = m.M
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c7:
	Fn3694(m, 42, 85048)
	a = m.M
	iW = m.ExcPending
	if iW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c4:
	Fn3694(m, 42, 85048)
	a = m.M
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c3:
	Fn3694(m, 42, 85048)
	a = m.M
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c2:
	Fn3694(m, 42, 85048)
	a = m.M
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c1:
	Fn3694(m, 42, 85048)
	a = m.M
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c0:
	Fn3694(m, 42, 85048)
	a = m.M
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c5:
	*(*uint16)(unsafe.Add(a, uint32(t)+6)) = uint16(b2)
	goto c6
}
func Fn2089(m *base.Module) {
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2511(m *base.Module) {
	a := m.M
	var ax, b, ay, az, g, aA, aB, aC, aD, aE, aF, aG, aH, aI, i, aJ int32
	var aK, aL, aM, aN, c, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int32
	var aZ, a0, a1, a2, a3, a4, H, I, J, F, A, a5, a6, a7, a8, B int32
	var a9, K, ba, L, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm int32
	var bn, bo, bp, bq, br, bs, bt, bu int32
	var j, N, O, bv, bw, k, P, Q, bx, by, l, R, S, bz, bA, n int64
	var T, U, bB, bC, o, V, W, bD, bE, y, f, X, Y, bF, bG, p int64
	var Z, aa, bH, bI, q, ab, ac, bJ, bK, C, d, e, ad, ae, af, bL int64
	var bM, r, ag, ah, bN, bO, s, ai, aj, h, bP, bQ, ak, al, bR, bS int64
	var t, am, an, bT, bU, u, ao, ap, bV, bW, v, aq, ar, bX, bY, w int64
	var as, at, bZ, b0, x, au, av, b1, b2, aw, G, D, E, z int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = aF, aH, aK, aM, aP, aR, aT, aV, aX, aZ, a1, a3, bd, be
	ax = m.G0
	b = ax - 3696
	m.G0 = b
	if 33030144 <= uint32(b+1648) {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ay-(b+1648)) < 131073 {
		goto b
	}
	Fn1427(m, b+1648)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
b:
	g = 0
	*(*int32)(unsafe.Add(a, _consts[284])) = g
	*(*int32)(unsafe.Add(a, _consts[99])) = g
	*(*int32)(unsafe.Add(a, _consts[285])) = g
	*(*int32)(unsafe.Add(a, _consts[286])) = g
	*(*int32)(unsafe.Add(a, _consts[287])) = g
	*(*int32)(unsafe.Add(a, _consts[288])) = g
	*(*int32)(unsafe.Add(a, _consts[289])) = g
	*(*int32)(unsafe.Add(a, _consts[290])) = g
	*(*int32)(unsafe.Add(a, _consts[291])) = g
	*(*int32)(unsafe.Add(a, _consts[292])) = g
	*(*int32)(unsafe.Add(a, _consts[293])) = g
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = j
	N = 4658868261398511616
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = N
	O = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = N
	Fn2097(m, b+1632, b+800, b+784, b+768)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = 0
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[294])) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[295])) = bw
	*(*int32)(unsafe.Add(a, _consts[100])) = aB
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = k
	P = 4662597804839927808
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = P
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = P
	Fn2097(m, b+1632, b+752, b+736, b+720)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = 0
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[296])) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[297])) = by
	*(*int32)(unsafe.Add(a, _consts[298])) = aD
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = l
	R = 4663415841490993152
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = R
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = R
	Fn2097(m, b+1632, b+704, b+688, b+672)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = 0
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[299])) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[300])) = bA
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = n
	T = 4664075548467658752
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = T
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = T
	Fn2097(m, b+1632, b+656, b+640, b+624)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = 0
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[301])) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[302])) = bC
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = o
	V = 4690672459865653248
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = V
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = V
	Fn2097(m, b+1632, b+608, b+592, b+576)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	i = 0
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[303])) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[304])) = bE
	*(*int32)(unsafe.Add(a, _consts[305])) = -1
	y = 1
	*(*int64)(unsafe.Add(a, _consts[306])) = y
	f = 0
	*(*int64)(unsafe.Add(a, _consts[307])) = f
	*(*int64)(unsafe.Add(a, _consts[308])) = y
	*(*int64)(unsafe.Add(a, _consts[309])) = f
	*(*int64)(unsafe.Add(a, _consts[310])) = y
	*(*int64)(unsafe.Add(a, _consts[311])) = f
	*(*int64)(unsafe.Add(a, _consts[312])) = y
	*(*int64)(unsafe.Add(a, _consts[313])) = f
	*(*int64)(unsafe.Add(a, _consts[314])) = f
	*(*int64)(unsafe.Add(a, _consts[315])) = y
	*(*int32)(unsafe.Add(a, _consts[316])) = i
	*(*int32)(unsafe.Add(a, _consts[317])) = i
	*(*int32)(unsafe.Add(a, _consts[318])) = i
	*(*int32)(unsafe.Add(a, _consts[319])) = i
	*(*int32)(unsafe.Add(a, _consts[320])) = i
	*(*int32)(unsafe.Add(a, _consts[321])) = i
	*(*int32)(unsafe.Add(a, _consts[322])) = i
	*(*int64)(unsafe.Add(a, _consts[323])) = f
	*(*int64)(unsafe.Add(a, _consts[324])) = y
	*(*int64)(unsafe.Add(a, _consts[325])) = y
	*(*int64)(unsafe.Add(a, _consts[326])) = f
	*(*int32)(unsafe.Add(a, _consts[327])) = i
	*(*int32)(unsafe.Add(a, _consts[328])) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = f
	X = 4680302690826190848
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = X
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = X
	Fn2097(m, b+1632, b+560, b+544, b+528)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = 0
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[329])) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[330])) = bG
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = p
	Z = 4672761690327089152
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = Z
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = Z
	Fn2097(m, b+1632, b+512, b+496, b+480)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = 0
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[331])) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[332])) = bI
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = q
	ab = 4680377457616879616
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ab
	ac = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ab
	Fn2097(m, b+1632, b+464, b+448, b+432)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	c = 0
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[333])) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[334])) = bK
	C = 2
	*(*int64)(unsafe.Add(a, _consts[335])) = C
	d = 0
	*(*int64)(unsafe.Add(a, _consts[336])) = d
	e = 1
	*(*int64)(unsafe.Add(a, _consts[337])) = e
	*(*int64)(unsafe.Add(a, _consts[338])) = d
	*(*int64)(unsafe.Add(a, _consts[339])) = C
	*(*int64)(unsafe.Add(a, _consts[340])) = d
	*(*int64)(unsafe.Add(a, _consts[341])) = e
	*(*int64)(unsafe.Add(a, _consts[342])) = d
	*(*int64)(unsafe.Add(a, _consts[343])) = d
	*(*int64)(unsafe.Add(a, _consts[344])) = e
	*(*int64)(unsafe.Add(a, _consts[345])) = e
	*(*int64)(unsafe.Add(a, _consts[346])) = d
	*(*int32)(unsafe.Add(a, _consts[347])) = c
	*(*int32)(unsafe.Add(a, _consts[348])) = c
	*(*int32)(unsafe.Add(a, _consts[349])) = c
	*(*int32)(unsafe.Add(a, _consts[350])) = c
	*(*int32)(unsafe.Add(a, _consts[351])) = c
	*(*int32)(unsafe.Add(a, _consts[352])) = c
	*(*int64)(unsafe.Add(a, _consts[353])) = d
	*(*int64)(unsafe.Add(a, _consts[354])) = e
	*(*int32)(unsafe.Add(a, _consts[355])) = 1
	*(*int64)(unsafe.Add(a, _consts[356])) = d
	*(*int64)(unsafe.Add(a, _consts[357])) = e
	*(*int64)(unsafe.Add(a, _consts[358])) = d
	*(*int64)(unsafe.Add(a, _consts[359])) = e
	*(*int64)(unsafe.Add(a, _consts[360])) = e
	*(*int64)(unsafe.Add(a, _consts[361])) = d
	*(*int64)(unsafe.Add(a, _consts[362])) = e
	*(*int64)(unsafe.Add(a, _consts[363])) = d
	*(*int32)(unsafe.Add(a, _consts[364])) = c
	*(*int32)(unsafe.Add(a, _consts[365])) = c
	*(*int32)(unsafe.Add(a, _consts[366])) = c
	*(*int32)(unsafe.Add(a, _consts[367])) = c
	*(*int32)(unsafe.Add(a, _consts[368])) = c
	*(*int32)(unsafe.Add(a, _consts[369])) = c
	*(*int32)(unsafe.Add(a, _consts[370])) = c
	*(*int32)(unsafe.Add(a, _consts[371])) = c
	*(*int64)(unsafe.Add(a, _consts[372])) = d
	*(*int64)(unsafe.Add(a, _consts[373])) = e
	*(*int64)(unsafe.Add(a, _consts[374])) = d
	*(*int64)(unsafe.Add(a, _consts[375])) = e
	*(*int64)(unsafe.Add(a, _consts[376])) = d
	*(*int64)(unsafe.Add(a, _consts[377])) = e
	*(*int64)(unsafe.Add(a, _consts[378])) = d
	*(*int64)(unsafe.Add(a, _consts[379])) = C
	*(*int64)(unsafe.Add(a, _consts[380])) = d
	*(*int64)(unsafe.Add(a, _consts[381])) = e
	*(*int64)(unsafe.Add(a, _consts[382])) = C
	*(*int64)(unsafe.Add(a, _consts[383])) = d
	*(*int64)(unsafe.Add(a, _consts[384])) = d
	*(*int64)(unsafe.Add(a, _consts[385])) = e
	*(*int32)(unsafe.Add(a, _consts[386])) = c
	*(*int32)(unsafe.Add(a, _consts[387])) = c
	*(*int32)(unsafe.Add(a, _consts[388])) = c
	*(*int32)(unsafe.Add(a, _consts[389])) = c
	*(*int64)(unsafe.Add(a, _consts[390])) = d
	*(*int64)(unsafe.Add(a, _consts[391])) = e
	*(*int64)(unsafe.Add(a, _consts[392])) = d
	*(*int64)(unsafe.Add(a, _consts[393])) = e
	*(*int64)(unsafe.Add(a, _consts[394])) = d
	*(*int64)(unsafe.Add(a, _consts[395])) = e
	*(*int64)(unsafe.Add(a, _consts[396])) = e
	*(*int64)(unsafe.Add(a, _consts[397])) = d
	*(*int32)(unsafe.Add(a, _consts[398])) = c
	*(*int32)(unsafe.Add(a, _consts[399])) = c
	*(*int32)(unsafe.Add(a, _consts[400])) = c
	*(*int32)(unsafe.Add(a, _consts[401])) = c
	*(*int32)(unsafe.Add(a, _consts[402])) = c
	*(*int32)(unsafe.Add(a, _consts[403])) = c
	*(*int32)(unsafe.Add(a, _consts[404])) = c
	*(*int32)(unsafe.Add(a, _consts[405])) = c
	*(*int32)(unsafe.Add(a, _consts[406])) = c
	*(*int32)(unsafe.Add(a, _consts[407])) = c
	*(*int32)(unsafe.Add(a, _consts[408])) = c
	*(*int64)(unsafe.Add(a, _consts[409])) = 72
	*(*int64)(unsafe.Add(a, _consts[410])) = 4697255029822717952
	ad = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ad
	ae = 4679804062302994432
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = d
	af = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	Fn1512(m, b+1632, b+416, b+400, b+384)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = 0
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[411])) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[412])) = bM
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = r
	ag = 4677155338791682048
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ag
	ah = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ag
	Fn2097(m, b+1632, b+368, b+352, b+336)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = 0
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[413])) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[414])) = bO
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = s
	ai = 4677166333907959808
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ai
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ai
	Fn2097(m, b+1632, b+320, b+304, b+288)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = 0
	h = 0
	*(*int64)(unsafe.Add(a, _consts[415])) = h
	*(*int64)(unsafe.Add(a, _consts[416])) = h
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[417])) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[418])) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = h
	ak = 4677661114140459008
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ak
	al = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ak
	Fn2097(m, b+1632, b+272, b+256, b+240)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = 0
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[419])) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[420])) = bS
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = t
	am = 4678113013419474944
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = am
	an = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = am
	Fn2097(m, b+1632, b+224, b+208, b+192)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = 0
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[421])) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[422])) = bU
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = u
	ao = 4678131705117147136
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ao
	ap = 195
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ao
	Fn2097(m, b+1632, b+176, b+160, b+144)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = 0
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[423])) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[424])) = bW
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = v
	aq = 4678137202675286016
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aq
	ar = 195
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aq
	Fn2097(m, b+1632, b+128, b+112, b+96)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = 0
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[425])) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[426])) = bY
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = w
	as = 4678142700233424896
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = as
	at = 195
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = as
	Fn2097(m, b+1632, b+80, b+64, b+48)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = 0
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[427])) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[428])) = b0
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = x
	au = 4678148197791563776
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = au
	av = 195
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = av
	*(*int64)(unsafe.Add(a, uint32(b))) = au
	Fn2097(m, b+1632, b+32, b+16, b)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	H = 0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[429])) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[430])) = b2
	aw = 195
	*(*int64)(unsafe.Add(a, _consts[431])) = aw
	G = 0
	*(*int64)(unsafe.Add(a, _consts[432])) = G
	*(*int64)(unsafe.Add(a, _consts[433])) = aw
	*(*int64)(unsafe.Add(a, _consts[434])) = G
	*(*int64)(unsafe.Add(a, _consts[435])) = 1
	*(*int64)(unsafe.Add(a, _consts[436])) = G
	*(*int32)(unsafe.Add(a, _consts[437])) = H
	I = int32(*(*uint8)(unsafe.Add(a, _consts[438])))
	J = int32(*(*uint16)(unsafe.Add(a, uint32(I<<1)+uint32(_consts[221]))))
	F = I * 12
	A = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[222])))
	a5 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[223])))
	if uint32(a5) <= uint32(A) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[222]))) = A + J
	a6 = *(*int32)(unsafe.Add(a, _consts[224]))
	a7 = 37
	*(*uint8)(unsafe.Add(a, uint32(a6+int32(uint32(A)>>4)))) = uint8(a7)
	B = A
d:
	a9 = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(a9+B))) = H
	K = 0
	ba = *(*int32)(unsafe.Add(a, _consts[46]))
	L = ba + B + K
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(L)+16)) = uint8(K)
	bb = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(bb+B)+4)) = 1
	bc = 0
	bd = Fn3773(m, bc, 1)
	a = m.M
	be = 8
	D = 195
	*(*int64)(unsafe.Add(a, _consts[439])) = D
	*(*int64)(unsafe.Add(a, _consts[440])) = 4687515761982308352
	E = 7
	*(*int64)(unsafe.Add(a, _consts[441])) = E
	z = 0
	*(*int64)(unsafe.Add(a, _consts[442])) = z
	*(*int64)(unsafe.Add(a, _consts[443])) = E
	*(*int64)(unsafe.Add(a, _consts[444])) = z
	*(*int64)(unsafe.Add(a, _consts[445])) = E
	*(*int64)(unsafe.Add(a, _consts[446])) = z
	*(*int64)(unsafe.Add(a, _consts[447])) = E
	*(*int64)(unsafe.Add(a, _consts[448])) = z
	*(*int64)(unsafe.Add(a, _consts[449])) = z
	*(*int64)(unsafe.Add(a, _consts[450])) = z
	*(*int64)(unsafe.Add(a, _consts[451])) = D
	*(*int64)(unsafe.Add(a, _consts[452])) = 4687518235883470848
	*(*int64)(unsafe.Add(a, _consts[453])) = D
	*(*int64)(unsafe.Add(a, _consts[454])) = 4687523458563702784
	*(*int64)(unsafe.Add(a, _consts[455])) = D
	*(*int64)(unsafe.Add(a, _consts[456])) = 4687888771302031360
	Fn2410(m)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	Fn2359(m)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	Fn2360(m)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	Fn2361(m)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	Fn2362(m)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	Fn2363(m)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	Fn2364(m)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	Fn2365(m)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	Fn2366(m)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	Fn2367(m)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	Fn2368(m)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	Fn1484(m)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	Fn1485(m)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	Fn1486(m)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	Fn709(m)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	Fn1596(m, b+1632)
	a = m.M
	bu = m.ExcPending
	if bu == 0 {
		m.G0 = b + 3696
		return
	}
a:
	return
c:
	a8 = Fn3696(m, J, 37)
	a = m.M
	B = a8
	goto d
}
