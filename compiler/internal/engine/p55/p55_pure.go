package p55

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p54"
	"unsafe"
)

func Fn1054(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f7, b, f8, f9, ga, g, f, d, gb, gc, gd, k, ge, gf, gg, gh int32
	var gi, gj, a3, gk, gl, gm, a4, gn, gp, gq, a5, gr, gs, a6, a7, gt int32
	var gu, gv, gw, a8, aP, gx, gy, gz, a9, gA, gB, gC, ba, aQ, gD, gE int32
	var gF, gG, gH, gI, gJ, gK, gL, gM, bb, bc, gN, gO, gP, gQ, gR, gS int32
	var gT, gU, bd, gV, gW, gX, be, aR, gY, gZ, g0, g1, bf, g2, g3, g4 int32
	var g5, g6, g7, g8, bg, g9, ha, hb, hc, hd, he, hf, bh, bi, hg, hh int32
	var hi, bj, hj, hk, hl, hm, hn, ho, hp, hq, bk, hr, hs, ht, hu, hv int32
	var hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK, hL int32
	var Z, aa, bl, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, bm int32
	var hY, aS, aT, hZ, bn, aU, h, bo, h0, h1, h2, h3, h4, h5, bp, h6 int32
	var h7, h8, R, ab, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, ik, il int32
	var im, in, io, ip, iq, ir, is, ac, ad, it, iu, bq, iv, iw, ix, iy int32
	var iz, iA, iB, iC, iD, iE, iF, iG, iH, iI, iJ, iK, iL, iM, iN, iO int32
	var iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ, i0, i1, i2, i3, i4 int32
	var i5, i6, i7, i8, i9, ja, jb, jc, jd, je, jf, jg, jh, ji, jj, jk int32
	var jl, jm, jn, jo, jp, jq, jr, js, jt, ae, af, ju, jv, br, jw, jx int32
	var jy, jz, jA, jB, jC, jD, jE, jF, jG, jH, jI, jJ, ag, ah, jK, jL int32
	var bs, jM, jN, jO, jP, jQ, jR, jS, jT, jU, jV, jW, ai, aj, jX, jY int32
	var bt, jZ, j0, j1, j2, ak, al, bu, j3, j4, bv, j5, j6, j7, j8, am int32
	var an, j9, ka, bw, kb, kc, kd, ke, kf, kg, kh, ao, ap, bx, ki, kj int32
	var by, kk, kl, km, kn, ko, kp, kq, kr, ks, kt, ku, kv, kw, kx, ky int32
	var l, e, kz, kA, kB, kC, kD, kE, kF, kG, kH, kI, kJ, kK, kL, kM int32
	var kN, kO, kP, kQ, kR, kS, kT, kU, kV, kW, bz, kX, kY, kZ, k0, bA int32
	var k1, aV, aW, k2, bB, aX, i, bC, k3, k4, k5, k6, k7, k8, k9, la int32
	var lb, aq, lc, ld, le, lf, lg, lh, li, lj, lk, ll, lm, ln, lo, lp int32
	var lq, lr, ls, lt, lu, lv, lw, lx, ly, lz, lA, lB, lC, lD, lE, lF int32
	var lG, lH, lI, lJ, lK, lL, ar, as, bD, bE, lM, lN, lO, lP, lQ int32
	var c, aY, bF, lR, lS, bG, bH, lT, lU, bI, bJ, lV, lW, bK, bL, lX int64
	var lY, bM, bN, lZ, l7, bO, bP, l8, l9, bQ, bR, ma, mb, bS, bT, mc int64
	var md, bU, bV, me, mf, bW, bX, mg, mh, bY, bZ, mi, mj, b0, b1, mk int64
	var ml, b2, mm, mn, mo, mp, n, mq, mr, ms, mt, mu, mv, b3, mw, mx int64
	var b4, b5, my, mz, b6, b7, mA, mB, b8, b9, mC, mD, ca, mE, mF, mG int64
	var mH, cb, cc, cd, ce, mI, mJ, cf, mK, mL, cg, ch, mM, mN, ci, cj int64
	var mO, mP, ck, cl, mQ, mR, cm, mS, mT, mU, mV, cn, co, cp, cq, mW int64
	var mX, cr, mY, mZ, cs, m0, m1, m2, m3, ct, cu, cv, cw, m4, m5, cx int64
	var m6, m7, cy, cz, m8, m9, cA, na, nb, nc, nd, o, ne, nf, ng, nh int64
	var ni, nj, cB, nk, nl, cC, cD, nm, nn, cE, cF, no, np, cG, nq, nr int64
	var ns, nt, p, nu, nv, nw, nx, ny, nz, nA, nB, nC, nD, q, nE, nF int64
	var nG, nH, nI, nJ, cH, nK, nL, cI, nM, nN, nO, nP, nQ, nR, nS, nT int64
	var nU, nV, nW, nX, nY, nZ, n0, n1, n2, n3, cJ, n4, n5, n6, n7, n8 int64
	var n9, oa, ob, oc, od, oe, of, og, cK, oh, oi, cL, oj, ok, ol, om int64
	var r, on, oo, op, oq, or, os, cM, ot, ou, cN, ov, ow, aZ, cO, cP int64
	var cQ, ox, oy, oz, oA, N, oB, oC, O, cR, cS, oD, oE, oF, oG, oH int64
	var cT, cU, oI, cV, oJ, cW, cX, s, oK, oL, oM, oN, oO, oP, oQ, oR int64
	var oS, oT, t, oU, oV, oW, oX, oY, oZ, o0, o1, o2, o3, u, o4, o5 int64
	var o6, o7, o8, o9, cY, pa, pb, cZ, pc, pd, pe, pf, c0, c1, c2, c3 int64
	var pg, ph, c4, c5, c6, c7, c8, c9, pi, at, da, db, pj, pk, pl, pm int64
	var pn, dc, dd, po, pp, pq, pr, ps, pt, pu, pv, v, pw, px, py, pz int64
	var pA, pB, de, pC, pD, df, pE, pF, pG, pH, w, pI, pJ, pK, pL, pM int64
	var pN, dg, pO, pP, dh, pQ, pR, pS, pT, x, pU, pV, pW, pX, pY, pZ int64
	var p0, p1, p2, p3, y, p4, p5, p6, p7, p8, p9, di, qa, qb, dj, qc int64
	var qd, qe, qf, z, qg, qh, qi, qj, qk, ql, dk, qm, qn, dl, qo, qp int64
	var qq, qr, A, qs, qt, qu, qv, qw, qx, dm, qy, qz, dn, qA, qB, qC int64
	var qD, B, qE, qF, qG, qH, qI, qJ, do, qK, qL, dp, qM, qN, qO, qP int64
	var C, qQ, qR, qS, qT, qU, qV, dq, qW, qX, dr, qY, qZ, q0, q1, D int64
	var q2, q3, q4, q5, q6, q7, ds, q8, q9, dt, ra, rb, rc, rd, du, dv int64
	var dw, dx, re, rf, dy, dz, dA, dB, dC, dD, rg, au, dE, dF, rh, ri int64
	var rj, rk, rl, rm, rn, dG, dH, ro, rp, rq, rr, rs, rt, ru, rv, rw int64
	var rx, E, ry, rz, rA, rB, rC, rD, dI, rE, rF, dJ, rG, rH, rI, rJ int64
	var dK, dL, dM, dN, rK, rL, dO, dP, dQ, dR, dS, dT, rM, av, dU, dV int64
	var rN, rO, rP, rQ, rR, rS, rT, dW, dX, rU, rV, rW, rX, rY, rZ, r0 int64
	var r1, r2, r3, F, r4, r5, r6, r7, r8, r9, sa, sb, dY, dZ, sc, sd int64
	var se, sf, d0, d1, d2, d3, d4, d5, sg, aw, d6, d7, sh, si, sj, sk int64
	var sl, d8, d9, sm, sn, so, sp, ea, eb, ec, ed, ee, ef, sq, ax, eg int64
	var eh, sr, ss, st, su, sv, ei, ej, sw, sx, sy, sz, ek, el, em, en int64
	var eo, ep, sA, ay, eq, er, sB, sC, sD, es, sE, sF, et, sG, sH, sI int64
	var sJ, eu, ev, ew, ex, sK, sL, ey, ez, eA, eB, eC, eD, sM, az, eE int64
	var eF, sN, sO, sP, sQ, sR, eG, eH, sS, sT, sU, sV, eI, sW, sX, eJ int64
	var sY, sZ, s0, s1, G, s2, s3, s4, s5, s6, s7, eK, s8, s9, eL, ta int64
	var tb, tc, td, H, te, tf, tg, th, ti, tj, eM, aA, tk, tl, tm, eN int64
	var tn, to, eO, aB, tp, tq, tr, eP, ts, tt, eQ, aC, tu, tv, tw, eR int64
	var tx, ty, eS, aD, tz, tA, tB, eT, tC, tD, eU, aE, tE, tF, tG, eV int64
	var tH, tI, eW, tJ, tK, tL, tM, tN, tO, eX, tP, tQ, tR, tS, tT, tU int64
	var tV, tW, tX, tY, I, tZ, t0, t1, t2, t3, t4, eY, aF, t5, t6, t7 int64
	var eZ, t8, t9, e0, aG, ua, ub, uc, e1, ud, ue, uf, ug, aH, uh, ui int64
	var a0, uj, uk, ul, um, e2, e3, e4, un, uo, up, uq, P, ur, us, ut int64
	var uu, Q, e5, e6, uv, uw, ux, uy, uz, e7, e8, uA, e9, uB, uC, uD int64
	var J, uE, uF, uG, uH, uI, uJ, fa, aI, uK, uL, uM, fb, uN, uO, fc int64
	var aJ, uP, uQ, uR, fd, uS, uT, uU, uV, a1, uW, uX, uY, uZ, u0, u1 int64
	var u2, K, u3, u4, u5, u6, u7, u8, fe, aK, u9, va, vb, ff, vc, vd int64
	var ve, vf, vg, vh, L, vi, vj, vk, vl, vm, vn, fg, aL, vo, vp, vq int64
	var fh, vr, vs, fi, aM, vt, vu, vv, fj, vw, vx, fk, aN, vy, vz, vA int64
	var fl, vB, vC, fm, aO, vD, vE, vF, fn, vG, vH, vI, vJ, vK, vL, fo int64
	var fp, vM, vN, vO, vP, vQ, vR, vS, vT, vU, vV, fq, vW, vX, vY, vZ int64
	var v0, v1, v2, v3, v4, v5, v6, v7, v8, v9, wa, fr int64
	var wb, fs, wc, wd, we, wf, wg, wh, ft, fu, wi, S, wj, T, wk, U float64
	var V, W, X, wl, Y, j, wm, fv, fw, wn, fx, fy, wo, fz, fA, wp float64
	var fB, fC, wq, fD, fE, fF, fG, wr, fH, fI, ws, fJ, fK, fL, fM, a2 float64
	var fN, fO, wt, fP, fQ, wu, fR, fS, wv, fT, fU, fV, fW, ww, fX, fY float64
	var wx, fZ, f0, wy, f1, f2, wz, f3, f4, wA, f5, f6, wB float64
	f7 = m.G0
	b = f7 - 11424
	m.G0 = b
	if 33030144 <= uint32(b+9360) {
		goto R
	}
	f8 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(f8-(b+9360)) < 131073 {
		goto R
	}
	Fn8678(m, b+9360)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
R:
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
	aY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if aY == c {
		goto ak
	}
	if aY != 7 {
		goto S
	}
	wb = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(wb) != 0 {
		goto S
	}
ak:
	bF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = bF
b:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 37
	j = base.F64_convert_i32_u(l2)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = j
	l = *(*int32)(unsafe.Add(a, _consts[35]))
	e = l + l2
	eM = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	wm = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = wm
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = aA
	tk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = tk
	tl = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = tl
	tm = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = tm
	Fn9870(m, b+8416, b+1728, b+1712, b+1696)
	a = m.M
	kz = m.ExcPending
	if kz != 0 {
		goto a
	}
	eN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	if 1 < uint64(eN+-1) {
		goto al
	}
	fv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	fw = float64(0)
	if base.F64_gt(fv, fw)|base.F64_lt(fv, fw) != 1 {
		goto j
	}
k:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = j
	eQ = int64(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	wo = *(*float64)(unsafe.Add(a, uint32(e)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = wo
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aC
	tu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = tu
	tv = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = tv
	tw = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = tw
	Fn9870(m, b+8352, b+1600, b+1584, b+1568)
	a = m.M
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	eR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	if 1 < uint64(eR+-1) {
		goto am
	}
	fz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	fA = float64(0)
	if base.F64_gt(fz, fA)|base.F64_lt(fz, fA) != 1 {
		goto l
	}
g:
	eW = aY & 4294967295
	if eW != 9 {
		goto an
	}
	tJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = tJ
	tK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = tK
	Fn8799(m, b+9248, b+1392)
	a = m.M
	kJ = m.ExcPending
	if kJ != 0 {
		goto a
	}
ao:
	eX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	if 1 < uint64(eX+-1) {
		goto ap
	}
	fF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	fG = float64(0)
	if base.F64_gt(fF, fG)|base.F64_lt(fF, fG) != 1 {
		goto e
	}
aq:
	if eW != 9 {
		goto ar
	}
	tR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = tR
	tS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = tS
	Fn8799(m, b+11408, b+1344)
	a = m.M
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	tT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = tT
	tU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = tU
as:
	kO = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if kO == 6 {
		goto at
	}
	kP = *(*int32)(unsafe.Add(a, _consts[46]))
	kQ = Fn10113(m, kP+2652, l2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = base.F64_convert_i32_u(kQ)
at:
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = I
	tZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = tZ
	t0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = t0
	t1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = t1
	t2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = t2
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = I
	t3 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = t3
	t4 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = t4
	Fn1054(m, b+11408, b+1328, l2, b+1312, b+1296, b+1280, b+1264)
	a = m.M
	kR = m.ExcPending
	if kR != 0 {
		goto a
	}
c:
	lQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if lQ == 0 {
		goto au
	}
	v9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v9
	wa = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = wa
av:
	m.G0 = b + 11424
	return
a:
	return
S:
	lR = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = lR
	lS = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = lS
	Fn10157(m, b+9328, b+6624, 97528, 3713928)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = bG
	fs = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = fs
	g = base.I32_wrap_i64(bG)
	if g|128 != 195 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, _consts[35]))
	d = f + base.I32_trunc_sat_f64_u(fs)
	gb = *(*int32)(unsafe.Add(a, uint32(d)))
	switch gb + -5 {
	case 0:
		goto aw
	case 1:
		goto ax
	default:
		goto b
	case 5:
		goto ay
	case 6:
		goto az
	case 7:
		goto aA
	case 8:
		goto aB
	case 9:
		goto aC
	case 10:
		goto aD
	case 11:
		goto aE
	case 12:
		goto aF
	case 13:
		goto aG
	case 14:
		goto aH
	case 15:
		goto aI
	case 17:
		goto aJ
	case 18:
		goto aK
	case 19:
		goto aL
	}
T:
	ta = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = ta
	tb = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = tb
	Fn10157(m, b+11408, b+3408, 141216, 3715224)
	a = m.M
	ku = m.ExcPending
	if ku != 0 {
		goto a
	}
	tc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = tc
	td = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = td
	kv = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if kv == 6 {
		goto aM
	}
	kw = *(*int32)(unsafe.Add(a, _consts[46]))
	kx = Fn10113(m, kw+2652, l2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = base.F64_convert_i32_u(kx)
aM:
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = H
	te = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = te
	tf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = tf
	tg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = tg
	th = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = th
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = H
	ti = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = ti
	tj = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = tj
	Fn1054(m, b+11408, b+3392, l2, b+3376, b+3360, b+3344, b+3328)
	a = m.M
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	goto c
aN:
	eK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = eK
	s8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = s8
	s9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = s9
	eL = 4682098193314349056
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = eL
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = eL
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = eK
	kt = Fn10130(m, b+3440, b+3424)
	a = m.M
	if kt == 0 {
		goto b
	}
	goto T
f:
	sY = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = sY
	sZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = sZ
	Fn10157(m, b+11408, b+3536, 130592, 3715296)
	a = m.M
	ko = m.ExcPending
	if ko != 0 {
		goto a
	}
	s0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = s0
	s1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = s1
	kp = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if kp == 6 {
		goto aO
	}
	kq = *(*int32)(unsafe.Add(a, _consts[46]))
	kr = Fn10113(m, kq+2652, l2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = base.F64_convert_i32_u(kr)
aO:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = G
	s2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = s2
	s3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = s3
	s4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = s4
	s5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = s5
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = G
	s6 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = s6
	s7 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = s7
	Fn1054(m, b+11408, b+3520, l2, b+3504, b+3488, b+3472, b+3456)
	a = m.M
	ks = m.ExcPending
	if ks != 0 {
		goto a
	}
	goto c
aP:
	eI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = eI
	sW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = sW
	sX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = sX
	eJ = 4682032222616682496
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = eI
	kn = Fn10130(m, b+3632, b+3616)
	a = m.M
	if kn == 0 {
		goto b
	}
	goto f
aQ:
	es = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = es
	sE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = sE
	sF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = sF
	et = 4681749648128344064
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = et
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = et
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = es
	kc = Fn10130(m, b+3840, b+3824)
	a = m.M
	if kc == 0 {
		goto b
	}
	kd = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if kd != 72 {
		goto aR
	}
	wl = *(*float64)(unsafe.Add(a, uint32(l6)))
	ke = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(wl))+12))
	if ke == 0 {
		goto aS
	}
	sG = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = sG
	sH = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = sH
	sI = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = sI
	sJ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = sJ
	Fn10157(m, b+9280, b+3744, 111680, 3715368)
	a = m.M
	kf = m.ExcPending
	if kf != 0 {
		goto a
	}
	eu = 4682412653639892992
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = eu
	ev = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ex
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = ex
	sK = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	sL = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = sL
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = sK
	Fn9870(m, b+9312, b+3728, b+3712, b+3696)
	a = m.M
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	goto c
aT:
	j8 = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	am = Fn10049(m, j8, 72)
	a = m.M
	an = f + am
	*(*int64)(unsafe.Add(a, uint32(an)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = am + 16
	*(*int32)(unsafe.Add(a, uint32(an))) = 0
	ek = 4682413203395706880
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = ek
	el = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = el
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = el
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = ek
	X = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	em = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	en = em + -1
	if 3 < uint64(en) {
		goto m
	}
	switch base.I32_wrap_i64(en) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto aU
	}
	eo = base.I64_reinterpret_f64(X)
	if 18444492273895866367 < uint64(eo) {
		goto aV
	}
	ep = eo
aW:
	ay = ep
U:
	j9 = 0
	ka = *(*int32)(unsafe.Add(a, _consts[35]))
	bw = ka + am
	*(*int32)(unsafe.Add(a, uint32(bw))) = 1
	if ay == 0 {
		goto aX
	}
	eq = ay
aY:
	*(*int64)(unsafe.Add(a, uint32(bw+j9)+16)) = eq
	*(*int32)(unsafe.Add(a, uint32(an))) = 1
	er = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = er
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = base.F64_convert_i32_u(am)
	sB = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	sC = *(*int64)(unsafe.Add(a, uint32(l6)))
	sD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = sD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = er
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = sC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = sB
	Fn9301(m, b+9312, b+5248, b+5232)
	a = m.M
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
	goto c
aZ:
	su = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = su
	sv = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = sv
	Fn10157(m, b+9104, b+5392, 111680, 6214272)
	a = m.M
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
	ei = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ei
	ej = 4682413203395706880
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = ej
	sw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = sw
	sx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = sx
	sy = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	sz = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = ei
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = sz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = sy
	Fn9870(m, b+11408, b+5376, b+5360, b+5344)
	a = m.M
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	goto c
a0:
	j2 = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	ak = Fn10049(m, j2, 72)
	a = m.M
	al = f + ak
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = ak + 16
	*(*int32)(unsafe.Add(a, uint32(al))) = 0
	ea = 4683249381988630528
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = ea
	eb = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = ea
	bu = b + 2256
	W = *(*float64)(unsafe.Add(a, uint32(bu)))
	ec = *(*int64)(unsafe.Add(a, uint32(bu)+8))
	ed = ec + -1
	if 3 < uint64(ed) {
		goto n
	}
	switch base.I32_wrap_i64(ed) {
	default:
	case 1, 2:
		goto n
	case 3:
		goto a1
	}
	ee = base.I64_reinterpret_f64(W)
	if 18444492273895866367 < uint64(ee) {
		goto a2
	}
	ef = ee
a3:
	ax = ef
V:
	j3 = 0
	j4 = *(*int32)(unsafe.Add(a, _consts[35]))
	bv = j4 + ak
	*(*int32)(unsafe.Add(a, uint32(bv))) = 1
	if ax == 0 {
		goto a4
	}
	eg = ax
a5:
	*(*int64)(unsafe.Add(a, uint32(bv+j3)+16)) = eg
	*(*int32)(unsafe.Add(a, uint32(al))) = 1
	eh = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = eh
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = base.F64_convert_i32_u(ak)
	sr = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	ss = *(*int64)(unsafe.Add(a, uint32(l6)))
	st = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = st
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = eh
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = ss
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = sr
	Fn9301(m, b+9312, b+2240, b+2224)
	a = m.M
	j5 = m.ExcPending
	if j5 != 0 {
		goto a
	}
	goto c
a6:
	sk = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = sk
	sl = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = sl
	Fn10157(m, b+9104, b+2384, 111680, 6214344)
	a = m.M
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	d8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = d8
	d9 = 4683249381988630528
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = d9
	sm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = sm
	sn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = sn
	so = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	sp = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = sp
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = so
	Fn9870(m, b+11408, b+2368, b+2352, b+2336)
	a = m.M
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
	goto c
a7:
	jW = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	ai = Fn10049(m, jW, 72)
	a = m.M
	aj = f + ai
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = ai + 16
	*(*int32)(unsafe.Add(a, uint32(aj))) = 0
	d0 = 4683236187849097216
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = d0
	d1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = d0
	V = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	d3 = d2 + -1
	if 3 < uint64(d3) {
		goto o
	}
	switch base.I32_wrap_i64(d3) {
	default:
	case 1, 2:
		goto o
	case 3:
		goto a8
	}
	d4 = base.I64_reinterpret_f64(V)
	if 18444492273895866367 < uint64(d4) {
		goto a9
	}
	d5 = d4
ba:
	aw = d5
W:
	jX = 0
	jY = *(*int32)(unsafe.Add(a, _consts[35]))
	bt = jY + ai
	*(*int32)(unsafe.Add(a, uint32(bt))) = 1
	if aw == 0 {
		goto bb
	}
	d6 = aw
bc:
	*(*int64)(unsafe.Add(a, uint32(bt+jX)+16)) = d6
	*(*int32)(unsafe.Add(a, uint32(aj))) = 1
	d7 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = d7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = base.F64_convert_i32_u(ai)
	sh = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	si = *(*int64)(unsafe.Add(a, uint32(l6)))
	sj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = sj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = si
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = sh
	Fn9301(m, b+9312, b+4256, b+4240)
	a = m.M
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	goto c
bd:
	sa = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = sa
	sb = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = sb
	Fn10157(m, b+9104, b+4400, 111680, 6214416)
	a = m.M
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	dY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = dY
	dZ = 4683236187849097216
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = dZ
	sc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = sc
	sd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = sd
	se = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	sf = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = sf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = se
	Fn9870(m, b+11408, b+4384, b+4368, b+4352)
	a = m.M
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
	goto c
be:
	dI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = dI
	rE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = rE
	rF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = rF
	dJ = 4681731506186485760
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = dI
	jE = Fn10130(m, b+5760, b+5744)
	a = m.M
	if jE == 0 {
		goto b
	}
	jF = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if jF != 72 {
		goto bf
	}
	wk = *(*float64)(unsafe.Add(a, uint32(l6)))
	jG = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(wk))+12))
	if jG == 0 {
		goto bg
	}
	rG = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = rG
	rH = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = rH
	rI = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = rI
	rJ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = rJ
	Fn10157(m, b+9280, b+5664, 111680, 3715656)
	a = m.M
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
	dK = 4683283466849091584
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = dK
	dL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = dN
	rK = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	rL = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = rL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = rK
	Fn9870(m, b+9312, b+5648, b+5632, b+5616)
	a = m.M
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
bh:
	rQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = rQ
	rR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = rR
bi:
	r0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = r0
	r1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = r1
	Fn10157(m, b+11408, b+5552, 141216, 3715728)
	a = m.M
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
	r2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = r2
	r3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = r3
	jQ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if jQ == 6 {
		goto bj
	}
	jR = *(*int32)(unsafe.Add(a, _consts[46]))
	jS = Fn10113(m, jR+2652, l2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = base.F64_convert_i32_u(jS)
bj:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = F
	r4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = r4
	r5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = r5
	r6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = r6
	r7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))) = r7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = F
	r8 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = r8
	r9 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = r9
	Fn1054(m, b+11408, b+5536, l2, b+5520, b+5504, b+5488, b+5472)
	a = m.M
	jT = m.ExcPending
	if jT != 0 {
		goto a
	}
	goto c
bk:
	ds = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = ds
	q8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = q8
	q9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = q9
	dt = 4681471471686516736
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))) = ds
	jo = Fn10130(m, b+6064, b+6048)
	a = m.M
	if jo == 0 {
		goto b
	}
	jp = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if jp != 72 {
		goto bl
	}
	wj = *(*float64)(unsafe.Add(a, uint32(l6)))
	jq = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(wj))+12))
	if jq == 0 {
		goto bm
	}
	ra = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ra
	rb = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = rb
	rc = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = rc
	rd = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = rd
	Fn10157(m, b+9280, b+5968, 111680, 3715800)
	a = m.M
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	du = 4683223543465377792
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = du
	dv = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = dx
	re = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	rf = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = du
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = rf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = re
	Fn9870(m, b+9312, b+5952, b+5936, b+5920)
	a = m.M
	js = m.ExcPending
	if js != 0 {
		goto a
	}
bn:
	rk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = rk
	rl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = rl
bo:
	ru = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = ru
	rv = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = rv
	Fn10157(m, b+11408, b+5856, 141216, 3715872)
	a = m.M
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	rw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = rw
	rx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = rx
	jA = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if jA == 6 {
		goto bp
	}
	jB = *(*int32)(unsafe.Add(a, _consts[46]))
	jC = Fn10113(m, jB+2652, l2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = base.F64_convert_i32_u(jC)
bp:
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = E
	ry = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = ry
	rz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = rz
	rA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = rA
	rB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = rB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = E
	rC = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = rC
	rD = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = rD
	Fn1054(m, b+11408, b+5840, l2, b+5824, b+5808, b+5792, b+5776)
	a = m.M
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	goto c
bq:
	dq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = dq
	qW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = qW
	qX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = qX
	dr = 4681464874616750080
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = dq
	ji = Fn10130(m, b+4816, b+4800)
	a = m.M
	if ji == 0 {
		goto b
	}
	qY = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = qY
	qZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187]))) = qZ
	Fn10157(m, b+11408, b+4784, 127160, 3715944)
	a = m.M
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	q0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = q0
	q1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = q1
	jk = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if jk == 6 {
		goto br
	}
	jl = *(*int32)(unsafe.Add(a, _consts[46]))
	jm = Fn10113(m, jl+2652, l2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = base.F64_convert_i32_u(jm)
br:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[189]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[190]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191]))) = D
	q2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192]))) = q2
	q3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193]))) = q3
	q4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[194]))) = q4
	q5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[195]))) = q5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[196]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[197]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))) = D
	q6 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200]))) = q6
	q7 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[201]))) = q7
	Fn1054(m, b+11408, b+4768, l2, b+4752, b+4736, b+4720, b+4704)
	a = m.M
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	goto c
bs:
	do = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[202]))) = do
	qK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203]))) = qK
	qL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = qL
	dp = 4682107539163185152
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[207]))) = do
	jc = Fn10130(m, b+4976, b+4960)
	a = m.M
	if jc == 0 {
		goto b
	}
	qM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208]))) = qM
	qN = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209]))) = qN
	Fn10157(m, b+11408, b+4944, 111736, 3716016)
	a = m.M
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	qO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = qO
	qP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = qP
	je = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if je == 6 {
		goto bt
	}
	jf = *(*int32)(unsafe.Add(a, _consts[46]))
	jg = Fn10113(m, jf+2652, l2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = base.F64_convert_i32_u(jg)
bt:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[210]))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211]))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212]))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[213]))) = C
	qQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[214]))) = qQ
	qR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215]))) = qR
	qS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[216]))) = qS
	qT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[217]))) = qT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[218]))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[219]))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[220]))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[221]))) = C
	qU = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[222]))) = qU
	qV = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223]))) = qV
	Fn1054(m, b+11408, b+4928, l2, b+4912, b+4896, b+4880, b+4864)
	a = m.M
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	goto c
h:
	qA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = qA
	qB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = qB
	Fn10157(m, b+11408, b+2176, 111736, 3716088)
	a = m.M
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	qC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = qC
	qD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = qD
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if i8 == 6 {
		goto bu
	}
	i9 = *(*int32)(unsafe.Add(a, _consts[46]))
	ja = Fn10113(m, i9+2652, l2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = base.F64_convert_i32_u(ja)
bu:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[224]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[225]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[226]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = B
	qE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = qE
	qF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = qF
	qG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = qG
	qH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = qH
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = B
	qI = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = qI
	qJ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = qJ
	Fn1054(m, b+11408, b+2160, l2, b+2144, b+2128, b+2112, b+2096)
	a = m.M
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	goto c
bv:
	dm = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = dm
	qy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = qy
	qz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = qz
	dn = 4681507205814419456
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = dm
	i6 = Fn10130(m, b+2736, b+2720)
	a = m.M
	if i6 == 0 {
		goto b
	}
	goto h
bw:
	dk = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = dk
	qm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = qm
	qn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = qn
	dl = 4682073454302724096
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = dk
	i0 = Fn10130(m, b+4064, b+4048)
	a = m.M
	if i0 == 0 {
		goto b
	}
	qo = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = qo
	qp = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = qp
	Fn10157(m, b+11408, b+4032, 111736, 3716160)
	a = m.M
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	qq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = qq
	qr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = qr
	i2 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if i2 == 6 {
		goto bx
	}
	i3 = *(*int32)(unsafe.Add(a, _consts[46]))
	i4 = Fn10113(m, i3+2652, l2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = base.F64_convert_i32_u(i4)
bx:
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = A
	qs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = qs
	qt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = qt
	qu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = qu
	qv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = qv
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = A
	qw = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = qw
	qx = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = qx
	Fn1054(m, b+11408, b+4016, l2, b+4000, b+3984, b+3968, b+3952)
	a = m.M
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
	goto c
X:
	qc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = qc
	qd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = qd
	Fn10157(m, b+11408, b+2048, 141216, 3716304)
	a = m.M
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	qe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = qe
	qf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = qf
	iW = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if iW == 6 {
		goto by
	}
	iX = *(*int32)(unsafe.Add(a, _consts[46]))
	iY = Fn10113(m, iX+2652, l2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = base.F64_convert_i32_u(iY)
by:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = z
	qg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = qg
	qh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = qh
	qi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = qi
	qj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = qj
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = z
	qk = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = qk
	ql = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = ql
	Fn1054(m, b+11408, b+2032, l2, b+2016, b+2000, b+1984, b+1968)
	a = m.M
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	goto c
bz:
	di = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = di
	qa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = qa
	qb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[242]))) = qb
	dj = 4681728207651602432
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[243]))) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244]))) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245]))) = di
	iU = Fn10130(m, b+6128, b+6112)
	a = m.M
	if iU == 0 {
		goto b
	}
	goto X
bA:
	dg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[246]))) = dg
	pO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247]))) = pO
	pP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248]))) = pP
	dh = 4681773837384155136
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249]))) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[250]))) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251]))) = dg
	iJ = Fn10130(m, b+4656, b+4640)
	a = m.M
	if iJ == 0 {
		goto b
	}
	pQ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252]))) = pQ
	pR = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253]))) = pR
	Fn10157(m, b+11408, b+4624, 111672, 3716376)
	a = m.M
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	pS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = pS
	pT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = pT
	iL = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if iL == 6 {
		goto bB
	}
	iM = *(*int32)(unsafe.Add(a, _consts[46]))
	iN = Fn10113(m, iM+2652, l2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = base.F64_convert_i32_u(iN)
bB:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257]))) = x
	pU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = pU
	pV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = pV
	pW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260]))) = pW
	pX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261]))) = pX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[264]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265]))) = x
	pY = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266]))) = pY
	pZ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267]))) = pZ
	Fn1054(m, b+11408, b+4608, l2, b+4592, b+4576, b+4560, b+4544)
	a = m.M
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	p0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268]))) = p0
	p1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269]))) = p1
	Fn10157(m, b+11408, b+4528, 111688, 3716448)
	a = m.M
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	p2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = p2
	p3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p3
	iQ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if iQ == 6 {
		goto bC
	}
	iR = *(*int32)(unsafe.Add(a, _consts[46]))
	iS = Fn10113(m, iR+2652, l2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = base.F64_convert_i32_u(iS)
bC:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[270]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[271]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[272]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[273]))) = y
	p4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274]))) = p4
	p5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275]))) = p5
	p6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[276]))) = p6
	p7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[277]))) = p7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[278]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[279]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281]))) = y
	p8 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[282]))) = p8
	p9 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[283]))) = p9
	Fn1054(m, b+11408, b+4512, l2, b+4496, b+4480, b+4464, b+4448)
	a = m.M
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	goto c
bD:
	de = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284]))) = de
	pC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = pC
	pD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = pD
	df = 4681761193000435712
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285]))) = df
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = de
	iD = Fn10130(m, b+3120, b+3104)
	a = m.M
	if iD == 0 {
		goto b
	}
	pE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = pE
	pF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = pF
	Fn10157(m, b+11408, b+3088, 164672, 3716520)
	a = m.M
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	pG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = pG
	pH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = pH
	iF = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if iF == 6 {
		goto bE
	}
	iG = *(*int32)(unsafe.Add(a, _consts[46]))
	iH = Fn10113(m, iG+2652, l2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = base.F64_convert_i32_u(iH)
bE:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[288]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[289]))) = w
	pI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = pI
	pJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = pJ
	pK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = pK
	pL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = pL
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = w
	pM = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = pM
	pN = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = pN
	Fn1054(m, b+11408, b+3072, l2, b+3056, b+3040, b+3024, b+3008)
	a = m.M
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	goto c
bF:
	ps = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[290]))) = ps
	pt = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[291]))) = pt
	Fn10157(m, b+11408, b+6576, 368, 3716592)
	a = m.M
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	pu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = pu
	pv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = pv
	iz = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if iz == 6 {
		goto bG
	}
	iA = *(*int32)(unsafe.Add(a, _consts[46]))
	iB = Fn10113(m, iA+2652, l2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = base.F64_convert_i32_u(iB)
bG:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[292]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[293]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[294]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[295]))) = v
	pw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[296]))) = pw
	px = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[297]))) = px
	py = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[298]))) = py
	pz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[299]))) = pz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[300]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[301]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[302]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[303]))) = v
	pA = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[304]))) = pA
	pB = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[305]))) = pB
	Fn1054(m, b+11408, b+6560, l2, b+6544, b+6528, b+6512, b+6496)
	a = m.M
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	goto c
bH:
	cY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[306]))) = cY
	pa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[307]))) = pa
	pb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[308]))) = pb
	cZ = 4681908527558557696
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[309]))) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[310]))) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[311]))) = cY
	in = Fn10130(m, b+5216, b+5200)
	a = m.M
	if in == 0 {
		goto b
	}
	io = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if io != 72 {
		goto bI
	}
	wi = *(*float64)(unsafe.Add(a, uint32(l6)))
	ip = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(wi))+12))
	if ip == 0 {
		goto bJ
	}
	pc = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = pc
	pd = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = pd
	pe = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[312]))) = pe
	pf = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[313]))) = pf
	Fn10157(m, b+9280, b+5120, 111680, 3716736)
	a = m.M
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	c0 = 4691198851057451008
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[314]))) = c0
	c1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[315]))) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[316]))) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[317]))) = c3
	pg = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	ph = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[318]))) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319]))) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320]))) = ph
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[321]))) = pg
	Fn9870(m, b+9312, b+5104, b+5088, b+5072)
	a = m.M
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	goto c
bK:
	oQ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[322]))) = oQ
	oR = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[323]))) = oR
	Fn10157(m, b+11408, b+6448, 165592, 3716808)
	a = m.M
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	oS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = oS
	oT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = oT
	id = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if id == 6 {
		goto bL
	}
	ie = *(*int32)(unsafe.Add(a, _consts[46]))
	ig = Fn10113(m, ie+2652, l2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = base.F64_convert_i32_u(ig)
bL:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[324]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[325]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[326]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[327]))) = t
	oU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[328]))) = oU
	oV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329]))) = oV
	oW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330]))) = oW
	oX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[331]))) = oX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[332]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[333]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[334]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[335]))) = t
	oY = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336]))) = oY
	oZ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[337]))) = oZ
	Fn1054(m, b+11408, b+6432, l2, b+6416, b+6400, b+6384, b+6368)
	a = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	o0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[338]))) = o0
	o1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[339]))) = o1
	Fn10157(m, b+11408, b+6352, 368, 3716880)
	a = m.M
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	o2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = o2
	o3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = o3
	ij = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if ij == 6 {
		goto bM
	}
	ik = *(*int32)(unsafe.Add(a, _consts[46]))
	il = Fn10113(m, ik+2652, l2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = base.F64_convert_i32_u(il)
bM:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[340]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[341]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[342]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[343]))) = u
	o4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[344]))) = o4
	o5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = o5
	o6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = o6
	o7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[347]))) = o7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[348]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[350]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351]))) = u
	o8 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[352]))) = o8
	o9 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[353]))) = o9
	Fn1054(m, b+11408, b+6336, l2, b+6320, b+6304, b+6288, b+6272)
	a = m.M
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	goto c
Y:
	ov = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = ov
	ow = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = ow
	Fn10157(m, b+11408, b+2608, 130624, 3715152)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aZ
	cO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = cO
	cP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = cO
	bm = 0
	cQ = aZ & 4294967295
	if cQ == 72 {
		aS = bm
		goto bN
	}
	ox = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = ox
	oy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = oy
	Fn9115(m, b+9296, b+2592)
	a = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	oz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = oz
	oA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = oA
	Fn10116(m, b+2576)
	a = m.M
	wg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	aS = base.I32_trunc_sat_f64_u(wg)
bN:
	aT = f + aS
	hZ = *(*int32)(unsafe.Add(a, _consts[46]))
	wh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	bn = base.I32_trunc_sat_f64_u(wh)
	aU = f + bn
	h = bm
bO:
	if cQ != 72 {
		goto bP
	}
	bo = *(*int32)(unsafe.Add(a, uint32(aU)))
	if bo <= h {
		goto p
	}
	if uint32(bo) <= uint32(h) {
		goto q
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	if uint32(h0) <= uint32(h) {
		goto q
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	N = *(*int64)(unsafe.Add(a, uint32(f+h1+h<<3)))
	if N == 0 {
		goto q
	}
	if 18444492273895866367 < uint64(N) {
		goto bQ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = N
r:
	cU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = cU
	oI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = oI
	if base.I32_wrap_i64(cU) != 0 {
		goto bR
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[354]))) = base.F64_convert_i32_u(bn)
	cV = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[355]))) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = cV
	oJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[354])))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = oJ
	Fn9424(m, b+9232, b+2512, h)
	a = m.M
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
bR:
	R = b + 9232
	ab = h + 1
s:
	cW = *(*int64)(unsafe.Add(a, uint32(R)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = cW
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if h9 == 6 {
		goto bS
	}
	ia = Fn10113(m, hZ+2652, l2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = base.F64_convert_i32_u(ia)
bS:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[356]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[357]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[358]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[359]))) = s
	oK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = oK
	oL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = oL
	oM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = oM
	oN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = oN
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = s
	oO = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = oO
	oP = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = oP
	Fn1054(m, b+11408, b+2496, l2, b+2480, b+2464, b+2448, b+2432)
	a = m.M
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	h = ab
	goto bO
bT:
	cM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[360]))) = cM
	ot = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = ot
	ou = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = ou
	cN = 4681885987570188288
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[361]))) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = cM
	hW = Fn10130(m, b+3312, b+3296)
	a = m.M
	if hW == 0 {
		goto b
	}
	goto Y
t:
	oj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = oj
	ok = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = ok
	Fn10157(m, b+11408, b+3248, 129200, 3715080)
	a = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	ol = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ol
	om = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = om
	hS = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if hS == 6 {
		goto bU
	}
	hT = *(*int32)(unsafe.Add(a, _consts[46]))
	hU = Fn10113(m, hT+2652, l2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = base.F64_convert_i32_u(hU)
bU:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[362]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[365]))) = r
	on = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = on
	oo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = oo
	op = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = op
	oq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = oq
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = r
	or = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = or
	os = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = os
	Fn1054(m, b+11408, b+3232, l2, b+3216, b+3200, b+3184, b+3168)
	a = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	goto c
bV:
	cK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366]))) = cK
	oh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = oh
	oi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = oi
	cL = 4681765591046946816
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[367]))) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = cK
	hQ = Fn10130(m, b+3280, b+3264)
	a = m.M
	if hQ == 0 {
		goto b
	}
	goto t
Z:
	hF = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if hF != 72 {
		goto bW
	}
	wf = *(*float64)(unsafe.Add(a, uint32(l6)))
	hG = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(wf))+12))
	if hG == 0 {
		goto bX
	}
	nM = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = nM
	nN = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = nN
	nO = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = nO
	nP = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = nP
	Fn10157(m, b+9280, b+2880, 111680, 3714864)
	a = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	nQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = nQ
	nR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = nR
	nS = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = nS
	nT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = nT
	Fn10157(m, b+9232, b+2864, 368, 3714936)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	nU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = nU
	nV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = nV
	nW = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	nX = *(*int64)(unsafe.Add(a, uint32(l6)))
	nY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = nY
	nZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = nZ
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = nX
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = nW
	Fn9870(m, b+9312, b+2848, b+2832, b+2816)
	a = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	goto c
bY:
	cH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[368]))) = cH
	nK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = nK
	nL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = nL
	cI = 4681760093488807936
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[369]))) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = cH
	hE = Fn10130(m, b+2992, b+2976)
	a = m.M
	if hE == 0 {
		goto b
	}
	goto Z
u:
	nq = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = nq
	nr = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = nr
	Fn10157(m, b+11408, b+1920, 111656, 3714720)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	ns = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ns
	nt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = nt
	hv = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if hv == 6 {
		goto bZ
	}
	hw = *(*int32)(unsafe.Add(a, _consts[46]))
	hx = Fn10113(m, hw+2652, l2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = base.F64_convert_i32_u(hx)
bZ:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[370]))) = p
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[371]))) = p
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[372]))) = p
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[373]))) = p
	nu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = nu
	nv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = nv
	nw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = nw
	nx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = nx
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = p
	ny = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ny
	nz = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = nz
	Fn1054(m, b+11408, b+1904, l2, b+1888, b+1872, b+1856, b+1840)
	a = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	nA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = nA
	nB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = nB
	Fn10157(m, b+11408, b+1824, 111688, 3714792)
	a = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	nC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = nC
	nD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = nD
	hA = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if hA == 6 {
		goto b0
	}
	hB = *(*int32)(unsafe.Add(a, _consts[46]))
	hC = Fn10113(m, hB+2652, l2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = base.F64_convert_i32_u(hC)
b0:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[374]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[375]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[376]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[377]))) = q
	nE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = nE
	nF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = nF
	nG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = nG
	nH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = nH
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = q
	nI = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = nI
	nJ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = nJ
	Fn1054(m, b+11408, b+1808, l2, b+1792, b+1776, b+1760, b+1744)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	goto c
b1:
	cF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[378]))) = cF
	no = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = no
	np = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = np
	cG = 4681738103256252416
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[379]))) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = cF
	ht = Fn10130(m, b+1952, b+1936)
	a = m.M
	if ht == 0 {
		goto b
	}
	goto u
aF:
	if g != 195 {
		goto b2
	}
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	bk = hp
b3:
	if bk != 74 {
		goto b
	}
	cB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[380]))) = cB
	nk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[381]))) = nk
	nl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[382]))) = nl
	cC = 4681903579756232704
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[383]))) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[384]))) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[385]))) = cB
	hr = Fn10130(m, b+6608, b+6592)
	a = m.M
	if hr != 0 {
		goto bF
	}
	cD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[386]))) = cD
	nm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[387]))) = nm
	nn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[388]))) = nn
	cE = 4681950309000413184
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[389]))) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[390]))) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[391]))) = cD
	hs = Fn10130(m, b+6480, b+6464)
	a = m.M
	if hs != 0 {
		goto bK
	}
	goto b
aK:
	if g != 195 {
		goto b4
	}
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	bj = hh
b5:
	if bj != 80 {
		goto b
	}
	cz = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[392]))) = cz
	m8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[393]))) = m8
	m9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[394]))) = m9
	cA = 4681769439337644032
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[395]))) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[396]))) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[397]))) = cz
	hj = Fn10130(m, b+6256, b+6240)
	a = m.M
	if hj == 0 {
		goto b
	}
	na = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[398]))) = na
	nb = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[399]))) = nb
	Fn10157(m, b+11408, b+6224, 133880, 3716232)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	nc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = nc
	nd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = nd
	hl = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if hl == 6 {
		goto b6
	}
	hm = *(*int32)(unsafe.Add(a, _consts[46]))
	hn = Fn10113(m, hm+2652, l2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = base.F64_convert_i32_u(hn)
b6:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[400]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[401]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[402]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[403]))) = o
	ne = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[404]))) = ne
	nf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[405]))) = nf
	ng = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[406]))) = ng
	nh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[407]))) = nh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[408]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[409]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[410]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[411]))) = o
	ni = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[412]))) = ni
	nj = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[413]))) = nj
	Fn1054(m, b+11408, b+6208, l2, b+6192, b+6176, b+6160, b+6144)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	goto c
aD:
	if g != 195 {
		goto b7
	}
	he = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	bh = he
b8:
	bi = bh & 65535
	switch bi + -65 {
	case 0:
		goto bk
	case 1:
		goto b
	case 2:
		goto b9
	default:
	}
	switch bi + -85 {
	case 0:
		goto bz
	default:
		goto b
	case 4:
		goto be
	}
aa:
	ha = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if ha != 72 {
		goto a6
	}
	we = *(*float64)(unsafe.Add(a, uint32(l6)))
	hb = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(we))+12))
	if hb == 0 {
		goto a0
	}
	m0 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = m0
	m1 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = m1
	m2 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = m2
	m3 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = m3
	Fn10157(m, b+9280, b+2320, 111680, 3715512)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	ct = 4683249381988630528
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[414]))) = ct
	cu = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[415]))) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = cw
	m4 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	m5 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = m5
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = m4
	Fn9870(m, b+9312, b+2304, b+2288, b+2272)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	goto c
ax:
	if g != 195 {
		goto ca
	}
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	bg = g7
cb:
	if bg != 73 {
		goto b
	}
	cr = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[416]))) = cr
	mY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[417]))) = mY
	mZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[418]))) = mZ
	cs = 4681780434453921792
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[419]))) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[420]))) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[421]))) = cr
	g9 = Fn10130(m, b+5456, b+5440)
	a = m.M
	if g9 == 0 {
		goto b
	}
	goto aa
aw:
	if g != 195 {
		goto cc
	}
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	bf = g0
cd:
	if bf != 83 {
		goto b
	}
	cl = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[422]))) = cl
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[423]))) = mQ
	mR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[424]))) = mR
	cm = 4681774936895782912
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[425]))) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[426]))) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[427]))) = cl
	g2 = Fn10130(m, b+5424, b+5408)
	a = m.M
	if g2 == 0 {
		goto b
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if g3 != 72 {
		goto aZ
	}
	wd = *(*float64)(unsafe.Add(a, uint32(l6)))
	g4 = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(wd))+12))
	if g4 == 0 {
		goto aT
	}
	mS = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = mS
	mT = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = mT
	mU = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[428]))) = mU
	mV = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429]))) = mV
	Fn10157(m, b+9280, b+5328, 111680, 3715440)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	cn = 4682413203395706880
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[430]))) = cn
	co = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[431]))) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432]))) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[433]))) = cq
	mW = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	mX = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434]))) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435]))) = co
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[436]))) = mX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[437]))) = mW
	Fn9870(m, b+9312, b+5312, b+5296, b+5280)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	goto c
aG:
	if g != 195 {
		goto ce
	}
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	be = gW
cf:
	aR = be & 65535
	switch aR + -70 {
	case 0:
		goto cg
	case 1, 2, 3:
		goto b
	case 4:
		goto bH
	default:
	}
	if aR == 86 {
		goto bs
	}
	if aR != 67 {
		goto b
	}
	ch = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[438]))) = ch
	mM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[439]))) = mM
	mN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[440]))) = mN
	ci = 4681510504349302784
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[441]))) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[442]))) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[443]))) = ch
	gY = Fn10130(m, b+4848, b+4832)
	a = m.M
	if gY == 0 {
		goto b
	}
	goto f
aI:
	if g != 195 {
		goto ch
	}
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	bd = gT
ci:
	switch bd&65535 + -65 {
	case 0:
		goto bq
	default:
		goto b
	case 2:
		goto cj
	}
aA:
	if g != 195 {
		goto ck
	}
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	bb = gL
cl:
	bc = bb & 65535
	switch bc + -77 {
	case 0:
		goto bA
	case 1:
		goto b
	case 2:
		goto cm
	default:
	}
	if bc != 68 {
		goto b
	}
	b9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[444]))) = b9
	mC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[445]))) = mC
	mD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[446]))) = mD
	ca = 4681662236953935872
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[447]))) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[448]))) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[449]))) = b9
	gO = Fn10130(m, b+4432, b+4416)
	a = m.M
	if gO == 0 {
		goto b
	}
	gP = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if gP != 72 {
		goto bd
	}
	wc = *(*float64)(unsafe.Add(a, uint32(l6)))
	gQ = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(wc))+12))
	if gQ == 0 {
		goto a7
	}
	mE = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = mE
	mF = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = mF
	mG = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[450]))) = mG
	mH = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[451]))) = mH
	Fn10157(m, b+9280, b+4336, 111680, 3715584)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	cb = 4683236187849097216
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[452]))) = cb
	cc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[453]))) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[454]))) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[455]))) = ce
	mI = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	mJ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[456]))) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[457]))) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[458]))) = mJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[459]))) = mI
	Fn9870(m, b+9312, b+4320, b+4304, b+4288)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	goto c
az:
	if g != 195 {
		goto cn
	}
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	ba = gB
co:
	aQ = ba & 65535
	switch aQ + -80 {
	case 0:
		goto bw
	case 1:
		goto b
	case 2:
		goto cp
	default:
	}
	if aQ == 67 {
		goto cq
	}
	if aQ != 74 {
		goto b
	}
	b1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[460]))) = b1
	mk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[461]))) = mk
	ml = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[462]))) = ml
	b2 = 4681768339826016256
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[463]))) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[464]))) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[465]))) = b1
	gD = Fn10130(m, b+4192, b+4176)
	a = m.M
	if gD == 0 {
		goto b
	}
	mm = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[466]))) = mm
	mn = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[467]))) = mn
	Fn10157(m, b+11408, b+4160, 166336, 3716664)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	mo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = mo
	mp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = mp
	gF = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if gF == 6 {
		goto cr
	}
	gG = *(*int32)(unsafe.Add(a, _consts[46]))
	gH = Fn10113(m, gG+2652, l2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = base.F64_convert_i32_u(gH)
cr:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[468]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[469]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[470]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[471]))) = n
	mq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[472]))) = mq
	mr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[473]))) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[474]))) = ms
	mt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[475]))) = mt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[476]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[477]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[478]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[479]))) = n
	mu = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = mu
	mv = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = mv
	Fn1054(m, b+11408, b+4144, l2, b+4128, b+4112, b+4096, b+4080)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	goto c
aJ:
	if g != 195 {
		goto cs
	}
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	a9 = gy
ct:
	if a9 != 79 {
		goto b
	}
	bZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[480]))) = bZ
	mi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = mj
	b0 = 4681781533965549568
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[481]))) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = bZ
	gA = Fn10130(m, b+3872, b+3856)
	a = m.M
	if gA == 0 {
		goto b
	}
	goto t
aC:
	if g != 195 {
		goto cu
	}
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	a8 = gv
cv:
	aP = a8 & 65535
	if aP == 84 {
		goto aQ
	}
	if aP == 79 {
		goto aP
	}
	if aP != 67 {
		goto b
	}
	bX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[482]))) = bX
	mg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = mg
	mh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = mh
	bY = 4681533044337672192
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[483]))) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = bX
	gx = Fn10130(m, b+3600, b+3584)
	a = m.M
	if gx == 0 {
		goto b
	}
	goto t
aB:
	if g != 195 {
		goto cw
	}
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	a6 = gr
cx:
	a7 = a6 & 65535
	switch a7 + -74 {
	case 0:
		goto cy
	case 1, 2, 3, 6, 7, 8:
		goto b
	case 4:
		goto bV
	case 5:
		goto bT
	case 9:
		goto aN
	default:
	}
	if a7 != 67 {
		goto b
	}
	bV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[484]))) = bV
	me = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = me
	mf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = mf
	bW = 4681560532128366592
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[485]))) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = bV
	gu = Fn10130(m, b+3568, b+3552)
	a = m.M
	if gu == 0 {
		goto b
	}
	goto f
ay:
	if g != 195 {
		goto cz
	}
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	a5 = gp
cA:
	switch a5&65535 + -73 {
	case 0:
		goto bY
	case 1:
		goto bD
	default:
		goto b
	}
aH:
	if g != 195 {
		goto cB
	}
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	a4 = gl
cC:
	switch a4&65535 + -70 {
	case 0:
		goto bv
	default:
		goto b
	case 4:
		goto cD
	}
aL:
	if g != 195 {
		goto cE
	}
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	a3 = gi
cF:
	if a3 != 79 {
		goto b
	}
	bP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[486]))) = bP
	l8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = l8
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = l9
	bQ = 4681778235430666240
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[487]))) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = bP
	gk = Fn10130(m, b+2672, b+2656)
	a = m.M
	if gk == 0 {
		goto b
	}
	goto u
aE:
	if g != 195 {
		goto cG
	}
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	k = gc
cH:
	switch base.I32_rotl(k+-67, int32(31)) {
	case 0:
		goto v
	default:
		goto b
	case 3:
		goto ab
	case 5:
		goto b1
	case 6:
		goto cI
	case 9:
		goto i
	}
cG:
	gd = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	k = gd
	goto cH
i:
	bN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[488]))) = bN
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = lZ
	l7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = l7
	bO = 4681741401791135744
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[489]))) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = bN
	gh = Fn10130(m, b+2080, b+2064)
	a = m.M
	if gh == 0 {
		goto b
	}
	goto X
v:
	bL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[490]))) = bL
	lX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = lX
	lY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = lY
	bM = 4681539091651624960
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[491]))) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = bL
	gg = Fn10130(m, b+2208, b+2192)
	a = m.M
	if gg != 0 {
		goto h
	}
	if k != 85 {
		goto b
	}
	goto i
ab:
	bJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[492]))) = bJ
	lV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = lV
	lW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = lW
	bK = 4681743051058577408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[493]))) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = bJ
	gf = Fn10130(m, b+2416, b+2400)
	a = m.M
	if gf != 0 {
		goto aa
	}
	if k == 85 {
		goto i
	}
	if k != 67 {
		goto b
	}
	goto v
cI:
	bH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[494]))) = bH
	lT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = lT
	lU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = lU
	bI = 4681739752523694080
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[495]))) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = bH
	ge = Fn10130(m, b+2640, b+2624)
	a = m.M
	if ge != 0 {
		goto Y
	}
	if k == 67 {
		goto v
	}
	if k == 85 {
		goto i
	}
	if k != 73 {
		goto b
	}
	goto ab
cE:
	gj = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	a3 = gj
	goto cF
cB:
	gm = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	a4 = gm
	goto cC
cD:
	bR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[496]))) = bR
	ma = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = ma
	mb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = mb
	bS = 4681956906070179840
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[497]))) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = bR
	gn = Fn10130(m, b+2704, b+2688)
	a = m.M
	if gn == 0 {
		goto b
	}
	goto u
cz:
	gq = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	a5 = gq
	goto cA
cw:
	gs = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	a6 = gs
	goto cx
cy:
	bT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[498]))) = bT
	mc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = mc
	md = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = md
	bU = 4681955256802738176
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499]))) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = bT
	gt = Fn10130(m, b+3152, b+3136)
	a = m.M
	if gt == 0 {
		goto b
	}
	goto Z
cu:
	gw = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	a8 = gw
	goto cv
cs:
	gz = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	a9 = gz
	goto ct
cn:
	gC = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	ba = gC
	goto co
cq:
	b5 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[500]))) = b5
	my = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = my
	mz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = mz
	b6 = 4681501158500466688
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[501]))) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = b5
	gK = Fn10130(m, b+3936, b+3920)
	a = m.M
	if gK == 0 {
		goto b
	}
	goto f
cp:
	b3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = b3
	mw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = mw
	mx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = mx
	b4 = 4681883788546932736
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = b3
	gJ = Fn10130(m, b+3904, b+3888)
	a = m.M
	if gJ == 0 {
		goto b
	}
	goto T
ck:
	gM = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	bb = gM
	goto cl
cm:
	b7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = b7
	mA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = mA
	mB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = mB
	b8 = 4681506106302791680
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = b7
	gN = Fn10130(m, b+4224, b+4208)
	a = m.M
	if gN == 0 {
		goto b
	}
	goto f
ch:
	gU = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	bd = gU
	goto ci
cj:
	cf = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = cf
	mK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[511]))) = mK
	mL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[512]))) = mL
	cg = 4681557233593483264
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[513]))) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[514]))) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[515]))) = cf
	gV = Fn10130(m, b+4688, b+4672)
	a = m.M
	if gV == 0 {
		goto b
	}
	goto f
ce:
	gX = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	be = gX
	goto cf
cg:
	cj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[516]))) = cj
	mO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517]))) = mO
	mP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518]))) = mP
	ck = 4681508855081861120
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[519]))) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[520]))) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[521]))) = cj
	gZ = Fn10130(m, b+5008, b+4992)
	a = m.M
	if gZ == 0 {
		goto b
	}
	goto h
cc:
	g1 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	bf = g1
	goto cd
ca:
	g8 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	bg = g8
	goto cb
b7:
	hf = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	bh = hf
	goto b8
b9:
	cx = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[522]))) = cx
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[523]))) = m6
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[524]))) = m7
	cy = 4681537442384183296
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[525]))) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[526]))) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[527]))) = cx
	hg = Fn10130(m, b+6096, b+6080)
	a = m.M
	if hg == 0 {
		goto b
	}
	goto h
b4:
	hi = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	bj = hi
	goto b5
b2:
	hq = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	bk = hq
	goto b3
bW:
	n7 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = n7
	n8 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = n8
	Fn10157(m, b+9104, b+2960, 111680, 6214056)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	n9 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = n9
	oa = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = oa
	Fn10157(m, b+9088, b+2944, 368, 6214128)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	ob = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = ob
	oc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = oc
	od = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	oe = *(*int64)(unsafe.Add(a, uint32(l6)))
	of = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = of
	og = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = og
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = oe
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = od
	Fn9870(m, b+11408, b+2928, b+2912, b+2896)
	a = m.M
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	goto c
bX:
	n0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = n0
	n1 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = n1
	Fn10157(m, b+9296, b+2800, 368, 3715008)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	hL = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	Z = Fn10049(m, hL, 72)
	a = m.M
	aa = f + Z
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = Z + 16
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(aa))) = bl
	n2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = n2
	n3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = n3
	Fn10109(m, Z, bl, b+2784)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa))) = 1
	cJ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[528]))) = cJ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[529]))) = base.F64_convert_i32_u(Z)
	n4 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	n5 = *(*int64)(unsafe.Add(a, uint32(l6)))
	n6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[529])))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = n6
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = n5
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = n4
	Fn9301(m, b+9312, b+2768, b+2752)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	goto c
q:
	cT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = cT
	goto r
p:
	oF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	if oF != 0 {
		goto cJ
	}
	if aS == 0 {
		goto c
	}
cJ:
	Fn10117(m)
	a = m.M
	oG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = oG
	oH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = oH
	Fn9116(m, b+11408, b+2528)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	goto c
bP:
	oB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = oB
	oC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = oC
	Fn9207(m, b+9120, b+2560)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if uint32(h3) < 3 {
		goto w
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	if uint32(h4) <= 2 {
		goto w
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	O = *(*int64)(unsafe.Add(a, uint32(f+h5)+16))
	if O == 0 {
		goto w
	}
	if 18444492273895866367 < uint64(O) {
		goto cK
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[530]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[531]))) = O
x:
	cS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[530])))
	if 1 < uint64(cS+-1) {
		goto cL
	}
	ft = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[531])))
	fu = float64(0)
	if base.F64_gt(ft, fu)|base.F64_lt(ft, fu) != 1 {
		R = b + 9120
		ab = h
		goto s
	}
	goto p
bQ:
	if N&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(N)), float64(2.251799813685248e+15))
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = int64(uint64(N)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = base.F64_convert_i32_u(base.I32_wrap_i64(N))
	goto r
w:
	cR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[530]))) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[531]))) = cR
	goto x
cK:
	if O&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[530]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[531]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(O)), float64(2.251799813685248e+15))
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[530]))) = int64(uint64(O)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[531]))) = base.F64_convert_i32_u(base.I32_wrap_i64(O))
	goto x
cL:
	bp = b + 9120
	if cS == 0 {
		R = bp
		ab = h
		goto s
	}
	oD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[530])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = oD
	oE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[531])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = oE
	h6 = Fn10003(m, b+2544)
	a = m.M
	if h6 == 0 {
		R = bp
		ab = h
		goto s
	}
	goto p
bI:
	pm = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[532]))) = pm
	pn = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[533]))) = pn
	Fn10157(m, b+9104, b+5184, 111680, 6214632)
	a = m.M
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	dc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[534]))) = dc
	dd = 4691198851057451008
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[535]))) = dd
	po = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[536]))) = po
	pp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[537]))) = pp
	pq = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	pr = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[538]))) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[539]))) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[540]))) = pr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[541]))) = pq
	Fn9870(m, b+11408, b+5168, b+5152, b+5136)
	a = m.M
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	goto c
bJ:
	is = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	ac = Fn10049(m, is, 72)
	a = m.M
	ad = f + ac
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = ac + 16
	*(*int32)(unsafe.Add(a, uint32(ad))) = 0
	c4 = 4691198851057451008
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = c4
	c5 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[545]))) = c4
	S = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[545])))
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[544])))
	c7 = c6 + -1
	if 3 < uint64(c7) {
		goto y
	}
	switch base.I32_wrap_i64(c7) {
	default:
	case 1, 2:
		goto y
	case 3:
		goto cM
	}
	c8 = base.I64_reinterpret_f64(S)
	if 18444492273895866367 < uint64(c8) {
		goto cN
	}
	c9 = c8
cO:
	at = c9
ac:
	it = 0
	iu = *(*int32)(unsafe.Add(a, _consts[35]))
	bq = iu + ac
	*(*int32)(unsafe.Add(a, uint32(bq))) = 1
	if at == 0 {
		goto cP
	}
	da = at
cQ:
	*(*int64)(unsafe.Add(a, uint32(bq+it)+16)) = da
	*(*int32)(unsafe.Add(a, uint32(ad))) = 1
	db = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[546]))) = db
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[547]))) = base.F64_convert_i32_u(ac)
	pj = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	pk = *(*int64)(unsafe.Add(a, uint32(l6)))
	pl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[547])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[548]))) = pl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[549]))) = db
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[550]))) = pk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[551]))) = pj
	Fn9301(m, b+9312, b+5040, b+5024)
	a = m.M
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	goto c
y:
	at = c6<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(S)) | -2251799813685248
	goto ac
cM:
	if base.F64_ge(S, float64(0)) == 0 {
		goto cR
	}
	if base.F64_lt(S, float64(4.294967296e+09)) != 0 {
		goto y
	}
cR:
	pi = Fn9997(m, S)
	a = m.M
	at = pi
	goto ac
cN:
	c9 = 9221120237041090560
	goto cO
cP:
	da = -2243003720663040
	goto cQ
bl:
	rm = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[552]))) = rm
	rn = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[553]))) = rn
	Fn10157(m, b+9104, b+6032, 111680, 6214560)
	a = m.M
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	dG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[554]))) = dG
	dH = 4683223543465377792
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[555]))) = dH
	ro = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[556]))) = ro
	rp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[557]))) = rp
	rq = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	rr = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[558]))) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[559]))) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[560]))) = rr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[561]))) = rq
	Fn9870(m, b+11408, b+6016, b+6000, b+5984)
	a = m.M
	jy = m.ExcPending
	if jy != 0 {
		goto a
	}
	rs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = rs
	rt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = rt
	goto bo
bm:
	jt = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	ae = Fn10049(m, jt, 72)
	a = m.M
	af = f + ae
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = ae + 16
	*(*int32)(unsafe.Add(a, uint32(af))) = 0
	dy = 4683223543465377792
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[562]))) = dy
	dz = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[563]))) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[564]))) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[565]))) = dy
	T = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[565])))
	dA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[564])))
	dB = dA + -1
	if 3 < uint64(dB) {
		goto z
	}
	switch base.I32_wrap_i64(dB) {
	default:
	case 1, 2:
		goto z
	case 3:
		goto cS
	}
	dC = base.I64_reinterpret_f64(T)
	if 18444492273895866367 < uint64(dC) {
		goto cT
	}
	dD = dC
cU:
	au = dD
ad:
	ju = 0
	jv = *(*int32)(unsafe.Add(a, _consts[35]))
	br = jv + ae
	*(*int32)(unsafe.Add(a, uint32(br))) = 1
	if au == 0 {
		goto cV
	}
	dE = au
cW:
	*(*int64)(unsafe.Add(a, uint32(br+ju)+16)) = dE
	*(*int32)(unsafe.Add(a, uint32(af))) = 1
	dF = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[566]))) = dF
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[567]))) = base.F64_convert_i32_u(ae)
	rh = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	ri = *(*int64)(unsafe.Add(a, uint32(l6)))
	rj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[567])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[568]))) = rj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[569]))) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[570]))) = ri
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[571]))) = rh
	Fn9301(m, b+9312, b+5888, b+5872)
	a = m.M
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
	goto bn
z:
	au = dA<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(T)) | -2251799813685248
	goto ad
cS:
	if base.F64_ge(T, float64(0)) == 0 {
		goto cX
	}
	if base.F64_lt(T, float64(4.294967296e+09)) != 0 {
		goto z
	}
cX:
	rg = Fn9997(m, T)
	a = m.M
	au = rg
	goto ad
cT:
	dD = 9221120237041090560
	goto cU
cV:
	dE = -2243003720663040
	goto cW
bf:
	rS = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[572]))) = rS
	rT = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = rT
	Fn10157(m, b+9104, b+5728, 111680, 6214488)
	a = m.M
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
	dW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = dW
	dX = 4683283466849091584
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[575]))) = dX
	rU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[576]))) = rU
	rV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = rV
	rW = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	rX = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[579]))) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = rX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[581]))) = rW
	Fn9870(m, b+11408, b+5712, b+5696, b+5680)
	a = m.M
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	rY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = rY
	rZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = rZ
	goto bi
bg:
	jJ = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	ag = Fn10049(m, jJ, 72)
	a = m.M
	ah = f + ag
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = ag + 16
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	dO = 4683283466849091584
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = dO
	dP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[584]))) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[585]))) = dO
	U = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[585])))
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[584])))
	dR = dQ + -1
	if 3 < uint64(dR) {
		goto A
	}
	switch base.I32_wrap_i64(dR) {
	default:
	case 1, 2:
		goto A
	case 3:
		goto cY
	}
	dS = base.I64_reinterpret_f64(U)
	if 18444492273895866367 < uint64(dS) {
		goto cZ
	}
	dT = dS
c0:
	av = dT
ae:
	jK = 0
	jL = *(*int32)(unsafe.Add(a, _consts[35]))
	bs = jL + ag
	*(*int32)(unsafe.Add(a, uint32(bs))) = 1
	if av == 0 {
		goto c1
	}
	dU = av
c2:
	*(*int64)(unsafe.Add(a, uint32(bs+jK)+16)) = dU
	*(*int32)(unsafe.Add(a, uint32(ah))) = 1
	dV = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[586]))) = dV
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[587]))) = base.F64_convert_i32_u(ag)
	rN = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	rO = *(*int64)(unsafe.Add(a, uint32(l6)))
	rP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[587])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[588]))) = rP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[589]))) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[590]))) = rO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[591]))) = rN
	Fn9301(m, b+9312, b+5584, b+5568)
	a = m.M
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	goto bh
A:
	av = dQ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(U)) | -2251799813685248
	goto ae
cY:
	if base.F64_ge(U, float64(0)) == 0 {
		goto c3
	}
	if base.F64_lt(U, float64(4.294967296e+09)) != 0 {
		goto A
	}
c3:
	rM = Fn9997(m, U)
	a = m.M
	av = rM
	goto ae
cZ:
	dT = 9221120237041090560
	goto c0
c1:
	dU = -2243003720663040
	goto c2
o:
	aw = d2<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(V)) | -2251799813685248
	goto W
a8:
	if base.F64_ge(V, float64(0)) == 0 {
		goto c4
	}
	if base.F64_lt(V, float64(4.294967296e+09)) != 0 {
		goto o
	}
c4:
	sg = Fn9997(m, V)
	a = m.M
	aw = sg
	goto W
a9:
	d5 = 9221120237041090560
	goto ba
bb:
	d6 = -2243003720663040
	goto bc
n:
	ax = ec<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(W)) | -2251799813685248
	goto V
a1:
	if base.F64_ge(W, float64(0)) == 0 {
		goto c5
	}
	if base.F64_lt(W, float64(4.294967296e+09)) != 0 {
		goto n
	}
c5:
	sq = Fn9997(m, W)
	a = m.M
	ax = sq
	goto V
a2:
	ef = 9221120237041090560
	goto a3
a4:
	eg = -2243003720663040
	goto a5
m:
	ay = em<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(X)) | -2251799813685248
	goto U
aU:
	if base.F64_ge(X, float64(0)) == 0 {
		goto c6
	}
	if base.F64_lt(X, float64(4.294967296e+09)) != 0 {
		goto m
	}
c6:
	sA = Fn9997(m, X)
	a = m.M
	ay = sA
	goto U
aV:
	ep = 9221120237041090560
	goto aW
aX:
	eq = -2243003720663040
	goto aY
aR:
	sQ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = sQ
	sR = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = sR
	Fn10157(m, b+9104, b+3808, 111680, 6214200)
	a = m.M
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	eG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[592]))) = eG
	eH = 4682412653639892992
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[593]))) = eH
	sS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = sS
	sT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = sT
	sU = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	sV = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = eG
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = sV
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = sU
	Fn9870(m, b+11408, b+3792, b+3776, b+3760)
	a = m.M
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	goto c
aS:
	kh = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	ao = Fn10049(m, kh, 72)
	a = m.M
	ap = f + ao
	*(*int64)(unsafe.Add(a, uint32(ap)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = ao + 16
	*(*int32)(unsafe.Add(a, uint32(ap))) = 0
	ey = 4682412653639892992
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[594]))) = ey
	ez = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[595]))) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = ey
	bx = b + 3680
	Y = *(*float64)(unsafe.Add(a, uint32(bx)))
	eA = *(*int64)(unsafe.Add(a, uint32(bx)+8))
	eB = eA + -1
	if 3 < uint64(eB) {
		goto B
	}
	switch base.I32_wrap_i64(eB) {
	default:
	case 1, 2:
		goto B
	case 3:
		goto c7
	}
	eC = base.I64_reinterpret_f64(Y)
	if 18444492273895866367 < uint64(eC) {
		goto c8
	}
	eD = eC
c9:
	az = eD
af:
	ki = 0
	kj = *(*int32)(unsafe.Add(a, _consts[35]))
	by = kj + ao
	*(*int32)(unsafe.Add(a, uint32(by))) = 1
	if az == 0 {
		goto da
	}
	eE = az
db:
	*(*int64)(unsafe.Add(a, uint32(by+ki)+16)) = eE
	*(*int32)(unsafe.Add(a, uint32(ap))) = 1
	eF = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[596]))) = eF
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[597]))) = base.F64_convert_i32_u(ao)
	sN = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	sO = *(*int64)(unsafe.Add(a, uint32(l6)))
	sP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[597])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = sP
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = eF
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = sO
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = sN
	Fn9301(m, b+9312, b+3664, b+3648)
	a = m.M
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	goto c
B:
	az = eA<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(Y)) | -2251799813685248
	goto af
c7:
	if base.F64_ge(Y, float64(0)) == 0 {
		goto dc
	}
	if base.F64_lt(Y, float64(4.294967296e+09)) != 0 {
		goto B
	}
dc:
	sM = Fn9997(m, Y)
	a = m.M
	az = sM
	goto af
c8:
	eD = 9221120237041090560
	goto c9
da:
	eE = -2243003720663040
	goto db
C:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = j
	fe = int64(*(*uint8)(unsafe.Add(a, uint32(e)+112)))
	ww = *(*float64)(unsafe.Add(a, uint32(e)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ww
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[598]))) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[599]))) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = fe
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = fe
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aK
	u9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = u9
	va = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = va
	vb = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = vb
	Fn9870(m, b+8000, b+624, b+608, b+592)
	a = m.M
	lq = m.ExcPending
	if lq != 0 {
		goto a
	}
	ff = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[600])))
	if 1 < uint64(ff+-1) {
		goto dd
	}
	fX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[601])))
	fY = float64(0)
	if base.F64_gt(fX, fY)|base.F64_lt(fX, fY) == 1 {
		goto ag
	}
ah:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	fg = int64(*(*uint8)(unsafe.Add(a, uint32(e)+128)))
	wx = *(*float64)(unsafe.Add(a, uint32(e)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = wx
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[602]))) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[603]))) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = fg
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = fg
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aL
	vo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = vo
	vp = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = vp
	vq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = vq
	Fn9870(m, b+7936, b+464, b+448, b+432)
	a = m.M
	lx = m.ExcPending
	if lx != 0 {
		goto a
	}
	fh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[604])))
	if 1 < uint64(fh+-1) {
		goto de
	}
	fZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[605])))
	f0 = float64(0)
	if base.F64_gt(fZ, f0)|base.F64_lt(fZ, f0) == 1 {
		goto ai
	}
	goto c
j:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = j
	eO = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	wn = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = wn
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[606]))) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[607]))) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = eO
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = eO
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = aB
	tp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = tp
	tq = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = tq
	tr = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = tr
	Fn9870(m, b+8384, b+1664, b+1648, b+1632)
	a = m.M
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
	eP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[608])))
	if 1 < uint64(eP+-1) {
		goto df
	}
	fx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[609])))
	fy = float64(0)
	if base.F64_gt(fx, fy)|base.F64_lt(fx, fy) == 1 {
		goto k
	}
	goto C
al:
	if eN == 0 {
		goto j
	}
	tn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = tn
	to = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = to
	kA = Fn10003(m, b+1680)
	a = m.M
	if kA != 0 {
		goto k
	}
	goto j
df:
	if eP == 0 {
		goto C
	}
	ts = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[608])))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = ts
	tt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[609])))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = tt
	kC = Fn10003(m, b+1616)
	a = m.M
	if kC == 0 {
		goto C
	}
	goto k
e:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	eY = int64(*(*uint8)(unsafe.Add(a, uint32(e)+64)))
	wr = *(*float64)(unsafe.Add(a, uint32(e)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = wr
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[610]))) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[611]))) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = eY
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = eY
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aF
	t5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = t5
	t6 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = t6
	t7 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = t7
	Fn9870(m, b+8224, b+1248, b+1232, b+1216)
	a = m.M
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[612])))
	if 1 < uint64(eZ+-1) {
		goto dg
	}
	fH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[613])))
	fI = float64(0)
	if base.F64_gt(fH, fI)|base.F64_lt(fH, fI) != 1 {
		goto D
	}
E:
	uf = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = uf
	ug = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ug
	Fn10157(m, b+11408, b+1120, 146936, 3714144)
	a = m.M
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aH
	fL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = fL
	if aH == 0 {
		goto d
	}
	bz = base.I32_trunc_sat_f64_u(fL)
	if aH != 7 {
		goto dh
	}
	if bz == 0 {
		goto d
	}
dh:
	if base.I32_wrap_i64(aH) != 72 {
		goto di
	}
	kX = *(*int32)(unsafe.Add(a, uint32(l+bz)))
	a2 = base.F64_convert_i32_u(kX)
dj:
	fN = float64(0)
	if base.F64_gt(a2, fN)|base.F64_lt(a2, fN) != 1 {
		goto d
	}
dk:
	ul = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ul
	um = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = um
	Fn10157(m, b+11408, b+1072, 146936, 3714216)
	a = m.M
	k0 = m.ExcPending
	if k0 != 0 {
		goto a
	}
	e2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = e2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = e3
	fO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = fO
	bA = 0
	e4 = e3 & 4294967295
	if e4 == 72 {
		aV = bA
		goto dl
	}
	un = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = un
	uo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = uo
	Fn9115(m, b+9184, b+1056)
	a = m.M
	k1 = m.ExcPending
	if k1 != 0 {
		goto a
	}
	up = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = up
	uq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = uq
	Fn10116(m, b+1040)
	a = m.M
	wt = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	aV = base.I32_trunc_sat_f64_u(wt)
dl:
	aW = l + aV
	k2 = *(*int32)(unsafe.Add(a, _consts[46]))
	bB = base.I32_trunc_sat_f64_u(fO)
	aX = l + bB
	i = bA
dm:
	if e4 != 72 {
		goto dn
	}
	bC = *(*int32)(unsafe.Add(a, uint32(aX)))
	if bC <= i {
		goto F
	}
	if uint32(bC) <= uint32(i) {
		goto G
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	if uint32(k3) <= uint32(i) {
		goto G
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	P = *(*int64)(unsafe.Add(a, uint32(l+k4+i<<3)))
	if P == 0 {
		goto G
	}
	if 18444492273895866367 < uint64(P) {
		goto do
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = P
H:
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e8
	uA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uA
	if base.I32_wrap_i64(e8) != 0 {
		goto dp
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[614]))) = base.F64_convert_i32_u(bB)
	e9 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[615]))) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = e9
	uB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[614])))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = uB
	Fn9424(m, b+9136, b+976, i)
	a = m.M
	lb = m.ExcPending
	if lb != 0 {
		goto a
	}
dp:
	aq = i + 1
I:
	uC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = uC
	uD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = uD
	lc = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if lc == 6 {
		goto dq
	}
	ld = Fn10113(m, k2+2652, l2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = base.F64_convert_i32_u(ld)
dq:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[616]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[617]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[618]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[619]))) = J
	uE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = uE
	uF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = uF
	uG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = uG
	uH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = uH
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = J
	uI = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = uI
	uJ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = uJ
	Fn1054(m, b+11408, b+960, l2, b+944, b+928, b+912, b+896)
	a = m.M
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	i = aq
	goto dm
l:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	eS = int64(*(*uint8)(unsafe.Add(a, uint32(e)+64)))
	wp = *(*float64)(unsafe.Add(a, uint32(e)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = wp
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[620]))) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[621]))) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = eS
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = eS
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aD
	tz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = tz
	tA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = tA
	tB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = tB
	Fn9870(m, b+8320, b+1536, b+1520, b+1504)
	a = m.M
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	eT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[622])))
	if 1 < uint64(eT+-1) {
		goto dr
	}
	fB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[623])))
	fC = float64(0)
	if base.F64_gt(fB, fC)|base.F64_lt(fB, fC) != 1 {
		goto J
	}
	goto g
am:
	if eR == 0 {
		goto l
	}
	tx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = tx
	ty = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = ty
	kE = Fn10003(m, b+1552)
	a = m.M
	if kE != 0 {
		goto g
	}
	goto l
J:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	eU = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	wq = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = wq
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[624]))) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[625]))) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = eU
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = eU
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = aE
	tE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = tE
	tF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = tF
	tG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = tG
	Fn9870(m, b+8288, b+1472, b+1456, b+1440)
	a = m.M
	kH = m.ExcPending
	if kH != 0 {
		goto a
	}
	eV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[626])))
	if 1 < uint64(eV+-1) {
		goto ds
	}
	fD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[627])))
	fE = float64(0)
	if base.F64_gt(fD, fE)|base.F64_lt(fD, fE) == 1 {
		goto g
	}
	goto e
dr:
	if eT == 0 {
		goto J
	}
	tC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[622])))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = tC
	tD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[623])))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = tD
	kG = Fn10003(m, b+1488)
	a = m.M
	if kG != 0 {
		goto g
	}
	goto J
ds:
	if eV == 0 {
		goto e
	}
	tH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[626])))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = tH
	tI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[627])))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = tI
	kI = Fn10003(m, b+1424)
	a = m.M
	if kI == 0 {
		goto e
	}
	goto g
an:
	tL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = tL
	tM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = tM
	Fn10157(m, b+11408, b+1408, 46288, 3714000)
	a = m.M
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
	tN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = tN
	tO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = tO
	goto ao
ap:
	if eX == 0 {
		goto e
	}
	tP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = tP
	tQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = tQ
	kL = Fn10003(m, b+1376)
	a = m.M
	if kL == 0 {
		goto e
	}
	goto aq
ar:
	tV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = tV
	tW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = tW
	Fn10157(m, b+11408, b+1360, 46288, 3714072)
	a = m.M
	kN = m.ExcPending
	if kN != 0 {
		goto a
	}
	tX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = tX
	tY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = tY
	goto as
d:
	fa = int64(*(*uint8)(unsafe.Add(a, uint32(e)+96)))
	wu = *(*float64)(unsafe.Add(a, uint32(e)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = wu
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = fa
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = fa
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aI
	uK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = uK
	uL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = uL
	uM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = uM
	Fn9870(m, b+8096, b+880, b+864, b+848)
	a = m.M
	lf = m.ExcPending
	if lf != 0 {
		goto a
	}
	fb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[630])))
	if 1 < uint64(fb+-1) {
		goto dt
	}
	fR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[631])))
	fS = float64(0)
	if base.F64_gt(fR, fS)|base.F64_lt(fR, fS) != 1 {
		goto K
	}
L:
	uU = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = uU
	uV = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = uV
	Fn10157(m, b+11408, b+752, 146776, 3714288)
	a = m.M
	lj = m.ExcPending
	if lj != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = a1
	uW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uW
	if 1 < uint64(a1+-1) {
		goto du
	}
	fV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	fW = float64(0)
	if base.F64_gt(fV, fW)|base.F64_lt(fV, fW) == 1 {
		goto aj
	}
	goto c
D:
	e0 = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	ws = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = ws
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[632]))) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[633]))) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = e0
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = e0
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aG
	ua = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ua
	ub = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ub
	uc = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = uc
	Fn9870(m, b+8192, b+1184, b+1168, b+1152)
	a = m.M
	kU = m.ExcPending
	if kU != 0 {
		goto a
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[634])))
	if 1 < uint64(e1+-1) {
		goto dv
	}
	fJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[635])))
	fK = float64(0)
	if base.F64_gt(fJ, fK)|base.F64_lt(fJ, fK) == 1 {
		goto E
	}
	goto d
dg:
	if eZ == 0 {
		goto D
	}
	t8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[612])))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = t8
	t9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[613])))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = t9
	kT = Fn10003(m, b+1200)
	a = m.M
	if kT != 0 {
		goto E
	}
	goto D
dv:
	if e1 == 0 {
		goto d
	}
	ud = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[634])))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ud
	ue = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[635])))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ue
	kV = Fn10003(m, b+1136)
	a = m.M
	if kV == 0 {
		goto d
	}
	goto E
dw:
	if a0 == 0 {
		goto d
	}
	uj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = uj
	uk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = uk
	kZ = Fn10003(m, b+1088)
	a = m.M
	if kZ == 0 {
		goto d
	}
	goto dk
di:
	uh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = uh
	ui = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ui
	Fn9872(m, b+11408, b+1104)
	a = m.M
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
	fM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = a0
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = fM
	if 1 < uint64(a0+-1) {
		goto dw
	}
	a2 = fM
	goto dj
G:
	e7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = e7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = e7
	goto H
F:
	ux = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	if ux != 0 {
		goto dx
	}
	if aV == 0 {
		goto c
	}
dx:
	Fn10117(m)
	a = m.M
	uy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = uy
	uz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = uz
	Fn9116(m, b+11408, b+992)
	a = m.M
	la = m.ExcPending
	if la != 0 {
		goto a
	}
	goto c
dn:
	ur = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ur
	us = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = us
	Fn9207(m, b+11408, b+1024)
	a = m.M
	k5 = m.ExcPending
	if k5 != 0 {
		goto a
	}
	ut = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ut
	uu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uu
	k6 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if uint32(k6) < 3 {
		goto M
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	if uint32(k7) <= 2 {
		goto M
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	Q = *(*int64)(unsafe.Add(a, uint32(l+k8)+16))
	if Q == 0 {
		goto M
	}
	if 18444492273895866367 < uint64(Q) {
		goto dy
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[636]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[637]))) = Q
N:
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[636])))
	if 1 < uint64(e6+-1) {
		goto dz
	}
	fP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[637])))
	fQ = float64(0)
	if base.F64_gt(fP, fQ)|base.F64_lt(fP, fQ) != 1 {
		aq = i
		goto I
	}
	goto F
do:
	if P&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(P)), float64(2.251799813685248e+15))
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = int64(uint64(P)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = base.F64_convert_i32_u(base.I32_wrap_i64(P))
	goto H
M:
	e5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[636]))) = e5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[637]))) = e5
	goto N
dy:
	if Q&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[636]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[637]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(Q)), float64(2.251799813685248e+15))
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[636]))) = int64(uint64(Q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[637]))) = base.F64_convert_i32_u(base.I32_wrap_i64(Q))
	goto N
dz:
	if e6 == 0 {
		aq = i
		goto I
	}
	uv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[636])))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = uv
	uw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[637])))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = uw
	k9 = Fn10003(m, b+1008)
	a = m.M
	if k9 == 0 {
		aq = i
		goto I
	}
	goto F
K:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = j
	fc = int64(*(*uint8)(unsafe.Add(a, uint32(e)+64)))
	wv = *(*float64)(unsafe.Add(a, uint32(e)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = wv
	aJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638]))) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639]))) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = fc
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fc
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aJ
	uP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = uP
	uQ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = uQ
	uR = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = uR
	Fn9870(m, b+8064, b+816, b+800, b+784)
	a = m.M
	lh = m.ExcPending
	if lh != 0 {
		goto a
	}
	fd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[640])))
	if 1 < uint64(fd+-1) {
		goto dA
	}
	fT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[641])))
	fU = float64(0)
	if base.F64_gt(fT, fU)|base.F64_lt(fT, fU) == 1 {
		goto L
	}
	goto c
dt:
	if fb == 0 {
		goto K
	}
	uN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[630])))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = uN
	uO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[631])))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = uO
	lg = Fn10003(m, b+832)
	a = m.M
	if lg != 0 {
		goto L
	}
	goto K
dA:
	if fd == 0 {
		goto c
	}
	uS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[640])))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = uS
	uT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[641])))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = uT
	li = Fn10003(m, b+768)
	a = m.M
	if li == 0 {
		goto c
	}
	goto L
aj:
	uZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = uZ
	u0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = u0
	Fn10157(m, b+11408, b+720, 146776, 3714360)
	a = m.M
	ll = m.ExcPending
	if ll != 0 {
		goto a
	}
	u1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = u1
	u2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = u2
	lm = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if lm == 6 {
		goto dB
	}
	ln = *(*int32)(unsafe.Add(a, _consts[46]))
	lo = Fn10113(m, ln+2652, l2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = base.F64_convert_i32_u(lo)
dB:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[642]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[643]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[644]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[645]))) = K
	u3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = u3
	u4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = u4
	u5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = u5
	u6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = u6
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = K
	u7 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = u7
	u8 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = u8
	Fn1054(m, b+11408, b+704, l2, b+688, b+672, b+656, b+640)
	a = m.M
	lp = m.ExcPending
	if lp != 0 {
		goto a
	}
	goto c
du:
	if a1 == 0 {
		goto c
	}
	uX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = uX
	uY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = uY
	lk = Fn10003(m, b+736)
	a = m.M
	if lk == 0 {
		goto c
	}
	goto aj
ag:
	ve = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ve
	vf = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = vf
	Fn10157(m, b+11408, b+560, 147544, 3714432)
	a = m.M
	ls = m.ExcPending
	if ls != 0 {
		goto a
	}
	vg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = vg
	vh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = vh
	lt = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if lt == 6 {
		goto dC
	}
	lu = *(*int32)(unsafe.Add(a, _consts[46]))
	lv = Fn10113(m, lu+2652, l2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = base.F64_convert_i32_u(lv)
dC:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[646]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[648]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[649]))) = L
	vi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = vi
	vj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = vj
	vk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = vk
	vl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = vl
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = L
	vm = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = vm
	vn = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = vn
	Fn1054(m, b+11408, b+544, l2, b+528, b+512, b+496, b+480)
	a = m.M
	lw = m.ExcPending
	if lw != 0 {
		goto a
	}
	goto c
dd:
	if ff == 0 {
		goto ah
	}
	vc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[600])))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = vc
	vd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[601])))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = vd
	lr = Fn10003(m, b+576)
	a = m.M
	if lr == 0 {
		goto ah
	}
	goto ag
ai:
	fi = int64(*(*uint8)(unsafe.Add(a, uint32(e)+144)))
	wy = *(*float64)(unsafe.Add(a, uint32(e)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = wy
	aM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[650]))) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[651]))) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = fi
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fi
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aM
	vt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = vt
	vu = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = vu
	vv = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = vv
	Fn9870(m, b+7904, b+400, b+384, b+368)
	a = m.M
	lz = m.ExcPending
	if lz != 0 {
		goto a
	}
	fj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[652])))
	if 1 < uint64(fj+-1) {
		goto dD
	}
	f1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[653])))
	f2 = float64(0)
	if base.F64_gt(f1, f2)|base.F64_lt(f1, f2) != 1 {
		goto O
	}
	goto c
de:
	if fh == 0 {
		goto c
	}
	vr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[604])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = vr
	vs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[605])))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = vs
	ly = Fn10003(m, b+416)
	a = m.M
	if ly == 0 {
		goto c
	}
	goto ai
O:
	fk = int64(*(*uint8)(unsafe.Add(a, uint32(e)+160)))
	wz = *(*float64)(unsafe.Add(a, uint32(e)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = wz
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[654]))) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[655]))) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = fk
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fk
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aN
	vy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = vy
	vz = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = vz
	vA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = vA
	Fn9870(m, b+7872, b+336, b+320, b+304)
	a = m.M
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
	fl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[656])))
	if 1 < uint64(fl+-1) {
		goto dE
	}
	f3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[657])))
	f4 = float64(0)
	if base.F64_gt(f3, f4)|base.F64_lt(f3, f4) != 1 {
		goto P
	}
	goto c
dD:
	if fj == 0 {
		goto O
	}
	vw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[652])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = vw
	vx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[653])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = vx
	lA = Fn10003(m, b+352)
	a = m.M
	if lA != 0 {
		goto c
	}
	goto O
P:
	fm = int64(*(*uint8)(unsafe.Add(a, uint32(e)+176)))
	wA = *(*float64)(unsafe.Add(a, uint32(e)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = wA
	aO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = fm
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fm
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aO
	vD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = vD
	vE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = vE
	vF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = vF
	Fn9870(m, b+7840, b+272, b+256, b+240)
	a = m.M
	lD = m.ExcPending
	if lD != 0 {
		goto a
	}
	fn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[660])))
	if 1 < uint64(fn+-1) {
		goto dF
	}
	f5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[661])))
	f6 = float64(0)
	if base.F64_gt(f5, f6)|base.F64_lt(f5, f6) != 1 {
		goto Q
	}
	goto c
dE:
	if fl == 0 {
		goto P
	}
	vB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[656])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = vB
	vC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[657])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = vC
	lC = Fn10003(m, b+288)
	a = m.M
	if lC != 0 {
		goto c
	}
	goto P
Q:
	lF = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if lF != 72 {
		goto dG
	}
	wB = *(*float64)(unsafe.Add(a, uint32(l6)))
	lG = *(*int32)(unsafe.Add(a, uint32(l+base.I32_trunc_sat_f64_u(wB))+12))
	if lG == 0 {
		goto dH
	}
	vI = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = vI
	vJ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = vJ
	Fn10157(m, b+9168, b+128, 111680, 3714504)
	a = m.M
	lH = m.ExcPending
	if lH != 0 {
		goto a
	}
	vK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = vK
	vL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = vL
	Fn10157(m, b+11408, b+112, 3152, 3714576)
	a = m.M
	lI = m.ExcPending
	if lI != 0 {
		goto a
	}
	fo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = fp
	vM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = vM
	vN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = vN
	vO = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	vP = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fp
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fo
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = vP
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = vO
	Fn9870(m, b+9200, b+96, b+80, b+64)
	a = m.M
	lJ = m.ExcPending
	if lJ != 0 {
		goto a
	}
	goto c
dF:
	if fn == 0 {
		goto Q
	}
	vG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[660])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = vG
	vH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[661])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = vH
	lE = Fn10003(m, b+224)
	a = m.M
	if lE != 0 {
		goto c
	}
	goto Q
dG:
	vZ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = vZ
	v0 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = v0
	Fn10157(m, b+9104, b+208, 111680, 6213912)
	a = m.M
	lN = m.ExcPending
	if lN != 0 {
		goto a
	}
	v1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = v1
	v2 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = v2
	Fn10157(m, b+9088, b+192, 3152, 6213984)
	a = m.M
	lO = m.ExcPending
	if lO != 0 {
		goto a
	}
	v3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = v3
	v4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = v4
	v5 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	v6 = *(*int64)(unsafe.Add(a, uint32(l6)))
	v7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = v7
	v8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = v8
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = v6
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = v5
	Fn9870(m, b+11408, b+176, b+160, b+144)
	a = m.M
	lP = m.ExcPending
	if lP != 0 {
		goto a
	}
	goto c
dH:
	vQ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = vQ
	vR = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = vR
	Fn10157(m, b+11408, b+48, 3152, 3714648)
	a = m.M
	lK = m.ExcPending
	if lK != 0 {
		goto a
	}
	vS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = vS
	vT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = vT
	lL = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	ar = Fn10049(m, lL, 72)
	a = m.M
	as = l + ar
	*(*int64)(unsafe.Add(a, uint32(as)+8)) = 2
	bD = 16
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = ar + bD
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(as))) = bE
	vU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = vU
	vV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = vV
	Fn10109(m, ar, bE, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as))) = 1
	fq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = fq
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[663]))) = base.F64_convert_i32_u(ar)
	vW = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	vX = *(*int64)(unsafe.Add(a, uint32(l6)))
	vY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[663])))
	*(*int64)(unsafe.Add(a, uint32(b))) = vY
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fq
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = vX
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = vW
	Fn9301(m, b+9200, b+bD, b)
	a = m.M
	lM = m.ExcPending
	if lM != 0 {
		goto a
	}
	goto c
au:
	fr = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fr
	*(*int64)(unsafe.Add(a, uint32(l0))) = fr
	goto av
}
func Fn4281(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var eS, b, eT, eU, d, aP, H, k, aQ, eV, eW, eX, eY, eZ, e0, e1 int32
	var aR, ad, h, aS, e2, e3, aT, e4, ae, e5, e6, e7, aU, e8, e9, fa int32
	var fb, aV, af, i, aW, fc, fd, aX, fe, ag, ff, fg, fh, aY, aZ, fi int32
	var fj, fk, a0, j, fl, a1, fm, fn, fo, fp, a2, fq, fr, fs, ft, fu int32
	var a3, e, a4, a5, fv, fw, fx, fy, a6, fz, fA, fB, P, L, l, fC int32
	var a7, a8, ah, fD, fE, fF, a9, fG, fH, fI, fJ, fK, ba, ai, fL, fM int32
	var fN, bb, fO, fP, fQ, bc, fR, fS, fT, fU, fV, fW, bd, be, fX, fY int32
	var fZ, f0, f1, bf, bg, f2, f3, f4, f5, Q, n, f6, bh, bi, aj, f7 int32
	var f8, f9, bj, ga, gb, gc, gd, ge, bk, ak, gf, gg, gh, bl, gi, gj int32
	var gk, bm, gl, gm, gn, bn, al, f, bo, gp, gq, bp, gr, am, gs, gt int32
	var gu, bq, gv, gw, gx, gy, br, an, g, bs, gz, gA, bt, gB, ao, gC int32
	var gD, gE, bu, gF, gG, gH, N, gI, gJ, gK, bv, bw, ap, R, gL, gM int32
	var gN, gO, o, bx, gP, S, by, bz, gQ, gR, bA, bB, aq, T, gS, gT int32
	var gU, gV, p, bC, gW, U, bD, bE, gX, gY, O, q, gZ, bF, bG, ar int32
	var g0, g1, g2, bH, g3, g4, g5, g6, g7, bI, as, g8, g9, ha, bJ, hb int32
	var hc, hd, bK, he, hf, hg, hh, bL, bM, at, V, hi, hj, hk, hl, r int32
	var bN, hm, W, bO, hn, ho, bP, bQ, au, X, hp, hq, hr, hs, s, bR int32
	var ht, Y, bS, hu int32
	var c, bT, bU, bV, bW, I, bX, bY, bZ, J, b0, b1, hv, hw, hx, hy int64
	var hz, hA, b2, hB, b3, b4, hC, hD, hE, hF, b5, t, hG, hH, hI, hJ int64
	var u, b6, b7, hK, hL, hM, hN, hO, hP, hQ, av, b8, b9, ca, hR, hS int64
	var cb, cc, v, hT, hU, hV, hW, w, cd, ce, hX, hY, hZ, h0, h1, h2 int64
	var h3, h4, h5, cf, h6, h7, h8, h9, ia, ib, ic, cg, id, ie, ig, ih int64
	var ii, ij, ik, ch, ci, cj, il, im, in, io, ip, ck, cl, K, cm, iq int64
	var ir, is, it, iu, iv, cn, iw, ix, iy, iz, iA, iB, iC, iD, co, iE int64
	var iF, iG, iH, iI, iJ, iK, aw, ax, cp, iL, iM, iN, iO, iP, iQ, iR int64
	var cq, cr, cs, iS, ct, iT, iU, iV, iW, ay, az, cu, iX, iY, cv, cw int64
	var aA, cx, Z, x, cy, cz, cA, iZ, i0, cB, cC, i1, i2, i3, i4, i5 int64
	var i6, i7, i8, i9, cD, aB, ja, cE, jb, cF, jc, cG, cH, cI, y, cJ int64
	var cK, jd, je, jf, jg, cL, cM, jh, ji, jj, jk, cN, cO, jl, cP, jm int64
	var jn, jo, jp, jq, jr, cQ, cR, js, jt, ju, jv, cS, jw, jx, cT, cU int64
	var cV, cW, cX, cY, jy, jz, jA, jB, jC, jD, jE, jF, jG, jH, jI, jJ int64
	var aC, jK, jL, jM, jN, jO, cZ, jP, jQ, c0, c1, c2, c3, c4, c5, jR int64
	var jS, jT, jU, jV, jW, jX, jY, jZ, j0, j1, j2, j3, j4, j5, j6, c6 int64
	var j7, j8, c7, c8, c9, j9, da, ka, kb, kc, db, dc, kd, dd, ke, kf int64
	var aD, aE, de, kg, kh, df, dg, aF, dh, aa, z, di, dj, dk, ki, kj int64
	var dl, dm, kk, kl, km, kn, ko, kp, kq, kr, ks, dn, aG, kt, do, ku int64
	var kv, dp, dq, dr, A, ds, dt, kw, kx, ky, kz, du, dv, kA, kB, kC int64
	var kD, dw, dx, kE, dy, kF, kG, kH, kI, dz, dA, kJ, kK, kL, kM, aH int64
	var dB, dC, dD, kN, kO, kP, kQ, B, kR, kS, kT, kU, C, dE, dF, kV int64
	var kW, kX, kY, kZ, k0, k1, aI, dG, dH, dI, k2, k3, dJ, dK, D, k4 int64
	var k5, k6, k7, E, dL, dM, k8, k9, la, lb, lc, ld, dN, dO, le, dP int64
	var lf, lg, lh, li, lj, lk, ll, dQ, lm, ln, dR, dS, dT, dU, lo, lp int64
	var lq, lr, ls, lt, lu, lv, dV, lw, lx, ly, lz, lA, lB, lC, lD, lE int64
	var lF, lG, lH, lI, lJ, lK, dW, lL, lM, lN, lO, lP, lQ, lR, dX, dY int64
	var lS, dZ, lT, lU, aJ, d0, d1, lV, lW, d2, d3, aK, d4, ab, F, aL int64
	var d5, lX, lY, d6, d7, d8, lZ, l7, l8, l9, ma, mb, mc, md, me, mf int64
	var mg, mh, d9, ea, mi, eb, mj, mk, ml, aM, ec, ed, G, ee, ef, mm int64
	var mn, mo, mp, eg, eh, mq, mr, ms, mt, ei, ej, mu, ek, mv, mw, mx int64
	var my, mz, el, mA, mB, mC, mD, em, mE, mF, en, eo, ep, eq, mG, mH int64
	var mI, mJ, er, mK, mL, mM, mN, mO, mP, mQ, mR, mS, mT, mU, mV, mW int64
	var mX, mY, es, mZ, m0, m1, m2, m3, m4, m5 int64
	var m6, m7, m8, ac, m9, na, et, eu, nb, nc, nd, ev, ew, ne, nf, ng float64
	var nh, ni, nj, ex, nk, nl, nm, nn, no, np, aN, nq, nr, ns, nt, nu float64
	var ey, nv, ez, eA, eB, eC, eD, eE, eF, nw, eG, aO, nx, ny, nz, nA float64
	var nB, eH, nC, eI, nD, nE, eJ, eK, nF, nG, nH, eL, eM, nI, eN, eO float64
	var eP, nJ, eQ, eR float64
	eS = m.G0
	b = eS - 5712
	m.G0 = b
	if 33030144 <= uint32(b+3664) {
		goto N
	}
	eT = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(eT-(b+3664)) < 131073 {
		goto N
	}
	Fn8678(m, b+3664)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
N:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = c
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
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = c
	d = *(*int32)(unsafe.Add(a, _consts[35]))
	aP = 3
	H = Fn10114(m, l1, aP)
	a = m.M
	k = d + H
	m6 = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(k)+8)) = m6
	bT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(bT)
	if uint32(base.I32_wrap_i64(bT)) < uint32(aP) {
		goto al
	}
	Fn10056(m, H)
	a = m.M
al:
	m7 = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(k)+24)) = m7
	bU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(k)+32)) = uint8(bU)
	aQ = base.I32_wrap_i64(bU)
	if uint32(aQ) < 3 {
		goto am
	}
	Fn10056(m, H)
	a = m.M
am:
	m8 = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(k)+40)) = m8
	bV = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*uint8)(unsafe.Add(a, uint32(k)+48)) = uint8(bV)
	if uint32(base.I32_wrap_i64(bV)) < 3 {
		goto an
	}
	Fn10056(m, H)
	a = m.M
an:
	bW = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = bW
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = I
	bX = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = I
	bY = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = I
	Fn9121(m, b+3648, b+2464, b+2448, b+2432)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	bZ = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = bZ
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = J
	b0 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = J
	b1 = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = J
	Fn9121(m, b+3632, b+2416, b+2400, b+2384)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	eX = *(*int32)(unsafe.Add(a, _consts[46]))
	eY = Fn10113(m, eX+3910, H)
	a = m.M
	if aQ != 9 {
		goto ao
	}
	hv = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = hw
	Fn8799(m, b+3616, b+2352)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
ap:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = b2
	hB = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = hB
	b3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = b3
	b4 = b2 & 4294967295
	if b4 == 72 {
		goto aq
	}
	hC = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = hD
	Fn9115(m, b+3584, b+2336)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	hE = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = hF
	Fn10116(m, b+2320)
	a = m.M
aq:
	ac = base.F64_convert_i32_u(eY)
	m9 = *(*float64)(unsafe.Add(a, uint32(b)+3600))
	aR = base.I32_trunc_sat_f64_u(m9)
	ad = d + aR
	b5 = b4
	h = 0
ar:
	if base.I32_wrap_i64(b5) != 72 {
		goto as
	}
	aS = *(*int32)(unsafe.Add(a, uint32(ad)))
	if aS <= h {
		goto c
	}
	if uint32(aS) <= uint32(h) {
		goto d
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if uint32(e2) <= uint32(h) {
		goto d
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	t = *(*int64)(unsafe.Add(a, uint32(d+e3+h<<3)))
	if t == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(t) {
		goto at
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = t
e:
	dc = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = dc
	kd = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = kd
	if base.I32_wrap_i64(dc) != 0 {
		goto au
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = base.F64_convert_i32_u(aR)
	dd = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = dd
	ke = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ke
	Fn9424(m, b+3552, b+1184, h)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
au:
	Q = h + 1
f:
	kf = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = kf
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = aE
	aO = *(*float64)(unsafe.Add(a, uint32(b)+3568))
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = aO
	n = base.I32_wrap_i64(aE)
	if uint32(n+-80) < 12 {
		di = aD
		goto O
	}
	de = 0
	if n == 72 {
		aa = de
		goto P
	}
	if n == 195 {
		aa = de
		goto P
	}
	kg = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = kh
	Fn9115(m, b+3136, b+1168)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	df = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = df
	Fn10116(m, b+1152)
	a = m.M
	nx = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	bh = base.I32_trunc_sat_f64_u(nx)
	aF = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	dh = aF & 4294967295
	if dh != 0 {
		goto Q
	}
	if bh != 0 {
		goto Q
	}
	aa = aF
P:
	if n != 72 {
		di = aa
		goto O
	}
	bi = base.I32_trunc_sat_f64_u(aO)
	aj = d + bi
	f7 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if f7 == 0 {
		goto g
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if f8 == 0 {
		goto g
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	z = *(*int64)(unsafe.Add(a, uint32(d+f9)))
	if z == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(z) {
		goto av
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = z
h:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = aG
	kt = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = kt
	if base.I32_wrap_i64(aG) != 0 {
		dp = aG
		goto aw
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = base.F64_convert_i32_u(bi)
	do = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = do
	ku = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ku
	Fn9424(m, b+3504, b+1136, 0)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	kv = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	dp = kv
aw:
	nB = *(*float64)(unsafe.Add(a, uint32(b)+3504))
	dq = dp
	eH = nB
	dr = aa
ax:
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = dq
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = eH
	if n != 72 {
		goto ay
	}
	bk = base.I32_trunc_sat_f64_u(aO)
	ak = d + bk
	gf = *(*int32)(unsafe.Add(a, uint32(ak)))
	if uint32(gf) < 2 {
		goto i
	}
	gg = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if uint32(gg) <= 1 {
		goto i
	}
	gh = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	A = *(*int64)(unsafe.Add(a, uint32(d+gh)+8))
	if A == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(A) {
		goto az
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = A
j:
	dx = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = dx
	kE = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = kE
	if base.I32_wrap_i64(dx) != 0 {
		goto aA
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = base.F64_convert_i32_u(bk)
	dy = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dy
	kF = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = kF
	Fn9424(m, b+3472, b+960, 1)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
aA:
	kG = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = kH
R:
	kI = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	nC = *(*float64)(unsafe.Add(a, uint32(b)+3504))
	bm = 0
	dz = kI
	eI = nC
	dA = dr
aB:
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = dz
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = eI
	if dA != 0 {
		goto aC
	}
	if bm == 0 {
		goto aD
	}
aC:
	Fn10117(m)
	a = m.M
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = kK
	Fn9116(m, b+3136, b+944)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
aD:
	kL = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = kM
	Fn10157(m, b+3136, b+928, 471712, 4262784)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = aH
	dB = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = dB
	dC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = dB
	dD = aH & 4294967295
	if dD == 72 {
		goto aE
	}
	kN = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = kN
	kO = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = kO
	Fn9115(m, b+3456, b+912)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	kP = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = kQ
	Fn10116(m, b+896)
	a = m.M
aE:
	nD = *(*float64)(unsafe.Add(a, uint32(b)+3472))
	bn = base.I32_trunc_sat_f64_u(nD)
	al = d + bn
	f = 0
S:
	if dD != 72 {
		goto aF
	}
	bo = *(*int32)(unsafe.Add(a, uint32(al)))
	if bo <= f {
		goto k
	}
	if uint32(bo) <= uint32(f) {
		goto l
	}
	gp = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if uint32(gp) <= uint32(f) {
		goto l
	}
	gq = *(*int32)(unsafe.Add(a, uint32(al)+4))
	B = *(*int64)(unsafe.Add(a, uint32(d+gq+f<<3)))
	if B == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(B) {
		goto aG
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = B
m:
	dY = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = dY
	lS = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = lS
	if base.I32_wrap_i64(dY) != 0 {
		goto aH
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = base.F64_convert_i32_u(bn)
	dZ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dZ
	lT = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = lT
	Fn9424(m, b+3424, b+480, f)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
aH:
	O = f + 1
n:
	lU = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = lU
	aJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = aJ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = d0
	eP = *(*float64)(unsafe.Add(a, uint32(b)+3440))
	q = base.I32_wrap_i64(d0)
	if uint32(q+-80) < 12 {
		aL = aJ
		goto T
	}
	d1 = 0
	if q == 72 {
		ab = d1
		goto U
	}
	if q == 195 {
		ab = d1
		goto U
	}
	lV = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = lV
	lW = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = lW
	Fn9115(m, b+3136, b+464)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d2
	Fn10116(m, b+448)
	a = m.M
	nJ = *(*float64)(unsafe.Add(a, uint32(b)+3424))
	bF = base.I32_trunc_sat_f64_u(nJ)
	aK = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	d4 = aK & 4294967295
	if d4 != 0 {
		goto V
	}
	if bF != 0 {
		goto V
	}
	ab = aK
U:
	if q != 72 {
		aL = ab
		goto T
	}
	bG = base.I32_trunc_sat_f64_u(eP)
	ar = d + bG
	g0 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if g0 == 0 {
		goto o
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	if g1 == 0 {
		goto o
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	F = *(*int64)(unsafe.Add(a, uint32(d+g2)))
	if F == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(F) {
		goto aI
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = F
p:
	ea = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = ea
	mi = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = mi
	if base.I32_wrap_i64(ea) != 0 {
		goto aJ
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = base.F64_convert_i32_u(bG)
	eb = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = eb
	mj = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = mj
	Fn9424(m, b+3360, b+432, 0)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
aJ:
	mk = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = mk
	ml = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = ml
	aM = ab
W:
	ec = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = ec
	if q != 72 {
		goto aK
	}
	bI = base.I32_trunc_sat_f64_u(eP)
	as = d + bI
	g8 = *(*int32)(unsafe.Add(a, uint32(as)))
	if uint32(g8) < 2 {
		goto q
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(as)+8))
	if uint32(g9) <= 1 {
		goto q
	}
	ha = *(*int32)(unsafe.Add(a, uint32(as)+4))
	G = *(*int64)(unsafe.Add(a, uint32(d+ha)+8))
	if G == 0 {
		goto q
	}
	if 18444492273895866367 < uint64(G) {
		goto aL
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = G
r:
	ej = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = ej
	mu = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = mu
	if base.I32_wrap_i64(ej) != 0 {
		goto aM
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = base.F64_convert_i32_u(bI)
	ek = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ek
	mv = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = mv
	Fn9424(m, b+3344, b+256, 1)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
aM:
	mw = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = mw
	mx = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = mx
X:
	my = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = my
	mz = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = mz
	bK = 0
	el = aM
aN:
	if el != 0 {
		goto aO
	}
	if bK == 0 {
		goto aP
	}
aO:
	Fn10117(m)
	a = m.M
	mA = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = mA
	mB = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = mB
	Fn9116(m, b+3136, b+240)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
aP:
	mC = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = mC
	mD = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = mD
	Fn8778(m, b+2864, b+224)
	a = m.M
	em = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	if 1 < uint64(em+-1) {
		goto aQ
	}
	eQ = *(*float64)(unsafe.Add(a, uint32(b)+2864))
	eR = float64(0)
	if base.F64_gt(eQ, eR)|base.F64_lt(eQ, eR) == 1 {
		goto Y
	}
Z:
	mT = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = mT
	mU = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = mU
	ho = 3
	bP = int32(*(*uint8)(unsafe.Add(a, _consts[664])))
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(bP<<1)+uint32(_consts[665]))))
	au = bP * 12
	X = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[666])))
	hp = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[667])))
	if uint32(hp) <= uint32(X) {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[666]))) = X + bQ
	hq = *(*int32)(unsafe.Add(a, _consts[668]))
	hr = 72
	*(*uint8)(unsafe.Add(a, uint32(hq+int32(uint32(X)>>4)))) = uint8(hr)
	s = X
aS:
	bR = 0
	ht = *(*int32)(unsafe.Add(a, _consts[35]))
	Y = ht + s
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = bR
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = ho
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = s + 16
	*(*int32)(unsafe.Add(a, uint32(Y))) = bR
	mV = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = mV
	mW = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = mW
	Fn10109(m, s, 0, b+64)
	a = m.M
	mX = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = mX
	mY = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = mY
	Fn10109(m, s, 1, b+48)
	a = m.M
	bS = d + s
	*(*int64)(unsafe.Add(a, uint32(bS)+32)) = -2190227162529792
	*(*int32)(unsafe.Add(a, uint32(bS))) = 3
	*(*float64)(unsafe.Add(a, uint32(b)+3328)) = base.F64_convert_i32_u(s)
	es = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = es
	mZ = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = mZ
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = m0
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = m1
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = m2
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b))) = m3
	Fn8759(m, b+3136, b+32, b+16, b)
	a = m.M
	hu = m.ExcPending
	if hu == 0 {
		m4 = *(*int64)(unsafe.Add(a, uint32(b)+3144))
		*(*int64)(unsafe.Add(a, uint32(b)+3368)) = m4
		m5 = *(*int64)(unsafe.Add(a, uint32(b)+3136))
		*(*int64)(unsafe.Add(a, uint32(b)+3360)) = m5
		f = O
		goto S
	}
a:
	return
ao:
	hx = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = hy
	Fn10157(m, b+3136, b+2368, 46288, 4262712)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	hz = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = hA
	goto ap
d:
	db = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = db
	goto e
c:
	hM = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	if hM != 0 {
		goto aT
	}
	nb = *(*float64)(unsafe.Add(a, uint32(b)+3584))
	if base.I32_trunc_sat_f64_u(nb) == 0 {
		goto aU
	}
aT:
	Fn10117(m)
	a = m.M
	hN = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = hO
	Fn9116(m, b+3136, b+2272)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
aU:
	hP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = hQ
	Fn10157(m, b+3136, b+2256, 147544, 4262928)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = av
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = b8
	b9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = b8
	ca = av & 4294967295
	if ca == 72 {
		goto aV
	}
	hR = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = hS
	Fn9115(m, b+3136, b+2240)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = cb
	Fn10116(m, b+2224)
	a = m.M
aV:
	nc = *(*float64)(unsafe.Add(a, uint32(b)+3600))
	aV = base.I32_trunc_sat_f64_u(nc)
	af = d + aV
	i = 0
aW:
	if ca != 72 {
		goto aX
	}
	aW = *(*int32)(unsafe.Add(a, uint32(af)))
	if aW <= i {
		goto s
	}
	if uint32(aW) <= uint32(i) {
		goto t
	}
	fc = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if uint32(fc) <= uint32(i) {
		goto t
	}
	fd = *(*int32)(unsafe.Add(a, uint32(af)+4))
	v = *(*int64)(unsafe.Add(a, uint32(d+fd+i<<3)))
	if v == 0 {
		goto t
	}
	if 18444492273895866367 < uint64(v) {
		goto aY
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = v
u:
	cs = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = cs
	iS = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = iS
	if base.I32_wrap_i64(cs) != 0 {
		goto aZ
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = base.F64_convert_i32_u(aV)
	ct = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = ct
	iT = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = iT
	Fn9424(m, b+3136, b+1856, i)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	iU = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = iV
aZ:
	P = i + 1
	L = b + 3552
v:
	iW = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = iW
	ay = *(*int64)(unsafe.Add(a, uint32(L)+8))
	az = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = ay
	aN = *(*float64)(unsafe.Add(a, uint32(b)+3568))
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = aN
	l = base.I32_wrap_i64(ay)
	if uint32(l+-80) < 12 {
		cy = az
		goto aa
	}
	cu = 0
	if l == 72 {
		Z = cu
		goto ab
	}
	if l == 195 {
		Z = cu
		goto ab
	}
	iX = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = iY
	Fn9115(m, b+3136, b+1840)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = cv
	Fn10116(m, b+1824)
	a = m.M
	nq = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	a7 = base.I32_trunc_sat_f64_u(nq)
	aA = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	cx = aA & 4294967295
	if cx != 0 {
		goto ac
	}
	if a7 != 0 {
		goto ac
	}
	Z = aA
ab:
	if l != 72 {
		cy = Z
		goto aa
	}
	a8 = base.I32_trunc_sat_f64_u(aN)
	ah = d + a8
	fD = *(*int32)(unsafe.Add(a, uint32(ah)))
	if fD == 0 {
		goto w
	}
	fE = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if fE == 0 {
		goto w
	}
	fF = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	x = *(*int64)(unsafe.Add(a, uint32(d+fF)))
	if x == 0 {
		goto w
	}
	if 18444492273895866367 < uint64(x) {
		goto a0
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = x
x:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = aB
	ja = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = ja
	if base.I32_wrap_i64(aB) != 0 {
		cG = aB
		goto a1
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2736)) = base.F64_convert_i32_u(a8)
	cE = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = cE
	jb = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = jb
	Fn9424(m, b+3136, b+1808, 0)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = cF
	jc = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = jc
	cG = cF
a1:
	nu = *(*float64)(unsafe.Add(a, uint32(b)+3504))
	cH = cG
	ey = nu
	cI = Z
a2:
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = cH
	*(*float64)(unsafe.Add(a, uint32(b)+3280)) = ey
	if l != 72 {
		goto a3
	}
	ba = base.I32_trunc_sat_f64_u(aN)
	ai = d + ba
	fL = *(*int32)(unsafe.Add(a, uint32(ai)))
	if uint32(fL) < 2 {
		goto y
	}
	fM = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if uint32(fM) <= 1 {
		goto y
	}
	fN = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	y = *(*int64)(unsafe.Add(a, uint32(d+fN)+8))
	if y == 0 {
		goto y
	}
	if 18444492273895866367 < uint64(y) {
		goto a4
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = y
z:
	cO = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = cO
	jl = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = jl
	if base.I32_wrap_i64(cO) != 0 {
		goto a5
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = base.F64_convert_i32_u(ba)
	cP = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = cP
	jm = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = jm
	Fn9424(m, b+3136, b+1632, 1)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	jn = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = jo
a5:
	jp = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = jq
ad:
	jr = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	nv = *(*float64)(unsafe.Add(a, uint32(b)+3504))
	bc = 0
	cQ = jr
	ez = nv
	cR = cI
a6:
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = cQ
	*(*float64)(unsafe.Add(a, uint32(b)+3264)) = ez
	if cR != 0 {
		goto a7
	}
	if bc == 0 {
		goto a8
	}
a7:
	Fn10117(m)
	a = m.M
	js = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = jt
	Fn9116(m, b+3136, b+1616)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
a8:
	ju = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = jv
	Fn8778(m, b+2640, b+1600)
	a = m.M
	cS = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	if 1 < uint64(cS+-1) {
		goto a9
	}
	eA = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	eB = float64(0)
	if base.F64_gt(eA, eB)|base.F64_lt(eA, eB) == 1 {
		goto ae
	}
af:
	jE = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = jH
	Fn8757(m, b+3136, b+1488, b+1472)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	jI = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = jJ
ba:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = aC
	jK = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = jK
	if 1 < uint64(aC+-1) {
		goto bb
	}
	eC = *(*float64)(unsafe.Add(a, uint32(b)+3504))
	eD = float64(0)
	if base.F64_gt(eC, eD)|base.F64_lt(eC, eD) != 1 {
		goto A
	}
bc:
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	if c6 == 0 {
		goto bd
	}
	if c6 != 7 {
		goto b
	}
	nw = *(*float64)(unsafe.Add(a, uint32(b)+3248))
	if base.I32_trunc_sat_f64_u(nw) != 0 {
		goto b
	}
bd:
	Fn10017(m, 42, 97192)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
as:
	hG = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = hH
	Fn9207(m, b+3136, b+2304)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	hI = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = hJ
	na = *(*float64)(unsafe.Add(a, uint32(b)+3584))
	ae = d + base.I32_trunc_sat_f64_u(na)
	e5 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if uint32(e5) < 3 {
		goto B
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if uint32(e6) <= 2 {
		goto B
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	u = *(*int64)(unsafe.Add(a, uint32(d+e7)+16))
	if u == 0 {
		goto B
	}
	if 18444492273895866367 < uint64(u) {
		goto be
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = u
C:
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	if 1 < uint64(b7+-1) {
		goto bf
	}
	et = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	eu = float64(0)
	if base.F64_gt(et, eu)|base.F64_lt(et, eu) != 1 {
		Q = h
		goto f
	}
	goto c
at:
	if t&4398046511104 != 0 {
		aT = b + 3136
		*(*int64)(unsafe.Add(a, uint32(aT)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aT))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto e
B:
	b6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = b6
	goto C
be:
	if u&4398046511104 != 0 {
		aU = b + 3104
		*(*int64)(unsafe.Add(a, uint32(aU)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aU))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto C
bf:
	if b7 == 0 {
		Q = h
		goto f
	}
	hK = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = hL
	e8 = Fn10003(m, b+2288)
	a = m.M
	if e8 == 0 {
		Q = h
		goto f
	}
	goto c
t:
	cr = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = cr
	goto u
s:
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	if hZ != 0 {
		goto bg
	}
	ne = *(*float64)(unsafe.Add(a, uint32(b)+3584))
	if base.I32_trunc_sat_f64_u(ne) == 0 {
		goto bh
	}
bg:
	Fn10117(m)
	a = m.M
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = h1
	Fn9116(m, b+3136, b+2176)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
bh:
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = ac
	h2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = h5
	Fn10157(m, b+3136, b+2160, 268120, 4263072)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = cf
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = h8
	nf = *(*float64)(unsafe.Add(a, uint32(b)+3584))
	a0 = 4
	Fn9120(m, b+3136, a0)
	a = m.M
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = ia
	ng = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	j = d + base.I32_trunc_sat_f64_u(ng)
	nh = *(*float64)(unsafe.Add(a, uint32(b)+3616))
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = nh
	ib = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(ib)
	fl = 6
	*(*uint8)(unsafe.Add(a, uint32(j)+17)) = uint8(fl)
	*(*uint8)(unsafe.Add(a, uint32(j)+18)) = uint8(cf)
	ic = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*uint8)(unsafe.Add(a, uint32(j)+19)) = uint8(ic)
	*(*float64)(unsafe.Add(a, uint32(j)+32)) = ac
	*(*float64)(unsafe.Add(a, uint32(j)+40)) = nf
	ni = *(*float64)(unsafe.Add(a, uint32(b)+3568))
	*(*float64)(unsafe.Add(a, uint32(j)+48)) = ni
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(a0)
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[669])))
	if a1 != 0 {
		goto bi
	}
	fm = Fn10115(m, 471776)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = base.F64_convert_i32_u(fm)
	cg = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = cg
	id = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = ig
	Fn9394(m, b+3136, b+2144, 2289480, b+2128)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
bj:
	ih = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = ik
	Fn10157(m, b+3600, b+2112, 217536, 4263144)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = ci
	fp = *(*int32)(unsafe.Add(a, uint32(k)))
	a2 = d + fp
	nj = *(*float64)(unsafe.Add(a, uint32(a2)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3568)) = nj
	cj = int64(*(*uint8)(unsafe.Add(a, uint32(a2)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = ci
	il = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = il
	im = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = in
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = cj
	io = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = ip
	Fn9876(m, b+3136, b+2096, b+2080, b+2064, b+2048)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	ck = 4680779878872645632
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = ck
	cl = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = cl
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = K
	cm = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = K
	Fn8872(m, b+3136, b+2032, b+2016, b+2000)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	iq = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = ir
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3584)) = ac
	is = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = is
	it = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = iv
	Fn10157(m, b+3136, b+1984, 268120, 4263216)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = cn
	ex = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	*(*float64)(unsafe.Add(a, uint32(b)+3568)) = ex
	iw = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = ix
	nk = *(*float64)(unsafe.Add(a, uint32(b)+3632))
	iy = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	ft = *(*int32)(unsafe.Add(a, _consts[46]))
	fu = Fn10113(m, ft+3911, H)
	a = m.M
	a3 = 7
	Fn9120(m, b+3136, a3)
	a = m.M
	iz = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = iA
	nl = *(*float64)(unsafe.Add(a, uint32(b)+3504))
	e = d + base.I32_trunc_sat_f64_u(nl)
	nm = *(*float64)(unsafe.Add(a, uint32(b)+3616))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = nm
	iB = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(iB)
	nn = *(*float64)(unsafe.Add(a, uint32(b)+3600))
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = nn
	iC = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = ac
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(iC)
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = ex
	a4 = 6
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(a4)
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(cn)
	no = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = no
	iD = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*uint8)(unsafe.Add(a, uint32(e)+21)) = uint8(iy)
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(iD)
	*(*uint8)(unsafe.Add(a, uint32(e)+22)) = uint8(a4)
	*(*float64)(unsafe.Add(a, uint32(e)+64)) = nk
	*(*float64)(unsafe.Add(a, uint32(e)+72)) = base.F64_convert_i32_u(fu)
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(a3)
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[670])))
	if a5 != 0 {
		goto bk
	}
	fv = Fn10115(m, 471904)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = base.F64_convert_i32_u(fv)
	co = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = co
	iE = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = iG
	Fn9394(m, b+3136, b+1968, 2289552, b+1952)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
bl:
	iH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = iK
	Fn10157(m, b+3136, b+1936, 217536, 4264512)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = aw
	fy = *(*int32)(unsafe.Add(a, uint32(k)))
	a6 = d + fy
	np = *(*float64)(unsafe.Add(a, uint32(a6)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+3568)) = np
	cp = int64(*(*uint8)(unsafe.Add(a, uint32(a6)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = ax
	iL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = iN
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = cp
	iO = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = iP
	Fn9876(m, b+3136, b+1920, b+1904, b+1888, b+1872)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	fA = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if fA == 0 {
		goto bm
	}
	iQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iR
bn:
	m.G0 = b + 5712
	return
aX:
	hT = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = hU
	Fn9207(m, b+3136, b+2208)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	hV = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = hW
	nd = *(*float64)(unsafe.Add(a, uint32(b)+3584))
	ag = d + base.I32_trunc_sat_f64_u(nd)
	ff = *(*int32)(unsafe.Add(a, uint32(ag)))
	if uint32(ff) < 3 {
		goto D
	}
	fg = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if uint32(fg) <= 2 {
		goto D
	}
	fh = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	w = *(*int64)(unsafe.Add(a, uint32(d+fh)+16))
	if w == 0 {
		goto D
	}
	if 18444492273895866367 < uint64(w) {
		goto bo
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = w
E:
	ce = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	if 1 < uint64(ce+-1) {
		goto bp
	}
	ev = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	ew = float64(0)
	if base.F64_gt(ev, ew)|base.F64_lt(ev, ew) != 1 {
		P = i
		L = b + 3424
		goto v
	}
	goto s
aY:
	if v&4398046511104 != 0 {
		aX = b + 3136
		*(*int64)(unsafe.Add(a, uint32(aX)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aX))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(v)), float64(2.251799813685248e+15))
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = int64(uint64(v)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	goto u
D:
	cd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = cd
	goto E
bo:
	if w&4398046511104 != 0 {
		aY = b + 2752
		*(*int64)(unsafe.Add(a, uint32(aY)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aY))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(w)), float64(2.251799813685248e+15))
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = int64(uint64(w)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = base.F64_convert_i32_u(base.I32_wrap_i64(w))
	goto E
bp:
	aZ = b + 3424
	if ce == 0 {
		P = i
		L = aZ
		goto v
	}
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = hY
	fi = Fn10003(m, b+2192)
	a = m.M
	if fi == 0 {
		P = i
		L = aZ
		goto v
	}
	goto s
bi:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(a1)
	goto bj
bk:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(a5)
	goto bl
bm:
	cq = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cq
	*(*int64)(unsafe.Add(a, uint32(l0))) = cq
	goto bn
w:
	cD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = cD
	goto x
ac:
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = i5
	Fn9207(m, b+3136, b+1792)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = i6
	ns = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	*(*float64)(unsafe.Add(a, uint32(b)+3280)) = ns
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = i8
	Fn9207(m, b+3136, b+1776)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	nt = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	bc = base.B2i32(cx == 0) | base.B2i32(a7 != 0)
	cQ = i9
	ez = nt
	cR = aA
	goto a6
aa:
	if l&-129 != 67 {
		goto bq
	}
	cz = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = cz
	cA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = cA
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = i0
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = cA
	Fn9060(m, b+3136, b+1728, b+1712)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
br:
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	nr = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	cH = i3
	ey = nr
	cI = cy
	goto a2
a0:
	if x&4398046511104 != 0 {
		a9 = b + 3136
		*(*int64)(unsafe.Add(a, uint32(a9)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a9))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(x)), float64(2.251799813685248e+15))
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = int64(uint64(x)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = base.F64_convert_i32_u(base.I32_wrap_i64(x))
	goto x
bq:
	cB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = cB
	cC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = cC
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = i2
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = cC
	Fn9878(m, b+3136, b+1760, b+1744)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	goto br
y:
	cN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = cN
	goto z
a3:
	if l&-129 != 67 {
		goto bs
	}
	cJ = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = cJ
	cK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = cK
	jd = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = je
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = cK
	Fn9060(m, b+3136, b+1664, b+1648)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	jf = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = jg
	goto ad
a4:
	if y&4398046511104 != 0 {
		bb = b + 3136
		*(*int64)(unsafe.Add(a, uint32(bb)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bb))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(y)), float64(2.251799813685248e+15))
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = int64(uint64(y)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = base.F64_convert_i32_u(base.I32_wrap_i64(y))
	goto z
bs:
	cL = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = cL
	cM = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = cM
	jh = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ji
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = cM
	Fn9878(m, b+3136, b+1696, b+1680)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	jj = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = jk
	goto ad
ae:
	cT = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = cU
	cV = 4659079367631044608
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = cV
	cW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = cW
	Fn9303(m, b+3136, b+1568, b+1552, -1892672149)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = cX
	jy = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = jB
	Fn9870(m, b+3136, b+1536, b+1520, b+1504)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	jC = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = jD
	goto ba
a9:
	if cS == 0 {
		goto af
	}
	jw = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = jx
	fS = Fn10003(m, b+1584)
	a = m.M
	if fS == 0 {
		goto af
	}
	goto ae
b:
	bf = 0
	bg = Fn10106(m, bf, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+bg))) = bf
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = j8
	Fn10157(m, b+3136, b+1264, 261248, 4263000)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	eG = base.F64_convert_i32_u(bg)
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = eG
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = c8
	c9 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = c7
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = j9
	Fn9212(m, b+3136, b+1248, b+1232)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = eG
	da = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = da
	ka = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = kc
	Fn9899(m, b+3136, b+1216, b+1200)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	i = P
	goto aW
A:
	bd = 0
	be = Fn10106(m, bd, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+be))) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = base.F64_convert_i32_u(be)
	jN = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = jO
	Fn8778(m, b+2608, b+1440)
	a = m.M
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	if 1 < uint64(cZ+-1) {
		goto bt
	}
	eE = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	eF = float64(0)
	if base.F64_gt(eE, eF)|base.F64_lt(eE, eF) == 1 {
		goto ag
	}
ah:
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = j4
	Fn8759(m, b+3136, b+1312, b+1296, b+1280)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = j6
	goto b
bb:
	if aC == 0 {
		goto A
	}
	jL = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = jM
	fW = Fn10003(m, b+1456)
	a = m.M
	if fW != 0 {
		goto bc
	}
	goto A
ag:
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = c1
	c2 = 4659096959817089024
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = c2
	c3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = c3
	Fn9303(m, b+3136, b+1408, b+1392, 1512546099)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = c4
	jR = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = jW
	Fn9876(m, b+3136, b+1376, b+1360, b+1344, b+1328)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	jX = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = jY
	goto b
bt:
	if cZ == 0 {
		goto ah
	}
	jP = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = jQ
	fX = Fn10003(m, b+1424)
	a = m.M
	if fX == 0 {
		goto ah
	}
	goto ag
g:
	dn = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = dn
	goto h
Q:
	kn = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ko
	Fn9207(m, b+3136, b+1120)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	kp = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = kp
	nz = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = nz
	kq = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = kr
	Fn9207(m, b+3136, b+1104)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	ks = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	nA = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	bm = base.B2i32(dh == 0) | base.B2i32(bh != 0)
	dz = ks
	eI = nA
	dA = aF
	goto aB
O:
	if n&-129 != 67 {
		goto bu
	}
	dj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = dj
	dk = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = dk
	ki = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = kj
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dk
	Fn9060(m, b+3136, b+1056, b+1040)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
bv:
	km = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	ny = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	dq = km
	eH = ny
	dr = di
	goto ax
av:
	if z&4398046511104 != 0 {
		bj = b + 3136
		*(*int64)(unsafe.Add(a, uint32(bj)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bj))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(z)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = int64(uint64(z)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = base.F64_convert_i32_u(base.I32_wrap_i64(z))
	goto h
bu:
	dl = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = dl
	dm = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = dm
	kk = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = kl
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dm
	Fn9878(m, b+3136, b+1088, b+1072)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	goto bv
i:
	dw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = dw
	goto j
ay:
	if n&-129 != 67 {
		goto bw
	}
	ds = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = ds
	dt = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = dt
	kw = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = kx
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dt
	Fn9060(m, b+3136, b+992, b+976)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	ky = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = kz
	goto R
az:
	if A&4398046511104 != 0 {
		bl = b + 3136
		*(*int64)(unsafe.Add(a, uint32(bl)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bl))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(A)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = int64(uint64(A)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = base.F64_convert_i32_u(base.I32_wrap_i64(A))
	goto j
bw:
	du = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = du
	dv = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = dv
	kA = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = kB
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dv
	Fn9878(m, b+3136, b+1024, b+1008)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	kC = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = kD
	goto R
l:
	dX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = dX
	goto m
k:
	kX = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	if kX != 0 {
		goto bx
	}
	nF = *(*float64)(unsafe.Add(a, uint32(b)+3456))
	if base.I32_trunc_sat_f64_u(nF) == 0 {
		goto by
	}
bx:
	Fn10117(m)
	a = m.M
	kY = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = kZ
	Fn9116(m, b+3136, b+848)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
by:
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = k1
	Fn10157(m, b+3136, b+832, 471728, 4262856)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = aI
	dG = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = dG
	dH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = dG
	dI = aI & 4294967295
	if dI == 72 {
		goto bz
	}
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = k3
	Fn9115(m, b+3136, b+816)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dJ
	Fn10116(m, b+800)
	a = m.M
bz:
	nG = *(*float64)(unsafe.Add(a, uint32(b)+3472))
	br = base.I32_trunc_sat_f64_u(nG)
	an = d + br
	g = 0
ai:
	if dI != 72 {
		goto bA
	}
	bs = *(*int32)(unsafe.Add(a, uint32(an)))
	if bs <= g {
		goto F
	}
	if uint32(bs) <= uint32(g) {
		goto G
	}
	gz = *(*int32)(unsafe.Add(a, uint32(an)+8))
	if uint32(gz) <= uint32(g) {
		goto G
	}
	gA = *(*int32)(unsafe.Add(a, uint32(an)+4))
	D = *(*int64)(unsafe.Add(a, uint32(d+gA+g<<3)))
	if D == 0 {
		goto G
	}
	if 18444492273895866367 < uint64(D) {
		goto bB
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = D
H:
	dO = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = dO
	le = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = le
	if base.I32_wrap_i64(dO) != 0 {
		goto bC
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = base.F64_convert_i32_u(br)
	dP = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dP
	lf = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = lf
	Fn9424(m, b+3136, b+736, g)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	lg = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = lh
bC:
	N = g + 1
I:
	li = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = lk
	ll = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ll
	Fn8778(m, b+2800, b+720)
	a = m.M
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	if 1 < uint64(dQ+-1) {
		goto bD
	}
	eN = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	eO = float64(0)
	if base.F64_gt(eN, eO)|base.F64_lt(eN, eO) == 1 {
		goto aj
	}
ak:
	lF = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = lG
	gR = 3
	bA = int32(*(*uint8)(unsafe.Add(a, _consts[664])))
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(bA<<1)+uint32(_consts[665]))))
	aq = bA * 12
	T = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[666])))
	gS = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[667])))
	if uint32(gS) <= uint32(T) {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[666]))) = T + bB
	gT = *(*int32)(unsafe.Add(a, _consts[668]))
	gU = 72
	*(*uint8)(unsafe.Add(a, uint32(gT+int32(uint32(T)>>4)))) = uint8(gU)
	p = T
bF:
	bC = 0
	gW = *(*int32)(unsafe.Add(a, _consts[35]))
	U = gW + p
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = bC
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = gR
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = p + 16
	*(*int32)(unsafe.Add(a, uint32(U))) = bC
	lH = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = lH
	lI = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = lI
	Fn10109(m, p, 0, b+560)
	a = m.M
	bD = d + p
	bE = 2
	*(*int32)(unsafe.Add(a, uint32(bD))) = bE
	*(*int64)(unsafe.Add(a, uint32(bD)+24)) = -2190227162529792
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = lK
	Fn10109(m, p, bE, b+544)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = base.F64_convert_i32_u(p)
	dW = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dW
	lL = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = lO
	lP = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = lP
	Fn8759(m, b+3136, b+528, b+512, b+496)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = lQ
	lR = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = lR
	g = N
	goto ai
aF:
	kR = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = kS
	Fn9207(m, b+3136, b+880)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	kT = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = kU
	nE = *(*float64)(unsafe.Add(a, uint32(b)+3456))
	am = d + base.I32_trunc_sat_f64_u(nE)
	gs = *(*int32)(unsafe.Add(a, uint32(am)))
	if uint32(gs) < 3 {
		goto J
	}
	gt = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if uint32(gt) <= 2 {
		goto J
	}
	gu = *(*int32)(unsafe.Add(a, uint32(am)+4))
	C = *(*int64)(unsafe.Add(a, uint32(d+gu)+16))
	if C == 0 {
		goto J
	}
	if 18444492273895866367 < uint64(C) {
		goto bG
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = C
K:
	dF = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	if 1 < uint64(dF+-1) {
		goto bH
	}
	eJ = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	eK = float64(0)
	if base.F64_gt(eJ, eK)|base.F64_lt(eJ, eK) != 1 {
		O = f
		goto n
	}
	goto k
aG:
	if B&4398046511104 != 0 {
		bp = b + 3136
		*(*int64)(unsafe.Add(a, uint32(bp)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bp))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(B)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = int64(uint64(B)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = base.F64_convert_i32_u(base.I32_wrap_i64(B))
	goto m
J:
	dE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = dE
	goto K
bG:
	if C&4398046511104 != 0 {
		bq = b + 2976
		*(*int64)(unsafe.Add(a, uint32(bq)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bq))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(C)), float64(2.251799813685248e+15))
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = int64(uint64(C)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = base.F64_convert_i32_u(base.I32_wrap_i64(C))
	goto K
bH:
	if dF == 0 {
		O = f
		goto n
	}
	kV = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = kW
	gv = Fn10003(m, b+864)
	a = m.M
	if gv == 0 {
		O = f
		goto n
	}
	goto k
G:
	dN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = dN
	goto H
F:
	la = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	if la != 0 {
		goto bI
	}
	nI = *(*float64)(unsafe.Add(a, uint32(b)+3456))
	if base.I32_trunc_sat_f64_u(nI) == 0 {
		goto bJ
	}
bI:
	Fn10117(m)
	a = m.M
	lb = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = lc
	Fn9116(m, b+3136, b+752)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
bJ:
	ld = int64(*(*uint32)(unsafe.Add(a, uint32(b)+3608)))
	b5 = ld
	h = Q
	goto ar
bA:
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = k4
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = k5
	Fn9207(m, b+3136, b+784)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = k6
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = k7
	nH = *(*float64)(unsafe.Add(a, uint32(b)+3456))
	ao = d + base.I32_trunc_sat_f64_u(nH)
	gC = *(*int32)(unsafe.Add(a, uint32(ao)))
	if uint32(gC) < 3 {
		goto L
	}
	gD = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if uint32(gD) <= 2 {
		goto L
	}
	gE = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	E = *(*int64)(unsafe.Add(a, uint32(d+gE)+16))
	if E == 0 {
		goto L
	}
	if 18444492273895866367 < uint64(E) {
		goto bK
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = E
M:
	dM = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	if 1 < uint64(dM+-1) {
		goto bL
	}
	eL = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	eM = float64(0)
	if base.F64_gt(eL, eM)|base.F64_lt(eL, eM) != 1 {
		N = g
		goto I
	}
	goto F
bB:
	if D&4398046511104 != 0 {
		bt = b + 3136
		*(*int64)(unsafe.Add(a, uint32(bt)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bt))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(D)), float64(2.251799813685248e+15))
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = int64(uint64(D)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = base.F64_convert_i32_u(base.I32_wrap_i64(D))
	goto H
L:
	dL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = dL
	goto M
bK:
	if E&4398046511104 != 0 {
		bu = b + 2816
		*(*int64)(unsafe.Add(a, uint32(bu)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bu))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(E)), float64(2.251799813685248e+15))
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = int64(uint64(E)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = base.F64_convert_i32_u(base.I32_wrap_i64(E))
	goto M
bL:
	if dM == 0 {
		N = g
		goto I
	}
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = k8
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = k9
	gF = Fn10003(m, b+768)
	a = m.M
	if gF == 0 {
		N = g
		goto I
	}
	goto F
aj:
	dR = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = dS
	dT = 4659096959817089024
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = dT
	dU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dU
	Fn9303(m, b+3136, b+688, b+672, 1512546099)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	lo = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = lo
	lp = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = lp
	lq = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = lq
	lr = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = lr
	gK = 3
	bv = int32(*(*uint8)(unsafe.Add(a, _consts[664])))
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(bv<<1)+uint32(_consts[665]))))
	ap = bv * 12
	R = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[666])))
	gL = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[667])))
	if uint32(gL) <= uint32(R) {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[666]))) = R + bw
	gM = *(*int32)(unsafe.Add(a, _consts[668]))
	gN = 72
	*(*uint8)(unsafe.Add(a, uint32(gM+int32(uint32(R)>>4)))) = uint8(gN)
	o = R
bN:
	bx = 0
	gP = *(*int32)(unsafe.Add(a, _consts[35]))
	S = gP + o
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = bx
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = gK
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = o + 16
	*(*int32)(unsafe.Add(a, uint32(S))) = bx
	ls = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = lt
	Fn10109(m, o, 0, b+656)
	a = m.M
	by = d + o
	bz = 2
	*(*int32)(unsafe.Add(a, uint32(by))) = bz
	*(*int64)(unsafe.Add(a, uint32(by)+24)) = -2190227162529792
	lu = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = lu
	lv = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = lv
	Fn10109(m, o, bz, b+640)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3344)) = base.F64_convert_i32_u(o)
	dV = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dV
	lw = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = lw
	lx = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ly
	lz = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = lz
	lA = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = lA
	lB = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = lB
	lC = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = lC
	Fn9876(m, b+3136, b+624, b+608, b+592, b+576)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	lD = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = lE
	g = N
	goto ai
bD:
	if dQ == 0 {
		goto ak
	}
	lm = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = lm
	ln = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ln
	gI = Fn10003(m, b+704)
	a = m.M
	if gI == 0 {
		goto ak
	}
	goto aj
bM:
	gO = Fn10019(m, bw, 72)
	a = m.M
	o = gO
	goto bN
bE:
	gV = Fn10019(m, bB, 72)
	a = m.M
	p = gV
	goto bF
o:
	d9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = d9
	goto p
V:
	ma = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ma
	mb = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = mb
	Fn9207(m, b+3392, b+416)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	mc = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = mc
	md = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = md
	me = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = me
	mf = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = mf
	Fn9207(m, b+3136, b+400)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	mg = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = mg
	mh = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = mh
	bK = base.B2i32(d4 == 0) | base.B2i32(bF != 0)
	el = aK
	goto aN
T:
	if q&-129 != 67 {
		goto bO
	}
	d5 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = d5
	lX = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = lX
	lY = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = lY
	d6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d5
	Fn9060(m, b+3376, b+352, b+336)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	aM = aL
	goto W
aI:
	if F&4398046511104 != 0 {
		bH = b + 3136
		*(*int64)(unsafe.Add(a, uint32(bH)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bH))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(F)), float64(2.251799813685248e+15))
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = int64(uint64(F)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = base.F64_convert_i32_u(base.I32_wrap_i64(F))
	goto p
bO:
	d7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = d7
	d8 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = d8
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = lZ
	l7 = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = l7
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d8
	Fn9878(m, b+3136, b+384, b+368)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	l8 = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = l8
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = l9
	aM = aL
	goto W
q:
	ei = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = ei
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = ei
	goto r
aK:
	if q&-129 != 67 {
		goto bP
	}
	ee = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = ee
	ef = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = ef
	mm = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = mm
	mn = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = mn
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ef
	Fn9060(m, b+3136, b+288, b+272)
	a = m.M
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	mo = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = mo
	mp = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = mp
	goto X
aL:
	if G&4398046511104 != 0 {
		bJ = b + 3136
		*(*int64)(unsafe.Add(a, uint32(bJ)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bJ))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(G)), float64(2.251799813685248e+15))
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = int64(uint64(G)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = base.F64_convert_i32_u(base.I32_wrap_i64(G))
	goto r
bP:
	eg = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = eg
	eh = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = eh
	mq = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = mq
	mr = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = mr
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eh
	Fn9878(m, b+3136, b+320, b+304)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	ms = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = ms
	mt = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = mt
	goto X
Y:
	en = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = eo
	ep = 4659096959817089024
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = ep
	eq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = en
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eq
	Fn9303(m, b+3328, b+192, b+176, 1512546099)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	hh = 3
	bL = int32(*(*uint8)(unsafe.Add(a, _consts[664])))
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(bL<<1)+uint32(_consts[665]))))
	at = bL * 12
	V = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[666])))
	hi = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[667])))
	if uint32(hi) <= uint32(V) {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[666]))) = V + bM
	hj = *(*int32)(unsafe.Add(a, _consts[668]))
	hk = 72
	*(*uint8)(unsafe.Add(a, uint32(hj+int32(uint32(V)>>4)))) = uint8(hk)
	r = V
bR:
	bN = 0
	hm = *(*int32)(unsafe.Add(a, _consts[35]))
	W = hm + r
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = bN
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = hh
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = r + 16
	*(*int32)(unsafe.Add(a, uint32(W))) = bN
	mG = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = mG
	mH = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = mH
	Fn10109(m, r, 0, b+160)
	a = m.M
	mI = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = mI
	mJ = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = mJ
	Fn10109(m, r, 1, b+144)
	a = m.M
	bO = d + r
	*(*int32)(unsafe.Add(a, uint32(bO))) = 3
	*(*int64)(unsafe.Add(a, uint32(bO)+32)) = -2190227162529792
	*(*float64)(unsafe.Add(a, uint32(b)+3312)) = base.F64_convert_i32_u(r)
	er = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = er
	mK = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = mK
	mL = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = mM
	mN = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = mN
	mO = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = mO
	mP = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = mP
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = mQ
	Fn9876(m, b+3136, b+128, b+112, b+96, b+80)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	mR = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = mR
	mS = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = mS
	f = O
	goto S
aQ:
	if em == 0 {
		goto Z
	}
	mE = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = mE
	mF = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = mF
	hf = Fn10003(m, b+208)
	a = m.M
	if hf == 0 {
		goto Z
	}
	goto Y
bQ:
	hl = Fn10019(m, bM, 72)
	a = m.M
	r = hl
	goto bR
aR:
	hs = Fn10019(m, bQ, 72)
	a = m.M
	s = hs
	goto aS
}
func Fn6214(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var hS, b, hT, hU, hV, hW, b3, d, b4, hX, hY, am, b5, a5, an, f int32
	var b6, hZ, h0, h1, a6, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, b7 int32
	var a7, i, b8, ic, id, ie, a8, ig, ih, ii, b9, ij, ik, ca, il, im int32
	var in, io, ip, iq, cb, cc, cd, ir, ce, ao, cf, is, cg, ag, a9, it int32
	var iu, iv, k, iw, ch, ci, ba, ix, iy, iz, iA, iB, iC, iD, iE, cj int32
	var bb, iF, iG, iH, iI, iJ, iK, ck, iL, iM, iN, cl, bc, iO, iP, iQ int32
	var iR, iS, cm, bd, iT, iU, iV, iW, ap, aq, cn, iX, co, cp, cq, T int32
	var iY, ar, be, cr, bf, iZ, cs, l, i0, i1, i2, i3, i4, n, i5, ct int32
	var cu, bg, i6, i7, i8, i9, ja, jb, jc, jd, cv, bh, je, jf, jg, jh int32
	var ji, jj, cw, jk, jl, jm, jn, jo, jp, jq, jr, js, jt, ju, jv, jw int32
	var jx, as, at, cx, jy, cy, cz, jz, jA, jB, au, av, cA, jC, jD, jE int32
	var jF, aw, ax, cB, jG, cC, jH, jI, jJ, jK, jL, jM, jN, jO, jP, jQ int32
	var jR, jS, ay, az, cD, jT, jU, jV, ah, ai, jW, jX, cE, cF, o, jY int32
	var jZ, j0, p, j1, j2, j3, j4, j5, j6, j7, j8, j9, cG, cH, bi, aA int32
	var ka, kb, kc, kd, U, cI, ke, aB, cJ, cK, q, kf, kg, kh, ki, kj int32
	var cL, cM, bj, aC, kk, kl, km, kn, V, cN, ko, aD, cO, cP, r, kp int32
	var kq, kr, ks, kt, cQ, s, cR, bk, ku, kv, kw, kx, ky, kz, kA, cS int32
	var aE, aF, cT, kB, kC, cU, t, cV, bl, kD, kE, kF, kG, kH, kI, kJ int32
	var kK, kL, kM, cW, bm, g, cX, kN, kO, kP, bn, kQ, kR, kS, cY, kT int32
	var kU, kV, aj, W, kW, kX, kY, kZ, cZ, c0, bo, aG, k0, k1, k2, k3 int32
	var X, c1, k4, aH, bp, c2, aI, aJ, k5, k6, k7, c3, c4, bq, aK, k8 int32
	var k9, la, lb, Y, c5, lc, aL, c6, ld, le, j, u, lf, c7, c8, br int32
	var lg, lh, li, lj, lk, ll, lm, ln, c9, bs, lo, lp, lq, lr, ls, lt int32
	var da, lu, lv, lw, lx, ly, lz, lA, lB, db, dc, bt, aM, lC, lD, lE int32
	var lF, Z, dd, lG, aN, lH, de, df, bu, lI, lJ, lK, lL, lM, lN, dg int32
	var dh, bv, aO, lO, lP, lQ, lR, aa, di, lS, aP, lT, dj, dk, bw, lU int32
	var lV, lW, lX, lY, lZ, l7, dl, bx, h, dm, l8, l9, ma, by, mb, mc int32
	var md, dn, me, mf, mg, ak, ab, mh, mi, mj, mk, ml, do, dp, bz, aQ int32
	var mm, mn, mo, mp, ac, dq, mq, aR, dr, mr, ms, ds, dt, bA, aS, mt int32
	var mu, mv, mw, ad, du, mx, aT, bB, dv, aU, aV, dw, my, mz, mA, mB int32
	var mC, mD, mE, dx, aW, aX, dy, mF, mG, mH, mI, mJ, mK, mL, mM int32
	var c, mN, mO, dz, dA, mP, dB, mQ, mR, mS, mT, v, mU, mV, mW, mX int64
	var w, dC, dD, mY, mZ, m0, m1, m2, m3, m4, m5, m6, m7, m8, m9, na int64
	var nb, nc, dE, dF, nd, ne, dG, dH, x, nf, ng, nh, ni, y, dI, dJ int64
	var nj, nk, nl, nm, nn, no, np, dK, dL, dM, dN, nq, nr, ns, nt, nu int64
	var nv, nw, nx, ny, nz, nA, nB, dO, nC, nD, nE, nF, z, dP, dQ, nG int64
	var dR, nH, nI, nJ, nK, bC, dS, dT, nL, nM, nN, nO, bD, dU, aY, A int64
	var bE, dV, dW, nP, nQ, nR, nS, dX, dY, nT, nU, nV, nW, nX, nY, dZ int64
	var d0, nZ, n0, n1, n2, d1, d2, n3, d3, n4, n5, n6, n7, n8, bF, d4 int64
	var d5, B, d6, d7, n9, oa, ob, oc, d8, d9, od, oe, of, og, ea, eb int64
	var oh, ec, oi, oj, ok, ol, om, on, oo, ed, ae, op, oq, or, os, ot int64
	var ou, ov, ow, ee, ef, ox, oy, oz, oA, oB, oC, eg, eh, ei, ej, oD int64
	var oE, ek, el, oF, oG, oH, oI, oJ, oK, oL, oM, oN, oO, oP, oQ, oR int64
	var oS, oT, oU, oV, oW, oX, oY, em, en, eo, ep, oZ, o0, eq, er, o1 int64
	var o2, o3, o4, o5, o6, o7, o8, es, o9, pa, pb, pc, pd, aZ, bG, C int64
	var pe, pf, pg, ph, pi, pj, et, eu, pk, ev, pl, pm, pn, po, pp, ew int64
	var bH, bI, ex, pq, pr, ey, ez, bJ, eA, a0, D, bK, eB, eC, ps, pt int64
	var pu, pv, eD, eE, pw, px, py, pz, pA, pB, eF, eG, pC, pD, pE, pF int64
	var eH, eI, pG, eJ, pH, pI, pJ, pK, pL, bL, eK, eL, E, eM, eN, pM int64
	var pN, pO, pP, eO, eP, pQ, pR, pS, pT, eQ, eR, pU, eS, pV, pW, pX int64
	var pY, pZ, p0, p1, eT, p2, p3, p4, p5, p6, p7, p8, p9, qa, qb, eU int64
	var eV, qc, qd, qe, qf, eW, eX, eY, eZ, qg, qh, e0, e1, qi, qj, qk int64
	var ql, e2, e3, qm, qn, qo, qp, qq, qr, qs, qt, qu, qv, e4, e5, e6 int64
	var e7, qw, qx, e8, e9, qy, qz, qA, qB, qC, qD, qE, qF, fa, qG, qH int64
	var qI, qJ, qK, qL, qM, fb, fc, qN, qO, fd, fe, qP, qQ, qR, qS, qT int64
	var qU, qV, qW, ff, qX, qY, qZ, q0, q1, fg, fh, bM, bN, q2, q3, q4 int64
	var q5, q6, q7, q8, q9, fi, ra, rb, rc, rd, re, rf, rg, rh, ri, rj int64
	var rk, rl, rm, fj, fk, rn, ro, rp, rq, fl, fm, fn, fo, rr, rs, fp int64
	var fq, rt, ru, rv, rw, fr, fs, rx, ry, rz, rA, rB, rC, rD, rE, rF int64
	var rG, ft, fu, fv, fw, rH, rI, fx, fy, rJ, rK, rL, rM, rN, rO, rP int64
	var rQ, fz, rR, rS, rT, rU, rV, fA, fB, rW, fC, rX, rY, rZ, bO, bP int64
	var fD, r0, r1, fE, fF, r2, r3, r4, r5, r6, r7, r8, r9, fG, fH, sa int64
	var sb, sc, sd, se, sf, sg, sh, si, sj, sk, sl, sm, sn, fI, fJ, fK int64
	var fL, so, sp, F, sq, sr, ss, st, su, sv, G, sw, sx, sy, sz, sA int64
	var sB, fM, fN, sC, fO, sD, sE, sF, sG, sH, sI, sJ, H, sK, sL, sM int64
	var sN, sO, sP, sQ, sR, sS, sT, sU, sV, sW, sX, sY, sZ, s0, s1, fP int64
	var fQ, s2, fR, s3, s4, s5, s6, s7, s8, s9, bQ, ta, tb, tc, td, te int64
	var tf, tg, fS, fT, th, fU, ti, tj, tk, tl, tm, tn, to, I, tp, tq int64
	var tr, ts, tt, tu, tv, tw, tx, ty, tz, tA, tB, tC, tD, tE, tF, tG int64
	var fV, fW, tH, fX, tI, tJ, tK, tL, tM, tN, tO, fY, tP, tQ, tR, tS int64
	var tT, tU, tV, tW, tX, bR, fZ, f0, f1, tY, tZ, f2, f3, f4, J, t0 int64
	var t1, t2, t3, K, f5, f6, t4, t5, t6, t7, t8, f7, f8, t9, f9, ua int64
	var ub, uc, ga, gb, ud, ue, uf, ug, uh, ui, bS, uj, uk, ul, um, un int64
	var uo, up, gc, gd, ge, gf, uq, ur, us, ut, gg, uu, uv, uw, ux, uy int64
	var uz, uA, gh, gi, uB, gj, uC, gk, bT, bU, gl, uD, uE, gm, gn, bV int64
	var gp, a1, L, bW, gq, uF, uG, gr, gs, gt, uH, uI, uJ, uK, uL, uM int64
	var uN, uO, uP, uQ, uR, uS, gu, gv, uT, gw, uU, uV, uW, bX, gx, gy int64
	var N, gz, gA, uX, uY, uZ, u0, gB, gC, u1, u2, u3, u4, gD, gE, u5 int64
	var gF, u6, u7, u8, u9, va, gG, vb, vc, vd, ve, vf, vg, gH, gI, vh int64
	var vi, gJ, gK, vj, vk, gL, gM, vl, vm, vn, vo, O, gN, vp, vq, gO int64
	var gP, gQ, vr, vs, vt, vu, vv, vw, P, gR, gS, vx, vy, vz, vA, gT int64
	var gU, vB, vC, vD, vE, vF, vG, gV, gW, vH, gX, vI, vJ, gY, gZ, g0 int64
	var Q, vK, vL, R, g1, g2, vM, vN, vO, vP, vQ, g3, g4, vR, g5, vS int64
	var vT, vU, g6, g7, vV, vW, vX, vY, g8, g9, ha, hb, vZ, v0, v1, v2 int64
	var hc, v3, v4, v5, v6, v7, v8, v9, wa, wb, bY, wc, wd, we, wf, wg int64
	var wh, wi, hd, he, wj, hf, wk, wl, wm, wn, wo, wp, wq, wr, ws, hg int64
	var hh, hi, wt, wu, wv, hj, hk, ww, wx, wy, wz, wA, wB, wC, wD, wE int64
	var wF, wG, wH, bZ, wI, wJ, wK, wL, wM, wN, wO, hl, hm, wP, hn, wQ int64
	var wR, wS, wT, wU, wV, wW, wX, wY, wZ, w0, ho, w1, hp, hq, hr, hs int64
	var w2, w3, w4, w5, w6, w7, w8, w9, xa, xb, xc, xd, ht, xe, xf, xg int64
	var xh, xi int64
	var xj, xk, hu, hv, xl, xm, xn, hw, hx, xo, xp, hy, hz, xq, hA, xr float64
	var a2, xs, xt, al, hB, af, b0, S, hC, xu, xv, xw, xx, xy, hD, xz float64
	var hE, b1, a3, hF, hG, xA, b2, hH, hI, a4, e, xB, xC, xD, xE, xF float64
	var xG, xH, xI, hJ, xJ, hK, hL, xK, hM, hN, xL, xM, xN, xO, xP, xQ float64
	var hO, xR, hP, hQ, xS, hR, xT, xU float64
	_, _ = j1, j2
	hS = m.G0
	b = hS - 8064
	m.G0 = b
	if 33030144 <= uint32(b+6000) {
		goto am
	}
	hT = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(hT-(b+6000)) < 131073 {
		goto am
	}
	Fn8678(m, b+6000)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
am:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[559]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[558]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[564]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[565]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[571]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[570]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[569]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[568]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[572]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[576]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[581]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[579]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[584]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[585]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[591]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[590]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[589]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[588]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[418]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[417]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[421]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[420]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[424]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[423]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[427]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[426]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = c
	hV = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if hV != 0 {
		goto aT
	}
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l5))) = 0
aT:
	hW = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if hW != 0 {
		goto aU
	}
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l6))) = 0
aU:
	b3 = 0
	d = *(*int32)(unsafe.Add(a, _consts[35]))
	b4 = Fn10106(m, b3, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+b4))) = b3
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[558]))) = base.F64_convert_i32_u(b4)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[559]))) = 72
	mN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280]))) = mN
	mO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281]))) = mO
	Fn10157(m, b+5968, b+4480, 147544, 4316568)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	dz = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = dA
	mP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = mP
	dB = dA & 4294967295
	if dB == 72 {
		goto aV
	}
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274]))) = mQ
	mR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275]))) = mR
	Fn9115(m, b+5936, b+4464)
	a = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	mS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[282]))) = mS
	mT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[283]))) = mT
	Fn10116(m, b+4448)
	a = m.M
aV:
	am = d + l1
	xj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	b5 = base.I32_trunc_sat_f64_u(xj)
	a5 = d + b5
	an = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	f = 0
b:
	if dB != 72 {
		goto aW
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if b6 <= f {
		goto d
	}
	if uint32(b6) <= uint32(f) {
		goto e
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	if uint32(hZ) <= uint32(f) {
		goto e
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	v = *(*int64)(unsafe.Add(a, uint32(d+h0+f<<3)))
	if v == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(v) {
		goto aX
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638]))) = v
f:
	gi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[571]))) = gi
	uB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[570]))) = uB
	if base.I32_wrap_i64(gi) != 0 {
		goto aY
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = base.F64_convert_i32_u(b5)
	gj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = gj
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = gj
	uC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = uC
	Fn9424(m, b+5888, b+1264, f)
	a = m.M
	le = m.ExcPending
	if le != 0 {
		goto a
	}
aY:
	j = f + 1
g:
	gk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[570])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[565]))) = gk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = gk
	bT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[570]))) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[571])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[571]))) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[564]))) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = bU
	hN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[565])))
	u = base.I32_wrap_i64(bU)
	if uint32(u+-80) < 12 {
		bW = bT
		goto an
	}
	gl = 0
	if u == 72 {
		a1 = gl
		goto ao
	}
	if u == 195 {
		a1 = gl
		goto ao
	}
	uD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[565])))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = uD
	uE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[564])))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = uE
	Fn9115(m, b+8048, b+1248)
	a = m.M
	lf = m.ExcPending
	if lf != 0 {
		goto a
	}
	gm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[571]))) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[570]))) = gn
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = gn
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = gm
	Fn10116(m, b+1232)
	a = m.M
	xL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[570])))
	c7 = base.I32_trunc_sat_f64_u(xL)
	bV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[571])))
	gp = bV & 4294967295
	if gp != 0 {
		goto ap
	}
	if c7 != 0 {
		goto ap
	}
	a1 = bV
ao:
	if u != 72 {
		bW = a1
		goto an
	}
	c8 = base.I32_trunc_sat_f64_u(hN)
	br = d + c8
	lg = *(*int32)(unsafe.Add(a, uint32(br)))
	if lg == 0 {
		goto h
	}
	lh = *(*int32)(unsafe.Add(a, uint32(br)+8))
	if lh == 0 {
		goto h
	}
	li = *(*int32)(unsafe.Add(a, uint32(br)+4))
	L = *(*int64)(unsafe.Add(a, uint32(d+li)))
	if L == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(L) {
		goto aZ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638]))) = L
i:
	gv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = gv
	uT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = uT
	if base.I32_wrap_i64(gv) != 0 {
		goto a0
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = base.F64_convert_i32_u(c8)
	gw = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = gw
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = gw
	uU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = uU
	Fn9424(m, b+5824, b+1216, 0)
	a = m.M
	ln = m.ExcPending
	if ln != 0 {
		goto a
	}
a0:
	uV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = uV
	uW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = uW
	bX = a1
aq:
	gx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = gy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[568]))) = gy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[569]))) = gx
	if u != 72 {
		goto a1
	}
	c9 = base.I32_trunc_sat_f64_u(hN)
	bs = d + c9
	lo = *(*int32)(unsafe.Add(a, uint32(bs)))
	if uint32(lo) < 2 {
		goto j
	}
	lp = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	if uint32(lp) <= 1 {
		goto j
	}
	lq = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	N = *(*int64)(unsafe.Add(a, uint32(d+lq)+8))
	if N == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(N) {
		goto a2
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638]))) = N
k:
	gE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = gE
	u5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = u5
	if base.I32_wrap_i64(gE) != 0 {
		goto a3
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[436]))) = base.F64_convert_i32_u(c9)
	gF = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[437]))) = gF
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = gF
	u6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[436])))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = u6
	Fn9424(m, b+5792, b+1040, 1)
	a = m.M
	lt = m.ExcPending
	if lt != 0 {
		goto a
	}
a3:
	u7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = u7
	u8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = u8
ar:
	u9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = u9
	va = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = va
	da = 0
	gG = bX
a4:
	vb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = vb
	vc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = vc
	if gG != 0 {
		goto a5
	}
	if da == 0 {
		goto a6
	}
a5:
	Fn10117(m)
	a = m.M
	vd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[570])))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = vd
	ve = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[571])))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ve
	Fn9116(m, b+8048, b+1024)
	a = m.M
	lu = m.ExcPending
	if lu != 0 {
		goto a
	}
a6:
	vf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = vf
	vg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = vg
	Fn10157(m, b+8048, b+1008, 139696, 4316640)
	a = m.M
	lv = m.ExcPending
	if lv != 0 {
		goto a
	}
	gH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = gI
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = gI
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = gH
	lw = Fn10129(m, b+992, 123880, 6)
	a = m.M
	if lw != 0 {
		f = j
		goto b
	}
	vh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = vh
	vi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = vi
	Fn10157(m, b+8048, b+976, 139696, 4316712)
	a = m.M
	lx = m.ExcPending
	if lx != 0 {
		goto a
	}
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = gK
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = gK
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = gJ
	ly = Fn10129(m, b+960, 431232, 7)
	a = m.M
	if ly == 0 {
		goto a7
	}
	vj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[558])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = vj
	vk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[559])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = vk
	xM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[179])))
	lz = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(xM))+12))
	if lz == 0 {
		goto a8
	}
	gL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[559])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[558])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = gM
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = gM
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = gL
	Fn10157(m, b+5728, b+944, 111680, 4316784)
	a = m.M
	lA = m.ExcPending
	if lA != 0 {
		goto a
	}
	vl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[572])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = vl
	vm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[573])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[576]))) = vm
	lB = 2
	db = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	dc = int32(*(*uint16)(unsafe.Add(a, uint32(db<<1)+uint32(_consts[665]))))
	bt = db * 12
	aM = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[666])))
	lC = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[667])))
	if uint32(lC) <= uint32(aM) {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[666]))) = aM + dc
	lD = *(*int32)(unsafe.Add(a, _consts[668]))
	lE = 72
	*(*uint8)(unsafe.Add(a, uint32(lD+int32(uint32(aM)>>4)))) = uint8(lE)
	Z = aM
ba:
	dd = 0
	lG = *(*int32)(unsafe.Add(a, _consts[35]))
	aN = lG + Z
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = dd
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = lB
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = Z + 16
	*(*int32)(unsafe.Add(a, uint32(aN))) = dd
	vn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = vn
	vo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = vo
	Fn10157(m, b+5696, b+928, 261248, 4316856)
	a = m.M
	lH = m.ExcPending
	if lH != 0 {
		goto a
	}
	de = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[581])))
	if de != 72 {
		goto bb
	}
	xN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[580])))
	df = base.I32_trunc_sat_f64_u(xN)
	bu = d + df
	lI = *(*int32)(unsafe.Add(a, uint32(bu)))
	if lI == 0 {
		goto l
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	if lJ == 0 {
		goto l
	}
	lK = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	O = *(*int64)(unsafe.Add(a, uint32(d+lK)))
	if O == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(O) {
		goto bc
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638]))) = O
m:
	hm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = hm
	wP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = wP
	if base.I32_wrap_i64(hm) != 0 {
		goto bd
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = base.F64_convert_i32_u(df)
	hn = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = hn
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = hn
	wQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = wQ
	Fn9424(m, b+5664, b+848, 0)
	a = m.M
	mG = m.ExcPending
	if mG != 0 {
		goto a
	}
bd:
	wR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[579]))) = wR
	wS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = wS
as:
	wT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[579])))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = wT
	wU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[578])))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = wU
	Fn10112(m, Z, 0, b+832)
	a = m.M
	wV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = wV
	wW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = wW
	wX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = wX
	wY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = wY
	Fn10157(m, b+5648, b+816, 261248, 4316928)
	a = m.M
	mH = m.ExcPending
	if mH != 0 {
		goto a
	}
	wZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = wZ
	w0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = w0
	ho = int64(*(*uint8)(unsafe.Add(a, uint32(am)+144)))
	xU = *(*float64)(unsafe.Add(a, uint32(am)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = xU
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ho
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = ho
	w1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = w1
	Fn10157(m, b+5600, b+800, 128816, 4317000)
	a = m.M
	mI = m.ExcPending
	if mI != 0 {
		goto a
	}
	hp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[584])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[591]))) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[585])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[590]))) = hq
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = hq
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = hp
	Fn10157(m, b+5568, b+784, 183536, 4317072)
	a = m.M
	mJ = m.ExcPending
	if mJ != 0 {
		goto a
	}
	hr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[589])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[588])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = hs
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = hs
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = hr
	w2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[585])))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = w2
	w3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[584])))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = w3
	w4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[568])))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = w4
	w5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[569])))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = w5
	Fn9870(m, b+5536, b+768, b+752, b+736)
	a = m.M
	mK = m.ExcPending
	if mK != 0 {
		goto a
	}
	w6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = w6
	w7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = w7
	w8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = w8
	w9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = w9
	xa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = xa
	xb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = xb
	Fn6215(m, b+5200, l1, b+720, b+704, b+688)
	a = m.M
	mL = m.ExcPending
	if mL != 0 {
		goto a
	}
	xc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[311])))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = xc
	xd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[310])))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = xd
	Fn10112(m, Z, 1, b+672)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = base.F64_convert_i32_u(Z)
	ht = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = ht
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ht
	xe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[576])))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = xe
	xf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[577])))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = xf
	xg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = xg
	xh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = xh
	xi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = xi
	Fn9870(m, b+5760, b+656, b+640, b+624)
	a = m.M
	mM = m.ExcPending
	if mM == 0 {
		f = j
		goto b
	}
a:
	return
e:
	gh = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639]))) = gh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638]))) = gh
	goto f
d:
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163])))
	if m0 != 0 {
		goto be
	}
	xl = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[162])))
	if base.I32_trunc_sat_f64_u(xl) == 0 {
		goto bf
	}
be:
	Fn10117(m)
	a = m.M
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = m1
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = m2
	Fn9116(m, b+8048, b+4400)
	a = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
bf:
	h7 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h7 != 9 {
		goto bg
	}
	m3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = m3
	m4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = m4
	Fn8799(m, b+8048, b+4368)
	a = m.M
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = m5
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = m6
bh:
	nb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = nb
	nc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = nc
	Fn9920(m, b+5952, b+4352)
	a = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	dE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = dE
	dF = int64(*(*uint32)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))))
	if dF == 72 {
		goto bi
	}
	nd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[450]))) = nd
	ne = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[451]))) = ne
	Fn9115(m, b+8048, b+4336)
	a = m.M
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[454]))) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[455]))) = dG
	Fn10116(m, b+4320)
	a = m.M
bi:
	xm = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	b7 = base.I32_trunc_sat_f64_u(xm)
	a7 = d + b7
	i = 0
at:
	if dF != 72 {
		goto bj
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if b8 <= i {
		goto n
	}
	if uint32(b8) <= uint32(i) {
		goto o
	}
	ic = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	if uint32(ic) <= uint32(i) {
		goto o
	}
	id = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	x = *(*int64)(unsafe.Add(a, uint32(d+id+i<<3)))
	if x == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(x) {
		goto bk
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638]))) = x
p:
	fB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[571]))) = fB
	rW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[570]))) = rW
	if base.I32_wrap_i64(fB) != 0 {
		goto bl
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[550]))) = base.F64_convert_i32_u(b7)
	fC = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[551]))) = fC
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = fC
	rX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[550])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = rX
	Fn9424(m, b+8048, b+2288, i)
	a = m.M
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
	rY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[571]))) = rY
	rZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[570]))) = rZ
bl:
	ah = b + 5888
	ai = i + 1
q:
	bO = *(*int64)(unsafe.Add(a, uint32(ah)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[564]))) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(ah)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[565]))) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = bO
	fD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(fD+-1) {
		goto bm
	}
	hH = *(*float64)(unsafe.Add(a, uint32(l5)))
	hI = float64(0)
	if base.F64_gt(hH, hI)|base.F64_lt(hH, hI) != 1 {
		goto r
	}
s:
	tW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = tW
	tX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = tX
	Fn10157(m, b+8048, b+2080, 473568, 4317648)
	a = m.M
	kL = m.ExcPending
	if kL != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[571]))) = bR
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[570]))) = fZ
	f0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = f0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = f0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = fZ
	f1 = bR & 4294967295
	if f1 == 72 {
		goto bn
	}
	tY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[570])))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = tY
	tZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[571])))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = tZ
	Fn9115(m, b+8048, b+2064)
	a = m.M
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = f3
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = f3
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = f2
	Fn10116(m, b+2048)
	a = m.M
bn:
	xH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[558])))
	f4 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	xI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	cW = base.I32_trunc_sat_f64_u(xI)
	bm = d + cW
	hJ = *(*float64)(unsafe.Add(a, uint32(l6)))
	g = 0
t:
	if f1 != 72 {
		goto bo
	}
	cX = *(*int32)(unsafe.Add(a, uint32(bm)))
	if cX <= g {
		goto u
	}
	if uint32(cX) <= uint32(g) {
		goto v
	}
	kN = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	if uint32(kN) <= uint32(g) {
		goto v
	}
	kO = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	J = *(*int64)(unsafe.Add(a, uint32(d+kO+g<<3)))
	if J == 0 {
		goto v
	}
	if 18444492273895866367 < uint64(J) {
		goto bp
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638]))) = J
w:
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = f8
	t9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = t9
	if base.I32_wrap_i64(f8) != 0 {
		goto bq
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[223]))) = base.F64_convert_i32_u(cW)
	f9 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[222]))) = f9
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = f9
	ua = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = ua
	Fn9424(m, b+8048, b+1984, g)
	a = m.M
	kV = m.ExcPending
	if kV != 0 {
		goto a
	}
	ub = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = ub
	uc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = uc
bq:
	aj = b + 5776
	W = g + 1
x:
	ga = *(*int64)(unsafe.Add(a, uint32(aj)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(aj)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = gb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = gb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = ga
	if 1 < uint64(f4+-1) {
		goto br
	}
	hM = float64(0)
	if base.F64_gt(hJ, hM)|base.F64_lt(hJ, hM) == 1 {
		goto au
	}
y:
	kY = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(xH))+12))
	if kY != 0 {
		goto bs
	}
	kZ = 2
	cZ = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(cZ<<1)+uint32(_consts[665]))))
	bo = cZ * 12
	aG = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[666])))
	k0 = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[667])))
	if uint32(k0) <= uint32(aG) {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[666]))) = aG + c0
	k1 = *(*int32)(unsafe.Add(a, _consts[668]))
	k2 = 72
	*(*uint8)(unsafe.Add(a, uint32(k1+int32(uint32(aG)>>4)))) = uint8(k2)
	X = aG
bu:
	c1 = 0
	k4 = *(*int32)(unsafe.Add(a, _consts[35]))
	aH = k4 + X
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = c1
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = kZ
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = X + 16
	*(*int32)(unsafe.Add(a, uint32(aH))) = c1
	uh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = uh
	ui = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = ui
	bp = 0
	Fn10109(m, X, bp, b+1840)
	a = m.M
	c2 = d + X
	*(*int64)(unsafe.Add(a, uint32(c2)+24)) = -2190227162529792
	*(*int32)(unsafe.Add(a, uint32(c2))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = base.F64_convert_i32_u(X)
	bS = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = bS
	aI = Fn10049(m, an, 72)
	a = m.M
	aJ = d + aI
	*(*int64)(unsafe.Add(a, uint32(aJ)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = aI + 16
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bp
	uj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = uj
	uk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = uk
	Fn10109(m, aI, bp, b+1824)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = base.F64_convert_i32_u(aI)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = bS
	ul = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[558])))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = ul
	um = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[559])))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = um
	un = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = un
	Fn9301(m, b+8048, b+1808, b+1792)
	a = m.M
	k5 = m.ExcPending
	if k5 != 0 {
		goto a
	}
	uo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = uo
	up = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = up
	g = W
	goto t
aW:
	mU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[445]))) = mU
	mV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[446]))) = mV
	Fn9207(m, b+8048, b+4432)
	a = m.M
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	mW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[571]))) = mW
	mX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[570]))) = mX
	xk = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[162])))
	a6 = d + base.I32_trunc_sat_f64_u(xk)
	h2 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if uint32(h2) < 3 {
		goto z
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	if uint32(h3) <= 2 {
		goto z
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	w = *(*int64)(unsafe.Add(a, uint32(d+h4)+16))
	if w == 0 {
		goto z
	}
	if 18444492273895866367 < uint64(w) {
		goto bv
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = w
A:
	dD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	if 1 < uint64(dD+-1) {
		goto bw
	}
	hu = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	hv = float64(0)
	if base.F64_gt(hu, hv)|base.F64_lt(hu, hv) != 1 {
		j = f
		goto g
	}
	goto d
aX:
	if v&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[638]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(v)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639]))) = int64(uint64(v)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[638]))) = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	goto f
z:
	dC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = dC
	goto A
bv:
	if w&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(w)), float64(2.251799813685248e+15))
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = int64(uint64(w)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = base.F64_convert_i32_u(base.I32_wrap_i64(w))
	goto A
bw:
	if dD == 0 {
		j = f
		goto g
	}
	mY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[449]))) = mY
	mZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[448]))) = mZ
	h5 = Fn10003(m, b+4416)
	a = m.M
	if h5 == 0 {
		j = f
		goto g
	}
	goto d
bg:
	m7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = m7
	m8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = m8
	Fn10157(m, b+8048, b+4384, 46288, 4317504)
	a = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	m9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = m9
	na = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = na
	goto bh
o:
	fA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639]))) = fA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638]))) = fA
	goto p
n:
	nl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163])))
	if nl != 0 {
		goto bx
	}
	xo = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[162])))
	if base.I32_trunc_sat_f64_u(xo) == 0 {
		goto by
	}
bx:
	Fn10117(m)
	a = m.M
	nm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = nm
	nn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = nn
	Fn9116(m, b+8048, b+4272)
	a = m.M
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
by:
	no = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[559])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = no
	np = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[558])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = np
	ca = 0
	il = *(*int32)(unsafe.Add(a, _consts[46]))
	im = Fn10113(m, il+3993, ca)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = base.F64_convert_i32_u(im)
	xp = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	in = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(xp))+12))
	if in == ca {
		goto bz
	}
	dK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[559])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[558])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = dK
	Fn10157(m, b+5904, b+4256, 435952, 4317720)
	a = m.M
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	dM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[564])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[571]))) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[565])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[570]))) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = dM
	nq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[558])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = nq
	nr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[559])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = nr
	ns = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = ns
	nt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = nt
	Fn9870(m, b+8048, b+4240, b+4224, b+4208)
	a = m.M
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	nu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = nu
	nv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = nv
bA:
	cb = 0
	cc = Fn10106(m, cb, 2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(cc)
	cd = d + cc
	*(*int32)(unsafe.Add(a, uint32(cd))) = cb
	dO = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if 1 < uint64(dO+-1) {
		goto bB
	}
	hy = *(*float64)(unsafe.Add(a, uint32(l6)))
	hz = float64(0)
	if base.F64_gt(hy, hz)|base.F64_lt(hy, hz) == 1 {
		goto av
	}
aw:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = 0
	xt = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[558])))
	cq = base.I32_trunc_sat_f64_u(xt)
	T = d + cq
	iY = *(*int32)(unsafe.Add(a, uint32(T)))
	if iY == 0 {
		goto B
	}
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	al = float64(0)
bC:
	be = 0
	cr = Fn10106(m, be, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+cr))) = be
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[421]))) = 72
	hB = base.F64_convert_i32_u(cr)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[420]))) = hB
	af = hB
	bf = be
bD:
	aZ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = aZ
	b0 = base.F64_convert_i32_u(bf)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = b0
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = al
	S = base.F64_add(al, b0)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = S
	iZ = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639]))) = aZ
	hC = base.F64_convert_i32_u(iZ)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[638]))) = hC
	xu = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	if base.F64_lt(xu, hC) != 0 {
		goto bE
	}
	hF = af
bF:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = 1
	jH = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(hF))))
	hG = base.F64_convert_i32_u(jH)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = hG
	if base.F64_gt(hG, float64(0)) == 0 {
		goto ax
	}
	rh = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = rh
	ri = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = ri
	xA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[162])))
	jI = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(xA))+12))
	if jI == 0 {
		goto bG
	}
	rj = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[564]))) = rj
	rk = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[565]))) = rk
	rl = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = rl
	rm = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = rm
	Fn10157(m, b+8048, b+2624, 111680, 4318584)
	a = m.M
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	fj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[571]))) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[570]))) = fk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = fk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = fj
	rn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = rn
	ro = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = ro
	rp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = rp
	rq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = rq
	Fn10157(m, b+8048, b+2608, 268120, 4318656)
	a = m.M
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
	fl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = fm
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = fm
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = fl
	Fn10157(m, b+8048, b+2592, 207232, 4318728)
	a = m.M
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	fn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = fo
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = fo
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = fn
	rr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = rr
	rs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = rs
	Fn9881(m, b+8048, b+2576, b+2560)
	a = m.M
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	fp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = fq
	rt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = rt
	ru = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = ru
	rv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[420])))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = rv
	rw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[421])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = rw
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = fq
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = fp
	Fn6215(m, b+8048, l1, b+2544, b+2528, b+2512)
	a = m.M
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
	fr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = fs
	rx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[570])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = rx
	ry = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[571])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = ry
	rz = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	rA = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = fs
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = fr
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = rA
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = rz
	Fn9870(m, b+8048, b+2496, b+2480, b+2464)
	a = m.M
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	rB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = rB
	rC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = rC
ax:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = 1
	b2 = base.F64_add(al, float64(100))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = b2
	jU = *(*int32)(unsafe.Add(a, uint32(T)))
	if base.F64_lt(b2, base.F64_convert_i32_u(jU)) != 0 {
		al = b2
		goto bC
	}
B:
	m.G0 = b + 8064
	return
bj:
	nf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[458]))) = nf
	ng = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[459]))) = ng
	Fn9207(m, b+8048, b+4304)
	a = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	nh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = nh
	ni = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = ni
	xn = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[162])))
	a8 = d + base.I32_trunc_sat_f64_u(xn)
	ig = *(*int32)(unsafe.Add(a, uint32(a8)))
	if uint32(ig) < 3 {
		goto C
	}
	ih = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	if uint32(ih) <= 2 {
		goto C
	}
	ii = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	y = *(*int64)(unsafe.Add(a, uint32(d+ii)+16))
	if y == 0 {
		goto C
	}
	if 18444492273895866367 < uint64(y) {
		goto bH
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[549]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[548]))) = y
D:
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[549])))
	if 1 < uint64(dJ+-1) {
		goto bI
	}
	hw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[548])))
	hx = float64(0)
	if base.F64_gt(hw, hx)|base.F64_lt(hw, hx) != 1 {
		ah = b + 5552
		ai = i
		goto q
	}
	goto n
bk:
	if x&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[638]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(x)), float64(2.251799813685248e+15))
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639]))) = int64(uint64(x)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[638]))) = base.F64_convert_i32_u(base.I32_wrap_i64(x))
	goto p
C:
	dI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[549]))) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[548]))) = dI
	goto D
bH:
	if y&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[549]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[548]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(y)), float64(2.251799813685248e+15))
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[549]))) = int64(uint64(y)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[548]))) = base.F64_convert_i32_u(base.I32_wrap_i64(y))
	goto D
bI:
	b9 = b + 5552
	if dJ == 0 {
		ah = b9
		ai = i
		goto q
	}
	nj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[549])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[457]))) = nj
	nk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[548])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[456]))) = nk
	ij = Fn10003(m, b+4288)
	a = m.M
	if ij == 0 {
		ah = b9
		ai = i
		goto q
	}
	goto n
bz:
	nw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[558])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[461]))) = nw
	nx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[559])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[462]))) = nx
	ny = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[464]))) = ny
	nz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[465]))) = nz
	Fn8739(m, b+8048, b+4192, b+4176)
	a = m.M
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	nA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = nA
	nB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = nB
	goto bA
av:
	nE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[558])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = nE
	nF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[559])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = nF
	xq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	ce = base.I32_trunc_sat_f64_u(xq)
	ao = d + ce
	cf = *(*int32)(unsafe.Add(a, uint32(ao)))
	if cf < 1 {
		goto B
	}
	is = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	cg = cf
	ag = 0
	a9 = d
bJ:
	if uint32(cg) <= uint32(ag) {
		goto E
	}
	it = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if uint32(it) <= uint32(ag) {
		goto E
	}
	iu = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	z = *(*int64)(unsafe.Add(a, uint32(a9+iu)))
	if z == 0 {
		goto E
	}
	if 18444492273895866367 < uint64(z) {
		goto bK
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638]))) = z
F:
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = dQ
	nG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = nG
	if base.I32_wrap_i64(dQ) != 0 {
		goto bL
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = base.F64_convert_i32_u(ce)
	dR = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[475]))) = dR
	nH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[474]))) = nH
	Fn9424(m, b+8048, b+4144, ag)
	a = m.M
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	nI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = nI
	nJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = nJ
bL:
	nK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = nK
	bC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = bC
	dS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = dS
	hA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[162])))
	k = base.I32_wrap_i64(dS)
	if uint32(k+-80) < 12 {
		bE = bC
		goto ay
	}
	dT = 0
	if k == 72 {
		aY = dT
		goto az
	}
	if k == 195 {
		aY = dT
		goto az
	}
	nL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[477]))) = nL
	nM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[476]))) = nM
	Fn9115(m, b+5920, b+4128)
	a = m.M
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	nN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[479]))) = nN
	nO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[478]))) = nO
	Fn10116(m, b+4112)
	a = m.M
	xr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	ch = base.I32_trunc_sat_f64_u(xr)
	bD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	dU = bD & 4294967295
	if dU != 0 {
		goto aA
	}
	if ch != 0 {
		goto aA
	}
	aY = bD
az:
	if k != 72 {
		bE = aY
		goto ay
	}
	ci = base.I32_trunc_sat_f64_u(hA)
	ba = d + ci
	ix = *(*int32)(unsafe.Add(a, uint32(ba)))
	if ix == 0 {
		goto G
	}
	iy = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	if iy == 0 {
		goto G
	}
	iz = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	A = *(*int64)(unsafe.Add(a, uint32(d+iz)))
	if A == 0 {
		goto G
	}
	if 18444492273895866367 < uint64(A) {
		goto bM
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638]))) = A
H:
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = d2
	n3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = n3
	if base.I32_wrap_i64(d2) != 0 {
		goto bN
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = base.F64_convert_i32_u(ci)
	d3 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187]))) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[472]))) = d3
	n4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[473]))) = n4
	Fn9424(m, b+8048, b+4096, 0)
	a = m.M
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	n5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = n5
	n6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = n6
bN:
	n7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[571]))) = n7
	n8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[570]))) = n8
	bF = aY
aB:
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[571])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[564]))) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[570])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[565]))) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[417]))) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[418]))) = d4
	if k != 72 {
		goto bO
	}
	cj = base.I32_trunc_sat_f64_u(hA)
	bb = d + cj
	iF = *(*int32)(unsafe.Add(a, uint32(bb)))
	if uint32(iF) < 2 {
		goto I
	}
	iG = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	if uint32(iG) <= 1 {
		goto I
	}
	iH = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	B = *(*int64)(unsafe.Add(a, uint32(d+iH)+8))
	if B == 0 {
		goto I
	}
	if 18444492273895866367 < uint64(B) {
		goto bP
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638]))) = B
J:
	eb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = eb
	oh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = oh
	if base.I32_wrap_i64(eb) != 0 {
		goto bQ
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[198]))) = base.F64_convert_i32_u(cj)
	ec = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = ec
	oi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198])))
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = oi
	Fn9424(m, b+8048, b+3920, 1)
	a = m.M
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	oj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = oj
	ok = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = ok
bQ:
	ol = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = ol
	om = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = om
aC:
	on = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[571]))) = on
	oo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[570]))) = oo
	ck = 0
	ed = bF
bR:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[571])))
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[570])))
	if ed != 0 {
		goto bS
	}
	if ck == 0 {
		goto bT
	}
bS:
	Fn10117(m)
	a = m.M
	op = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = op
	oq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = oq
	Fn9116(m, b+8048, b+3904)
	a = m.M
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
bT:
	or = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = or
	os = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = os
	xs = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	iM = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(xs))+12))
	if iM == 0 {
		goto bU
	}
	ot = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = ot
	ou = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = ou
	ov = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = ov
	ow = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = ow
	Fn10157(m, b+8048, b+3888, 111680, 4317792)
	a = m.M
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
	ee = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = ee
	if ae == 0 {
		goto aD
	}
	if ae != 7 {
		goto bV
	}
	if base.I32_trunc_sat_f64_u(a2) == 0 {
		goto aD
	}
bV:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = a2
bW:
	oL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = oL
	oM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = oM
	oN = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	oO = *(*int64)(unsafe.Add(a, uint32(l0)))
	oP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = oP
	oQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = oQ
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = oO
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = oN
	Fn9870(m, b+8048, b+3744, b+3728, b+3712)
	a = m.M
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	oR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = oR
	oS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = oS
bX:
	co = ag + 1
	cp = *(*int32)(unsafe.Add(a, uint32(ao)))
	if co < cp {
		cg = cp
		ag = co
		a9 = a9 + 8
		goto bJ
	}
	goto B
bB:
	if dO == 0 {
		goto aw
	}
	nC = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[467]))) = nC
	nD = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[466]))) = nD
	ir = Fn10003(m, b+4160)
	a = m.M
	if ir == 0 {
		goto aw
	}
	goto av
E:
	dP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639]))) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638]))) = dP
	goto F
bK:
	if z&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[638]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(z)), float64(2.251799813685248e+15))
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639]))) = int64(uint64(z)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[638]))) = base.F64_convert_i32_u(base.I32_wrap_i64(z))
	goto F
G:
	d1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639]))) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638]))) = d1
	goto H
aA:
	nX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = nX
	nY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = nY
	Fn9207(m, b+8048, b+4080)
	a = m.M
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[564]))) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[565]))) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[417]))) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[418]))) = dZ
	nZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = nZ
	n0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = n0
	Fn9207(m, b+8048, b+4064)
	a = m.M
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	n1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[571]))) = n1
	n2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[570]))) = n2
	ck = base.B2i32(dU == 0) | base.B2i32(ch != 0)
	ed = bD
	goto bR
ay:
	if k&-129 != 67 {
		goto bY
	}
	dV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[194]))) = dV
	dW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[195]))) = dW
	nP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = nP
	nQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = nQ
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = dW
	Fn9060(m, b+8048, b+4016, b+4000)
	a = m.M
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	nR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[571]))) = nR
	nS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[570]))) = nS
	bF = bE
	goto aB
bM:
	if A&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[638]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(A)), float64(2.251799813685248e+15))
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639]))) = int64(uint64(A)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[638]))) = base.F64_convert_i32_u(base.I32_wrap_i64(A))
	goto H
bY:
	dX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[196]))) = dX
	dY = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[197]))) = dY
	nT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = nT
	nU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = nU
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = dY
	Fn9878(m, b+8048, b+4048, b+4032)
	a = m.M
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	nV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[571]))) = nV
	nW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[570]))) = nW
	bF = bE
	goto aB
I:
	ea = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639]))) = ea
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638]))) = ea
	goto J
bO:
	if k&-129 != 67 {
		goto bZ
	}
	d6 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193]))) = d6
	d7 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192]))) = d7
	n9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = n9
	oa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = oa
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = d7
	Fn9060(m, b+8048, b+3952, b+3936)
	a = m.M
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	ob = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = ob
	oc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = oc
	goto aC
bP:
	if B&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[638]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(B)), float64(2.251799813685248e+15))
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639]))) = int64(uint64(B)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[638]))) = base.F64_convert_i32_u(base.I32_wrap_i64(B))
	goto J
bZ:
	d8 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[201]))) = d8
	d9 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200]))) = d9
	od = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = od
	oe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = oe
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = d9
	Fn9878(m, b+8048, b+3984, b+3968)
	a = m.M
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	of = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = of
	og = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = og
	goto aC
bU:
	if ae == 0 {
		goto aE
	}
	if ae != 7 {
		goto b0
	}
	if base.I32_trunc_sat_f64_u(a2) == 0 {
		goto aE
	}
b0:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = a2
b1:
	ap = Fn10049(m, is, 72)
	a = m.M
	aq = d + ap
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = ap + 16
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(aq))) = cn
	o7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = o7
	o8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = o8
	Fn10109(m, ap, cn, b+3568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq))) = 1
	es = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[512]))) = es
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[511]))) = base.F64_convert_i32_u(ap)
	o9 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	pa = *(*int64)(unsafe.Add(a, uint32(l0)))
	pb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[511])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = pb
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = pa
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = o9
	Fn9301(m, b+8048, b+3552, b+3536)
	a = m.M
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	pc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = pc
	pd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = pd
	goto bX
aD:
	ox = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = ox
	oy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = oy
	cl = 0
	bc = Fn10106(m, cl, 2)
	a = m.M
	oz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[418])))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = oz
	oA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[417])))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = oA
	Fn10109(m, bc, cl, b+3872)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+bc))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[572]))) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = base.F64_convert_i32_u(bc)
	oB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = oB
	oC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = oC
	Fn10157(m, b+8048, b+3856, 268120, 4317864)
	a = m.M
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[576]))) = eh
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = eh
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = eg
	Fn10157(m, b+8048, b+3840, 207232, 4317936)
	a = m.M
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	ei = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[581]))) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = ei
	oD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[576])))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = oD
	oE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[577])))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = oE
	Fn9881(m, b+8048, b+3824, b+3808)
	a = m.M
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	ek = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[579]))) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = el
	oF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = oF
	oG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = oG
	oH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[573])))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = oH
	oI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[572])))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = oI
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = el
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = ek
	Fn6215(m, b+8048, l1, b+3792, b+3776, b+3760)
	a = m.M
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	oJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = oJ
	oK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = oK
	goto bW
aE:
	oT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = oT
	oU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = oU
	cm = 0
	bd = Fn10106(m, cm, 2)
	a = m.M
	oV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[418])))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = oV
	oW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[417])))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = oW
	Fn10109(m, bd, cm, b+3696)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+bd))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = base.F64_convert_i32_u(bd)
	oX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = oX
	oY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = oY
	Fn10157(m, b+8048, b+3680, 268120, 4318008)
	a = m.M
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	em = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = en
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = en
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = em
	Fn10157(m, b+8048, b+3664, 207232, 4318080)
	a = m.M
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	eo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = eo
	oZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = oZ
	o0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = o0
	Fn9881(m, b+8048, b+3648, b+3632)
	a = m.M
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	eq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[572]))) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = er
	o1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = o1
	o2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = o2
	o3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = o3
	o4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = o4
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = eq
	Fn6215(m, b+8048, l1, b+3616, b+3600, b+3584)
	a = m.M
	iW = m.ExcPending
	if iW != 0 {
		goto a
	}
	o5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = o5
	o6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = o6
	goto b1
b2:
	hF = a3
	goto bF
bE:
	bG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = bG
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = bG
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = bG
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = S
	if base.F64_gt(S, float64(-1)) == 0 {
		goto aF
	}
	if base.F64_lt(S, float64(4.294967296e+09)) == 0 {
		goto aF
	}
	l = base.I32_trunc_sat_f64_u(S)
b3:
	if 2147483646 < uint32(l) {
		goto aG
	}
	if base.F64_ne(S, base.F64_convert_i32_u(l)) != 0 {
		goto aG
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(T)))
	if uint32(i0) <= uint32(l) {
		goto K
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if uint32(i1) <= uint32(l) {
		goto K
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	C = *(*int64)(unsafe.Add(a, uint32(d+i2+l<<3)))
	if C == 0 {
		goto K
	}
	if 18444492273895866367 < uint64(C) {
		goto b4
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638]))) = C
L:
	eu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = eu
	pk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = pk
	if base.I32_wrap_i64(eu) != 0 {
		goto b5
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[514]))) = base.F64_convert_i32_u(cq)
	ev = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[515]))) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = ev
	pl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[514])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = pl
	Fn9424(m, b+8048, b+3456, l)
	a = m.M
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	pm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = pm
	pn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = pn
b5:
	po = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[571]))) = po
	pp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[570]))) = pp
b6:
	ew = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[570])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[565]))) = ew
	bH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[570]))) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[423]))) = ew
	bI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[571])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[571]))) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[564]))) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[424]))) = bI
	n = base.I32_wrap_i64(bI)
	if uint32(n+-80) < 12 {
		bK = bH
		goto aH
	}
	ex = 0
	if n == 72 {
		a0 = ex
		goto aI
	}
	if n == 195 {
		a0 = ex
		goto aI
	}
	pq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[423])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = pq
	pr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[424])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = pr
	Fn9115(m, b+8048, b+3440)
	a = m.M
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
	ey = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[571]))) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[570]))) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = ey
	Fn10116(m, b+3424)
	a = m.M
	xv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[570])))
	ct = base.I32_trunc_sat_f64_u(xv)
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[571])))
	eA = bJ & 4294967295
	if eA != 0 {
		goto aJ
	}
	if ct != 0 {
		goto aJ
	}
	a0 = bJ
aI:
	if n != 72 {
		bK = a0
		goto aH
	}
	xw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[423])))
	cu = base.I32_trunc_sat_f64_u(xw)
	bg = d + cu
	i6 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if i6 == 0 {
		goto M
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	if i7 == 0 {
		goto M
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	D = *(*int64)(unsafe.Add(a, uint32(d+i8)))
	if D == 0 {
		goto M
	}
	if 18444492273895866367 < uint64(D) {
		goto b7
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638]))) = D
N:
	eI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = eI
	pG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = pG
	if base.I32_wrap_i64(eI) != 0 {
		goto b8
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[247]))) = base.F64_convert_i32_u(cu)
	eJ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248]))) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = eJ
	pH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247])))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = pH
	Fn9424(m, b+8048, b+3408, 0)
	a = m.M
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	pI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = pI
	pJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = pJ
b8:
	pK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = pK
	pL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = pL
	bL = a0
aK:
	eK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = eL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[426]))) = eL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[427]))) = eK
	if n != 72 {
		goto b9
	}
	xx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[423])))
	cv = base.I32_trunc_sat_f64_u(xx)
	bh = d + cv
	je = *(*int32)(unsafe.Add(a, uint32(bh)))
	if uint32(je) < 2 {
		goto O
	}
	jf = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	if uint32(jf) <= 1 {
		goto O
	}
	jg = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	E = *(*int64)(unsafe.Add(a, uint32(d+jg)+8))
	if E == 0 {
		goto O
	}
	if 18444492273895866367 < uint64(E) {
		goto ca
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638]))) = E
P:
	eR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = eR
	pU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = pU
	if base.I32_wrap_i64(eR) != 0 {
		goto cb
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[260]))) = base.F64_convert_i32_u(cv)
	eS = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261]))) = eS
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = eS
	pV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = pV
	Fn9424(m, b+8048, b+3232, 1)
	a = m.M
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	pW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = pW
	pX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = pX
cb:
	pY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = pY
	pZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = pZ
aL:
	p0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = p0
	p1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = p1
	cw = 0
	eT = bL
cc:
	p2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = p2
	p3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = p3
	if eT != 0 {
		goto cd
	}
	if cw == 0 {
		goto ce
	}
cd:
	Fn10117(m)
	a = m.M
	p4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[570])))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = p4
	p5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[571])))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = p5
	Fn9116(m, b+8048, b+3216)
	a = m.M
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
ce:
	jl = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	if jl != 7 {
		goto cf
	}
	xy = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	if base.I32_trunc_sat_f64_u(xy) == 0 {
		goto cg
	}
cf:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = 1
	jm = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(af))))
	hD = base.F64_convert_i32_u(jm)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = hD
	if base.F64_gt(hD, float64(0)) == 0 {
		b1 = af
		goto ch
	}
	p6 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = p6
	p7 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = p7
	xz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[162])))
	jn = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(xz))+12))
	if jn == 0 {
		goto ci
	}
	p8 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[564]))) = p8
	p9 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[565]))) = p9
	qa = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = qa
	qb = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = qb
	Fn10157(m, b+8048, b+3200, 111680, 4318152)
	a = m.M
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	eU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[571]))) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[570]))) = eV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = eV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = eU
	qc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = qc
	qd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = qd
	qe = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = qe
	qf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = qf
	Fn10157(m, b+8048, b+3184, 268120, 4318224)
	a = m.M
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	eW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = eX
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = eX
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = eW
	Fn10157(m, b+8048, b+3168, 207232, 4318296)
	a = m.M
	jq = m.ExcPending
	if jq != 0 {
		goto a
	}
	eY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = eZ
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = eZ
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = eY
	qg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = qg
	qh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = qh
	Fn9881(m, b+8048, b+3152, b+3136)
	a = m.M
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = e1
	qi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = qi
	qj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = qj
	qk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[420])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = qk
	ql = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[421])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = ql
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = e1
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = e0
	Fn6215(m, b+8048, l1, b+3120, b+3104, b+3088)
	a = m.M
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = e3
	qm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[570])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = qm
	qn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[571])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = qn
	qo = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	qp = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = e3
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = e2
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = qp
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = qo
	Fn9870(m, b+8048, b+3072, b+3056, b+3040)
	a = m.M
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
	qq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = qq
	qr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = qr
cj:
	cy = 0
	cz = Fn10106(m, cy, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+cz))) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[421]))) = 72
	hE = base.F64_convert_i32_u(cz)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[420]))) = hE
	b1 = hE
ch:
	jz = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	if jz == 0 {
		goto ck
	}
	qL = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = qL
	qM = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = qM
	fb = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266]))) = fb
	fc = 4682411004372451328
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267]))) = fc
	qN = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	qO = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = fc
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = fb
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = qO
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = qN
	Fn9303(m, b+8048, b+2864, b+2848, -378767545)
	a = m.M
	jA = m.ExcPending
	if jA != 0 {
		goto a
	}
	fd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = fe
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = fe
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = fd
	qP = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	qQ = *(*int64)(unsafe.Add(a, uint32(l0)))
	qR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = qR
	qS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = qS
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = qQ
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = qP
	Fn9870(m, b+8048, b+2832, b+2816, b+2800)
	a = m.M
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	qT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = qT
	qU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = qU
	a3 = b1
aM:
	cC = bf + 1
	if cC != 100 {
		af = a3
		bf = cC
		goto bD
	}
	goto b2
aF:
	if base.F64_gt(S, float64(0)) != 0 {
		goto cl
	}
	cs = 0
cm:
	l = cs
	goto b3
cl:
	cs = -1
	goto cm
K:
	et = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639]))) = et
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638]))) = et
	goto L
aG:
	pe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[558])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = pe
	pf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[559])))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = pf
	pg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = pg
	ph = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = ph
	Fn9290(m, b+8048, b+3488, b+3472)
	a = m.M
	i3 = m.ExcPending
	if i3 != 0 {
		goto a
	}
	pi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[571]))) = pi
	pj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[570]))) = pj
	goto b6
b4:
	if C&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[638]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(C)), float64(2.251799813685248e+15))
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639]))) = int64(uint64(C)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[638]))) = base.F64_convert_i32_u(base.I32_wrap_i64(C))
	goto L
M:
	eH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639]))) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638]))) = eH
	goto N
aJ:
	pA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[570])))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = pA
	pB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[571])))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = pB
	Fn9207(m, b+8048, b+3392)
	a = m.M
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	eF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = eG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[426]))) = eG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[427]))) = eF
	pC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[570])))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = pC
	pD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[571])))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = pD
	Fn9207(m, b+8048, b+3376)
	a = m.M
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	pE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = pE
	pF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = pF
	cw = base.B2i32(eA == 0) | base.B2i32(ct != 0)
	eT = bJ
	goto cc
aH:
	if n&-129 != 67 {
		goto cn
	}
	eB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[250]))) = eB
	eC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251]))) = eC
	ps = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[423])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = ps
	pt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[424])))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = pt
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = eC
	Fn9060(m, b+8048, b+3328, b+3312)
	a = m.M
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
	pu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = pu
	pv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = pv
	bL = bK
	goto aK
b7:
	if D&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[638]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(D)), float64(2.251799813685248e+15))
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639]))) = int64(uint64(D)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[638]))) = base.F64_convert_i32_u(base.I32_wrap_i64(D))
	goto N
cn:
	eD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252]))) = eD
	eE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253]))) = eE
	pw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[423])))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = pw
	px = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[424])))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = px
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = eD
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = eE
	Fn9878(m, b+8048, b+3360, b+3344)
	a = m.M
	ja = m.ExcPending
	if ja != 0 {
		goto a
	}
	py = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = py
	pz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = pz
	bL = bK
	goto aK
O:
	eQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639]))) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638]))) = eQ
	goto P
b9:
	if n&-129 != 67 {
		goto co
	}
	eM = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = eM
	eN = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263]))) = eN
	pM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[423])))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = pM
	pN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[424])))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = pN
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = eN
	Fn9060(m, b+8048, b+3264, b+3248)
	a = m.M
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	pO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = pO
	pP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = pP
	goto aL
ca:
	if E&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[638]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(E)), float64(2.251799813685248e+15))
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639]))) = int64(uint64(E)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[638]))) = base.F64_convert_i32_u(base.I32_wrap_i64(E))
	goto P
co:
	eO = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[264]))) = eO
	eP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265]))) = eP
	pQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[423])))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = pQ
	pR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[424])))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = pR
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = eO
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = eP
	Fn9878(m, b+8048, b+3296, b+3280)
	a = m.M
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	pS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = pS
	pT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = pT
	goto aL
cg:
	jD = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(af))+12))
	if jD == 0 {
		goto cp
	}
	fg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[421])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[420])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = fh
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = fh
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = fg
	Fn10157(m, b+8048, b+2736, 111680, 4318512)
	a = m.M
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[564]))) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[565]))) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[570]))) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[571]))) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = bM
	q2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[420])))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = q2
	q3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[421])))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = q3
	q4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[427])))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = q4
	q5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[426])))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = q5
	Fn9870(m, b+8048, b+2720, b+2704, b+2688)
	a = m.M
	jF = m.ExcPending
	if jF != 0 {
		goto a
	}
	q6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = q6
	q7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = q7
cq:
	rf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = rf
	rg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = rg
	a3 = af
	goto aM
ci:
	qs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[564]))) = qs
	qt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[565]))) = qt
	qu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = qu
	qv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = qv
	Fn10157(m, b+8048, b+3024, 268120, 4318368)
	a = m.M
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[571]))) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[570]))) = e5
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = e5
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = e4
	Fn10157(m, b+8048, b+3008, 207232, 4318440)
	a = m.M
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = e7
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = e7
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = e6
	qw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[570])))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = qw
	qx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[571])))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = qx
	Fn9881(m, b+8048, b+2992, b+2976)
	a = m.M
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = e9
	qy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = qy
	qz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = qz
	qA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[420])))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = qA
	qB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[421])))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = qB
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = e8
	Fn6215(m, b+8048, l1, b+2960, b+2944, b+2928)
	a = m.M
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	qC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = qC
	qD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = qD
	as = Fn10049(m, ar, 72)
	a = m.M
	at = d + as
	*(*int64)(unsafe.Add(a, uint32(at)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = as + 16
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(at))) = cx
	qE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = qE
	qF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = qF
	Fn10109(m, as, cx, b+2912)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at))) = 1
	fa = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = fa
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = base.F64_convert_i32_u(as)
	qG = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	qH = *(*int64)(unsafe.Add(a, uint32(l0)))
	qI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = qI
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = fa
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = qH
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = qG
	Fn9301(m, b+8048, b+2896, b+2880)
	a = m.M
	jy = m.ExcPending
	if jy != 0 {
		goto a
	}
	qJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = qJ
	qK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = qK
	goto cj
ck:
	au = Fn10049(m, ar, 72)
	a = m.M
	av = d + au
	*(*int64)(unsafe.Add(a, uint32(av)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = au + 16
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(av))) = cA
	qV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = qV
	qW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = qW
	Fn10109(m, au, cA, b+2784)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av))) = 1
	ff = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269]))) = ff
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[268]))) = base.F64_convert_i32_u(au)
	qX = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	qY = *(*int64)(unsafe.Add(a, uint32(l0)))
	qZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = qZ
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = ff
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = qY
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = qX
	Fn9301(m, b+8048, b+2768, b+2752)
	a = m.M
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
	q0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = q0
	q1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = q1
	a3 = b1
	goto aM
cp:
	aw = Fn10049(m, ar, 72)
	a = m.M
	ax = d + aw
	*(*int64)(unsafe.Add(a, uint32(ax)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = aw + 16
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(ax))) = cB
	q8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[427])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = q8
	q9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[426])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = q9
	Fn10109(m, aw, cB, b+2672)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[276]))) = base.F64_convert_i32_u(aw)
	fi = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[277]))) = fi
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = fi
	ra = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[420])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = ra
	rb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[421])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = rb
	rc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[276])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = rc
	Fn9301(m, b+8048, b+2656, b+2640)
	a = m.M
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	rd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = rd
	re = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = re
	goto cq
bG:
	rD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[564]))) = rD
	rE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[565]))) = rE
	rF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = rF
	rG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = rG
	Fn10157(m, b+8048, b+2448, 268120, 4318800)
	a = m.M
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
	ft = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[571]))) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[570]))) = fu
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = fu
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = ft
	Fn10157(m, b+8048, b+2432, 207232, 4318872)
	a = m.M
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	fv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = fw
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = fw
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = fv
	rH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[570])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = rH
	rI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[571])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = rI
	Fn9881(m, b+8048, b+2416, b+2400)
	a = m.M
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	fx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = fy
	rJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = rJ
	rK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = rK
	rL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[420])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = rL
	rM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[421])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = rM
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = fy
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = fx
	Fn6215(m, b+8048, l1, b+2384, b+2368, b+2352)
	a = m.M
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	rN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = rN
	rO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = rO
	ay = Fn10049(m, ar, 72)
	a = m.M
	az = d + ay
	*(*int64)(unsafe.Add(a, uint32(az)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = ay + 16
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(az))) = cD
	rP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = rP
	rQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = rQ
	Fn10109(m, ay, cD, b+2336)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az))) = 1
	fz = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[279]))) = fz
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[278]))) = base.F64_convert_i32_u(ay)
	rR = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	rS = *(*int64)(unsafe.Add(a, uint32(l0)))
	rT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[278])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = rT
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = fz
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = rS
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = rR
	Fn9301(m, b+8048, b+2320, b+2304)
	a = m.M
	jT = m.ExcPending
	if jT != 0 {
		goto a
	}
	rU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = rU
	rV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = rV
	goto ax
r:
	fE = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518]))) = fE
	fF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517]))) = fF
	r2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = r2
	r3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = r3
	r4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[565])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = r4
	r5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[564])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = r5
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = fF
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = fE
	r6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = r6
	r7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = r7
	Fn6216(m, b+5488, l1, b+2256, b+2240, b+2224, b+2208)
	a = m.M
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
	cE = 0
	cF = Fn10106(m, cE, 2)
	a = m.M
	o = d + cF
	*(*int32)(unsafe.Add(a, uint32(o))) = cE
	r8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[565])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = r8
	r9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[564])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = r9
	Fn10157(m, b+8048, b+2192, 473552, 4317576)
	a = m.M
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	fG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[571]))) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[570]))) = fH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[521]))) = 72
	a4 = base.F64_convert_i32_u(cF)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[520]))) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = fH
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = fG
	Fn9921(m, b+4976, b+2176)
	a = m.M
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	sa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[520])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = sa
	sb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[521])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = sb
	sc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = sc
	sd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = sd
	Fn9212(m, b+8048, b+2160, b+2144)
	a = m.M
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = a4
	p = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	j1 = base.B2i32(p != 72)
	j2 = base.B2i32(p&-129 != 67)
	e = float64(0)
cr:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[571]))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[570]))) = e
	if p != 72 {
		goto cs
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = 1
	xB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[139])))
	j3 = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(xB))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = base.F64_convert_i32_u(j3)
ct:
	si = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[571])))
	if si != 1 {
		goto aN
	}
	sj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165])))
	if sj != 1 {
		goto aN
	}
	xC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[570])))
	xD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	if base.F64_lt(xC, xD) == 0 {
		goto s
	}
cu:
	xE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[558])))
	j7 = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(xE))+12))
	if j7 == 0 {
		goto cv
	}
	fI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[559])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[558])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = fJ
	fK = 4682411004372451328
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = fK
	fL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[207]))) = fL
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = fJ
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = fI
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = fK
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = fL
	Fn9303(m, b+8048, b+1776, b+1760, -378767545)
	a = m.M
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	so = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = so
	sp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = sp
	j9 = 2
	cG = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(cG<<1)+uint32(_consts[665]))))
	bi = cG * 12
	aA = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[666])))
	ka = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[667])))
	if uint32(ka) <= uint32(aA) {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[666]))) = aA + cH
	kb = *(*int32)(unsafe.Add(a, _consts[668]))
	kc = 72
	*(*uint8)(unsafe.Add(a, uint32(kb+int32(uint32(aA)>>4)))) = uint8(kc)
	U = aA
cx:
	cI = 0
	ke = *(*int32)(unsafe.Add(a, _consts[35]))
	aB = ke + U
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = cI
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = j9
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = U + 16
	*(*int32)(unsafe.Add(a, uint32(aB))) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = e
	cJ = base.F64_gt(e, float64(-1)) & base.F64_lt(e, float64(4.294967296e+09))
	if cJ != 1 {
		goto cy
	}
	q = base.I32_trunc_sat_f64_u(e)
cz:
	if 2147483646 < uint32(q) {
		goto aO
	}
	if base.F64_ne(e, base.F64_convert_i32_u(q)) != 0 {
		goto aO
	}
	kf = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(kf) <= uint32(q) {
		goto Q
	}
	kg = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(kg) <= uint32(q) {
		goto Q
	}
	kh = *(*int32)(unsafe.Add(a, uint32(o)+4))
	F = *(*int64)(unsafe.Add(a, uint32(d+kh+q<<3)))
	if F == 0 {
		goto Q
	}
	if 18444492273895866367 < uint64(F) {
		goto cA
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638]))) = F
R:
	fT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = fT
	th = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = th
	if base.I32_wrap_i64(fT) != 0 {
		goto cB
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[208]))) = a4
	fU = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209]))) = fU
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = fU
	ti = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = ti
	Fn9424(m, b+8048, b+1712, q)
	a = m.M
	kC = m.ExcPending
	if kC != 0 {
		goto a
	}
	tj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = tj
	tk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = tk
cB:
	tl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = tl
	tm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = tm
cC:
	tn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = tn
	to = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = to
	Fn10112(m, U, 0, b+1696)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = e
	if p != 72 {
		goto cD
	}
	if cJ == 0 {
		goto cE
	}
	t = base.I32_trunc_sat_f64_u(e)
cF:
	if 2147483646 < uint32(t) {
		goto aP
	}
	if base.F64_ne(e, base.F64_convert_i32_u(t)) != 0 {
		goto aP
	}
	xG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[139])))
	cV = base.I32_trunc_sat_f64_u(xG)
	bl = d + cV
	kD = *(*int32)(unsafe.Add(a, uint32(bl)))
	if uint32(kD) <= uint32(t) {
		goto S
	}
	kE = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	if uint32(kE) <= uint32(t) {
		goto S
	}
	kF = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	I = *(*int64)(unsafe.Add(a, uint32(d+kF+t<<3)))
	if I == 0 {
		goto S
	}
	if 18444492273895866367 < uint64(I) {
		goto cG
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638]))) = I
T:
	fW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = fW
	tH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[576]))) = tH
	if base.I32_wrap_i64(fW) != 0 {
		goto cH
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[216]))) = base.F64_convert_i32_u(cV)
	fX = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[217]))) = fX
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = fX
	tI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[216])))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = tI
	Fn9424(m, b+8048, b+1584, t)
	a = m.M
	kJ = m.ExcPending
	if kJ != 0 {
		goto a
	}
	tJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = tJ
	tK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[576]))) = tK
cH:
	tL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[577])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[572]))) = tL
	tM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[576])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = tM
U:
	tN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[572])))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = tN
	tO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[573])))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = tO
	Fn10112(m, U, 1, b+1568)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[576]))) = base.F64_convert_i32_u(U)
	fY = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = fY
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = fY
	tP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = tP
	tQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = tQ
	tR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[558])))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = tR
	tS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[559])))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = tS
	tT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[576])))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = tT
	Fn9870(m, b+8048, b+1552, b+1536, b+1520)
	a = m.M
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
	tU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = tU
	tV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = tV
cI:
	e = base.F64_add(e, float64(1))
	goto cr
bm:
	if fD == 0 {
		goto r
	}
	r0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = r0
	r1 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = r1
	jW = Fn10003(m, b+2272)
	a = m.M
	if jW != 0 {
		goto s
	}
	goto r
cs:
	se = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = se
	sf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = sf
	Fn9872(m, b+8048, b+2128)
	a = m.M
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	sg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = sg
	sh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = sh
	goto ct
aN:
	sk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[571])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = sk
	sl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[570])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = sl
	sm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = sm
	sn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = sn
	j5 = Fn10149(m, b+2112, b+2096)
	a = m.M
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
	if j5 != -1 {
		goto s
	}
	goto cu
Q:
	fS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639]))) = fS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638]))) = fS
	goto R
cv:
	kj = 2
	cL = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(cL<<1)+uint32(_consts[665]))))
	bj = cL * 12
	aC = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[666])))
	kk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[667])))
	if uint32(kk) <= uint32(aC) {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[666]))) = aC + cM
	kl = *(*int32)(unsafe.Add(a, _consts[668]))
	km = 72
	*(*uint8)(unsafe.Add(a, uint32(kl+int32(uint32(aC)>>4)))) = uint8(km)
	V = aC
cK:
	cN = 0
	ko = *(*int32)(unsafe.Add(a, _consts[35]))
	aD = ko + V
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = cN
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = kj
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = V + 16
	*(*int32)(unsafe.Add(a, uint32(aD))) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = e
	cO = base.F64_gt(e, float64(-1)) & base.F64_lt(e, float64(4.294967296e+09))
	if cO != 1 {
		goto cL
	}
	r = base.I32_trunc_sat_f64_u(e)
cM:
	if 2147483646 < uint32(r) {
		goto aQ
	}
	if base.F64_ne(e, base.F64_convert_i32_u(r)) != 0 {
		goto aQ
	}
	kp = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(kp) <= uint32(r) {
		goto V
	}
	kq = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(kq) <= uint32(r) {
		goto V
	}
	kr = *(*int32)(unsafe.Add(a, uint32(o)+4))
	G = *(*int64)(unsafe.Add(a, uint32(d+kr+r<<3)))
	if G == 0 {
		goto V
	}
	if 18444492273895866367 < uint64(G) {
		goto cN
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638]))) = G
W:
	fN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = fN
	sC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = sC
	if base.I32_wrap_i64(fN) != 0 {
		goto cO
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[218]))) = a4
	fO = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[219]))) = fO
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = fO
	sD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = sD
	Fn9424(m, b+8048, b+1472, r)
	a = m.M
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	sE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = sE
	sF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = sF
cO:
	sG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = sG
	sH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = sH
cP:
	sI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = sI
	sJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = sJ
	Fn10112(m, V, 0, b+1456)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = e
	if p != 72 {
		goto cQ
	}
	if cO == 0 {
		goto cR
	}
	s = base.I32_trunc_sat_f64_u(e)
cS:
	if 2147483646 < uint32(s) {
		goto aR
	}
	if base.F64_ne(e, base.F64_convert_i32_u(s)) != 0 {
		goto aR
	}
	xF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[139])))
	cR = base.I32_trunc_sat_f64_u(xF)
	bk = d + cR
	ku = *(*int32)(unsafe.Add(a, uint32(bk)))
	if uint32(ku) <= uint32(s) {
		goto X
	}
	kv = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	if uint32(kv) <= uint32(s) {
		goto X
	}
	kw = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	H = *(*int64)(unsafe.Add(a, uint32(d+kw+s<<3)))
	if H == 0 {
		goto X
	}
	if 18444492273895866367 < uint64(H) {
		goto cT
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638]))) = H
Y:
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = fQ
	s2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = s2
	if base.I32_wrap_i64(fQ) != 0 {
		goto cU
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[220]))) = base.F64_convert_i32_u(cR)
	fR = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[221]))) = fR
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = fR
	s3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = s3
	Fn9424(m, b+8048, b+1344, s)
	a = m.M
	kA = m.ExcPending
	if kA != 0 {
		goto a
	}
	s4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = s4
	s5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = s5
cU:
	s6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = s6
	s7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = s7
Z:
	s8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = s8
	s9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = s9
	cS = 1
	Fn10112(m, V, cS, b+1328)
	a = m.M
	bQ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = bQ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = base.F64_convert_i32_u(V)
	aE = Fn10049(m, an, 72)
	a = m.M
	aF = d + aE
	*(*int64)(unsafe.Add(a, uint32(aF)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = aE + 16
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(aF))) = cT
	ta = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ta
	tb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = tb
	Fn10109(m, aE, cT, b+1312)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF))) = cS
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[215]))) = base.F64_convert_i32_u(aE)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[214]))) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bQ
	tc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[558])))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = tc
	td = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[559])))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = td
	te = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = te
	Fn9301(m, b+8048, b+1296, b+1280)
	a = m.M
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
	tf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = tf
	tg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = tg
	goto cI
cw:
	kd = Fn10019(m, cH, 72)
	a = m.M
	U = kd
	goto cx
cy:
	if base.F64_gt(e, float64(0)) != 0 {
		goto cV
	}
	cK = 0
cW:
	q = cK
	goto cz
cV:
	cK = -1
	goto cW
aO:
	sq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = sq
	sr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = sr
	ss = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = ss
	st = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = st
	Fn9290(m, b+8048, b+1744, b+1728)
	a = m.M
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
	su = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = su
	sv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = sv
	goto cC
cA:
	if F&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[638]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(F)), float64(2.251799813685248e+15))
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639]))) = int64(uint64(F)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[638]))) = base.F64_convert_i32_u(base.I32_wrap_i64(F))
	goto R
cJ:
	kn = Fn10019(m, cM, 72)
	a = m.M
	V = kn
	goto cK
cL:
	if base.F64_gt(e, float64(0)) != 0 {
		goto cX
	}
	cP = 0
cY:
	r = cP
	goto cM
cX:
	cP = -1
	goto cY
V:
	fM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639]))) = fM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638]))) = fM
	goto W
aQ:
	sw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = sw
	sx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = sx
	sy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = sy
	sz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = sz
	Fn9290(m, b+8048, b+1504, b+1488)
	a = m.M
	ks = m.ExcPending
	if ks != 0 {
		goto a
	}
	sA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = sA
	sB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = sB
	goto cP
cN:
	if G&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[638]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(G)), float64(2.251799813685248e+15))
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639]))) = int64(uint64(G)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[638]))) = base.F64_convert_i32_u(base.I32_wrap_i64(G))
	goto W
X:
	fP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639]))) = fP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638]))) = fP
	goto Y
cQ:
	if p&-129 != 67 {
		goto cZ
	}
	sQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = sQ
	sR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = sR
	sS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = sS
	sT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = sT
	Fn9060(m, b+8048, b+1408, b+1392)
	a = m.M
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	sU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = sU
	sV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = sV
	goto Z
cR:
	if base.F64_gt(e, float64(0)) != 0 {
		goto c0
	}
	cQ = 0
c1:
	s = cQ
	goto cS
c0:
	cQ = -1
	goto c1
aR:
	sK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = sK
	sL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = sL
	sM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = sM
	sN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = sN
	Fn9878(m, b+8048, b+1376, b+1360)
	a = m.M
	kx = m.ExcPending
	if kx != 0 {
		goto a
	}
	sO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = sO
	sP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = sP
	goto Z
cT:
	if H&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[638]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(H)), float64(2.251799813685248e+15))
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639]))) = int64(uint64(H)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[638]))) = base.F64_convert_i32_u(base.I32_wrap_i64(H))
	goto Y
cZ:
	sW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = sW
	sX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = sX
	sY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = sY
	sZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = sZ
	Fn9878(m, b+8048, b+1440, b+1424)
	a = m.M
	kz = m.ExcPending
	if kz != 0 {
		goto a
	}
	s0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = s0
	s1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = s1
	goto Z
S:
	fV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639]))) = fV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638]))) = fV
	goto T
cD:
	if p&-129 != 67 {
		goto c2
	}
	tv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = tv
	tw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = tw
	tx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = tx
	ty = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = ty
	Fn9060(m, b+8048, b+1648, b+1632)
	a = m.M
	kH = m.ExcPending
	if kH != 0 {
		goto a
	}
	tz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[572]))) = tz
	tA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = tA
	goto U
cE:
	if base.F64_gt(e, float64(0)) != 0 {
		goto c3
	}
	cU = 0
c4:
	t = cU
	goto cF
c3:
	cU = -1
	goto c4
aP:
	tp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = tp
	tq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = tq
	tr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = tr
	ts = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ts
	Fn9878(m, b+8048, b+1616, b+1600)
	a = m.M
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
	tt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[572]))) = tt
	tu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = tu
	goto U
cG:
	if I&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[638]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(I)), float64(2.251799813685248e+15))
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639]))) = int64(uint64(I)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[638]))) = base.F64_convert_i32_u(base.I32_wrap_i64(I))
	goto T
c2:
	tB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = tB
	tC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = tC
	tD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = tD
	tE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = tE
	Fn9878(m, b+8048, b+1680, b+1664)
	a = m.M
	kI = m.ExcPending
	if kI != 0 {
		goto a
	}
	tF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[572]))) = tF
	tG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = tG
	goto U
v:
	f7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639]))) = f7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638]))) = f7
	goto w
u:
	t6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	if t6 != 0 {
		goto c5
	}
	xK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	if base.I32_trunc_sat_f64_u(xK) == 0 {
		i = ai
		goto at
	}
c5:
	Fn10117(m)
	a = m.M
	t7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = t7
	t8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = t8
	Fn9116(m, b+8048, b+2000)
	a = m.M
	kU = m.ExcPending
	if kU != 0 {
		goto a
	}
	i = ai
	goto at
bo:
	t0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = t0
	t1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = t1
	Fn9207(m, b+8048, b+2032)
	a = m.M
	kP = m.ExcPending
	if kP != 0 {
		goto a
	}
	t2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = t2
	t3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = t3
	xJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	bn = d + base.I32_trunc_sat_f64_u(xJ)
	kQ = *(*int32)(unsafe.Add(a, uint32(bn)))
	if uint32(kQ) < 3 {
		goto aa
	}
	kR = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	if uint32(kR) <= 2 {
		goto aa
	}
	kS = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	K = *(*int64)(unsafe.Add(a, uint32(d+kS)+16))
	if K == 0 {
		goto aa
	}
	if 18444492273895866367 < uint64(K) {
		goto c6
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[440]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[439]))) = K
ab:
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[440])))
	if 1 < uint64(f6+-1) {
		goto c7
	}
	hK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[439])))
	hL = float64(0)
	if base.F64_gt(hK, hL)|base.F64_lt(hK, hL) != 1 {
		aj = b + 5552
		W = g
		goto x
	}
	goto u
bp:
	if J&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[638]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(J)), float64(2.251799813685248e+15))
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639]))) = int64(uint64(J)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[638]))) = base.F64_convert_i32_u(base.I32_wrap_i64(J))
	goto w
aa:
	f5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[440]))) = f5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[439]))) = f5
	goto ab
c6:
	if K&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[440]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[439]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(K)), float64(2.251799813685248e+15))
		goto ab
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[440]))) = int64(uint64(K)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[439]))) = base.F64_convert_i32_u(base.I32_wrap_i64(K))
	goto ab
c7:
	cY = b + 5552
	if f6 == 0 {
		aj = cY
		W = g
		goto x
	}
	t4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[440])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = t4
	t5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[439])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = t5
	kT = Fn10003(m, b+2016)
	a = m.M
	if kT == 0 {
		aj = cY
		W = g
		goto x
	}
	goto u
au:
	uf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = uf
	ug = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = ug
	kX = Fn10129(m, b+1952, 2752, 9)
	a = m.M
	if kX == 0 {
		g = W
		goto t
	}
	goto y
br:
	if f4 == 0 {
		goto y
	}
	ud = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = ud
	ue = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = ue
	kW = Fn10003(m, b+1968)
	a = m.M
	if kW == 0 {
		goto y
	}
	goto au
bs:
	gc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[559])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[558])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = gd
	ge = 4682411004372451328
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[442]))) = ge
	gf = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[443]))) = gf
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = gd
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = gc
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = ge
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = gf
	Fn9303(m, b+8048, b+1936, b+1920, -378767545)
	a = m.M
	k6 = m.ExcPending
	if k6 != 0 {
		goto a
	}
	uq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = uq
	ur = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = ur
	k7 = 2
	c3 = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	c4 = int32(*(*uint16)(unsafe.Add(a, uint32(c3<<1)+uint32(_consts[665]))))
	bq = c3 * 12
	aK = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[666])))
	k8 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[667])))
	if uint32(k8) <= uint32(aK) {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[666]))) = aK + c4
	k9 = *(*int32)(unsafe.Add(a, _consts[668]))
	la = 72
	*(*uint8)(unsafe.Add(a, uint32(k9+int32(uint32(aK)>>4)))) = uint8(la)
	Y = aK
c9:
	c5 = 0
	lc = *(*int32)(unsafe.Add(a, _consts[35]))
	aL = lc + Y
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = c5
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = k7
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = Y + 16
	*(*int32)(unsafe.Add(a, uint32(aL))) = c5
	us = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = us
	ut = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = ut
	Fn10109(m, Y, 0, b+1904)
	a = m.M
	c6 = d + Y
	*(*int64)(unsafe.Add(a, uint32(c6)+24)) = -2190227162529792
	*(*int32)(unsafe.Add(a, uint32(c6))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = base.F64_convert_i32_u(Y)
	gg = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[572]))) = gg
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = gg
	uu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = uu
	uv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = uv
	uw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[558])))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = uw
	ux = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[559])))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = ux
	uy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[573])))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = uy
	Fn9870(m, b+8048, b+1888, b+1872, b+1856)
	a = m.M
	ld = m.ExcPending
	if ld != 0 {
		goto a
	}
	uz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = uz
	uA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = uA
	g = W
	goto t
bt:
	k3 = Fn10019(m, c0, 72)
	a = m.M
	X = k3
	goto bu
c8:
	lb = Fn10019(m, c4, 72)
	a = m.M
	Y = lb
	goto c9
h:
	gu = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639]))) = gu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638]))) = gu
	goto i
ap:
	uL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[571])))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = uL
	uM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[570])))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = uM
	Fn9207(m, b+5856, b+1200)
	a = m.M
	ll = m.ExcPending
	if ll != 0 {
		goto a
	}
	uN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[569]))) = uN
	uO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[568]))) = uO
	uP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[570])))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = uP
	uQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[571])))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = uQ
	Fn9207(m, b+8048, b+1184)
	a = m.M
	lm = m.ExcPending
	if lm != 0 {
		goto a
	}
	uR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = uR
	uS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = uS
	da = base.B2i32(gp == 0) | base.B2i32(c7 != 0)
	gG = bV
	goto a4
an:
	if u&-129 != 67 {
		goto da
	}
	gq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429]))) = gq
	uF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[565])))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = uF
	uG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[564])))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = uG
	gr = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[428]))) = gr
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = gr
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = gq
	Fn9060(m, b+5840, b+1136, b+1120)
	a = m.M
	lj = m.ExcPending
	if lj != 0 {
		goto a
	}
	bX = bW
	goto aq
aZ:
	if L&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[638]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(L)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639]))) = int64(uint64(L)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[638]))) = base.F64_convert_i32_u(base.I32_wrap_i64(L))
	goto i
da:
	gs = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432]))) = gs
	gt = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[433]))) = gt
	uH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[565])))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = uH
	uI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[564])))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = uI
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = gs
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = gt
	Fn9878(m, b+8048, b+1168, b+1152)
	a = m.M
	lk = m.ExcPending
	if lk != 0 {
		goto a
	}
	uJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = uJ
	uK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = uK
	bX = bW
	goto aq
j:
	gD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639]))) = gD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638]))) = gD
	goto k
a1:
	if u&-129 != 67 {
		goto db
	}
	gz = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434]))) = gz
	gA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435]))) = gA
	uX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[565])))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = uX
	uY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[564])))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = uY
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = gz
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = gA
	Fn9060(m, b+8048, b+1072, b+1056)
	a = m.M
	lr = m.ExcPending
	if lr != 0 {
		goto a
	}
	uZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = uZ
	u0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = u0
	goto ar
a2:
	if N&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[638]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(N)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639]))) = int64(uint64(N)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[638]))) = base.F64_convert_i32_u(base.I32_wrap_i64(N))
	goto k
db:
	gB = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = gB
	gC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = gC
	u1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[565])))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = u1
	u2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[564])))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = u2
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = gB
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = gC
	Fn9878(m, b+8048, b+1104, b+1088)
	a = m.M
	ls = m.ExcPending
	if ls != 0 {
		goto a
	}
	u3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = u3
	u4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = u4
	goto ar
l:
	hl = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639]))) = hl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638]))) = hl
	goto m
ac:
	wn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[572])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = wn
	wo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[573])))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = wo
	Fn10112(m, aa, 0, b+512)
	a = m.M
	wp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = wp
	wq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[576]))) = wq
	wr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = wr
	ws = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ws
	Fn10157(m, b+8048, b+496, 261248, 4317216)
	a = m.M
	mA = m.ExcPending
	if mA != 0 {
		goto a
	}
	hg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[581]))) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = hh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[579]))) = hg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = hh
	hi = int64(*(*uint8)(unsafe.Add(a, uint32(am)+144)))
	xT = *(*float64)(unsafe.Add(a, uint32(am)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = xT
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = hi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = hi
	wt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = wt
	Fn10157(m, b+5632, b+480, 128816, 4317288)
	a = m.M
	mB = m.ExcPending
	if mB != 0 {
		goto a
	}
	wu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = wu
	wv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = wv
	Fn10157(m, b+5616, b+464, 183536, 4317360)
	a = m.M
	mC = m.ExcPending
	if mC != 0 {
		goto a
	}
	hj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[584]))) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[585]))) = hk
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = hk
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = hj
	ww = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ww
	wx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = wx
	wy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[568])))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = wy
	wz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[569])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = wz
	Fn9870(m, b+5584, b+448, b+432, b+416)
	a = m.M
	mD = m.ExcPending
	if mD != 0 {
		goto a
	}
	wA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = wA
	wB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = wB
	wC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[580])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = wC
	wD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[581])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = wD
	wE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[590])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = wE
	wF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[591])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = wF
	Fn6215(m, b+5136, l1, b+400, b+384, b+368)
	a = m.M
	mE = m.ExcPending
	if mE != 0 {
		goto a
	}
	wG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[539])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = wG
	wH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[538])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = wH
	dx = 1
	Fn10112(m, aa, dx, b+352)
	a = m.M
	bZ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[589]))) = bZ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[588]))) = base.F64_convert_i32_u(aa)
	aW = Fn10049(m, an, 72)
	a = m.M
	aX = d + aW
	*(*int64)(unsafe.Add(a, uint32(aX)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = aW + 16
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(aX))) = dy
	wI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[589])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = wI
	wJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[588])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = wJ
	Fn10109(m, aW, dy, b+336)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aX))) = dx
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[312]))) = base.F64_convert_i32_u(aW)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[313]))) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bZ
	wK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = wK
	wL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = wL
	wM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[312])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = wM
	Fn9301(m, b+8048, b+320, b+304)
	a = m.M
	mF = m.ExcPending
	if mF != 0 {
		goto a
	}
	wN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = wN
	wO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = wO
	f = j
	goto b
c:
	he = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = he
	wj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[576]))) = wj
	if base.I32_wrap_i64(he) != 0 {
		goto dc
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[533]))) = base.F64_convert_i32_u(dk)
	hf = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[532]))) = hf
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = hf
	wk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[533])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = wk
	Fn9424(m, b+5712, b+528, 0)
	a = m.M
	mz = m.ExcPending
	if mz != 0 {
		goto a
	}
dc:
	wl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[577])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[572]))) = wl
	wm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[576])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = wm
	goto ac
ad:
	hd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639]))) = hd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638]))) = hd
	goto c
a7:
	vF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = vF
	vG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = vG
	Fn10157(m, b+5776, b+288, 261248, 4317432)
	a = m.M
	lZ = m.ExcPending
	if lZ != 0 {
		goto a
	}
	gV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = gV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = gW
	vH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = vH
	gX = gW & 4294967295
	if gX == 72 {
		goto dd
	}
	vI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = vI
	vJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = vJ
	Fn9115(m, b+8048, b+272)
	a = m.M
	l7 = m.ExcPending
	if l7 != 0 {
		goto a
	}
	gY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = gZ
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gZ
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gY
	Fn10116(m, b+256)
	a = m.M
dd:
	g0 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	xP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[558])))
	xQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	dl = base.I32_trunc_sat_f64_u(xQ)
	bx = d + dl
	hO = *(*float64)(unsafe.Add(a, uint32(l6)))
	h = 0
ae:
	if gX != 72 {
		goto de
	}
	dm = *(*int32)(unsafe.Add(a, uint32(bx)))
	if dm <= h {
		goto af
	}
	if uint32(dm) <= uint32(h) {
		goto ag
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	if uint32(l8) <= uint32(h) {
		goto ag
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	Q = *(*int64)(unsafe.Add(a, uint32(d+l9+h<<3)))
	if Q == 0 {
		goto ag
	}
	if 18444492273895866367 < uint64(Q) {
		goto df
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638]))) = Q
ah:
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[581]))) = g4
	vR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = vR
	if base.I32_wrap_i64(g4) != 0 {
		goto dg
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[316]))) = base.F64_convert_i32_u(dl)
	g5 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[317]))) = g5
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g5
	vS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = vS
	Fn9424(m, b+8048, b+192, h)
	a = m.M
	mg = m.ExcPending
	if mg != 0 {
		goto a
	}
	vT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[581]))) = vT
	vU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = vU
dg:
	ak = b + 5696
	ab = h + 1
ai:
	g6 = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(ak)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[576]))) = g7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = g7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[572]))) = g6
	if 1 < uint64(g0+-1) {
		goto dh
	}
	hR = float64(0)
	if base.F64_gt(hO, hR)|base.F64_lt(hO, hR) == 1 {
		goto aS
	}
aj:
	mj = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(xP))+12))
	if mj == 0 {
		goto di
	}
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[559])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[579]))) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[558])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g9
	ha = 4682411004372451328
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[318]))) = ha
	hb = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319]))) = hb
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g9
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g8
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ha
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hb
	Fn9303(m, b+8048, b+144, b+128, -378767545)
	a = m.M
	mk = m.ExcPending
	if mk != 0 {
		goto a
	}
	vZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = vZ
	v0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = v0
	ml = 2
	do = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	dp = int32(*(*uint16)(unsafe.Add(a, uint32(do<<1)+uint32(_consts[665]))))
	bz = do * 12
	aQ = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[666])))
	mm = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[667])))
	if uint32(mm) <= uint32(aQ) {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[666]))) = aQ + dp
	mn = *(*int32)(unsafe.Add(a, _consts[668]))
	mo = 72
	*(*uint8)(unsafe.Add(a, uint32(mn+int32(uint32(aQ)>>4)))) = uint8(mo)
	ac = aQ
dk:
	dq = 0
	mq = *(*int32)(unsafe.Add(a, _consts[35]))
	aR = mq + ac
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = dq
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = ml
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = ac + 16
	*(*int32)(unsafe.Add(a, uint32(aR))) = dq
	v1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[577])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = v1
	v2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[576])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = v2
	Fn10109(m, ac, 0, b+112)
	a = m.M
	dr = d + ac
	*(*int64)(unsafe.Add(a, uint32(dr)+24)) = -2190227162529792
	*(*int32)(unsafe.Add(a, uint32(dr))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = base.F64_convert_i32_u(ac)
	hc = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = hc
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hc
	v3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = v3
	v4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v4
	v5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[558])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v5
	v6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[559])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v6
	v7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = v7
	Fn9870(m, b+8048, b+96, b+80, b+64)
	a = m.M
	mr = m.ExcPending
	if mr != 0 {
		goto a
	}
	v8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[581]))) = v8
	v9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = v9
	h = ab
	goto ae
a8:
	lN = 2
	dg = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	dh = int32(*(*uint16)(unsafe.Add(a, uint32(dg<<1)+uint32(_consts[665]))))
	bv = dg * 12
	aO = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[666])))
	lO = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[667])))
	if uint32(lO) <= uint32(aO) {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[666]))) = aO + dh
	lP = *(*int32)(unsafe.Add(a, _consts[668]))
	lQ = 72
	*(*uint8)(unsafe.Add(a, uint32(lP+int32(uint32(aO)>>4)))) = uint8(lQ)
	aa = aO
dm:
	di = 0
	lS = *(*int32)(unsafe.Add(a, _consts[35]))
	aP = lS + aa
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = di
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = lN
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = aa + 16
	*(*int32)(unsafe.Add(a, uint32(aP))) = di
	vv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = vv
	vw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = vw
	Fn10157(m, b+5744, b+608, 261248, 4317144)
	a = m.M
	lT = m.ExcPending
	if lT != 0 {
		goto a
	}
	dj = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	if dj != 72 {
		goto dn
	}
	xO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	dk = base.I32_trunc_sat_f64_u(xO)
	bw = d + dk
	lU = *(*int32)(unsafe.Add(a, uint32(bw)))
	if lU == 0 {
		goto ad
	}
	lV = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	if lV == 0 {
		goto ad
	}
	lW = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	P = *(*int64)(unsafe.Add(a, uint32(d+lW)))
	if P == 0 {
		goto ad
	}
	if 18444492273895866367 < uint64(P) {
		goto do
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638]))) = P
	goto c
a9:
	lF = Fn10019(m, dc, 72)
	a = m.M
	Z = lF
	goto ba
bb:
	if de&-129 != 67 {
		goto dp
	}
	gN = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = gN
	vp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[580])))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = vp
	vq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[581])))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = vq
	gO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = gO
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = gO
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = gN
	Fn9060(m, b+5680, b+880, b+864)
	a = m.M
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
	goto as
bc:
	if O&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[638]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(O)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639]))) = int64(uint64(O)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[638]))) = base.F64_convert_i32_u(base.I32_wrap_i64(O))
	goto m
dp:
	gP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[307]))) = gP
	gQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[308]))) = gQ
	vr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[580])))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = vr
	vs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[581])))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = vs
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = gP
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = gQ
	Fn9878(m, b+8048, b+912, b+896)
	a = m.M
	lM = m.ExcPending
	if lM != 0 {
		goto a
	}
	vt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[579]))) = vt
	vu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = vu
	goto as
dl:
	lR = Fn10019(m, dh, 72)
	a = m.M
	aa = lR
	goto dm
dn:
	if dj&-129 != 67 {
		goto dq
	}
	gR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[536]))) = gR
	gS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[537]))) = gS
	vx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = vx
	vy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = vy
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = gR
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = gS
	Fn9060(m, b+8048, b+560, b+544)
	a = m.M
	lX = m.ExcPending
	if lX != 0 {
		goto a
	}
	vz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[572]))) = vz
	vA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = vA
	goto ac
do:
	if P&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[638]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(P)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639]))) = int64(uint64(P)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[638]))) = base.F64_convert_i32_u(base.I32_wrap_i64(P))
	goto c
dq:
	gT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[540]))) = gT
	gU = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[541]))) = gU
	vB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = vB
	vC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = vC
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = gT
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = gU
	Fn9878(m, b+8048, b+592, b+576)
	a = m.M
	lY = m.ExcPending
	if lY != 0 {
		goto a
	}
	vD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[572]))) = vD
	vE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = vE
	goto ac
ag:
	g3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639]))) = g3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638]))) = g3
	goto ah
af:
	vO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	if vO != 0 {
		goto dr
	}
	xS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	if base.I32_trunc_sat_f64_u(xS) == 0 {
		f = j
		goto b
	}
dr:
	Fn10117(m)
	a = m.M
	vP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = vP
	vQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = vQ
	Fn9116(m, b+8048, b+208)
	a = m.M
	mf = m.ExcPending
	if mf != 0 {
		goto a
	}
	f = j
	goto b
de:
	vK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = vK
	vL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = vL
	Fn9207(m, b+5552, b+240)
	a = m.M
	ma = m.ExcPending
	if ma != 0 {
		goto a
	}
	xR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	by = d + base.I32_trunc_sat_f64_u(xR)
	mb = *(*int32)(unsafe.Add(a, uint32(by)))
	if uint32(mb) < 3 {
		goto ak
	}
	mc = *(*int32)(unsafe.Add(a, uint32(by)+8))
	if uint32(mc) <= 2 {
		goto ak
	}
	md = *(*int32)(unsafe.Add(a, uint32(by)+4))
	R = *(*int64)(unsafe.Add(a, uint32(d+md)+16))
	if R == 0 {
		goto ak
	}
	if 18444492273895866367 < uint64(R) {
		goto ds
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[321]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320]))) = R
al:
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[321])))
	if 1 < uint64(g2+-1) {
		goto dt
	}
	hP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	hQ = float64(0)
	if base.F64_gt(hP, hQ)|base.F64_lt(hP, hQ) != 1 {
		ak = b + 5552
		ab = h
		goto ai
	}
	goto af
df:
	if Q&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[638]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(Q)), float64(2.251799813685248e+15))
		goto ah
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639]))) = int64(uint64(Q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[638]))) = base.F64_convert_i32_u(base.I32_wrap_i64(Q))
	goto ah
ak:
	g1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[321]))) = g1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320]))) = g1
	goto al
ds:
	if R&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[321]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[320]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(R)), float64(2.251799813685248e+15))
		goto al
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[321]))) = int64(uint64(R)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[320]))) = base.F64_convert_i32_u(base.I32_wrap_i64(R))
	goto al
dt:
	dn = b + 5552
	if g2 == 0 {
		ak = dn
		ab = h
		goto ai
	}
	vM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[321])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = vM
	vN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = vN
	me = Fn10003(m, b+224)
	a = m.M
	if me == 0 {
		ak = dn
		ab = h
		goto ai
	}
	goto af
aS:
	vX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[577])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = vX
	vY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[576])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = vY
	mi = Fn10129(m, b+160, 2752, 9)
	a = m.M
	if mi == 0 {
		h = ab
		goto ae
	}
	goto aj
dh:
	if g0 == 0 {
		goto aj
	}
	vV = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = vV
	vW = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = vW
	mh = Fn10003(m, b+176)
	a = m.M
	if mh == 0 {
		goto aj
	}
	goto aS
di:
	ms = 2
	ds = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(ds<<1)+uint32(_consts[665]))))
	bA = ds * 12
	aS = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[666])))
	mt = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[667])))
	if uint32(mt) <= uint32(aS) {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[666]))) = aS + dt
	mu = *(*int32)(unsafe.Add(a, _consts[668]))
	mv = 72
	*(*uint8)(unsafe.Add(a, uint32(mu+int32(uint32(aS)>>4)))) = uint8(mv)
	ad = aS
dv:
	du = 0
	mx = *(*int32)(unsafe.Add(a, _consts[35]))
	aT = mx + ad
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = du
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = ms
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = ad + 16
	*(*int32)(unsafe.Add(a, uint32(aT))) = du
	wa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[577])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = wa
	wb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[576])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = wb
	bB = 0
	Fn10109(m, ad, bB, b+48)
	a = m.M
	dv = d + ad
	*(*int64)(unsafe.Add(a, uint32(dv)+24)) = -2190227162529792
	*(*int32)(unsafe.Add(a, uint32(dv))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = base.F64_convert_i32_u(ad)
	bY = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[579]))) = bY
	aU = Fn10049(m, an, 72)
	a = m.M
	aV = d + aU
	*(*int64)(unsafe.Add(a, uint32(aV)+8)) = 2
	dw = 16
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = aU + dw
	*(*int32)(unsafe.Add(a, uint32(aV))) = bB
	wc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[579])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = wc
	wd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[578])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = wd
	Fn10109(m, aU, bB, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aV))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[545]))) = base.F64_convert_i32_u(aU)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bY
	we = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[558])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = we
	wf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[559])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = wf
	wg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[545])))
	*(*int64)(unsafe.Add(a, uint32(b))) = wg
	Fn9301(m, b+8048, b+dw, b)
	a = m.M
	my = m.ExcPending
	if my != 0 {
		goto a
	}
	wh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[581]))) = wh
	wi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = wi
	h = ab
	goto ae
dj:
	mp = Fn10019(m, dp, 72)
	a = m.M
	ac = mp
	goto dk
du:
	mw = Fn10019(m, dt, 72)
	a = m.M
	ad = mw
	goto dv
}
func Fn8943(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4678436269838041088
	return
}
