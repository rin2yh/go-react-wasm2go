package p10

import (
	base "github.com/rin2yh/goreact/internal/engineserver/base"
	_ "github.com/rin2yh/goreact/internal/engineserver/p9"
	"unsafe"
)

func Fn144(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var gg, b, gh, gi, aC, aD, W, u, gj, gk, gl, gm, c, gn, v, aE int32
	var aF, gp, aG, gq, aH, X, gr, gs, aI, gt, aJ, e, aK, gu, aL, gv int32
	var h, d, gw, aM, gx, aN, aO, gy, gz, gA, aP, gB, aQ, gC, gD, aR int32
	var gE, aS, aT, gF, gG, gH, aU, gI, aV, gJ, gK, aW, gL, aX, aY, gM int32
	var gN, gO, aZ, gP, a0, gQ, gR, a1, gS, a2, a3, gT, gU, a4, a5, gV int32
	var a6, gW, gX, a7, gY, a8, a9, gZ, g0, g1, ba, g2, bb, g3, g4, bc int32
	var g5, bd, be, g6, g7, g8, bf, g9, bg, ha, hb, bh, hc, bi, bj, hd int32
	var he, hf, hg, bk, hh, bl, bm, hi, hj, hk, hl, bn, hm, bo, bp, hn int32
	var ho, hp, hq, hr, hs, ht, bq, hu, br, bs, hv, hw, hx, hy, bt, hz int32
	var bu, bv, hA, hB, hC, hD, bw, hE, bx, by, hF, hG, hH, hI, hJ, bz int32
	var hK, bA, bB, hL, hM, hN, hO, bC, hP, bD, bE, hQ, hR, hS, hT, hU int32
	var bF, hV, bG, bH, hW, hX, bI, bJ, hY, bK, bL, bM, hZ, bN, bO, bP int32
	var h0, bQ, bR, bS, h1, bT, bU, h2, bV, bW, Y, w, h3, h4, h5, h6 int32
	var x, h7, h8, y, bX, bY, bZ, j, h9, ia, b0, ib, ic, k, id, q int32
	var Z, b1, aa, ie, ig, ih, ab, ac, ad, ii, ij, b2, b3, ik, il, b4 int32
	var im, b5, b6, in, io, ip, iq, b7, ir, b8, b9, is, it, iu, ca, cb int32
	var ae, z, iv, iw, ix, iy, A, iz, iA, B, cc, cd, ce, iB, cf, iC int32
	var cg, ch, iD, iE, iF, ci, iG, cj, iH, iI, ck, cl, af, C, iJ, iK int32
	var iL, iM, D, iN, iO, E, cm, cn, co, iP, iQ, iR, cp, cq, iS, cr int32
	var iT, iU, iV, cs, ct, iW, cu, iX, iY, cv, cw, iZ, cx, i0, i1, i2 int32
	var cy, i3, cz, i4, cA, cB, ag, F, i5, i6, i7, i8, G, i9, ja, H int32
	var cC, cD, cE, jb, jc, jd, je, jf, jg, jh, ji, jj, jk, jl, jm, cF int32
	var jn, cG, cH, jo, jp, jq, cI, cJ, ah, I, jr, js, jt, ju, J, jv int32
	var jw, K, cK, cL, cM, L, cN, jx, cO, jy, jz, l, jA, r, ai, cP int32
	var aj, jB, jC, jD, ak, al, am, jE, jF, cQ, cR, jG, jH, cS, jI, cT int32
	var cU, jJ, jK, jL, jM, jN, jO, cV, jP, cW, cX, jQ, jR, jS, jT, cY int32
	var jU, cZ, c0, jV, jW, jX, c1, p, jY, jZ, g, c2, an, j0, j1, j2 int32
	var c3, c4, c5, c6, ao, j3, ap, aq, j4, j5, s, c7, c8, j6, c9, j7 int32
	var j8, j9, da, ka, db, dc, kb, kc, kd, dd, ke, de, kf, df, kg, dg int32
	var kh, dh, ki, di, kj, dj, kk, dk, dl, kl, dm, dn, ar, N, km, kn int32
	var ko, kp, O, kq, kr, P, do, dp, dq, i, ks, kt, ku, dr, kv, kw int32
	var n, kx, t, as, ds, at, ky, kz, kA, au, av, aw, kB, kC, dt, du int32
	var kD, kE, kF, kG, kH, kI, kJ, kK, kL, kM, kN, kO, kP, dv, dw, ax int32
	var Q, kQ, kR, kS, kT, R, kU, kV, S, dx, dy, dz, kW, kX, dA, kY int32
	var dB, kZ, k0, k1, k2, dC, dD, k3, dE, k4, k5, dF, dG, k6, dH, k7 int32
	var k8, k9, dI, la, dJ, lb, lc, ld, dK, le, dL, lf, lg, lh, dM, li int32
	var dN, lj, lk, dO, dP, ll, dQ, lm, ln, lo, dR, lp, dS, lq, lr, ls int32
	var lt, dT, lu, dU, lv, lw, lx, dV, ly, dW, lz, lA, lB, lC, dX, lD int32
	var dY, lE, lF, lG, dZ, lH, d0, lI, lJ, lK, d1, lL, d2, lM, lN, lO int32
	var d3, lP, d4, lQ, lR, lS, d5, lT, d6, lU, lV, d7, d8, lW, d9, lX int32
	var lY, lZ, ea, l3, eb, l4, l5, l6, ec, l7, ed, l8, l9, ma, ee, mb int32
	var ef, mc, md, me, eg, mf, eh, mg, mh, mi, ei, mj, ej, mk, ml, mm int32
	var ek, mn, el, mo, mp, mq, em, mr, en, ms, mt, mu, eo, mv, ep, mw int32
	var mx, my, eq, mz, er, mA, mB, mC, es, mD, et, mE, mF, mG, eu, mH int32
	var ev, mI, mJ, mK, ew, mL, ex, mM, mN, mO, ey, mP, ez, mQ, mR, mS int32
	var eA, mT, eB, mU, mV, mW, mX, mY, mZ, m0, m1, m2, m3, m4, m5, m6 int32
	var m7, m8, m9, na, nb, nc, nd, ne, nf, ng, nh, ni, nj, nk, nl, nm int32
	var nn, no, np, nq, nr, ns, nt, nu, nv int32
	var f, eC, nw, nx, ny, nz, nA, nB, nC, nD, nE, nF, nG, nH, nI, nJ int64
	var eD, eE, eF, nK, nL, eG, eH, eI, nM, nN, eJ, eK, eL, eM, eN, eO int64
	var eP, eQ, eR, nO, nP, eS, eT, eU, nQ, nR, eV, eW, eX, nS, nT, eY int64
	var eZ, e0, e1, e2, nU, nV, e3, e4, e5, nW, nX, e6, e7, e8, e9, fa int64
	var nY, nZ, n0, n1, fb, fc, n2, fd, n3, n4, n5, fe, n6, n7, n8, n9 int64
	var ay, oa, ob, oc, ff, fg, fh, od, oe, of, og, oh, oi, oj, ok, ol int64
	var fi, fj, om, on, oo, op, oq, or, os, ot, ou, ov, fk, fl, ow, ox int64
	var oy, oz, oA, oB, oC, oD, oE, oF, fm, oG, fn, fo, oH, oI, fp, fq int64
	var fr, fs, oJ, oK, ft, oL, oM, oN, fu, fv, oO, oP, oQ, oR, oS, oT int64
	var oU, oV, fw, fx, fy, fz, oW, oX, oY, oZ, o0, o1, fA, fB, o2, o3 int64
	var fC, fD, T, o4, o5, o6, o7, fE, fF, o8, o9, pa, pb, pc, pd, pe int64
	var pf, U, fG, fH, pg, fI, ph, pi, pj, pk, az, pl, pm, fJ, pn, fK int64
	var po, pp, fL, V, fM, fN, pq, pr, ps, pt, fO, pu, pv, pw, fP, o int64
	var fQ, fR, px, py, pz, pA, pB, fS, pC, pD, pE, pF, pG, pH, aA, pI int64
	var pJ, pK, pL, pM, fT, fU, pN, fV, pO, pP, pQ, pR, pS, pT, pU, pV int64
	var pW, pX, pY, pZ, p0, p1, p2, p3, p4, p5, p6, p7, p8, p9, qa, qb int64
	var qc, qd, qe, qf, qg, qh, qi, qj, qk, ql, qm, qn, qo, qp, qq, qr int64
	var qs, qt, qu, qv, qw, qx, qy, qz, qA, qB, qC, qD, qE, qF, qG, qH int64
	var qI, qJ, qK, qL, qM, qN, qO, fW, fX, fY, fZ, f0, f1, f2, qP, qQ int64
	var qR, qS, qT, qU, qV, qW, qX, f3, qY, qZ, q0, q1, q2, q3, q4, q5 int64
	var q6, q7, q8, q9, ra, rb, rc, rd, re, rf, rg, rh, ri, rj, rk, rl int64
	var rm, rn, ro, rp, rq, rr, rs, rt, ru, rv, rw, rx, ry, rz, rA, rB int64
	var rC, rD, rE, rF, rG, rH, rI, rJ, rK, rL, rM, rN, rO, rP, rQ, rR int64
	var rS, rT, rU, rV, rW, f4, rX, rY, rZ, r0, r1, r2, r3, r4, r5, r6 int64
	var r7, r8, r9, sa, sb, sc, sd, se, sf, sg, sh, f5, si, sj, sk, sl int64
	var sm, sn, so, sp, sq, sr, ss, st, su, sv, sw, sx, sy, sz, sA, sB int64
	var sC, sD, sE, sF, sG, sH, sI, sJ, sK, sL, sM, sN, sO, sP, sQ, sR int64
	var sS, sT, sU, sV, sW, sX, sY, sZ, s0, s1, s2, s3, s4, s5, s6, s7 int64
	var s8, s9, ta, tb, tc, td, te, tf, tg, th, ti, tj, tk, tl, tm, tn int64
	var to, tp, tq, tr, ts, tt, tu, tv, tw, tx, ty, tz, tA, tB, tC, tD int64
	var tE, tF, tG, tH, tI, tJ, tK, tL, tM, tN, tO, tP, tQ, tR, tS, tT int64
	var tU, tV, tW, tX, tY, tZ, t0, t1, t2, t3, t4, t5, t6, t7, t8, t9 int64
	var ua, ub, uc, ud, ue, uf, ug, uh, ui, uj, uk, ul, um, un, uo, up int64
	var uq, ur, us, ut, uu, uv, uw, ux, uy, uz, uA, uB, uC, uD, uE, uF int64
	var uG, uH, uI, uJ, uK, uL, uM, uN, uO, uP, uQ, uR, uS, uT, uU, uV int64
	var uW, f6, f7, uX, uY, f8 int64
	var uZ, u0, u1, u2, u3, u4, u5, u6, f9, ga, u7, u8, u9, va, vb, vc float64
	var vd, ve, vf, vg, vh, vi, vj, vk, vl, vm, vn, vo, gb, aB, gc, gd float64
	var vp, ge, gf, vq, vr, vs, vt, vu, vv float64
	gg = m.G0
	b = gg - 7360
	m.G0 = b
	if 33030144 <= uint32(b+3248) {
		goto r
	}
	gh = *(*int32)(unsafe.Add(a, _consts[10]))
	if uint32(gh-(b+3248)) < 131073 {
		goto r
	}
	Fn390(m, b+3248)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
r:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = f
	aC = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(aC<<1)+uint32(_consts[1]))))
	W = aC * 12
	u = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[2])))
	gj = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[3])))
	if uint32(gj) <= uint32(u) {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[2]))) = u + aD
	gk = *(*int32)(unsafe.Add(a, _consts[4]))
	gl = 37
	*(*uint8)(unsafe.Add(a, uint32(gk+int32(uint32(u)>>4)))) = uint8(gl)
	c = u
E:
	gn = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(gn+c))) = 0
	v = c + 32
	aE = 0
F:
	aF = 0
	gp = *(*int32)(unsafe.Add(a, _consts[5]))
	aG = gp + v
	*(*uint8)(unsafe.Add(a, uint32(aG+-16))) = uint8(aF)
	eC = 0
	*(*int64)(unsafe.Add(a, uint32(aG+-24))) = eC
	gq = *(*int32)(unsafe.Add(a, _consts[5]))
	aH = gq + v
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(aF)
	*(*int64)(unsafe.Add(a, uint32(aH+-8))) = eC
	X = aE + 2
	if 22 != X {
		v = v + 32
		aE = X
		goto F
	}
	gr = 0
	gs = *(*int32)(unsafe.Add(a, _consts[5]))
	aI = gs + c + X<<4
	*(*int64)(unsafe.Add(a, uint32(aI)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(aI)+16)) = uint8(gr)
	gt = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(gt+c)+4)) = 23
	aJ = 0
	e = *(*int32)(unsafe.Add(a, _consts[6]))
	aK = Fn1738(m, aJ, 6)
	a = m.M
	gu = *(*int32)(unsafe.Add(a, _consts[5]))
	aL = aK + gu
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(aL))) = e + 18
	gv = 0
	h = *(*int32)(unsafe.Add(a, _consts[5]))
	d = c + h
	gw = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+80)) = uint8(gw)
	*(*float64)(unsafe.Add(a, uint32(d)+72)) = base.F64_convert_i32_u(aK)
	aM = *(*int32)(unsafe.Add(a, _consts[7]))
	if aM == gv {
		goto s
	}
	if uint32(c) < uint32(aM) {
		goto G
	}
	gx = *(*int32)(unsafe.Add(a, _consts[9]))
	aN = int32(uint32(c) >> 5)
	aO = gx + aN&134217472 + aN&224
	nw = *(*int64)(unsafe.Add(a, uint32(aO)))
	nx = *(*int64)(unsafe.Add(a, uint32(aO)+16))
	if nw&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(nx^-1) == 0 {
		goto s
	}
G:
	gy = *(*int32)(unsafe.Add(a, _consts[8]))
	gz = 1
	*(*uint8)(unsafe.Add(a, uint32(gy+int32(uint32(c)>>9)))) = uint8(gz)
s:
	gA = 0
	aP = Fn1738(m, gA, 6)
	a = m.M
	gB = *(*int32)(unsafe.Add(a, _consts[5]))
	aQ = aP + gB
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(aQ))) = e + 21
	gC = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+176)) = uint8(gC)
	*(*float64)(unsafe.Add(a, uint32(d)+168)) = base.F64_convert_i32_u(aP)
	gD = 0
	aR = *(*int32)(unsafe.Add(a, _consts[7]))
	if aR == gD {
		goto t
	}
	if uint32(c) < uint32(aR) {
		goto H
	}
	gE = *(*int32)(unsafe.Add(a, _consts[9]))
	aS = int32(uint32(c) >> 5)
	aT = gE + aS&134217472 + aS&224
	ny = *(*int64)(unsafe.Add(a, uint32(aT)))
	nz = *(*int64)(unsafe.Add(a, uint32(aT)+16))
	if ny&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(nz^-1) == 0 {
		goto t
	}
H:
	gF = *(*int32)(unsafe.Add(a, _consts[8]))
	gG = 1
	*(*uint8)(unsafe.Add(a, uint32(gF+int32(uint32(c)>>9)))) = uint8(gG)
t:
	gH = 0
	aU = Fn1738(m, gH, 6)
	a = m.M
	gI = *(*int32)(unsafe.Add(a, _consts[5]))
	aV = aU + gI
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(aV))) = e + 28
	gJ = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+112)) = uint8(gJ)
	*(*float64)(unsafe.Add(a, uint32(d)+104)) = base.F64_convert_i32_u(aU)
	gK = 0
	aW = *(*int32)(unsafe.Add(a, _consts[7]))
	if aW == gK {
		goto u
	}
	if uint32(c) < uint32(aW) {
		goto I
	}
	gL = *(*int32)(unsafe.Add(a, _consts[9]))
	aX = int32(uint32(c) >> 5)
	aY = gL + aX&134217472 + aX&224
	nA = *(*int64)(unsafe.Add(a, uint32(aY)))
	nB = *(*int64)(unsafe.Add(a, uint32(aY)+16))
	if nA&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(nB^-1) == 0 {
		goto u
	}
I:
	gM = *(*int32)(unsafe.Add(a, _consts[8]))
	gN = 1
	*(*uint8)(unsafe.Add(a, uint32(gM+int32(uint32(c)>>9)))) = uint8(gN)
u:
	gO = 0
	aZ = Fn1738(m, gO, 6)
	a = m.M
	gP = *(*int32)(unsafe.Add(a, _consts[5]))
	a0 = aZ + gP
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(a0))) = e + 30
	gQ = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+256)) = uint8(gQ)
	*(*float64)(unsafe.Add(a, uint32(d)+248)) = base.F64_convert_i32_u(aZ)
	gR = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[7]))
	if a1 == gR {
		goto v
	}
	if uint32(c) < uint32(a1) {
		goto J
	}
	gS = *(*int32)(unsafe.Add(a, _consts[9]))
	a2 = int32(uint32(c) >> 5)
	a3 = gS + a2&134217472 + a2&224
	nC = *(*int64)(unsafe.Add(a, uint32(a3)))
	nD = *(*int64)(unsafe.Add(a, uint32(a3)+16))
	if nC&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(nD^-1) == 0 {
		goto v
	}
J:
	gT = *(*int32)(unsafe.Add(a, _consts[8]))
	gU = 1
	*(*uint8)(unsafe.Add(a, uint32(gT+int32(uint32(c)>>9)))) = uint8(gU)
v:
	a4 = 0
	a5 = Fn1738(m, a4, 6)
	a = m.M
	gV = *(*int32)(unsafe.Add(a, _consts[5]))
	a6 = a5 + gV
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(a6))) = e + 32
	gW = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+352)) = uint8(gW)
	*(*float64)(unsafe.Add(a, uint32(d)+344)) = base.F64_convert_i32_u(a5)
	gX = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[7]))
	if a7 == gX {
		goto w
	}
	if uint32(c) < uint32(a7) {
		goto K
	}
	gY = *(*int32)(unsafe.Add(a, _consts[9]))
	a8 = int32(uint32(c) >> 5)
	a9 = gY + a8&134217472 + a8&224
	nE = *(*int64)(unsafe.Add(a, uint32(a9)))
	nF = *(*int64)(unsafe.Add(a, uint32(a9)+16))
	if nE&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(nF^-1) == 0 {
		goto w
	}
K:
	gZ = *(*int32)(unsafe.Add(a, _consts[8]))
	g0 = 1
	*(*uint8)(unsafe.Add(a, uint32(gZ+int32(uint32(c)>>9)))) = uint8(g0)
w:
	g1 = 0
	ba = Fn1738(m, g1, 6)
	a = m.M
	g2 = *(*int32)(unsafe.Add(a, _consts[5]))
	bb = ba + g2
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(bb))) = e + 36
	g3 = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+224)) = uint8(g3)
	*(*float64)(unsafe.Add(a, uint32(d)+216)) = base.F64_convert_i32_u(ba)
	g4 = 0
	bc = *(*int32)(unsafe.Add(a, _consts[7]))
	if bc == g4 {
		goto x
	}
	if uint32(c) < uint32(bc) {
		goto L
	}
	g5 = *(*int32)(unsafe.Add(a, _consts[9]))
	bd = int32(uint32(c) >> 5)
	be = g5 + bd&134217472 + bd&224
	nG = *(*int64)(unsafe.Add(a, uint32(be)))
	nH = *(*int64)(unsafe.Add(a, uint32(be)+16))
	if nG&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(nH^-1) == 0 {
		goto x
	}
L:
	g6 = *(*int32)(unsafe.Add(a, _consts[8]))
	g7 = 1
	*(*uint8)(unsafe.Add(a, uint32(g6+int32(uint32(c)>>9)))) = uint8(g7)
x:
	g8 = 0
	bf = Fn1738(m, g8, 6)
	a = m.M
	g9 = *(*int32)(unsafe.Add(a, _consts[5]))
	bg = bf + g9
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(bg))) = e + 37
	ha = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+240)) = uint8(ha)
	*(*float64)(unsafe.Add(a, uint32(d)+232)) = base.F64_convert_i32_u(bf)
	hb = 0
	bh = *(*int32)(unsafe.Add(a, _consts[7]))
	if bh == hb {
		goto y
	}
	if uint32(c) < uint32(bh) {
		goto M
	}
	hc = *(*int32)(unsafe.Add(a, _consts[9]))
	bi = int32(uint32(c) >> 5)
	bj = hc + bi&134217472 + bi&224
	nI = *(*int64)(unsafe.Add(a, uint32(bj)))
	nJ = *(*int64)(unsafe.Add(a, uint32(bj)+16))
	if nI&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(nJ^-1) == 0 {
		goto y
	}
M:
	hd = *(*int32)(unsafe.Add(a, _consts[8]))
	he = 1
	*(*uint8)(unsafe.Add(a, uint32(hd+int32(uint32(c)>>9)))) = uint8(he)
y:
	eD = 4679324125477470208
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = eD
	eE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = eD
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = eE
	Fn552(m, b+5312, b+2432)
	a = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	uZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	eF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(eF)
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = uZ
	if uint32(base.I32_wrap_i64(eF)) < 3 {
		goto d
	}
	hg = 0
	bk = *(*int32)(unsafe.Add(a, _consts[7]))
	if bk == hg {
		goto d
	}
	if uint32(c) < uint32(bk) {
		goto N
	}
	hh = *(*int32)(unsafe.Add(a, _consts[9]))
	bl = int32(uint32(c) >> 5)
	bm = hh + bl&134217472 + bl&224
	nK = *(*int64)(unsafe.Add(a, uint32(bm)))
	nL = *(*int64)(unsafe.Add(a, uint32(bm)+16))
	if nK&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(nL^-1) == 0 {
		goto d
	}
N:
	hi = *(*int32)(unsafe.Add(a, _consts[8]))
	hj = 1
	*(*uint8)(unsafe.Add(a, uint32(hi+int32(uint32(c)>>9)))) = uint8(hj)
d:
	eG = 4679326324500725760
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = eG
	eH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = eG
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = eH
	Fn552(m, b+5312, b+2416)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	u0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	eI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*uint8)(unsafe.Add(a, uint32(d)+96)) = uint8(eI)
	*(*float64)(unsafe.Add(a, uint32(d)+88)) = u0
	if uint32(base.I32_wrap_i64(eI)) < 3 {
		goto e
	}
	hl = 0
	bn = *(*int32)(unsafe.Add(a, _consts[7]))
	if bn == hl {
		goto e
	}
	if uint32(c) < uint32(bn) {
		goto O
	}
	hm = *(*int32)(unsafe.Add(a, _consts[9]))
	bo = int32(uint32(c) >> 5)
	bp = hm + bo&134217472 + bo&224
	nM = *(*int64)(unsafe.Add(a, uint32(bp)))
	nN = *(*int64)(unsafe.Add(a, uint32(bp)+16))
	if nM&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(nN^-1) == 0 {
		goto e
	}
O:
	hn = *(*int32)(unsafe.Add(a, _consts[8]))
	ho = 1
	*(*uint8)(unsafe.Add(a, uint32(hn+int32(uint32(c)>>9)))) = uint8(ho)
e:
	eJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = eJ
	eK = 4679327424012353536
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = eK
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = eK
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = eJ
	Fn552(m, b+3232, b+2400)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	eL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = eL
	eM = 4679329073279795200
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = eL
	Fn552(m, b+3216, b+2384)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	eN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = eN
	eO = 4679330722547236864
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = eO
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = eO
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = eN
	Fn552(m, b+3200, b+2368)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	eP = 4679332371814678528
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = eP
	eQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = eP
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = eQ
	Fn552(m, b+5312, b+2352)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	u1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	eR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*uint8)(unsafe.Add(a, uint32(d)+320)) = uint8(eR)
	*(*float64)(unsafe.Add(a, uint32(d)+312)) = u1
	if uint32(base.I32_wrap_i64(eR)) < 3 {
		goto f
	}
	ht = 0
	bq = *(*int32)(unsafe.Add(a, _consts[7]))
	if bq == ht {
		goto f
	}
	if uint32(c) < uint32(bq) {
		goto P
	}
	hu = *(*int32)(unsafe.Add(a, _consts[9]))
	br = int32(uint32(c) >> 5)
	bs = hu + br&134217472 + br&224
	nO = *(*int64)(unsafe.Add(a, uint32(bs)))
	nP = *(*int64)(unsafe.Add(a, uint32(bs)+16))
	if nO&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(nP^-1) == 0 {
		goto f
	}
P:
	hv = *(*int32)(unsafe.Add(a, _consts[8]))
	hw = 1
	*(*uint8)(unsafe.Add(a, uint32(hv+int32(uint32(c)>>9)))) = uint8(hw)
f:
	eS = 4679334021082120192
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = eS
	eT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = eS
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = eT
	Fn552(m, b+5312, b+2336)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	u2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	eU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*uint8)(unsafe.Add(a, uint32(d)+304)) = uint8(eU)
	*(*float64)(unsafe.Add(a, uint32(d)+296)) = u2
	if uint32(base.I32_wrap_i64(eU)) < 3 {
		goto g
	}
	hy = 0
	bt = *(*int32)(unsafe.Add(a, _consts[7]))
	if bt == hy {
		goto g
	}
	if uint32(c) < uint32(bt) {
		goto Q
	}
	hz = *(*int32)(unsafe.Add(a, _consts[9]))
	bu = int32(uint32(c) >> 5)
	bv = hz + bu&134217472 + bu&224
	nQ = *(*int64)(unsafe.Add(a, uint32(bv)))
	nR = *(*int64)(unsafe.Add(a, uint32(bv)+16))
	if nQ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(nR^-1) == 0 {
		goto g
	}
Q:
	hA = *(*int32)(unsafe.Add(a, _consts[8]))
	hB = 1
	*(*uint8)(unsafe.Add(a, uint32(hA+int32(uint32(c)>>9)))) = uint8(hB)
g:
	eV = 4679335670349561856
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = eV
	eW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = eW
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = eV
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = eW
	Fn552(m, b+5312, b+2320)
	a = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	u3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	eX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*uint8)(unsafe.Add(a, uint32(d)+336)) = uint8(eX)
	*(*float64)(unsafe.Add(a, uint32(d)+328)) = u3
	if uint32(base.I32_wrap_i64(eX)) < 3 {
		goto h
	}
	hD = 0
	bw = *(*int32)(unsafe.Add(a, _consts[7]))
	if bw == hD {
		goto h
	}
	if uint32(c) < uint32(bw) {
		goto R
	}
	hE = *(*int32)(unsafe.Add(a, _consts[9]))
	bx = int32(uint32(c) >> 5)
	by = hE + bx&134217472 + bx&224
	nS = *(*int64)(unsafe.Add(a, uint32(by)))
	nT = *(*int64)(unsafe.Add(a, uint32(by)+16))
	if nS&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(nT^-1) == 0 {
		goto h
	}
R:
	hF = *(*int32)(unsafe.Add(a, _consts[8]))
	hG = 1
	*(*uint8)(unsafe.Add(a, uint32(hF+int32(uint32(c)>>9)))) = uint8(hG)
h:
	eY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = eY
	eZ = 4679337319617003520
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = eZ
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = eZ
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = eY
	Fn552(m, b+3184, b+2304)
	a = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	e0 = 4679338968884445184
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = e0
	e1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = e1
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = e0
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = e1
	Fn552(m, b+5312, b+2288)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	u4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*uint8)(unsafe.Add(a, uint32(d)+368)) = uint8(e2)
	*(*float64)(unsafe.Add(a, uint32(d)+360)) = u4
	if uint32(base.I32_wrap_i64(e2)) < 3 {
		goto i
	}
	hJ = 0
	bz = *(*int32)(unsafe.Add(a, _consts[7]))
	if bz == hJ {
		goto i
	}
	if uint32(c) < uint32(bz) {
		goto S
	}
	hK = *(*int32)(unsafe.Add(a, _consts[9]))
	bA = int32(uint32(c) >> 5)
	bB = hK + bA&134217472 + bA&224
	nU = *(*int64)(unsafe.Add(a, uint32(bB)))
	nV = *(*int64)(unsafe.Add(a, uint32(bB)+16))
	if nU&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(nV^-1) == 0 {
		goto i
	}
S:
	hL = *(*int32)(unsafe.Add(a, _consts[8]))
	hM = 1
	*(*uint8)(unsafe.Add(a, uint32(hL+int32(uint32(c)>>9)))) = uint8(hM)
i:
	e3 = 4679340068396072960
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = e3
	e4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = e4
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = e3
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = e4
	Fn552(m, b+5312, b+2272)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	u5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*uint8)(unsafe.Add(a, uint32(d)+128)) = uint8(e5)
	*(*float64)(unsafe.Add(a, uint32(d)+120)) = u5
	if uint32(base.I32_wrap_i64(e5)) < 3 {
		goto j
	}
	hO = 0
	bC = *(*int32)(unsafe.Add(a, _consts[7]))
	if bC == hO {
		goto j
	}
	if uint32(c) < uint32(bC) {
		goto T
	}
	hP = *(*int32)(unsafe.Add(a, _consts[9]))
	bD = int32(uint32(c) >> 5)
	bE = hP + bD&134217472 + bD&224
	nW = *(*int64)(unsafe.Add(a, uint32(bE)))
	nX = *(*int64)(unsafe.Add(a, uint32(bE)+16))
	if nW&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(nX^-1) == 0 {
		goto j
	}
T:
	hQ = *(*int32)(unsafe.Add(a, _consts[8]))
	hR = 1
	*(*uint8)(unsafe.Add(a, uint32(hQ+int32(uint32(c)>>9)))) = uint8(hR)
j:
	e6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = e6
	e7 = 4679341167907700736
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = e7
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = e7
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = e6
	Fn552(m, b+3168, b+2256)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	e8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = e8
	e9 = 4679342817175142400
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = e8
	Fn552(m, b+3152, b+2240)
	a = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	u6 = *(*float64)(unsafe.Add(a, _consts[13]))
	fa = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(fa)
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = u6
	if uint32(base.I32_wrap_i64(fa)) < 3 {
		goto k
	}
	hU = 0
	bF = *(*int32)(unsafe.Add(a, _consts[7]))
	if bF == hU {
		goto k
	}
	if uint32(c) < uint32(bF) {
		goto U
	}
	hV = *(*int32)(unsafe.Add(a, _consts[9]))
	bG = int32(uint32(c) >> 5)
	bH = hV + bG&134217472 + bG&224
	nY = *(*int64)(unsafe.Add(a, uint32(bH)))
	nZ = *(*int64)(unsafe.Add(a, uint32(bH)+16))
	if nY&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(nZ^-1) == 0 {
		goto k
	}
U:
	hW = *(*int32)(unsafe.Add(a, _consts[8]))
	hX = 1
	*(*uint8)(unsafe.Add(a, uint32(hW+int32(uint32(c)>>9)))) = uint8(hX)
k:
	bI = 0
	bJ = Fn1738(m, bI, 6)
	a = m.M
	hY = *(*int32)(unsafe.Add(a, _consts[5]))
	bK = bJ + hY
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(bK))) = e + 9
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = base.F64_convert_i32_u(bJ)
	bL = 0
	bM = Fn1738(m, bL, 6)
	a = m.M
	hZ = *(*int32)(unsafe.Add(a, _consts[5]))
	bN = bM + hZ
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(bN))) = e + 10
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = base.F64_convert_i32_u(bM)
	bO = 0
	bP = Fn1738(m, bO, 6)
	a = m.M
	h0 = *(*int32)(unsafe.Add(a, _consts[5]))
	bQ = bP + h0
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = bO
	*(*int32)(unsafe.Add(a, uint32(bQ))) = e + 11
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = 6
	f9 = base.F64_convert_i32_u(bP)
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = f9
	bR = 0
	bS = Fn1738(m, bR, 6)
	a = m.M
	h1 = *(*int32)(unsafe.Add(a, _consts[5]))
	bT = bS + h1
	*(*int32)(unsafe.Add(a, uint32(bT)+4)) = bR
	*(*int32)(unsafe.Add(a, uint32(bT))) = e + 12
	bU = b + 3088
	h2 = 4
	bV = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(bV<<1)+uint32(_consts[1]))))
	Y = bV * 12
	w = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[2])))
	h3 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[3])))
	if uint32(h3) <= uint32(w) {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[2]))) = w + bW
	h4 = *(*int32)(unsafe.Add(a, _consts[4]))
	h5 = 7
	*(*uint8)(unsafe.Add(a, uint32(h4+int32(uint32(w)>>4)))) = uint8(h5)
	x = w
W:
	*(*int64)(unsafe.Add(a, uint32(bU)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(bU))) = base.F64_convert_i32_u(x)
	h7 = 0
	h8 = *(*int32)(unsafe.Add(a, _consts[5]))
	y = h8 + x
	*(*uint16)(unsafe.Add(a, uint32(y)+2)) = uint16(h2)
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(h7)
	*(*int64)(unsafe.Add(a, uint32(y)+4)) = 65536
	bX = x + 16
	bY = 2147483647
	if uint32(bX) < uint32(bY) {
		goto X
	}
	bZ = bY
Y:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = bZ
	ga = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	j = h + base.I32_trunc_sat_f64_u(ga)
	u7 = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = u7
	n0 = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(n0)
	u8 = *(*float64)(unsafe.Add(a, uint32(b)+3120))
	*(*float64)(unsafe.Add(a, uint32(j)+32)) = u8
	n1 = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*uint8)(unsafe.Add(a, uint32(j)+17)) = uint8(n1)
	h9 = 1542
	*(*uint16)(unsafe.Add(a, uint32(j)+18)) = uint16(h9)
	*(*float64)(unsafe.Add(a, uint32(j)+40)) = f9
	*(*float64)(unsafe.Add(a, uint32(j)+48)) = base.F64_convert_i32_u(bS)
	ia = 4
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(ia)
	b0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[16])))
	if b0 != 0 {
		goto Z
	}
	ib = 0
	ic = m.G0
	k = ic - 32
	m.G0 = k
	id = *(*int32)(unsafe.Add(a, _consts[5]))
	q = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[17])))
	Z = Fn1828(m, q, q)
	a = m.M
	b1 = q << 3
	if b1 == ib {
		goto aa
	}
	aa = *(*int32)(unsafe.Add(a, _consts[5]))
	ie = *(*int32)(unsafe.Add(a, uint32(aa+Z)+4))
	base.MemoryCopy(m, aa+ie, aa+67168, b1)
aa:
	if q < 1 {
		goto ab
	}
	ig = 0
	ih = *(*int32)(unsafe.Add(a, _consts[5]))
	ab = 67168
	ac = ig
	ad = ih
ac:
	fb = *(*int64)(unsafe.Add(a, uint32(ad+ab)))
	if fb&-8796093022208 != -1618481116086272 {
		b2 = ad
		goto ad
	}
	ii = Fn1837(m, base.I32_wrap_i64(fb))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(k)+16)) = base.F64_convert_i32_u(ii)
	fc = 72
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = fc
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = fc
	n2 = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(k))) = n2
	Fn1834(m, Z, ac, k)
	a = m.M
	ij = *(*int32)(unsafe.Add(a, _consts[5]))
	b2 = ij
ad:
	b3 = ac + 1
	if q != b3 {
		ab = ab + 8
		ac = b3
		ad = b2
		goto ac
	}
ab:
	m.G0 = k + 32
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = base.F64_convert_i32_u(Z)
	fd = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = fd
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = fd
	n3 = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = n3
	n4 = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = n4
	n5 = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = n5
	Fn721(m, b+5312, b+2224, 1052328, b+2208)
	a = m.M
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
ae:
	fe = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(fe)
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = ga
	if uint32(base.I32_wrap_i64(fe)) < 3 {
		goto l
	}
	il = 0
	b4 = *(*int32)(unsafe.Add(a, _consts[7]))
	if b4 == il {
		goto l
	}
	if uint32(c) < uint32(b4) {
		goto af
	}
	im = *(*int32)(unsafe.Add(a, _consts[9]))
	b5 = int32(uint32(c) >> 5)
	b6 = im + b5&134217472 + b5&224
	n6 = *(*int64)(unsafe.Add(a, uint32(b6)))
	n7 = *(*int64)(unsafe.Add(a, uint32(b6)+16))
	if n6&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(n7^-1) == 0 {
		goto l
	}
af:
	in = *(*int32)(unsafe.Add(a, _consts[8]))
	io = 1
	*(*uint8)(unsafe.Add(a, uint32(in+int32(uint32(c)>>9)))) = uint8(io)
l:
	ip = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+272)) = uint8(ip)
	*(*int64)(unsafe.Add(a, uint32(d)+264)) = 4678252651396202496
	iq = 0
	b7 = *(*int32)(unsafe.Add(a, _consts[7]))
	if b7 == iq {
		goto z
	}
	if uint32(c) < uint32(b7) {
		goto ag
	}
	ir = *(*int32)(unsafe.Add(a, _consts[9]))
	b8 = int32(uint32(c) >> 5)
	b9 = ir + b8&134217472 + b8&224
	n8 = *(*int64)(unsafe.Add(a, uint32(b9)))
	n9 = *(*int64)(unsafe.Add(a, uint32(b9)+16))
	if n8&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(n9^-1) == 0 {
		goto z
	}
ag:
	is = *(*int32)(unsafe.Add(a, _consts[8]))
	it = 1
	*(*uint8)(unsafe.Add(a, uint32(is+int32(uint32(c)>>9)))) = uint8(it)
z:
	iu = 2
	ca = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(ca<<1)+uint32(_consts[1]))))
	ae = ca * 12
	z = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[2])))
	iv = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[3])))
	if uint32(iv) <= uint32(z) {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[2]))) = z + cb
	iw = *(*int32)(unsafe.Add(a, _consts[4]))
	ix = 7
	*(*uint8)(unsafe.Add(a, uint32(iw+int32(uint32(z)>>4)))) = uint8(ix)
	A = z
ai:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = base.F64_convert_i32_u(A)
	iz = 0
	iA = *(*int32)(unsafe.Add(a, _consts[5]))
	B = iA + A
	*(*uint16)(unsafe.Add(a, uint32(B)+2)) = uint16(iu)
	*(*uint16)(unsafe.Add(a, uint32(B))) = uint16(iz)
	*(*int64)(unsafe.Add(a, uint32(B)+4)) = 65536
	cc = A + 16
	cd = 2147483647
	if uint32(cc) < uint32(cd) {
		goto aj
	}
	ce = cd
ak:
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = ce
	ay = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = ay
	oa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = oa
	u9 = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(ay)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = u9
	if uint32(base.I32_wrap_i64(ay)) < 3 {
		goto m
	}
	iB = 0
	cf = *(*int32)(unsafe.Add(a, _consts[7]))
	if cf == iB {
		goto m
	}
	if uint32(c) < uint32(cf) {
		goto al
	}
	iC = *(*int32)(unsafe.Add(a, _consts[9]))
	cg = int32(uint32(c) >> 5)
	ch = iC + cg&134217472 + cg&224
	ob = *(*int64)(unsafe.Add(a, uint32(ch)))
	oc = *(*int64)(unsafe.Add(a, uint32(ch)+16))
	if ob&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(oc^-1) == 0 {
		goto m
	}
al:
	iD = *(*int32)(unsafe.Add(a, _consts[8]))
	iE = 1
	*(*uint8)(unsafe.Add(a, uint32(iD+int32(uint32(c)>>9)))) = uint8(iE)
m:
	iF = 0
	ci = Fn1738(m, iF, 6)
	a = m.M
	iG = *(*int32)(unsafe.Add(a, _consts[5]))
	cj = ci + iG
	*(*int32)(unsafe.Add(a, uint32(cj)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(cj))) = e + 13
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = base.F64_convert_i32_u(ci)
	ff = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = ff
	fg = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = fg
	fh = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = fh
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = ff
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = fg
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = fh
	od = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = od
	Fn807(m, b+5312, b+2192, b+2176, 132808088)
	a = m.M
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	oe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = oe
	of = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = of
	iI = 2
	ck = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(ck<<1)+uint32(_consts[1]))))
	af = ck * 12
	C = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[2])))
	iJ = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[3])))
	if uint32(iJ) <= uint32(C) {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[2]))) = C + cl
	iK = *(*int32)(unsafe.Add(a, _consts[4]))
	iL = 7
	*(*uint8)(unsafe.Add(a, uint32(iK+int32(uint32(C)>>4)))) = uint8(iL)
	D = C
an:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = base.F64_convert_i32_u(D)
	iN = 0
	iO = *(*int32)(unsafe.Add(a, _consts[5]))
	E = iO + D
	*(*uint16)(unsafe.Add(a, uint32(E)+2)) = uint16(iI)
	*(*uint16)(unsafe.Add(a, uint32(E))) = uint16(iN)
	*(*int64)(unsafe.Add(a, uint32(E)+4)) = 65536
	cm = D + 16
	cn = 2147483647
	if uint32(cm) < uint32(cn) {
		goto ao
	}
	co = cn
ap:
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = co
	og = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = og
	oh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = oh
	iP = *(*int32)(unsafe.Add(a, uint32(b)+3144))
	if iP == 0 {
		goto aq
	}
	oi = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = oi
	oj = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = oj
	ok = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = ok
	ol = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = ol
	Fn529(m, b+3104, b+2160, 67296, b+2144, 1063488, 1)
	a = m.M
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	fi = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = fi
	fj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = fi
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = fj
	om = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = om
	on = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = on
	Fn807(m, b+5312, b+2128, b+2112, 132808088)
	a = m.M
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	oo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = oo
	op = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = op
	cp = 0
	cq = Fn1738(m, cp, 6)
	a = m.M
	iS = *(*int32)(unsafe.Add(a, _consts[5]))
	cr = cq + iS
	*(*int32)(unsafe.Add(a, uint32(cr)+4)) = cp
	*(*int32)(unsafe.Add(a, uint32(cr))) = e + 14
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = base.F64_convert_i32_u(cq)
	iT = *(*int32)(unsafe.Add(a, uint32(b)+3144))
	if iT == 0 {
		goto ar
	}
	oq = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = oq
	or = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = or
	os = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = os
	ot = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = ot
	Fn529(m, b+5312, b+2096, 67320, b+2080, 1063704, 1)
	a = m.M
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	ou = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = ou
	ov = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = ov
	fk = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = fk
	fl = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = fl
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = fk
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = fl
	ow = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = ow
	ox = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = ox
	Fn807(m, b+5312, b+2064, b+2048, 132808088)
	a = m.M
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	oy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = oy
	oz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = oz
	cs = 0
	ct = Fn1738(m, cs, 6)
	a = m.M
	iW = *(*int32)(unsafe.Add(a, _consts[5]))
	cu = ct + iW
	*(*int32)(unsafe.Add(a, uint32(cu)+4)) = cs
	*(*int32)(unsafe.Add(a, uint32(cu))) = e + 15
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = base.F64_convert_i32_u(ct)
	iX = *(*int32)(unsafe.Add(a, uint32(b)+3144))
	if iX == 0 {
		goto as
	}
	oA = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = oA
	oB = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = oB
	oC = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = oC
	oD = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = oD
	Fn529(m, b+5312, b+2032, 67448, b+2016, 1063920, 1)
	a = m.M
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	oE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = oE
	oF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = oF
	cv = 0
	cw = Fn1738(m, cv, 6)
	a = m.M
	iZ = *(*int32)(unsafe.Add(a, _consts[5]))
	cx = cw + iZ
	*(*int32)(unsafe.Add(a, uint32(cx)+4)) = cv
	*(*int32)(unsafe.Add(a, uint32(cx))) = e + 16
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = base.F64_convert_i32_u(cw)
	fm = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = fm
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = fm
	oG = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = oG
	fn = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = fn
	fo = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = fo
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = fn
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = fo
	oH = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = oH
	oI = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = oI
	Fn807(m, b+5312, b+2000, b+1984, 132808088)
	a = m.M
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	fp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = fq
	fr = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = fr
	fs = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = fs
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = fr
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = fs
	oJ = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = oJ
	oK = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = oK
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = fq
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = fp
	Fn810(m, b+5312, b+1968, b+1952, b+1936, 132808088)
	a = m.M
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	i2 = 0
	cy = Fn1738(m, i2, 6)
	a = m.M
	i3 = *(*int32)(unsafe.Add(a, _consts[5]))
	cz = cy + i3
	*(*int32)(unsafe.Add(a, uint32(cz)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(cz))) = e + 17
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = base.F64_convert_i32_u(cy)
	ft = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = ft
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = ft
	oL = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = oL
	i4 = 2
	cA = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(cA<<1)+uint32(_consts[1]))))
	ag = cA * 12
	F = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[2])))
	i5 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[3])))
	if uint32(i5) <= uint32(F) {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[2]))) = F + cB
	i6 = *(*int32)(unsafe.Add(a, _consts[4]))
	i7 = 7
	*(*uint8)(unsafe.Add(a, uint32(i6+int32(uint32(F)>>4)))) = uint8(i7)
	G = F
au:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = base.F64_convert_i32_u(G)
	i9 = 0
	ja = *(*int32)(unsafe.Add(a, _consts[5]))
	H = ja + G
	*(*uint16)(unsafe.Add(a, uint32(H)+2)) = uint16(i4)
	*(*uint16)(unsafe.Add(a, uint32(H))) = uint16(i9)
	*(*int64)(unsafe.Add(a, uint32(H)+4)) = 65536
	cC = G + 16
	cD = 2147483647
	if uint32(cC) < uint32(cD) {
		goto av
	}
	cE = cD
aw:
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = cE
	oM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = oM
	oN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = oN
	fu = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = fu
	fv = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = fv
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = fu
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = fv
	oO = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = oO
	oP = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = oP
	Fn807(m, b+2672, b+1920, b+1904, 132808088)
	a = m.M
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	oQ = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = oQ
	oR = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = oR
	oS = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = oS
	oT = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = oT
	Fn816(m, b+5312, b+1888, b+1872)
	a = m.M
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	oU = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = oU
	oV = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = oV
	if 33030144 <= uint32(b+5312) {
		goto A
	}
	jd = *(*int32)(unsafe.Add(a, _consts[10]))
	if uint32(jd-(b+5312)) < 131073 {
		goto A
	}
	Fn390(m, b+5312)
	a = m.M
	je = m.ExcPending
	if je != 0 {
		goto a
	}
A:
	fw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = fx
	fy = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = fy
	fz = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = fz
	oW = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = oW
	oX = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = oX
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = fy
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = fz
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = fx
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = fw
	Fn810(m, b+3040, b+1856, b+1840, b+1824, 132808088)
	a = m.M
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	jg = *(*int32)(unsafe.Add(a, uint32(b)+3048))
	if jg == 0 {
		goto ax
	}
	oY = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = oY
	oZ = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = oZ
	o0 = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = o0
	o1 = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = o1
	Fn529(m, b+5312, b+1808, 16, b+1792, 1064280, 1)
	a = m.M
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = 4678252651396202496
	fA = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = fA
	fB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = fB
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = fA
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = fB
	o2 = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = o2
	o3 = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = o3
	Fn807(m, b+5312, b+1776, b+1760, 132808088)
	a = m.M
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	fC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = fD
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = T
	o4 = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = o4
	o5 = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = o5
	o6 = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = o6
	o7 = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = o7
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = fC
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = fD
	Fn1166(m, b+5312, b+1744, b+1728, b+1712, b+1696)
	a = m.M
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	fE = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = fE
	fF = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = fF
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = fE
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = fF
	o8 = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = o8
	o9 = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = o9
	Fn529(m, b+5312, b+1680, 67464, b+1664, 1064352, 1)
	a = m.M
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	pa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = pa
	pb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = pb
	jl = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+144)) = uint8(jl)
	*(*int64)(unsafe.Add(a, uint32(d)+136)) = 4678120710000869376
	jm = 0
	cF = *(*int32)(unsafe.Add(a, _consts[7]))
	if cF == jm {
		goto B
	}
	if uint32(c) < uint32(cF) {
		goto ay
	}
	jn = *(*int32)(unsafe.Add(a, _consts[9]))
	cG = int32(uint32(c) >> 5)
	cH = jn + cG&134217472 + cG&224
	pc = *(*int64)(unsafe.Add(a, uint32(cH)))
	pd = *(*int64)(unsafe.Add(a, uint32(cH)+16))
	if pc&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(pd^-1) == 0 {
		goto B
	}
ay:
	jo = *(*int32)(unsafe.Add(a, _consts[8]))
	jp = 1
	*(*uint8)(unsafe.Add(a, uint32(jo+int32(uint32(c)>>9)))) = uint8(jp)
B:
	jq = 4
	cI = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(cI<<1)+uint32(_consts[1]))))
	ah = cI * 12
	I = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[2])))
	jr = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[3])))
	if uint32(jr) <= uint32(I) {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[2]))) = I + cJ
	js = *(*int32)(unsafe.Add(a, _consts[4]))
	jt = 7
	*(*uint8)(unsafe.Add(a, uint32(js+int32(uint32(I)>>4)))) = uint8(jt)
	J = I
aA:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = base.F64_convert_i32_u(J)
	jv = 0
	jw = *(*int32)(unsafe.Add(a, _consts[5]))
	K = jw + J
	*(*uint16)(unsafe.Add(a, uint32(K)+2)) = uint16(jq)
	*(*uint16)(unsafe.Add(a, uint32(K))) = uint16(jv)
	*(*int64)(unsafe.Add(a, uint32(K)+4)) = 65536
	cK = J + 16
	cL = 2147483647
	if uint32(cK) < uint32(cL) {
		goto aB
	}
	cM = cL
aC:
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = cM
	pe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = pe
	pf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = pf
	va = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	U = 0
	*(*int64)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(va))+24)) = U
	vb = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	L = 7
	*(*uint8)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(vb))+16)) = uint8(L)
	vc = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(vc))+32)) = U
	vd = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	*(*uint8)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(vd))+17)) = uint8(L)
	ve = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(ve))+40)) = U
	vf = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	*(*uint8)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(vf))+18)) = uint8(L)
	vg = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(vg))+48)) = U
	vh = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	*(*uint8)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(vh))+19)) = uint8(L)
	vi = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	cN = h + base.I32_trunc_sat_f64_u(vi)
	jx = 4
	*(*uint16)(unsafe.Add(a, uint32(cN))) = uint16(jx)
	cO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[21])))
	if cO != 0 {
		goto aD
	}
	jy = 0
	jz = m.G0
	l = jz - 32
	m.G0 = l
	jA = *(*int32)(unsafe.Add(a, _consts[5]))
	r = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[22])))
	ai = Fn1828(m, r, r)
	a = m.M
	cP = r << 3
	if cP == jy {
		goto aE
	}
	aj = *(*int32)(unsafe.Add(a, _consts[5]))
	jB = *(*int32)(unsafe.Add(a, uint32(aj+ai)+4))
	base.MemoryCopy(m, aj+jB, aj+67536, cP)
aE:
	if r < 1 {
		goto aF
	}
	jC = 0
	jD = *(*int32)(unsafe.Add(a, _consts[5]))
	ak = 67536
	al = jC
	am = jD
aG:
	fG = *(*int64)(unsafe.Add(a, uint32(am+ak)))
	if fG&-8796093022208 != -1618481116086272 {
		cQ = am
		goto aH
	}
	jE = Fn1837(m, base.I32_wrap_i64(fG))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(l)+16)) = base.F64_convert_i32_u(jE)
	fH = 72
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = fH
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = fH
	pg = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(l))) = pg
	Fn1834(m, ai, al, l)
	a = m.M
	jF = *(*int32)(unsafe.Add(a, _consts[5]))
	cQ = jF
aH:
	cR = al + 1
	if r != cR {
		ak = ak + 8
		al = cR
		am = cQ
		goto aG
	}
aF:
	m.G0 = l + 32
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = base.F64_convert_i32_u(ai)
	fI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = fI
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = fI
	ph = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = ph
	pi = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = pi
	pj = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = pj
	Fn721(m, b+5312, b+1648, 1052400, b+1632)
	a = m.M
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
aI:
	pk = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	az = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*uint8)(unsafe.Add(a, uint32(d)+192)) = uint8(az)
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = pk
	vj = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	*(*float64)(unsafe.Add(a, uint32(d)+184)) = vj
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = az
	if uint32(base.I32_wrap_i64(az)) < 3 {
		goto n
	}
	jH = 0
	cS = *(*int32)(unsafe.Add(a, _consts[7]))
	if cS == jH {
		goto n
	}
	if uint32(c) < uint32(cS) {
		goto aJ
	}
	jI = *(*int32)(unsafe.Add(a, _consts[9]))
	cT = int32(uint32(c) >> 5)
	cU = jI + cT&134217472 + cT&224
	pl = *(*int64)(unsafe.Add(a, uint32(cU)))
	pm = *(*int64)(unsafe.Add(a, uint32(cU)+16))
	if pl&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(pm^-1) == 0 {
		goto n
	}
aJ:
	jJ = *(*int32)(unsafe.Add(a, _consts[8]))
	jK = 1
	*(*uint8)(unsafe.Add(a, uint32(jJ+int32(uint32(c)>>9)))) = uint8(jK)
n:
	jL = Fn663(m)
	a = m.M
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = base.F64_convert_i32_u(jL)
	fJ = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = fJ
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = fJ
	pn = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = pn
	Fn1867(m, b+5312, b+1616, 66672, 1052472)
	a = m.M
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
	vk = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	fK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*uint8)(unsafe.Add(a, uint32(d)+288)) = uint8(fK)
	*(*float64)(unsafe.Add(a, uint32(d)+280)) = vk
	if uint32(base.I32_wrap_i64(fK)) < 3 {
		goto o
	}
	jO = 0
	cV = *(*int32)(unsafe.Add(a, _consts[7]))
	if cV == jO {
		goto o
	}
	if uint32(c) < uint32(cV) {
		goto aK
	}
	jP = *(*int32)(unsafe.Add(a, _consts[9]))
	cW = int32(uint32(c) >> 5)
	cX = jP + cW&134217472 + cW&224
	po = *(*int64)(unsafe.Add(a, uint32(cX)))
	pp = *(*int64)(unsafe.Add(a, uint32(cX)+16))
	if po&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(pp^-1) == 0 {
		goto o
	}
aK:
	jQ = *(*int32)(unsafe.Add(a, _consts[8]))
	jR = 1
	*(*uint8)(unsafe.Add(a, uint32(jQ+int32(uint32(c)>>9)))) = uint8(jR)
o:
	fL = 4679379650814672896
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = fL
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = V
	fM = 4679380200570486784
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = fM
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = fL
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = fM
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = V
	Fn831(m, b+5312, b+1600, b+1584)
	a = m.M
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	vl = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	fN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*uint8)(unsafe.Add(a, uint32(d)+160)) = uint8(fN)
	*(*float64)(unsafe.Add(a, uint32(d)+152)) = vl
	if uint32(base.I32_wrap_i64(fN)) < 3 {
		goto p
	}
	jT = 0
	cY = *(*int32)(unsafe.Add(a, _consts[7]))
	if cY == jT {
		goto p
	}
	if uint32(c) < uint32(cY) {
		goto aL
	}
	jU = *(*int32)(unsafe.Add(a, _consts[9]))
	cZ = int32(uint32(c) >> 5)
	c0 = jU + cZ&134217472 + cZ&224
	pq = *(*int64)(unsafe.Add(a, uint32(c0)))
	pr = *(*int64)(unsafe.Add(a, uint32(c0)+16))
	if pq&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(pr^-1) == 0 {
		goto p
	}
aL:
	jV = *(*int32)(unsafe.Add(a, _consts[8]))
	jW = 1
	*(*uint8)(unsafe.Add(a, uint32(jV+int32(uint32(c)>>9)))) = uint8(jW)
p:
	ps = *(*int64)(unsafe.Add(a, _consts[23]))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = ps
	pt = *(*int64)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = pt
	Fn1867(m, b+5312, b+1568, 67584, 1064424)
	a = m.M
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
	fO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = fO
	pu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = pu
	c1 = base.I32_wrap_i64(fO)
	if c1 != 33 {
		goto aM
	}
	pv = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = pv
	pw = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = pw
	p = b + 2528
	jY = 0
	jZ = m.G0
	g = jZ - 48
	m.G0 = g
	c2 = *(*int32)(unsafe.Add(a, _consts[5]))
	vm = *(*float64)(unsafe.Add(a, uint32(b+1552)))
	an = c2 + base.I32_trunc_sat_f64_u(vm)
	j0 = *(*int32)(unsafe.Add(a, uint32(an)))
	if j0 == jY {
		goto aN
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(an)+8))
	if j1 != 0 {
		goto aO
	}
aN:
	fP = 0
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = fP
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = fP
b:
	fR = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = fR
	px = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = px
	c3 = base.I32_wrap_i64(fR)
	if c3 == 33 {
		goto aP
	}
	if c3 != 6 {
		goto aQ
	}
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(p))) = 4665131079630323712
C:
	m.G0 = g + 48
	pA = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = pA
	pB = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = pB
	c4 = b + 1536
	c5 = 7648
	c6 = 8
	fS = *(*int64)(unsafe.Add(a, uint32(c4)+8))
	if fS&-129 == 67 {
		goto aR
	}
	s = 0
c:
	aB = base.F64_convert_i32_s(s)
aS:
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = aB
	if base.F64_ne(aB, float64(0)) != 0 {
		goto aT
	}
	c7 = 0
	c8 = Fn1738(m, c7, 6)
	a = m.M
	j6 = *(*int32)(unsafe.Add(a, _consts[5]))
	c9 = c8 + j6
	*(*int32)(unsafe.Add(a, uint32(c9)+4)) = c7
	*(*int32)(unsafe.Add(a, uint32(c9))) = e + 35
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = 6
	gc = base.F64_convert_i32_u(c8)
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = gc
	j7 = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+208)) = uint8(j7)
	*(*float64)(unsafe.Add(a, uint32(d)+200)) = gc
aU:
	j9 = 0
	da = *(*int32)(unsafe.Add(a, _consts[7]))
	if da == j9 {
		goto q
	}
	if uint32(c) < uint32(da) {
		goto aV
	}
	ka = *(*int32)(unsafe.Add(a, _consts[9]))
	db = int32(uint32(c) >> 5)
	dc = ka + db&134217472 + db&224
	pI = *(*int64)(unsafe.Add(a, uint32(dc)))
	pJ = *(*int64)(unsafe.Add(a, uint32(dc)+16))
	if pI&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(pJ^-1) == 0 {
		goto q
	}
aV:
	kb = *(*int32)(unsafe.Add(a, _consts[8]))
	kc = 1
	*(*uint8)(unsafe.Add(a, uint32(kb+int32(uint32(c)>>9)))) = uint8(kc)
q:
	pK = int64(*(*uint8)(unsafe.Add(a, uint32(d)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = pK
	vp = *(*float64)(unsafe.Add(a, uint32(d)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = vp
	kd = 0
	dd = Fn1738(m, kd, 6)
	a = m.M
	ke = *(*int32)(unsafe.Add(a, _consts[5]))
	de = dd + ke
	*(*int32)(unsafe.Add(a, uint32(de)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(de))) = e + 38
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = base.F64_convert_i32_u(dd)
	kf = 0
	df = Fn1738(m, kf, 6)
	a = m.M
	kg = *(*int32)(unsafe.Add(a, _consts[5]))
	dg = df + kg
	*(*int32)(unsafe.Add(a, uint32(dg)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(dg))) = e + 40
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = 6
	ge = base.F64_convert_i32_u(df)
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = ge
	kh = 0
	dh = Fn1738(m, kh, 6)
	a = m.M
	ki = *(*int32)(unsafe.Add(a, _consts[5]))
	di = dh + ki
	*(*int32)(unsafe.Add(a, uint32(di)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(di))) = e + 42
	kj = 0
	dj = Fn1738(m, kj, 6)
	a = m.M
	kk = *(*int32)(unsafe.Add(a, _consts[5]))
	dk = dj + kk
	*(*int32)(unsafe.Add(a, uint32(dk)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(dk))) = e + 44
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = 6
	gf = base.F64_convert_i32_u(dj)
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = gf
	dl = b + 2992
	kl = 5
	dm = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	dn = int32(*(*uint16)(unsafe.Add(a, uint32(dm<<1)+uint32(_consts[1]))))
	ar = dm * 12
	N = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[2])))
	km = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[3])))
	if uint32(km) <= uint32(N) {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[2]))) = N + dn
	kn = *(*int32)(unsafe.Add(a, _consts[4]))
	ko = 7
	*(*uint8)(unsafe.Add(a, uint32(kn+int32(uint32(N)>>4)))) = uint8(ko)
	O = N
aX:
	*(*int64)(unsafe.Add(a, uint32(dl)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(dl))) = base.F64_convert_i32_u(O)
	kq = 0
	kr = *(*int32)(unsafe.Add(a, _consts[5]))
	P = kr + O
	*(*uint16)(unsafe.Add(a, uint32(P)+2)) = uint16(kl)
	*(*uint16)(unsafe.Add(a, uint32(P))) = uint16(kq)
	*(*int64)(unsafe.Add(a, uint32(P)+4)) = 65536
	do = O + 16
	dp = 2147483647
	if uint32(do) < uint32(dp) {
		goto aY
	}
	dq = dp
aZ:
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = dq
	vq = *(*float64)(unsafe.Add(a, uint32(b)+2992))
	i = h + base.I32_trunc_sat_f64_u(vq)
	vr = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = vr
	pL = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(pL)
	vs = *(*float64)(unsafe.Add(a, uint32(b)+3120))
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = vs
	pM = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(pM)
	ks = 6
	*(*uint8)(unsafe.Add(a, uint32(i)+18)) = uint8(ks)
	kt = 1542
	*(*uint16)(unsafe.Add(a, uint32(i)+19)) = uint16(kt)
	*(*float64)(unsafe.Add(a, uint32(i)+40)) = ge
	*(*float64)(unsafe.Add(a, uint32(i)+48)) = base.F64_convert_i32_u(dh)
	*(*float64)(unsafe.Add(a, uint32(i)+56)) = gf
	ku = 5
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(ku)
	dr = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[26])))
	if dr != 0 {
		goto a0
	}
	kv = 0
	kw = m.G0
	n = kw - 32
	m.G0 = n
	kx = *(*int32)(unsafe.Add(a, _consts[5]))
	t = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[27])))
	as = Fn1828(m, t, t)
	a = m.M
	ds = t << 3
	if ds == kv {
		goto a1
	}
	at = *(*int32)(unsafe.Add(a, _consts[5]))
	ky = *(*int32)(unsafe.Add(a, uint32(at+as)+4))
	base.MemoryCopy(m, at+ky, at+68632, ds)
a1:
	if t < 1 {
		goto a2
	}
	kz = 0
	kA = *(*int32)(unsafe.Add(a, _consts[5]))
	au = 68632
	av = kz
	aw = kA
a3:
	fT = *(*int64)(unsafe.Add(a, uint32(aw+au)))
	if fT&-8796093022208 != -1618481116086272 {
		dt = aw
		goto a4
	}
	kB = Fn1837(m, base.I32_wrap_i64(fT))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(n)+16)) = base.F64_convert_i32_u(kB)
	fU = 72
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = fU
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = fU
	pN = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(n))) = pN
	Fn1834(m, as, av, n)
	a = m.M
	kC = *(*int32)(unsafe.Add(a, _consts[5]))
	dt = kC
a4:
	du = av + 1
	if t != du {
		au = au + 8
		av = du
		aw = dt
		goto a3
	}
a2:
	m.G0 = n + 32
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = base.F64_convert_i32_u(as)
	fV = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = fV
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = fV
	pO = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = pO
	pP = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = pP
	pQ = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = pQ
	Fn721(m, b+5312, b+1504, 1052832, b+1488)
	a = m.M
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
a5:
	kE = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if kE == 0 {
		goto a6
	}
	pR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = pR
	pS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = pS
	pT = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = pT
	pU = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = pU
	Fn529(m, b+5312, b+1472, 68672, b+1456, 1068024, 1)
	a = m.M
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	pV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = pV
	pW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = pW
	pX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = pX
	pY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = pY
	pZ = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = pZ
	p0 = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = p0
	Fn529(m, b+5312, b+1440, 68688, b+1424, 1068096, 1)
	a = m.M
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
	p1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = p1
	p2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = p2
	p3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = p3
	p4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = p4
	p5 = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = p5
	p6 = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = p6
	Fn529(m, b+5312, b+1408, 68704, b+1392, 1068168, 1)
	a = m.M
	kH = m.ExcPending
	if kH != 0 {
		goto a
	}
	p7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = p7
	p8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = p8
	p9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = p9
	qa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = qa
	qb = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = qb
	qc = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = qc
	Fn529(m, b+5312, b+1376, 68720, b+1360, 1068240, 1)
	a = m.M
	kI = m.ExcPending
	if kI != 0 {
		goto a
	}
	qd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = qd
	qe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = qe
	qf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = qf
	qg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = qg
	qh = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = qh
	qi = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = qi
	Fn529(m, b+5312, b+1344, 68736, b+1328, 1068312, 1)
	a = m.M
	kJ = m.ExcPending
	if kJ != 0 {
		goto a
	}
	qj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = qj
	qk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = qk
	ql = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ql
	qm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = qm
	qn = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = qn
	qo = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = qo
	Fn529(m, b+5312, b+1312, 68752, b+1296, 1068384, 1)
	a = m.M
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
	qp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = qp
	qq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = qq
	qr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = qr
	qs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = qs
	qt = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = qt
	qu = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = qu
	Fn529(m, b+5312, b+1280, 68776, b+1264, 1068456, 1)
	a = m.M
	kL = m.ExcPending
	if kL != 0 {
		goto a
	}
	qv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = qv
	qw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = qw
	qx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = qx
	qy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = qy
	qz = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = qz
	qA = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = qA
	Fn529(m, b+5312, b+1248, 68792, b+1232, 1068528, 1)
	a = m.M
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	qB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = qB
	qC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = qC
	qD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = qD
	qE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = qE
	qF = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = qF
	qG = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = qG
	Fn529(m, b+5312, b+1216, 68808, b+1200, 1068600, 1)
	a = m.M
	kN = m.ExcPending
	if kN != 0 {
		goto a
	}
	qH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = qH
	qI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = qI
	qJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = qJ
	qK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = qK
	qL = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = qL
	qM = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = qM
	Fn529(m, b+5312, b+1184, 68832, b+1168, 1068672, 1)
	a = m.M
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	qN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = qN
	qO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = qO
	kP = 2
	dv = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	dw = int32(*(*uint16)(unsafe.Add(a, uint32(dv<<1)+uint32(_consts[1]))))
	ax = dv * 12
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[2])))
	kQ = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[3])))
	if uint32(kQ) <= uint32(Q) {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[2]))) = Q + dw
	kR = *(*int32)(unsafe.Add(a, _consts[4]))
	kS = 7
	*(*uint8)(unsafe.Add(a, uint32(kR+int32(uint32(Q)>>4)))) = uint8(kS)
	R = Q
a8:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = base.F64_convert_i32_u(R)
	kU = 0
	kV = *(*int32)(unsafe.Add(a, _consts[5]))
	S = kV + R
	*(*uint16)(unsafe.Add(a, uint32(S)+2)) = uint16(kP)
	*(*uint16)(unsafe.Add(a, uint32(S))) = uint16(kU)
	*(*int64)(unsafe.Add(a, uint32(S)+4)) = 65536
	dx = R + 16
	dy = 2147483647
	if uint32(dx) < uint32(dy) {
		goto a9
	}
	dz = dy
ba:
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = dz
	fW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = fX
	fY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = fY
	fZ = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = fZ
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fY
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fZ
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = fX
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = fW
	Fn816(m, b+5312, b+1152, b+1136)
	a = m.M
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
	kX = 0
	dA = Fn1738(m, kX, 6)
	a = m.M
	kY = *(*int32)(unsafe.Add(a, _consts[5]))
	dB = dA + kY
	*(*int32)(unsafe.Add(a, uint32(dB)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(dB))) = e + 45
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = base.F64_convert_i32_u(dA)
	f0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = f0
	f1 = 4679473109303033856
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = f1
	f2 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = f2
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = f1
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = f0
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = f2
	qP = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = qP
	qQ = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = qQ
	qR = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = qR
	Fn712(m, b+5312, b+1120, b+1104, b+1088)
	a = m.M
	kZ = m.ExcPending
	if kZ != 0 {
		goto a
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(b)+3144))
	if k0 == 0 {
		goto bb
	}
	qS = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = qS
	qT = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = qT
	qU = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = qU
	qV = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = qV
	Fn529(m, b+5312, b+1072, 68904, b+1056, 1068888, 1)
	a = m.M
	k1 = m.ExcPending
	if k1 != 0 {
		goto a
	}
	qW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = qW
	qX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = qX
	f3 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+240)))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = f3
	vt = *(*float64)(unsafe.Add(a, uint32(d)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = vt
	qY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = qY
	qZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = qZ
	q0 = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = q0
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = f3
	Fn529(m, b+5312, b+1040, 68952, b+1024, 1069824, 1)
	a = m.M
	k2 = m.ExcPending
	if k2 != 0 {
		goto a
	}
	q1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = q1
	q2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = q2
	q3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = q3
	q4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = q4
	dC = 0
	dD = Fn1738(m, dC, 6)
	a = m.M
	k3 = *(*int32)(unsafe.Add(a, _consts[5]))
	dE = dD + k3
	*(*int32)(unsafe.Add(a, uint32(dE)+4)) = dC
	*(*int32)(unsafe.Add(a, uint32(dE))) = e + 46
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = base.F64_convert_i32_u(dD)
	k4 = *(*int32)(unsafe.Add(a, uint32(b)+3144))
	if k4 == 0 {
		goto bc
	}
	q5 = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = q5
	q6 = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = q6
	q7 = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = q7
	q8 = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = q8
	Fn529(m, b+5312, b+1008, 69000, b+992, 1069968, 1)
	a = m.M
	k5 = m.ExcPending
	if k5 != 0 {
		goto a
	}
	q9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = q9
	ra = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = ra
	rb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = rb
	rc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = rc
	dF = 0
	dG = Fn1738(m, dF, 6)
	a = m.M
	k6 = *(*int32)(unsafe.Add(a, _consts[5]))
	dH = dG + k6
	*(*int32)(unsafe.Add(a, uint32(dH)+4)) = dF
	*(*int32)(unsafe.Add(a, uint32(dH))) = e + 48
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = base.F64_convert_i32_u(dG)
	k7 = *(*int32)(unsafe.Add(a, uint32(b)+3144))
	if k7 == 0 {
		goto bd
	}
	rd = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = rd
	re = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = re
	rf = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = rf
	rg = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = rg
	Fn529(m, b+5312, b+976, 69016, b+960, 1070040, 1)
	a = m.M
	k8 = m.ExcPending
	if k8 != 0 {
		goto a
	}
	rh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = rh
	ri = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = ri
	rj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = rj
	rk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = rk
	k9 = 0
	dI = Fn1738(m, k9, 6)
	a = m.M
	la = *(*int32)(unsafe.Add(a, _consts[5]))
	dJ = dI + la
	*(*int32)(unsafe.Add(a, uint32(dJ)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(dJ))) = e + 49
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = base.F64_convert_i32_u(dI)
	lb = *(*int32)(unsafe.Add(a, uint32(b)+3144))
	if lb == 0 {
		goto be
	}
	rl = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = rl
	rm = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = rm
	rn = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = rn
	ro = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ro
	Fn529(m, b+5312, b+944, 69032, b+928, 1070760, 1)
	a = m.M
	lc = m.ExcPending
	if lc != 0 {
		goto a
	}
	rp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = rp
	rq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = rq
	rr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = rr
	rs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = rs
	ld = 0
	dK = Fn1738(m, ld, 6)
	a = m.M
	le = *(*int32)(unsafe.Add(a, _consts[5]))
	dL = dK + le
	*(*int32)(unsafe.Add(a, uint32(dL)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(dL))) = e + 50
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = base.F64_convert_i32_u(dK)
	lf = *(*int32)(unsafe.Add(a, uint32(b)+3144))
	if lf == 0 {
		goto bf
	}
	rt = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = rt
	ru = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ru
	rv = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = rv
	rw = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = rw
	Fn529(m, b+5312, b+912, 69160, b+896, 1070832, 1)
	a = m.M
	lg = m.ExcPending
	if lg != 0 {
		goto a
	}
	rx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = rx
	ry = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = ry
	rz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = rz
	rA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = rA
	lh = 0
	dM = Fn1738(m, lh, 6)
	a = m.M
	li = *(*int32)(unsafe.Add(a, _consts[5]))
	dN = dM + li
	*(*int32)(unsafe.Add(a, uint32(dN)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(dN))) = e + 51
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = base.F64_convert_i32_u(dM)
	lj = *(*int32)(unsafe.Add(a, uint32(b)+3144))
	if lj == 0 {
		goto bg
	}
	rB = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = rB
	rC = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = rC
	rD = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = rD
	rE = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = rE
	Fn529(m, b+5312, b+880, 69392, b+864, 1071264, 1)
	a = m.M
	lk = m.ExcPending
	if lk != 0 {
		goto a
	}
	rF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = rF
	rG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = rG
	rH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = rH
	rI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = rI
	dO = 0
	dP = Fn1738(m, dO, 6)
	a = m.M
	ll = *(*int32)(unsafe.Add(a, _consts[5]))
	dQ = dP + ll
	*(*int32)(unsafe.Add(a, uint32(dQ)+4)) = dO
	*(*int32)(unsafe.Add(a, uint32(dQ))) = e + 52
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = base.F64_convert_i32_u(dP)
	lm = *(*int32)(unsafe.Add(a, uint32(b)+3144))
	if lm == 0 {
		goto bh
	}
	rJ = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = rJ
	rK = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = rK
	rL = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = rL
	rM = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = rM
	Fn529(m, b+5312, b+848, 69432, b+832, 1071336, 1)
	a = m.M
	ln = m.ExcPending
	if ln != 0 {
		goto a
	}
	rN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = rN
	rO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = rO
	rP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = rP
	rQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = rQ
	lo = 0
	dR = Fn1738(m, lo, 6)
	a = m.M
	lp = *(*int32)(unsafe.Add(a, _consts[5]))
	dS = dR + lp
	*(*int32)(unsafe.Add(a, uint32(dS)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(dS))) = e + 53
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = base.F64_convert_i32_u(dR)
	lq = *(*int32)(unsafe.Add(a, uint32(b)+3144))
	if lq == 0 {
		goto bi
	}
	rR = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = rR
	rS = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = rS
	rT = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = rT
	rU = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = rU
	Fn529(m, b+5312, b+816, 69488, b+800, 1071408, 1)
	a = m.M
	lr = m.ExcPending
	if lr != 0 {
		goto a
	}
	rV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = rV
	rW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = rW
	f4 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+176)))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = f4
	vu = *(*float64)(unsafe.Add(a, uint32(d)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = vu
	rX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = rX
	rY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = rY
	rZ = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = rZ
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = f4
	Fn529(m, b+5312, b+784, 69552, b+768, 1071480, 1)
	a = m.M
	ls = m.ExcPending
	if ls != 0 {
		goto a
	}
	r0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = r0
	r1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = r1
	r2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = r2
	r3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = r3
	lt = 0
	dT = Fn1738(m, lt, 6)
	a = m.M
	lu = *(*int32)(unsafe.Add(a, _consts[5]))
	dU = dT + lu
	*(*int32)(unsafe.Add(a, uint32(dU)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(dU))) = e + 54
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = base.F64_convert_i32_u(dT)
	lv = *(*int32)(unsafe.Add(a, uint32(b)+3144))
	if lv == 0 {
		goto bj
	}
	r4 = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = r4
	r5 = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = r5
	r6 = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = r6
	r7 = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = r7
	Fn529(m, b+5312, b+752, 69576, b+736, 1073208, 1)
	a = m.M
	lw = m.ExcPending
	if lw != 0 {
		goto a
	}
	r8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = r8
	r9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = r9
	sa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = sa
	sb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = sb
	lx = 0
	dV = Fn1738(m, lx, 6)
	a = m.M
	ly = *(*int32)(unsafe.Add(a, _consts[5]))
	dW = dV + ly
	*(*int32)(unsafe.Add(a, uint32(dW)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(dW))) = e + 55
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = base.F64_convert_i32_u(dV)
	lz = *(*int32)(unsafe.Add(a, uint32(b)+3144))
	if lz == 0 {
		goto bk
	}
	sc = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = sc
	sd = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = sd
	se = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = se
	sf = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = sf
	Fn529(m, b+5312, b+720, 69688, b+704, 1073280, 1)
	a = m.M
	lA = m.ExcPending
	if lA != 0 {
		goto a
	}
	sg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = sg
	sh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = sh
	f5 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+224)))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = f5
	vv = *(*float64)(unsafe.Add(a, uint32(d)+216))
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = vv
	si = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = si
	sj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = sj
	sk = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = sk
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = f5
	Fn529(m, b+5312, b+688, 69752, b+672, 1073352, 1)
	a = m.M
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
	sl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = sl
	sm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = sm
	sn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = sn
	so = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = so
	lC = 0
	dX = Fn1738(m, lC, 6)
	a = m.M
	lD = *(*int32)(unsafe.Add(a, _consts[5]))
	dY = dX + lD
	*(*int32)(unsafe.Add(a, uint32(dY)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(dY))) = e + 56
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = base.F64_convert_i32_u(dX)
	lE = *(*int32)(unsafe.Add(a, uint32(b)+3144))
	if lE == 0 {
		goto bl
	}
	sp = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = sp
	sq = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = sq
	sr = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = sr
	ss = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ss
	Fn529(m, b+5312, b+656, 69776, b+640, 1073568, 1)
	a = m.M
	lF = m.ExcPending
	if lF != 0 {
		goto a
	}
	st = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = st
	su = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = su
	sv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = sv
	sw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = sw
	lG = 0
	dZ = Fn1738(m, lG, 6)
	a = m.M
	lH = *(*int32)(unsafe.Add(a, _consts[5]))
	d0 = dZ + lH
	*(*int32)(unsafe.Add(a, uint32(d0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(d0))) = e + 57
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = base.F64_convert_i32_u(dZ)
	lI = *(*int32)(unsafe.Add(a, uint32(b)+3144))
	if lI == 0 {
		goto bm
	}
	sx = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = sx
	sy = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = sy
	sz = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = sz
	sA = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = sA
	Fn529(m, b+5312, b+624, 69832, b+608, 1073712, 1)
	a = m.M
	lJ = m.ExcPending
	if lJ != 0 {
		goto a
	}
	sB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = sB
	sC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = sC
	sD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = sD
	sE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = sE
	lK = 0
	d1 = Fn1738(m, lK, 6)
	a = m.M
	lL = *(*int32)(unsafe.Add(a, _consts[5]))
	d2 = d1 + lL
	*(*int32)(unsafe.Add(a, uint32(d2)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(d2))) = e + 58
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = base.F64_convert_i32_u(d1)
	lM = *(*int32)(unsafe.Add(a, uint32(b)+3144))
	if lM == 0 {
		goto bn
	}
	sF = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = sF
	sG = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = sG
	sH = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = sH
	sI = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = sI
	Fn529(m, b+5312, b+592, 69840, b+576, 1073928, 1)
	a = m.M
	lN = m.ExcPending
	if lN != 0 {
		goto a
	}
	sJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = sJ
	sK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = sK
	sL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = sL
	sM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = sM
	lO = 0
	d3 = Fn1738(m, lO, 6)
	a = m.M
	lP = *(*int32)(unsafe.Add(a, _consts[5]))
	d4 = d3 + lP
	*(*int32)(unsafe.Add(a, uint32(d4)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(d4))) = e + 59
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = base.F64_convert_i32_u(d3)
	lQ = *(*int32)(unsafe.Add(a, uint32(b)+3144))
	if lQ == 0 {
		goto bo
	}
	sN = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = sN
	sO = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = sO
	sP = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = sP
	sQ = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = sQ
	Fn529(m, b+5312, b+560, 69864, b+544, 1074144, 1)
	a = m.M
	lR = m.ExcPending
	if lR != 0 {
		goto a
	}
	sR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = sR
	sS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = sS
	sT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = sT
	sU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = sU
	lS = 0
	d5 = Fn1738(m, lS, 6)
	a = m.M
	lT = *(*int32)(unsafe.Add(a, _consts[5]))
	d6 = d5 + lT
	*(*int32)(unsafe.Add(a, uint32(d6)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(d6))) = e + 60
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = base.F64_convert_i32_u(d5)
	lU = *(*int32)(unsafe.Add(a, uint32(b)+3144))
	if lU == 0 {
		goto bp
	}
	sV = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = sV
	sW = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = sW
	sX = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = sX
	sY = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = sY
	Fn529(m, b+5312, b+528, 69880, b+512, 1074360, 1)
	a = m.M
	lV = m.ExcPending
	if lV != 0 {
		goto a
	}
	sZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = sZ
	s0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = s0
	s1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = s1
	s2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = s2
	d7 = 0
	d8 = Fn1738(m, d7, 6)
	a = m.M
	lW = *(*int32)(unsafe.Add(a, _consts[5]))
	d9 = d8 + lW
	*(*int32)(unsafe.Add(a, uint32(d9)+4)) = d7
	*(*int32)(unsafe.Add(a, uint32(d9))) = e + 61
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = base.F64_convert_i32_u(d8)
	lX = *(*int32)(unsafe.Add(a, uint32(b)+3144))
	if lX == 0 {
		goto bq
	}
	s3 = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = s3
	s4 = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = s4
	s5 = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = s5
	s6 = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = s6
	Fn529(m, b+5312, b+496, 69896, b+480, 1074432, 1)
	a = m.M
	lY = m.ExcPending
	if lY != 0 {
		goto a
	}
	s7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = s7
	s8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = s8
	s9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = s9
	ta = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = ta
	lZ = 0
	ea = Fn1738(m, lZ, 6)
	a = m.M
	l3 = *(*int32)(unsafe.Add(a, _consts[5]))
	eb = ea + l3
	*(*int32)(unsafe.Add(a, uint32(eb)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(eb))) = e + 62
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = base.F64_convert_i32_u(ea)
	l4 = *(*int32)(unsafe.Add(a, uint32(b)+3144))
	if l4 == 0 {
		goto br
	}
	tb = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = tb
	tc = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = tc
	td = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = td
	te = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = te
	Fn529(m, b+5312, b+464, 69920, b+448, 1074648, 1)
	a = m.M
	l5 = m.ExcPending
	if l5 != 0 {
		goto a
	}
	tf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = tf
	tg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = tg
	th = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = th
	ti = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = ti
	l6 = 0
	ec = Fn1738(m, l6, 6)
	a = m.M
	l7 = *(*int32)(unsafe.Add(a, _consts[5]))
	ed = ec + l7
	*(*int32)(unsafe.Add(a, uint32(ed)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(ed))) = e + 63
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = base.F64_convert_i32_u(ec)
	l8 = *(*int32)(unsafe.Add(a, uint32(b)+3144))
	if l8 == 0 {
		goto bs
	}
	tj = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = tj
	tk = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = tk
	tl = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = tl
	tm = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = tm
	Fn529(m, b+5312, b+432, 69944, b+416, 1074864, 1)
	a = m.M
	l9 = m.ExcPending
	if l9 != 0 {
		goto a
	}
	tn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = tn
	to = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = to
	tp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = tp
	tq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = tq
	ma = 0
	ee = Fn1738(m, ma, 6)
	a = m.M
	mb = *(*int32)(unsafe.Add(a, _consts[5]))
	ef = ee + mb
	*(*int32)(unsafe.Add(a, uint32(ef)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(ef))) = e + 64
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = base.F64_convert_i32_u(ee)
	mc = *(*int32)(unsafe.Add(a, uint32(b)+3144))
	if mc == 0 {
		goto bt
	}
	tr = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = tr
	ts = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ts
	tt = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = tt
	tu = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = tu
	Fn529(m, b+5312, b+400, 69960, b+384, 1075080, 1)
	a = m.M
	md = m.ExcPending
	if md != 0 {
		goto a
	}
	tv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = tv
	tw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = tw
	tx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = tx
	ty = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = ty
	me = 0
	eg = Fn1738(m, me, 6)
	a = m.M
	mf = *(*int32)(unsafe.Add(a, _consts[5]))
	eh = eg + mf
	*(*int32)(unsafe.Add(a, uint32(eh)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(eh))) = e + 65
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = base.F64_convert_i32_u(eg)
	mg = *(*int32)(unsafe.Add(a, uint32(b)+3144))
	if mg == 0 {
		goto bu
	}
	tz = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = tz
	tA = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = tA
	tB = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = tB
	tC = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = tC
	Fn529(m, b+5312, b+368, 69984, b+352, 1075296, 1)
	a = m.M
	mh = m.ExcPending
	if mh != 0 {
		goto a
	}
	tD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = tD
	tE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = tE
	tF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = tF
	tG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = tG
	mi = 0
	ei = Fn1738(m, mi, 6)
	a = m.M
	mj = *(*int32)(unsafe.Add(a, _consts[5]))
	ej = ei + mj
	*(*int32)(unsafe.Add(a, uint32(ej)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(ej))) = e + 66
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = base.F64_convert_i32_u(ei)
	mk = *(*int32)(unsafe.Add(a, uint32(b)+3144))
	if mk == 0 {
		goto bv
	}
	tH = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = tH
	tI = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = tI
	tJ = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = tJ
	tK = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = tK
	Fn529(m, b+5312, b+336, 70000, b+320, 1075512, 1)
	a = m.M
	ml = m.ExcPending
	if ml != 0 {
		goto a
	}
	tL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = tL
	tM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = tM
	tN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = tN
	tO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = tO
	mm = 0
	ek = Fn1738(m, mm, 6)
	a = m.M
	mn = *(*int32)(unsafe.Add(a, _consts[5]))
	el = ek + mn
	*(*int32)(unsafe.Add(a, uint32(el)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(el))) = e + 67
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = base.F64_convert_i32_u(ek)
	mo = *(*int32)(unsafe.Add(a, uint32(b)+3144))
	if mo == 0 {
		goto bw
	}
	tP = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = tP
	tQ = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = tQ
	tR = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = tR
	tS = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = tS
	Fn529(m, b+5312, b+304, 70024, b+288, 1075728, 1)
	a = m.M
	mp = m.ExcPending
	if mp != 0 {
		goto a
	}
	tT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = tT
	tU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = tU
	tV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = tV
	tW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = tW
	mq = 0
	em = Fn1738(m, mq, 6)
	a = m.M
	mr = *(*int32)(unsafe.Add(a, _consts[5]))
	en = em + mr
	*(*int32)(unsafe.Add(a, uint32(en)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(en))) = e + 68
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = base.F64_convert_i32_u(em)
	ms = *(*int32)(unsafe.Add(a, uint32(b)+3144))
	if ms == 0 {
		goto bx
	}
	tX = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = tX
	tY = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = tY
	tZ = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = tZ
	t0 = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t0
	Fn529(m, b+5312, b+272, 70048, b+256, 1075944, 1)
	a = m.M
	mt = m.ExcPending
	if mt != 0 {
		goto a
	}
	t1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = t1
	t2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = t2
	t3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = t3
	t4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = t4
	mu = 0
	eo = Fn1738(m, mu, 6)
	a = m.M
	mv = *(*int32)(unsafe.Add(a, _consts[5]))
	ep = eo + mv
	*(*int32)(unsafe.Add(a, uint32(ep)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(ep))) = e + 69
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = base.F64_convert_i32_u(eo)
	mw = *(*int32)(unsafe.Add(a, uint32(b)+3144))
	if mw == 0 {
		goto by
	}
	t5 = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = t5
	t6 = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = t6
	t7 = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = t7
	t8 = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = t8
	Fn529(m, b+5312, b+240, 70072, b+224, 1076160, 1)
	a = m.M
	mx = m.ExcPending
	if mx != 0 {
		goto a
	}
	t9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = t9
	ua = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = ua
	ub = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = ub
	uc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = uc
	my = 0
	eq = Fn1738(m, my, 6)
	a = m.M
	mz = *(*int32)(unsafe.Add(a, _consts[5]))
	er = eq + mz
	*(*int32)(unsafe.Add(a, uint32(er)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(er))) = e + 70
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = base.F64_convert_i32_u(eq)
	mA = *(*int32)(unsafe.Add(a, uint32(b)+3144))
	if mA == 0 {
		goto bz
	}
	ud = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ud
	ue = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ue
	uf = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = uf
	ug = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ug
	Fn529(m, b+5312, b+208, 70088, b+192, 1076376, 1)
	a = m.M
	mB = m.ExcPending
	if mB != 0 {
		goto a
	}
	uh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = uh
	ui = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = ui
	uj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = uj
	uk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = uk
	mC = 0
	es = Fn1738(m, mC, 6)
	a = m.M
	mD = *(*int32)(unsafe.Add(a, _consts[5]))
	et = es + mD
	*(*int32)(unsafe.Add(a, uint32(et)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(et))) = e + 71
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = base.F64_convert_i32_u(es)
	mE = *(*int32)(unsafe.Add(a, uint32(b)+3144))
	if mE == 0 {
		goto bA
	}
	ul = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ul
	um = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = um
	un = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = un
	uo = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = uo
	Fn529(m, b+5312, b+176, 70112, b+160, 1076592, 1)
	a = m.M
	mF = m.ExcPending
	if mF != 0 {
		goto a
	}
	up = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = up
	uq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = uq
	ur = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = ur
	us = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = us
	mG = 0
	eu = Fn1738(m, mG, 6)
	a = m.M
	mH = *(*int32)(unsafe.Add(a, _consts[5]))
	ev = eu + mH
	*(*int32)(unsafe.Add(a, uint32(ev)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(ev))) = e + 72
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = base.F64_convert_i32_u(eu)
	mI = *(*int32)(unsafe.Add(a, uint32(b)+3144))
	if mI == 0 {
		goto bB
	}
	ut = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ut
	uu = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = uu
	uv = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = uv
	uw = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = uw
	Fn529(m, b+5312, b+144, 70128, b+128, 1076808, 1)
	a = m.M
	mJ = m.ExcPending
	if mJ != 0 {
		goto a
	}
	ux = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = ux
	uy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = uy
	uz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = uz
	uA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = uA
	mK = 0
	ew = Fn1738(m, mK, 6)
	a = m.M
	mL = *(*int32)(unsafe.Add(a, _consts[5]))
	ex = ew + mL
	*(*int32)(unsafe.Add(a, uint32(ex)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(ex))) = e + 73
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = base.F64_convert_i32_u(ew)
	mM = *(*int32)(unsafe.Add(a, uint32(b)+3144))
	if mM == 0 {
		goto bC
	}
	uB = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = uB
	uC = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = uC
	uD = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = uD
	uE = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = uE
	Fn529(m, b+5312, b+112, 70144, b+96, 1077024, 1)
	a = m.M
	mN = m.ExcPending
	if mN != 0 {
		goto a
	}
	uF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = uF
	uG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = uG
	uH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = uH
	uI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = uI
	mO = 0
	ey = Fn1738(m, mO, 6)
	a = m.M
	mP = *(*int32)(unsafe.Add(a, _consts[5]))
	ez = ey + mP
	*(*int32)(unsafe.Add(a, uint32(ez)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(ez))) = e + 74
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = base.F64_convert_i32_u(ey)
	mQ = *(*int32)(unsafe.Add(a, uint32(b)+3144))
	if mQ == 0 {
		goto bD
	}
	uJ = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = uJ
	uK = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = uK
	uL = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = uL
	uM = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = uM
	Fn529(m, b+5312, b+80, 70160, b+64, 1077240, 1)
	a = m.M
	mR = m.ExcPending
	if mR != 0 {
		goto a
	}
	uN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = uN
	uO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = uO
	uP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = uP
	uQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = uQ
	mS = 0
	eA = Fn1738(m, mS, 6)
	a = m.M
	mT = *(*int32)(unsafe.Add(a, _consts[5]))
	eB = eA + mT
	*(*int32)(unsafe.Add(a, uint32(eB)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(eB))) = e + 75
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = base.F64_convert_i32_u(eA)
	mU = *(*int32)(unsafe.Add(a, uint32(b)+3144))
	if mU == 0 {
		goto bE
	}
	uR = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = uR
	uS = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = uS
	uT = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = uT
	uU = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = uU
	Fn529(m, b+5312, b+48, 70184, b+32, 1077456, 1)
	a = m.M
	mV = m.ExcPending
	if mV != 0 {
		goto a
	}
	uV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = uV
	uW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = uW
	f6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = f6
	f7 = 4679562169744883712
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = f7
	uX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	uY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = f7
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f6
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = uY
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = uX
	Fn529(m, b+5312, b+16, 70208, b, 1077528, 1)
	a = m.M
	mW = m.ExcPending
	if mW == 0 {
		f8 = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f8
		*(*int64)(unsafe.Add(a, uint32(l0))) = f8
		m.G0 = b + 7360
		return
	}
a:
	return
D:
	gm = Fn1760(m, aD, 37)
	a = m.M
	c = gm
	goto E
V:
	h6 = Fn1760(m, bW, 7)
	a = m.M
	x = h6
	goto W
X:
	bZ = bX
	goto Y
Z:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(b0)
	goto ae
ah:
	iy = Fn1760(m, cb, 7)
	a = m.M
	A = iy
	goto ai
aj:
	ce = cc
	goto ak
am:
	iM = Fn1760(m, cl, 7)
	a = m.M
	D = iM
	goto an
ao:
	co = cm
	goto ap
bE:
	Fn1758(m, 42, 67216)
	a = m.M
	nv = m.ExcPending
	if nv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	Fn1758(m, 42, 67216)
	a = m.M
	nu = m.ExcPending
	if nu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	Fn1758(m, 42, 67216)
	a = m.M
	nt = m.ExcPending
	if nt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	Fn1758(m, 42, 67216)
	a = m.M
	ns = m.ExcPending
	if ns != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	Fn1758(m, 42, 67216)
	a = m.M
	nr = m.ExcPending
	if nr != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	Fn1758(m, 42, 67216)
	a = m.M
	nq = m.ExcPending
	if nq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
by:
	Fn1758(m, 42, 67216)
	a = m.M
	np = m.ExcPending
	if np != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	Fn1758(m, 42, 67216)
	a = m.M
	no = m.ExcPending
	if no != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	Fn1758(m, 42, 67216)
	a = m.M
	nn = m.ExcPending
	if nn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	Fn1758(m, 42, 67216)
	a = m.M
	nm = m.ExcPending
	if nm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	Fn1758(m, 42, 67216)
	a = m.M
	nl = m.ExcPending
	if nl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	Fn1758(m, 42, 67216)
	a = m.M
	nk = m.ExcPending
	if nk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	Fn1758(m, 42, 67216)
	a = m.M
	nj = m.ExcPending
	if nj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
br:
	Fn1758(m, 42, 67216)
	a = m.M
	ni = m.ExcPending
	if ni != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	Fn1758(m, 42, 67216)
	a = m.M
	nh = m.ExcPending
	if nh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	Fn1758(m, 42, 67216)
	a = m.M
	ng = m.ExcPending
	if ng != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	Fn1758(m, 42, 67216)
	a = m.M
	nf = m.ExcPending
	if nf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	Fn1758(m, 42, 67216)
	a = m.M
	ne = m.ExcPending
	if ne != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	Fn1758(m, 42, 67216)
	a = m.M
	nd = m.ExcPending
	if nd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	Fn1758(m, 42, 67216)
	a = m.M
	nc = m.ExcPending
	if nc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	Fn1758(m, 42, 67216)
	a = m.M
	nb = m.ExcPending
	if nb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	Fn1758(m, 42, 67216)
	a = m.M
	na = m.ExcPending
	if na != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	Fn1758(m, 42, 67216)
	a = m.M
	m9 = m.ExcPending
	if m9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	Fn1758(m, 42, 67216)
	a = m.M
	m8 = m.ExcPending
	if m8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	Fn1758(m, 42, 67216)
	a = m.M
	m7 = m.ExcPending
	if m7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	Fn1758(m, 42, 67216)
	a = m.M
	m6 = m.ExcPending
	if m6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
be:
	Fn1758(m, 42, 67216)
	a = m.M
	m5 = m.ExcPending
	if m5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	Fn1758(m, 42, 67216)
	a = m.M
	m4 = m.ExcPending
	if m4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	Fn1758(m, 42, 67216)
	a = m.M
	m3 = m.ExcPending
	if m3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	Fn1758(m, 42, 67216)
	a = m.M
	m2 = m.ExcPending
	if m2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	Fn1758(m, 42, 67216)
	a = m.M
	m1 = m.ExcPending
	if m1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	Fn1758(m, 42, 67216)
	a = m.M
	m0 = m.ExcPending
	if m0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
as:
	Fn1758(m, 42, 67216)
	a = m.M
	mZ = m.ExcPending
	if mZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	Fn1758(m, 42, 67216)
	a = m.M
	mY = m.ExcPending
	if mY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	Fn1758(m, 42, 67216)
	a = m.M
	mX = m.ExcPending
	if mX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
at:
	i8 = Fn1760(m, cB, 7)
	a = m.M
	G = i8
	goto au
av:
	cE = cC
	goto aw
az:
	ju = Fn1760(m, cJ, 7)
	a = m.M
	J = ju
	goto aA
aB:
	cM = cK
	goto aC
aD:
	*(*uint16)(unsafe.Add(a, uint32(cN)+6)) = uint16(cO)
	goto aI
aM:
	if c1 == 6 {
		goto bF
	}
	gb = float64(0)
bG:
	aB = gb
	goto aS
aO:
	j2 = *(*int32)(unsafe.Add(a, uint32(an)+4))
	o = *(*int64)(unsafe.Add(a, uint32(c2+j2)))
	if o == 0 {
		fQ = 0
		*(*int64)(unsafe.Add(a, uint32(g)+40)) = fQ
		*(*int64)(unsafe.Add(a, uint32(g)+32)) = fQ
		goto b
	}
	if !(18444492273895866367 < uint64(o)) {
		*(*int64)(unsafe.Add(a, uint32(g)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(g)+32)) = o
		goto b
	}
	if o&4398046511104 != 0 {
		Fn1739(m, g+32, o)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto b
aQ:
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(p))) = 4665148671816368128
	goto C
aP:
	py = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(g))) = py
	pz = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = pz
	Fn732(m, g+32, g)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 195
	vn = *(*float64)(unsafe.Add(a, uint32(g)+32))
	*(*float64)(unsafe.Add(a, uint32(p))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(vn))
	goto C
aR:
	vo = *(*float64)(unsafe.Add(a, uint32(c4)))
	ao = base.I32_trunc_sat_f64_u(vo)
	if c5 == ao {
		s = 1
		goto c
	}
	j3 = 0
	ap = *(*int32)(unsafe.Add(a, _consts[5]))
	aq = ap + ao
	j4 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if j4 != c6 {
		goto bH
	}
	if fS == 195 {
		goto bI
	}
	j5 = Fn1848(m, c5, ao, c6)
	a = m.M
	s = j5
	goto c
bH:
	s = j3
	goto c
bI:
	pC = *(*int64)(unsafe.Add(a, uint32(aq+4)))
	pD = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[28])))
	pE = *(*int64)(unsafe.Add(a, uint32(aq+4)))
	pF = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[28])))
	s = base.B2i32(pC == pD) & base.B2i32(pE == pF)
	goto c
bF:
	gb = float64(1)
	goto bG
aT:
	pG = *(*int64)(unsafe.Add(a, _consts[23]))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = pG
	pH = *(*int64)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = pH
	Fn1867(m, b+5312, b+1520, 67584, 1064496)
	a = m.M
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = aA
	gd = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = gd
	*(*uint8)(unsafe.Add(a, uint32(d)+208)) = uint8(aA)
	*(*float64)(unsafe.Add(a, uint32(d)+200)) = gd
	if uint32(base.I32_wrap_i64(aA)) < 3 {
		goto q
	}
	goto aU
aW:
	kp = Fn1760(m, dn, 7)
	a = m.M
	O = kp
	goto aX
aY:
	dq = do
	goto aZ
a0:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(dr)
	goto a5
a7:
	kT = Fn1760(m, dw, 7)
	a = m.M
	R = kT
	goto a8
a9:
	dz = dx
	goto ba
}
func Fn196(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var bx, e7, b, o, by, n, ak, e8, e9, fa, fb, fc, fd, fe, ff, fg int32
	var fh, bz, bA, fi, fj, bB, al, am, C, bC, fk, fl, bD, fm, bE, fn int32
	var bF, bG, d, bH, fo, fp, fq, fr, fs, ft, an, j, N, bI, fu, fv int32
	var fw, fx, fy, fz, fA, fB, fC, fD, fE, bJ, bK, fF, fG, bL, ao, ap int32
	var D, bM, fH, fI, bN, fJ, bO, fK, bP, bQ, c, bR, fL, fM, fN, fO int32
	var fP, fQ, fR, bS, fS, fT, fU, fV, bT, fW, fX, bU, fY, aq, ar, k int32
	var O, bV, fZ, f0, f1, bW, as, f2, f3, f4, E, at, v, f5, f6, f int32
	var bX, au, f7, f8, f9, bY, bZ, b0, b1, av, ga, aw, ax, gb, gc, gd int32
	var ge, gf, gg, F, ay, gh, gi, gj, P, gk, az, gl, gm, gn, Q, gp int32
	var b2, w, gq, gr, g, b3, aA, gs, gt, gu, b4, b5, b6, b7, aB, gv int32
	var aC, aD, gw, gx, G, R, b8, gy, gz, gA, b9, gB, ca, cb, gC, gD int32
	var gE, cc, cd, ce, aE, gF, cf, cg, gG, gH, aF, aG, aH, ch, ci, cj int32
	var ck, aI, S, T, cl, gI, gJ, gK, cm, gL, cn, co, gM, gN, gO, gP int32
	var gQ, gR, gS, gT, cp, cq, cr, aJ, U, gU, gV, gW, H, V, cs, gX int32
	var ct, gY, aK, cu, cv, gZ, g0, cw, g1, g2, g3, g4, g5, g6, g7, g8 int32
	var g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho int32
	var hp, hq, hr, hs, ht, hu, cx, aL, hv, hw, hx, I, aM, x, hy, hz int32
	var h, cy, aN, hA, hB, hC, cz, cA, cB, cC, aO, hD, aP, aQ, hE, hF int32
	var hG, hH, hI, hJ, J, hK, aR, hL, hM, hN, W, hO, cD, y, hP, hQ int32
	var i, cE, aS, hR, hS, hT, cF, cG, cH, cI, aT, hU, aU, aV, hV, hW int32
	var K, X, cJ, hX, hY, hZ, cK, h0, cL, cM, h1, h2, h3, cN, cO, cP int32
	var aW, h4, cQ, cR, h5, h6, aX, aY, aZ, cS, cT, cU, cV, a0, Y, Z int32
	var cW, h7, h8, h9, cX, ia, cY, cZ, ib, ic, id, ie, ig, ih, ii, ij int32
	var c0, c1, c2, a1, aa, ik, il, im, L, ab, c3, in, c4, io, a2, c5 int32
	var c6, ip, iq, c7, ir, is, it, iu, iv, iw, ix, iy, iz, iA, iB, iC int32
	var iD, iE, iF, iG, iH, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS int32
	var iT, iU, iV, l, iW, iX, iY, iZ, i0, i1, i2, i3, i4, c8, c9, a3 int32
	var da, db, i5, a4, i6, i7 int32
	var e, i8, i9, ja, jb, jc, jd, dc, dd, je, jf, de, df, jg, jh, dg int64
	var dh, ji, jj, di, dj, jk, jl, a5, dk, jm, jn, dl, dm, jo, jp, jq int64
	var jr, js, jt, ju, jv, jw, jx, dn, jy, jz, jA, jB, jC, jD, do, jE int64
	var jF, jG, jH, jI, jJ, jK, dp, jL, jM, jN, jO, jP, jQ, jR, jS, jT int64
	var jU, jV, jW, jX, jY, jZ, j0, j1, j2, j3, a6, dq, dr, ds, dt, j4 int64
	var j5, j6, j7, j8, j9, ka, kb, kc, du, dv, dw, dx, kd, ke, kf, kg int64
	var kh, ki, kj, kk, kl, dy, km, kn, ko, kp, kq, kr, ks, kt, ku, kv int64
	var a7, kw, kx, a8, ky, kz, dz, r, dA, dB, kA, kB, kC, kD, kE, dC int64
	var dD, kF, a9, kG, kH, kI, ba, dE, kJ, kK, bb, kL, kM, kN, kO, dF int64
	var s, dG, dH, kP, kQ, kR, kS, kT, dI, kU, kV, kW, kX, kY, kZ, dJ int64
	var dK, k0, k1, k2, k3, k4, k5, k6, k7, k8, dL, dM, dN, dO, dP, k9 int64
	var la, lb, lc, ld, le, lf, z, dQ, lg, lh, li, lj, lk, ll, lm, ln int64
	var lo, lp, lq, lr, ls, lt, lu, lv, lw, dR, dS, dT, dU, dV, ac, dW int64
	var dX, lx, ly, lz, lA, dY, lB, lC, lD, lE, lF, lG, lH, lI, lJ, lK int64
	var lL, lM, lN, lO, lP, lQ, lR, lS, lT, lU, lV, lW, lX, lY, lZ, l6 int64
	var l7, l8, l9, ma, mb, mc, md, me, mf, mg, mh, mi, mj, mk, ad, ml int64
	var mm, mn, mo, mp, mq, mr, ms, mt, mu, mv, mw, mx, my, mz, mA, mB int64
	var mC, mD, mE, mF, mG, mH, mI, mJ, mK, mL, mM, mN, mO, mP, mQ, mR int64
	var mS, mT, mU, mV, mW, mX, mY, mZ, m0, m1, m2, m3, m4, m5, m6, m7 int64
	var m8, m9, na, nb, nc, nd, ne, nf, ng, nh, ni, nj, nk, nl, nm, nn int64
	var no, np, nq, nr, ns, dZ, nt, nu, nv, nw, nx, ny, bc, nz, nA, bd int64
	var nB, nC, d0, t, d1, d2, nD, nE, nF, nG, nH, d3, d4, nI, nJ, be int64
	var nK, nL, nM, nN, d5, u, d6, d7, nO, nP, nQ, nR, nS, d8, nT, nU int64
	var nV, nW, d9, ea, nX, nY, nZ, n0, n1, n2, n3, n4, n5, eb, ec, ed int64
	var ee, ef, n6, n7, n8, n9, oa, ob, oc, A, od, oe, of, og, oh, oi int64
	var oj, ok, ol, om, eg, eh, on, oo, op, oq, or, os, ot, ei, ej, ek int64
	var el, em, ae, en, eo, ou, ov, ow, ox, ep, eq, er, es, et, oy, oz int64
	var oA, oB, oC, oD, oE, oF, oG, oH, oI, oJ, oK, oL, oM, oN, oO, oP int64
	var oQ, oR, oS, oT, oU, oV, oW, oX, oY, oZ, o0, o1, o2, o3, o4, o5 int64
	var o6, o7, o8, o9, pa, pb, pc, pd, af, pe, pf, pg, ph, pi, pj, pk int64
	var pl, pm, pn, po, pp, pq, pr, ps, pt, pu, pv, pw, px, py, pz, pA int64
	var pB, pC, pD, pE, pF, pG, pH, pI, pJ, pK, pL, pM, pN, pO, pP, pQ int64
	var pR, pS, pT, pU, pV, pW, pX, pY, pZ, p0, p1, p2, p3, p4, p5, p6 int64
	var p7, p8, p9, qa, qb, qc, qd, qe, qf, qg, qh, qi, qj, qk, ql, qm int64
	var qn, qo, qp, qq, qr, qs, qt, qu, qv, qw, eu, qx, qy, qz, qA, qB int64
	var qC, qD, qE, qF, qG, qH, qI, qJ, qK, qL, qM, qN, qO, qP, qQ, qR int64
	var qS, qT, qU, qV, qW, qX, qY, qZ int64
	var q0, bf, bg, ev, q1, q2, q3, ew, bh, bi, ex, bj, bk, ey, ez, eA float64
	var bl, eB, q4, q5, q6, eC, eD, eE, eF, eG, bm, q7, eH, eI, eJ, eK float64
	var bn, q8, q9, ra, eL, bo, bp, eM, eN, rb, rc, bq, eO, eP, rd, ag float64
	var re, rf, p, rg, eQ, ah, rh, ri, br, eR, eS, eT, eU, bs, eV, rj float64
	var rk, rl, B, eW, rm, eX, eY, eZ, e0, bt, rn, ro, rp, e1, bu, bv float64
	var e2, e3, rq, rr, bw, e4, e5, rs, ai, rt, ru, q, rv, e6, aj, rw float64
	var rx, ry float64
	_, _, _, _, _, _, _, _, _, _ = fh, fj, fk, fp, fr, fE, fG, fH, fM, fO
	bx = 0
	e7 = m.G0
	b = e7 - 6752
	m.G0 = b
	o = b + 4456
	by = -1
	n = bx
	ak = bx
as:
	switch by + -1 {
	case 0:
		d = n
		bH = ak
		goto P
	case 1:
		c = n
		bR = ak
		goto Q
	default:
	}
	if 33030144 <= uint32(b+4560) {
		goto R
	}
	e8 = *(*int32)(unsafe.Add(a, _consts[10]))
	if uint32(e8-(b+4560)) < 131073 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = n
	Fn390(m, b+4560)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
R:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = n
	i8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = i9
	Fn1867(m, b+4528, b+2936, 94072, 1159176)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	ja = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = jb
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = n
	jc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = jd
	Fn1867(m, b+4128, b+2920, 67256, 1159248)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	dc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = dc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = n
	je = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = jf
	Fn1867(m, b+4112, b+2904, 94096, 1159320)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = df
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = df
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = de
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = n
	jg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = jh
	Fn1867(m, b+4096, b+2888, 92968, 1159392)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	dg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = dg
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = n
	ji = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = jj
	Fn1867(m, b+4080, b+2872, 94112, 1159464)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	di = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = di
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = n
	jk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = jl
	Fn1867(m, b+4064, b+2856, 83880, 1159536)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = a5
	dk = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = a5
	if base.I32_wrap_i64(a5) != 7 {
		goto S
	}
	q0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	if base.I32_trunc_sat_f64_u(q0) != 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	jm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = jn
	Fn1867(m, b+4048, b+1400, 93984, 1159608)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	fh = 0
	bz = *(*int32)(unsafe.Add(a, _consts[88]))
	bA = bz + 1
	*(*int32)(unsafe.Add(a, _consts[88])) = bA
	dl = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = dl
	fi = *(*int32)(unsafe.Add(a, _consts[89]))
	if bz < fi {
		bE = bA
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	fj = 0
	bB = *(*int32)(unsafe.Add(a, _consts[88]))
	al = *(*int32)(unsafe.Add(a, _consts[89]))
	if bB <= al {
		bC = al
		goto at
	}
	am = al
au:
	if am != 0 {
		goto av
	}
	C = 8
aw:
	if C < bB {
		am = C
		goto au
	}
	*(*int32)(unsafe.Add(a, _consts[89])) = C
	bC = C
at:
	fk = 0
	fl = *(*int32)(unsafe.Add(a, _consts[90]))
	bD = Fn386(m, fl, bC*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[90])) = bD
	if bD != 0 {
		goto ax
	}
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	goto ay
b:
	goto az
a:
	i4 = int32(m.ExcTag)
	qZ = int64(m.ExcVals[0])
	m.ExcPending = 0
	if i4 == 0 {
		goto aA
	}
	m.ExcPending = 1
aB:
	return
c:
	iW = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if iW != 0 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = l
	Fn1758(m, 42, 67216)
	a = m.M
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	goto b
f:
	m.G0 = b + 6752
	return
U:
	nv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = nv
	nw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(l4))) = nw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = d
	nx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = nx
	ny = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ny
	Fn1867(m, b+4016, b+1352, 93744, 1232112)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	br = *(*float64)(unsafe.Add(a, uint32(b)+4016))
	bc = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = bc
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = br
	if 1 < uint64(bc+-1) {
		goto aD
	}
	eR = float64(0)
	cx = base.F64_gt(br, eR) | base.F64_lt(br, eR)
	if cx == 0 {
		goto o
	}
	if cx != 0 {
		goto aE
	}
	eS = float64(1)
aF:
	B = eS
p:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = B
	eW = float64(0)
	if base.F64_gt(B, eW)|base.F64_lt(B, eW) != 1 {
		goto aG
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 2
	hK = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	rm = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = base.F64_convert_i32_u(base.B2i32(hK != 7) | base.B2i32(base.I32_trunc_sat_f64_u(rm) != 0))
aG:
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	if 1 < uint64(d4+-1) {
		goto aH
	}
	eX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	eY = float64(0)
	if base.F64_gt(eX, eY)|base.F64_lt(eX, eY) == 1 {
		goto V
	}
	l = d
	goto c
d:
	nt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = nt
	nu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = nu
	goto U
Q:
	if bR != 0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	jS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = jZ
	Fn197(m, l0, l1, b+1464, b+1448, b+1432, b+1416)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	fM = 0
	fN = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, _consts[88])) = fN + -1
	goto f
S:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	jC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = jD
	Fn1867(m, b+3600, b+2840, 69144, 1234416)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	do = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = do
	jE = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = jE
	if base.I32_wrap_i64(do) != 72 {
		goto aJ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = 1
	fx = *(*int32)(unsafe.Add(a, _consts[5]))
	q1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	fy = *(*int32)(unsafe.Add(a, uint32(fx+base.I32_trunc_sat_f64_u(q1))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = base.F64_convert_i32_u(fy)
aK:
	jH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = jI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = jK
	Fn1867(m, b+3584, b+2808, 83024, 1234488)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	dp = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = dp
	jL = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = jL
	if base.I32_wrap_i64(dp) != 72 {
		goto aL
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = 1
	fB = *(*int32)(unsafe.Add(a, _consts[5]))
	q2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	fC = *(*int32)(unsafe.Add(a, uint32(fB+base.I32_trunc_sat_f64_u(q2))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = base.F64_convert_i32_u(fC)
aM:
	fE = 0
	bJ = *(*int32)(unsafe.Add(a, _consts[88]))
	bK = bJ + 1
	*(*int32)(unsafe.Add(a, _consts[88])) = bK
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = jR
	fF = *(*int32)(unsafe.Add(a, _consts[89]))
	if bJ < fF {
		bO = bK
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	fG = 0
	bL = *(*int32)(unsafe.Add(a, _consts[88]))
	ao = *(*int32)(unsafe.Add(a, _consts[89]))
	if bL <= ao {
		bM = ao
		goto aN
	}
	ap = ao
aO:
	if ap != 0 {
		goto aP
	}
	D = 8
aQ:
	if D < bL {
		ap = D
		goto aO
	}
	*(*int32)(unsafe.Add(a, _consts[89])) = D
	bM = D
aN:
	fH = 0
	fI = *(*int32)(unsafe.Add(a, _consts[90]))
	bN = Fn386(m, fI, bM*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[90])) = bN
	if bN != 0 {
		goto aR
	}
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	if bH != 0 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = d
	jo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = jv
	Fn197(m, l0, l1, b+56, b+40, b+24, b+8)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	fp = 0
	fq = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, _consts[88])) = fq + -1
	goto f
T:
	fn = *(*int32)(unsafe.Add(a, _consts[90]))
	bF = fn + bE*164 + -164
	bG = b + 2956
	if bG == 0 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(bF))) = bG
	d = o
	bH = 0
	goto P
ax:
	fm = *(*int32)(unsafe.Add(a, _consts[88]))
	bE = fm
	goto T
av:
	C = am << 1
	goto aw
aT:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	fr = 0
	fs = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, _consts[88])) = fs + -1
	jw = *(*int64)(unsafe.Add(a, _consts[93]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = jw
	jx = *(*int64)(unsafe.Add(a, _consts[94]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = jx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = d
	Fn187(m, b+4032, l1)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	bf = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 37
	an = *(*int32)(unsafe.Add(a, _consts[5]))
	j = an + l1
	bg = *(*float64)(unsafe.Add(a, uint32(j)+1144))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1152)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = base.I64_extend_i32_u(N)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = bg
	ev = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	dn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	if dn != 1 {
		goto aU
	}
	if N != 1 {
		goto d
	}
	if base.F64_ne(ev, bg) != 0 {
		goto d
	}
X:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = d
	Fn186(m, b+4416, l1)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	goto U
aU:
	bI = base.I32_wrap_i64(dn)
	if bI&-129 != 67 {
		goto aV
	}
	if N&127 == 67 {
		goto aW
	}
aV:
	if bI != N {
		goto d
	}
	if base.I32_trunc_sat_f64_u(ev) == base.I32_trunc_sat_f64_u(bg) {
		goto X
	}
	goto d
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = d
	jy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = jB
	fu = Fn1850(m, b+1384, b+1368)
	a = m.M
	if fu == 0 {
		goto d
	}
	goto X
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	jF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = jG
	Fn1167(m, b+4416, b+2824)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	goto aK
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o
	jM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = jN
	Fn1167(m, b+3568, b+2792)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	jO = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = jP
	goto aM
W:
	fK = *(*int32)(unsafe.Add(a, _consts[90]))
	bP = fK + bO*164 + -164
	bQ = b + 2956
	if bQ == 0 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(bP)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(bP))) = bQ
	c = o
	bR = 0
	goto Q
aR:
	fJ = *(*int32)(unsafe.Add(a, _consts[88]))
	bO = fJ
	goto W
aP:
	D = ap << 1
	goto aQ
aX:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	fO = 0
	fP = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, _consts[88])) = fP + -1
	j0 = *(*int64)(unsafe.Add(a, _consts[93]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = j0
	j1 = *(*int64)(unsafe.Add(a, _consts[94]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = j1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	Fn187(m, b+3552, l1)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = j3
	Fn1867(m, b+3536, b+2776, 69144, 1234560)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = a6
	dq = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = a6
	bS = base.I32_wrap_i64(a6)
	if bS == 72 {
		goto aY
	}
	if bS != 0 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	Fn1758(m, 42, 67216)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	goto b
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	kb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = kc
	Fn1867(m, b+3456, b+2680, 83024, 1234704)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	du = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = du
	ew = *(*float64)(unsafe.Add(a, uint32(b)+3456))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ew
	bT = base.I32_wrap_i64(du)
	if bT == 72 {
		goto a0
	}
	if bT != 0 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	Fn1758(m, 42, 67216)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	goto b
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = ka
	Fn529(m, b+3472, b+2712, 304, b+2696, 1234632, 1)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	goto Y
aY:
	dr = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = dr
	ds = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = ds
	dt = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = dt
	q3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(q3))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = dr
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = j6
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = ds
	Fn610(m, b+3488, b+2760, b+2744, b+2728)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	goto Y
Z:
	kk = *(*int64)(unsafe.Add(a, uint32(aq)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(aq)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = kl
	bh = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = 37
	ar = *(*int32)(unsafe.Add(a, _consts[5]))
	k = ar + l1
	bi = *(*float64)(unsafe.Add(a, uint32(k)+1144))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1152)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = base.I64_extend_i32_u(O)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = bi
	ex = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	dy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	if dy != 1 {
		goto a2
	}
	if O != 1 {
		goto e
	}
	if base.F64_ne(ex, bi) != 0 {
		goto e
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	Fn186(m, b+4352, l1)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
a3:
	ks = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(l4))) = kt
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	ku = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = kv
	Fn1867(m, b+3392, b+2552, 93744, 1234848)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	bj = *(*float64)(unsafe.Add(a, uint32(b)+3392))
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = a7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = bj
	if 1 < uint64(a7+-1) {
		goto a4
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = 2
	bk = float64(0)
	bW = base.F64_gt(bj, bk) | base.F64_lt(bj, bk)
	if bW != 0 {
		goto a5
	}
	ey = float64(1)
a6:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = ey
	if bW == 0 {
		goto q
	}
ab:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = a9
	kG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = kG
	if 1 < uint64(a9+-1) {
		goto a7
	}
	eD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	eE = float64(0)
	if base.F64_gt(eD, eE)|base.F64_lt(eD, eE) == 1 {
		goto ac
	}
r:
	dE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	if 1 < uint64(dE+-1) {
		goto a8
	}
	eH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	eI = float64(0)
	if base.F64_gt(eH, eI)|base.F64_lt(eH, eI) != 1 {
		l = c
		goto c
	}
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	kL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = kM
	Fn1867(m, b+4304, b+2456, 31320, 1234920)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	if b2 != 33 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	kN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = kN
	kO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = kO
	w = b + 3360
	gq = 0
	gr = m.G0
	g = gr - 48
	m.G0 = g
	b3 = *(*int32)(unsafe.Add(a, _consts[5]))
	q8 = *(*float64)(unsafe.Add(a, uint32(b+2440)))
	aA = b3 + base.I32_trunc_sat_f64_u(q8)
	gs = *(*int32)(unsafe.Add(a, uint32(aA)))
	if gs == gq {
		goto bb
	}
	gt = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	if gt != 0 {
		goto bc
	}
bb:
	dF = 0
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = dF
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = dF
g:
	dH = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = dH
	kP = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = kP
	b4 = base.I32_wrap_i64(dH)
	if b4 == 33 {
		goto bd
	}
	if b4 != 6 {
		goto be
	}
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(w))) = 4665131079630323712
ad:
	m.G0 = g + 48
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	kS = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = kT
	b5 = b + 2424
	b6 = 7648
	b7 = 8
	dI = *(*int64)(unsafe.Add(a, uint32(b5)+8))
	if dI&-129 == 67 {
		goto bf
	}
	G = 0
h:
	bo = base.F64_convert_i32_s(G)
bg:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = bo
	if base.F64_eq(bo, float64(0)) != 0 {
		goto bh
	}
	kY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = kZ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = 37
	bp = *(*float64)(unsafe.Add(a, uint32(k)+1144))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1152)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = base.I64_extend_i32_u(R)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = bp
	eM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	if dJ != 1 {
		goto bi
	}
	eN = float64(0)
	dK = 7
	if R != 1 {
		ad = dK
		ah = eN
		goto s
	}
	if base.F64_eq(eM, bp) != 0 {
		goto t
	}
	ad = dK
	ah = eN
s:
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = ad
	*(*float64)(unsafe.Add(a, uint32(l4))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	ml = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = ml
	mm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = mm
	mn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = mn
	mo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = mo
	mp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = mp
	mq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = mq
	Fn198(m, b+4224, l1, b+1896, b+1880, b+1864)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	mr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ms
	Fn1867(m, b+3344, b+1848, 98136, 1236360)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	rh = *(*float64)(unsafe.Add(a, uint32(b)+3344))
	mt = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = mt
	*(*float64)(unsafe.Add(a, uint32(l2))) = rh
	he = *(*int32)(unsafe.Add(a, uint32(c)))
	if he != 32 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	mu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = mu
	mv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = mv
	Fn1867(m, b+3328, b+1720, 98072, 1236432)
	a = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	mw = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = mw
	ri = *(*float64)(unsafe.Add(a, uint32(b)+3328))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = ri
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	mx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = mx
	my = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = my
	Fn1867(m, b+4192, b+1704, 98088, 1236504)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	mz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = mz
	mA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = mA
	mB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = mB
	mC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = mC
	mD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = mD
	mE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = mE
	Fn734(m, b+3312, b+1688, b+1672, b+1656)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	mF = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = mF
	mG = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = mG
bk:
	hm = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if hm != 0 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	Fn1758(m, 42, 67216)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	goto b
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	bU = b + 4368
	kg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = kj
	Fn529(m, bU, b+2616, 304, b+2600, 1234776, 1)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	aq = bU
	goto Z
a0:
	dv = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = dv
	dw = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = dw
	dx = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = dx
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ew))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = dv
	kd = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = kf
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = dw
	Fn610(m, b+3408, b+2664, b+2648, b+2632)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	aq = b + 4272
	goto Z
e:
	kq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = kr
	goto a3
a2:
	bV = base.I32_wrap_i64(dy)
	if bV&-129 != 67 {
		goto bm
	}
	if O&127 == 67 {
		goto bn
	}
bm:
	if bV != O {
		goto e
	}
	if base.I32_trunc_sat_f64_u(ex) == base.I32_trunc_sat_f64_u(bi) {
		goto aa
	}
	goto e
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	km = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = kp
	fZ = Fn1850(m, b+2584, b+2568)
	a = m.M
	if fZ == 0 {
		goto e
	}
	goto aa
q:
	at = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if at != 33 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	ky = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = kz
	v = b + 3376
	f5 = 0
	f6 = m.G0
	f = f6 - 48
	m.G0 = f
	bX = *(*int32)(unsafe.Add(a, _consts[5]))
	q4 = *(*float64)(unsafe.Add(a, uint32(b+2520)))
	au = bX + base.I32_trunc_sat_f64_u(q4)
	f7 = *(*int32)(unsafe.Add(a, uint32(au)))
	if f7 == f5 {
		goto bp
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(au)+8))
	if f8 != 0 {
		goto bq
	}
bp:
	dz = 0
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = dz
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = dz
i:
	dB = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = dB
	kA = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = kA
	bY = base.I32_wrap_i64(dB)
	if bY == 33 {
		goto br
	}
	if bY != 6 {
		goto bs
	}
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(v))) = 4665131079630323712
ae:
	m.G0 = f + 48
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	kD = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = kE
	bZ = b + 2504
	b0 = 7664
	b1 = 6
	dC = *(*int64)(unsafe.Add(a, uint32(bZ)+8))
	if dC&-129 == 67 {
		goto bt
	}
	F = 0
j:
	eC = base.F64_convert_i32_s(F)
bu:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = eC
	dD = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = dD
	kF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = kF
	goto ab
a4:
	if a7 == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	kw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = kx
	as = b + 2536
	a8 = *(*int64)(unsafe.Add(a, uint32(as)+8))
	if a8 != 1 {
		goto bv
	}
	ez = *(*float64)(unsafe.Add(a, uint32(as)))
	eA = float64(0)
	E = base.F64_gt(ez, eA) | base.F64_lt(ez, eA)
u:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = 2
	if E != 0 {
		goto bw
	}
	eB = float64(1)
bx:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = eB
	if E != 0 {
		goto ab
	}
	goto q
a5:
	ey = bk
	goto a6
bv:
	bl = *(*float64)(unsafe.Add(a, uint32(as)))
	if a8&-129 == 67 {
		f2 = 0
		f3 = *(*int32)(unsafe.Add(a, _consts[5]))
		f4 = *(*int32)(unsafe.Add(a, uint32(f3+base.I32_trunc_sat_f64_u(bl))))
		E = base.B2i32(f4 != f2)
		goto u
	}
	if a8 == 4 {
		E = base.F64_ne(bl, float64(0))
		goto u
	}
	E = base.B2i32(base.I32_trunc_sat_f64_u(bl) != 0)
	goto u
bw:
	eB = float64(0)
	goto bx
bo:
	eC = base.F64_convert_i32_u(base.B2i32(2 < uint32(at&-5)) & base.B2i32(at&-129 != 67))
	goto bu
bq:
	f9 = *(*int32)(unsafe.Add(a, uint32(au)+4))
	r = *(*int64)(unsafe.Add(a, uint32(bX+f9)))
	if r == 0 {
		dA = 0
		*(*int64)(unsafe.Add(a, uint32(f)+40)) = dA
		*(*int64)(unsafe.Add(a, uint32(f)+32)) = dA
		goto i
	}
	if !(18444492273895866367 < uint64(r)) {
		*(*int64)(unsafe.Add(a, uint32(f)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(f)+32)) = r
		goto i
	}
	if r&4398046511104 != 0 {
		Fn1739(m, f+32, r)
		a = m.M
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto i
bs:
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(v))) = 4665148671816368128
	goto ae
br:
	kB = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = kC
	Fn732(m, f+32, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 195
	q5 = *(*float64)(unsafe.Add(a, uint32(f)+32))
	*(*float64)(unsafe.Add(a, uint32(v))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(q5))
	goto ae
bt:
	q6 = *(*float64)(unsafe.Add(a, uint32(bZ)))
	av = base.I32_trunc_sat_f64_u(q6)
	if b0 == av {
		F = 1
		goto j
	}
	ga = 0
	aw = *(*int32)(unsafe.Add(a, _consts[5]))
	ax = aw + av
	gb = *(*int32)(unsafe.Add(a, uint32(ax)))
	if gb != b1 {
		goto by
	}
	if dC == 195 {
		goto bz
	}
	gc = Fn1848(m, b0, av, b1)
	a = m.M
	F = gc
	goto j
by:
	F = ga
	goto j
bz:
	gd = *(*int32)(unsafe.Add(a, uint32(ax+4)))
	ge = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[103])))
	gf = *(*int32)(unsafe.Add(a, uint32(ax+6)))
	gg = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[104])))
	F = base.B2i32(gd == ge) & base.B2i32(gf == gg)
	goto j
ac:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = 2
	gk = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	q7 = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = base.F64_convert_i32_u(base.B2i32(gk != 7) | base.B2i32(base.I32_trunc_sat_f64_u(q7) != 0))
	goto r
a7:
	if a9 == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	kH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = kI
	ay = b + 2488
	ba = *(*int64)(unsafe.Add(a, uint32(ay)+8))
	if ba != 1 {
		goto bA
	}
	eF = *(*float64)(unsafe.Add(a, uint32(ay)))
	eG = float64(0)
	P = base.F64_gt(eF, eG) | base.F64_lt(eF, eG)
v:
	if P == 0 {
		goto r
	}
	goto ac
bA:
	bm = *(*float64)(unsafe.Add(a, uint32(ay)))
	if ba&-129 == 67 {
		gh = 0
		gi = *(*int32)(unsafe.Add(a, _consts[5]))
		gj = *(*int32)(unsafe.Add(a, uint32(gi+base.I32_trunc_sat_f64_u(bm))))
		P = base.B2i32(gj != gh)
		goto v
	}
	if ba == 4 {
		P = base.F64_ne(bm, float64(0))
		goto v
	}
	P = base.B2i32(base.I32_trunc_sat_f64_u(bm) != 0)
	goto v
a8:
	if dE == 0 {
		l = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = kK
	az = b + 2472
	bb = *(*int64)(unsafe.Add(a, uint32(az)+8))
	if bb != 1 {
		goto bB
	}
	eJ = *(*float64)(unsafe.Add(a, uint32(az)))
	eK = float64(0)
	Q = base.F64_gt(eJ, eK) | base.F64_lt(eJ, eK)
w:
	if Q == 0 {
		l = c
		goto c
	}
	goto a9
bB:
	bn = *(*float64)(unsafe.Add(a, uint32(az)))
	if bb&-129 == 67 {
		gl = 0
		gm = *(*int32)(unsafe.Add(a, _consts[5]))
		gn = *(*int32)(unsafe.Add(a, uint32(gm+base.I32_trunc_sat_f64_u(bn))))
		Q = base.B2i32(gn != gl)
		goto w
	}
	if bb == 4 {
		Q = base.F64_ne(bn, float64(0))
		goto w
	}
	Q = base.B2i32(base.I32_trunc_sat_f64_u(bn) != 0)
	goto w
ba:
	if b2 == 6 {
		goto bC
	}
	eL = float64(0)
bD:
	bo = eL
	goto bg
bc:
	gu = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	s = *(*int64)(unsafe.Add(a, uint32(b3+gu)))
	if s == 0 {
		dG = 0
		*(*int64)(unsafe.Add(a, uint32(g)+40)) = dG
		*(*int64)(unsafe.Add(a, uint32(g)+32)) = dG
		goto g
	}
	if !(18444492273895866367 < uint64(s)) {
		*(*int64)(unsafe.Add(a, uint32(g)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(g)+32)) = s
		goto g
	}
	if s&4398046511104 != 0 {
		Fn1739(m, g+32, s)
		a = m.M
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto g
be:
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(w))) = 4665148671816368128
	goto ad
bd:
	kQ = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(g))) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = kR
	Fn732(m, g+32, g)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 195
	q9 = *(*float64)(unsafe.Add(a, uint32(g)+32))
	*(*float64)(unsafe.Add(a, uint32(w))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(q9))
	goto ad
bf:
	ra = *(*float64)(unsafe.Add(a, uint32(b5)))
	aB = base.I32_trunc_sat_f64_u(ra)
	if b6 == aB {
		G = 1
		goto h
	}
	gv = 0
	aC = *(*int32)(unsafe.Add(a, _consts[5]))
	aD = aC + aB
	gw = *(*int32)(unsafe.Add(a, uint32(aD)))
	if gw != b7 {
		goto bE
	}
	if dI == 195 {
		goto bF
	}
	gx = Fn1848(m, b6, aB, b7)
	a = m.M
	G = gx
	goto h
bE:
	G = gv
	goto h
bF:
	kU = *(*int64)(unsafe.Add(a, uint32(aD+4)))
	kV = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[28])))
	kW = *(*int64)(unsafe.Add(a, uint32(aD+4)))
	kX = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[28])))
	G = base.B2i32(kU == kV) & base.B2i32(kW == kX)
	goto h
bC:
	eL = float64(1)
	goto bD
af:
	dZ = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dZ
	*(*int64)(unsafe.Add(a, uint32(l0))) = dZ
	goto f
x:
	ad = 7
	ah = float64(0)
	goto s
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = k7
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = k8
	Fn1867(m, b+3184, b+2408, 344, 1236936)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	dL = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = dM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = dM
	cc = b + 2392
	cd = 97936
	ce = 32
	dN = *(*int64)(unsafe.Add(a, uint32(cc)+8))
	if dN&-129 == 67 {
		goto bG
	}
	S = 0
y:
	if S == 0 {
		l = c
		goto c
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = 37
	bq = *(*float64)(unsafe.Add(a, uint32(k)+1144))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1152)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = base.I64_extend_i32_u(T)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = bq
	eO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	dO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	if dO != 1 {
		goto bH
	}
	dP = 7
	eP = float64(0)
	if T != 1 {
		z = dP
		ag = eP
		goto z
	}
	if base.F64_eq(eO, bq) != 0 {
		goto A
	}
	z = dP
	ag = eP
z:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = dQ
	lg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = lh
	li = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	lj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = lj
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = li
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = dQ
	Fn198(m, b+4448, l1, b+2344, b+2328, b+2312)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	lk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = lk
	ll = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = ll
	Fn1867(m, b+4240, b+2296, 82264, 1237008)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	if gQ != 72 {
		goto bI
	}
	re = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	gR = *(*int32)(unsafe.Add(a, uint32(ar+base.I32_trunc_sat_f64_u(re))+12))
	if gR == 0 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	lm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = lm
	ln = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = ln
	Fn1867(m, b+4192, b+2216, 68168, 1237080)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	lo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = lo
	lp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = lp
	lq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = lq
	lr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = lr
	ls = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = lt
	Fn1159(m, b+3168, b+2200, b+2184, b+2168)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	lu = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	rf = *(*float64)(unsafe.Add(a, uint32(b)+3168))
	dY = lu
	eQ = rf
bK:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = dY
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = eQ
bL:
	g4 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g4 != 0 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	Fn1758(m, 42, 67216)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	goto b
t:
	k4 = int64(*(*uint8)(unsafe.Add(a, uint32(k)+1264)))
	gz = 7
	*(*uint8)(unsafe.Add(a, uint32(k)+1264)) = uint8(gz)
	rb = *(*float64)(unsafe.Add(a, uint32(k)+1256))
	*(*int64)(unsafe.Add(a, uint32(k)+1256)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	gA = 0
	b9 = *(*int32)(unsafe.Add(a, _consts[7]))
	if b9 == gA {
		goto ag
	}
	if uint32(l1) < uint32(b9) {
		goto bN
	}
	gB = *(*int32)(unsafe.Add(a, _consts[9]))
	ca = int32(uint32(l1) >> 5)
	cb = gB + ca&134217472 + ca&224
	k5 = *(*int64)(unsafe.Add(a, uint32(cb)))
	k6 = *(*int64)(unsafe.Add(a, uint32(cb)+16))
	if k5&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(k6^-1) == 0 {
		goto ag
	}
bN:
	gC = *(*int32)(unsafe.Add(a, _consts[8]))
	gD = 1
	*(*uint8)(unsafe.Add(a, uint32(gC+int32(uint32(l1)>>9)))) = uint8(gD)
ag:
	ad = k4
	ah = rb
	goto s
bi:
	b8 = base.I32_wrap_i64(dJ)
	if b8&-129 != 67 {
		goto bO
	}
	if R&127 == 67 {
		goto bP
	}
bO:
	if b8 != R {
		goto x
	}
	if base.I32_trunc_sat_f64_u(eM) != base.I32_trunc_sat_f64_u(bp) {
		goto x
	}
	goto t
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = k3
	gy = Fn1850(m, b+1928, b+1912)
	a = m.M
	if gy == 0 {
		goto x
	}
	goto t
bG:
	rc = *(*float64)(unsafe.Add(a, uint32(cc)))
	aE = base.I32_trunc_sat_f64_u(rc)
	if cd == aE {
		S = 1
		goto y
	}
	gF = 0
	cf = *(*int32)(unsafe.Add(a, _consts[5]))
	cg = cf + aE
	gG = *(*int32)(unsafe.Add(a, uint32(cg)))
	if gG != ce {
		aI = gF
		goto B
	}
	if dN == 195 {
		goto bQ
	}
	gH = Fn1848(m, cd, aE, ce)
	a = m.M
	S = gH
	goto y
B:
	S = aI
	goto y
bQ:
	aF = cg + 4
	aG = cf + 97940
	aH = 31
bR:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	cj = base.B2i32(ch == ci)
	if ch != ci {
		aI = cj
		goto B
	}
	ck = 1
	if aH != 0 {
		aF = aF + ck
		aG = aG + ck
		aH = aH + -1
		goto bR
	}
	aI = cj
	goto B
C:
	z = 7
	ag = float64(0)
	goto z
A:
	ld = int64(*(*uint8)(unsafe.Add(a, uint32(k)+1264)))
	gJ = 7
	*(*uint8)(unsafe.Add(a, uint32(k)+1264)) = uint8(gJ)
	rd = *(*float64)(unsafe.Add(a, uint32(k)+1256))
	*(*int64)(unsafe.Add(a, uint32(k)+1256)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	gK = 0
	cm = *(*int32)(unsafe.Add(a, _consts[7]))
	if cm == gK {
		goto ah
	}
	if uint32(l1) < uint32(cm) {
		goto bS
	}
	gL = *(*int32)(unsafe.Add(a, _consts[9]))
	cn = int32(uint32(l1) >> 5)
	co = gL + cn&134217472 + cn&224
	le = *(*int64)(unsafe.Add(a, uint32(co)))
	lf = *(*int64)(unsafe.Add(a, uint32(co)+16))
	if le&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(lf^-1) == 0 {
		goto ah
	}
bS:
	gM = *(*int32)(unsafe.Add(a, _consts[8]))
	gN = 1
	*(*uint8)(unsafe.Add(a, uint32(gM+int32(uint32(l1)>>9)))) = uint8(gN)
ah:
	z = ld
	ag = rd
	goto z
bH:
	cl = base.I32_wrap_i64(dO)
	if cl&-129 != 67 {
		goto bT
	}
	if T&127 == 67 {
		goto bU
	}
bT:
	if cl != T {
		goto C
	}
	if base.I32_trunc_sat_f64_u(eO) != base.I32_trunc_sat_f64_u(bq) {
		goto C
	}
	goto A
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = k9
	la = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = la
	lb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = lc
	gI = Fn1850(m, b+2376, b+2360)
	a = m.M
	if gI == 0 {
		goto C
	}
	goto A
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	lB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = lB
	lC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = lC
	Fn1867(m, b+4176, b+2280, 68168, 1283952)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	lD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = lG
	lH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = lH
	lI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = lI
	Fn1159(m, b+4224, b+2264, b+2248, b+2232)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	goto bL
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	cp = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	cq = 72
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(cp<<1)+uint32(_consts[1]))))
	aJ = cp * 12
	U = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[2])))
	gU = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[3])))
	if uint32(gU) <= uint32(U) {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[2]))) = U + cr
	gV = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*uint8)(unsafe.Add(a, uint32(gV+int32(uint32(U)>>4)))) = uint8(cq)
	H = U
bW:
	V = ar + H
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = H + 16
	*(*int32)(unsafe.Add(a, uint32(V))) = 0
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	lv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = lv
	lw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = lw
	cs = b + 2152
	p = *(*float64)(unsafe.Add(a, uint32(cs)))
	dR = *(*int64)(unsafe.Add(a, uint32(cs)+8))
	dS = dR + -1
	if 3 < uint64(dS) {
		goto D
	}
	switch base.I32_wrap_i64(dS) {
	default:
	case 1, 2:
		goto D
	case 3:
		goto bX
	}
	dT = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(dT) {
		goto bY
	}
	dU = dT
bZ:
	ac = dU
ai:
	gZ = 0
	g0 = *(*int32)(unsafe.Add(a, _consts[5]))
	cw = g0 + H
	*(*int32)(unsafe.Add(a, uint32(cw))) = 1
	if ac == 0 {
		goto b0
	}
	dW = ac
b1:
	*(*int64)(unsafe.Add(a, uint32(cw+gZ)+16)) = dW
	*(*int32)(unsafe.Add(a, uint32(V))) = 1
	dX = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = dX
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = base.F64_convert_i32_u(H)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	lx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = ly
	lz = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = lz
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = dX
	Fn804(m, b+3152, b+2136, b+2120)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	lA = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	rg = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	dY = lA
	eQ = rg
	goto bK
bV:
	gW = Fn1760(m, cr, cq)
	a = m.M
	H = gW
	goto bW
D:
	ac = dR<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
	goto ai
bX:
	if base.F64_ge(p, float64(0)) == 0 {
		goto b2
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto D
	}
b2:
	if base.F64_ge(p, float64(2.251799813685248e+15)) == 0 {
		goto aj
	}
	if base.F64_lt(p, float64(2.251804108652544e+15)) == 0 {
		goto aj
	}
	cv = base.I32_trunc_sat_f64_u(base.F64_add(p, float64(-2.251799813685248e+15)))
b3:
	ac = base.I64_extend_i32_u(cv) | -2212217395085312
	goto ai
bY:
	dU = 9221120237041090560
	goto bZ
aj:
	gX = 0
	ct = Fn1738(m, gX, 4)
	a = m.M
	gY = *(*int32)(unsafe.Add(a, _consts[5]))
	aK = ct + gY
	dV = base.I64_trunc_sat_f64_u(base.F64_abs(p))
	*(*int64)(unsafe.Add(a, uint32(aK)+8)) = dV
	*(*int32)(unsafe.Add(a, uint32(aK))) = base.F64_lt(p, float64(0))
	if uint64(dV) < 4294967296 {
		goto b4
	}
	cu = 2
b5:
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = cu
	cv = ct
	goto b3
b4:
	cu = 1
	goto b5
b0:
	dW = -2243003720663040
	goto b1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	lJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = lK
	lL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = lM
	Fn529(m, b+3120, b+2104, 94072, b+2088, 1237152, 1)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	lN = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = lO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	lP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = lP
	lQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = lQ
	lR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = lR
	lS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = lS
	Fn529(m, b+3104, b+2072, 67256, b+2056, 1237224, 1)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	lT = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = lT
	lU = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = lU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	lV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = lV
	lW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = lW
	lX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = lX
	lY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = lY
	Fn529(m, b+3088, b+2040, 94096, b+2024, 1237296, 1)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = lZ
	l6 = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	l7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = l7
	l8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = l8
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = l9
	ma = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = ma
	Fn529(m, b+3072, b+2008, 92968, b+1992, 1237368, 1)
	a = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	mb = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = mb
	mc = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = mc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	md = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = md
	me = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = me
	mf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = mf
	mg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = mg
	Fn529(m, b+3056, b+1976, 94112, b+1960, 1237440, 1)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	mh = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = mh
	mi = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = mi
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	mj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = mj
	mk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = mk
	Fn170(m, b+3040, l1, b+1944)
	a = m.M
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	goto af
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	mH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = mI
	Fn1867(m, b+4176, b+1832, 31320, 1283736)
	a = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	mJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = mJ
	mK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = mK
	Fn1867(m, b+4160, b+1816, 98072, 1283808)
	a = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	mL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = mM
	Fn1867(m, b+4144, b+1800, 98088, 1283880)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	mN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = mN
	mO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = mO
	mP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = mP
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = mQ
	mR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = mR
	mS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = mS
	mT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = mT
	mU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = mU
	Fn1166(m, b+3296, b+1784, b+1768, b+1752, b+1736)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	mV = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = mV
	mW = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = mW
	goto bk
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	mX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = mX
	mY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = mY
	mZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = mZ
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = m0
	Fn529(m, b+3280, b+1640, 94072, b+1624, 1236576, 1)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = m1
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = m2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	m3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = m3
	m4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = m4
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = m5
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = m6
	Fn529(m, b+3264, b+1608, 67256, b+1592, 1236648, 1)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = m7
	m8 = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = m8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	m9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = m9
	na = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = na
	nb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = nb
	nc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = nc
	Fn529(m, b+3248, b+1576, 94096, b+1560, 1236720, 1)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	nd = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = nd
	ne = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = ne
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	nf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = nf
	ng = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ng
	nh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = nh
	ni = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ni
	Fn529(m, b+3232, b+1544, 92968, b+1528, 1236792, 1)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	nj = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = nj
	nk = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = nk
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	nl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = nl
	nm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = nm
	nn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = nn
	no = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = no
	Fn529(m, b+3216, b+1512, 94112, b+1496, 1236864, 1)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	np = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = np
	nq = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = nq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	nr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = nr
	ns = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ns
	Fn170(m, b+3200, l1, b+1480)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	goto af
o:
	aM = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if aM != 33 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = d
	nB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = nB
	nC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = nC
	x = b + 4000
	hy = 0
	hz = m.G0
	h = hz - 48
	m.G0 = h
	cy = *(*int32)(unsafe.Add(a, _consts[5]))
	rj = *(*float64)(unsafe.Add(a, uint32(b+1320)))
	aN = cy + base.I32_trunc_sat_f64_u(rj)
	hA = *(*int32)(unsafe.Add(a, uint32(aN)))
	if hA == hy {
		goto b7
	}
	hB = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	if hB != 0 {
		goto b8
	}
b7:
	d0 = 0
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = d0
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = d0
k:
	d2 = *(*int64)(unsafe.Add(a, uint32(h)+40))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = d2
	nD = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = nD
	cz = base.I32_wrap_i64(d2)
	if cz == 33 {
		goto b9
	}
	if cz != 6 {
		goto ca
	}
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(x))) = 4665131079630323712
ak:
	m.G0 = h + 48
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = d
	nG = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = nG
	nH = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = nH
	cA = b + 1304
	cB = 7664
	cC = 6
	d3 = *(*int64)(unsafe.Add(a, uint32(cA)+8))
	if d3&-129 == 67 {
		goto cb
	}
	J = 0
l:
	B = base.F64_convert_i32_s(J)
	goto p
aD:
	if bc == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = d
	nz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = nz
	nA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = nA
	aL = b + 1336
	bd = *(*int64)(unsafe.Add(a, uint32(aL)+8))
	if bd != 1 {
		goto cc
	}
	eT = *(*float64)(unsafe.Add(a, uint32(aL)))
	eU = float64(0)
	I = base.F64_gt(eT, eU) | base.F64_lt(eT, eU)
E:
	if I == 0 {
		goto o
	}
	if I != 0 {
		goto cd
	}
	eV = float64(1)
ce:
	B = eV
	goto p
aE:
	eS = float64(0)
	goto aF
cc:
	bs = *(*float64)(unsafe.Add(a, uint32(aL)))
	if bd&-129 == 67 {
		hv = 0
		hw = *(*int32)(unsafe.Add(a, _consts[5]))
		hx = *(*int32)(unsafe.Add(a, uint32(hw+base.I32_trunc_sat_f64_u(bs))))
		I = base.B2i32(hx != hv)
		goto E
	}
	if bd == 4 {
		I = base.F64_ne(bs, float64(0))
		goto E
	}
	I = base.B2i32(base.I32_trunc_sat_f64_u(bs) != 0)
	goto E
cd:
	eV = float64(0)
	goto ce
b6:
	B = base.F64_convert_i32_u(base.B2i32(2 < uint32(aM&-5)) & base.B2i32(aM&-129 != 67))
	goto p
b8:
	hC = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	t = *(*int64)(unsafe.Add(a, uint32(cy+hC)))
	if t == 0 {
		d1 = 0
		*(*int64)(unsafe.Add(a, uint32(h)+40)) = d1
		*(*int64)(unsafe.Add(a, uint32(h)+32)) = d1
		goto k
	}
	if !(18444492273895866367 < uint64(t)) {
		*(*int64)(unsafe.Add(a, uint32(h)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(h)+32)) = t
		goto k
	}
	if t&4398046511104 != 0 {
		Fn1739(m, h+32, t)
		a = m.M
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto k
ca:
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(x))) = 4665148671816368128
	goto ak
b9:
	nE = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(h))) = nE
	nF = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = nF
	Fn732(m, h+32, h)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 195
	rk = *(*float64)(unsafe.Add(a, uint32(h)+32))
	*(*float64)(unsafe.Add(a, uint32(x))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(rk))
	goto ak
cb:
	rl = *(*float64)(unsafe.Add(a, uint32(cA)))
	aO = base.I32_trunc_sat_f64_u(rl)
	if cB == aO {
		J = 1
		goto l
	}
	hD = 0
	aP = *(*int32)(unsafe.Add(a, _consts[5]))
	aQ = aP + aO
	hE = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if hE != cC {
		goto cf
	}
	if d3 == 195 {
		goto cg
	}
	hF = Fn1848(m, cB, aO, cC)
	a = m.M
	J = hF
	goto l
cf:
	J = hD
	goto l
cg:
	hG = *(*int32)(unsafe.Add(a, uint32(aQ+4)))
	hH = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[103])))
	hI = *(*int32)(unsafe.Add(a, uint32(aQ+6)))
	hJ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[104])))
	J = base.B2i32(hG == hH) & base.B2i32(hI == hJ)
	goto l
V:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = d
	nK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = nK
	nL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = nL
	Fn1867(m, b+4384, b+1272, 31320, 1232184)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	cD = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	if cD != 33 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = d
	nM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = nM
	nN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = nN
	y = b + 3984
	hP = 0
	hQ = m.G0
	i = hQ - 48
	m.G0 = i
	cE = *(*int32)(unsafe.Add(a, _consts[5]))
	rn = *(*float64)(unsafe.Add(a, uint32(b+1256)))
	aS = cE + base.I32_trunc_sat_f64_u(rn)
	hR = *(*int32)(unsafe.Add(a, uint32(aS)))
	if hR == hP {
		goto ci
	}
	hS = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	if hS != 0 {
		goto cj
	}
ci:
	d5 = 0
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = d5
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = d5
m:
	d7 = *(*int64)(unsafe.Add(a, uint32(i)+40))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = d7
	nO = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = nO
	cF = base.I32_wrap_i64(d7)
	if cF == 33 {
		goto ck
	}
	if cF != 6 {
		goto cl
	}
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(y))) = 4665131079630323712
al:
	m.G0 = i + 48
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = d
	nR = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = nR
	nS = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = nS
	cG = b + 1240
	cH = 7648
	cI = 8
	d8 = *(*int64)(unsafe.Add(a, uint32(cG)+8))
	if d8&-129 == 67 {
		goto cm
	}
	K = 0
n:
	bu = base.F64_convert_i32_s(K)
cn:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = bu
	if base.F64_eq(bu, float64(0)) != 0 {
		goto co
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = 37
	bv = *(*float64)(unsafe.Add(a, uint32(j)+1144))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1152)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = base.I64_extend_i32_u(X)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = bv
	e2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	if d9 != 1 {
		goto cp
	}
	e3 = float64(0)
	ea = 7
	if X != 1 {
		af = ea
		aj = e3
		goto F
	}
	if base.F64_eq(e2, bv) != 0 {
		goto G
	}
	af = ea
	aj = e3
F:
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = af
	*(*float64)(unsafe.Add(a, uint32(l5))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = d
	pe = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = pe
	pf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = pf
	pg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = pg
	ph = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ph
	pi = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = pi
	pj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = pj
	Fn199(m, b+4352, l1, b+680, b+664, b+648)
	a = m.M
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = d
	pk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = pk
	pl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = pl
	Fn1867(m, b+3968, b+632, 98136, 1233120)
	a = m.M
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	rw = *(*float64)(unsafe.Add(a, uint32(b)+3968))
	pm = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = pm
	*(*float64)(unsafe.Add(a, uint32(l2))) = rw
	iF = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if iF != 32 {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = d
	pn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = pn
	po = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = po
	Fn1867(m, b+3952, b+504, 98072, 1233192)
	a = m.M
	iG = m.ExcPending
	if iG != 0 {
		goto a
	}
	pp = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = pp
	rx = *(*float64)(unsafe.Add(a, uint32(b)+3952))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = rx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = d
	pq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = pq
	pr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = pr
	Fn1867(m, b+4320, b+488, 98088, 1233264)
	a = m.M
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = d
	ps = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ps
	pt = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = pt
	pu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = pu
	pv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = pv
	pw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = pw
	px = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = px
	Fn734(m, b+3936, b+472, b+456, b+440)
	a = m.M
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	py = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = py
	pz = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = pz
cr:
	iN = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if iN != 0 {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = d
	Fn1758(m, 42, 67216)
	a = m.M
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	goto b
aH:
	if d4 == 0 {
		l = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = d
	nI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = nI
	nJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = nJ
	aR = b + 1288
	be = *(*int64)(unsafe.Add(a, uint32(aR)+8))
	if be != 1 {
		goto ct
	}
	eZ = *(*float64)(unsafe.Add(a, uint32(aR)))
	e0 = float64(0)
	W = base.F64_gt(eZ, e0) | base.F64_lt(eZ, e0)
H:
	if W == 0 {
		l = d
		goto c
	}
	goto V
ct:
	bt = *(*float64)(unsafe.Add(a, uint32(aR)))
	if be&-129 == 67 {
		hL = 0
		hM = *(*int32)(unsafe.Add(a, _consts[5]))
		hN = *(*int32)(unsafe.Add(a, uint32(hM+base.I32_trunc_sat_f64_u(bt))))
		W = base.B2i32(hN != hL)
		goto H
	}
	if be == 4 {
		W = base.F64_ne(bt, float64(0))
		goto H
	}
	W = base.B2i32(base.I32_trunc_sat_f64_u(bt) != 0)
	goto H
ch:
	if cD == 6 {
		goto cu
	}
	e1 = float64(0)
cv:
	bu = e1
	goto cn
cj:
	hT = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	u = *(*int64)(unsafe.Add(a, uint32(cE+hT)))
	if u == 0 {
		d6 = 0
		*(*int64)(unsafe.Add(a, uint32(i)+40)) = d6
		*(*int64)(unsafe.Add(a, uint32(i)+32)) = d6
		goto m
	}
	if !(18444492273895866367 < uint64(u)) {
		*(*int64)(unsafe.Add(a, uint32(i)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(i)+32)) = u
		goto m
	}
	if u&4398046511104 != 0 {
		Fn1739(m, i+32, u)
		a = m.M
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto m
cl:
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(y))) = 4665148671816368128
	goto al
ck:
	nP = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(i))) = nP
	nQ = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = nQ
	Fn732(m, i+32, i)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 195
	ro = *(*float64)(unsafe.Add(a, uint32(i)+32))
	*(*float64)(unsafe.Add(a, uint32(y))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ro))
	goto al
cm:
	rp = *(*float64)(unsafe.Add(a, uint32(cG)))
	aT = base.I32_trunc_sat_f64_u(rp)
	if cH == aT {
		K = 1
		goto n
	}
	hU = 0
	aU = *(*int32)(unsafe.Add(a, _consts[5]))
	aV = aU + aT
	hV = *(*int32)(unsafe.Add(a, uint32(aV)))
	if hV != cI {
		goto cw
	}
	if d8 == 195 {
		goto cx
	}
	hW = Fn1848(m, cH, aT, cI)
	a = m.M
	K = hW
	goto n
cw:
	K = hU
	goto n
cx:
	nT = *(*int64)(unsafe.Add(a, uint32(aV+4)))
	nU = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[28])))
	nV = *(*int64)(unsafe.Add(a, uint32(aV+4)))
	nW = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[28])))
	K = base.B2i32(nT == nU) & base.B2i32(nV == nW)
	goto n
cu:
	e1 = float64(1)
	goto cv
am:
	eu = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eu
	*(*int64)(unsafe.Add(a, uint32(l0))) = eu
	goto f
I:
	af = 7
	aj = float64(0)
	goto F
co:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = d
	n4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = n4
	n5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = n5
	Fn1867(m, b+3776, b+1224, 344, 1233768)
	a = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	eb = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ec
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ec
	cN = b + 1208
	cO = 97936
	cP = 32
	ed = *(*int64)(unsafe.Add(a, uint32(cN)+8))
	if ed&-129 == 67 {
		goto cy
	}
	Y = 0
J:
	if Y == 0 {
		l = d
		goto c
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = 37
	bw = *(*float64)(unsafe.Add(a, uint32(j)+1144))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1152)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = base.I64_extend_i32_u(Z)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = bw
	e4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	ee = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	if ee != 1 {
		goto cz
	}
	ef = 7
	e5 = float64(0)
	if Z != 1 {
		A = ef
		ai = e5
		goto K
	}
	if base.F64_eq(e4, bw) != 0 {
		goto L
	}
	A = ef
	ai = e5
K:
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = ai
	od = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(l4))) = od
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = d
	oe = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = oe
	of = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = of
	og = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	oh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = oh
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = og
	oi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = oi
	Fn199(m, l4, l1, b+1160, b+1144, b+1128)
	a = m.M
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = d
	oj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = oj
	ok = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ok
	Fn1867(m, b+4368, b+1112, 82264, 1233840)
	a = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	ig = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	if ig != 72 {
		goto cA
	}
	rt = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	ih = *(*int32)(unsafe.Add(a, uint32(an+base.I32_trunc_sat_f64_u(rt))+12))
	if ih == 0 {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = d
	ol = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ol
	om = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = om
	Fn1867(m, b+4320, b+1032, 68168, 1233912)
	a = m.M
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = eh
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = d
	on = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = on
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = eh
	oo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = oo
	op = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = op
	oq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = oq
	Fn1159(m, b+3760, b+1016, b+1000, b+984)
	a = m.M
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	or = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	ru = *(*float64)(unsafe.Add(a, uint32(b)+3760))
	ep = or
	e6 = ru
cC:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = ep
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = e6
cD:
	iu = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if iu != 0 {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = d
	Fn1758(m, 42, 67216)
	a = m.M
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	goto b
G:
	n1 = int64(*(*uint8)(unsafe.Add(a, uint32(j)+1264)))
	hY = 7
	*(*uint8)(unsafe.Add(a, uint32(j)+1264)) = uint8(hY)
	rq = *(*float64)(unsafe.Add(a, uint32(j)+1256))
	*(*int64)(unsafe.Add(a, uint32(j)+1256)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = d
	hZ = 0
	cK = *(*int32)(unsafe.Add(a, _consts[7]))
	if cK == hZ {
		goto an
	}
	if uint32(l1) < uint32(cK) {
		goto cF
	}
	h0 = *(*int32)(unsafe.Add(a, _consts[9]))
	cL = int32(uint32(l1) >> 5)
	cM = h0 + cL&134217472 + cL&224
	n2 = *(*int64)(unsafe.Add(a, uint32(cM)))
	n3 = *(*int64)(unsafe.Add(a, uint32(cM)+16))
	if n2&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(n3^-1) == 0 {
		goto an
	}
cF:
	h1 = *(*int32)(unsafe.Add(a, _consts[8]))
	h2 = 1
	*(*uint8)(unsafe.Add(a, uint32(h1+int32(uint32(l1)>>9)))) = uint8(h2)
an:
	af = n1
	aj = rq
	goto F
cp:
	cJ = base.I32_wrap_i64(d9)
	if cJ&-129 != 67 {
		goto cG
	}
	if X&127 == 67 {
		goto cH
	}
cG:
	if cJ != X {
		goto I
	}
	if base.I32_trunc_sat_f64_u(e2) != base.I32_trunc_sat_f64_u(bv) {
		goto I
	}
	goto G
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = d
	nX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = nX
	nY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = nY
	nZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = nZ
	n0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = n0
	hX = Fn1850(m, b+712, b+696)
	a = m.M
	if hX == 0 {
		goto I
	}
	goto G
cy:
	rr = *(*float64)(unsafe.Add(a, uint32(cN)))
	aW = base.I32_trunc_sat_f64_u(rr)
	if cO == aW {
		Y = 1
		goto J
	}
	h4 = 0
	cQ = *(*int32)(unsafe.Add(a, _consts[5]))
	cR = cQ + aW
	h5 = *(*int32)(unsafe.Add(a, uint32(cR)))
	if h5 != cP {
		a0 = h4
		goto M
	}
	if ed == 195 {
		goto cI
	}
	h6 = Fn1848(m, cO, aW, cP)
	a = m.M
	Y = h6
	goto J
M:
	Y = a0
	goto J
cI:
	aX = cR + 4
	aY = cQ + 97940
	aZ = 31
cJ:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	cU = base.B2i32(cS == cT)
	if cS != cT {
		a0 = cU
		goto M
	}
	cV = 1
	if aZ != 0 {
		aX = aX + cV
		aY = aY + cV
		aZ = aZ + -1
		goto cJ
	}
	a0 = cU
	goto M
N:
	A = 7
	ai = float64(0)
	goto K
L:
	oa = int64(*(*uint8)(unsafe.Add(a, uint32(j)+1264)))
	h8 = 7
	*(*uint8)(unsafe.Add(a, uint32(j)+1264)) = uint8(h8)
	rs = *(*float64)(unsafe.Add(a, uint32(j)+1256))
	*(*int64)(unsafe.Add(a, uint32(j)+1256)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = d
	h9 = 0
	cX = *(*int32)(unsafe.Add(a, _consts[7]))
	if cX == h9 {
		goto ao
	}
	if uint32(l1) < uint32(cX) {
		goto cK
	}
	ia = *(*int32)(unsafe.Add(a, _consts[9]))
	cY = int32(uint32(l1) >> 5)
	cZ = ia + cY&134217472 + cY&224
	ob = *(*int64)(unsafe.Add(a, uint32(cZ)))
	oc = *(*int64)(unsafe.Add(a, uint32(cZ)+16))
	if ob&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(oc^-1) == 0 {
		goto ao
	}
cK:
	ib = *(*int32)(unsafe.Add(a, _consts[8]))
	ic = 1
	*(*uint8)(unsafe.Add(a, uint32(ib+int32(uint32(l1)>>9)))) = uint8(ic)
ao:
	A = oa
	ai = rs
	goto K
cz:
	cW = base.I32_wrap_i64(ee)
	if cW&-129 != 67 {
		goto cL
	}
	if Z&127 == 67 {
		goto cM
	}
cL:
	if cW != Z {
		goto N
	}
	if base.I32_trunc_sat_f64_u(e4) != base.I32_trunc_sat_f64_u(bw) {
		goto N
	}
	goto L
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = d
	n6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = n6
	n7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = n7
	n8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = n8
	n9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = n9
	h7 = Fn1850(m, b+1192, b+1176)
	a = m.M
	if h7 == 0 {
		goto N
	}
	goto L
cA:
	eq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = er
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = er
	Fn1867(m, b+4240, b+1096, 68168, 1283592)
	a = m.M
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	es = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = et
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = d
	oy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = oy
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = et
	oz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = oz
	oA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = oA
	oB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = oB
	Fn1159(m, b+4352, b+1080, b+1064, b+1048)
	a = m.M
	it = m.ExcPending
	if it != 0 {
		goto a
	}
	goto cD
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = d
	c0 = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	c1 = 72
	c2 = int32(*(*uint16)(unsafe.Add(a, uint32(c0<<1)+uint32(_consts[1]))))
	a1 = c0 * 12
	aa = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[2])))
	ik = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[3])))
	if uint32(ik) <= uint32(aa) {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[2]))) = aa + c2
	il = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*uint8)(unsafe.Add(a, uint32(il+int32(uint32(aa)>>4)))) = uint8(c1)
	L = aa
cO:
	ab = an + L
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = L + 16
	*(*int32)(unsafe.Add(a, uint32(ab))) = 0
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = d
	os = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = os
	ot = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ot
	c3 = b + 968
	q = *(*float64)(unsafe.Add(a, uint32(c3)))
	ei = *(*int64)(unsafe.Add(a, uint32(c3)+8))
	ej = ei + -1
	if 3 < uint64(ej) {
		goto O
	}
	switch base.I32_wrap_i64(ej) {
	default:
	case 1, 2:
		goto O
	case 3:
		goto cP
	}
	ek = base.I64_reinterpret_f64(q)
	if 18444492273895866367 < uint64(ek) {
		goto cQ
	}
	el = ek
cR:
	ae = el
ap:
	ip = 0
	iq = *(*int32)(unsafe.Add(a, _consts[5]))
	c7 = iq + L
	*(*int32)(unsafe.Add(a, uint32(c7))) = 1
	if ae == 0 {
		goto cS
	}
	en = ae
cT:
	*(*int64)(unsafe.Add(a, uint32(c7+ip)+16)) = en
	*(*int32)(unsafe.Add(a, uint32(ab))) = 1
	eo = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = eo
	*(*float64)(unsafe.Add(a, uint32(b)+3728)) = base.F64_convert_i32_u(L)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = d
	ou = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ou
	ov = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ov
	ow = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ow
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = eo
	Fn804(m, b+3744, b+952, b+936)
	a = m.M
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	ox = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	rv = *(*float64)(unsafe.Add(a, uint32(b)+3744))
	ep = ox
	e6 = rv
	goto cC
cN:
	im = Fn1760(m, c2, c1)
	a = m.M
	L = im
	goto cO
O:
	ae = ei<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(q)) | -2251799813685248
	goto ap
cP:
	if base.F64_ge(q, float64(0)) == 0 {
		goto cU
	}
	if base.F64_lt(q, float64(4.294967296e+09)) != 0 {
		goto O
	}
cU:
	if base.F64_ge(q, float64(2.251799813685248e+15)) == 0 {
		goto aq
	}
	if base.F64_lt(q, float64(2.251804108652544e+15)) == 0 {
		goto aq
	}
	c6 = base.I32_trunc_sat_f64_u(base.F64_add(q, float64(-2.251799813685248e+15)))
cV:
	ae = base.I64_extend_i32_u(c6) | -2212217395085312
	goto ap
cQ:
	el = 9221120237041090560
	goto cR
aq:
	in = 0
	c4 = Fn1738(m, in, 4)
	a = m.M
	io = *(*int32)(unsafe.Add(a, _consts[5]))
	a2 = c4 + io
	em = base.I64_trunc_sat_f64_u(base.F64_abs(q))
	*(*int64)(unsafe.Add(a, uint32(a2)+8)) = em
	*(*int32)(unsafe.Add(a, uint32(a2))) = base.F64_lt(q, float64(0))
	if uint64(em) < 4294967296 {
		goto cW
	}
	c5 = 2
cX:
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = c5
	c6 = c4
	goto cV
cW:
	c5 = 1
	goto cX
cS:
	en = -2243003720663040
	goto cT
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = d
	oC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = oC
	oD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = oD
	oE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = oE
	oF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = oF
	Fn529(m, b+3712, b+920, 94072, b+904, 1233984, 1)
	a = m.M
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	oG = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = oG
	oH = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = oH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = d
	oI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = oI
	oJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = oJ
	oK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = oK
	oL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = oL
	Fn529(m, b+3696, b+888, 67256, b+872, 1234056, 1)
	a = m.M
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	oM = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = oM
	oN = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = oN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = d
	oO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = oO
	oP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = oP
	oQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = oQ
	oR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = oR
	Fn529(m, b+3680, b+856, 94096, b+840, 1234128, 1)
	a = m.M
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	oS = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = oS
	oT = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = oT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = d
	oU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = oU
	oV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = oV
	oW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = oW
	oX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = oX
	Fn529(m, b+3664, b+824, 92968, b+808, 1234200, 1)
	a = m.M
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	oY = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = oY
	oZ = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = oZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = d
	o0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = o0
	o1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = o1
	o2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = o2
	o3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = o3
	Fn529(m, b+3648, b+792, 94112, b+776, 1234272, 1)
	a = m.M
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	o4 = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = o4
	o5 = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = o5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = d
	o6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = o6
	o7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = o7
	o8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = o8
	o9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = o9
	Fn529(m, b+3632, b+760, 93984, b+744, 1234344, 1)
	a = m.M
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	pa = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = pa
	pb = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = pb
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = d
	pc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = pc
	pd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = pd
	Fn170(m, b+3616, l1, b+728)
	a = m.M
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	goto am
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = d
	pA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = pA
	pB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = pB
	pC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = pC
	pD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = pD
	Fn1867(m, b+4240, b+616, 31320, 1283376)
	a = m.M
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	pE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = pE
	pF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = pF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = d
	pG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = pG
	pH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = pH
	Fn1867(m, b+3920, b+600, 98072, 1283448)
	a = m.M
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	pI = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = pI
	ry = *(*float64)(unsafe.Add(a, uint32(b)+3920))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = ry
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = d
	pJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = pJ
	pK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = pK
	Fn1867(m, b+4192, b+584, 98088, 1283520)
	a = m.M
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = d
	pL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = pL
	pM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = pM
	pN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	pO = *(*int64)(unsafe.Add(a, uint32(l4)))
	pP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = pP
	pQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = pQ
	pR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = pR
	pS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = pS
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = pO
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = pN
	Fn1166(m, b+3904, b+568, b+552, b+536, b+520)
	a = m.M
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	pT = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = pT
	pU = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = pU
	goto cr
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = d
	pV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = pV
	pW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = pW
	pX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = pX
	pY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = pY
	Fn529(m, b+3888, b+424, 94072, b+408, 1233336, 1)
	a = m.M
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	pZ = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = pZ
	p0 = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = p0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = d
	p1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = p1
	p2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = p2
	p3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = p3
	p4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = p4
	Fn529(m, b+3872, b+392, 67256, b+376, 1233408, 1)
	a = m.M
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	p5 = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = p5
	p6 = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = p6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = d
	p7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = p7
	p8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = p8
	p9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = p9
	qa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = qa
	Fn529(m, b+3856, b+360, 94096, b+344, 1233480, 1)
	a = m.M
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	qb = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = qb
	qc = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = qc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = d
	qd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = qd
	qe = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = qe
	qf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = qf
	qg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = qg
	Fn529(m, b+3840, b+328, 92968, b+312, 1233552, 1)
	a = m.M
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	qh = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = qh
	qi = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = qi
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = d
	qj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = qj
	qk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = qk
	ql = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ql
	qm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = qm
	Fn529(m, b+3824, b+296, 94112, b+280, 1233624, 1)
	a = m.M
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	qn = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = qn
	qo = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = qo
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = d
	qp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = qp
	qq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = qq
	qr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = qr
	qs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = qs
	Fn529(m, b+3808, b+264, 93984, b+248, 1233696, 1)
	a = m.M
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	qt = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = qt
	qu = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = qu
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = d
	qv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = qv
	qw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = qw
	Fn170(m, b+3792, l1, b+232)
	a = m.M
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	goto am
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = l
	qx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = qx
	qy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = qy
	qz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = qz
	qA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = qA
	Fn529(m, b+3024, b+216, 94072, b+200, 1237512, 1)
	a = m.M
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	qB = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = qB
	qC = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = qC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = l
	qD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = qD
	qE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = qE
	qF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = qF
	qG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = qG
	Fn529(m, b+3008, b+184, 67256, b+168, 1237584, 1)
	a = m.M
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	qH = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = qH
	qI = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = qI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = l
	qJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = qJ
	qK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = qK
	qL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = qL
	qM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = qM
	Fn529(m, b+2992, b+152, 94096, b+136, 1237656, 1)
	a = m.M
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	qN = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = qN
	qO = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = qO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = l
	qP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = qP
	qQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = qQ
	qR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = qR
	qS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = qS
	Fn529(m, b+2976, b+120, 92968, b+104, 1237728, 1)
	a = m.M
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	qT = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = qT
	qU = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = qU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = l
	qV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = qV
	qW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = qW
	Fn170(m, b+2960, l1, b+88)
	a = m.M
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = l
	qX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = qX
	qY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = qY
	Fn1756(m, b+72)
	a = m.M
	i3 = m.ExcPending
	if i3 != 0 {
		goto a
	}
	goto b
aA:
	c8 = int32(qZ)
	m.G0 = b
	c9 = *(*int32)(unsafe.Add(a, uint32(c8+4)))
	a3 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = b + 2956
	db = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	if db == 0 {
		goto ar
	}
	if da == 0 {
		goto ar
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if i5 == da {
		goto cY
	}
	a4 = 0
cZ:
	if a4 != 0 {
		i6 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
		by = a4
		n = i6
		ak = c9
		goto as
	}
	Fn22(m, a3, c9)
	a = m.M
	i7 = m.ExcPending
	if i7 != 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	base.Wasm_trap_unreachable()
	for {
	}
cY:
	a4 = db
	goto cZ
}
func Fn242(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) {
	a := m.M
	var df, b, dg, dh, di, dj, E, e, F, dk, dl, dm, dn, do, aC, n int32
	var aD, Z, dp, dq, dr, aE, ds, dt, du, dv, aa, aF, ab, u, dw, dx int32
	var dy, dz, dA, dB, aG, dC, dD, aH, ac, dE, dF, dG, aI, dH, dI, dJ int32
	var dK, dL, dM, dN, dO, dP, dQ, dR, ad, dS, dT, dU, G, dV, dW, dX int32
	var dY, aJ, aK, ae, H, dZ, d0, d1, y, I, aL, d2, aM, d3, af, aN int32
	var aO, d4, d5, aP, d6, d7, d8, d9, ea, eb, ec, ed, aQ, ee, ef, aR int32
	var eg, aS, eh, aT, ei, ej, ek, el, aU, em, en, eo, ag, ep, eq, er int32
	var J, es, et, eu, ev, aV, aW, ah, K, ew, ex, ey, z, L, aX, ez int32
	var aY, eA, ai, aZ, a0, eB, eC, a1, eD, eE, eF, aj, v, eG, eH, d int32
	var a2, ak, eI, eJ, eK, a3, a4, a5, a6, al, eL, am, an, eM, eN, eO int32
	var eP, eQ, eR, A, a7, B, a8, N, eS, eT, eU, eV, eW, eX, O, eY int32
	var eZ, e0, e1, e2, e3, e4, ao, a9, ba, ap, e5, aq, P, C, ar, e6 int32
	var e7, e8, bb, bc, e9, fa, fb, fc, fd, as, fe, ff, fg, Q, fh, fi int32
	var bd, fj, fk, be, bf, bg, at, R, fl, fm, fn, D, S, bh, fo, bi int32
	var fp, au, bj, bk, fq, fr, bl, fs, ft, fu int32
	var c, bm, fv, fw, fx, fy, fz, fA, fB, fC, o, fD, fE, fF, fG, fH int64
	var fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS, bn, bo, fT, bp, fU int64
	var fV, fW, bq, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, br int64
	var f9, ga, bs, bt, bu, gb, gc, gd, ge, p, bv, bw, gf, gg, bx, by int64
	var bz, bA, gh, gi, gj, gk, q, bB, bC, gl, gm, gn, gp, bD, bE, gq int64
	var gr, gs, gt, bF, bG, gu, bH, gv, gw, gx, gy, gz, gA, gB, bI, bJ int64
	var w, bK, bL, bM, T, x, bN, gC, gD, bO, bP, gE, gF, gG, gH, gI int64
	var gJ, gK, gL, gM, gN, bQ, bR, gO, gP, gQ, gR, gS, gT, gU, gV, gW int64
	var gX, gY, gZ, U, bS, g0, g1, av, g2, g3, bT, g4, bU, bV, bW, bX int64
	var g5, g6, g7, g8, g9, ha, hb, hc, bY, bZ, b0, b1, b2, V, b3, b4 int64
	var hd, he, hf, hg, hh, hi, hj, b5, b6, b7, b8, hk, hl, hm, hn, ho int64
	var hp, b9, ca, hq, cb, hr, hs, ht, r, cc, cd, hu, ce, hv, hw, hx int64
	var k, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK, hL, cf int64
	var hM, cg, ch, hN, hO, ci, cj, ck, cl, cm, cn, co, hP, cp, cq, hQ int64
	var hR, hS, cr, cs, hT, hU, hV, hW, hX, hY, hZ, h0, h1, h2, h3, h4 int64
	var W, ct, h5, h6, aw, h7, h8, cu, h9, cv, cw, cx, cy, ia, ib, ic int64
	var id, ie, ig, ih, ii, cz, cA, cB, cC, cD, X, cE, cF, ij, ik, il int64
	var im, in, io, ip, cG, cH, iq, ir, is, it, iu, iv, iw, ix, iy, iz int64
	var iA, iB, cI, s, cJ, cK, iC, iD, iE, iF, iG, cL, cM, iH, cN, iI int64
	var iJ, iK, iL, iM, iN, t, cO, cP, iO, iP, iQ, iR, iS, iT, cQ, iU int64
	var iV, ax, iW, iX, iY, iZ, i0, i1, i2, i3, cR, cS, cT, cU, cV, cW int64
	var cX, cY, Y, cZ, l, c0, c1, c2, i4, g, i5, i6, i7, i8 int64
	var f, i9, ja, jb, jc, jd, je, jf, jg, c3, c4, c5, c6, ay, jh, h float64
	var ji, jj, jk, jl, c7, c8, c9, da, az, jm, i, jn, jo, jp, aA, jq float64
	var jr, js, db, dc, dd, de, aB, j float64
	_, _, _, _ = di, dk, eU, e1
	df = m.G0
	b = df - 4688
	m.G0 = b
	if 33030144 <= uint32(b+2640) {
		goto B
	}
	dg = *(*int32)(unsafe.Add(a, _consts[10]))
	if uint32(dg-(b+2640)) < 131073 {
		goto B
	}
	Fn390(m, b+2640)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
B:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = c
	di = 0
	dj = *(*int32)(unsafe.Add(a, _consts[6]))
	E = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	e = *(*int32)(unsafe.Add(a, _consts[5]))
	F = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	dk = base.B2i32(F != 72)
	bm = c
	f = float64(0)
h:
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = f
	if F != 72 {
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = 1
	i9 = *(*float64)(unsafe.Add(a, uint32(l7)))
	dl = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(i9))))
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = base.F64_convert_i32_u(dl)
T:
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	if fx != 1 {
		goto C
	}
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	if fy != 1 {
		goto C
	}
	ja = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	jb = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	if base.F64_lt(ja, jb) != 0 {
		goto D
	}
U:
	cf = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = cf
	hM = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = hM
	aT = base.I32_wrap_i64(cf)
	if aT == 72 {
		goto V
	}
	if aT == 0 {
		goto W
	}
	cg = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = cg
	ch = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = ch
	hN = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	hO = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = hO
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = hN
	Fn529(m, b+2368, b+1632, 304, b+1616, 1214904, 1)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = ci
X:
	cp = int64(*(*uint32)(unsafe.Add(a, uint32(l8)+8)))
	if cp != 7 {
		goto Y
	}
	jj = *(*float64)(unsafe.Add(a, uint32(l8)))
	if base.I32_trunc_sat_f64_u(jj) == 0 {
		goto i
	}
Y:
	cq = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+8)))
	if cq != 7 {
		goto Z
	}
	jk = *(*float64)(unsafe.Add(a, uint32(l6)))
	if base.I32_trunc_sat_f64_u(jk) == 0 {
		goto aa
	}
Z:
	hQ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = hR
	Fn1867(m, b+2624, b+1600, 68192, 1214976)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = 2
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	jl = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	aU = base.B2i32(hS != 1) | base.F64_ne(jl, float64(4))
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = base.F64_convert_i32_u(aU)
	if aU != 1 {
		goto c
	}
	if cq == 0 {
		goto ab
	}
	cr = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = cr
	cs = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = cs
	hT = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = hU
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = cs
	Fn529(m, b+2368, b+1584, 68192, b+1568, 1215048, 1)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(l10)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = h0
	Fn529(m, b+2368, b+1552, 84080, b+1536, 1215120, 1)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = h4
	Fn1867(m, b+2368, b+1520, 82856, 1215192)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = W
	ct = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = W
	if 1 < uint64(W+-1) {
		goto ac
	}
	c7 = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	c8 = float64(0)
	if base.F64_gt(c7, c8)|base.F64_lt(c7, c8) == 1 {
		goto E
	}
c:
	aj = base.I32_wrap_i64(cp)
	if aj != 33 {
		goto ad
	}
	iA = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = iB
	v = b + 1776
	eG = 0
	eH = m.G0
	d = eH - 48
	m.G0 = d
	a2 = *(*int32)(unsafe.Add(a, _consts[5]))
	jn = *(*float64)(unsafe.Add(a, uint32(b+1296)))
	ak = a2 + base.I32_trunc_sat_f64_u(jn)
	eI = *(*int32)(unsafe.Add(a, uint32(ak)))
	if eI == eG {
		goto ae
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if eJ != 0 {
		goto af
	}
ae:
	cI = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = cI
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = cI
d:
	cK = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = cK
	iC = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = iC
	a3 = base.I32_wrap_i64(cK)
	if a3 == 33 {
		goto ag
	}
	if a3 != 6 {
		goto ah
	}
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(v))) = 4665131079630323712
F:
	m.G0 = d + 48
	iF = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = iG
	a4 = b + 1280
	a5 = 7664
	a6 = 6
	cL = *(*int64)(unsafe.Add(a, uint32(a4)+8))
	if cL&-129 == 67 {
		goto ai
	}
	A = 0
e:
	aA = base.F64_convert_i32_s(A)
aj:
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = aA
	if base.F64_eq(aA, float64(0)) != 0 {
		goto i
	}
	cM = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = cM
	iH = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = iH
	a7 = 0
	cN = cM & 4294967295
	if cN != 7 {
		O = a7
		goto j
	}
	jq = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	B = base.I32_trunc_sat_f64_u(jq)
	a8 = e + B
	N = int32(*(*uint16)(unsafe.Add(a, uint32(a8)+6)))
	if N == 0 {
		O = B
		goto j
	}
	iI = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = iJ
	eS = Fn826(m, b+1264)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	if eS != 0 {
		O = B
		goto j
	}
	eU = 0
	eV = *(*int32)(unsafe.Add(a, _consts[5]))
	eW = *(*int32)(unsafe.Add(a, _consts[112]))
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(eV+eW+N*24)+22)))
	if eX == 0 {
		goto ak
	}
	O = B
j:
	iK = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = iL
	Fn846(m, b+2368, b+1248)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	iM = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = iN
	jr = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	eZ = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(jr))))
	ao = 65536
	a9 = a7
	ba = O
	ap = eZ
al:
	e5 = *(*int32)(unsafe.Add(a, _consts[113]))
	if ap == 0 {
		goto i
	}
	js = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	aq = e + base.I32_trunc_sat_f64_u(js)
	P = 0
	C = a9 + e + 4
	ar = e
am:
	if ao != 65536 {
		goto an
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if uint32(e6) <= uint32(P) {
		goto k
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	if uint32(e7) <= uint32(P) {
		goto k
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	t = *(*int64)(unsafe.Add(a, uint32(ar+e8)))
	if t == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(t) {
		goto ao
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = t
l:
	iO = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = iP
ap:
	fb = int32(*(*uint16)(unsafe.Add(a, uint32(e+ba)+6)))
	if ao == fb {
		goto f
	}
	if cN != 7 {
		goto aq
	}
	fc = *(*int32)(unsafe.Add(a, _consts[113]))
	if fc == e5 {
		goto f
	}
aq:
	iQ = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = iT
	Fn713(m, b+1760, b+1232, b+1216)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	if 1 < uint64(cQ+-1) {
		goto ar
	}
	db = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	dc = float64(0)
	if base.F64_gt(db, dc)|base.F64_lt(db, dc) == 1 {
		goto f
	}
b:
	bd = P + 1
	if ap != bd {
		P = bd
		C = C + 12
		ar = ar + 8
		goto am
	}
i:
	fj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fj == 0 {
		goto as
	}
	i2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = i3
at:
	m.G0 = b + 4688
	return
a:
	return
S:
	fv = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = fw
	Fn1167(m, b+2608, b+1728)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	goto T
D:
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = f
	if F != 72 {
		goto au
	}
	if base.F64_gt(f, float64(-1)) == 0 {
		goto G
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto G
	}
	n = base.I32_trunc_sat_f64_u(f)
av:
	if 2147483646 < uint32(n) {
		goto H
	}
	if base.F64_ne(f, base.F64_convert_i32_u(n)) != 0 {
		goto H
	}
	jc = *(*float64)(unsafe.Add(a, uint32(l7)))
	aD = base.I32_trunc_sat_f64_u(jc)
	Z = e + aD
	dp = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(dp) <= uint32(n) {
		goto m
	}
	dq = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if uint32(dq) <= uint32(n) {
		goto m
	}
	dr = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	o = *(*int64)(unsafe.Add(a, uint32(e+dr+n<<3)))
	if o == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(o) {
		goto aw
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = o
n:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = bo
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = fT
	if base.I32_wrap_i64(bo) != 0 {
		goto ax
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = base.F64_convert_i32_u(aD)
	bp = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bp
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = fU
	Fn1040(m, b+2544, b+880, n)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
ax:
	fV = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = fW
o:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = bq
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = fX
	aa = base.I32_wrap_i64(bq)
	if aa != 72 {
		goto ay
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = 1
	jd = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	aF = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(jd))))
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = base.F64_convert_i32_u(aF)
	if aF != 4 {
		goto az
	}
	fY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = f1
	je = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	ab = base.I32_trunc_sat_f64_u(je)
	u = e + ab
	dw = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(dw) < 3 {
		goto I
	}
	dx = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 2 < uint32(dx) {
		goto aA
	}
I:
	b9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = b9
p:
	ca = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = ca
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = hq
	if base.I32_wrap_i64(ca) != 0 {
		goto aB
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = base.F64_convert_i32_u(ab)
	cb = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cb
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = hr
	Fn1040(m, b+2512, b+160, 2)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
aB:
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = ht
	eb = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(eb) < 4 {
		goto q
	}
	ec = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if uint32(ec) <= 3 {
		goto q
	}
	ed = *(*int32)(unsafe.Add(a, uint32(u)+4))
	r = *(*int64)(unsafe.Add(a, uint32(e+ed)+24))
	if r == 0 {
		goto q
	}
	if 18444492273895866367 < uint64(r) {
		goto aC
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = r
r:
	cd = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = cd
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = hu
	if base.I32_wrap_i64(cd) != 0 {
		goto aD
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = base.F64_convert_i32_u(ab)
	ce = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ce
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = hv
	Fn1040(m, b+2480, b+144, 3)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
aD:
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = hx
J:
	if bm == 6 {
		goto aE
	}
	ef = 0
	aR = Fn1738(m, ef, 6)
	a = m.M
	eg = *(*int32)(unsafe.Add(a, _consts[5]))
	aS = aR + eg
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(aS))) = dj + 279
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = base.F64_convert_i32_u(aR)
aE:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = k
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hz
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(l10)))
	*(*int64)(unsafe.Add(a, uint32(b))) = hL
	Fn242(m, b+2368, b+128, l2, b+112, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	bm = 6
	f = base.F64_add(f, float64(1))
	goto h
C:
	fz = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = fC
	dn = Fn1862(m, b+1712, b+1696)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	if dn != -1 {
		goto U
	}
	goto D
m:
	bn = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = bn
	goto n
au:
	if F&-129 != 67 {
		goto aF
	}
	fH = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = fK
	Fn584(m, b+2368, b+944, b+928)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = fM
	goto o
G:
	if base.F64_gt(f, float64(0)) != 0 {
		goto aG
	}
	aC = 0
aH:
	n = aC
	goto av
aG:
	aC = -1
	goto aH
H:
	fD = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = fG
	Fn1160(m, b+2560, b+912, b+896)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto o
aw:
	if o&4398046511104 != 0 {
		aE = b + 2368
		*(*int64)(unsafe.Add(a, uint32(aE)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aE))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto n
aF:
	fN = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = fQ
	Fn1160(m, b+2368, b+976, b+960)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = fS
	goto o
s:
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = gB
	bI = 4678110814396219392
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = bI
	bJ = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = bJ
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = w
	bK = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = w
	Fn988(m, b+2368, b+640, b+624, b+608)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = bM
	T = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = T
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = T
	bN = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = x
	gC = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	gD = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = gD
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = gC
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = x
	Fn57(m, b+2448, l2, b+592, b+576, b+560, b+544, b+528)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	dM = *(*int32)(unsafe.Add(a, uint32(b)+2456))
	if dM == 0 {
		goto aI
	}
	bO = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = bO
	bP = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = bP
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = gF
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bP
	Fn529(m, b+2368, b+512, 82856, b+496, 1214400, 1)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = gL
	Fn529(m, b+2368, b+480, 83904, b+464, 1214472, 1)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = gN
	bQ = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = bQ
	bR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bR
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = gP
	Fn529(m, b+2368, b+448, 68192, b+432, 1214544, 1)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(l10)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = gV
	Fn529(m, b+2368, b+416, 84080, b+400, 1214616, 1)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = gZ
	Fn1867(m, b+2368, b+384, 82856, 1214688)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = U
	bS = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = U
	if 1 < uint64(U+-1) {
		goto aJ
	}
	c3 = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	c4 = float64(0)
	if base.F64_gt(c3, c4)|base.F64_lt(c3, c4) == 1 {
		goto K
	}
t:
	f = base.F64_add(f, float64(1))
	goto h
g:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = bG
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = gu
	if base.I32_wrap_i64(bG) != 0 {
		goto aK
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = base.F64_convert_i32_u(aH)
	bH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bH
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = gv
	Fn1040(m, b+2368, b+656, 5)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = gx
aK:
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = gz
	goto s
u:
	bF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = bF
	goto g
L:
	if aa&-129 != 67 {
		goto aL
	}
	bB = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = bB
	bC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = bC
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = gm
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bC
	Fn584(m, b+2368, b+688, b+672)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = gp
	goto s
az:
	jg = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	aH = base.I32_trunc_sat_f64_u(jg)
	ac = e + aH
	dE = *(*int32)(unsafe.Add(a, uint32(ac)))
	if uint32(dE) < 6 {
		goto u
	}
	dF = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if uint32(dF) <= 5 {
		goto u
	}
	dG = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	q = *(*int64)(unsafe.Add(a, uint32(e+dG)+40))
	if q == 0 {
		goto u
	}
	if 18444492273895866367 < uint64(q) {
		goto aM
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = q
	goto g
aN:
	bv = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = bv
	bw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = bw
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = gg
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bw
	Fn1160(m, b+2368, b+848, b+832)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = bx
	bz = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = bz
	bA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bA
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = gi
	Fn1160(m, b+2368, b+816, b+800)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = gk
	goto J
aA:
	dB = *(*int32)(unsafe.Add(a, uint32(u)+4))
	p = *(*int64)(unsafe.Add(a, uint32(e+dB)+16))
	if p == 0 {
		goto I
	}
	if 18444492273895866367 < uint64(p) {
		goto aO
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = p
	goto p
ay:
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = f3
	Fn1167(m, b+2576, b+864)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	if f4 != 1 {
		goto L
	}
	jf = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	if base.F64_ne(jf, float64(4)) != 0 {
		goto L
	}
	f5 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = f8
	if aa&-129 != 67 {
		goto aN
	}
	br = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = br
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ga
	bs = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = br
	Fn584(m, b+2528, b+784, b+768)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	bt = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = bt
	bu = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bu
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ge
	Fn584(m, b+2496, b+752, b+736)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	goto J
aO:
	if p&4398046511104 != 0 {
		aG = b + 2368
		*(*int64)(unsafe.Add(a, uint32(aG)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aG))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto p
aM:
	if q&4398046511104 != 0 {
		aI = b + 2368
		*(*int64)(unsafe.Add(a, uint32(aI)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aI))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto g
aL:
	bD = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = bD
	bE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = bE
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = gr
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bE
	Fn1160(m, b+2368, b+720, b+704)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = gt
	goto s
aI:
	Fn1758(m, 42, 67216)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	g2 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = g3
	Fn1867(m, b+2368, b+352, 84304, 1214760)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = bT
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = g4
	if base.I32_wrap_i64(bT) != 72 {
		goto aP
	}
	jh = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	dW = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(jh))+12))
	if dW == 0 {
		goto aQ
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bU
	Fn1867(m, b+2432, b+272, 68168, 1214832)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bW
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = g8
	Fn1159(m, b+2368, b+256, b+240, b+224)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = ha
aR:
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = hj
	f = base.F64_add(f, float64(1))
	goto h
aJ:
	if U == 0 {
		goto t
	}
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = g1
	ad = b + 368
	av = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	if av != 1 {
		goto aS
	}
	c5 = *(*float64)(unsafe.Add(a, uint32(ad)))
	c6 = float64(0)
	G = base.F64_gt(c5, c6) | base.F64_lt(c5, c6)
v:
	if G == 0 {
		goto t
	}
	goto K
aS:
	ay = *(*float64)(unsafe.Add(a, uint32(ad)))
	if av&-129 == 67 {
		dS = 0
		dT = *(*int32)(unsafe.Add(a, _consts[5]))
		dU = *(*int32)(unsafe.Add(a, uint32(dT+base.I32_trunc_sat_f64_u(ay))))
		G = base.B2i32(dU != dS)
		goto v
	}
	if av == 4 {
		G = base.F64_ne(ay, float64(0))
		goto v
	}
	G = base.B2i32(base.I32_trunc_sat_f64_u(ay) != 0)
	goto v
aP:
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b5
	Fn1867(m, b+2400, b+336, 68168, 1282296)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b7
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = hn
	Fn1159(m, b+2368, b+320, b+304, b+288)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = hp
	goto t
aQ:
	aJ = 72
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(E<<1)+uint32(_consts[1]))))
	ae = E * 12
	H = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[2])))
	dZ = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[3])))
	if uint32(dZ) <= uint32(H) {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[2]))) = H + aK
	d0 = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*uint8)(unsafe.Add(a, uint32(d0+int32(uint32(H)>>4)))) = uint8(aJ)
	y = H
aU:
	I = e + y
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = y + 16
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	hb = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = hc
	aL = b + 208
	h = *(*float64)(unsafe.Add(a, uint32(aL)))
	bY = *(*int64)(unsafe.Add(a, uint32(aL)+8))
	bZ = bY + -1
	if 3 < uint64(bZ) {
		goto w
	}
	switch base.I32_wrap_i64(bZ) {
	default:
	case 1, 2:
		goto w
	case 3:
		goto aV
	}
	b0 = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(b0) {
		goto aW
	}
	b1 = b0
aX:
	V = b1
M:
	d4 = 0
	d5 = *(*int32)(unsafe.Add(a, _consts[5]))
	aP = d5 + y
	*(*int32)(unsafe.Add(a, uint32(aP))) = 1
	if V == 0 {
		goto aY
	}
	b3 = V
aZ:
	*(*int64)(unsafe.Add(a, uint32(aP+d4)+16)) = b3
	*(*int32)(unsafe.Add(a, uint32(I))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = base.F64_convert_i32_u(y)
	b4 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b4
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = hf
	Fn804(m, b+2368, b+192, b+176)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = hh
	goto aR
aT:
	d1 = Fn1760(m, aK, aJ)
	a = m.M
	y = d1
	goto aU
w:
	V = bY<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto M
aV:
	if base.F64_ge(h, float64(0)) == 0 {
		goto a0
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto w
	}
a0:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto N
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto N
	}
	aO = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
a1:
	V = base.I64_extend_i32_u(aO) | -2212217395085312
	goto M
aW:
	b1 = 9221120237041090560
	goto aX
N:
	d2 = 0
	aM = Fn1738(m, d2, 4)
	a = m.M
	d3 = *(*int32)(unsafe.Add(a, _consts[5]))
	af = aM + d3
	b2 = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = b2
	*(*int32)(unsafe.Add(a, uint32(af))) = base.F64_lt(h, float64(0))
	if uint64(b2) < 4294967296 {
		goto a2
	}
	aN = 2
a3:
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = aN
	aO = aM
	goto a1
a2:
	aN = 1
	goto a3
aY:
	b3 = -2243003720663040
	goto aZ
q:
	cc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = cc
	goto r
aC:
	if r&4398046511104 != 0 {
		aQ = b + 2368
		*(*int64)(unsafe.Add(a, uint32(aQ)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aQ))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto r
W:
	Fn1758(m, 42, 67216)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	ji = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ji))
	ck = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = ck
	cl = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = cl
	cm = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = cm
	cn = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = cn
	co = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = co
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = hP
	Fn610(m, b+2368, b+1680, b+1664, b+1648)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = 0
	goto X
aa:
	be = 72
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(bf<<1)+uint32(_consts[1]))))
	at = bf * 12
	R = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[2])))
	fl = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[3])))
	if uint32(fl) <= uint32(R) {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[2]))) = R + bg
	fm = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*uint8)(unsafe.Add(a, uint32(fm+int32(uint32(R)>>4)))) = uint8(be)
	D = R
a5:
	S = e + D
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = D + 16
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	cS = 4647275010795241472
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = cS
	cT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cS
	bh = b + 1136
	j = *(*float64)(unsafe.Add(a, uint32(bh)))
	cU = *(*int64)(unsafe.Add(a, uint32(bh)+8))
	cV = cU + -1
	if 3 < uint64(cV) {
		goto x
	}
	switch base.I32_wrap_i64(cV) {
	default:
	case 1, 2:
		goto x
	case 3:
		goto a6
	}
	cW = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(cW) {
		goto a7
	}
	cX = cW
a8:
	Y = cX
O:
	fq = 0
	fr = *(*int32)(unsafe.Add(a, _consts[5]))
	bl = fr + D
	*(*int32)(unsafe.Add(a, uint32(bl))) = 1
	if Y == 0 {
		goto a9
	}
	cZ = Y
ba:
	*(*int64)(unsafe.Add(a, uint32(bl+fq)+16)) = cZ
	*(*int32)(unsafe.Add(a, uint32(S))) = 1
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = l
	c0 = 4647275010795241472
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = l
	c1 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = c1
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = base.F64_convert_i32_u(D)
	c2 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = c2
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = i4
	Fn214(m, b+2624, b+1120, b+1104, b+1088, b+1072)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = g
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = i6
	Fn471(m, b+1872, b+1056, b+1040, b+1024, b+1008)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = i8
	Fn1756(m, b+992)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	Fn1758(m, 42, 67216)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	h7 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = h8
	Fn1867(m, b+2368, b+1488, 84304, 1215264)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = cu
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = h9
	if base.I32_wrap_i64(cu) != 72 {
		goto bb
	}
	jm = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	et = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(jm))+12))
	if et == 0 {
		goto bc
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = cv
	Fn1867(m, b+2416, b+1408, 68168, 1215336)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = cx
	ia = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = id
	Fn1159(m, b+2368, b+1392, b+1376, b+1360)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	ie = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = ig
bd:
	io = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = ip
be:
	iy = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = iz
	goto c
ac:
	if W == 0 {
		goto c
	}
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = h6
	ag = b + 1504
	aw = *(*int64)(unsafe.Add(a, uint32(ag)+8))
	if aw != 1 {
		goto bf
	}
	c9 = *(*float64)(unsafe.Add(a, uint32(ag)))
	da = float64(0)
	J = base.F64_gt(c9, da) | base.F64_lt(c9, da)
y:
	if J == 0 {
		goto c
	}
	goto E
bf:
	az = *(*float64)(unsafe.Add(a, uint32(ag)))
	if aw&-129 == 67 {
		ep = 0
		eq = *(*int32)(unsafe.Add(a, _consts[5]))
		er = *(*int32)(unsafe.Add(a, uint32(eq+base.I32_trunc_sat_f64_u(az))))
		J = base.B2i32(er != ep)
		goto y
	}
	if aw == 4 {
		J = base.F64_ne(az, float64(0))
		goto y
	}
	J = base.B2i32(base.I32_trunc_sat_f64_u(az) != 0)
	goto y
bb:
	cG = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = cG
	Fn1867(m, b+2384, b+1472, 68168, 1282368)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	iq = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = iv
	Fn1159(m, b+2368, b+1456, b+1440, b+1424)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	iw = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = ix
	goto be
bc:
	aV = 72
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(E<<1)+uint32(_consts[1]))))
	ah = E * 12
	K = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[2])))
	ew = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[3])))
	if uint32(ew) <= uint32(K) {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[2]))) = K + aW
	ex = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*uint8)(unsafe.Add(a, uint32(ex+int32(uint32(K)>>4)))) = uint8(aV)
	z = K
bh:
	L = e + z
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = z + 16
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	ih = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ii
	aX = b + 1344
	i = *(*float64)(unsafe.Add(a, uint32(aX)))
	cz = *(*int64)(unsafe.Add(a, uint32(aX)+8))
	cA = cz + -1
	if 3 < uint64(cA) {
		goto z
	}
	switch base.I32_wrap_i64(cA) {
	default:
	case 1, 2:
		goto z
	case 3:
		goto bi
	}
	cB = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(cB) {
		goto bj
	}
	cC = cB
bk:
	X = cC
P:
	eB = 0
	eC = *(*int32)(unsafe.Add(a, _consts[5]))
	a1 = eC + z
	*(*int32)(unsafe.Add(a, uint32(a1))) = 1
	if X == 0 {
		goto bl
	}
	cE = X
bm:
	*(*int64)(unsafe.Add(a, uint32(a1+eB)+16)) = cE
	*(*int32)(unsafe.Add(a, uint32(L))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = base.F64_convert_i32_u(z)
	cF = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cF
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = il
	Fn804(m, b+2368, b+1328, b+1312)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	im = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = in
	goto bd
bg:
	ey = Fn1760(m, aW, aV)
	a = m.M
	z = ey
	goto bh
z:
	X = cz<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto P
bi:
	if base.F64_ge(i, float64(0)) == 0 {
		goto bn
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto z
	}
bn:
	if base.F64_ge(i, float64(2.251799813685248e+15)) == 0 {
		goto Q
	}
	if base.F64_lt(i, float64(2.251804108652544e+15)) == 0 {
		goto Q
	}
	a0 = base.I32_trunc_sat_f64_u(base.F64_add(i, float64(-2.251799813685248e+15)))
bo:
	X = base.I64_extend_i32_u(a0) | -2212217395085312
	goto P
bj:
	cC = 9221120237041090560
	goto bk
Q:
	ez = 0
	aY = Fn1738(m, ez, 4)
	a = m.M
	eA = *(*int32)(unsafe.Add(a, _consts[5]))
	ai = aY + eA
	cD = base.I64_trunc_sat_f64_u(base.F64_abs(i))
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = cD
	*(*int32)(unsafe.Add(a, uint32(ai))) = base.F64_lt(i, float64(0))
	if uint64(cD) < 4294967296 {
		goto bp
	}
	aZ = 2
bq:
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = aZ
	a0 = aY
	goto bo
bp:
	aZ = 1
	goto bq
bl:
	cE = -2243003720663040
	goto bm
ad:
	aA = base.F64_convert_i32_u(base.B2i32(2 < uint32(aj&-5)) & base.B2i32(aj&-129 != 67))
	goto aj
af:
	eK = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	s = *(*int64)(unsafe.Add(a, uint32(a2+eK)))
	if s == 0 {
		cJ = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = cJ
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = cJ
		goto d
	}
	if !(18444492273895866367 < uint64(s)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = s
		goto d
	}
	if s&4398046511104 != 0 {
		Fn1739(m, d+32, s)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto d
ah:
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(v))) = 4665148671816368128
	goto F
ag:
	iD = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = iE
	Fn732(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 195
	jo = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(v))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(jo))
	goto F
ai:
	jp = *(*float64)(unsafe.Add(a, uint32(a4)))
	al = base.I32_trunc_sat_f64_u(jp)
	if a5 == al {
		A = 1
		goto e
	}
	eL = 0
	am = *(*int32)(unsafe.Add(a, _consts[5]))
	an = am + al
	eM = *(*int32)(unsafe.Add(a, uint32(an)))
	if eM != a6 {
		goto br
	}
	if cL == 195 {
		goto bs
	}
	eN = Fn1848(m, a5, al, a6)
	a = m.M
	A = eN
	goto e
br:
	A = eL
	goto e
bs:
	eO = *(*int32)(unsafe.Add(a, uint32(an+4)))
	eP = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[103])))
	eQ = *(*int32)(unsafe.Add(a, uint32(an+6)))
	eR = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[104])))
	A = base.B2i32(eO == eP) & base.B2i32(eQ == eR)
	goto e
ak:
	e0 = int32(*(*uint16)(unsafe.Add(a, uint32(a8))))
	e1 = 0
	e2 = *(*int32)(unsafe.Add(a, _consts[5]))
	e3 = *(*int32)(unsafe.Add(a, _consts[112]))
	e4 = *(*int32)(unsafe.Add(a, uint32(e2+e3+N*24)+8))
	ao = N
	a9 = e4 + 8
	ba = B
	ap = e0
	goto al
k:
	cP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = cP
	goto l
an:
	bc = 4
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(C+bc))))
	if e9&bc == 0 {
		goto b
	}
	cO = int64(*(*uint8)(unsafe.Add(a, uint32(C+5))))
	if cO == 5 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = cO
	fa = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = base.F64_convert_i32_u(fa)
	goto ap
ao:
	if t&4398046511104 != 0 {
		bb = b + 2368
		*(*int64)(unsafe.Add(a, uint32(bb)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bb))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto l
f:
	iW = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = iX
	Fn711(m, b+1744, b+1184)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	iY = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = i1
	Fn511(m, b+2368, b+1168, b+1152)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	goto b
ar:
	if cQ == 0 {
		goto b
	}
	iU = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = iV
	as = b + 1200
	ax = *(*int64)(unsafe.Add(a, uint32(as)+8))
	if ax != 1 {
		goto bt
	}
	dd = *(*float64)(unsafe.Add(a, uint32(as)))
	de = float64(0)
	Q = base.F64_gt(dd, de) | base.F64_lt(dd, de)
A:
	if Q == 0 {
		goto b
	}
	goto f
bt:
	aB = *(*float64)(unsafe.Add(a, uint32(as)))
	if ax&-129 == 67 {
		fe = 0
		ff = *(*int32)(unsafe.Add(a, _consts[5]))
		fg = *(*int32)(unsafe.Add(a, uint32(ff+base.I32_trunc_sat_f64_u(aB))))
		Q = base.B2i32(fg != fe)
		goto A
	}
	if ax == 4 {
		Q = base.F64_ne(aB, float64(0))
		goto A
	}
	Q = base.B2i32(base.I32_trunc_sat_f64_u(aB) != 0)
	goto A
as:
	cR = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cR
	*(*int64)(unsafe.Add(a, uint32(l0))) = cR
	goto at
a4:
	fn = Fn1760(m, bg, be)
	a = m.M
	D = fn
	goto a5
x:
	Y = cU<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto O
a6:
	if base.F64_ge(j, float64(0)) == 0 {
		goto bu
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto x
	}
bu:
	if base.F64_ge(j, float64(2.251799813685248e+15)) == 0 {
		goto R
	}
	if base.F64_lt(j, float64(2.251804108652544e+15)) == 0 {
		goto R
	}
	bk = base.I32_trunc_sat_f64_u(base.F64_add(j, float64(-2.251799813685248e+15)))
bv:
	Y = base.I64_extend_i32_u(bk) | -2212217395085312
	goto O
a7:
	cX = 9221120237041090560
	goto a8
R:
	fo = 0
	bi = Fn1738(m, fo, 4)
	a = m.M
	fp = *(*int32)(unsafe.Add(a, _consts[5]))
	au = bi + fp
	cY = base.I64_trunc_sat_f64_u(base.F64_abs(j))
	*(*int64)(unsafe.Add(a, uint32(au)+8)) = cY
	*(*int32)(unsafe.Add(a, uint32(au))) = base.F64_lt(j, float64(0))
	if uint64(cY) < 4294967296 {
		goto bw
	}
	bj = 2
bx:
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = bj
	bk = bi
	goto bv
bw:
	bj = 1
	goto bx
a9:
	cZ = -2243003720663040
	goto ba
}
func Fn251(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var pj, b, pk, pl, bT, bU, aU, O, pm, pn, po, pp, c, pq, P, bV int32
	var bW, pr, bX, ps, bY, aV, pt, pu, bZ, pv, b0, e, b1, pw, b2, px int32
	var h, d, py, b3, pz, b4, b5, pA, pB, b6, b7, pC, b8, pD, pE, b9 int32
	var pF, ca, cb, pG, pH, pI, cc, pJ, cd, pK, pL, ce, pM, cf, cg, pN int32
	var pO, pP, ch, pQ, ci, pR, pS, cj, pT, ck, cl, pU, pV, cm, cn, pW int32
	var co, pX, pY, cp, pZ, cq, cr, p0, p1, cs, ct, p2, cu, p3, p4, cv int32
	var p5, cw, cx, p6, p7, cy, cz, p8, cA, p9, qa, cB, qb, cC, cD, qc int32
	var qd, cE, cF, qe, cG, qf, qg, cH, qh, cI, cJ, qi, qj, qk, cK, ql int32
	var cL, qm, qn, cM, qo, cN, cO, qp, qq, qr, cP, qs, cQ, qt, qu, cR int32
	var qv, cS, cT, qw, qx, cU, cV, qy, cW, qz, qA, cX, qB, cY, cZ, qC int32
	var qD, qE, c0, qF, c1, qG, qH, c2, qI, c3, c4, qJ, qK, qL, c5, qM int32
	var c6, qN, qO, c7, qP, c8, c9, qQ, qR, qS, da, qT, db, qU, qV, dc int32
	var qW, dd, de, qX, qY, qZ, df, q0, dg, q1, q2, dh, q3, di, dj, q4 int32
	var q5, dk, dl, q6, dm, q7, q8, dn, q9, do, dp, ra, rb, dq, dr, rc int32
	var ds, rd, re, dt, rf, du, dv, rg, rh, ri, dw, rj, dx, rk, rl, dy int32
	var rm, dz, dA, rn, ro, rp, dB, rq, dC, rr, rs, dD, rt, dE, dF, ru int32
	var rv, rw, dG, rx, dH, ry, rz, dI, rA, dJ, dK, rB, rC, rD, dL, rE int32
	var dM, rF, rG, dN, rH, dO, dP, rI, rJ, rK, dQ, rL, dR, rM, rN, dS int32
	var rO, dT, dU, rP, rQ, rR, dV, rS, dW, rT, rU, dX, rV, dY, dZ, rW int32
	var rX, d0, d1, rY, d2, rZ, r0, d3, r1, d4, d5, r2, r3, d6, d7, r4 int32
	var d8, r5, r6, d9, r7, ea, eb, r8, r9, sa, ec, sb, ed, sc, sd, ee int32
	var se, ef, eg, sf, sg, sh, eh, si, ei, sj, sk, ej, sl, ek, el, sm int32
	var sn, so, em, sp, en, sq, sr, eo, ss, ep, eq, st, su, sv, er, sw int32
	var es, sx, sy, et, sz, eu, ev, sA, sB, sC, ew, sD, ex, sE, sF, ey int32
	var sG, ez, eA, sH, sI, sJ, eB, sK, eC, sL, sM, eD, sN, eE, eF, sO int32
	var sP, sQ, eG, sR, eH, sS, sT, eI, sU, eJ, eK, sV, sW, sX, eL, sY int32
	var eM, sZ, s0, eN, s1, eO, eP, s2, s3, s4, eQ, s5, eR, s6, s7, eS int32
	var s8, eT, eU, s9, ta, tb, eV, tc, eW, td, te, eX, tf, eY, eZ, tg int32
	var th, ti, e0, tj, e1, tk, tl, e2, tm, e3, e4, tn, to, tp, e5, tq int32
	var e6, tr, ts, e7, tt, e8, e9, tu, tv, tw, fa, tx, fb, ty, tz, fc int32
	var tA, fd, fe, tB, tC, tD, ff, tE, fg, tF, tG, fh, tH, fi, fj, tI int32
	var tJ, tK, fk, tL, fl, tM, tN, fm, tO, fn, fo, tP, tQ, tR, fp, tS int32
	var fq, tT, tU, fr, tV, fs, ft, tW, tX, tY, fu, tZ, fv, t0, t1, fw int32
	var t2, fx, fy, t3, t4, t5, fz, t6, fA, t7, t8, fB, t9, fC, fD, ua int32
	var ub, uc, fE, ud, fF, ue, uf, fG, ug, fH, fI, uh, ui, uj, fJ, uk int32
	var fK, ul, um, fL, un, fM, fN, uo, up, fO, fP, uq, ur, fQ, us, fR int32
	var fS, ut, uu, fT, fU, uv, uw, ux, fV, uy, fW, fX, uz, uA, uB, uC int32
	var fY, uD, fZ, f0, uE, uF, uG, uH, f1, uI, f2, f3, uJ, uK, uL, uM int32
	var f4, uN, f5, f6, uO, uP, uQ, uR, f7, uS, f8, f9, uT, uU, uV, uW int32
	var ga, uX, gb, gc, uY, uZ, u0, u1, gd, u2, ge, gf, u3, u4, u5, u6 int32
	var gg, u7, gh, gi, u8, u9, va, vb, gj, vc, gk, gl, vd, ve, vf, vg int32
	var gm, vh, gn, gp, vi, vj, vk, vl, gq, vm, gr, gs, vn, vo, vp, vq int32
	var gt, vr, gu, gv, vs, vt, vu, vv, gw, vw, gx, gy, vx, vy, vz, vA int32
	var gz, vB, gA, gB, vC, vD, vE, vF, gC, vG, gD, gE, vH, vI, vJ, vK int32
	var gF, vL, gG, gH, vM, vN, vO, vP, gI, vQ, gJ, gK, vR, vS, vT, vU int32
	var gL, vV, gM, gN, vW, vX, vY, gO, vZ, gP, gQ, v0, v1, v2, v3, gR int32
	var v4, gS, gT, v5, v6, v7, v8, gU, v9, gV, gW, wa, wb, wc, wd, gX int32
	var we, gY, gZ, wf, wg, wh, wi, wj, wk, g0, wl, g1, g2, wm, wn, wo int32
	var wp, g3, wq, g4, g5, wr, ws, g6, wt, g7, g8, aW, Q, wu, wv, ww int32
	var wx, R, wy, wz, S, g9, ha, hb, wA, hc, wB, hd, he, wC, wD, wE int32
	var hf, hg, aX, T, wF, wG, wH, wI, U, wJ, wK, V, hh, hi, hj, wL int32
	var hk, wM, hl, hm, wN, wO, wP, wQ, wR, hn, wS, ho, hp, wT, wU, wV int32
	var wW, l, wX, A, aY, hq, aZ, wY, wZ, w0, a0, a1, a2, w1, w2, hr int32
	var hs, w3, w4, ht, w5, hu, hv, w6, w7, w8, w9, hw, xa, hx, hy, xb int32
	var xc, xd, xe, hz, xf, hA, hB, xg, xh, xi, xj, hC, xk, hD, hE, xl int32
	var xm, xn, xo, hF, xp, hG, hH, xq, xr, xs, xt, hI, xu, hJ, hK, xv int32
	var xw, xx, xy, hL, hM, a3, W, xz, xA, xB, xC, X, xD, xE, Y, hN int32
	var hO, hP, u, xF, hQ, xG, xH, n, xI, B, a4, hR, a5, xJ, xK, xL int32
	var a6, a7, a8, xM, xN, hS, hT, xO, xP, hU, xQ, hV, hW, xR, xS, xT int32
	var xU, hX, xV, hY, hZ, xW, xX, xY, xZ, x0, h0, x1, h1, x2, h2, x3 int32
	var h3, x4, h4, x5, h5, x6, h6, x7, h7, x8, h8, x9, h9, ya, ia, yb int32
	var ib, yc, ic, yd, id, ie, ye, ig, ih, a9, Z, yf, yg, yh, yi, aa int32
	var yj, yk, ab, ii, ij, ik, i, yl, ym, yn, il, yo, yp, o, yq, C int32
	var ba, im, bb, yr, ys, yt, bc, bd, be, yu, yv, in, io, yw, yx, yy int32
	var ip, iq, bf, ac, yz, yA, yB, yC, D, yD, ir, ad, is, it, yE, iu int32
	var yF, iv, iw, yG, yH, yI, yJ, ix, yK, iy, iz, yL, yM, yN, yO, iA int32
	var yP, iB, iC, yQ, yR, yS, yT, iD, yU, iE, iF, yV, yW, yX, yY, iG int32
	var yZ, iH, iI, y0, y1, y2, y3, iJ, y4, iK, iL, y5, y6, y7, y8, iM int32
	var y9, iN, iO, za, zb, zc, zd, iP, ze, iQ, iR, zf, zg, zh, zi, iS int32
	var zj, iT, iU, zk, zl, zm, zn, iV, zo, iW, iX, zp, zq, zr, zs, iY int32
	var zt, iZ, i0, zu, zv, i1, i2, i3, bg, ae, zw, zx, zy, zz, E, zA int32
	var i4, af, i5, i6, zB, i7, zC, i8, i9, zD, zE, zF, zG, ja, zH, jb int32
	var jc, zI, zJ, zK, zL, jd, zM, je, jf, zN, zO, zP, zQ, jg, zR, jh int32
	var ji, zS, zT, zU, zV, jj, zW, jk, jl, zX, zY, zZ, jm, jn, bh, ag int32
	var z0, z1, z2, z3, ah, z4, z5, ai, jo, jp, jq, z6, jr, z7, js, jt int32
	var z8, z9, Aa, Ab, ju, Ac, jv, jw, Ad, Ae, jx, jy, Af, jz, jA, jB int32
	var Ag, jC, jD, jE, Ah, jF, Ai, jG, jH, bi, aj, Aj, Ak, Al, Am, ak int32
	var An, Ao, al, jI, jJ, jK, v, Ap, Aq, Ar, jL, As, At, p, Au, F int32
	var bj, jM, bk, Av, Aw, Ax, bl, bm, bn, Ay, Az, jN, jO, AA, AB, jP int32
	var AC, jQ, jR, AD, AE, AF, jS, jT, bo, am, AG, AH, AI, AJ, an, AK int32
	var AL, ao, jU, jV, jW, G, AM, AN, jX, AO, AP, q, AQ, H, bp, jY int32
	var bq, AR, AS, AT, br, bs, bt, AU, AV, jZ, j0, AW, AX, j1, AY, j2 int32
	var j3, AZ, A0, bu, A1, A2, A3, ap, A4, j4, A5, j5, A6, A7, j6, A8 int32
	var j7, j8, A9, Ba, Bb, Bc, j9, Bd, ka, kb, Be, Bf, kc, kd, ke, kf int32
	var bv, aq, Bg, Bh, Bi, ar, as, Bj, Bk, Bl, kg, Bm, kh, ki, Bn, Bo int32
	var Bp, Bq, kj, Br, kk, kl, Bs, Bt, km, kn, ko, bw, Bu, bx, by, Bv int32
	var Bw, I, kp, kq, Bx, kr, By, Bz, ks, BA, kt, ku, BB, BC, BD, BE int32
	var kv, BF, kw, kx, BG, BH, BI, BJ, ky, BK, kz, kA, BL, BM, BN, BO int32
	var kB, BP, kC, kD, BQ, BR, BS, BT, kE, BU, kF, kG, BV, BW, BX, BY int32
	var kH, BZ, kI, kJ, B0, B1, B2, B3, kK, B4, kL, kM, B5, B6, at, kN int32
	var B7, B8, kO, B9, kP, kQ, Ca, Cb, Cc, Cd, kR, Ce, kS, kT, Cf, Cg int32
	var Ch, kU, kV, Ci, kW, Cj, kX, Ck, kY, Cl, kZ, Cm, k0, k1, Cn, Co int32
	var k2, Cp, k3, Cq, k4, Cr, k5, k6, Cs, k7, Ct, k8, au, Cu, k9, Cv int32
	var la, Cw, lb, Cx, lc, Cy, ld, Cz, le, CA, lf, CB, lg, CC, lh, CD int32
	var li, CE, lj, CF, lk, CG, ll, CH, lm, CI, ln, CJ, lo, CK, lp, CL int32
	var lq, CM, lr, CN, ls, lt, CO, lu, lv, bz, av, CP, CQ, CR, CS, aw int32
	var CT, CU, ax, lw, lx, ly, f, J, ay, CV, lz, CW, CX, r, CY, K int32
	var bA, lA, bB, CZ, C0, C1, bC, bD, bE, C2, C3, lB, lC, C4, C5, lD int32
	var C6, lE, lF, C7, C8, C9, Da, lG, Db, lH, lI, Dc, Dd, De, lJ, Df int32
	var lK, Dg, lL, Dh, lM, lN, Di, lO, lP, bF, az, Dj, Dk, Dl, Dm, aA int32
	var Dn, Do, aB, lQ, lR, lS, L, Dp, Dq, lT, Dr, Ds, s, Dt, N, bG int32
	var lU, bH, Du, Dv, Dw, bI, bJ, bK, Dx, Dy, lV, lW, Dz, DA, lX, DB int32
	var lY, lZ, DC, DD, DE, DF, DG, l4, DH, l5, l6, DI, DJ, DK, DL, DM int32
	var l7, DN, l8, DO, DP, DQ, l9, DR, ma, DS, DT, DU, DV, DW, DX, DY int32
	var DZ int32
	var g, mb, D0, D1, D2, D3, D4, D5, D6, D7, D8, D9, Ea, Eb, Ec, Ed int64
	var Ee, Ef, Eg, Eh, Ei, Ej, Ek, El, Em, En, Eo, Ep, Eq, Er, Es, Et int64
	var Eu, Ev, Ew, Ex, Ey, Ez, EA, EB, EC, ED, EE, EF, EG, EH, EI, EJ int64
	var EK, EL, EM, EN, EO, EP, EQ, ER, ES, ET, EU, EV, EW, EX, EY, EZ int64
	var E0, E1, E2, E3, E4, E5, E6, E7, E8, E9, Fa, Fb, Fc, Fd, Fe, Ff int64
	var Fg, Fh, Fi, Fj, Fk, Fl, Fm, Fn, Fo, Fp, Fq, Fr, mc, aC, Fs, md int64
	var Ft, Fu, me, aD, Fv, mf, mg, mh, Fw, Fx, mi, mj, mk, Fy, Fz, ml int64
	var mm, mn, FA, FB, mo, mp, mq, FC, FD, mr, ms, mt, FE, FF, mu, mv int64
	var mw, FG, FH, mx, my, mz, FI, FJ, mA, mB, mC, FK, FL, mD, mE, mF int64
	var FM, FN, mG, mH, mI, FO, FP, mJ, mK, mL, FQ, FR, mM, mN, mO, FS int64
	var FT, mP, mQ, mR, FU, FV, mS, mT, mU, FW, FX, mV, mW, mX, FY, FZ int64
	var mY, mZ, m0, F0, F1, m1, m2, m3, F2, F3, m4, m5, m6, F4, F5, m7 int64
	var F6, F7, m8, m9, na, F8, F9, Ga, Gb, Gc, Gd, nb, Ge, nc, Gf, Gg int64
	var j, nd, ne, nf, Gh, Gi, ng, Gj, Gk, bL, Gl, Gm, Gn, aE, nh, aF int64
	var ni, nj, nk, nl, nm, Go, Gp, nn, Gq, Gr, no, np, Gs, nq, nr, ns int64
	var nt, nu, Gt, nv, Gu, Gv, nw, aG, nx, ny, Gw, Gx, nz, aH, nA, nB int64
	var Gy, Gz, nC, aI, nD, nE, GA, GB, nF, aJ, nG, nH, GC, GD, GE, GF int64
	var bM, GG, GH, GI, GJ, GK, nI, nJ, GL, GM, aK, nK, nL, GN, nM, GO int64
	var GP, GQ, nN, GR, GS, GT, GU, aL, nO, GV, GW, GX, GY, GZ, G1, nP int64
	var nQ, G2, G3, G4, G5, nR, nS, G6, nT, G7, G8, G9, Ha, Hb, Hc, Hd int64
	var He, Hf, Hg, Hh, nU, aM, nV, nW, Hi, Hj, nX, nY, w, nZ, n0, Hk int64
	var Hl, n1, n2, n3, Hm, Hn, n4, aN, n5, n6, Ho, Hp, n7, aO, n8, n9 int64
	var Hq, Hr, oa, ob, x, oc, od, Hs, Ht, oe, of, y, og, oh, Hu, Hv int64
	var oi, aP, oj, ok, Hw, Hx, ol, aQ, om, on, Hy, Hz, HA, HB, oo, aR int64
	var op, oq, HC, HD, or, aS, os, ot, HE, HF, HG, HH, ou, ov, ow, HI int64
	var HJ, bN, HK, HL, HM, HN, HO, HP, HQ, ox, oy, HR, oz, HS, HT, HU int64
	var oA, HV, HW, HX, HY, oB, oC, HZ, oD, H0, H1, H2, oE, H3, H4, oF int64
	var oG, bO, H5, H6, H7, H8, bP, t, oH, oI, H9, oJ, oK, k, oL, Ia int64
	var Ib, Ic, Id, oM, oN, oO, Ie, If, Ig, Ih, Ii, Ij, Ik, Il, Im, In int64
	var Io, Ip, Iq, Ir, Is, It, Iu, Iv, z, Iw, Ix, Iy, Iz, oP, oQ, IA int64
	var oR, IB, IC, ID, oS, IE, IF, IG, IH, oT, oU, II, oV, IJ, IK, IL int64
	var oW, IM, IN, oX, IO, IP, oY, IQ, IR, IS, IT, IU, IV, IW, IX, IY int64
	var IZ, I0, I1, I2, I3, I4, I5, oZ, o0, I6, I7, o1 int64
	var I8, I9, Ja, Jb, Jc, Jd, Je, Jf, Jg, Jh, Ji, Jj, Jk, Jl, Jm, Jn float64
	var Jo, Jp, Jq, Jr, Js, Jt, Ju, Jv, Jw, Jx, Jy, Jz, JA, JB, JC, JD float64
	var JE, JF, o2, JG, JH, JI, JJ, JK, JL, JM, JN, JO, JP, JQ, JR, JS float64
	var JT, JU, JV, JW, o3, o4, o5, o6, o7, o8, o9, bQ, bR, JX, JY, bS float64
	var pa, pb, pc, pd, JZ, pe, aT, J0, pf, J1, pg, ph, pi float64
	pj = m.G0
	b = pj - 5168
	m.G0 = b
	if 33030144 <= uint32(b+3104) {
		goto ad
	}
	pk = *(*int32)(unsafe.Add(a, _consts[10]))
	if uint32(pk-(b+3104)) < 131073 {
		goto ad
	}
	Fn390(m, b+3104)
	a = m.M
	pl = m.ExcPending
	if pl != 0 {
		goto a
	}
ad:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = g
	bT = int32(*(*uint8)(unsafe.Add(a, _consts[114])))
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(bT<<1)+uint32(_consts[1]))))
	aU = bT * 12
	O = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[2])))
	pm = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[3])))
	if uint32(pm) <= uint32(O) {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[2]))) = O + bU
	pn = *(*int32)(unsafe.Add(a, _consts[4]))
	po = 37
	*(*uint8)(unsafe.Add(a, uint32(pn+int32(uint32(O)>>4)))) = uint8(po)
	c = O
bj:
	pq = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(pq+c))) = l1
	P = c + 32
	bV = 0
bk:
	bW = 0
	pr = *(*int32)(unsafe.Add(a, _consts[5]))
	bX = pr + P
	*(*uint8)(unsafe.Add(a, uint32(bX+-16))) = uint8(bW)
	mb = 0
	*(*int64)(unsafe.Add(a, uint32(bX+-24))) = mb
	ps = *(*int32)(unsafe.Add(a, _consts[5]))
	bY = ps + P
	*(*uint8)(unsafe.Add(a, uint32(bY))) = uint8(bW)
	*(*int64)(unsafe.Add(a, uint32(bY+-8))) = mb
	aV = bV + 2
	if 132 != aV {
		P = P + 32
		bV = aV
		goto bk
	}
	pt = 0
	pu = *(*int32)(unsafe.Add(a, _consts[5]))
	bZ = pu + c + aV<<4
	*(*int64)(unsafe.Add(a, uint32(bZ)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(bZ)+16)) = uint8(pt)
	pv = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(pv+c)+4)) = 133
	b0 = 0
	e = *(*int32)(unsafe.Add(a, _consts[6]))
	b1 = Fn1738(m, b0, 6)
	a = m.M
	pw = *(*int32)(unsafe.Add(a, _consts[5]))
	b2 = b1 + pw
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = b0
	*(*int32)(unsafe.Add(a, uint32(b2))) = e + 99
	px = 0
	h = *(*int32)(unsafe.Add(a, _consts[5]))
	d = c + h
	py = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+128)) = uint8(py)
	*(*float64)(unsafe.Add(a, uint32(d)+120)) = base.F64_convert_i32_u(b1)
	b3 = *(*int32)(unsafe.Add(a, _consts[7]))
	if b3 == px {
		goto ae
	}
	if uint32(c) < uint32(b3) {
		goto bl
	}
	pz = *(*int32)(unsafe.Add(a, _consts[9]))
	b4 = int32(uint32(c) >> 5)
	b5 = pz + b4&134217472 + b4&224
	D0 = *(*int64)(unsafe.Add(a, uint32(b5)))
	D1 = *(*int64)(unsafe.Add(a, uint32(b5)+16))
	if D0&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(D1^-1) == 0 {
		goto ae
	}
bl:
	pA = *(*int32)(unsafe.Add(a, _consts[8]))
	pB = 1
	*(*uint8)(unsafe.Add(a, uint32(pA+int32(uint32(c)>>9)))) = uint8(pB)
ae:
	b6 = 0
	b7 = Fn1738(m, b6, 6)
	a = m.M
	pC = *(*int32)(unsafe.Add(a, _consts[5]))
	b8 = b7 + pC
	*(*int32)(unsafe.Add(a, uint32(b8)+4)) = b6
	*(*int32)(unsafe.Add(a, uint32(b8))) = e + 105
	pD = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+288)) = uint8(pD)
	*(*float64)(unsafe.Add(a, uint32(d)+280)) = base.F64_convert_i32_u(b7)
	pE = 0
	b9 = *(*int32)(unsafe.Add(a, _consts[7]))
	if b9 == pE {
		goto af
	}
	if uint32(c) < uint32(b9) {
		goto bm
	}
	pF = *(*int32)(unsafe.Add(a, _consts[9]))
	ca = int32(uint32(c) >> 5)
	cb = pF + ca&134217472 + ca&224
	D2 = *(*int64)(unsafe.Add(a, uint32(cb)))
	D3 = *(*int64)(unsafe.Add(a, uint32(cb)+16))
	if D2&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(D3^-1) == 0 {
		goto af
	}
bm:
	pG = *(*int32)(unsafe.Add(a, _consts[8]))
	pH = 1
	*(*uint8)(unsafe.Add(a, uint32(pG+int32(uint32(c)>>9)))) = uint8(pH)
af:
	pI = 0
	cc = Fn1738(m, pI, 6)
	a = m.M
	pJ = *(*int32)(unsafe.Add(a, _consts[5]))
	cd = cc + pJ
	*(*int32)(unsafe.Add(a, uint32(cd)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(cd))) = e + 118
	pK = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+208)) = uint8(pK)
	*(*float64)(unsafe.Add(a, uint32(d)+200)) = base.F64_convert_i32_u(cc)
	pL = 0
	ce = *(*int32)(unsafe.Add(a, _consts[7]))
	if ce == pL {
		goto ag
	}
	if uint32(c) < uint32(ce) {
		goto bn
	}
	pM = *(*int32)(unsafe.Add(a, _consts[9]))
	cf = int32(uint32(c) >> 5)
	cg = pM + cf&134217472 + cf&224
	D4 = *(*int64)(unsafe.Add(a, uint32(cg)))
	D5 = *(*int64)(unsafe.Add(a, uint32(cg)+16))
	if D4&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(D5^-1) == 0 {
		goto ag
	}
bn:
	pN = *(*int32)(unsafe.Add(a, _consts[8]))
	pO = 1
	*(*uint8)(unsafe.Add(a, uint32(pN+int32(uint32(c)>>9)))) = uint8(pO)
ag:
	pP = 0
	ch = Fn1738(m, pP, 6)
	a = m.M
	pQ = *(*int32)(unsafe.Add(a, _consts[5]))
	ci = ch + pQ
	*(*int32)(unsafe.Add(a, uint32(ci)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(ci))) = e + 117
	pR = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+352)) = uint8(pR)
	*(*float64)(unsafe.Add(a, uint32(d)+344)) = base.F64_convert_i32_u(ch)
	pS = 0
	cj = *(*int32)(unsafe.Add(a, _consts[7]))
	if cj == pS {
		goto ah
	}
	if uint32(c) < uint32(cj) {
		goto bo
	}
	pT = *(*int32)(unsafe.Add(a, _consts[9]))
	ck = int32(uint32(c) >> 5)
	cl = pT + ck&134217472 + ck&224
	D6 = *(*int64)(unsafe.Add(a, uint32(cl)))
	D7 = *(*int64)(unsafe.Add(a, uint32(cl)+16))
	if D6&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(D7^-1) == 0 {
		goto ah
	}
bo:
	pU = *(*int32)(unsafe.Add(a, _consts[8]))
	pV = 1
	*(*uint8)(unsafe.Add(a, uint32(pU+int32(uint32(c)>>9)))) = uint8(pV)
ah:
	cm = 0
	cn = Fn1738(m, cm, 6)
	a = m.M
	pW = *(*int32)(unsafe.Add(a, _consts[5]))
	co = cn + pW
	*(*int32)(unsafe.Add(a, uint32(co)+4)) = cm
	*(*int32)(unsafe.Add(a, uint32(co))) = e + 127
	pX = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+400)) = uint8(pX)
	*(*float64)(unsafe.Add(a, uint32(d)+392)) = base.F64_convert_i32_u(cn)
	pY = 0
	cp = *(*int32)(unsafe.Add(a, _consts[7]))
	if cp == pY {
		goto ai
	}
	if uint32(c) < uint32(cp) {
		goto bp
	}
	pZ = *(*int32)(unsafe.Add(a, _consts[9]))
	cq = int32(uint32(c) >> 5)
	cr = pZ + cq&134217472 + cq&224
	D8 = *(*int64)(unsafe.Add(a, uint32(cr)))
	D9 = *(*int64)(unsafe.Add(a, uint32(cr)+16))
	if D8&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(D9^-1) == 0 {
		goto ai
	}
bp:
	p0 = *(*int32)(unsafe.Add(a, _consts[8]))
	p1 = 1
	*(*uint8)(unsafe.Add(a, uint32(p0+int32(uint32(c)>>9)))) = uint8(p1)
ai:
	cs = 0
	ct = Fn1738(m, cs, 6)
	a = m.M
	p2 = *(*int32)(unsafe.Add(a, _consts[5]))
	cu = ct + p2
	*(*int32)(unsafe.Add(a, uint32(cu)+4)) = cs
	*(*int32)(unsafe.Add(a, uint32(cu))) = e + 167
	p3 = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+640)) = uint8(p3)
	*(*float64)(unsafe.Add(a, uint32(d)+632)) = base.F64_convert_i32_u(ct)
	p4 = 0
	cv = *(*int32)(unsafe.Add(a, _consts[7]))
	if cv == p4 {
		goto aj
	}
	if uint32(c) < uint32(cv) {
		goto bq
	}
	p5 = *(*int32)(unsafe.Add(a, _consts[9]))
	cw = int32(uint32(c) >> 5)
	cx = p5 + cw&134217472 + cw&224
	Ea = *(*int64)(unsafe.Add(a, uint32(cx)))
	Eb = *(*int64)(unsafe.Add(a, uint32(cx)+16))
	if Ea&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(Eb^-1) == 0 {
		goto aj
	}
bq:
	p6 = *(*int32)(unsafe.Add(a, _consts[8]))
	p7 = 1
	*(*uint8)(unsafe.Add(a, uint32(p6+int32(uint32(c)>>9)))) = uint8(p7)
aj:
	cy = 0
	cz = Fn1738(m, cy, 6)
	a = m.M
	p8 = *(*int32)(unsafe.Add(a, _consts[5]))
	cA = cz + p8
	*(*int32)(unsafe.Add(a, uint32(cA)+4)) = cy
	*(*int32)(unsafe.Add(a, uint32(cA))) = e + 168
	p9 = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+688)) = uint8(p9)
	*(*float64)(unsafe.Add(a, uint32(d)+680)) = base.F64_convert_i32_u(cz)
	qa = 0
	cB = *(*int32)(unsafe.Add(a, _consts[7]))
	if cB == qa {
		goto ak
	}
	if uint32(c) < uint32(cB) {
		goto br
	}
	qb = *(*int32)(unsafe.Add(a, _consts[9]))
	cC = int32(uint32(c) >> 5)
	cD = qb + cC&134217472 + cC&224
	Ec = *(*int64)(unsafe.Add(a, uint32(cD)))
	Ed = *(*int64)(unsafe.Add(a, uint32(cD)+16))
	if Ec&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(Ed^-1) == 0 {
		goto ak
	}
br:
	qc = *(*int32)(unsafe.Add(a, _consts[8]))
	qd = 1
	*(*uint8)(unsafe.Add(a, uint32(qc+int32(uint32(c)>>9)))) = uint8(qd)
ak:
	cE = 0
	cF = Fn1738(m, cE, 6)
	a = m.M
	qe = *(*int32)(unsafe.Add(a, _consts[5]))
	cG = cF + qe
	*(*int32)(unsafe.Add(a, uint32(cG)+4)) = cE
	*(*int32)(unsafe.Add(a, uint32(cG))) = e + 308
	qf = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+2128)) = uint8(qf)
	*(*float64)(unsafe.Add(a, uint32(d)+2120)) = base.F64_convert_i32_u(cF)
	qg = 0
	cH = *(*int32)(unsafe.Add(a, _consts[7]))
	if cH == qg {
		goto al
	}
	if uint32(c) < uint32(cH) {
		goto bs
	}
	qh = *(*int32)(unsafe.Add(a, _consts[9]))
	cI = int32(uint32(c) >> 5)
	cJ = qh + cI&134217472 + cI&224
	Ee = *(*int64)(unsafe.Add(a, uint32(cJ)))
	Ef = *(*int64)(unsafe.Add(a, uint32(cJ)+16))
	if Ee&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(Ef^-1) == 0 {
		goto al
	}
bs:
	qi = *(*int32)(unsafe.Add(a, _consts[8]))
	qj = 1
	*(*uint8)(unsafe.Add(a, uint32(qi+int32(uint32(c)>>9)))) = uint8(qj)
al:
	qk = 0
	cK = Fn1738(m, qk, 6)
	a = m.M
	ql = *(*int32)(unsafe.Add(a, _consts[5]))
	cL = cK + ql
	*(*int32)(unsafe.Add(a, uint32(cL)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(cL))) = e + 145
	qm = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+528)) = uint8(qm)
	*(*float64)(unsafe.Add(a, uint32(d)+520)) = base.F64_convert_i32_u(cK)
	qn = 0
	cM = *(*int32)(unsafe.Add(a, _consts[7]))
	if cM == qn {
		goto am
	}
	if uint32(c) < uint32(cM) {
		goto bt
	}
	qo = *(*int32)(unsafe.Add(a, _consts[9]))
	cN = int32(uint32(c) >> 5)
	cO = qo + cN&134217472 + cN&224
	Eg = *(*int64)(unsafe.Add(a, uint32(cO)))
	Eh = *(*int64)(unsafe.Add(a, uint32(cO)+16))
	if Eg&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(Eh^-1) == 0 {
		goto am
	}
bt:
	qp = *(*int32)(unsafe.Add(a, _consts[8]))
	qq = 1
	*(*uint8)(unsafe.Add(a, uint32(qp+int32(uint32(c)>>9)))) = uint8(qq)
am:
	qr = 0
	cP = Fn1738(m, qr, 6)
	a = m.M
	qs = *(*int32)(unsafe.Add(a, _consts[5]))
	cQ = cP + qs
	*(*int32)(unsafe.Add(a, uint32(cQ)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(cQ))) = e + 146
	qt = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+544)) = uint8(qt)
	*(*float64)(unsafe.Add(a, uint32(d)+536)) = base.F64_convert_i32_u(cP)
	qu = 0
	cR = *(*int32)(unsafe.Add(a, _consts[7]))
	if cR == qu {
		goto an
	}
	if uint32(c) < uint32(cR) {
		goto bu
	}
	qv = *(*int32)(unsafe.Add(a, _consts[9]))
	cS = int32(uint32(c) >> 5)
	cT = qv + cS&134217472 + cS&224
	Ei = *(*int64)(unsafe.Add(a, uint32(cT)))
	Ej = *(*int64)(unsafe.Add(a, uint32(cT)+16))
	if Ei&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(Ej^-1) == 0 {
		goto an
	}
bu:
	qw = *(*int32)(unsafe.Add(a, _consts[8]))
	qx = 1
	*(*uint8)(unsafe.Add(a, uint32(qw+int32(uint32(c)>>9)))) = uint8(qx)
an:
	cU = 0
	cV = Fn1738(m, cU, 6)
	a = m.M
	qy = *(*int32)(unsafe.Add(a, _consts[5]))
	cW = cV + qy
	*(*int32)(unsafe.Add(a, uint32(cW)+4)) = cU
	*(*int32)(unsafe.Add(a, uint32(cW))) = e + 148
	qz = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+2080)) = uint8(qz)
	*(*float64)(unsafe.Add(a, uint32(d)+2072)) = base.F64_convert_i32_u(cV)
	qA = 0
	cX = *(*int32)(unsafe.Add(a, _consts[7]))
	if cX == qA {
		goto ao
	}
	if uint32(c) < uint32(cX) {
		goto bv
	}
	qB = *(*int32)(unsafe.Add(a, _consts[9]))
	cY = int32(uint32(c) >> 5)
	cZ = qB + cY&134217472 + cY&224
	Ek = *(*int64)(unsafe.Add(a, uint32(cZ)))
	El = *(*int64)(unsafe.Add(a, uint32(cZ)+16))
	if Ek&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(El^-1) == 0 {
		goto ao
	}
bv:
	qC = *(*int32)(unsafe.Add(a, _consts[8]))
	qD = 1
	*(*uint8)(unsafe.Add(a, uint32(qC+int32(uint32(c)>>9)))) = uint8(qD)
ao:
	qE = 0
	c0 = Fn1738(m, qE, 6)
	a = m.M
	qF = *(*int32)(unsafe.Add(a, _consts[5]))
	c1 = c0 + qF
	*(*int32)(unsafe.Add(a, uint32(c1)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(c1))) = e + 149
	qG = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+576)) = uint8(qG)
	*(*float64)(unsafe.Add(a, uint32(d)+568)) = base.F64_convert_i32_u(c0)
	qH = 0
	c2 = *(*int32)(unsafe.Add(a, _consts[7]))
	if c2 == qH {
		goto ap
	}
	if uint32(c) < uint32(c2) {
		goto bw
	}
	qI = *(*int32)(unsafe.Add(a, _consts[9]))
	c3 = int32(uint32(c) >> 5)
	c4 = qI + c3&134217472 + c3&224
	Em = *(*int64)(unsafe.Add(a, uint32(c4)))
	En = *(*int64)(unsafe.Add(a, uint32(c4)+16))
	if Em&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(En^-1) == 0 {
		goto ap
	}
bw:
	qJ = *(*int32)(unsafe.Add(a, _consts[8]))
	qK = 1
	*(*uint8)(unsafe.Add(a, uint32(qJ+int32(uint32(c)>>9)))) = uint8(qK)
ap:
	qL = 0
	c5 = Fn1738(m, qL, 6)
	a = m.M
	qM = *(*int32)(unsafe.Add(a, _consts[5]))
	c6 = c5 + qM
	*(*int32)(unsafe.Add(a, uint32(c6)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(c6))) = e + 150
	qN = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+2096)) = uint8(qN)
	*(*float64)(unsafe.Add(a, uint32(d)+2088)) = base.F64_convert_i32_u(c5)
	qO = 0
	c7 = *(*int32)(unsafe.Add(a, _consts[7]))
	if c7 == qO {
		goto aq
	}
	if uint32(c) < uint32(c7) {
		goto bx
	}
	qP = *(*int32)(unsafe.Add(a, _consts[9]))
	c8 = int32(uint32(c) >> 5)
	c9 = qP + c8&134217472 + c8&224
	Eo = *(*int64)(unsafe.Add(a, uint32(c9)))
	Ep = *(*int64)(unsafe.Add(a, uint32(c9)+16))
	if Eo&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(Ep^-1) == 0 {
		goto aq
	}
bx:
	qQ = *(*int32)(unsafe.Add(a, _consts[8]))
	qR = 1
	*(*uint8)(unsafe.Add(a, uint32(qQ+int32(uint32(c)>>9)))) = uint8(qR)
aq:
	qS = 0
	da = Fn1738(m, qS, 6)
	a = m.M
	qT = *(*int32)(unsafe.Add(a, _consts[5]))
	db = da + qT
	*(*int32)(unsafe.Add(a, uint32(db)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(db))) = e + 151
	qU = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+592)) = uint8(qU)
	*(*float64)(unsafe.Add(a, uint32(d)+584)) = base.F64_convert_i32_u(da)
	qV = 0
	dc = *(*int32)(unsafe.Add(a, _consts[7]))
	if dc == qV {
		goto ar
	}
	if uint32(c) < uint32(dc) {
		goto by
	}
	qW = *(*int32)(unsafe.Add(a, _consts[9]))
	dd = int32(uint32(c) >> 5)
	de = qW + dd&134217472 + dd&224
	Eq = *(*int64)(unsafe.Add(a, uint32(de)))
	Er = *(*int64)(unsafe.Add(a, uint32(de)+16))
	if Eq&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(Er^-1) == 0 {
		goto ar
	}
by:
	qX = *(*int32)(unsafe.Add(a, _consts[8]))
	qY = 1
	*(*uint8)(unsafe.Add(a, uint32(qX+int32(uint32(c)>>9)))) = uint8(qY)
ar:
	qZ = 0
	df = Fn1738(m, qZ, 6)
	a = m.M
	q0 = *(*int32)(unsafe.Add(a, _consts[5]))
	dg = df + q0
	*(*int32)(unsafe.Add(a, uint32(dg)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(dg))) = e + 152
	q1 = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+2112)) = uint8(q1)
	*(*float64)(unsafe.Add(a, uint32(d)+2104)) = base.F64_convert_i32_u(df)
	q2 = 0
	dh = *(*int32)(unsafe.Add(a, _consts[7]))
	if dh == q2 {
		goto as
	}
	if uint32(c) < uint32(dh) {
		goto bz
	}
	q3 = *(*int32)(unsafe.Add(a, _consts[9]))
	di = int32(uint32(c) >> 5)
	dj = q3 + di&134217472 + di&224
	Es = *(*int64)(unsafe.Add(a, uint32(dj)))
	Et = *(*int64)(unsafe.Add(a, uint32(dj)+16))
	if Es&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(Et^-1) == 0 {
		goto as
	}
bz:
	q4 = *(*int32)(unsafe.Add(a, _consts[8]))
	q5 = 1
	*(*uint8)(unsafe.Add(a, uint32(q4+int32(uint32(c)>>9)))) = uint8(q5)
as:
	dk = 0
	dl = Fn1738(m, dk, 6)
	a = m.M
	q6 = *(*int32)(unsafe.Add(a, _consts[5]))
	dm = dl + q6
	*(*int32)(unsafe.Add(a, uint32(dm)+4)) = dk
	*(*int32)(unsafe.Add(a, uint32(dm))) = e + 169
	q7 = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+704)) = uint8(q7)
	*(*float64)(unsafe.Add(a, uint32(d)+696)) = base.F64_convert_i32_u(dl)
	q8 = 0
	dn = *(*int32)(unsafe.Add(a, _consts[7]))
	if dn == q8 {
		goto at
	}
	if uint32(c) < uint32(dn) {
		goto bA
	}
	q9 = *(*int32)(unsafe.Add(a, _consts[9]))
	do = int32(uint32(c) >> 5)
	dp = q9 + do&134217472 + do&224
	Eu = *(*int64)(unsafe.Add(a, uint32(dp)))
	Ev = *(*int64)(unsafe.Add(a, uint32(dp)+16))
	if Eu&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(Ev^-1) == 0 {
		goto at
	}
bA:
	ra = *(*int32)(unsafe.Add(a, _consts[8]))
	rb = 1
	*(*uint8)(unsafe.Add(a, uint32(ra+int32(uint32(c)>>9)))) = uint8(rb)
at:
	dq = 0
	dr = Fn1738(m, dq, 6)
	a = m.M
	rc = *(*int32)(unsafe.Add(a, _consts[5]))
	ds = dr + rc
	*(*int32)(unsafe.Add(a, uint32(ds)+4)) = dq
	*(*int32)(unsafe.Add(a, uint32(ds))) = e + 170
	rd = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+720)) = uint8(rd)
	*(*float64)(unsafe.Add(a, uint32(d)+712)) = base.F64_convert_i32_u(dr)
	re = 0
	dt = *(*int32)(unsafe.Add(a, _consts[7]))
	if dt == re {
		goto au
	}
	if uint32(c) < uint32(dt) {
		goto bB
	}
	rf = *(*int32)(unsafe.Add(a, _consts[9]))
	du = int32(uint32(c) >> 5)
	dv = rf + du&134217472 + du&224
	Ew = *(*int64)(unsafe.Add(a, uint32(dv)))
	Ex = *(*int64)(unsafe.Add(a, uint32(dv)+16))
	if Ew&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(Ex^-1) == 0 {
		goto au
	}
bB:
	rg = *(*int32)(unsafe.Add(a, _consts[8]))
	rh = 1
	*(*uint8)(unsafe.Add(a, uint32(rg+int32(uint32(c)>>9)))) = uint8(rh)
au:
	ri = 0
	dw = Fn1738(m, ri, 6)
	a = m.M
	rj = *(*int32)(unsafe.Add(a, _consts[5]))
	dx = dw + rj
	*(*int32)(unsafe.Add(a, uint32(dx)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(dx))) = e + 175
	rk = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+928)) = uint8(rk)
	*(*float64)(unsafe.Add(a, uint32(d)+920)) = base.F64_convert_i32_u(dw)
	rl = 0
	dy = *(*int32)(unsafe.Add(a, _consts[7]))
	if dy == rl {
		goto av
	}
	if uint32(c) < uint32(dy) {
		goto bC
	}
	rm = *(*int32)(unsafe.Add(a, _consts[9]))
	dz = int32(uint32(c) >> 5)
	dA = rm + dz&134217472 + dz&224
	Ey = *(*int64)(unsafe.Add(a, uint32(dA)))
	Ez = *(*int64)(unsafe.Add(a, uint32(dA)+16))
	if Ey&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(Ez^-1) == 0 {
		goto av
	}
bC:
	rn = *(*int32)(unsafe.Add(a, _consts[8]))
	ro = 1
	*(*uint8)(unsafe.Add(a, uint32(rn+int32(uint32(c)>>9)))) = uint8(ro)
av:
	rp = 0
	dB = Fn1738(m, rp, 6)
	a = m.M
	rq = *(*int32)(unsafe.Add(a, _consts[5]))
	dC = dB + rq
	*(*int32)(unsafe.Add(a, uint32(dC)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(dC))) = e + 176
	rr = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+976)) = uint8(rr)
	*(*float64)(unsafe.Add(a, uint32(d)+968)) = base.F64_convert_i32_u(dB)
	rs = 0
	dD = *(*int32)(unsafe.Add(a, _consts[7]))
	if dD == rs {
		goto aw
	}
	if uint32(c) < uint32(dD) {
		goto bD
	}
	rt = *(*int32)(unsafe.Add(a, _consts[9]))
	dE = int32(uint32(c) >> 5)
	dF = rt + dE&134217472 + dE&224
	EA = *(*int64)(unsafe.Add(a, uint32(dF)))
	EB = *(*int64)(unsafe.Add(a, uint32(dF)+16))
	if EA&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(EB^-1) == 0 {
		goto aw
	}
bD:
	ru = *(*int32)(unsafe.Add(a, _consts[8]))
	rv = 1
	*(*uint8)(unsafe.Add(a, uint32(ru+int32(uint32(c)>>9)))) = uint8(rv)
aw:
	rw = 0
	dG = Fn1738(m, rw, 6)
	a = m.M
	rx = *(*int32)(unsafe.Add(a, _consts[5]))
	dH = dG + rx
	*(*int32)(unsafe.Add(a, uint32(dH)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(dH))) = e + 177
	ry = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+992)) = uint8(ry)
	*(*float64)(unsafe.Add(a, uint32(d)+984)) = base.F64_convert_i32_u(dG)
	rz = 0
	dI = *(*int32)(unsafe.Add(a, _consts[7]))
	if dI == rz {
		goto ax
	}
	if uint32(c) < uint32(dI) {
		goto bE
	}
	rA = *(*int32)(unsafe.Add(a, _consts[9]))
	dJ = int32(uint32(c) >> 5)
	dK = rA + dJ&134217472 + dJ&224
	EC = *(*int64)(unsafe.Add(a, uint32(dK)))
	ED = *(*int64)(unsafe.Add(a, uint32(dK)+16))
	if EC&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(ED^-1) == 0 {
		goto ax
	}
bE:
	rB = *(*int32)(unsafe.Add(a, _consts[8]))
	rC = 1
	*(*uint8)(unsafe.Add(a, uint32(rB+int32(uint32(c)>>9)))) = uint8(rC)
ax:
	rD = 0
	dL = Fn1738(m, rD, 6)
	a = m.M
	rE = *(*int32)(unsafe.Add(a, _consts[5]))
	dM = dL + rE
	*(*int32)(unsafe.Add(a, uint32(dM)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(dM))) = e + 178
	rF = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+1008)) = uint8(rF)
	*(*float64)(unsafe.Add(a, uint32(d)+1000)) = base.F64_convert_i32_u(dL)
	rG = 0
	dN = *(*int32)(unsafe.Add(a, _consts[7]))
	if dN == rG {
		goto ay
	}
	if uint32(c) < uint32(dN) {
		goto bF
	}
	rH = *(*int32)(unsafe.Add(a, _consts[9]))
	dO = int32(uint32(c) >> 5)
	dP = rH + dO&134217472 + dO&224
	EE = *(*int64)(unsafe.Add(a, uint32(dP)))
	EF = *(*int64)(unsafe.Add(a, uint32(dP)+16))
	if EE&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(EF^-1) == 0 {
		goto ay
	}
bF:
	rI = *(*int32)(unsafe.Add(a, _consts[8]))
	rJ = 1
	*(*uint8)(unsafe.Add(a, uint32(rI+int32(uint32(c)>>9)))) = uint8(rJ)
ay:
	rK = 0
	dQ = Fn1738(m, rK, 6)
	a = m.M
	rL = *(*int32)(unsafe.Add(a, _consts[5]))
	dR = dQ + rL
	*(*int32)(unsafe.Add(a, uint32(dR)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(dR))) = e + 179
	rM = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+1024)) = uint8(rM)
	*(*float64)(unsafe.Add(a, uint32(d)+1016)) = base.F64_convert_i32_u(dQ)
	rN = 0
	dS = *(*int32)(unsafe.Add(a, _consts[7]))
	if dS == rN {
		goto az
	}
	if uint32(c) < uint32(dS) {
		goto bG
	}
	rO = *(*int32)(unsafe.Add(a, _consts[9]))
	dT = int32(uint32(c) >> 5)
	dU = rO + dT&134217472 + dT&224
	EG = *(*int64)(unsafe.Add(a, uint32(dU)))
	EH = *(*int64)(unsafe.Add(a, uint32(dU)+16))
	if EG&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(EH^-1) == 0 {
		goto az
	}
bG:
	rP = *(*int32)(unsafe.Add(a, _consts[8]))
	rQ = 1
	*(*uint8)(unsafe.Add(a, uint32(rP+int32(uint32(c)>>9)))) = uint8(rQ)
az:
	rR = 0
	dV = Fn1738(m, rR, 6)
	a = m.M
	rS = *(*int32)(unsafe.Add(a, _consts[5]))
	dW = dV + rS
	*(*int32)(unsafe.Add(a, uint32(dW)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(dW))) = e + 180
	rT = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+1040)) = uint8(rT)
	*(*float64)(unsafe.Add(a, uint32(d)+1032)) = base.F64_convert_i32_u(dV)
	rU = 0
	dX = *(*int32)(unsafe.Add(a, _consts[7]))
	if dX == rU {
		goto aA
	}
	if uint32(c) < uint32(dX) {
		goto bH
	}
	rV = *(*int32)(unsafe.Add(a, _consts[9]))
	dY = int32(uint32(c) >> 5)
	dZ = rV + dY&134217472 + dY&224
	EI = *(*int64)(unsafe.Add(a, uint32(dZ)))
	EJ = *(*int64)(unsafe.Add(a, uint32(dZ)+16))
	if EI&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(EJ^-1) == 0 {
		goto aA
	}
bH:
	rW = *(*int32)(unsafe.Add(a, _consts[8]))
	rX = 1
	*(*uint8)(unsafe.Add(a, uint32(rW+int32(uint32(c)>>9)))) = uint8(rX)
aA:
	d0 = 0
	d1 = Fn1738(m, d0, 6)
	a = m.M
	rY = *(*int32)(unsafe.Add(a, _consts[5]))
	d2 = d1 + rY
	*(*int32)(unsafe.Add(a, uint32(d2)+4)) = d0
	*(*int32)(unsafe.Add(a, uint32(d2))) = e + 188
	rZ = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+1120)) = uint8(rZ)
	*(*float64)(unsafe.Add(a, uint32(d)+1112)) = base.F64_convert_i32_u(d1)
	r0 = 0
	d3 = *(*int32)(unsafe.Add(a, _consts[7]))
	if d3 == r0 {
		goto aB
	}
	if uint32(c) < uint32(d3) {
		goto bI
	}
	r1 = *(*int32)(unsafe.Add(a, _consts[9]))
	d4 = int32(uint32(c) >> 5)
	d5 = r1 + d4&134217472 + d4&224
	EK = *(*int64)(unsafe.Add(a, uint32(d5)))
	EL = *(*int64)(unsafe.Add(a, uint32(d5)+16))
	if EK&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(EL^-1) == 0 {
		goto aB
	}
bI:
	r2 = *(*int32)(unsafe.Add(a, _consts[8]))
	r3 = 1
	*(*uint8)(unsafe.Add(a, uint32(r2+int32(uint32(c)>>9)))) = uint8(r3)
aB:
	d6 = 0
	d7 = Fn1738(m, d6, 6)
	a = m.M
	r4 = *(*int32)(unsafe.Add(a, _consts[5]))
	d8 = d7 + r4
	*(*int32)(unsafe.Add(a, uint32(d8)+4)) = d6
	*(*int32)(unsafe.Add(a, uint32(d8))) = e + 202
	r5 = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+1360)) = uint8(r5)
	*(*float64)(unsafe.Add(a, uint32(d)+1352)) = base.F64_convert_i32_u(d7)
	r6 = 0
	d9 = *(*int32)(unsafe.Add(a, _consts[7]))
	if d9 == r6 {
		goto aC
	}
	if uint32(c) < uint32(d9) {
		goto bJ
	}
	r7 = *(*int32)(unsafe.Add(a, _consts[9]))
	ea = int32(uint32(c) >> 5)
	eb = r7 + ea&134217472 + ea&224
	EM = *(*int64)(unsafe.Add(a, uint32(eb)))
	EN = *(*int64)(unsafe.Add(a, uint32(eb)+16))
	if EM&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(EN^-1) == 0 {
		goto aC
	}
bJ:
	r8 = *(*int32)(unsafe.Add(a, _consts[8]))
	r9 = 1
	*(*uint8)(unsafe.Add(a, uint32(r8+int32(uint32(c)>>9)))) = uint8(r9)
aC:
	sa = 0
	ec = Fn1738(m, sa, 6)
	a = m.M
	sb = *(*int32)(unsafe.Add(a, _consts[5]))
	ed = ec + sb
	*(*int32)(unsafe.Add(a, uint32(ed)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(ed))) = e + 205
	sc = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+1376)) = uint8(sc)
	*(*float64)(unsafe.Add(a, uint32(d)+1368)) = base.F64_convert_i32_u(ec)
	sd = 0
	ee = *(*int32)(unsafe.Add(a, _consts[7]))
	if ee == sd {
		goto aD
	}
	if uint32(c) < uint32(ee) {
		goto bK
	}
	se = *(*int32)(unsafe.Add(a, _consts[9]))
	ef = int32(uint32(c) >> 5)
	eg = se + ef&134217472 + ef&224
	EO = *(*int64)(unsafe.Add(a, uint32(eg)))
	EP = *(*int64)(unsafe.Add(a, uint32(eg)+16))
	if EO&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(EP^-1) == 0 {
		goto aD
	}
bK:
	sf = *(*int32)(unsafe.Add(a, _consts[8]))
	sg = 1
	*(*uint8)(unsafe.Add(a, uint32(sf+int32(uint32(c)>>9)))) = uint8(sg)
aD:
	sh = 0
	eh = Fn1738(m, sh, 6)
	a = m.M
	si = *(*int32)(unsafe.Add(a, _consts[5]))
	ei = eh + si
	*(*int32)(unsafe.Add(a, uint32(ei)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(ei))) = e + 203
	sj = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+1456)) = uint8(sj)
	*(*float64)(unsafe.Add(a, uint32(d)+1448)) = base.F64_convert_i32_u(eh)
	sk = 0
	ej = *(*int32)(unsafe.Add(a, _consts[7]))
	if ej == sk {
		goto aE
	}
	if uint32(c) < uint32(ej) {
		goto bL
	}
	sl = *(*int32)(unsafe.Add(a, _consts[9]))
	ek = int32(uint32(c) >> 5)
	el = sl + ek&134217472 + ek&224
	EQ = *(*int64)(unsafe.Add(a, uint32(el)))
	ER = *(*int64)(unsafe.Add(a, uint32(el)+16))
	if EQ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(ER^-1) == 0 {
		goto aE
	}
bL:
	sm = *(*int32)(unsafe.Add(a, _consts[8]))
	sn = 1
	*(*uint8)(unsafe.Add(a, uint32(sm+int32(uint32(c)>>9)))) = uint8(sn)
aE:
	so = 0
	em = Fn1738(m, so, 6)
	a = m.M
	sp = *(*int32)(unsafe.Add(a, _consts[5]))
	en = em + sp
	*(*int32)(unsafe.Add(a, uint32(en)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(en))) = e + 204
	sq = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+1472)) = uint8(sq)
	*(*float64)(unsafe.Add(a, uint32(d)+1464)) = base.F64_convert_i32_u(em)
	sr = 0
	eo = *(*int32)(unsafe.Add(a, _consts[7]))
	if eo == sr {
		goto aF
	}
	if uint32(c) < uint32(eo) {
		goto bM
	}
	ss = *(*int32)(unsafe.Add(a, _consts[9]))
	ep = int32(uint32(c) >> 5)
	eq = ss + ep&134217472 + ep&224
	ES = *(*int64)(unsafe.Add(a, uint32(eq)))
	ET = *(*int64)(unsafe.Add(a, uint32(eq)+16))
	if ES&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(ET^-1) == 0 {
		goto aF
	}
bM:
	st = *(*int32)(unsafe.Add(a, _consts[8]))
	su = 1
	*(*uint8)(unsafe.Add(a, uint32(st+int32(uint32(c)>>9)))) = uint8(su)
aF:
	sv = 0
	er = Fn1738(m, sv, 6)
	a = m.M
	sw = *(*int32)(unsafe.Add(a, _consts[5]))
	es = er + sw
	*(*int32)(unsafe.Add(a, uint32(es)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(es))) = e + 206
	sx = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+1600)) = uint8(sx)
	*(*float64)(unsafe.Add(a, uint32(d)+1592)) = base.F64_convert_i32_u(er)
	sy = 0
	et = *(*int32)(unsafe.Add(a, _consts[7]))
	if et == sy {
		goto aG
	}
	if uint32(c) < uint32(et) {
		goto bN
	}
	sz = *(*int32)(unsafe.Add(a, _consts[9]))
	eu = int32(uint32(c) >> 5)
	ev = sz + eu&134217472 + eu&224
	EU = *(*int64)(unsafe.Add(a, uint32(ev)))
	EV = *(*int64)(unsafe.Add(a, uint32(ev)+16))
	if EU&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(EV^-1) == 0 {
		goto aG
	}
bN:
	sA = *(*int32)(unsafe.Add(a, _consts[8]))
	sB = 1
	*(*uint8)(unsafe.Add(a, uint32(sA+int32(uint32(c)>>9)))) = uint8(sB)
aG:
	sC = 0
	ew = Fn1738(m, sC, 6)
	a = m.M
	sD = *(*int32)(unsafe.Add(a, _consts[5]))
	ex = ew + sD
	*(*int32)(unsafe.Add(a, uint32(ex)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(ex))) = e + 207
	sE = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+1488)) = uint8(sE)
	*(*float64)(unsafe.Add(a, uint32(d)+1480)) = base.F64_convert_i32_u(ew)
	sF = 0
	ey = *(*int32)(unsafe.Add(a, _consts[7]))
	if ey == sF {
		goto aH
	}
	if uint32(c) < uint32(ey) {
		goto bO
	}
	sG = *(*int32)(unsafe.Add(a, _consts[9]))
	ez = int32(uint32(c) >> 5)
	eA = sG + ez&134217472 + ez&224
	EW = *(*int64)(unsafe.Add(a, uint32(eA)))
	EX = *(*int64)(unsafe.Add(a, uint32(eA)+16))
	if EW&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(EX^-1) == 0 {
		goto aH
	}
bO:
	sH = *(*int32)(unsafe.Add(a, _consts[8]))
	sI = 1
	*(*uint8)(unsafe.Add(a, uint32(sH+int32(uint32(c)>>9)))) = uint8(sI)
aH:
	sJ = 0
	eB = Fn1738(m, sJ, 6)
	a = m.M
	sK = *(*int32)(unsafe.Add(a, _consts[5]))
	eC = eB + sK
	*(*int32)(unsafe.Add(a, uint32(eC)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(eC))) = e + 208
	sL = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+1536)) = uint8(sL)
	*(*float64)(unsafe.Add(a, uint32(d)+1528)) = base.F64_convert_i32_u(eB)
	sM = 0
	eD = *(*int32)(unsafe.Add(a, _consts[7]))
	if eD == sM {
		goto aI
	}
	if uint32(c) < uint32(eD) {
		goto bP
	}
	sN = *(*int32)(unsafe.Add(a, _consts[9]))
	eE = int32(uint32(c) >> 5)
	eF = sN + eE&134217472 + eE&224
	EY = *(*int64)(unsafe.Add(a, uint32(eF)))
	EZ = *(*int64)(unsafe.Add(a, uint32(eF)+16))
	if EY&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(EZ^-1) == 0 {
		goto aI
	}
bP:
	sO = *(*int32)(unsafe.Add(a, _consts[8]))
	sP = 1
	*(*uint8)(unsafe.Add(a, uint32(sO+int32(uint32(c)>>9)))) = uint8(sP)
aI:
	sQ = 0
	eG = Fn1738(m, sQ, 6)
	a = m.M
	sR = *(*int32)(unsafe.Add(a, _consts[5]))
	eH = eG + sR
	*(*int32)(unsafe.Add(a, uint32(eH)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(eH))) = e + 214
	sS = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+1584)) = uint8(sS)
	*(*float64)(unsafe.Add(a, uint32(d)+1576)) = base.F64_convert_i32_u(eG)
	sT = 0
	eI = *(*int32)(unsafe.Add(a, _consts[7]))
	if eI == sT {
		goto aJ
	}
	if uint32(c) < uint32(eI) {
		goto bQ
	}
	sU = *(*int32)(unsafe.Add(a, _consts[9]))
	eJ = int32(uint32(c) >> 5)
	eK = sU + eJ&134217472 + eJ&224
	E0 = *(*int64)(unsafe.Add(a, uint32(eK)))
	E1 = *(*int64)(unsafe.Add(a, uint32(eK)+16))
	if E0&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(E1^-1) == 0 {
		goto aJ
	}
bQ:
	sV = *(*int32)(unsafe.Add(a, _consts[8]))
	sW = 1
	*(*uint8)(unsafe.Add(a, uint32(sV+int32(uint32(c)>>9)))) = uint8(sW)
aJ:
	sX = 0
	eL = Fn1738(m, sX, 6)
	a = m.M
	sY = *(*int32)(unsafe.Add(a, _consts[5]))
	eM = eL + sY
	*(*int32)(unsafe.Add(a, uint32(eM)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(eM))) = e + 240
	sZ = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+1664)) = uint8(sZ)
	*(*float64)(unsafe.Add(a, uint32(d)+1656)) = base.F64_convert_i32_u(eL)
	s0 = 0
	eN = *(*int32)(unsafe.Add(a, _consts[7]))
	if eN == s0 {
		goto aK
	}
	if uint32(c) < uint32(eN) {
		goto bR
	}
	s1 = *(*int32)(unsafe.Add(a, _consts[9]))
	eO = int32(uint32(c) >> 5)
	eP = s1 + eO&134217472 + eO&224
	E2 = *(*int64)(unsafe.Add(a, uint32(eP)))
	E3 = *(*int64)(unsafe.Add(a, uint32(eP)+16))
	if E2&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(E3^-1) == 0 {
		goto aK
	}
bR:
	s2 = *(*int32)(unsafe.Add(a, _consts[8]))
	s3 = 1
	*(*uint8)(unsafe.Add(a, uint32(s2+int32(uint32(c)>>9)))) = uint8(s3)
aK:
	s4 = 0
	eQ = Fn1738(m, s4, 6)
	a = m.M
	s5 = *(*int32)(unsafe.Add(a, _consts[5]))
	eR = eQ + s5
	*(*int32)(unsafe.Add(a, uint32(eR)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(eR))) = e + 242
	s6 = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+1696)) = uint8(s6)
	*(*float64)(unsafe.Add(a, uint32(d)+1688)) = base.F64_convert_i32_u(eQ)
	s7 = 0
	eS = *(*int32)(unsafe.Add(a, _consts[7]))
	if eS == s7 {
		goto aL
	}
	if uint32(c) < uint32(eS) {
		goto bS
	}
	s8 = *(*int32)(unsafe.Add(a, _consts[9]))
	eT = int32(uint32(c) >> 5)
	eU = s8 + eT&134217472 + eT&224
	E4 = *(*int64)(unsafe.Add(a, uint32(eU)))
	E5 = *(*int64)(unsafe.Add(a, uint32(eU)+16))
	if E4&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(E5^-1) == 0 {
		goto aL
	}
bS:
	s9 = *(*int32)(unsafe.Add(a, _consts[8]))
	ta = 1
	*(*uint8)(unsafe.Add(a, uint32(s9+int32(uint32(c)>>9)))) = uint8(ta)
aL:
	tb = 0
	eV = Fn1738(m, tb, 6)
	a = m.M
	tc = *(*int32)(unsafe.Add(a, _consts[5]))
	eW = eV + tc
	*(*int32)(unsafe.Add(a, uint32(eW)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(eW))) = e + 243
	td = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+1712)) = uint8(td)
	*(*float64)(unsafe.Add(a, uint32(d)+1704)) = base.F64_convert_i32_u(eV)
	te = 0
	eX = *(*int32)(unsafe.Add(a, _consts[7]))
	if eX == te {
		goto aM
	}
	if uint32(c) < uint32(eX) {
		goto bT
	}
	tf = *(*int32)(unsafe.Add(a, _consts[9]))
	eY = int32(uint32(c) >> 5)
	eZ = tf + eY&134217472 + eY&224
	E6 = *(*int64)(unsafe.Add(a, uint32(eZ)))
	E7 = *(*int64)(unsafe.Add(a, uint32(eZ)+16))
	if E6&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(E7^-1) == 0 {
		goto aM
	}
bT:
	tg = *(*int32)(unsafe.Add(a, _consts[8]))
	th = 1
	*(*uint8)(unsafe.Add(a, uint32(tg+int32(uint32(c)>>9)))) = uint8(th)
aM:
	ti = 0
	e0 = Fn1738(m, ti, 6)
	a = m.M
	tj = *(*int32)(unsafe.Add(a, _consts[5]))
	e1 = e0 + tj
	*(*int32)(unsafe.Add(a, uint32(e1)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(e1))) = e + 289
	tk = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+1776)) = uint8(tk)
	*(*float64)(unsafe.Add(a, uint32(d)+1768)) = base.F64_convert_i32_u(e0)
	tl = 0
	e2 = *(*int32)(unsafe.Add(a, _consts[7]))
	if e2 == tl {
		goto aN
	}
	if uint32(c) < uint32(e2) {
		goto bU
	}
	tm = *(*int32)(unsafe.Add(a, _consts[9]))
	e3 = int32(uint32(c) >> 5)
	e4 = tm + e3&134217472 + e3&224
	E8 = *(*int64)(unsafe.Add(a, uint32(e4)))
	E9 = *(*int64)(unsafe.Add(a, uint32(e4)+16))
	if E8&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(E9^-1) == 0 {
		goto aN
	}
bU:
	tn = *(*int32)(unsafe.Add(a, _consts[8]))
	to = 1
	*(*uint8)(unsafe.Add(a, uint32(tn+int32(uint32(c)>>9)))) = uint8(to)
aN:
	tp = 0
	e5 = Fn1738(m, tp, 6)
	a = m.M
	tq = *(*int32)(unsafe.Add(a, _consts[5]))
	e6 = e5 + tq
	*(*int32)(unsafe.Add(a, uint32(e6)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(e6))) = e + 282
	tr = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+1744)) = uint8(tr)
	*(*float64)(unsafe.Add(a, uint32(d)+1736)) = base.F64_convert_i32_u(e5)
	ts = 0
	e7 = *(*int32)(unsafe.Add(a, _consts[7]))
	if e7 == ts {
		goto aO
	}
	if uint32(c) < uint32(e7) {
		goto bV
	}
	tt = *(*int32)(unsafe.Add(a, _consts[9]))
	e8 = int32(uint32(c) >> 5)
	e9 = tt + e8&134217472 + e8&224
	Fa = *(*int64)(unsafe.Add(a, uint32(e9)))
	Fb = *(*int64)(unsafe.Add(a, uint32(e9)+16))
	if Fa&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(Fb^-1) == 0 {
		goto aO
	}
bV:
	tu = *(*int32)(unsafe.Add(a, _consts[8]))
	tv = 1
	*(*uint8)(unsafe.Add(a, uint32(tu+int32(uint32(c)>>9)))) = uint8(tv)
aO:
	tw = 0
	fa = Fn1738(m, tw, 6)
	a = m.M
	tx = *(*int32)(unsafe.Add(a, _consts[5]))
	fb = fa + tx
	*(*int32)(unsafe.Add(a, uint32(fb)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(fb))) = e + 288
	ty = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+1856)) = uint8(ty)
	*(*float64)(unsafe.Add(a, uint32(d)+1848)) = base.F64_convert_i32_u(fa)
	tz = 0
	fc = *(*int32)(unsafe.Add(a, _consts[7]))
	if fc == tz {
		goto aP
	}
	if uint32(c) < uint32(fc) {
		goto bW
	}
	tA = *(*int32)(unsafe.Add(a, _consts[9]))
	fd = int32(uint32(c) >> 5)
	fe = tA + fd&134217472 + fd&224
	Fc = *(*int64)(unsafe.Add(a, uint32(fe)))
	Fd = *(*int64)(unsafe.Add(a, uint32(fe)+16))
	if Fc&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(Fd^-1) == 0 {
		goto aP
	}
bW:
	tB = *(*int32)(unsafe.Add(a, _consts[8]))
	tC = 1
	*(*uint8)(unsafe.Add(a, uint32(tB+int32(uint32(c)>>9)))) = uint8(tC)
aP:
	tD = 0
	ff = Fn1738(m, tD, 6)
	a = m.M
	tE = *(*int32)(unsafe.Add(a, _consts[5]))
	fg = ff + tE
	*(*int32)(unsafe.Add(a, uint32(fg)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(fg))) = e + 279
	tF = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+1904)) = uint8(tF)
	*(*float64)(unsafe.Add(a, uint32(d)+1896)) = base.F64_convert_i32_u(ff)
	tG = 0
	fh = *(*int32)(unsafe.Add(a, _consts[7]))
	if fh == tG {
		goto aQ
	}
	if uint32(c) < uint32(fh) {
		goto bX
	}
	tH = *(*int32)(unsafe.Add(a, _consts[9]))
	fi = int32(uint32(c) >> 5)
	fj = tH + fi&134217472 + fi&224
	Fe = *(*int64)(unsafe.Add(a, uint32(fj)))
	Ff = *(*int64)(unsafe.Add(a, uint32(fj)+16))
	if Fe&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(Ff^-1) == 0 {
		goto aQ
	}
bX:
	tI = *(*int32)(unsafe.Add(a, _consts[8]))
	tJ = 1
	*(*uint8)(unsafe.Add(a, uint32(tI+int32(uint32(c)>>9)))) = uint8(tJ)
aQ:
	tK = 0
	fk = Fn1738(m, tK, 6)
	a = m.M
	tL = *(*int32)(unsafe.Add(a, _consts[5]))
	fl = fk + tL
	*(*int32)(unsafe.Add(a, uint32(fl)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(fl))) = e + 271
	tM = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+1920)) = uint8(tM)
	*(*float64)(unsafe.Add(a, uint32(d)+1912)) = base.F64_convert_i32_u(fk)
	tN = 0
	fm = *(*int32)(unsafe.Add(a, _consts[7]))
	if fm == tN {
		goto aR
	}
	if uint32(c) < uint32(fm) {
		goto bY
	}
	tO = *(*int32)(unsafe.Add(a, _consts[9]))
	fn = int32(uint32(c) >> 5)
	fo = tO + fn&134217472 + fn&224
	Fg = *(*int64)(unsafe.Add(a, uint32(fo)))
	Fh = *(*int64)(unsafe.Add(a, uint32(fo)+16))
	if Fg&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(Fh^-1) == 0 {
		goto aR
	}
bY:
	tP = *(*int32)(unsafe.Add(a, _consts[8]))
	tQ = 1
	*(*uint8)(unsafe.Add(a, uint32(tP+int32(uint32(c)>>9)))) = uint8(tQ)
aR:
	tR = 0
	fp = Fn1738(m, tR, 6)
	a = m.M
	tS = *(*int32)(unsafe.Add(a, _consts[5]))
	fq = fp + tS
	*(*int32)(unsafe.Add(a, uint32(fq)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(fq))) = e + 267
	tT = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+1872)) = uint8(tT)
	*(*float64)(unsafe.Add(a, uint32(d)+1864)) = base.F64_convert_i32_u(fp)
	tU = 0
	fr = *(*int32)(unsafe.Add(a, _consts[7]))
	if fr == tU {
		goto aS
	}
	if uint32(c) < uint32(fr) {
		goto bZ
	}
	tV = *(*int32)(unsafe.Add(a, _consts[9]))
	fs = int32(uint32(c) >> 5)
	ft = tV + fs&134217472 + fs&224
	Fi = *(*int64)(unsafe.Add(a, uint32(ft)))
	Fj = *(*int64)(unsafe.Add(a, uint32(ft)+16))
	if Fi&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(Fj^-1) == 0 {
		goto aS
	}
bZ:
	tW = *(*int32)(unsafe.Add(a, _consts[8]))
	tX = 1
	*(*uint8)(unsafe.Add(a, uint32(tW+int32(uint32(c)>>9)))) = uint8(tX)
aS:
	tY = 0
	fu = Fn1738(m, tY, 6)
	a = m.M
	tZ = *(*int32)(unsafe.Add(a, _consts[5]))
	fv = fu + tZ
	*(*int32)(unsafe.Add(a, uint32(fv)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(fv))) = e + 307
	t0 = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+1936)) = uint8(t0)
	*(*float64)(unsafe.Add(a, uint32(d)+1928)) = base.F64_convert_i32_u(fu)
	t1 = 0
	fw = *(*int32)(unsafe.Add(a, _consts[7]))
	if fw == t1 {
		goto aT
	}
	if uint32(c) < uint32(fw) {
		goto b0
	}
	t2 = *(*int32)(unsafe.Add(a, _consts[9]))
	fx = int32(uint32(c) >> 5)
	fy = t2 + fx&134217472 + fx&224
	Fk = *(*int64)(unsafe.Add(a, uint32(fy)))
	Fl = *(*int64)(unsafe.Add(a, uint32(fy)+16))
	if Fk&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(Fl^-1) == 0 {
		goto aT
	}
b0:
	t3 = *(*int32)(unsafe.Add(a, _consts[8]))
	t4 = 1
	*(*uint8)(unsafe.Add(a, uint32(t3+int32(uint32(c)>>9)))) = uint8(t4)
aT:
	t5 = 0
	fz = Fn1738(m, t5, 6)
	a = m.M
	t6 = *(*int32)(unsafe.Add(a, _consts[5]))
	fA = fz + t6
	*(*int32)(unsafe.Add(a, uint32(fA)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(fA))) = e + 278
	t7 = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+1968)) = uint8(t7)
	*(*float64)(unsafe.Add(a, uint32(d)+1960)) = base.F64_convert_i32_u(fz)
	t8 = 0
	fB = *(*int32)(unsafe.Add(a, _consts[7]))
	if fB == t8 {
		goto aU
	}
	if uint32(c) < uint32(fB) {
		goto b1
	}
	t9 = *(*int32)(unsafe.Add(a, _consts[9]))
	fC = int32(uint32(c) >> 5)
	fD = t9 + fC&134217472 + fC&224
	Fm = *(*int64)(unsafe.Add(a, uint32(fD)))
	Fn = *(*int64)(unsafe.Add(a, uint32(fD)+16))
	if Fm&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(Fn^-1) == 0 {
		goto aU
	}
b1:
	ua = *(*int32)(unsafe.Add(a, _consts[8]))
	ub = 1
	*(*uint8)(unsafe.Add(a, uint32(ua+int32(uint32(c)>>9)))) = uint8(ub)
aU:
	uc = 0
	fE = Fn1738(m, uc, 6)
	a = m.M
	ud = *(*int32)(unsafe.Add(a, _consts[5]))
	fF = fE + ud
	*(*int32)(unsafe.Add(a, uint32(fF)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(fF))) = e + 280
	ue = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+1952)) = uint8(ue)
	*(*float64)(unsafe.Add(a, uint32(d)+1944)) = base.F64_convert_i32_u(fE)
	uf = 0
	fG = *(*int32)(unsafe.Add(a, _consts[7]))
	if fG == uf {
		goto aV
	}
	if uint32(c) < uint32(fG) {
		goto b2
	}
	ug = *(*int32)(unsafe.Add(a, _consts[9]))
	fH = int32(uint32(c) >> 5)
	fI = ug + fH&134217472 + fH&224
	Fo = *(*int64)(unsafe.Add(a, uint32(fI)))
	Fp = *(*int64)(unsafe.Add(a, uint32(fI)+16))
	if Fo&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(Fp^-1) == 0 {
		goto aV
	}
b2:
	uh = *(*int32)(unsafe.Add(a, _consts[8]))
	ui = 1
	*(*uint8)(unsafe.Add(a, uint32(uh+int32(uint32(c)>>9)))) = uint8(ui)
aV:
	uj = 0
	fJ = Fn1738(m, uj, 6)
	a = m.M
	uk = *(*int32)(unsafe.Add(a, _consts[5]))
	fK = fJ + uk
	*(*int32)(unsafe.Add(a, uint32(fK)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(fK))) = e + 295
	ul = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+2032)) = uint8(ul)
	*(*float64)(unsafe.Add(a, uint32(d)+2024)) = base.F64_convert_i32_u(fJ)
	um = 0
	fL = *(*int32)(unsafe.Add(a, _consts[7]))
	if fL == um {
		goto aW
	}
	if uint32(c) < uint32(fL) {
		goto b3
	}
	un = *(*int32)(unsafe.Add(a, _consts[9]))
	fM = int32(uint32(c) >> 5)
	fN = un + fM&134217472 + fM&224
	Fq = *(*int64)(unsafe.Add(a, uint32(fN)))
	Fr = *(*int64)(unsafe.Add(a, uint32(fN)+16))
	if Fq&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(Fr^-1) == 0 {
		goto aW
	}
b3:
	uo = *(*int32)(unsafe.Add(a, _consts[8]))
	up = 1
	*(*uint8)(unsafe.Add(a, uint32(uo+int32(uint32(c)>>9)))) = uint8(up)
aW:
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = 37
	fO = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = base.F64_convert_i32_u(fO)
	fP = h + fO
	mc = int64(*(*uint8)(unsafe.Add(a, uint32(fP)+144)))
	I8 = *(*float64)(unsafe.Add(a, uint32(fP)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = I8
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = mc
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = mc
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = aC
	Fs = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = Fs
	Fn1170(m, b+3088, b+1664, b+1648)
	a = m.M
	uq = m.ExcPending
	if uq != 0 {
		goto a
	}
	I9 = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	*(*float64)(unsafe.Add(a, uint32(d)+248)) = I9
	md = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*uint8)(unsafe.Add(a, uint32(d)+256)) = uint8(md)
	if uint32(base.I32_wrap_i64(md)) < 3 {
		goto c
	}
	ur = 0
	fQ = *(*int32)(unsafe.Add(a, _consts[7]))
	if fQ == ur {
		goto c
	}
	if uint32(c) < uint32(fQ) {
		goto b4
	}
	us = *(*int32)(unsafe.Add(a, _consts[9]))
	fR = int32(uint32(c) >> 5)
	fS = us + fR&134217472 + fR&224
	Ft = *(*int64)(unsafe.Add(a, uint32(fS)))
	Fu = *(*int64)(unsafe.Add(a, uint32(fS)+16))
	if Ft&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(Fu^-1) == 0 {
		goto c
	}
b4:
	ut = *(*int32)(unsafe.Add(a, _consts[8]))
	uu = 1
	*(*uint8)(unsafe.Add(a, uint32(ut+int32(uint32(c)>>9)))) = uint8(uu)
c:
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = 37
	fT = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = base.F64_convert_i32_u(fT)
	fU = h + fT
	me = int64(*(*uint8)(unsafe.Add(a, uint32(fU)+176)))
	Ja = *(*float64)(unsafe.Add(a, uint32(fU)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = Ja
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = me
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = me
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = aD
	Fv = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = Fv
	Fn1170(m, b+3040, b+1632, b+1616)
	a = m.M
	uv = m.ExcPending
	if uv != 0 {
		goto a
	}
	mf = 4679324125477470208
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = mf
	mg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = mg
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = mf
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = mg
	Fn552(m, b+5152, b+1600)
	a = m.M
	uw = m.ExcPending
	if uw != 0 {
		goto a
	}
	Jb = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	mh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*uint8)(unsafe.Add(a, uint32(d)+1760)) = uint8(mh)
	*(*float64)(unsafe.Add(a, uint32(d)+1752)) = Jb
	if uint32(base.I32_wrap_i64(mh)) < 3 {
		goto d
	}
	ux = 0
	fV = *(*int32)(unsafe.Add(a, _consts[7]))
	if fV == ux {
		goto d
	}
	if uint32(c) < uint32(fV) {
		goto b5
	}
	uy = *(*int32)(unsafe.Add(a, _consts[9]))
	fW = int32(uint32(c) >> 5)
	fX = uy + fW&134217472 + fW&224
	Fw = *(*int64)(unsafe.Add(a, uint32(fX)))
	Fx = *(*int64)(unsafe.Add(a, uint32(fX)+16))
	if Fw&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(Fx^-1) == 0 {
		goto d
	}
b5:
	uz = *(*int32)(unsafe.Add(a, _consts[8]))
	uA = 1
	*(*uint8)(unsafe.Add(a, uint32(uz+int32(uint32(c)>>9)))) = uint8(uA)
d:
	mi = 4679326324500725760
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = mi
	mj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = mj
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = mi
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = mj
	Fn552(m, b+5152, b+1584)
	a = m.M
	uB = m.ExcPending
	if uB != 0 {
		goto a
	}
	Jc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	mk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*uint8)(unsafe.Add(a, uint32(d)+864)) = uint8(mk)
	*(*float64)(unsafe.Add(a, uint32(d)+856)) = Jc
	if uint32(base.I32_wrap_i64(mk)) < 3 {
		goto e
	}
	uC = 0
	fY = *(*int32)(unsafe.Add(a, _consts[7]))
	if fY == uC {
		goto e
	}
	if uint32(c) < uint32(fY) {
		goto b6
	}
	uD = *(*int32)(unsafe.Add(a, _consts[9]))
	fZ = int32(uint32(c) >> 5)
	f0 = uD + fZ&134217472 + fZ&224
	Fy = *(*int64)(unsafe.Add(a, uint32(f0)))
	Fz = *(*int64)(unsafe.Add(a, uint32(f0)+16))
	if Fy&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(Fz^-1) == 0 {
		goto e
	}
b6:
	uE = *(*int32)(unsafe.Add(a, _consts[8]))
	uF = 1
	*(*uint8)(unsafe.Add(a, uint32(uE+int32(uint32(c)>>9)))) = uint8(uF)
e:
	ml = 4679327424012353536
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = ml
	mm = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = mm
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = ml
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = mm
	Fn552(m, b+5152, b+1568)
	a = m.M
	uG = m.ExcPending
	if uG != 0 {
		goto a
	}
	Jd = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	mn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*uint8)(unsafe.Add(a, uint32(d)+752)) = uint8(mn)
	*(*float64)(unsafe.Add(a, uint32(d)+744)) = Jd
	if uint32(base.I32_wrap_i64(mn)) < 3 {
		goto f
	}
	uH = 0
	f1 = *(*int32)(unsafe.Add(a, _consts[7]))
	if f1 == uH {
		goto f
	}
	if uint32(c) < uint32(f1) {
		goto b7
	}
	uI = *(*int32)(unsafe.Add(a, _consts[9]))
	f2 = int32(uint32(c) >> 5)
	f3 = uI + f2&134217472 + f2&224
	FA = *(*int64)(unsafe.Add(a, uint32(f3)))
	FB = *(*int64)(unsafe.Add(a, uint32(f3)+16))
	if FA&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(FB^-1) == 0 {
		goto f
	}
b7:
	uJ = *(*int32)(unsafe.Add(a, _consts[8]))
	uK = 1
	*(*uint8)(unsafe.Add(a, uint32(uJ+int32(uint32(c)>>9)))) = uint8(uK)
f:
	mo = 4679329073279795200
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = mo
	mp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = mp
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = mo
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = mp
	Fn552(m, b+5152, b+1552)
	a = m.M
	uL = m.ExcPending
	if uL != 0 {
		goto a
	}
	Je = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	mq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*uint8)(unsafe.Add(a, uint32(d)+784)) = uint8(mq)
	*(*float64)(unsafe.Add(a, uint32(d)+776)) = Je
	if uint32(base.I32_wrap_i64(mq)) < 3 {
		goto g
	}
	uM = 0
	f4 = *(*int32)(unsafe.Add(a, _consts[7]))
	if f4 == uM {
		goto g
	}
	if uint32(c) < uint32(f4) {
		goto b8
	}
	uN = *(*int32)(unsafe.Add(a, _consts[9]))
	f5 = int32(uint32(c) >> 5)
	f6 = uN + f5&134217472 + f5&224
	FC = *(*int64)(unsafe.Add(a, uint32(f6)))
	FD = *(*int64)(unsafe.Add(a, uint32(f6)+16))
	if FC&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(FD^-1) == 0 {
		goto g
	}
b8:
	uO = *(*int32)(unsafe.Add(a, _consts[8]))
	uP = 1
	*(*uint8)(unsafe.Add(a, uint32(uO+int32(uint32(c)>>9)))) = uint8(uP)
g:
	mr = 4679330722547236864
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = mr
	ms = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = ms
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = mr
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ms
	Fn552(m, b+5152, b+1536)
	a = m.M
	uQ = m.ExcPending
	if uQ != 0 {
		goto a
	}
	Jf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	mt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*uint8)(unsafe.Add(a, uint32(d)+768)) = uint8(mt)
	*(*float64)(unsafe.Add(a, uint32(d)+760)) = Jf
	if uint32(base.I32_wrap_i64(mt)) < 3 {
		goto h
	}
	uR = 0
	f7 = *(*int32)(unsafe.Add(a, _consts[7]))
	if f7 == uR {
		goto h
	}
	if uint32(c) < uint32(f7) {
		goto b9
	}
	uS = *(*int32)(unsafe.Add(a, _consts[9]))
	f8 = int32(uint32(c) >> 5)
	f9 = uS + f8&134217472 + f8&224
	FE = *(*int64)(unsafe.Add(a, uint32(f9)))
	FF = *(*int64)(unsafe.Add(a, uint32(f9)+16))
	if FE&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(FF^-1) == 0 {
		goto h
	}
b9:
	uT = *(*int32)(unsafe.Add(a, _consts[8]))
	uU = 1
	*(*uint8)(unsafe.Add(a, uint32(uT+int32(uint32(c)>>9)))) = uint8(uU)
h:
	mu = 4679332371814678528
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = mu
	mv = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = mv
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = mu
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = mv
	Fn552(m, b+5152, b+1520)
	a = m.M
	uV = m.ExcPending
	if uV != 0 {
		goto a
	}
	Jg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	mw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*uint8)(unsafe.Add(a, uint32(d)+896)) = uint8(mw)
	*(*float64)(unsafe.Add(a, uint32(d)+888)) = Jg
	if uint32(base.I32_wrap_i64(mw)) < 3 {
		goto i
	}
	uW = 0
	ga = *(*int32)(unsafe.Add(a, _consts[7]))
	if ga == uW {
		goto i
	}
	if uint32(c) < uint32(ga) {
		goto ca
	}
	uX = *(*int32)(unsafe.Add(a, _consts[9]))
	gb = int32(uint32(c) >> 5)
	gc = uX + gb&134217472 + gb&224
	FG = *(*int64)(unsafe.Add(a, uint32(gc)))
	FH = *(*int64)(unsafe.Add(a, uint32(gc)+16))
	if FG&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(FH^-1) == 0 {
		goto i
	}
ca:
	uY = *(*int32)(unsafe.Add(a, _consts[8]))
	uZ = 1
	*(*uint8)(unsafe.Add(a, uint32(uY+int32(uint32(c)>>9)))) = uint8(uZ)
i:
	mx = 4679334021082120192
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = mx
	my = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = my
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = mx
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = my
	Fn552(m, b+5152, b+1504)
	a = m.M
	u0 = m.ExcPending
	if u0 != 0 {
		goto a
	}
	Jh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	mz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*uint8)(unsafe.Add(a, uint32(d)+880)) = uint8(mz)
	*(*float64)(unsafe.Add(a, uint32(d)+872)) = Jh
	if uint32(base.I32_wrap_i64(mz)) < 3 {
		goto j
	}
	u1 = 0
	gd = *(*int32)(unsafe.Add(a, _consts[7]))
	if gd == u1 {
		goto j
	}
	if uint32(c) < uint32(gd) {
		goto cb
	}
	u2 = *(*int32)(unsafe.Add(a, _consts[9]))
	ge = int32(uint32(c) >> 5)
	gf = u2 + ge&134217472 + ge&224
	FI = *(*int64)(unsafe.Add(a, uint32(gf)))
	FJ = *(*int64)(unsafe.Add(a, uint32(gf)+16))
	if FI&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(FJ^-1) == 0 {
		goto j
	}
cb:
	u3 = *(*int32)(unsafe.Add(a, _consts[8]))
	u4 = 1
	*(*uint8)(unsafe.Add(a, uint32(u3+int32(uint32(c)>>9)))) = uint8(u4)
j:
	mA = 4679335670349561856
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = mA
	mB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = mB
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = mA
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = mB
	Fn552(m, b+5152, b+1488)
	a = m.M
	u5 = m.ExcPending
	if u5 != 0 {
		goto a
	}
	Ji = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	mC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*uint8)(unsafe.Add(a, uint32(d)+912)) = uint8(mC)
	*(*float64)(unsafe.Add(a, uint32(d)+904)) = Ji
	if uint32(base.I32_wrap_i64(mC)) < 3 {
		goto k
	}
	u6 = 0
	gg = *(*int32)(unsafe.Add(a, _consts[7]))
	if gg == u6 {
		goto k
	}
	if uint32(c) < uint32(gg) {
		goto cc
	}
	u7 = *(*int32)(unsafe.Add(a, _consts[9]))
	gh = int32(uint32(c) >> 5)
	gi = u7 + gh&134217472 + gh&224
	FK = *(*int64)(unsafe.Add(a, uint32(gi)))
	FL = *(*int64)(unsafe.Add(a, uint32(gi)+16))
	if FK&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(FL^-1) == 0 {
		goto k
	}
cc:
	u8 = *(*int32)(unsafe.Add(a, _consts[8]))
	u9 = 1
	*(*uint8)(unsafe.Add(a, uint32(u8+int32(uint32(c)>>9)))) = uint8(u9)
k:
	mD = 4679337319617003520
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = mD
	mE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = mE
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = mD
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = mE
	Fn552(m, b+5152, b+1472)
	a = m.M
	va = m.ExcPending
	if va != 0 {
		goto a
	}
	Jj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	mF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*uint8)(unsafe.Add(a, uint32(d)+800)) = uint8(mF)
	*(*float64)(unsafe.Add(a, uint32(d)+792)) = Jj
	if uint32(base.I32_wrap_i64(mF)) < 3 {
		goto l
	}
	vb = 0
	gj = *(*int32)(unsafe.Add(a, _consts[7]))
	if gj == vb {
		goto l
	}
	if uint32(c) < uint32(gj) {
		goto cd
	}
	vc = *(*int32)(unsafe.Add(a, _consts[9]))
	gk = int32(uint32(c) >> 5)
	gl = vc + gk&134217472 + gk&224
	FM = *(*int64)(unsafe.Add(a, uint32(gl)))
	FN = *(*int64)(unsafe.Add(a, uint32(gl)+16))
	if FM&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(FN^-1) == 0 {
		goto l
	}
cd:
	vd = *(*int32)(unsafe.Add(a, _consts[8]))
	ve = 1
	*(*uint8)(unsafe.Add(a, uint32(vd+int32(uint32(c)>>9)))) = uint8(ve)
l:
	mG = 4679691362361147392
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = mG
	mH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = mH
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = mG
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = mH
	Fn552(m, b+5152, b+1456)
	a = m.M
	vf = m.ExcPending
	if vf != 0 {
		goto a
	}
	Jk = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	mI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*uint8)(unsafe.Add(a, uint32(d)+816)) = uint8(mI)
	*(*float64)(unsafe.Add(a, uint32(d)+808)) = Jk
	if uint32(base.I32_wrap_i64(mI)) < 3 {
		goto m
	}
	vg = 0
	gm = *(*int32)(unsafe.Add(a, _consts[7]))
	if gm == vg {
		goto m
	}
	if uint32(c) < uint32(gm) {
		goto ce
	}
	vh = *(*int32)(unsafe.Add(a, _consts[9]))
	gn = int32(uint32(c) >> 5)
	gp = vh + gn&134217472 + gn&224
	FO = *(*int64)(unsafe.Add(a, uint32(gp)))
	FP = *(*int64)(unsafe.Add(a, uint32(gp)+16))
	if FO&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(FP^-1) == 0 {
		goto m
	}
ce:
	vi = *(*int32)(unsafe.Add(a, _consts[8]))
	vj = 1
	*(*uint8)(unsafe.Add(a, uint32(vi+int32(uint32(c)>>9)))) = uint8(vj)
m:
	mJ = 4679338968884445184
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = mJ
	mK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = mK
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = mJ
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = mK
	Fn552(m, b+5152, b+1440)
	a = m.M
	vk = m.ExcPending
	if vk != 0 {
		goto a
	}
	Jl = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	mL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*uint8)(unsafe.Add(a, uint32(d)+944)) = uint8(mL)
	*(*float64)(unsafe.Add(a, uint32(d)+936)) = Jl
	if uint32(base.I32_wrap_i64(mL)) < 3 {
		goto n
	}
	vl = 0
	gq = *(*int32)(unsafe.Add(a, _consts[7]))
	if gq == vl {
		goto n
	}
	if uint32(c) < uint32(gq) {
		goto cf
	}
	vm = *(*int32)(unsafe.Add(a, _consts[9]))
	gr = int32(uint32(c) >> 5)
	gs = vm + gr&134217472 + gr&224
	FQ = *(*int64)(unsafe.Add(a, uint32(gs)))
	FR = *(*int64)(unsafe.Add(a, uint32(gs)+16))
	if FQ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(FR^-1) == 0 {
		goto n
	}
cf:
	vn = *(*int32)(unsafe.Add(a, _consts[8]))
	vo = 1
	*(*uint8)(unsafe.Add(a, uint32(vn+int32(uint32(c)>>9)))) = uint8(vo)
n:
	mM = 4679340068396072960
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = mM
	mN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = mN
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = mM
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = mN
	Fn552(m, b+5152, b+1424)
	a = m.M
	vp = m.ExcPending
	if vp != 0 {
		goto a
	}
	Jm = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	mO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*uint8)(unsafe.Add(a, uint32(d)+960)) = uint8(mO)
	*(*float64)(unsafe.Add(a, uint32(d)+952)) = Jm
	if uint32(base.I32_wrap_i64(mO)) < 3 {
		goto o
	}
	vq = 0
	gt = *(*int32)(unsafe.Add(a, _consts[7]))
	if gt == vq {
		goto o
	}
	if uint32(c) < uint32(gt) {
		goto cg
	}
	vr = *(*int32)(unsafe.Add(a, _consts[9]))
	gu = int32(uint32(c) >> 5)
	gv = vr + gu&134217472 + gu&224
	FS = *(*int64)(unsafe.Add(a, uint32(gv)))
	FT = *(*int64)(unsafe.Add(a, uint32(gv)+16))
	if FS&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(FT^-1) == 0 {
		goto o
	}
cg:
	vs = *(*int32)(unsafe.Add(a, _consts[8]))
	vt = 1
	*(*uint8)(unsafe.Add(a, uint32(vs+int32(uint32(c)>>9)))) = uint8(vt)
o:
	mP = 4679693011628589056
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = mP
	mQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = mQ
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = mP
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = mQ
	Fn552(m, b+5152, b+1408)
	a = m.M
	vu = m.ExcPending
	if vu != 0 {
		goto a
	}
	Jn = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	mR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*uint8)(unsafe.Add(a, uint32(d)+1840)) = uint8(mR)
	*(*float64)(unsafe.Add(a, uint32(d)+1832)) = Jn
	if uint32(base.I32_wrap_i64(mR)) < 3 {
		goto p
	}
	vv = 0
	gw = *(*int32)(unsafe.Add(a, _consts[7]))
	if gw == vv {
		goto p
	}
	if uint32(c) < uint32(gw) {
		goto ch
	}
	vw = *(*int32)(unsafe.Add(a, _consts[9]))
	gx = int32(uint32(c) >> 5)
	gy = vw + gx&134217472 + gx&224
	FU = *(*int64)(unsafe.Add(a, uint32(gy)))
	FV = *(*int64)(unsafe.Add(a, uint32(gy)+16))
	if FU&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(FV^-1) == 0 {
		goto p
	}
ch:
	vx = *(*int32)(unsafe.Add(a, _consts[8]))
	vy = 1
	*(*uint8)(unsafe.Add(a, uint32(vx+int32(uint32(c)>>9)))) = uint8(vy)
p:
	mS = 4679341167907700736
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = mS
	mT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = mT
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = mS
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = mT
	Fn552(m, b+5152, b+1392)
	a = m.M
	vz = m.ExcPending
	if vz != 0 {
		goto a
	}
	Jo = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	mU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*uint8)(unsafe.Add(a, uint32(d)+832)) = uint8(mU)
	*(*float64)(unsafe.Add(a, uint32(d)+824)) = Jo
	if uint32(base.I32_wrap_i64(mU)) < 3 {
		goto q
	}
	vA = 0
	gz = *(*int32)(unsafe.Add(a, _consts[7]))
	if gz == vA {
		goto q
	}
	if uint32(c) < uint32(gz) {
		goto ci
	}
	vB = *(*int32)(unsafe.Add(a, _consts[9]))
	gA = int32(uint32(c) >> 5)
	gB = vB + gA&134217472 + gA&224
	FW = *(*int64)(unsafe.Add(a, uint32(gB)))
	FX = *(*int64)(unsafe.Add(a, uint32(gB)+16))
	if FW&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(FX^-1) == 0 {
		goto q
	}
ci:
	vC = *(*int32)(unsafe.Add(a, _consts[8]))
	vD = 1
	*(*uint8)(unsafe.Add(a, uint32(vC+int32(uint32(c)>>9)))) = uint8(vD)
q:
	mV = 4679694111140216832
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = mV
	mW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = mW
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = mV
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = mW
	Fn552(m, b+5152, b+1376)
	a = m.M
	vE = m.ExcPending
	if vE != 0 {
		goto a
	}
	Jp = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	mX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*uint8)(unsafe.Add(a, uint32(d)+1824)) = uint8(mX)
	*(*float64)(unsafe.Add(a, uint32(d)+1816)) = Jp
	if uint32(base.I32_wrap_i64(mX)) < 3 {
		goto r
	}
	vF = 0
	gC = *(*int32)(unsafe.Add(a, _consts[7]))
	if gC == vF {
		goto r
	}
	if uint32(c) < uint32(gC) {
		goto cj
	}
	vG = *(*int32)(unsafe.Add(a, _consts[9]))
	gD = int32(uint32(c) >> 5)
	gE = vG + gD&134217472 + gD&224
	FY = *(*int64)(unsafe.Add(a, uint32(gE)))
	FZ = *(*int64)(unsafe.Add(a, uint32(gE)+16))
	if FY&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(FZ^-1) == 0 {
		goto r
	}
cj:
	vH = *(*int32)(unsafe.Add(a, _consts[8]))
	vI = 1
	*(*uint8)(unsafe.Add(a, uint32(vH+int32(uint32(c)>>9)))) = uint8(vI)
r:
	mY = 4679695760407658496
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = mY
	mZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = mZ
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = mY
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = mZ
	Fn552(m, b+5152, b+1360)
	a = m.M
	vJ = m.ExcPending
	if vJ != 0 {
		goto a
	}
	Jq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*uint8)(unsafe.Add(a, uint32(d)+1568)) = uint8(m0)
	*(*float64)(unsafe.Add(a, uint32(d)+1560)) = Jq
	if uint32(base.I32_wrap_i64(m0)) < 3 {
		goto s
	}
	vK = 0
	gF = *(*int32)(unsafe.Add(a, _consts[7]))
	if gF == vK {
		goto s
	}
	if uint32(c) < uint32(gF) {
		goto ck
	}
	vL = *(*int32)(unsafe.Add(a, _consts[9]))
	gG = int32(uint32(c) >> 5)
	gH = vL + gG&134217472 + gG&224
	F0 = *(*int64)(unsafe.Add(a, uint32(gH)))
	F1 = *(*int64)(unsafe.Add(a, uint32(gH)+16))
	if F0&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(F1^-1) == 0 {
		goto s
	}
ck:
	vM = *(*int32)(unsafe.Add(a, _consts[8]))
	vN = 1
	*(*uint8)(unsafe.Add(a, uint32(vM+int32(uint32(c)>>9)))) = uint8(vN)
s:
	m1 = 4679342817175142400
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = m1
	m2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = m2
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = m1
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = m2
	Fn552(m, b+5152, b+1344)
	a = m.M
	vO = m.ExcPending
	if vO != 0 {
		goto a
	}
	Jr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*uint8)(unsafe.Add(a, uint32(d)+848)) = uint8(m3)
	*(*float64)(unsafe.Add(a, uint32(d)+840)) = Jr
	if uint32(base.I32_wrap_i64(m3)) < 3 {
		goto t
	}
	vP = 0
	gI = *(*int32)(unsafe.Add(a, _consts[7]))
	if gI == vP {
		goto t
	}
	if uint32(c) < uint32(gI) {
		goto cl
	}
	vQ = *(*int32)(unsafe.Add(a, _consts[9]))
	gJ = int32(uint32(c) >> 5)
	gK = vQ + gJ&134217472 + gJ&224
	F2 = *(*int64)(unsafe.Add(a, uint32(gK)))
	F3 = *(*int64)(unsafe.Add(a, uint32(gK)+16))
	if F2&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(F3^-1) == 0 {
		goto t
	}
cl:
	vR = *(*int32)(unsafe.Add(a, _consts[8]))
	vS = 1
	*(*uint8)(unsafe.Add(a, uint32(vR+int32(uint32(c)>>9)))) = uint8(vS)
t:
	m4 = 4679603401430925312
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = m4
	m5 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = m5
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = m4
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = m5
	Fn552(m, b+5152, b+1328)
	a = m.M
	vT = m.ExcPending
	if vT != 0 {
		goto a
	}
	Js = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*uint8)(unsafe.Add(a, uint32(d)+1168)) = uint8(m6)
	*(*float64)(unsafe.Add(a, uint32(d)+1160)) = Js
	if uint32(base.I32_wrap_i64(m6)) < 3 {
		goto u
	}
	vU = 0
	gL = *(*int32)(unsafe.Add(a, _consts[7]))
	if gL == vU {
		goto u
	}
	if uint32(c) < uint32(gL) {
		goto cm
	}
	vV = *(*int32)(unsafe.Add(a, _consts[9]))
	gM = int32(uint32(c) >> 5)
	gN = vV + gM&134217472 + gM&224
	F4 = *(*int64)(unsafe.Add(a, uint32(gN)))
	F5 = *(*int64)(unsafe.Add(a, uint32(gN)+16))
	if F4&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(F5^-1) == 0 {
		goto u
	}
cm:
	vW = *(*int32)(unsafe.Add(a, _consts[8]))
	vX = 1
	*(*uint8)(unsafe.Add(a, uint32(vW+int32(uint32(c)>>9)))) = uint8(vX)
u:
	Jt = *(*float64)(unsafe.Add(a, _consts[13]))
	m7 = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(m7)
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = Jt
	if uint32(base.I32_wrap_i64(m7)) < 3 {
		goto v
	}
	vY = 0
	gO = *(*int32)(unsafe.Add(a, _consts[7]))
	if gO == vY {
		goto v
	}
	if uint32(c) < uint32(gO) {
		goto cn
	}
	vZ = *(*int32)(unsafe.Add(a, _consts[9]))
	gP = int32(uint32(c) >> 5)
	gQ = vZ + gP&134217472 + gP&224
	F6 = *(*int64)(unsafe.Add(a, uint32(gQ)))
	F7 = *(*int64)(unsafe.Add(a, uint32(gQ)+16))
	if F6&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(F7^-1) == 0 {
		goto v
	}
cn:
	v0 = *(*int32)(unsafe.Add(a, _consts[8]))
	v1 = 1
	*(*uint8)(unsafe.Add(a, uint32(v0+int32(uint32(c)>>9)))) = uint8(v1)
v:
	m8 = 4679605050698366976
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = m8
	m9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = m9
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = m8
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = m9
	Fn552(m, b+5152, b+1312)
	a = m.M
	v2 = m.ExcPending
	if v2 != 0 {
		goto a
	}
	Ju = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	na = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*uint8)(unsafe.Add(a, uint32(d)+1888)) = uint8(na)
	*(*float64)(unsafe.Add(a, uint32(d)+1880)) = Ju
	if uint32(base.I32_wrap_i64(na)) < 3 {
		goto w
	}
	v3 = 0
	gR = *(*int32)(unsafe.Add(a, _consts[7]))
	if gR == v3 {
		goto w
	}
	if uint32(c) < uint32(gR) {
		goto co
	}
	v4 = *(*int32)(unsafe.Add(a, _consts[9]))
	gS = int32(uint32(c) >> 5)
	gT = v4 + gS&134217472 + gS&224
	F8 = *(*int64)(unsafe.Add(a, uint32(gT)))
	F9 = *(*int64)(unsafe.Add(a, uint32(gT)+16))
	if F8&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(F9^-1) == 0 {
		goto w
	}
co:
	v5 = *(*int32)(unsafe.Add(a, _consts[8]))
	v6 = 1
	*(*uint8)(unsafe.Add(a, uint32(v5+int32(uint32(c)>>9)))) = uint8(v6)
w:
	v7 = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+336)) = uint8(v7)
	*(*int64)(unsafe.Add(a, uint32(d)+328)) = 4678120710000869376
	v8 = 0
	gU = *(*int32)(unsafe.Add(a, _consts[7]))
	if gU == v8 {
		goto aX
	}
	if uint32(c) < uint32(gU) {
		goto cp
	}
	v9 = *(*int32)(unsafe.Add(a, _consts[9]))
	gV = int32(uint32(c) >> 5)
	gW = v9 + gV&134217472 + gV&224
	Ga = *(*int64)(unsafe.Add(a, uint32(gW)))
	Gb = *(*int64)(unsafe.Add(a, uint32(gW)+16))
	if Ga&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(Gb^-1) == 0 {
		goto aX
	}
cp:
	wa = *(*int32)(unsafe.Add(a, _consts[8]))
	wb = 1
	*(*uint8)(unsafe.Add(a, uint32(wa+int32(uint32(c)>>9)))) = uint8(wb)
aX:
	wc = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+368)) = uint8(wc)
	*(*int64)(unsafe.Add(a, uint32(d)+360)) = 4678252651396202496
	wd = 0
	gX = *(*int32)(unsafe.Add(a, _consts[7]))
	if gX == wd {
		goto aY
	}
	if uint32(c) < uint32(gX) {
		goto cq
	}
	we = *(*int32)(unsafe.Add(a, _consts[9]))
	gY = int32(uint32(c) >> 5)
	gZ = we + gY&134217472 + gY&224
	Gc = *(*int64)(unsafe.Add(a, uint32(gZ)))
	Gd = *(*int64)(unsafe.Add(a, uint32(gZ)+16))
	if Gc&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(Gd^-1) == 0 {
		goto aY
	}
cq:
	wf = *(*int32)(unsafe.Add(a, _consts[8]))
	wg = 1
	*(*uint8)(unsafe.Add(a, uint32(wf+int32(uint32(c)>>9)))) = uint8(wg)
aY:
	wh = Fn663(m)
	a = m.M
	wi = m.ExcPending
	if wi != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = base.F64_convert_i32_u(wh)
	nb = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = nb
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = nb
	Ge = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = Ge
	Fn1867(m, b+5152, b+1296, 66672, 1054920)
	a = m.M
	wj = m.ExcPending
	if wj != 0 {
		goto a
	}
	Jv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	nc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(nc)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = Jv
	if uint32(base.I32_wrap_i64(nc)) < 3 {
		goto x
	}
	wk = 0
	g0 = *(*int32)(unsafe.Add(a, _consts[7]))
	if g0 == wk {
		goto x
	}
	if uint32(c) < uint32(g0) {
		goto cr
	}
	wl = *(*int32)(unsafe.Add(a, _consts[9]))
	g1 = int32(uint32(c) >> 5)
	g2 = wl + g1&134217472 + g1&224
	Gf = *(*int64)(unsafe.Add(a, uint32(g2)))
	Gg = *(*int64)(unsafe.Add(a, uint32(g2)+16))
	if Gf&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(Gg^-1) == 0 {
		goto x
	}
cr:
	wm = *(*int32)(unsafe.Add(a, _consts[8]))
	wn = 1
	*(*uint8)(unsafe.Add(a, uint32(wm+int32(uint32(c)>>9)))) = uint8(wn)
x:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = j
	nd = 4679697959430914048
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = nd
	ne = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = ne
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = nd
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ne
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = j
	Fn987(m, b+5152, b+1280, b+1264, b+1248, b+1232)
	a = m.M
	wo = m.ExcPending
	if wo != 0 {
		goto a
	}
	Jw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	nf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*uint8)(unsafe.Add(a, uint32(d)+80)) = uint8(nf)
	*(*float64)(unsafe.Add(a, uint32(d)+72)) = Jw
	if uint32(base.I32_wrap_i64(nf)) < 3 {
		goto y
	}
	wp = 0
	g3 = *(*int32)(unsafe.Add(a, _consts[7]))
	if g3 == wp {
		goto y
	}
	if uint32(c) < uint32(g3) {
		goto cs
	}
	wq = *(*int32)(unsafe.Add(a, _consts[9]))
	g4 = int32(uint32(c) >> 5)
	g5 = wq + g4&134217472 + g4&224
	Gh = *(*int64)(unsafe.Add(a, uint32(g5)))
	Gi = *(*int64)(unsafe.Add(a, uint32(g5)+16))
	if Gh&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(Gi^-1) == 0 {
		goto y
	}
cs:
	wr = *(*int32)(unsafe.Add(a, _consts[8]))
	ws = 1
	*(*uint8)(unsafe.Add(a, uint32(wr+int32(uint32(c)>>9)))) = uint8(ws)
y:
	g6 = b + 3072
	wt = 2
	g7 = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	g8 = int32(*(*uint16)(unsafe.Add(a, uint32(g7<<1)+uint32(_consts[1]))))
	aW = g7 * 12
	Q = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[2])))
	wu = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[3])))
	if uint32(wu) <= uint32(Q) {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[2]))) = Q + g8
	wv = *(*int32)(unsafe.Add(a, _consts[4]))
	ww = 7
	*(*uint8)(unsafe.Add(a, uint32(wv+int32(uint32(Q)>>4)))) = uint8(ww)
	R = Q
cu:
	*(*int64)(unsafe.Add(a, uint32(g6)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(g6))) = base.F64_convert_i32_u(R)
	wy = 0
	wz = *(*int32)(unsafe.Add(a, _consts[5]))
	S = wz + R
	*(*uint16)(unsafe.Add(a, uint32(S)+2)) = uint16(wt)
	*(*uint16)(unsafe.Add(a, uint32(S))) = uint16(wy)
	*(*int64)(unsafe.Add(a, uint32(S)+4)) = 65536
	g9 = R + 16
	ha = 2147483647
	if uint32(g9) < uint32(ha) {
		goto cv
	}
	hb = ha
cw:
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = hb
	Jx = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	ng = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(ng)
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = Jx
	if uint32(base.I32_wrap_i64(ng)) < 3 {
		goto z
	}
	wA = 0
	hc = *(*int32)(unsafe.Add(a, _consts[7]))
	if hc == wA {
		goto z
	}
	if uint32(c) < uint32(hc) {
		goto cx
	}
	wB = *(*int32)(unsafe.Add(a, _consts[9]))
	hd = int32(uint32(c) >> 5)
	he = wB + hd&134217472 + hd&224
	Gj = *(*int64)(unsafe.Add(a, uint32(he)))
	Gk = *(*int64)(unsafe.Add(a, uint32(he)+16))
	if Gj&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(Gk^-1) == 0 {
		goto z
	}
cx:
	wC = *(*int32)(unsafe.Add(a, _consts[8]))
	wD = 1
	*(*uint8)(unsafe.Add(a, uint32(wC+int32(uint32(c)>>9)))) = uint8(wD)
z:
	wE = 2
	hf = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	hg = int32(*(*uint16)(unsafe.Add(a, uint32(hf<<1)+uint32(_consts[1]))))
	aX = hf * 12
	T = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[2])))
	wF = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[3])))
	if uint32(wF) <= uint32(T) {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[2]))) = T + hg
	wG = *(*int32)(unsafe.Add(a, _consts[4]))
	wH = 7
	*(*uint8)(unsafe.Add(a, uint32(wG+int32(uint32(T)>>4)))) = uint8(wH)
	U = T
cz:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = base.F64_convert_i32_u(U)
	wJ = 0
	wK = *(*int32)(unsafe.Add(a, _consts[5]))
	V = wK + U
	*(*uint16)(unsafe.Add(a, uint32(V)+2)) = uint16(wE)
	*(*uint16)(unsafe.Add(a, uint32(V))) = uint16(wJ)
	*(*int64)(unsafe.Add(a, uint32(V)+4)) = 65536
	hh = U + 16
	hi = 2147483647
	if uint32(hh) < uint32(hi) {
		goto cA
	}
	hj = hi
cB:
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = hj
	bL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = bL
	Gl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = Gl
	Jy = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(bL)
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = Jy
	if uint32(base.I32_wrap_i64(bL)) < 3 {
		goto A
	}
	wL = 0
	hk = *(*int32)(unsafe.Add(a, _consts[7]))
	if hk == wL {
		goto A
	}
	if uint32(c) < uint32(hk) {
		goto cC
	}
	wM = *(*int32)(unsafe.Add(a, _consts[9]))
	hl = int32(uint32(c) >> 5)
	hm = wM + hl&134217472 + hl&224
	Gm = *(*int64)(unsafe.Add(a, uint32(hm)))
	Gn = *(*int64)(unsafe.Add(a, uint32(hm)+16))
	if Gm&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(Gn^-1) == 0 {
		goto A
	}
cC:
	wN = *(*int32)(unsafe.Add(a, _consts[8]))
	wO = 1
	*(*uint8)(unsafe.Add(a, uint32(wN+int32(uint32(c)>>9)))) = uint8(wO)
A:
	aE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = aE
	nh = 4679787019872763904
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = nh
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = aE
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = aF
	ni = 4679722148686725120
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = ni
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ni
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = nh
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aF
	Fn834(m, b+3056, b+1216, b+1200, b+1184)
	a = m.M
	wP = m.ExcPending
	if wP != 0 {
		goto a
	}
	nj = 4678110814396219392
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = nj
	nk = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = nk
	nl = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = nl
	nm = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = nm
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = nj
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = nk
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = nl
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = nm
	Go = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = Go
	Gp = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = Gp
	Fn988(m, b+5152, b+1168, b+1152, b+1136)
	a = m.M
	wQ = m.ExcPending
	if wQ != 0 {
		goto a
	}
	Jz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	nn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*uint8)(unsafe.Add(a, uint32(d)+192)) = uint8(nn)
	*(*float64)(unsafe.Add(a, uint32(d)+184)) = Jz
	if uint32(base.I32_wrap_i64(nn)) < 3 {
		goto B
	}
	wR = 0
	hn = *(*int32)(unsafe.Add(a, _consts[7]))
	if hn == wR {
		goto B
	}
	if uint32(c) < uint32(hn) {
		goto cD
	}
	wS = *(*int32)(unsafe.Add(a, _consts[9]))
	ho = int32(uint32(c) >> 5)
	hp = wS + ho&134217472 + ho&224
	Gq = *(*int64)(unsafe.Add(a, uint32(hp)))
	Gr = *(*int64)(unsafe.Add(a, uint32(hp)+16))
	if Gq&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(Gr^-1) == 0 {
		goto B
	}
cD:
	wT = *(*int32)(unsafe.Add(a, _consts[8]))
	wU = 1
	*(*uint8)(unsafe.Add(a, uint32(wT+int32(uint32(c)>>9)))) = uint8(wU)
B:
	wV = 0
	wW = m.G0
	l = wW - 32
	m.G0 = l
	wX = *(*int32)(unsafe.Add(a, _consts[5]))
	A = *(*int32)(unsafe.Add(a, uint32(wX)+uint32(_consts[117])))
	aY = Fn1828(m, A, A)
	a = m.M
	hq = A << 3
	if hq == wV {
		goto cE
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[5]))
	wY = *(*int32)(unsafe.Add(a, uint32(aZ+aY)+4))
	base.MemoryCopy(m, aZ+wY, aZ+79216, hq)
cE:
	if A < 1 {
		goto cF
	}
	wZ = 0
	w0 = *(*int32)(unsafe.Add(a, _consts[5]))
	a0 = 79216
	a1 = wZ
	a2 = w0
cG:
	no = *(*int64)(unsafe.Add(a, uint32(a2+a0)))
	if no&-8796093022208 != -1618481116086272 {
		hr = a2
		goto cH
	}
	w1 = Fn1837(m, base.I32_wrap_i64(no))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(l)+16)) = base.F64_convert_i32_u(w1)
	np = 72
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = np
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = np
	Gs = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(l))) = Gs
	Fn1834(m, aY, a1, l)
	a = m.M
	w2 = *(*int32)(unsafe.Add(a, _consts[5]))
	hr = w2
cH:
	hs = a1 + 1
	if A != hs {
		a0 = a0 + 8
		a1 = hs
		a2 = hr
		goto cG
	}
cF:
	m.G0 = l + 32
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = base.F64_convert_i32_u(aY)
	nq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = nq
	nr = 4678102018303197184
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = nr
	ns = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = ns
	nt = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = nt
	nu = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = nu
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = nr
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ns
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = nt
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = nu
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = nq
	Gt = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = Gt
	Fn474(m, b+5152, b+1120, b+1104, b+1088)
	a = m.M
	w3 = m.ExcPending
	if w3 != 0 {
		goto a
	}
	JA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	nv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*uint8)(unsafe.Add(a, uint32(d)+240)) = uint8(nv)
	*(*float64)(unsafe.Add(a, uint32(d)+232)) = JA
	if uint32(base.I32_wrap_i64(nv)) < 3 {
		goto C
	}
	w4 = 0
	ht = *(*int32)(unsafe.Add(a, _consts[7]))
	if ht == w4 {
		goto C
	}
	if uint32(c) < uint32(ht) {
		goto cI
	}
	w5 = *(*int32)(unsafe.Add(a, _consts[9]))
	hu = int32(uint32(c) >> 5)
	hv = w5 + hu&134217472 + hu&224
	Gu = *(*int64)(unsafe.Add(a, uint32(hv)))
	Gv = *(*int64)(unsafe.Add(a, uint32(hv)+16))
	if Gu&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(Gv^-1) == 0 {
		goto C
	}
cI:
	w6 = *(*int32)(unsafe.Add(a, _consts[8]))
	w7 = 1
	*(*uint8)(unsafe.Add(a, uint32(w6+int32(uint32(c)>>9)))) = uint8(w7)
C:
	nw = 4680223525988990976
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = nw
	aG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = aG
	nx = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = nx
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = nw
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = nx
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aG
	Fn831(m, b+5152, b+1072, b+1056)
	a = m.M
	w8 = m.ExcPending
	if w8 != 0 {
		goto a
	}
	JB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	ny = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*uint8)(unsafe.Add(a, uint32(d)+96)) = uint8(ny)
	*(*float64)(unsafe.Add(a, uint32(d)+88)) = JB
	if uint32(base.I32_wrap_i64(ny)) < 3 {
		goto D
	}
	w9 = 0
	hw = *(*int32)(unsafe.Add(a, _consts[7]))
	if hw == w9 {
		goto D
	}
	if uint32(c) < uint32(hw) {
		goto cJ
	}
	xa = *(*int32)(unsafe.Add(a, _consts[9]))
	hx = int32(uint32(c) >> 5)
	hy = xa + hx&134217472 + hx&224
	Gw = *(*int64)(unsafe.Add(a, uint32(hy)))
	Gx = *(*int64)(unsafe.Add(a, uint32(hy)+16))
	if Gw&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(Gx^-1) == 0 {
		goto D
	}
cJ:
	xb = *(*int32)(unsafe.Add(a, _consts[8]))
	xc = 1
	*(*uint8)(unsafe.Add(a, uint32(xb+int32(uint32(c)>>9)))) = uint8(xc)
D:
	nz = 4680224625500618752
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = nz
	aH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = aH
	nA = 4679380200570486784
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = nA
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = nz
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = nA
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aH
	Fn831(m, b+5152, b+1040, b+1024)
	a = m.M
	xd = m.ExcPending
	if xd != 0 {
		goto a
	}
	JC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	nB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*uint8)(unsafe.Add(a, uint32(d)+160)) = uint8(nB)
	*(*float64)(unsafe.Add(a, uint32(d)+152)) = JC
	if uint32(base.I32_wrap_i64(nB)) < 3 {
		goto E
	}
	xe = 0
	hz = *(*int32)(unsafe.Add(a, _consts[7]))
	if hz == xe {
		goto E
	}
	if uint32(c) < uint32(hz) {
		goto cK
	}
	xf = *(*int32)(unsafe.Add(a, _consts[9]))
	hA = int32(uint32(c) >> 5)
	hB = xf + hA&134217472 + hA&224
	Gy = *(*int64)(unsafe.Add(a, uint32(hB)))
	Gz = *(*int64)(unsafe.Add(a, uint32(hB)+16))
	if Gy&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(Gz^-1) == 0 {
		goto E
	}
cK:
	xg = *(*int32)(unsafe.Add(a, _consts[8]))
	xh = 1
	*(*uint8)(unsafe.Add(a, uint32(xg+int32(uint32(c)>>9)))) = uint8(xh)
E:
	nC = 4680225725012246528
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = nC
	aI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = aI
	nD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = nD
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = nC
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = nD
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aI
	Fn831(m, b+5152, b+1008, b+992)
	a = m.M
	xi = m.ExcPending
	if xi != 0 {
		goto a
	}
	JD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	nE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*uint8)(unsafe.Add(a, uint32(d)+176)) = uint8(nE)
	*(*float64)(unsafe.Add(a, uint32(d)+168)) = JD
	if uint32(base.I32_wrap_i64(nE)) < 3 {
		goto F
	}
	xj = 0
	hC = *(*int32)(unsafe.Add(a, _consts[7]))
	if hC == xj {
		goto F
	}
	if uint32(c) < uint32(hC) {
		goto cL
	}
	xk = *(*int32)(unsafe.Add(a, _consts[9]))
	hD = int32(uint32(c) >> 5)
	hE = xk + hD&134217472 + hD&224
	GA = *(*int64)(unsafe.Add(a, uint32(hE)))
	GB = *(*int64)(unsafe.Add(a, uint32(hE)+16))
	if GA&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(GB^-1) == 0 {
		goto F
	}
cL:
	xl = *(*int32)(unsafe.Add(a, _consts[8]))
	xm = 1
	*(*uint8)(unsafe.Add(a, uint32(xl+int32(uint32(c)>>9)))) = uint8(xm)
F:
	nF = 4680226274768060416
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = nF
	aJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = aJ
	nG = 4680235070861082624
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = nG
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = nF
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = nG
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aJ
	Fn831(m, b+5152, b+976, b+960)
	a = m.M
	xn = m.ExcPending
	if xn != 0 {
		goto a
	}
	JE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	nH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*uint8)(unsafe.Add(a, uint32(d)+112)) = uint8(nH)
	*(*float64)(unsafe.Add(a, uint32(d)+104)) = JE
	if uint32(base.I32_wrap_i64(nH)) < 3 {
		goto G
	}
	xo = 0
	hF = *(*int32)(unsafe.Add(a, _consts[7]))
	if hF == xo {
		goto G
	}
	if uint32(c) < uint32(hF) {
		goto cM
	}
	xp = *(*int32)(unsafe.Add(a, _consts[9]))
	hG = int32(uint32(c) >> 5)
	hH = xp + hG&134217472 + hG&224
	GC = *(*int64)(unsafe.Add(a, uint32(hH)))
	GD = *(*int64)(unsafe.Add(a, uint32(hH)+16))
	if GC&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(GD^-1) == 0 {
		goto G
	}
cM:
	xq = *(*int32)(unsafe.Add(a, _consts[8]))
	xr = 1
	*(*uint8)(unsafe.Add(a, uint32(xq+int32(uint32(c)>>9)))) = uint8(xr)
G:
	GE = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = GE
	GF = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = GF
	Fn1867(m, b+5152, b+944, 68832, 1085448)
	a = m.M
	xs = m.ExcPending
	if xs != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = bM
	GG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = GG
	JF = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	*(*uint8)(unsafe.Add(a, uint32(d)+1984)) = uint8(bM)
	*(*float64)(unsafe.Add(a, uint32(d)+1976)) = JF
	if uint32(base.I32_wrap_i64(bM)) < 3 {
		goto H
	}
	xt = 0
	hI = *(*int32)(unsafe.Add(a, _consts[7]))
	if hI == xt {
		goto H
	}
	if uint32(c) < uint32(hI) {
		goto cN
	}
	xu = *(*int32)(unsafe.Add(a, _consts[9]))
	hJ = int32(uint32(c) >> 5)
	hK = xu + hJ&134217472 + hJ&224
	GH = *(*int64)(unsafe.Add(a, uint32(hK)))
	GI = *(*int64)(unsafe.Add(a, uint32(hK)+16))
	if GH&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(GI^-1) == 0 {
		goto H
	}
cN:
	xv = *(*int32)(unsafe.Add(a, _consts[8]))
	xw = 1
	*(*uint8)(unsafe.Add(a, uint32(xv+int32(uint32(c)>>9)))) = uint8(xw)
H:
	GJ = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = GJ
	GK = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = GK
	Fn1867(m, b+5152, b+928, 70872, 1085520)
	a = m.M
	xx = m.ExcPending
	if xx != 0 {
		goto a
	}
	nI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = nI
	nJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = nJ
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = nJ
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = nI
	xy = 4
	hL = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	hM = int32(*(*uint16)(unsafe.Add(a, uint32(hL<<1)+uint32(_consts[1]))))
	a3 = hL * 12
	W = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[2])))
	xz = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[3])))
	if uint32(xz) <= uint32(W) {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[2]))) = W + hM
	xA = *(*int32)(unsafe.Add(a, _consts[4]))
	xB = 7
	*(*uint8)(unsafe.Add(a, uint32(xA+int32(uint32(W)>>4)))) = uint8(xB)
	X = W
cP:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = base.F64_convert_i32_u(X)
	xD = 0
	xE = *(*int32)(unsafe.Add(a, _consts[5]))
	Y = xE + X
	*(*uint16)(unsafe.Add(a, uint32(Y)+2)) = uint16(xy)
	*(*uint16)(unsafe.Add(a, uint32(Y))) = uint16(xD)
	*(*int64)(unsafe.Add(a, uint32(Y)+4)) = 65536
	hN = X + 16
	hO = 2147483647
	if uint32(hN) < uint32(hO) {
		goto cQ
	}
	hP = hO
cR:
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = hP
	GL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = GL
	GM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = GM
	o2 = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	u = h + base.I32_trunc_sat_f64_u(o2)
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = 117901058
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = aK
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = aK
	*(*int64)(unsafe.Add(a, uint32(u)+40)) = aK
	*(*int64)(unsafe.Add(a, uint32(u)+48)) = aK
	xF = 4
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(xF)
	hQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[118])))
	if hQ != 0 {
		goto cS
	}
	xG = 0
	xH = m.G0
	n = xH - 32
	m.G0 = n
	xI = *(*int32)(unsafe.Add(a, _consts[5]))
	B = *(*int32)(unsafe.Add(a, uint32(xI)+uint32(_consts[119])))
	a4 = Fn1828(m, B, B)
	a = m.M
	hR = B << 3
	if hR == xG {
		goto cT
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[5]))
	xJ = *(*int32)(unsafe.Add(a, uint32(a5+a4)+4))
	base.MemoryCopy(m, a5+xJ, a5+80080, hR)
cT:
	if B < 1 {
		goto cU
	}
	xK = 0
	xL = *(*int32)(unsafe.Add(a, _consts[5]))
	a6 = 80080
	a7 = xK
	a8 = xL
cV:
	nK = *(*int64)(unsafe.Add(a, uint32(a8+a6)))
	if nK&-8796093022208 != -1618481116086272 {
		hS = a8
		goto cW
	}
	xM = Fn1837(m, base.I32_wrap_i64(nK))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(n)+16)) = base.F64_convert_i32_u(xM)
	nL = 72
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = nL
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = nL
	GN = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(n))) = GN
	Fn1834(m, a4, a7, n)
	a = m.M
	xN = *(*int32)(unsafe.Add(a, _consts[5]))
	hS = xN
cW:
	hT = a7 + 1
	if B != hT {
		a6 = a6 + 8
		a7 = hT
		a8 = hS
		goto cV
	}
cU:
	m.G0 = n + 32
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = base.F64_convert_i32_u(a4)
	nM = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = nM
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = nM
	GO = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = GO
	GP = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = GP
	GQ = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = GQ
	Fn721(m, b+5152, b+912, 1054992, b+896)
	a = m.M
	xO = m.ExcPending
	if xO != 0 {
		goto a
	}
cX:
	nN = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*uint8)(unsafe.Add(a, uint32(d)+1552)) = uint8(nN)
	*(*float64)(unsafe.Add(a, uint32(d)+1544)) = o2
	if uint32(base.I32_wrap_i64(nN)) < 3 {
		goto I
	}
	xP = 0
	hU = *(*int32)(unsafe.Add(a, _consts[7]))
	if hU == xP {
		goto I
	}
	if uint32(c) < uint32(hU) {
		goto cY
	}
	xQ = *(*int32)(unsafe.Add(a, _consts[9]))
	hV = int32(uint32(c) >> 5)
	hW = xQ + hV&134217472 + hV&224
	GR = *(*int64)(unsafe.Add(a, uint32(hW)))
	GS = *(*int64)(unsafe.Add(a, uint32(hW)+16))
	if GR&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(GS^-1) == 0 {
		goto I
	}
cY:
	xR = *(*int32)(unsafe.Add(a, _consts[8]))
	xS = 1
	*(*uint8)(unsafe.Add(a, uint32(xR+int32(uint32(c)>>9)))) = uint8(xS)
I:
	GT = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = GT
	GU = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = GU
	Fn1867(m, b+5152, b+880, 70752, 1085592)
	a = m.M
	xT = m.ExcPending
	if xT != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = aL
	nO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = nO
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = nO
	JG = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	*(*float64)(unsafe.Add(a, uint32(d)+648)) = JG
	*(*uint8)(unsafe.Add(a, uint32(d)+656)) = uint8(aL)
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = aL
	if uint32(base.I32_wrap_i64(aL)) < 3 {
		goto J
	}
	xU = 0
	hX = *(*int32)(unsafe.Add(a, _consts[7]))
	if hX == xU {
		goto J
	}
	if uint32(c) < uint32(hX) {
		goto cZ
	}
	xV = *(*int32)(unsafe.Add(a, _consts[9]))
	hY = int32(uint32(c) >> 5)
	hZ = xV + hY&134217472 + hY&224
	GV = *(*int64)(unsafe.Add(a, uint32(hZ)))
	GW = *(*int64)(unsafe.Add(a, uint32(hZ)+16))
	if GV&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(GW^-1) == 0 {
		goto J
	}
cZ:
	xW = *(*int32)(unsafe.Add(a, _consts[8]))
	xX = 1
	*(*uint8)(unsafe.Add(a, uint32(xW+int32(uint32(c)>>9)))) = uint8(xX)
J:
	GX = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = GX
	GY = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = GY
	GZ = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = GZ
	G1 = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = G1
	Fn1867(m, b+5152, b+864, 70600, 1085664)
	a = m.M
	xY = m.ExcPending
	if xY != 0 {
		goto a
	}
	nP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = nP
	nQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = nQ
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = nQ
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = nP
	G2 = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = G2
	G3 = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = G3
	Fn1867(m, b+2976, b+848, 70608, 1085736)
	a = m.M
	xZ = m.ExcPending
	if xZ != 0 {
		goto a
	}
	JH = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	G4 = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	x0 = 0
	h0 = Fn1738(m, x0, 6)
	a = m.M
	x1 = *(*int32)(unsafe.Add(a, _consts[5]))
	h1 = h0 + x1
	*(*int32)(unsafe.Add(a, uint32(h1)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(h1))) = e + 158
	x2 = 0
	h2 = Fn1738(m, x2, 6)
	a = m.M
	x3 = *(*int32)(unsafe.Add(a, _consts[5]))
	h3 = h2 + x3
	*(*int32)(unsafe.Add(a, uint32(h3)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(h3))) = e + 159
	x4 = 0
	h4 = Fn1738(m, x4, 6)
	a = m.M
	x5 = *(*int32)(unsafe.Add(a, _consts[5]))
	h5 = h4 + x5
	*(*int32)(unsafe.Add(a, uint32(h5)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(h5))) = e + 160
	x6 = 0
	h6 = Fn1738(m, x6, 6)
	a = m.M
	x7 = *(*int32)(unsafe.Add(a, _consts[5]))
	h7 = h6 + x7
	*(*int32)(unsafe.Add(a, uint32(h7)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(h7))) = e + 161
	x8 = 0
	h8 = Fn1738(m, x8, 6)
	a = m.M
	x9 = *(*int32)(unsafe.Add(a, _consts[5]))
	h9 = h8 + x9
	*(*int32)(unsafe.Add(a, uint32(h9)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(h9))) = e + 163
	ya = 0
	ia = Fn1738(m, ya, 6)
	a = m.M
	yb = *(*int32)(unsafe.Add(a, _consts[5]))
	ib = ia + yb
	*(*int32)(unsafe.Add(a, uint32(ib)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(ib))) = e + 162
	yc = 0
	ic = Fn1738(m, yc, 6)
	a = m.M
	yd = *(*int32)(unsafe.Add(a, _consts[5]))
	id = ic + yd
	*(*int32)(unsafe.Add(a, uint32(id)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(id))) = e + 164
	ie = b + 2960
	ye = 16
	ig = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
	ih = int32(*(*uint16)(unsafe.Add(a, uint32(ig<<1)+uint32(_consts[1]))))
	a9 = ig * 12
	Z = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[2])))
	yf = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[3])))
	if uint32(yf) <= uint32(Z) {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[2]))) = Z + ih
	yg = *(*int32)(unsafe.Add(a, _consts[4]))
	yh = 7
	*(*uint8)(unsafe.Add(a, uint32(yg+int32(uint32(Z)>>4)))) = uint8(yh)
	aa = Z
c1:
	*(*int64)(unsafe.Add(a, uint32(ie)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ie))) = base.F64_convert_i32_u(aa)
	yj = 0
	yk = *(*int32)(unsafe.Add(a, _consts[5]))
	ab = yk + aa
	*(*uint16)(unsafe.Add(a, uint32(ab)+2)) = uint16(ye)
	*(*uint16)(unsafe.Add(a, uint32(ab))) = uint16(yj)
	*(*int64)(unsafe.Add(a, uint32(ab)+4)) = 65536
	ii = aa + 16
	ij = 2147483647
	if uint32(ii) < uint32(ij) {
		goto c2
	}
	ik = ij
c3:
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = ik
	JI = *(*float64)(unsafe.Add(a, uint32(b)+2960))
	i = h + base.I32_trunc_sat_f64_u(JI)
	JJ = *(*float64)(unsafe.Add(a, uint32(b)+2992))
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = JJ
	G5 = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(G5)
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(G4)
	yl = 1542
	*(*uint16)(unsafe.Add(a, uint32(i)+18)) = uint16(yl)
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = 101058054
	ym = 6
	*(*uint8)(unsafe.Add(a, uint32(i)+88)) = uint8(ym)
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = JH
	*(*float64)(unsafe.Add(a, uint32(i)+40)) = base.F64_convert_i32_u(h0)
	*(*float64)(unsafe.Add(a, uint32(i)+48)) = base.F64_convert_i32_u(h2)
	*(*float64)(unsafe.Add(a, uint32(i)+56)) = base.F64_convert_i32_u(h4)
	*(*float64)(unsafe.Add(a, uint32(i)+64)) = base.F64_convert_i32_u(h6)
	*(*float64)(unsafe.Add(a, uint32(i)+72)) = base.F64_convert_i32_u(h8)
	*(*float64)(unsafe.Add(a, uint32(i)+80)) = base.F64_convert_i32_u(ia)
	*(*float64)(unsafe.Add(a, uint32(i)+96)) = base.F64_convert_i32_u(ic)
	yn = 9
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(yn)
	il = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[121])))
	if il != 0 {
		goto c4
	}
	yo = 0
	yp = m.G0
	o = yp - 32
	m.G0 = o
	yq = *(*int32)(unsafe.Add(a, _consts[5]))
	C = *(*int32)(unsafe.Add(a, uint32(yq)+uint32(_consts[122])))
	ba = Fn1828(m, C, C)
	a = m.M
	im = C << 3
	if im == yo {
		goto c5
	}
	bb = *(*int32)(unsafe.Add(a, _consts[5]))
	yr = *(*int32)(unsafe.Add(a, uint32(bb+ba)+4))
	base.MemoryCopy(m, bb+yr, bb+92160, im)
c5:
	if C < 1 {
		goto c6
	}
	ys = 0
	yt = *(*int32)(unsafe.Add(a, _consts[5]))
	bc = 92160
	bd = ys
	be = yt
c7:
	nR = *(*int64)(unsafe.Add(a, uint32(be+bc)))
	if nR&-8796093022208 != -1618481116086272 {
		in = be
		goto c8
	}
	yu = Fn1837(m, base.I32_wrap_i64(nR))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(o)+16)) = base.F64_convert_i32_u(yu)
	nS = 72
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = nS
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = nS
	G6 = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(o))) = G6
	Fn1834(m, ba, bd, o)
	a = m.M
	yv = *(*int32)(unsafe.Add(a, _consts[5]))
	in = yv
c8:
	io = bd + 1
	if C != io {
		bc = bc + 8
		bd = io
		be = in
		goto c7
	}
c6:
	m.G0 = o + 32
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = base.F64_convert_i32_u(ba)
	nT = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = nT
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = nT
	G7 = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = G7
	G8 = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = G8
	G9 = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = G9
	Fn721(m, b+5152, b+832, 1056288, b+816)
	a = m.M
	yw = m.ExcPending
	if yw != 0 {
		goto a
	}
c9:
	yx = *(*int32)(unsafe.Add(a, uint32(b)+3080))
	if yx == 0 {
		goto da
	}
	Ha = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = Ha
	Hb = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = Hb
	Hc = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = Hc
	Hd = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = Hd
	Fn529(m, b+5152, b+800, 70752, b+784, 1146288, 1)
	a = m.M
	yy = m.ExcPending
	if yy != 0 {
		goto a
	}
	ip = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	iq = int32(*(*uint16)(unsafe.Add(a, uint32(ip<<1)+uint32(_consts[1]))))
	bf = ip * 12
	ac = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[2])))
	yz = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[3])))
	if uint32(yz) <= uint32(ac) {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[2]))) = ac + iq
	yA = *(*int32)(unsafe.Add(a, _consts[4]))
	yB = 72
	*(*uint8)(unsafe.Add(a, uint32(yA+int32(uint32(ac)>>4)))) = uint8(yB)
	D = ac
dc:
	yD = 0
	ir = *(*int32)(unsafe.Add(a, _consts[5]))
	ad = ir + D
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = yD
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = 4
	is = D + 16
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = is
	*(*int32)(unsafe.Add(a, uint32(ad))) = 0
	base.MemoryFill(m, ir+is, int32(0), int32(32))
	it = 0
	*(*int32)(unsafe.Add(a, uint32(h+D))) = it
	*(*float64)(unsafe.Add(a, uint32(d)+408)) = base.F64_convert_i32_u(D)
	yE = 72
	*(*uint8)(unsafe.Add(a, uint32(d)+416)) = uint8(yE)
	iu = *(*int32)(unsafe.Add(a, _consts[7]))
	if iu == it {
		goto aZ
	}
	if uint32(c) < uint32(iu) {
		goto dd
	}
	yF = *(*int32)(unsafe.Add(a, _consts[9]))
	iv = int32(uint32(c) >> 5)
	iw = yF + iv&134217472 + iv&224
	He = *(*int64)(unsafe.Add(a, uint32(iw)))
	Hf = *(*int64)(unsafe.Add(a, uint32(iw)+16))
	if He&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(Hf^-1) == 0 {
		goto aZ
	}
dd:
	yG = *(*int32)(unsafe.Add(a, _consts[8]))
	yH = 1
	*(*uint8)(unsafe.Add(a, uint32(yG+int32(uint32(c)>>9)))) = uint8(yH)
aZ:
	yI = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+480)) = uint8(yI)
	*(*int64)(unsafe.Add(a, uint32(d)+472)) = 0
	yJ = 0
	ix = *(*int32)(unsafe.Add(a, _consts[7]))
	if ix == yJ {
		goto a0
	}
	if uint32(c) < uint32(ix) {
		goto de
	}
	yK = *(*int32)(unsafe.Add(a, _consts[9]))
	iy = int32(uint32(c) >> 5)
	iz = yK + iy&134217472 + iy&224
	Hg = *(*int64)(unsafe.Add(a, uint32(iz)))
	Hh = *(*int64)(unsafe.Add(a, uint32(iz)+16))
	if Hg&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(Hh^-1) == 0 {
		goto a0
	}
de:
	yL = *(*int32)(unsafe.Add(a, _consts[8]))
	yM = 1
	*(*uint8)(unsafe.Add(a, uint32(yL+int32(uint32(c)>>9)))) = uint8(yM)
a0:
	nU = 4681074547988889600
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = nU
	aM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = aM
	nV = 4681076197256331264
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = nV
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = nU
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = nV
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aM
	Fn831(m, b+5152, b+768, b+752)
	a = m.M
	yN = m.ExcPending
	if yN != 0 {
		goto a
	}
	JK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	nW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*uint8)(unsafe.Add(a, uint32(d)+272)) = uint8(nW)
	*(*float64)(unsafe.Add(a, uint32(d)+264)) = JK
	if uint32(base.I32_wrap_i64(nW)) < 3 {
		goto K
	}
	yO = 0
	iA = *(*int32)(unsafe.Add(a, _consts[7]))
	if iA == yO {
		goto K
	}
	if uint32(c) < uint32(iA) {
		goto df
	}
	yP = *(*int32)(unsafe.Add(a, _consts[9]))
	iB = int32(uint32(c) >> 5)
	iC = yP + iB&134217472 + iB&224
	Hi = *(*int64)(unsafe.Add(a, uint32(iC)))
	Hj = *(*int64)(unsafe.Add(a, uint32(iC)+16))
	if Hi&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(Hj^-1) == 0 {
		goto K
	}
df:
	yQ = *(*int32)(unsafe.Add(a, _consts[8]))
	yR = 1
	*(*uint8)(unsafe.Add(a, uint32(yQ+int32(uint32(c)>>9)))) = uint8(yR)
K:
	nX = 4678102018303197184
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = nX
	nY = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = nY
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = w
	nZ = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = nZ
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = nX
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = nY
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = nZ
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = w
	Fn474(m, b+5152, b+736, b+720, b+704)
	a = m.M
	yS = m.ExcPending
	if yS != 0 {
		goto a
	}
	JL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	n0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*uint8)(unsafe.Add(a, uint32(d)+144)) = uint8(n0)
	*(*float64)(unsafe.Add(a, uint32(d)+136)) = JL
	if uint32(base.I32_wrap_i64(n0)) < 3 {
		goto L
	}
	yT = 0
	iD = *(*int32)(unsafe.Add(a, _consts[7]))
	if iD == yT {
		goto L
	}
	if uint32(c) < uint32(iD) {
		goto dg
	}
	yU = *(*int32)(unsafe.Add(a, _consts[9]))
	iE = int32(uint32(c) >> 5)
	iF = yU + iE&134217472 + iE&224
	Hk = *(*int64)(unsafe.Add(a, uint32(iF)))
	Hl = *(*int64)(unsafe.Add(a, uint32(iF)+16))
	if Hk&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(Hl^-1) == 0 {
		goto L
	}
dg:
	yV = *(*int32)(unsafe.Add(a, _consts[8]))
	yW = 1
	*(*uint8)(unsafe.Add(a, uint32(yV+int32(uint32(c)>>9)))) = uint8(yW)
L:
	n1 = 4681076747012145152
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = n1
	n2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = n2
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = n1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = n2
	Fn252(m, b+5152, c, b+688)
	a = m.M
	yX = m.ExcPending
	if yX != 0 {
		goto a
	}
	JM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	n3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*uint8)(unsafe.Add(a, uint32(d)+224)) = uint8(n3)
	*(*float64)(unsafe.Add(a, uint32(d)+216)) = JM
	if uint32(base.I32_wrap_i64(n3)) < 3 {
		goto M
	}
	yY = 0
	iG = *(*int32)(unsafe.Add(a, _consts[7]))
	if iG == yY {
		goto M
	}
	if uint32(c) < uint32(iG) {
		goto dh
	}
	yZ = *(*int32)(unsafe.Add(a, _consts[9]))
	iH = int32(uint32(c) >> 5)
	iI = yZ + iH&134217472 + iH&224
	Hm = *(*int64)(unsafe.Add(a, uint32(iI)))
	Hn = *(*int64)(unsafe.Add(a, uint32(iI)+16))
	if Hm&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(Hn^-1) == 0 {
		goto M
	}
dh:
	y0 = *(*int32)(unsafe.Add(a, _consts[8]))
	y1 = 1
	*(*uint8)(unsafe.Add(a, uint32(y0+int32(uint32(c)>>9)))) = uint8(y1)
M:
	n4 = 4681081694814470144
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = n4
	aN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = aN
	n5 = 4681076197256331264
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = n5
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = n4
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = n5
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aN
	Fn831(m, b+5152, b+672, b+656)
	a = m.M
	y2 = m.ExcPending
	if y2 != 0 {
		goto a
	}
	JN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	n6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*uint8)(unsafe.Add(a, uint32(d)+384)) = uint8(n6)
	*(*float64)(unsafe.Add(a, uint32(d)+376)) = JN
	if uint32(base.I32_wrap_i64(n6)) < 3 {
		goto N
	}
	y3 = 0
	iJ = *(*int32)(unsafe.Add(a, _consts[7]))
	if iJ == y3 {
		goto N
	}
	if uint32(c) < uint32(iJ) {
		goto di
	}
	y4 = *(*int32)(unsafe.Add(a, _consts[9]))
	iK = int32(uint32(c) >> 5)
	iL = y4 + iK&134217472 + iK&224
	Ho = *(*int64)(unsafe.Add(a, uint32(iL)))
	Hp = *(*int64)(unsafe.Add(a, uint32(iL)+16))
	if Ho&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(Hp^-1) == 0 {
		goto N
	}
di:
	y5 = *(*int32)(unsafe.Add(a, _consts[8]))
	y6 = 1
	*(*uint8)(unsafe.Add(a, uint32(y5+int32(uint32(c)>>9)))) = uint8(y6)
N:
	n7 = 4681083344081911808
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = n7
	aO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = aO
	n8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = n8
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = n7
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = n8
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aO
	Fn831(m, b+5152, b+640, b+624)
	a = m.M
	y7 = m.ExcPending
	if y7 != 0 {
		goto a
	}
	JO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	n9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*uint8)(unsafe.Add(a, uint32(d)+320)) = uint8(n9)
	*(*float64)(unsafe.Add(a, uint32(d)+312)) = JO
	if uint32(base.I32_wrap_i64(n9)) < 3 {
		goto O
	}
	y8 = 0
	iM = *(*int32)(unsafe.Add(a, _consts[7]))
	if iM == y8 {
		goto O
	}
	if uint32(c) < uint32(iM) {
		goto dj
	}
	y9 = *(*int32)(unsafe.Add(a, _consts[9]))
	iN = int32(uint32(c) >> 5)
	iO = y9 + iN&134217472 + iN&224
	Hq = *(*int64)(unsafe.Add(a, uint32(iO)))
	Hr = *(*int64)(unsafe.Add(a, uint32(iO)+16))
	if Hq&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(Hr^-1) == 0 {
		goto O
	}
dj:
	za = *(*int32)(unsafe.Add(a, _consts[8]))
	zb = 1
	*(*uint8)(unsafe.Add(a, uint32(za+int32(uint32(c)>>9)))) = uint8(zb)
O:
	oa = 4678102018303197184
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = oa
	ob = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = ob
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = x
	oc = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = oc
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = oa
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ob
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = oc
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = x
	Fn474(m, b+5152, b+608, b+592, b+576)
	a = m.M
	zc = m.ExcPending
	if zc != 0 {
		goto a
	}
	JP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	od = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*uint8)(unsafe.Add(a, uint32(d)+304)) = uint8(od)
	*(*float64)(unsafe.Add(a, uint32(d)+296)) = JP
	if uint32(base.I32_wrap_i64(od)) < 3 {
		goto P
	}
	zd = 0
	iP = *(*int32)(unsafe.Add(a, _consts[7]))
	if iP == zd {
		goto P
	}
	if uint32(c) < uint32(iP) {
		goto dk
	}
	ze = *(*int32)(unsafe.Add(a, _consts[9]))
	iQ = int32(uint32(c) >> 5)
	iR = ze + iQ&134217472 + iQ&224
	Hs = *(*int64)(unsafe.Add(a, uint32(iR)))
	Ht = *(*int64)(unsafe.Add(a, uint32(iR)+16))
	if Hs&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(Ht^-1) == 0 {
		goto P
	}
dk:
	zf = *(*int32)(unsafe.Add(a, _consts[8]))
	zg = 1
	*(*uint8)(unsafe.Add(a, uint32(zf+int32(uint32(c)>>9)))) = uint8(zg)
P:
	oe = 4678102018303197184
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = oe
	of = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = of
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = y
	og = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = og
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = oe
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = of
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = og
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = y
	Fn474(m, b+5152, b+560, b+544, b+528)
	a = m.M
	zh = m.ExcPending
	if zh != 0 {
		goto a
	}
	JQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	oh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*uint8)(unsafe.Add(a, uint32(d)+432)) = uint8(oh)
	*(*float64)(unsafe.Add(a, uint32(d)+424)) = JQ
	if uint32(base.I32_wrap_i64(oh)) < 3 {
		goto Q
	}
	zi = 0
	iS = *(*int32)(unsafe.Add(a, _consts[7]))
	if iS == zi {
		goto Q
	}
	if uint32(c) < uint32(iS) {
		goto dl
	}
	zj = *(*int32)(unsafe.Add(a, _consts[9]))
	iT = int32(uint32(c) >> 5)
	iU = zj + iT&134217472 + iT&224
	Hu = *(*int64)(unsafe.Add(a, uint32(iU)))
	Hv = *(*int64)(unsafe.Add(a, uint32(iU)+16))
	if Hu&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(Hv^-1) == 0 {
		goto Q
	}
dl:
	zk = *(*int32)(unsafe.Add(a, _consts[8]))
	zl = 1
	*(*uint8)(unsafe.Add(a, uint32(zk+int32(uint32(c)>>9)))) = uint8(zl)
Q:
	oi = 4681085543105167360
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = oi
	aP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = aP
	oj = 4679380200570486784
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = oj
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = oi
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = oj
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aP
	Fn831(m, b+5152, b+512, b+496)
	a = m.M
	zm = m.ExcPending
	if zm != 0 {
		goto a
	}
	JR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	ok = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*uint8)(unsafe.Add(a, uint32(d)+448)) = uint8(ok)
	*(*float64)(unsafe.Add(a, uint32(d)+440)) = JR
	if uint32(base.I32_wrap_i64(ok)) < 3 {
		goto R
	}
	zn = 0
	iV = *(*int32)(unsafe.Add(a, _consts[7]))
	if iV == zn {
		goto R
	}
	if uint32(c) < uint32(iV) {
		goto dm
	}
	zo = *(*int32)(unsafe.Add(a, _consts[9]))
	iW = int32(uint32(c) >> 5)
	iX = zo + iW&134217472 + iW&224
	Hw = *(*int64)(unsafe.Add(a, uint32(iX)))
	Hx = *(*int64)(unsafe.Add(a, uint32(iX)+16))
	if Hw&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(Hx^-1) == 0 {
		goto R
	}
dm:
	zp = *(*int32)(unsafe.Add(a, _consts[8]))
	zq = 1
	*(*uint8)(unsafe.Add(a, uint32(zp+int32(uint32(c)>>9)))) = uint8(zq)
R:
	ol = 4681087192372609024
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = ol
	aQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aQ
	om = 4679380200570486784
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = om
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ol
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = om
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aQ
	Fn831(m, b+5152, b+480, b+464)
	a = m.M
	zr = m.ExcPending
	if zr != 0 {
		goto a
	}
	JS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	on = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*uint8)(unsafe.Add(a, uint32(d)+464)) = uint8(on)
	*(*float64)(unsafe.Add(a, uint32(d)+456)) = JS
	if uint32(base.I32_wrap_i64(on)) < 3 {
		goto S
	}
	zs = 0
	iY = *(*int32)(unsafe.Add(a, _consts[7]))
	if iY == zs {
		goto S
	}
	if uint32(c) < uint32(iY) {
		goto dn
	}
	zt = *(*int32)(unsafe.Add(a, _consts[9]))
	iZ = int32(uint32(c) >> 5)
	i0 = zt + iZ&134217472 + iZ&224
	Hy = *(*int64)(unsafe.Add(a, uint32(i0)))
	Hz = *(*int64)(unsafe.Add(a, uint32(i0)+16))
	if Hy&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(Hz^-1) == 0 {
		goto S
	}
dn:
	zu = *(*int32)(unsafe.Add(a, _consts[8]))
	zv = 1
	*(*uint8)(unsafe.Add(a, uint32(zu+int32(uint32(c)>>9)))) = uint8(zv)
S:
	i1 = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+512)) = uint8(i1)
	*(*int64)(unsafe.Add(a, uint32(d)+504)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+496)) = uint8(i1)
	*(*int64)(unsafe.Add(a, uint32(d)+488)) = 4607182418800017408
	i2 = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	i3 = int32(*(*uint16)(unsafe.Add(a, uint32(i2<<1)+uint32(_consts[1]))))
	bg = i2 * 12
	ae = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[2])))
	zw = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[3])))
	if uint32(zw) <= uint32(ae) {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[2]))) = ae + i3
	zx = *(*int32)(unsafe.Add(a, _consts[4]))
	zy = 72
	*(*uint8)(unsafe.Add(a, uint32(zx+int32(uint32(ae)>>4)))) = uint8(zy)
	E = ae
dp:
	zA = 0
	i4 = *(*int32)(unsafe.Add(a, _consts[5]))
	af = i4 + E
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = zA
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = 4
	i5 = E + 16
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = i5
	*(*int32)(unsafe.Add(a, uint32(af))) = 0
	base.MemoryFill(m, i4+i5, int32(0), int32(32))
	i6 = 0
	*(*int32)(unsafe.Add(a, uint32(h+E))) = i6
	*(*float64)(unsafe.Add(a, uint32(d)+552)) = base.F64_convert_i32_u(E)
	zB = 72
	*(*uint8)(unsafe.Add(a, uint32(d)+560)) = uint8(zB)
	i7 = *(*int32)(unsafe.Add(a, _consts[7]))
	if i7 == i6 {
		goto a1
	}
	if uint32(c) < uint32(i7) {
		goto dq
	}
	zC = *(*int32)(unsafe.Add(a, _consts[9]))
	i8 = int32(uint32(c) >> 5)
	i9 = zC + i8&134217472 + i8&224
	HA = *(*int64)(unsafe.Add(a, uint32(i9)))
	HB = *(*int64)(unsafe.Add(a, uint32(i9)+16))
	if HA&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(HB^-1) == 0 {
		goto a1
	}
dq:
	zD = *(*int32)(unsafe.Add(a, _consts[8]))
	zE = 1
	*(*uint8)(unsafe.Add(a, uint32(zD+int32(uint32(c)>>9)))) = uint8(zE)
a1:
	oo = 4681088841640050688
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = oo
	aR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = aR
	op = 4679380200570486784
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = op
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = oo
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = op
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aR
	Fn831(m, b+5152, b+448, b+432)
	a = m.M
	zF = m.ExcPending
	if zF != 0 {
		goto a
	}
	JT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	oq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*uint8)(unsafe.Add(a, uint32(d)+624)) = uint8(oq)
	*(*float64)(unsafe.Add(a, uint32(d)+616)) = JT
	if uint32(base.I32_wrap_i64(oq)) < 3 {
		goto T
	}
	zG = 0
	ja = *(*int32)(unsafe.Add(a, _consts[7]))
	if ja == zG {
		goto T
	}
	if uint32(c) < uint32(ja) {
		goto dr
	}
	zH = *(*int32)(unsafe.Add(a, _consts[9]))
	jb = int32(uint32(c) >> 5)
	jc = zH + jb&134217472 + jb&224
	HC = *(*int64)(unsafe.Add(a, uint32(jc)))
	HD = *(*int64)(unsafe.Add(a, uint32(jc)+16))
	if HC&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(HD^-1) == 0 {
		goto T
	}
dr:
	zI = *(*int32)(unsafe.Add(a, _consts[8]))
	zJ = 1
	*(*uint8)(unsafe.Add(a, uint32(zI+int32(uint32(c)>>9)))) = uint8(zJ)
T:
	or = 4681089941151678464
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = or
	aS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = aS
	os = 4679380200570486784
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = os
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = or
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = os
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aS
	Fn831(m, b+5152, b+416, b+400)
	a = m.M
	zK = m.ExcPending
	if zK != 0 {
		goto a
	}
	JU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	ot = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*uint8)(unsafe.Add(a, uint32(d)+672)) = uint8(ot)
	*(*float64)(unsafe.Add(a, uint32(d)+664)) = JU
	if uint32(base.I32_wrap_i64(ot)) < 3 {
		goto U
	}
	zL = 0
	jd = *(*int32)(unsafe.Add(a, _consts[7]))
	if jd == zL {
		goto U
	}
	if uint32(c) < uint32(jd) {
		goto ds
	}
	zM = *(*int32)(unsafe.Add(a, _consts[9]))
	je = int32(uint32(c) >> 5)
	jf = zM + je&134217472 + je&224
	HE = *(*int64)(unsafe.Add(a, uint32(jf)))
	HF = *(*int64)(unsafe.Add(a, uint32(jf)+16))
	if HE&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(HF^-1) == 0 {
		goto U
	}
ds:
	zN = *(*int32)(unsafe.Add(a, _consts[8]))
	zO = 1
	*(*uint8)(unsafe.Add(a, uint32(zN+int32(uint32(c)>>9)))) = uint8(zO)
U:
	zP = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+1680)) = uint8(zP)
	*(*int64)(unsafe.Add(a, uint32(d)+1672)) = 4678178984117141504
	zQ = 0
	jg = *(*int32)(unsafe.Add(a, _consts[7]))
	if jg == zQ {
		goto a2
	}
	if uint32(c) < uint32(jg) {
		goto dt
	}
	zR = *(*int32)(unsafe.Add(a, _consts[9]))
	jh = int32(uint32(c) >> 5)
	ji = zR + jh&134217472 + jh&224
	HG = *(*int64)(unsafe.Add(a, uint32(ji)))
	HH = *(*int64)(unsafe.Add(a, uint32(ji)+16))
	if HG&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(HH^-1) == 0 {
		goto a2
	}
dt:
	zS = *(*int32)(unsafe.Add(a, _consts[8]))
	zT = 1
	*(*uint8)(unsafe.Add(a, uint32(zS+int32(uint32(c)>>9)))) = uint8(zT)
a2:
	ou = 4681091040663306240
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = ou
	ov = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = ov
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ou
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ov
	Fn552(m, b+5152, b+384)
	a = m.M
	zU = m.ExcPending
	if zU != 0 {
		goto a
	}
	JV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	ow = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*uint8)(unsafe.Add(a, uint32(d)+736)) = uint8(ow)
	*(*float64)(unsafe.Add(a, uint32(d)+728)) = JV
	if uint32(base.I32_wrap_i64(ow)) < 3 {
		goto V
	}
	zV = 0
	jj = *(*int32)(unsafe.Add(a, _consts[7]))
	if jj == zV {
		goto V
	}
	if uint32(c) < uint32(jj) {
		goto du
	}
	zW = *(*int32)(unsafe.Add(a, _consts[9]))
	jk = int32(uint32(c) >> 5)
	jl = zW + jk&134217472 + jk&224
	HI = *(*int64)(unsafe.Add(a, uint32(jl)))
	HJ = *(*int64)(unsafe.Add(a, uint32(jl)+16))
	if HI&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(HJ^-1) == 0 {
		goto V
	}
du:
	zX = *(*int32)(unsafe.Add(a, _consts[8]))
	zY = 1
	*(*uint8)(unsafe.Add(a, uint32(zX+int32(uint32(c)>>9)))) = uint8(zY)
V:
	zZ = 2
	jm = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	jn = int32(*(*uint16)(unsafe.Add(a, uint32(jm<<1)+uint32(_consts[1]))))
	bh = jm * 12
	ag = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[2])))
	z0 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[3])))
	if uint32(z0) <= uint32(ag) {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[2]))) = ag + jn
	z1 = *(*int32)(unsafe.Add(a, _consts[4]))
	z2 = 7
	*(*uint8)(unsafe.Add(a, uint32(z1+int32(uint32(ag)>>4)))) = uint8(z2)
	ah = ag
dw:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = base.F64_convert_i32_u(ah)
	z4 = 0
	z5 = *(*int32)(unsafe.Add(a, _consts[5]))
	ai = z5 + ah
	*(*uint16)(unsafe.Add(a, uint32(ai)+2)) = uint16(zZ)
	*(*uint16)(unsafe.Add(a, uint32(ai))) = uint16(z4)
	*(*int64)(unsafe.Add(a, uint32(ai)+4)) = 65536
	jo = ah + 16
	jp = 2147483647
	if uint32(jo) < uint32(jp) {
		goto dx
	}
	jq = jp
dy:
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = jq
	bN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = bN
	HK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = HK
	JW = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	*(*uint8)(unsafe.Add(a, uint32(d)+1792)) = uint8(bN)
	*(*float64)(unsafe.Add(a, uint32(d)+1784)) = JW
	if uint32(base.I32_wrap_i64(bN)) < 3 {
		goto W
	}
	z6 = 0
	jr = *(*int32)(unsafe.Add(a, _consts[7]))
	if jr == z6 {
		goto W
	}
	if uint32(c) < uint32(jr) {
		goto dz
	}
	z7 = *(*int32)(unsafe.Add(a, _consts[9]))
	js = int32(uint32(c) >> 5)
	jt = z7 + js&134217472 + js&224
	HL = *(*int64)(unsafe.Add(a, uint32(jt)))
	HM = *(*int64)(unsafe.Add(a, uint32(jt)+16))
	if HL&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(HM^-1) == 0 {
		goto W
	}
dz:
	z8 = *(*int32)(unsafe.Add(a, _consts[8]))
	z9 = 1
	*(*uint8)(unsafe.Add(a, uint32(z8+int32(uint32(c)>>9)))) = uint8(z9)
W:
	Aa = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+1056)) = uint8(Aa)
	*(*int64)(unsafe.Add(a, uint32(d)+1048)) = 0
	Ab = 0
	ju = *(*int32)(unsafe.Add(a, _consts[7]))
	if ju == Ab {
		goto a3
	}
	if uint32(c) < uint32(ju) {
		goto dA
	}
	Ac = *(*int32)(unsafe.Add(a, _consts[9]))
	jv = int32(uint32(c) >> 5)
	jw = Ac + jv&134217472 + jv&224
	HN = *(*int64)(unsafe.Add(a, uint32(jw)))
	HO = *(*int64)(unsafe.Add(a, uint32(jw)+16))
	if HN&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(HO^-1) == 0 {
		goto a3
	}
dA:
	Ad = *(*int32)(unsafe.Add(a, _consts[8]))
	Ae = 1
	*(*uint8)(unsafe.Add(a, uint32(Ad+int32(uint32(c)>>9)))) = uint8(Ae)
a3:
	jx = 0
	jy = Fn1738(m, jx, 6)
	a = m.M
	Af = *(*int32)(unsafe.Add(a, _consts[5]))
	jz = jy + Af
	*(*int32)(unsafe.Add(a, uint32(jz)+4)) = jx
	*(*int32)(unsafe.Add(a, uint32(jz))) = e + 182
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = 6
	o3 = base.F64_convert_i32_u(jy)
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = o3
	jA = 0
	jB = Fn1738(m, jA, 6)
	a = m.M
	Ag = *(*int32)(unsafe.Add(a, _consts[5]))
	jC = jB + Ag
	*(*int32)(unsafe.Add(a, uint32(jC)+4)) = jA
	*(*int32)(unsafe.Add(a, uint32(jC))) = e + 183
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = 6
	o4 = base.F64_convert_i32_u(jB)
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = o4
	jD = 0
	jE = Fn1738(m, jD, 6)
	a = m.M
	Ah = *(*int32)(unsafe.Add(a, _consts[5]))
	jF = jE + Ah
	*(*int32)(unsafe.Add(a, uint32(jF)+4)) = jD
	*(*int32)(unsafe.Add(a, uint32(jF))) = e + 184
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = 6
	o5 = base.F64_convert_i32_u(jE)
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = o5
	Ai = 3
	jG = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	jH = int32(*(*uint16)(unsafe.Add(a, uint32(jG<<1)+uint32(_consts[1]))))
	bi = jG * 12
	aj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[2])))
	Aj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[3])))
	if uint32(Aj) <= uint32(aj) {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[2]))) = aj + jH
	Ak = *(*int32)(unsafe.Add(a, _consts[4]))
	Al = 7
	*(*uint8)(unsafe.Add(a, uint32(Ak+int32(uint32(aj)>>4)))) = uint8(Al)
	ak = aj
dC:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = base.F64_convert_i32_u(ak)
	An = 0
	Ao = *(*int32)(unsafe.Add(a, _consts[5]))
	al = Ao + ak
	*(*uint16)(unsafe.Add(a, uint32(al)+2)) = uint16(Ai)
	*(*uint16)(unsafe.Add(a, uint32(al))) = uint16(An)
	*(*int64)(unsafe.Add(a, uint32(al)+4)) = 65536
	jI = ak + 16
	jJ = 2147483647
	if uint32(jI) < uint32(jJ) {
		goto dD
	}
	jK = jJ
dE:
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = jK
	HP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = HP
	HQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = HQ
	o6 = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	v = h + base.I32_trunc_sat_f64_u(o6)
	Ap = 6
	*(*uint8)(unsafe.Add(a, uint32(v)+16)) = uint8(Ap)
	Aq = 1542
	*(*uint16)(unsafe.Add(a, uint32(v)+17)) = uint16(Aq)
	*(*float64)(unsafe.Add(a, uint32(v)+24)) = o3
	*(*float64)(unsafe.Add(a, uint32(v)+32)) = o4
	*(*float64)(unsafe.Add(a, uint32(v)+40)) = o5
	Ar = 3
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(Ar)
	jL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[124])))
	if jL != 0 {
		goto dF
	}
	As = 0
	At = m.G0
	p = At - 32
	m.G0 = p
	Au = *(*int32)(unsafe.Add(a, _consts[5]))
	F = *(*int32)(unsafe.Add(a, uint32(Au)+uint32(_consts[125])))
	bj = Fn1828(m, F, F)
	a = m.M
	jM = F << 3
	if jM == As {
		goto dG
	}
	bk = *(*int32)(unsafe.Add(a, _consts[5]))
	Av = *(*int32)(unsafe.Add(a, uint32(bk+bj)+4))
	base.MemoryCopy(m, bk+Av, bk+92576, jM)
dG:
	if F < 1 {
		goto dH
	}
	Aw = 0
	Ax = *(*int32)(unsafe.Add(a, _consts[5]))
	bl = 92576
	bm = Aw
	bn = Ax
dI:
	ox = *(*int64)(unsafe.Add(a, uint32(bn+bl)))
	if ox&-8796093022208 != -1618481116086272 {
		jN = bn
		goto dJ
	}
	Ay = Fn1837(m, base.I32_wrap_i64(ox))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(p)+16)) = base.F64_convert_i32_u(Ay)
	oy = 72
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = oy
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = oy
	HR = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(p))) = HR
	Fn1834(m, bj, bm, p)
	a = m.M
	Az = *(*int32)(unsafe.Add(a, _consts[5]))
	jN = Az
dJ:
	jO = bm + 1
	if F != jO {
		bl = bl + 8
		bm = jO
		bn = jN
		goto dI
	}
dH:
	m.G0 = p + 32
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = base.F64_convert_i32_u(bj)
	oz = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = oz
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = oz
	HS = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = HS
	HT = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = HT
	HU = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = HU
	Fn721(m, b+5152, b+368, 1056360, b+352)
	a = m.M
	AA = m.ExcPending
	if AA != 0 {
		goto a
	}
dK:
	oA = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*uint8)(unsafe.Add(a, uint32(d)+1808)) = uint8(oA)
	*(*float64)(unsafe.Add(a, uint32(d)+1800)) = o6
	if uint32(base.I32_wrap_i64(oA)) < 3 {
		goto X
	}
	AB = 0
	jP = *(*int32)(unsafe.Add(a, _consts[7]))
	if jP == AB {
		goto X
	}
	if uint32(c) < uint32(jP) {
		goto dL
	}
	AC = *(*int32)(unsafe.Add(a, _consts[9]))
	jQ = int32(uint32(c) >> 5)
	jR = AC + jQ&134217472 + jQ&224
	HV = *(*int64)(unsafe.Add(a, uint32(jR)))
	HW = *(*int64)(unsafe.Add(a, uint32(jR)+16))
	if HV&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(HW^-1) == 0 {
		goto X
	}
dL:
	AD = *(*int32)(unsafe.Add(a, _consts[8]))
	AE = 1
	*(*uint8)(unsafe.Add(a, uint32(AD+int32(uint32(c)>>9)))) = uint8(AE)
X:
	AF = 2
	jS = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	jT = int32(*(*uint16)(unsafe.Add(a, uint32(jS<<1)+uint32(_consts[1]))))
	bo = jS * 12
	am = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[2])))
	AG = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[3])))
	if uint32(AG) <= uint32(am) {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[2]))) = am + jT
	AH = *(*int32)(unsafe.Add(a, _consts[4]))
	AI = 7
	*(*uint8)(unsafe.Add(a, uint32(AH+int32(uint32(am)>>4)))) = uint8(AI)
	an = am
dN:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = base.F64_convert_i32_u(an)
	AK = 0
	AL = *(*int32)(unsafe.Add(a, _consts[5]))
	ao = AL + an
	*(*uint16)(unsafe.Add(a, uint32(ao)+2)) = uint16(AF)
	*(*uint16)(unsafe.Add(a, uint32(ao))) = uint16(AK)
	*(*int64)(unsafe.Add(a, uint32(ao)+4)) = 65536
	jU = an + 16
	jV = 2147483647
	if uint32(jU) < uint32(jV) {
		goto dO
	}
	jW = jV
dP:
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = jW
	HX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = HX
	HY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = HY
	o7 = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	G = h + base.I32_trunc_sat_f64_u(o7)
	AM = 49921
	*(*uint16)(unsafe.Add(a, uint32(G)+16)) = uint16(AM)
	*(*int64)(unsafe.Add(a, uint32(G)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = 4607182418800017408
	AN = 2
	*(*uint16)(unsafe.Add(a, uint32(G))) = uint16(AN)
	jX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[126])))
	if jX != 0 {
		goto dQ
	}
	AO = 0
	AP = m.G0
	q = AP - 32
	m.G0 = q
	AQ = *(*int32)(unsafe.Add(a, _consts[5]))
	H = *(*int32)(unsafe.Add(a, uint32(AQ)+uint32(_consts[127])))
	bp = Fn1828(m, H, H)
	a = m.M
	jY = H << 3
	if jY == AO {
		goto dR
	}
	bq = *(*int32)(unsafe.Add(a, _consts[5]))
	AR = *(*int32)(unsafe.Add(a, uint32(bq+bp)+4))
	base.MemoryCopy(m, bq+AR, bq+92632, jY)
dR:
	if H < 1 {
		goto dS
	}
	AS = 0
	AT = *(*int32)(unsafe.Add(a, _consts[5]))
	br = 92632
	bs = AS
	bt = AT
dT:
	oB = *(*int64)(unsafe.Add(a, uint32(bt+br)))
	if oB&-8796093022208 != -1618481116086272 {
		jZ = bt
		goto dU
	}
	AU = Fn1837(m, base.I32_wrap_i64(oB))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(q)+16)) = base.F64_convert_i32_u(AU)
	oC = 72
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = oC
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = oC
	HZ = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(q))) = HZ
	Fn1834(m, bp, bs, q)
	a = m.M
	AV = *(*int32)(unsafe.Add(a, _consts[5]))
	jZ = AV
dU:
	j0 = bs + 1
	if H != j0 {
		br = br + 8
		bs = j0
		bt = jZ
		goto dT
	}
dS:
	m.G0 = q + 32
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = base.F64_convert_i32_u(bp)
	oD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = oD
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = oD
	H0 = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = H0
	H1 = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = H1
	H2 = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = H2
	Fn721(m, b+5152, b+336, 1056432, b+320)
	a = m.M
	AW = m.ExcPending
	if AW != 0 {
		goto a
	}
dV:
	oE = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*uint8)(unsafe.Add(a, uint32(d)+1728)) = uint8(oE)
	*(*float64)(unsafe.Add(a, uint32(d)+1720)) = o7
	if uint32(base.I32_wrap_i64(oE)) < 3 {
		goto Y
	}
	AX = 0
	j1 = *(*int32)(unsafe.Add(a, _consts[7]))
	if j1 == AX {
		goto Y
	}
	if uint32(c) < uint32(j1) {
		goto dW
	}
	AY = *(*int32)(unsafe.Add(a, _consts[9]))
	j2 = int32(uint32(c) >> 5)
	j3 = AY + j2&134217472 + j2&224
	H3 = *(*int64)(unsafe.Add(a, uint32(j3)))
	H4 = *(*int64)(unsafe.Add(a, uint32(j3)+16))
	if H3&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(H4^-1) == 0 {
		goto Y
	}
dW:
	AZ = *(*int32)(unsafe.Add(a, _consts[8]))
	A0 = 1
	*(*uint8)(unsafe.Add(a, uint32(AZ+int32(uint32(c)>>9)))) = uint8(A0)
Y:
	oF = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = oF
	oG = 4678217467024113664
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = oG
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = oG
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = oF
	bu = b + 304
	bO = *(*int64)(unsafe.Add(a, uint32(bu)+8))
	if bO != 1 {
		goto dX
	}
	o8 = *(*float64)(unsafe.Add(a, uint32(bu)))
	o9 = float64(0)
	ap = base.F64_gt(o8, o9) | base.F64_lt(o8, o9)
Z:
	if ap != 0 {
		bR = float64(58096)
		goto dY
	}
	A4 = 0
	j4 = Fn1738(m, A4, 6)
	a = m.M
	A5 = *(*int32)(unsafe.Add(a, _consts[5]))
	j5 = j4 + A5
	*(*int32)(unsafe.Add(a, uint32(j5)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(j5))) = e + 187
	bR = base.F64_convert_i32_u(j4)
dY:
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = bR
	A6 = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+1072)) = uint8(A6)
	*(*float64)(unsafe.Add(a, uint32(d)+1064)) = bR
	A7 = 0
	j6 = *(*int32)(unsafe.Add(a, _consts[7]))
	if j6 == A7 {
		goto a4
	}
	if uint32(c) < uint32(j6) {
		goto dZ
	}
	A8 = *(*int32)(unsafe.Add(a, _consts[9]))
	j7 = int32(uint32(c) >> 5)
	j8 = A8 + j7&134217472 + j7&224
	H5 = *(*int64)(unsafe.Add(a, uint32(j8)))
	H6 = *(*int64)(unsafe.Add(a, uint32(j8)+16))
	if H5&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(H6^-1) == 0 {
		goto a4
	}
dZ:
	A9 = *(*int32)(unsafe.Add(a, _consts[8]))
	Ba = 1
	*(*uint8)(unsafe.Add(a, uint32(A9+int32(uint32(c)>>9)))) = uint8(Ba)
a4:
	Bb = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+1088)) = uint8(Bb)
	*(*int64)(unsafe.Add(a, uint32(d)+1080)) = 4678228462140391424
	Bc = 0
	j9 = *(*int32)(unsafe.Add(a, _consts[7]))
	if j9 == Bc {
		goto a5
	}
	if uint32(c) < uint32(j9) {
		goto d0
	}
	Bd = *(*int32)(unsafe.Add(a, _consts[9]))
	ka = int32(uint32(c) >> 5)
	kb = Bd + ka&134217472 + ka&224
	H7 = *(*int64)(unsafe.Add(a, uint32(kb)))
	H8 = *(*int64)(unsafe.Add(a, uint32(kb)+16))
	if H7&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(H8^-1) == 0 {
		goto a5
	}
d0:
	Be = *(*int32)(unsafe.Add(a, _consts[8]))
	Bf = 1
	*(*uint8)(unsafe.Add(a, uint32(Be+int32(uint32(c)>>9)))) = uint8(Bf)
a5:
	kc = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+1104)) = uint8(kc)
	*(*int64)(unsafe.Add(a, uint32(d)+1096)) = 4604418534313441775
	kd = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	ke = 72
	kf = int32(*(*uint16)(unsafe.Add(a, uint32(kd<<(uint(kc)%32))+uint32(_consts[1]))))
	bv = kd * 12
	aq = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[2])))
	Bg = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[3])))
	if uint32(Bg) <= uint32(aq) {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[2]))) = aq + kf
	Bh = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*uint8)(unsafe.Add(a, uint32(Bh+int32(uint32(aq)>>4)))) = uint8(ke)
	ar = aq
d2:
	as = h + ar
	bP = 4646800021772042240
	*(*int64)(unsafe.Add(a, uint32(as)+16)) = bP
	*(*int64)(unsafe.Add(a, uint32(as)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = ar + 16
	*(*int32)(unsafe.Add(a, uint32(as))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = bP
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = base.F64_convert_i32_u(ar)
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = t
	oH = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = oH
	oI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = oI
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = oH
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = oI
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bP
	H9 = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = H9
	Fn214(m, b+5152, b+288, b+272, b+256, b+240)
	a = m.M
	Bj = m.ExcPending
	if Bj != 0 {
		goto a
	}
	oJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = oJ
	oK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = oK
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = oJ
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = oK
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = k
	Fn471(m, b+5152, b+224, b+208, b+192, b+176)
	a = m.M
	Bk = m.ExcPending
	if Bk != 0 {
		goto a
	}
	JX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	oL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*uint8)(unsafe.Add(a, uint32(d)+1152)) = uint8(oL)
	*(*float64)(unsafe.Add(a, uint32(d)+1144)) = JX
	if uint32(base.I32_wrap_i64(oL)) < 3 {
		goto aa
	}
	Bl = 0
	kg = *(*int32)(unsafe.Add(a, _consts[7]))
	if kg == Bl {
		goto aa
	}
	if uint32(c) < uint32(kg) {
		goto d3
	}
	Bm = *(*int32)(unsafe.Add(a, _consts[9]))
	kh = int32(uint32(c) >> 5)
	ki = Bm + kh&134217472 + kh&224
	Ia = *(*int64)(unsafe.Add(a, uint32(ki)))
	Ib = *(*int64)(unsafe.Add(a, uint32(ki)+16))
	if Ia&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(Ib^-1) == 0 {
		goto aa
	}
d3:
	Bn = *(*int32)(unsafe.Add(a, _consts[8]))
	Bo = 1
	*(*uint8)(unsafe.Add(a, uint32(Bn+int32(uint32(c)>>9)))) = uint8(Bo)
aa:
	Bp = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+1136)) = uint8(Bp)
	*(*int64)(unsafe.Add(a, uint32(d)+1128)) = 0
	Bq = 0
	kj = *(*int32)(unsafe.Add(a, _consts[7]))
	if kj == Bq {
		goto a6
	}
	if uint32(c) < uint32(kj) {
		goto d4
	}
	Br = *(*int32)(unsafe.Add(a, _consts[9]))
	kk = int32(uint32(c) >> 5)
	kl = Br + kk&134217472 + kk&224
	Ic = *(*int64)(unsafe.Add(a, uint32(kl)))
	Id = *(*int64)(unsafe.Add(a, uint32(kl)+16))
	if Ic&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(Id^-1) == 0 {
		goto a6
	}
d4:
	Bs = *(*int32)(unsafe.Add(a, _consts[8]))
	Bt = 1
	*(*uint8)(unsafe.Add(a, uint32(Bs+int32(uint32(c)>>9)))) = uint8(Bt)
a6:
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = 4678261447489224704
	oM = 4665131079630323712
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = oM
	oN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = oN
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = oM
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = oN
	km = b + 160
	kn = 7648
	ko = 8
	oO = *(*int64)(unsafe.Add(a, uint32(km)+8))
	if oO&-129 == 67 {
		goto d5
	}
	I = 0
b:
	if I != 0 {
		bS = float64(58416)
		goto d6
	}
	kp = 0
	kq = Fn1738(m, kp, 6)
	a = m.M
	Bx = *(*int32)(unsafe.Add(a, _consts[5]))
	kr = kq + Bx
	*(*int32)(unsafe.Add(a, uint32(kr)+4)) = kp
	*(*int32)(unsafe.Add(a, uint32(kr))) = e + 193
	bS = base.F64_convert_i32_u(kq)
d6:
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = bS
	By = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+1392)) = uint8(By)
	*(*float64)(unsafe.Add(a, uint32(d)+1384)) = bS
	Bz = 0
	ks = *(*int32)(unsafe.Add(a, _consts[7]))
	if ks == Bz {
		goto a7
	}
	if uint32(c) < uint32(ks) {
		goto d7
	}
	BA = *(*int32)(unsafe.Add(a, _consts[9]))
	kt = int32(uint32(c) >> 5)
	ku = BA + kt&134217472 + kt&224
	Ii = *(*int64)(unsafe.Add(a, uint32(ku)))
	Ij = *(*int64)(unsafe.Add(a, uint32(ku)+16))
	if Ii&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(Ij^-1) == 0 {
		goto a7
	}
d7:
	BB = *(*int32)(unsafe.Add(a, _consts[8]))
	BC = 1
	*(*uint8)(unsafe.Add(a, uint32(BB+int32(uint32(c)>>9)))) = uint8(BC)
a7:
	BD = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+1184)) = uint8(BD)
	*(*int64)(unsafe.Add(a, uint32(d)+1176)) = 0
	BE = 0
	kv = *(*int32)(unsafe.Add(a, _consts[7]))
	if kv == BE {
		goto a8
	}
	if uint32(c) < uint32(kv) {
		goto d8
	}
	BF = *(*int32)(unsafe.Add(a, _consts[9]))
	kw = int32(uint32(c) >> 5)
	kx = BF + kw&134217472 + kw&224
	Ik = *(*int64)(unsafe.Add(a, uint32(kx)))
	Il = *(*int64)(unsafe.Add(a, uint32(kx)+16))
	if Ik&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(Il^-1) == 0 {
		goto a8
	}
d8:
	BG = *(*int32)(unsafe.Add(a, _consts[8]))
	BH = 1
	*(*uint8)(unsafe.Add(a, uint32(BG+int32(uint32(c)>>9)))) = uint8(BH)
a8:
	BI = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+1312)) = uint8(BI)
	*(*int64)(unsafe.Add(a, uint32(d)+1304)) = 0
	BJ = 0
	ky = *(*int32)(unsafe.Add(a, _consts[7]))
	if ky == BJ {
		goto a9
	}
	if uint32(c) < uint32(ky) {
		goto d9
	}
	BK = *(*int32)(unsafe.Add(a, _consts[9]))
	kz = int32(uint32(c) >> 5)
	kA = BK + kz&134217472 + kz&224
	Im = *(*int64)(unsafe.Add(a, uint32(kA)))
	In = *(*int64)(unsafe.Add(a, uint32(kA)+16))
	if Im&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(In^-1) == 0 {
		goto a9
	}
d9:
	BL = *(*int32)(unsafe.Add(a, _consts[8]))
	BM = 1
	*(*uint8)(unsafe.Add(a, uint32(BL+int32(uint32(c)>>9)))) = uint8(BM)
a9:
	BN = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+1296)) = uint8(BN)
	*(*int64)(unsafe.Add(a, uint32(d)+1288)) = 0
	BO = 0
	kB = *(*int32)(unsafe.Add(a, _consts[7]))
	if kB == BO {
		goto ba
	}
	if uint32(c) < uint32(kB) {
		goto ea
	}
	BP = *(*int32)(unsafe.Add(a, _consts[9]))
	kC = int32(uint32(c) >> 5)
	kD = BP + kC&134217472 + kC&224
	Io = *(*int64)(unsafe.Add(a, uint32(kD)))
	Ip = *(*int64)(unsafe.Add(a, uint32(kD)+16))
	if Io&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(Ip^-1) == 0 {
		goto ba
	}
ea:
	BQ = *(*int32)(unsafe.Add(a, _consts[8]))
	BR = 1
	*(*uint8)(unsafe.Add(a, uint32(BQ+int32(uint32(c)>>9)))) = uint8(BR)
ba:
	BS = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+1280)) = uint8(BS)
	*(*int64)(unsafe.Add(a, uint32(d)+1272)) = 0
	BT = 0
	kE = *(*int32)(unsafe.Add(a, _consts[7]))
	if kE == BT {
		goto bb
	}
	if uint32(c) < uint32(kE) {
		goto eb
	}
	BU = *(*int32)(unsafe.Add(a, _consts[9]))
	kF = int32(uint32(c) >> 5)
	kG = BU + kF&134217472 + kF&224
	Iq = *(*int64)(unsafe.Add(a, uint32(kG)))
	Ir = *(*int64)(unsafe.Add(a, uint32(kG)+16))
	if Iq&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(Ir^-1) == 0 {
		goto bb
	}
eb:
	BV = *(*int32)(unsafe.Add(a, _consts[8]))
	BW = 1
	*(*uint8)(unsafe.Add(a, uint32(BV+int32(uint32(c)>>9)))) = uint8(BW)
bb:
	BX = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+1232)) = uint8(BX)
	*(*int64)(unsafe.Add(a, uint32(d)+1224)) = 0
	BY = 0
	kH = *(*int32)(unsafe.Add(a, _consts[7]))
	if kH == BY {
		goto bc
	}
	if uint32(c) < uint32(kH) {
		goto ec
	}
	BZ = *(*int32)(unsafe.Add(a, _consts[9]))
	kI = int32(uint32(c) >> 5)
	kJ = BZ + kI&134217472 + kI&224
	Is = *(*int64)(unsafe.Add(a, uint32(kJ)))
	It = *(*int64)(unsafe.Add(a, uint32(kJ)+16))
	if Is&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(It^-1) == 0 {
		goto bc
	}
ec:
	B0 = *(*int32)(unsafe.Add(a, _consts[8]))
	B1 = 1
	*(*uint8)(unsafe.Add(a, uint32(B0+int32(uint32(c)>>9)))) = uint8(B1)
bc:
	B2 = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+1216)) = uint8(B2)
	*(*int64)(unsafe.Add(a, uint32(d)+1208)) = 0
	B3 = 0
	kK = *(*int32)(unsafe.Add(a, _consts[7]))
	if kK == B3 {
		goto bd
	}
	if uint32(c) < uint32(kK) {
		goto ed
	}
	B4 = *(*int32)(unsafe.Add(a, _consts[9]))
	kL = int32(uint32(c) >> 5)
	kM = B4 + kL&134217472 + kL&224
	Iu = *(*int64)(unsafe.Add(a, uint32(kM)))
	Iv = *(*int64)(unsafe.Add(a, uint32(kM)+16))
	if Iu&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(Iv^-1) == 0 {
		goto bd
	}
ed:
	B5 = *(*int32)(unsafe.Add(a, _consts[8]))
	B6 = 1
	*(*uint8)(unsafe.Add(a, uint32(B5+int32(uint32(c)>>9)))) = uint8(B6)
bd:
	at = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+1520)) = uint8(at)
	z = 0
	*(*int64)(unsafe.Add(a, uint32(d)+1512)) = z
	kN = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+1328)) = uint8(kN)
	*(*int64)(unsafe.Add(a, uint32(d)+1320)) = z
	*(*uint8)(unsafe.Add(a, uint32(d)+1248)) = uint8(kN)
	*(*int64)(unsafe.Add(a, uint32(d)+1240)) = z
	*(*uint8)(unsafe.Add(a, uint32(d)+1440)) = uint8(at)
	*(*int64)(unsafe.Add(a, uint32(d)+1432)) = z
	*(*uint8)(unsafe.Add(a, uint32(d)+1424)) = uint8(at)
	*(*int64)(unsafe.Add(a, uint32(d)+1416)) = -4616189618054758400
	*(*uint8)(unsafe.Add(a, uint32(d)+1408)) = uint8(at)
	*(*int64)(unsafe.Add(a, uint32(d)+1400)) = z
	B7 = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+1264)) = uint8(B7)
	*(*int64)(unsafe.Add(a, uint32(d)+1256)) = z
	B8 = 0
	kO = *(*int32)(unsafe.Add(a, _consts[7]))
	if kO == B8 {
		goto be
	}
	if uint32(c) < uint32(kO) {
		goto ee
	}
	B9 = *(*int32)(unsafe.Add(a, _consts[9]))
	kP = int32(uint32(c) >> 5)
	kQ = B9 + kP&134217472 + kP&224
	Iw = *(*int64)(unsafe.Add(a, uint32(kQ)))
	Ix = *(*int64)(unsafe.Add(a, uint32(kQ)+16))
	if Iw&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(Ix^-1) == 0 {
		goto be
	}
ee:
	Ca = *(*int32)(unsafe.Add(a, _consts[8]))
	Cb = 1
	*(*uint8)(unsafe.Add(a, uint32(Ca+int32(uint32(c)>>9)))) = uint8(Cb)
be:
	Cc = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+1344)) = uint8(Cc)
	*(*int64)(unsafe.Add(a, uint32(d)+1336)) = 0
	Cd = 0
	kR = *(*int32)(unsafe.Add(a, _consts[7]))
	if kR == Cd {
		goto bf
	}
	if uint32(c) < uint32(kR) {
		goto ef
	}
	Ce = *(*int32)(unsafe.Add(a, _consts[9]))
	kS = int32(uint32(c) >> 5)
	kT = Ce + kS&134217472 + kS&224
	Iy = *(*int64)(unsafe.Add(a, uint32(kT)))
	Iz = *(*int64)(unsafe.Add(a, uint32(kT)+16))
	if Iy&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(Iz^-1) == 0 {
		goto bf
	}
ef:
	Cf = *(*int32)(unsafe.Add(a, _consts[8]))
	Cg = 1
	*(*uint8)(unsafe.Add(a, uint32(Cf+int32(uint32(c)>>9)))) = uint8(Cg)
bf:
	Ch = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+1200)) = uint8(Ch)
	*(*int64)(unsafe.Add(a, uint32(d)+1192)) = 0
	kU = 0
	kV = Fn1738(m, kU, 6)
	a = m.M
	Ci = *(*int32)(unsafe.Add(a, _consts[5]))
	kW = kV + Ci
	*(*int32)(unsafe.Add(a, uint32(kW)+4)) = kU
	*(*int32)(unsafe.Add(a, uint32(kW))) = e + 215
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = 6
	pa = base.F64_convert_i32_u(kV)
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = pa
	Cj = 0
	kX = Fn1738(m, Cj, 6)
	a = m.M
	Ck = *(*int32)(unsafe.Add(a, _consts[5]))
	kY = kX + Ck
	*(*int32)(unsafe.Add(a, uint32(kY)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(kY))) = e + 216
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = 6
	pb = base.F64_convert_i32_u(kX)
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = pb
	Cl = 0
	kZ = Fn1738(m, Cl, 6)
	a = m.M
	Cm = *(*int32)(unsafe.Add(a, _consts[5]))
	k0 = kZ + Cm
	*(*int32)(unsafe.Add(a, uint32(k0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(k0))) = e + 217
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = 6
	pc = base.F64_convert_i32_u(kZ)
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = pc
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1472)))
	pd = *(*float64)(unsafe.Add(a, uint32(d)+1464))
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = pd
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = base.I64_extend_i32_u(k1) & 255
	Cn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1456)))
	JZ = *(*float64)(unsafe.Add(a, uint32(d)+1448))
	Co = 0
	k2 = Fn1738(m, Co, 6)
	a = m.M
	Cp = *(*int32)(unsafe.Add(a, _consts[5]))
	k3 = k2 + Cp
	*(*int32)(unsafe.Add(a, uint32(k3)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(k3))) = e + 218
	Cq = 0
	k4 = Fn1738(m, Cq, 6)
	a = m.M
	Cr = *(*int32)(unsafe.Add(a, _consts[5]))
	k5 = k4 + Cr
	*(*int32)(unsafe.Add(a, uint32(k5)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(k5))) = e + 219
	k6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1120)))
	pe = *(*float64)(unsafe.Add(a, uint32(d)+1112))
	Cs = 0
	k7 = Fn1738(m, Cs, 6)
	a = m.M
	Ct = *(*int32)(unsafe.Add(a, _consts[5]))
	k8 = k7 + Ct
	*(*int32)(unsafe.Add(a, uint32(k8)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(k8))) = e + 220
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1120)))
	aT = *(*float64)(unsafe.Add(a, uint32(d)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = base.I64_extend_i32_u(au) & 255
	Cu = 0
	k9 = Fn1738(m, Cu, 6)
	a = m.M
	Cv = *(*int32)(unsafe.Add(a, _consts[5]))
	la = k9 + Cv
	*(*int32)(unsafe.Add(a, uint32(la)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(la))) = e + 222
	Cw = 0
	lb = Fn1738(m, Cw, 6)
	a = m.M
	Cx = *(*int32)(unsafe.Add(a, _consts[5]))
	lc = lb + Cx
	*(*int32)(unsafe.Add(a, uint32(lc)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(lc))) = e + 223
	Cy = 0
	ld = Fn1738(m, Cy, 6)
	a = m.M
	Cz = *(*int32)(unsafe.Add(a, _consts[5]))
	le = ld + Cz
	*(*int32)(unsafe.Add(a, uint32(le)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(le))) = e + 224
	CA = 0
	lf = Fn1738(m, CA, 6)
	a = m.M
	CB = *(*int32)(unsafe.Add(a, _consts[5]))
	lg = lf + CB
	*(*int32)(unsafe.Add(a, uint32(lg)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(lg))) = e + 225
	CC = 0
	lh = Fn1738(m, CC, 6)
	a = m.M
	CD = *(*int32)(unsafe.Add(a, _consts[5]))
	li = lh + CD
	*(*int32)(unsafe.Add(a, uint32(li)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(li))) = e + 226
	CE = 0
	lj = Fn1738(m, CE, 6)
	a = m.M
	CF = *(*int32)(unsafe.Add(a, _consts[5]))
	lk = lj + CF
	*(*int32)(unsafe.Add(a, uint32(lk)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(lk))) = e + 209
	CG = 0
	ll = Fn1738(m, CG, 6)
	a = m.M
	CH = *(*int32)(unsafe.Add(a, _consts[5]))
	lm = ll + CH
	*(*int32)(unsafe.Add(a, uint32(lm)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(lm))) = e + 227
	CI = 0
	ln = Fn1738(m, CI, 6)
	a = m.M
	CJ = *(*int32)(unsafe.Add(a, _consts[5]))
	lo = ln + CJ
	*(*int32)(unsafe.Add(a, uint32(lo)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(lo))) = e + 228
	CK = 0
	lp = Fn1738(m, CK, 6)
	a = m.M
	CL = *(*int32)(unsafe.Add(a, _consts[5]))
	lq = lp + CL
	*(*int32)(unsafe.Add(a, uint32(lq)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(lq))) = e + 229
	CM = 0
	lr = Fn1738(m, CM, 6)
	a = m.M
	CN = *(*int32)(unsafe.Add(a, _consts[5]))
	ls = lr + CN
	*(*int32)(unsafe.Add(a, uint32(ls)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(ls))) = e + 230
	lt = b + 2944
	CO = 24
	lu = int32(*(*uint8)(unsafe.Add(a, _consts[128])))
	lv = int32(*(*uint16)(unsafe.Add(a, uint32(lu<<1)+uint32(_consts[1]))))
	bz = lu * 12
	av = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[2])))
	CP = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[3])))
	if uint32(CP) <= uint32(av) {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[2]))) = av + lv
	CQ = *(*int32)(unsafe.Add(a, _consts[4]))
	CR = 7
	*(*uint8)(unsafe.Add(a, uint32(CQ+int32(uint32(av)>>4)))) = uint8(CR)
	aw = av
eh:
	*(*int64)(unsafe.Add(a, uint32(lt)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(lt))) = base.F64_convert_i32_u(aw)
	CT = 0
	CU = *(*int32)(unsafe.Add(a, _consts[5]))
	ax = CU + aw
	*(*uint16)(unsafe.Add(a, uint32(ax)+2)) = uint16(CO)
	*(*uint16)(unsafe.Add(a, uint32(ax))) = uint16(CT)
	*(*int64)(unsafe.Add(a, uint32(ax)+4)) = 65536
	lw = aw + 16
	lx = 2147483647
	if uint32(lw) < uint32(lx) {
		goto ei
	}
	ly = lx
ej:
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = ly
	J0 = *(*float64)(unsafe.Add(a, uint32(b)+2944))
	f = h + base.I32_trunc_sat_f64_u(J0)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = pb
	J = 6
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(J)
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = pa
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = pc
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = pd
	ay = 1542
	*(*uint16)(unsafe.Add(a, uint32(f)+17)) = uint16(ay)
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = JZ
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(k1)
	*(*float64)(unsafe.Add(a, uint32(f)+64)) = base.F64_convert_i32_u(k2)
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(Cn)
	*(*float64)(unsafe.Add(a, uint32(f)+72)) = base.F64_convert_i32_u(k4)
	*(*float64)(unsafe.Add(a, uint32(f)+80)) = pe
	*(*uint16)(unsafe.Add(a, uint32(f)+21)) = uint16(ay)
	*(*float64)(unsafe.Add(a, uint32(f)+96)) = pe
	*(*uint8)(unsafe.Add(a, uint32(f)+23)) = uint8(k6)
	*(*float64)(unsafe.Add(a, uint32(f)+104)) = base.F64_convert_i32_u(k7)
	*(*uint8)(unsafe.Add(a, uint32(f)+88)) = uint8(k6)
	*(*float64)(unsafe.Add(a, uint32(f)+112)) = aT
	*(*uint8)(unsafe.Add(a, uint32(f)+89)) = uint8(J)
	*(*float64)(unsafe.Add(a, uint32(f)+120)) = aT
	*(*uint8)(unsafe.Add(a, uint32(f)+90)) = uint8(au)
	*(*float64)(unsafe.Add(a, uint32(f)+128)) = aT
	*(*uint8)(unsafe.Add(a, uint32(f)+91)) = uint8(au)
	*(*uint8)(unsafe.Add(a, uint32(f)+92)) = uint8(au)
	*(*float64)(unsafe.Add(a, uint32(f)+136)) = base.F64_convert_i32_u(k9)
	*(*float64)(unsafe.Add(a, uint32(f)+144)) = base.F64_convert_i32_u(lb)
	*(*uint16)(unsafe.Add(a, uint32(f)+93)) = uint16(ay)
	*(*float64)(unsafe.Add(a, uint32(f)+168)) = base.F64_convert_i32_u(lf)
	*(*float64)(unsafe.Add(a, uint32(f)+152)) = base.F64_convert_i32_u(ld)
	*(*uint8)(unsafe.Add(a, uint32(f)+95)) = uint8(J)
	*(*float64)(unsafe.Add(a, uint32(f)+176)) = base.F64_convert_i32_u(lh)
	pf = base.F64_convert_i32_u(lj)
	*(*float64)(unsafe.Add(a, uint32(f)+184)) = pf
	*(*int32)(unsafe.Add(a, uint32(f)+160)) = 101058054
	*(*float64)(unsafe.Add(a, uint32(f)+192)) = pf
	*(*float64)(unsafe.Add(a, uint32(f)+200)) = base.F64_convert_i32_u(ll)
	*(*uint8)(unsafe.Add(a, uint32(f)+164)) = uint8(J)
	*(*float64)(unsafe.Add(a, uint32(f)+208)) = base.F64_convert_i32_u(ln)
	*(*uint16)(unsafe.Add(a, uint32(f)+165)) = uint16(ay)
	*(*uint8)(unsafe.Add(a, uint32(f)+167)) = uint8(J)
	*(*float64)(unsafe.Add(a, uint32(f)+216)) = base.F64_convert_i32_u(lp)
	*(*float64)(unsafe.Add(a, uint32(f)+224)) = base.F64_convert_i32_u(lr)
	CV = 24
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(CV)
	lz = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[129])))
	if lz != 0 {
		goto ek
	}
	CW = 0
	CX = m.G0
	r = CX - 32
	m.G0 = r
	CY = *(*int32)(unsafe.Add(a, _consts[5]))
	K = *(*int32)(unsafe.Add(a, uint32(CY)+uint32(_consts[130])))
	bA = Fn1828(m, K, K)
	a = m.M
	lA = K << 3
	if lA == CW {
		goto el
	}
	bB = *(*int32)(unsafe.Add(a, _consts[5]))
	CZ = *(*int32)(unsafe.Add(a, uint32(bB+bA)+4))
	base.MemoryCopy(m, bB+CZ, bB+93120, lA)
el:
	if K < 1 {
		goto em
	}
	C0 = 0
	C1 = *(*int32)(unsafe.Add(a, _consts[5]))
	bC = 93120
	bD = C0
	bE = C1
en:
	oP = *(*int64)(unsafe.Add(a, uint32(bE+bC)))
	if oP&-8796093022208 != -1618481116086272 {
		lB = bE
		goto eo
	}
	C2 = Fn1837(m, base.I32_wrap_i64(oP))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(r)+16)) = base.F64_convert_i32_u(C2)
	oQ = 72
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = oQ
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = oQ
	IA = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(r))) = IA
	Fn1834(m, bA, bD, r)
	a = m.M
	C3 = *(*int32)(unsafe.Add(a, _consts[5]))
	lB = C3
eo:
	lC = bD + 1
	if K != lC {
		bC = bC + 8
		bD = lC
		bE = lB
		goto en
	}
em:
	m.G0 = r + 32
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = base.F64_convert_i32_u(bA)
	oR = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = oR
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = oR
	IB = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = IB
	IC = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = IC
	ID = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ID
	Fn721(m, b+5152, b+144, 1057008, b+128)
	a = m.M
	C4 = m.ExcPending
	if C4 != 0 {
		goto a
	}
ep:
	J1 = *(*float64)(unsafe.Add(a, uint32(b)+2944))
	oS = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*uint8)(unsafe.Add(a, uint32(d)+2000)) = uint8(oS)
	*(*float64)(unsafe.Add(a, uint32(d)+1992)) = J1
	if uint32(base.I32_wrap_i64(oS)) < 3 {
		goto ab
	}
	C5 = 0
	lD = *(*int32)(unsafe.Add(a, _consts[7]))
	if lD == C5 {
		goto ab
	}
	if uint32(c) < uint32(lD) {
		goto eq
	}
	C6 = *(*int32)(unsafe.Add(a, _consts[9]))
	lE = int32(uint32(c) >> 5)
	lF = C6 + lE&134217472 + lE&224
	IE = *(*int64)(unsafe.Add(a, uint32(lF)))
	IF = *(*int64)(unsafe.Add(a, uint32(lF)+16))
	if IE&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(IF^-1) == 0 {
		goto ab
	}
eq:
	C7 = *(*int32)(unsafe.Add(a, _consts[8]))
	C8 = 1
	*(*uint8)(unsafe.Add(a, uint32(C7+int32(uint32(c)>>9)))) = uint8(C8)
ab:
	C9 = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+1504)) = uint8(C9)
	*(*int64)(unsafe.Add(a, uint32(d)+1496)) = 0
	Da = 0
	lG = *(*int32)(unsafe.Add(a, _consts[7]))
	if lG == Da {
		goto bg
	}
	if uint32(c) < uint32(lG) {
		goto er
	}
	Db = *(*int32)(unsafe.Add(a, _consts[9]))
	lH = int32(uint32(c) >> 5)
	lI = Db + lH&134217472 + lH&224
	IG = *(*int64)(unsafe.Add(a, uint32(lI)))
	IH = *(*int64)(unsafe.Add(a, uint32(lI)+16))
	if IG&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(IH^-1) == 0 {
		goto bg
	}
er:
	Dc = *(*int32)(unsafe.Add(a, _consts[8]))
	Dd = 1
	*(*uint8)(unsafe.Add(a, uint32(Dc+int32(uint32(c)>>9)))) = uint8(Dd)
bg:
	De = 0
	lJ = Fn1738(m, De, 6)
	a = m.M
	Df = *(*int32)(unsafe.Add(a, _consts[5]))
	lK = lJ + Df
	*(*int32)(unsafe.Add(a, uint32(lK)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(lK))) = e + 231
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = 6
	pg = base.F64_convert_i32_u(lJ)
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = pg
	Dg = 0
	lL = Fn1738(m, Dg, 6)
	a = m.M
	Dh = *(*int32)(unsafe.Add(a, _consts[5]))
	lM = lL + Dh
	*(*int32)(unsafe.Add(a, uint32(lM)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(lM))) = e + 232
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = 6
	ph = base.F64_convert_i32_u(lL)
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = ph
	lN = b + 2992
	Di = 2
	lO = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	lP = int32(*(*uint16)(unsafe.Add(a, uint32(lO<<1)+uint32(_consts[1]))))
	bF = lO * 12
	az = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[2])))
	Dj = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[3])))
	if uint32(Dj) <= uint32(az) {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[2]))) = az + lP
	Dk = *(*int32)(unsafe.Add(a, _consts[4]))
	Dl = 7
	*(*uint8)(unsafe.Add(a, uint32(Dk+int32(uint32(az)>>4)))) = uint8(Dl)
	aA = az
et:
	*(*int64)(unsafe.Add(a, uint32(lN)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(lN))) = base.F64_convert_i32_u(aA)
	Dn = 0
	Do = *(*int32)(unsafe.Add(a, _consts[5]))
	aB = Do + aA
	*(*uint16)(unsafe.Add(a, uint32(aB)+2)) = uint16(Di)
	*(*uint16)(unsafe.Add(a, uint32(aB))) = uint16(Dn)
	*(*int64)(unsafe.Add(a, uint32(aB)+4)) = 65536
	lQ = aA + 16
	lR = 2147483647
	if uint32(lQ) < uint32(lR) {
		goto eu
	}
	lS = lR
ev:
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = lS
	pi = *(*float64)(unsafe.Add(a, uint32(b)+2992))
	L = h + base.I32_trunc_sat_f64_u(pi)
	Dp = 1542
	*(*uint16)(unsafe.Add(a, uint32(L)+16)) = uint16(Dp)
	*(*float64)(unsafe.Add(a, uint32(L)+32)) = ph
	*(*float64)(unsafe.Add(a, uint32(L)+24)) = pg
	Dq = 2
	*(*uint16)(unsafe.Add(a, uint32(L))) = uint16(Dq)
	lT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[131])))
	if lT != 0 {
		goto ew
	}
	Dr = 0
	Ds = m.G0
	s = Ds - 32
	m.G0 = s
	Dt = *(*int32)(unsafe.Add(a, _consts[5]))
	N = *(*int32)(unsafe.Add(a, uint32(Dt)+uint32(_consts[132])))
	bG = Fn1828(m, N, N)
	a = m.M
	lU = N << 3
	if lU == Dr {
		goto ex
	}
	bH = *(*int32)(unsafe.Add(a, _consts[5]))
	Du = *(*int32)(unsafe.Add(a, uint32(bH+bG)+4))
	base.MemoryCopy(m, bH+Du, bH+93352, lU)
ex:
	if N < 1 {
		goto ey
	}
	Dv = 0
	Dw = *(*int32)(unsafe.Add(a, _consts[5]))
	bI = 93352
	bJ = Dv
	bK = Dw
ez:
	oT = *(*int64)(unsafe.Add(a, uint32(bK+bI)))
	if oT&-8796093022208 != -1618481116086272 {
		lV = bK
		goto eA
	}
	Dx = Fn1837(m, base.I32_wrap_i64(oT))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(s)+16)) = base.F64_convert_i32_u(Dx)
	oU = 72
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = oU
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = oU
	II = *(*int64)(unsafe.Add(a, uint32(s)+16))
	*(*int64)(unsafe.Add(a, uint32(s))) = II
	Fn1834(m, bG, bJ, s)
	a = m.M
	Dy = *(*int32)(unsafe.Add(a, _consts[5]))
	lV = Dy
eA:
	lW = bJ + 1
	if N != lW {
		bI = bI + 8
		bJ = lW
		bK = lV
		goto ez
	}
ey:
	m.G0 = s + 32
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_u(bG)
	oV = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = oV
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = oV
	IJ = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = IJ
	IK = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = IK
	IL = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = IL
	Fn721(m, b+5152, b+112, 1057080, b+96)
	a = m.M
	Dz = m.ExcPending
	if Dz != 0 {
		goto a
	}
eB:
	oW = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*uint8)(unsafe.Add(a, uint32(d)+2016)) = uint8(oW)
	*(*float64)(unsafe.Add(a, uint32(d)+2008)) = pi
	if uint32(base.I32_wrap_i64(oW)) < 3 {
		goto ac
	}
	DA = 0
	lX = *(*int32)(unsafe.Add(a, _consts[7]))
	if lX == DA {
		goto ac
	}
	if uint32(c) < uint32(lX) {
		goto eC
	}
	DB = *(*int32)(unsafe.Add(a, _consts[9]))
	lY = int32(uint32(c) >> 5)
	lZ = DB + lY&134217472 + lY&224
	IM = *(*int64)(unsafe.Add(a, uint32(lZ)))
	IN = *(*int64)(unsafe.Add(a, uint32(lZ)+16))
	if IM&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(IN^-1) == 0 {
		goto ac
	}
eC:
	DC = *(*int32)(unsafe.Add(a, _consts[8]))
	DD = 1
	*(*uint8)(unsafe.Add(a, uint32(DC+int32(uint32(c)>>9)))) = uint8(DD)
ac:
	DE = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+1648)) = uint8(DE)
	oX = 0
	*(*int64)(unsafe.Add(a, uint32(d)+1640)) = oX
	DF = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+608)) = uint8(DF)
	*(*int64)(unsafe.Add(a, uint32(d)+600)) = oX
	DG = 0
	l4 = *(*int32)(unsafe.Add(a, _consts[7]))
	if l4 == DG {
		goto bh
	}
	if uint32(c) < uint32(l4) {
		goto eD
	}
	DH = *(*int32)(unsafe.Add(a, _consts[9]))
	l5 = int32(uint32(c) >> 5)
	l6 = DH + l5&134217472 + l5&224
	IO = *(*int64)(unsafe.Add(a, uint32(l6)))
	IP = *(*int64)(unsafe.Add(a, uint32(l6)+16))
	if IO&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(IP^-1) == 0 {
		goto bh
	}
eD:
	DI = *(*int32)(unsafe.Add(a, _consts[8]))
	DJ = 1
	*(*uint8)(unsafe.Add(a, uint32(DI+int32(uint32(c)>>9)))) = uint8(DJ)
bh:
	DK = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+2064)) = uint8(DK)
	oY = 0
	*(*int64)(unsafe.Add(a, uint32(d)+2056)) = oY
	DL = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+2048)) = uint8(DL)
	*(*int64)(unsafe.Add(a, uint32(d)+2040)) = oY
	IQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = IQ
	IR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = IR
	DM = 0
	l7 = Fn1738(m, DM, 6)
	a = m.M
	DN = *(*int32)(unsafe.Add(a, _consts[5]))
	l8 = l7 + DN
	*(*int32)(unsafe.Add(a, uint32(l8)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l8))) = e + 313
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = base.F64_convert_i32_u(l7)
	DO = *(*int32)(unsafe.Add(a, uint32(b)+3080))
	if DO == 0 {
		goto eE
	}
	IS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = IS
	IT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = IT
	IU = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = IU
	IV = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = IV
	Fn529(m, b+5152, b+80, 93368, b+64, 1251120, 1)
	a = m.M
	DP = m.ExcPending
	if DP != 0 {
		goto a
	}
	IW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = IW
	IX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = IX
	IY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = IY
	IZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = IZ
	DQ = 0
	l9 = Fn1738(m, DQ, 6)
	a = m.M
	DR = *(*int32)(unsafe.Add(a, _consts[5]))
	ma = l9 + DR
	*(*int32)(unsafe.Add(a, uint32(ma)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(ma))) = e + 314
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = base.F64_convert_i32_u(l9)
	DS = *(*int32)(unsafe.Add(a, uint32(b)+3080))
	if DS == 0 {
		goto eF
	}
	I0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = I0
	I1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = I1
	I2 = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = I2
	I3 = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I3
	Fn529(m, b+5152, b+48, 99536, b+32, 1251192, 1)
	a = m.M
	DT = m.ExcPending
	if DT != 0 {
		goto a
	}
	I4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = I4
	I5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = I5
	DU = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if DU == 0 {
		goto eG
	}
	oZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = oZ
	o0 = 4679562169744883712
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = o0
	I6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	I7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = oZ
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I7
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I6
	Fn529(m, b+5152, b+16, 70208, b, 1251264, 1)
	a = m.M
	DV = m.ExcPending
	if DV == 0 {
		o1 = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o1
		*(*int64)(unsafe.Add(a, uint32(l0))) = o1
		m.G0 = b + 5168
		return
	}
a:
	return
bi:
	pp = Fn1760(m, bU, 37)
	a = m.M
	c = pp
	goto bj
ct:
	wx = Fn1760(m, g8, 7)
	a = m.M
	R = wx
	goto cu
cv:
	hb = g9
	goto cw
cy:
	wI = Fn1760(m, hg, 7)
	a = m.M
	U = wI
	goto cz
cA:
	hj = hh
	goto cB
cO:
	xC = Fn1760(m, hM, 7)
	a = m.M
	X = xC
	goto cP
cQ:
	hP = hN
	goto cR
cS:
	*(*uint16)(unsafe.Add(a, uint32(u)+6)) = uint16(hQ)
	goto cX
c0:
	yi = Fn1760(m, ih, 7)
	a = m.M
	aa = yi
	goto c1
c2:
	ik = ii
	goto c3
c4:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(il)
	goto c9
eG:
	Fn1758(m, 42, 67216)
	a = m.M
	DZ = m.ExcPending
	if DZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
eF:
	Fn1758(m, 42, 67216)
	a = m.M
	DY = m.ExcPending
	if DY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
eE:
	Fn1758(m, 42, 67216)
	a = m.M
	DX = m.ExcPending
	if DX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
da:
	Fn1758(m, 42, 67216)
	a = m.M
	DW = m.ExcPending
	if DW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
db:
	yC = Fn1760(m, iq, 72)
	a = m.M
	D = yC
	goto dc
do:
	zz = Fn1760(m, i3, 72)
	a = m.M
	E = zz
	goto dp
dv:
	z3 = Fn1760(m, jn, 7)
	a = m.M
	ah = z3
	goto dw
dx:
	jq = jo
	goto dy
dB:
	Am = Fn1760(m, jH, 7)
	a = m.M
	ak = Am
	goto dC
dD:
	jK = jI
	goto dE
dF:
	*(*uint16)(unsafe.Add(a, uint32(v)+6)) = uint16(jL)
	goto dK
dM:
	AJ = Fn1760(m, jT, 7)
	a = m.M
	an = AJ
	goto dN
dO:
	jW = jU
	goto dP
dQ:
	*(*uint16)(unsafe.Add(a, uint32(G)+6)) = uint16(jX)
	goto dV
dX:
	bQ = *(*float64)(unsafe.Add(a, uint32(bu)))
	if bO&-129 == 67 {
		A1 = 0
		A2 = *(*int32)(unsafe.Add(a, _consts[5]))
		A3 = *(*int32)(unsafe.Add(a, uint32(A2+base.I32_trunc_sat_f64_u(bQ))))
		ap = base.B2i32(A3 != A1)
		goto Z
	}
	if bO == 4 {
		ap = base.F64_ne(bQ, float64(0))
		goto Z
	}
	ap = base.B2i32(base.I32_trunc_sat_f64_u(bQ) != 0)
	goto Z
d1:
	Bi = Fn1760(m, kf, ke)
	a = m.M
	ar = Bi
	goto d2
d5:
	JY = *(*float64)(unsafe.Add(a, uint32(km)))
	bw = base.I32_trunc_sat_f64_u(JY)
	if kn == bw {
		I = 1
		goto b
	}
	Bu = 0
	bx = *(*int32)(unsafe.Add(a, _consts[5]))
	by = bx + bw
	Bv = *(*int32)(unsafe.Add(a, uint32(by)))
	if Bv != ko {
		goto eH
	}
	if oO == 195 {
		goto eI
	}
	Bw = Fn1848(m, kn, bw, ko)
	a = m.M
	I = Bw
	goto b
eH:
	I = Bu
	goto b
eI:
	Ie = *(*int64)(unsafe.Add(a, uint32(by+4)))
	If = *(*int64)(unsafe.Add(a, uint32(bx)+uint32(_consts[28])))
	Ig = *(*int64)(unsafe.Add(a, uint32(by+4)))
	Ih = *(*int64)(unsafe.Add(a, uint32(bx)+uint32(_consts[28])))
	I = base.B2i32(Ie == If) & base.B2i32(Ig == Ih)
	goto b
eg:
	CS = Fn1760(m, lv, 7)
	a = m.M
	aw = CS
	goto eh
ei:
	ly = lw
	goto ej
ek:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(lz)
	goto ep
es:
	Dm = Fn1760(m, lP, 7)
	a = m.M
	aA = Dm
	goto et
eu:
	lS = lQ
	goto ev
ew:
	*(*uint16)(unsafe.Add(a, uint32(L)+6)) = uint16(lT)
	goto eB
}
func Fn295(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	a := m.M
	var fL, b, fM, fN, b1, fO, fP, d, b2, aD, fQ, fR, fS, b3, b4, b5 int32
	var b6, aE, fT, aF, aG, fU, fV, O, b7, b8, b9, aH, fW, aI, aJ, fX int32
	var fY, fZ, f0, f1, f2, P, aK, ca, cb, aL, f3, f4, f5, cc, f6, f7 int32
	var f8, f9, F, ab, cd, ga, Q, G, gb, l, ce, cf, gc, ac, R, H int32
	var gd, n, cg, ch, ge, ad, gf, o, gg, gh, gi, gj, gk, gl, gm, gn int32
	var gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, ci, gD int32
	var gE, aM, aN, aO, gF, cj, ae, aP, gG, gH, gI, gJ, S, aQ, gK, gL int32
	var af, ck, gM, aR, gN, gO, gP, ag, ah, gQ, gR, ai, gS, cl, gT, gU int32
	var gV, gW, cm, z, gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8 int32
	var cn, g9, ha, p, hb, hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm int32
	var hn, ho, hp, hq, hr, aS, hs, aT, ht, hu, hv, aj, hw, hx, I, hy int32
	var hz, e, co, aU, hA, hB, hC, cp, cq, cr, cs, aV, hD, aW, aX, hE int32
	var hF, J, ct, cu, cv, aY, hG, aZ, a0, hH, hI, hJ, hK, hL, hM, T int32
	var hN, cw, K, hO, hP, f, cx, a1, hQ, hR, hS, cy, cz, cA, cB, a2 int32
	var hT, a3, a4, hU, hV, U, hW, hX, hY, hZ, h0, cC, h1, h2, a5, a6 int32
	var a7, cD, cE, cF, a8, ak, h3, h4, h5, V, al, cG, h6, cH, h7, a9 int32
	var cI, cJ, h8, h9, cK, ia, cL, cM, cN, ba, ib, bb, bc, ic, id, W int32
	var ie, ig, bd, ih, ii, be, ij, ik, bf, il, im, bg, in, io, ip, iq int32
	var ir, is, it, iu, iv, bh, iw, ix, bi, iy, iz, iA, am, iB, iC, iD int32
	var iE, iF, iG, cO, iH, iI, cP, q, iJ, iK, iL, iM, iN, iO, iP, iQ int32
	var iR, iS, iT, iU, iV, iW, iX, iY, r, iZ, i0, i1, i2, i3, i4, i5 int32
	var i6, i7, i8, i9, ja, jb, jc, jd, je, jf, bj, bk, bl, jg, cQ, an int32
	var bm, jh, ji, jj, jk, X, jl, bn, jm, jn, bo, s, jo, bp, jp, jq int32
	var jr, ao, cR, g, js, jt, ju, jv, jw, jx, jy, jz, jA, jB, jC, jD int32
	var jE, jF, jG, jH, jI, jJ, jK, jL, jM, jN, jO, jP, jQ, jR, jS, jT int32
	var jU, jV, jW, jX, jY, bq, jZ, j0, cS, cT, cU, j1, cV, j2, j3, j4 int32
	var cW, j5, cX, j6, br, j7, j8, j9, ap, ka, bs, kb, kc, kd, aq, ke int32
	var kf, cY, cZ, kg, kh, bt, ki, kj, kk, bu, kl, km, kn, t, ko, kp int32
	var kq, kr, ks, kt, ku, kv, kw, kx, ky, kz, kA, kB, kC, kD, kE, kF int32
	var kG, kH, kI, kJ, c0, c1, c2, bv, ar, kK, kL, kM, Y, as, c3, kN int32
	var c4, kO, bw, c5, c6, kP, kQ, c7, kR, kS, kT, kU, bx, by, bz int32
	var c, c8, kV, kW, c9, A, da, db, kX, kY, kZ, dc, dd, de, k0, k1 int64
	var k2, k3, k4, k5, df, dg, dh, k6, k7, di, dj, k8, k9, dk, dl, la int64
	var lb, dm, lc, ld, bA, le, lf, lg, lh, li, dn, lj, lk, ll, do, lm int64
	var ln, lo, lp, lq, dp, lr, ls, lt, dq, lu, lv, lw, lx, ly, lz, lA int64
	var lB, bB, lC, lD, at, lE, lF, lG, lH, u, lI, lJ, lK, lL, lM, lN int64
	var lO, lP, lQ, lR, lS, lT, lU, lV, lW, lX, lY, lZ, ma, mb, dr, mc int64
	var md, ds, me, mf, dt, du, dv, mg, mh, mi, mj, mk, ml, dw, dx, mm int64
	var mn, mo, mp, mq, mr, dy, au, ms, mt, mu, dz, mv, mw, bC, Z, mx int64
	var my, mz, mA, mB, mC, mD, mE, mF, B, mG, mH, mI, mJ, mK, mL, mM int64
	var mN, mO, mP, mQ, mR, mS, mT, mU, mV, dA, dB, mW, dC, mX, mY, mZ int64
	var m0, m1, m2, m3, m4, m5, m6, m7, m8, m9, na, nb, nc, nd, ne, nf int64
	var v, ng, nh, ni, nj, nk, nl, nm, nn, no, np, dD, nq, nr, ns, nt int64
	var nu, nv, nw, nx, ny, nz, nA, nB, bD, nC, nD, nE, nF, nG, nH, nI int64
	var dE, nJ, nK, bE, dF, dG, dH, dI, nL, nM, nN, nO, nP, nQ, nR, nS int64
	var dJ, C, dK, dL, nT, nU, nV, nW, nX, dM, nY, nZ, n0, n1, n2, n3 int64
	var dN, n4, n5, dO, n6, n7, n8, dP, D, dQ, dR, n9, oa, ob, oc, od int64
	var dS, oe, of, og, oh, oi, oj, w, ok, ol, om, on, oo, op, oq, or int64
	var os, ot, ou, ov, ow, ox, oy, oz, oA, oB, oC, oD, oE, oF, dT, dU int64
	var dV, dW, dX, av, dY, x, dZ, oG, oH, oI, oJ, oK, d0, oL, oM, oN int64
	var oO, oP, oQ, d1, d2, d3, d4, d5, oR, d6, oS, oT, d7, oU, oV, d8 int64
	var d9, oW, oX, ea, oY, eb, ec, oZ, o0, o1, o2, o3, o4, ed, ee, o5 int64
	var o6, o7, o8, o9, pa, ef, eg, pb, pc, pd, pe, pf, pg, eh, ei, ph int64
	var pi, ej, pj, ek, el, pk, pl, pm, pn, po, pp, em, en, pq, pr, eo int64
	var ep, h, ps, pt, pu, pv, eq, pw, px, py, pz, pA, pB, pC, pD, pE int64
	var pF, pG, pH, pI, pJ, pK, pL, pM, er, L, pN, pO, pP, pQ, bF, pR int64
	var pS, pT, bG, pU, pV, bH, bI, es, pW, pX, et, pY, pZ, p0, p1, p2 int64
	var p3, p4, p5, p6, p7, p8, p9, y, qa, qb, qc, qd, qe, qf, qg, qh int64
	var qi, qj, eu, qk, ql, qm, qn, qo, qp, qq, qr, qs, qt, aw, qu, N int64
	var bJ, qv, qw, qx, qy, qz, qA, qB, qC, qD, qE, ax, qF, qG, qH, qI int64
	var qJ, qK, qL, qM, ev, ew, ex, qN, qO, ey, qP, qQ, ez, qR, qS, eA int64
	var eB, qT, qU, qV, qW, eC, qX, qY, ay, qZ, q0, q1, eD, q2, q3, bK int64
	var aa, eE, eF, eG, q4, q5, eH, q6, q7, eI, q8, q9, eJ, ra, rb, eK int64
	var rc, rd, re, rf, rg, rh, i, eL, ri, rj, rk, rl, rm, rn, ro, rp int64
	var rq, rr, eM, eN, az, rs, rt, ru, eO, rv, rw, bL, rx, ry, rz, rA int64
	var rB, rC, eP, eQ, rD, rE, bM, rF, rG, rH, rI, rJ, rK, eR, eS, rL int64
	var rM, rN, rO, rP, rQ, eT, eU, rR, rS, rT, rU, rV, rW, eV, eW, rX int64
	var rY, eX, eY, eZ, rZ, r0, r1, e0, r2, r3, e1, r4, r5, e2, e3, r6 int64
	var r7, e4, r8, r9, sa, sb, sc, sd, se, sf, aA, sg, sh, si, sj, sk int64
	var sl, sm, sn, so, sp, sq, sr, ss, st, su, sv, sw, bN, bO, sx, sy int64
	var sz, sA, sB, sC, e5, e6, e7, e8, e9, aB, fa, fb, sD, sE, sF, sG int64
	var sH, sI, sJ, sK, sL, fc, sM, sN, sO, sP, sQ, sR, sS, sT, sU, fd int64
	var fe, sV, sW, sX, sY int64
	var sZ, s0, s1, s2, s3, s4, bP, bQ, ff, s5, s6, s7, s8, s9, ta, tb float64
	var tc, td, te, fg, tf, tg, th, ti, fh, fi, fj, fk, bR, E, tj, tk float64
	var tl, tm, tn, to, tp, fl, fm, fn, fo, fp, fq, bS, tq, tr, ts, tt float64
	var tu, tv, tw, tx, fr, bT, ty, j, tz, tA, tB, tC, tD, tE, fs, ft float64
	var fu, fv, bU, tF, tG, tH, tI, tJ, tK, bV, bW, tL, tM, tN, tO, fw float64
	var fx, fy, fz, fA, bX, bY, tP, tQ, tR, tS, fB, fC, fD, fE, bZ, tT float64
	var fF, fG, fH, fI, b0, fJ, fK, tU, tV, tW, tX, tY, aC, tZ, t0, k float64
	var t1, t2 float64
	_ = gS
	fL = m.G0
	b = fL - 6912
	m.G0 = b
	if 33030144 <= uint32(b+4848) {
		goto W
	}
	fM = *(*int32)(unsafe.Add(a, _consts[10]))
	if uint32(fM-(b+4848)) < 131073 {
		goto W
	}
	Fn390(m, b+4848)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
W:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = c
	c8 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	b1 = base.I32_wrap_i64(c8)
	switch b1 {
	case 0:
		goto aJ
	case 1:
		goto aK
	case 2:
		goto aL
	case 3, 4, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66:
		goto aM
	case 5:
		goto aN
	case 6:
		goto aO
	case 33:
		goto aP
	case 67:
		goto X
	default:
	}
	if b1 == 195 {
		goto X
	}
aM:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = 4665148671816368128
b:
	dc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = dc
	b4 = b + 3488
	b5 = 2584
	b6 = 9
	de = *(*int64)(unsafe.Add(a, uint32(b4)+8))
	if de&-129 == 67 {
		goto aQ
	}
	O = 0
g:
	if O != 0 {
		goto aR
	}
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = k4
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = k5
	b7 = b + 3472
	b8 = 67616
	b9 = 7
	df = *(*int64)(unsafe.Add(a, uint32(b7)+8))
	if df&-129 == 67 {
		goto aS
	}
	P = 0
h:
	if P == 0 {
		goto aT
	}
aR:
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l5))) = 0
aU:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = 4607182418800017408
Y:
	qD = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = qD
	qE = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = qE
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = ax
	qF = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = qF
	qG = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = qG
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ax
	qH = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = qH
	qI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = qI
	Fn1159(m, b+6896, b+1104, b+1088, b+1072)
	a = m.M
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	qJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(l9)+8)) = qJ
	qK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(l9))) = qK
	qL = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = qL
	qM = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = qM
	cQ = b + 1056
	an = 0
	ev = *(*int64)(unsafe.Add(a, uint32(cQ)+8))
	if ev&-129 == 67 {
		goto aV
	}
	X = 0
i:
	if X == 0 {
		goto aW
	}
	ew = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = ew
	ex = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ex
	qN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = qN
	qO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = qO
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ex
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ew
	Fn293(m, b+4768, b, b+1040, b+1024)
	a = m.M
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[141])))
	if bn < 6 {
		goto u
	}
	tN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	if base.B2i32(bn == 7)&base.B2i32(base.I32_trunc_sat_f64_u(tN) == 0) != 0 {
		goto u
	}
	if bn|128 == 195 {
		goto u
	}
	ey = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = ey
	qP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = qP
	qQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = qQ
	ez = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ey
	Fn795(m, b+4752, b+1008, b+992)
	a = m.M
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
aX:
	eA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = eA
	eB = 4679405489337925632
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = eA
	qT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = qT
	qU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = qU
	Fn740(m, b+4784, b+976, b+960)
	a = m.M
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
aY:
	bo = *(*int32)(unsafe.Add(a, _consts[5]))
	s = bo + l2
	eC = int64(*(*uint8)(unsafe.Add(a, uint32(s)+144)))
	tO = *(*float64)(unsafe.Add(a, uint32(s)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = tO
	qX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = qX
	qY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = qY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))) = 37
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = ay
	fw = base.F64_convert_i32_u(l2)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = fw
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = eC
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = eC
	qZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = qZ
	q0 = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = q0
	q1 = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = q1
	Fn1159(m, b+4240, b+944, b+928, b+912)
	a = m.M
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	eD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	if 1 < uint64(eD+-1) {
		goto aZ
	}
	fx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	fy = float64(0)
	if base.F64_gt(fx, fy)|base.F64_lt(fx, fy) == 1 {
		goto Z
	}
aa:
	eM = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	if eM != 0 {
		goto a0
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = 0
ab:
	sT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = sT
	sU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = sU
a1:
	kU = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if kU == 0 {
		goto a2
	}
	fd = 1
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = fd
	fe = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = fe
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fe
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fd
	sV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = sV
	sW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = sW
	bx = b + 16
	by = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	if by < 6 {
		goto ac
	}
	if by&2147483519 == 67 {
		goto ac
	}
	t2 = *(*float64)(unsafe.Add(a, uint32(bx)))
	if base.B2i32(by != 7)|base.B2i32(base.I32_trunc_sat_f64_u(t2) != 0) != 0 {
		bz = bx
		goto a3
	}
ac:
	bz = b
a3:
	sX = *(*int64)(unsafe.Add(a, uint32(bz)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = sX
	sY = *(*int64)(unsafe.Add(a, uint32(bz)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = sY
c:
	m.G0 = b + 6912
	return
a:
	return
X:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = 4642648265865560064
	goto b
aP:
	kV = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = kW
	fO = 0
	fP = m.G0
	d = fP - 48
	m.G0 = d
	b2 = *(*int32)(unsafe.Add(a, _consts[5]))
	sZ = *(*float64)(unsafe.Add(a, uint32(b+3504)))
	aD = b2 + base.I32_trunc_sat_f64_u(sZ)
	fQ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if fQ == fO {
		goto a4
	}
	fR = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	if fR != 0 {
		goto a5
	}
a4:
	c9 = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = c9
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = c9
j:
	db = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = db
	kX = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = kX
	b3 = base.I32_wrap_i64(db)
	if b3 == 33 {
		goto a6
	}
	if b3 != 6 {
		goto a7
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = 4665131079630323712
ad:
	m.G0 = d + 48
	goto b
aN:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = 4679384048861184000
	goto b
aO:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = 4665131079630323712
	goto b
aJ:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = 4657900691166068736
	goto b
aL:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = 4679382949349556224
	goto b
aK:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = 4658340495817179136
	goto b
a5:
	fS = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	A = *(*int64)(unsafe.Add(a, uint32(b2+fS)))
	if A == 0 {
		da = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = da
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = da
		goto j
	}
	if !(18444492273895866367 < uint64(A)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = A
		goto j
	}
	if A&4398046511104 != 0 {
		Fn1739(m, d+32, A)
		a = m.M
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(A)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(A))
	goto j
a7:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = 4665148671816368128
	goto ad
a6:
	kY = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = kZ
	Fn732(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = 195
	s0 = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(s0))
	goto ad
ae:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	if ca|128 != 195 {
		goto d
	}
	cb = *(*int32)(unsafe.Add(a, _consts[5]))
	s4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	aL = cb + base.I32_trunc_sat_f64_u(s4)
	f3 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if f3 != 6 {
		goto d
	}
	if ca != 195 {
		goto a8
	}
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+4)))
	cc = f4
a9:
	switch cc&65535 + -98 {
	case 0:
		goto ba
	default:
	case 12:
		goto bb
	case 13:
		goto bc
	case 17:
		goto bd
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = 0
	me = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = me
	mf = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = mf
	cj = b + 2976
	ae = 0
	dt = *(*int64)(unsafe.Add(a, uint32(cj)+8))
	if dt&-129 == 67 {
		goto be
	}
	S = 0
k:
	if S == 0 {
		goto bf
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = 4679405489337925632
bg:
	mq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = 37
	mr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = base.F64_convert_i32_u(l2)
	af = *(*int32)(unsafe.Add(a, _consts[5]))
	ck = af + l2
	dy = int64(*(*uint8)(unsafe.Add(a, uint32(ck)+144)))
	ti = *(*float64)(unsafe.Add(a, uint32(ck)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = ti
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = mq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = mr
	au = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = dy
	ms = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = ms
	mt = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = mt
	mu = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = mu
	Fn1159(m, b+3952, b+2896, b+2880, b+2864)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	dz = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	if 1 < uint64(dz+-1) {
		goto bh
	}
	fh = *(*float64)(unsafe.Add(a, uint32(b)+3952))
	fi = float64(0)
	if base.F64_gt(fh, fi)|base.F64_lt(fh, fi) == 1 {
		goto af
	}
ag:
	nF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = nF
	nG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = nG
	Fn288(m, b+4464, l2, b+2416)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	if aS == 33 {
		goto bi
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))) = 2
	hs = base.B2i32(aS == 6)
	if aS == 6 {
		goto bj
	}
	fm = float64(0)
bk:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = fm
	if hs == 0 {
		goto ah
	}
	nH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = nH
	nI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = nI
	Fn993(m, b+3856, b+2400)
	a = m.M
	dE = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	if 1 < uint64(dE+-1) {
		goto bl
	}
	fn = *(*float64)(unsafe.Add(a, uint32(b)+3856))
	fo = float64(0)
	if base.F64_gt(fn, fo)|base.F64_lt(fn, fo) == 1 {
		goto ai
	}
aj:
	pD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = pD
	pE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = pE
	pF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = pF
	pG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = pG
	Fn1170(m, b+6896, b+2304, b+2288)
	a = m.M
	it = m.ExcPending
	if it != 0 {
		goto a
	}
	pH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = pH
	pI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = pI
bm:
	pJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = pJ
	pK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = pK
bn:
	pL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = pL
	pM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(l5))) = pM
	er = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = er
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = 0
	iu = 0
	iv = *(*int32)(unsafe.Add(a, _consts[6]))
	bh = iu
	L = er
ak:
	pN = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = pN
	pO = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = pO
	Fn1168(m, l8, b+2176)
	a = m.M
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	pP = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = pP
	pQ = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = pQ
	Fn1867(m, b+6896, b+2160, 4384, 1066656)
	a = m.M
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = bF
	pR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = pR
	if 1 < uint64(bF+-1) {
		goto bo
	}
	fs = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	ft = float64(0)
	if base.F64_gt(fs, ft)|base.F64_lt(fs, ft) == 1 {
		N = L
		goto l
	}
al:
	pU = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = pU
	pV = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = pV
	Fn1867(m, b+6896, b+2128, 4392, 1066728)
	a = m.M
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = bI
	*(*int64)(unsafe.Add(a, uint32(l8)+8)) = bH
	*(*int64)(unsafe.Add(a, uint32(l8))) = bI
	es = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = es
	pW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = pW
	pX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = pX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = bH
	et = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))) = et
	tF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = base.F64_add(tF, float64(1))
	pY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = pY
	pZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = pZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = et
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = es
	Fn293(m, b+4656, b, b+2112, b+2096)
	a = m.M
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	p0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	if p0 != 1 {
		goto am
	}
	p1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	if p1 != 1 {
		goto am
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = 1
	tG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	tH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = base.F64_add(tG, tH)
bp:
	if bh&1 == 0 {
		iE = 0
		iF = Fn1738(m, iE, 6)
		a = m.M
		iG = *(*int32)(unsafe.Add(a, _consts[5]))
		cO = iF + iG
		*(*int32)(unsafe.Add(a, uint32(cO)+4)) = l2
		*(*int32)(unsafe.Add(a, uint32(cO))) = iv + 28
	}
	p8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = p8
	p9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = p9
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = y
	qa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = qa
	qb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = qb
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = y
	qc = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = qc
	qd = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = qd
	qe = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = qe
	qf = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = qf
	qg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = qg
	qh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = qh
	qi = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = qi
	qj = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = qj
	Fn295(m, b+4640, b+2048, l2, b+2032, b+2016, b+2000, b+1984, b+1968, b+1952, b+1936)
	a = m.M
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	eu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	if L&4294967167 != 67 {
		goto bq
	}
	if eu&4294967167 != 67 {
		goto v
	}
	qk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = qk
	ql = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = ql
	qm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = qm
	qn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = qn
	Fn1843(m, b+4624, b+1888, b+1872)
	a = m.M
an:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = aw
	qu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = qu
	cP = 1
	if aw&-129 != 67 {
		bh = cP
		L = aw
		goto ak
	}
	tK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	q = base.I32_trunc_sat_f64_u(tK)
	iJ = *(*int32)(unsafe.Add(a, _consts[171]))
	if iJ != q {
		goto br
	}
	iK = 0
	*(*int32)(unsafe.Add(a, _consts[172])) = iK
br:
	iL = *(*int32)(unsafe.Add(a, _consts[173]))
	if iL != q {
		goto bs
	}
	iM = 0
	*(*int32)(unsafe.Add(a, _consts[174])) = iM
bs:
	iN = *(*int32)(unsafe.Add(a, _consts[175]))
	if iN != q {
		goto bt
	}
	iO = 0
	*(*int32)(unsafe.Add(a, _consts[176])) = iO
bt:
	iP = *(*int32)(unsafe.Add(a, _consts[177]))
	if iP != q {
		goto bu
	}
	iQ = 0
	*(*int32)(unsafe.Add(a, _consts[178])) = iQ
bu:
	iR = *(*int32)(unsafe.Add(a, _consts[179]))
	if iR != q {
		goto bv
	}
	iS = 0
	*(*int32)(unsafe.Add(a, _consts[180])) = iS
bv:
	iT = *(*int32)(unsafe.Add(a, _consts[181]))
	if iT != q {
		goto bw
	}
	iU = 0
	*(*int32)(unsafe.Add(a, _consts[182])) = iU
bw:
	iV = *(*int32)(unsafe.Add(a, _consts[183]))
	if iV != q {
		goto bx
	}
	iW = 0
	*(*int32)(unsafe.Add(a, _consts[184])) = iW
bx:
	iX = *(*int32)(unsafe.Add(a, _consts[185]))
	if iX != q {
		goto by
	}
	iY = 0
	*(*int32)(unsafe.Add(a, _consts[186])) = iY
by:
	bh = cP
	L = aw
	goto ak
aT:
	s3 = *(*float64)(unsafe.Add(a, uint32(l5)))
	aK = base.I32_trunc_sat_f64_u(s3)
	dg = c8 & 4294967295
	if dg != 7 {
		goto ae
	}
	if aK != 0 {
		goto ae
	}
	goto aU
aQ:
	s1 = *(*float64)(unsafe.Add(a, uint32(b4)))
	aE = base.I32_trunc_sat_f64_u(s1)
	if b5 == aE {
		O = 1
		goto g
	}
	fT = 0
	aF = *(*int32)(unsafe.Add(a, _consts[5]))
	aG = aF + aE
	fU = *(*int32)(unsafe.Add(a, uint32(aG)))
	if fU != b6 {
		goto bz
	}
	if de == 195 {
		goto bA
	}
	fV = Fn1848(m, b5, aE, b6)
	a = m.M
	O = fV
	goto g
bz:
	O = fT
	goto g
bA:
	k0 = *(*int64)(unsafe.Add(a, uint32(aG+4)))
	k1 = *(*int64)(unsafe.Add(a, uint32(aF+2588)))
	k2 = *(*int64)(unsafe.Add(a, uint32(aG+5)))
	k3 = *(*int64)(unsafe.Add(a, uint32(aF+2589)))
	O = base.B2i32(k0 == k1) & base.B2i32(k2 == k3)
	goto g
aS:
	s2 = *(*float64)(unsafe.Add(a, uint32(b7)))
	aH = base.I32_trunc_sat_f64_u(s2)
	if b8 == aH {
		P = 1
		goto h
	}
	fW = 0
	aI = *(*int32)(unsafe.Add(a, _consts[5]))
	aJ = aI + aH
	fX = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if fX != b9 {
		goto bB
	}
	if df == 195 {
		goto bC
	}
	fY = Fn1848(m, b8, aH, b9)
	a = m.M
	P = fY
	goto h
bB:
	P = fW
	goto h
bC:
	fZ = *(*int32)(unsafe.Add(a, uint32(aJ+4)))
	f0 = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[187])))
	f1 = *(*int32)(unsafe.Add(a, uint32(aJ+7)))
	f2 = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[188])))
	P = base.B2i32(fZ == f0) & base.B2i32(f1 == f2)
	goto h
w:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = 4607182418800017408
	goto Y
m:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = 4607182418800017408
	goto Y
a8:
	f5 = int32(*(*uint16)(unsafe.Add(a, uint32(aL)+4)))
	cc = f5
	goto a9
ba:
	dr = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = dr
	mc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = mc
	md = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = md
	ds = 4679401091291414528
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = dr
	gF = Fn1850(m, b+3008, b+2992)
	a = m.M
	if gF != 0 {
		goto w
	}
	goto d
bc:
	dl = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = dl
	la = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = la
	lb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = lb
	dm = 4665148671816368128
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = dl
	f8 = Fn1850(m, b+3456, b+3440)
	a = m.M
	if f8 == 0 {
		goto d
	}
	lc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = lc
	ld = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = ld
	Fn1867(m, b+6896, b+3424, 67896, 1065504)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = bA
	le = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = le
	bP = base.F64_convert_i32_u(l2)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = 37
	F = cb + l2
	bQ = *(*float64)(unsafe.Add(a, uint32(F)+56))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(F)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = base.I64_extend_i32_u(ab)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = bQ
	ff = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	if bA != 1 {
		goto bD
	}
	if ab != 1 {
		goto n
	}
	if base.F64_eq(ff, bQ) != 0 {
		goto m
	}
n:
	s5 = *(*float64)(unsafe.Add(a, uint32(F)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = s5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = bP
	dn = int64(*(*uint8)(unsafe.Add(a, uint32(F)+96)))
	lj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = lk
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = dn
	ll = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = ll
	Q = b + 3376
	G = b + 3360
	gb = m.G0
	l = gb - 32
	m.G0 = l
	do = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	if do != 1 {
		goto bE
	}
	lm = *(*int64)(unsafe.Add(a, uint32(G)+8))
	s6 = *(*float64)(unsafe.Add(a, uint32(Q)))
	s7 = *(*float64)(unsafe.Add(a, uint32(G)))
	ac = base.B2i32(lm == 1) & base.F64_eq(s6, s7)
x:
	m.G0 = l + 32
	if ac != 0 {
		goto m
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = 37
	ta = *(*float64)(unsafe.Add(a, uint32(F)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ta
	dp = int64(*(*uint8)(unsafe.Add(a, uint32(F)+128)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = dp
	lr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = lr
	ls = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = ls
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = dp
	lt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = lt
	R = b + 3344
	H = b + 3328
	gd = m.G0
	n = gd - 32
	m.G0 = n
	dq = *(*int64)(unsafe.Add(a, uint32(R)+8))
	if dq != 1 {
		goto bF
	}
	lu = *(*int64)(unsafe.Add(a, uint32(H)+8))
	tb = *(*float64)(unsafe.Add(a, uint32(R)))
	tc = *(*float64)(unsafe.Add(a, uint32(H)))
	ad = base.B2i32(lu == 1) & base.F64_eq(tb, tc)
y:
	m.G0 = n + 32
	if ad == 0 {
		goto d
	}
	lz = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = lz
	lA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = lA
	Fn1867(m, b+4784, b+3312, 67912, 1065576)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	lB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = lB
	bB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = bB
	fg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	if bB&-129 != 67 {
		goto ao
	}
	o = base.I32_trunc_sat_f64_u(fg)
	gg = *(*int32)(unsafe.Add(a, _consts[171]))
	if gg != o {
		goto bG
	}
	gh = 0
	*(*int32)(unsafe.Add(a, _consts[172])) = gh
bG:
	gi = *(*int32)(unsafe.Add(a, _consts[173]))
	if gi != o {
		goto bH
	}
	gj = 0
	*(*int32)(unsafe.Add(a, _consts[174])) = gj
bH:
	gk = *(*int32)(unsafe.Add(a, _consts[175]))
	if gk != o {
		goto bI
	}
	gl = 0
	*(*int32)(unsafe.Add(a, _consts[176])) = gl
bI:
	gm = *(*int32)(unsafe.Add(a, _consts[177]))
	if gm != o {
		goto bJ
	}
	gn = 0
	*(*int32)(unsafe.Add(a, _consts[178])) = gn
bJ:
	gp = *(*int32)(unsafe.Add(a, _consts[179]))
	if gp != o {
		goto bK
	}
	gq = 0
	*(*int32)(unsafe.Add(a, _consts[180])) = gq
bK:
	gr = *(*int32)(unsafe.Add(a, _consts[181]))
	if gr != o {
		goto bL
	}
	gs = 0
	*(*int32)(unsafe.Add(a, _consts[182])) = gs
bL:
	gt = *(*int32)(unsafe.Add(a, _consts[183]))
	if gt != o {
		goto bM
	}
	gu = 0
	*(*int32)(unsafe.Add(a, _consts[184])) = gu
bM:
	gv = *(*int32)(unsafe.Add(a, _consts[185]))
	if gv != o {
		goto ao
	}
	gw = 0
	*(*int32)(unsafe.Add(a, _consts[186])) = gw
ao:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))) = bB
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = fg
	lC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = lC
	lD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = lD
	Fn1867(m, b+4752, b+3296, 67928, 1065648)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	at = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = at
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = at
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = at
	lE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = lG
	lH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = lH
	Fn1159(m, b+4736, b+3280, b+3264, b+3248)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	gz = 0
	gA = *(*int32)(unsafe.Add(a, _consts[6]))
	gB = Fn1738(m, gz, 6)
	a = m.M
	gC = *(*int32)(unsafe.Add(a, _consts[5]))
	ci = gB + gC
	*(*int32)(unsafe.Add(a, uint32(ci)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(ci))) = gA + 28
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = u
	lI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = lK
	lL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = lO
	lP = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = lP
	lQ = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = lQ
	lR = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = lR
	lS = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = lT
	Fn295(m, b+4704, b+3232, l2, b+3216, b+3200, b+3184, b+3168, b+3152, b+3136, b+3120)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	gE = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if gE == 0 {
		goto bN
	}
	lU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = lU
	lV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = lV
	lW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = lW
	lX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = lX
	aM = b + 3104
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	if aN < 6 {
		goto ap
	}
	if aN&2147483519 == 67 {
		goto ap
	}
	tf = *(*float64)(unsafe.Add(a, uint32(aM)))
	if base.B2i32(aN != 7)|base.B2i32(base.I32_trunc_sat_f64_u(tf) != 0) != 0 {
		aO = aM
		goto bO
	}
ap:
	aO = b + 3088
bO:
	lY = *(*int64)(unsafe.Add(a, uint32(aO)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lY
	lZ = *(*int64)(unsafe.Add(a, uint32(aO)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = lZ
	goto c
bd:
	dj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = dj
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = k8
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = k9
	dk = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = dj
	f7 = Fn1850(m, b+3040, b+3024)
	a = m.M
	if f7 == 0 {
		goto d
	}
	goto w
bb:
	dh = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = dh
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = k6
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = k7
	di = 4658340495817179136
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = di
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = dh
	f6 = Fn1850(m, b+3072, b+3056)
	a = m.M
	if f6 != 0 {
		goto w
	}
	goto d
bD:
	cd = base.I32_wrap_i64(bA)
	if cd&-129 != 67 {
		goto bP
	}
	if ab&127 == 67 {
		goto bQ
	}
bP:
	if cd != ab {
		goto n
	}
	if base.I32_trunc_sat_f64_u(ff) != base.I32_trunc_sat_f64_u(bQ) {
		goto n
	}
	goto m
bQ:
	lf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = lf
	lg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = lh
	li = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = li
	ga = Fn1850(m, b+3408, b+3392)
	a = m.M
	if ga != 0 {
		goto m
	}
	goto n
bE:
	ce = *(*int32)(unsafe.Add(a, uint32(G)+8))
	cf = base.I32_wrap_i64(do)
	if cf&-129 != 67 {
		goto bR
	}
	if ce&-129 == 67 {
		ln = *(*int64)(unsafe.Add(a, uint32(Q)+8))
		*(*int64)(unsafe.Add(a, uint32(l)+24)) = ln
		lo = *(*int64)(unsafe.Add(a, uint32(Q)))
		*(*int64)(unsafe.Add(a, uint32(l)+16)) = lo
		lp = *(*int64)(unsafe.Add(a, uint32(G)))
		*(*int64)(unsafe.Add(a, uint32(l))) = lp
		lq = *(*int64)(unsafe.Add(a, uint32(G)+8))
		*(*int64)(unsafe.Add(a, uint32(l)+8)) = lq
		gc = Fn1850(m, l+16, l)
		a = m.M
		ac = gc
		goto x
	}
bR:
	if cf != ce {
		ac = 0
		goto x
	}
	s8 = *(*float64)(unsafe.Add(a, uint32(Q)))
	s9 = *(*float64)(unsafe.Add(a, uint32(G)))
	ac = base.B2i32(base.I32_trunc_sat_f64_u(s8) == base.I32_trunc_sat_f64_u(s9))
	goto x
bF:
	cg = *(*int32)(unsafe.Add(a, uint32(H)+8))
	ch = base.I32_wrap_i64(dq)
	if ch&-129 != 67 {
		goto bS
	}
	if cg&-129 == 67 {
		lv = *(*int64)(unsafe.Add(a, uint32(R)+8))
		*(*int64)(unsafe.Add(a, uint32(n)+24)) = lv
		lw = *(*int64)(unsafe.Add(a, uint32(R)))
		*(*int64)(unsafe.Add(a, uint32(n)+16)) = lw
		lx = *(*int64)(unsafe.Add(a, uint32(H)))
		*(*int64)(unsafe.Add(a, uint32(n))) = lx
		ly = *(*int64)(unsafe.Add(a, uint32(H)+8))
		*(*int64)(unsafe.Add(a, uint32(n)+8)) = ly
		ge = Fn1850(m, n+16, n)
		a = m.M
		ad = ge
		goto y
	}
bS:
	if ch != cg {
		ad = 0
		goto y
	}
	td = *(*float64)(unsafe.Add(a, uint32(R)))
	te = *(*float64)(unsafe.Add(a, uint32(H)))
	ad = base.B2i32(base.I32_trunc_sat_f64_u(td) == base.I32_trunc_sat_f64_u(te))
	goto y
bN:
	ma = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ma
	mb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = mb
	goto c
bf:
	aQ = *(*int32)(unsafe.Add(a, uint32(l8)+8))
	if aQ < 6 {
		goto z
	}
	th = *(*float64)(unsafe.Add(a, uint32(l8)))
	if base.B2i32(aQ == 7)&base.B2i32(base.I32_trunc_sat_f64_u(th) == 0) != 0 {
		goto z
	}
	if aQ|128 == 195 {
		goto z
	}
	du = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = du
	dv = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = dv
	mg = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	mh = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = mh
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = mg
	Fn795(m, b+6896, b+2960, b+2944)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	mi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = mj
bT:
	dw = 4679408238116995072
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = dw
	dx = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = dx
	mm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = mm
	mn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = mn
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = dx
	Fn740(m, b+6896, b+2928, b+2912)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	mo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = mo
	mp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = mp
	goto bg
be:
	tg = *(*float64)(unsafe.Add(a, uint32(cj)))
	aP = base.I32_trunc_sat_f64_u(tg)
	if ae == aP {
		S = 1
		goto k
	}
	gG = 0
	gH = *(*int32)(unsafe.Add(a, _consts[5]))
	gI = *(*int32)(unsafe.Add(a, uint32(gH+aP)))
	if gI != ae {
		goto bU
	}
	if dt == 195 {
		goto bV
	}
	gJ = Fn1848(m, ae, aP, ae)
	a = m.M
	S = gJ
	goto k
bU:
	S = gG
	goto k
bV:
	S = 1
	goto k
z:
	mk = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = mk
	ml = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = ml
	goto bT
A:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = bJ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = bW
	jf = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if jf == 0 {
		goto bW
	}
	qv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = qv
	qw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = qw
	qx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = qx
	qy = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = qy
	bj = b + 1136
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	if bk < 6 {
		goto aq
	}
	if bk&2147483519 == 67 {
		goto aq
	}
	tL = *(*float64)(unsafe.Add(a, uint32(bj)))
	if base.B2i32(bk != 7)|base.B2i32(base.I32_trunc_sat_f64_u(tL) != 0) != 0 {
		bl = bj
		goto bX
	}
aq:
	bl = b + 1120
bX:
	qz = *(*int64)(unsafe.Add(a, uint32(bl)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = qz
	qA = *(*int64)(unsafe.Add(a, uint32(bl)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = qA
	goto c
l:
	bV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	if N&-129 != 67 {
		bJ = N
		bW = bV
		goto A
	}
	r = base.I32_trunc_sat_f64_u(bV)
	iZ = *(*int32)(unsafe.Add(a, _consts[171]))
	if iZ != r {
		goto bY
	}
	i0 = 0
	*(*int32)(unsafe.Add(a, _consts[172])) = i0
bY:
	i1 = *(*int32)(unsafe.Add(a, _consts[173]))
	if i1 != r {
		goto bZ
	}
	i2 = 0
	*(*int32)(unsafe.Add(a, _consts[174])) = i2
bZ:
	i3 = *(*int32)(unsafe.Add(a, _consts[175]))
	if i3 != r {
		goto b0
	}
	i4 = 0
	*(*int32)(unsafe.Add(a, _consts[176])) = i4
b0:
	i5 = *(*int32)(unsafe.Add(a, _consts[177]))
	if i5 != r {
		goto b1
	}
	i6 = 0
	*(*int32)(unsafe.Add(a, _consts[178])) = i6
b1:
	i7 = *(*int32)(unsafe.Add(a, _consts[179]))
	if i7 != r {
		goto b2
	}
	i8 = 0
	*(*int32)(unsafe.Add(a, _consts[180])) = i8
b2:
	i9 = *(*int32)(unsafe.Add(a, _consts[181]))
	if i9 != r {
		goto b3
	}
	ja = 0
	*(*int32)(unsafe.Add(a, _consts[182])) = ja
b3:
	jb = *(*int32)(unsafe.Add(a, _consts[183]))
	if jb != r {
		goto b4
	}
	jc = 0
	*(*int32)(unsafe.Add(a, _consts[184])) = jc
b4:
	jd = *(*int32)(unsafe.Add(a, _consts[185]))
	if jd != r {
		goto b5
	}
	je = 0
	*(*int32)(unsafe.Add(a, _consts[186])) = je
b5:
	bJ = N
	bW = bV
	goto A
af:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = 0
	ah = af + aK
	gQ = 0
	gR = *(*int32)(unsafe.Add(a, _consts[6]))
	ai = base.I32_wrap_i64(dg)
	gS = base.B2i32(ai != 72)
	Z = 1
	cl = gQ
	E = float64(0)
b6:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = 1
	if ai != 72 {
		goto b7
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = 1
	gT = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = base.F64_convert_i32_u(gT)
b8:
	mB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	if mB != 1 {
		goto b9
	}
	tj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	if base.F64_lt(E, tj) != 0 {
		goto ar
	}
	N = Z
	goto l
bh:
	if dz == 0 {
		goto ag
	}
	mv = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = mv
	mw = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = mw
	aR = b + 2848
	bC = *(*int64)(unsafe.Add(a, uint32(aR)+8))
	if bC != 1 {
		goto ca
	}
	fj = *(*float64)(unsafe.Add(a, uint32(aR)))
	fk = float64(0)
	ag = base.F64_gt(fj, fk) | base.F64_lt(fj, fk)
B:
	if ag == 0 {
		goto ag
	}
	goto af
ca:
	bR = *(*float64)(unsafe.Add(a, uint32(aR)))
	if bC&-129 == 67 {
		gN = 0
		gO = *(*int32)(unsafe.Add(a, _consts[5]))
		gP = *(*int32)(unsafe.Add(a, uint32(gO+base.I32_trunc_sat_f64_u(bR))))
		ag = base.B2i32(gP != gN)
		goto B
	}
	if bC == 4 {
		ag = base.F64_ne(bR, float64(0))
		goto B
	}
	ag = base.B2i32(base.I32_trunc_sat_f64_u(bR) != 0)
	goto B
b7:
	mx = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = mx
	my = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = my
	Fn1167(m, b+6896, b+2832)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	mz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = mz
	mA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = mA
	goto b8
ar:
	if ai != 72 {
		goto cb
	}
	if base.F64_gt(E, float64(-1)) == 0 {
		goto as
	}
	if base.F64_lt(E, float64(4.294967296e+09)) == 0 {
		goto as
	}
	z = base.I32_trunc_sat_f64_u(E)
cc:
	if 2147483646 < uint32(z) {
		goto at
	}
	if base.F64_ne(E, base.F64_convert_i32_u(z)) != 0 {
		goto at
	}
	gX = *(*int32)(unsafe.Add(a, uint32(ah)))
	if uint32(gX) <= uint32(z) {
		goto C
	}
	gY = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if uint32(gY) <= uint32(z) {
		goto C
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	B = *(*int64)(unsafe.Add(a, uint32(af+gZ+z<<3)))
	if B == 0 {
		goto C
	}
	if 18444492273895866367 < uint64(B) {
		goto cd
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = B
D:
	dB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = dB
	mW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = mW
	if base.I32_wrap_i64(dB) != 0 {
		goto ce
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3920)) = base.F64_convert_i32_u(aK)
	dC = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = dC
	mX = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = mX
	Fn1040(m, b+4704, b+2688, z)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
ce:
	mY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = mY
	mZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = mZ
E:
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(l8)+8)) = m0
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(l8))) = m1
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = m2
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = m3
	m4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = m4
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = m5
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = m6
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = m7
	Fn293(m, b+4688, b, b+2672, b+2656)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	m8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	if m8 != 1 {
		goto au
	}
	m9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	if m9 != 1 {
		goto au
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = 1
	tk = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	tl = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = base.F64_add(tk, tl)
cf:
	if cl&1 == 0 {
		g6 = 0
		g7 = Fn1738(m, g6, 6)
		a = m.M
		g8 = *(*int32)(unsafe.Add(a, _consts[5]))
		cn = g7 + g8
		*(*int32)(unsafe.Add(a, uint32(cn)+4)) = l2
		*(*int32)(unsafe.Add(a, uint32(cn))) = gR + 28
	}
	ne = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = ne
	nf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = nf
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = v
	ng = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = ng
	nh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = nh
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = v
	ni = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = ni
	nj = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = nj
	nk = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = nk
	nl = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = nl
	nm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = nm
	nn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = nn
	no = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = no
	np = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = np
	Fn295(m, b+4672, b+2608, l2, b+2592, b+2576, b+2560, b+2544, b+2528, b+2512, b+2496)
	a = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	if Z&4294967167 != 67 {
		goto cg
	}
	if dD&4294967167 != 67 {
		goto F
	}
	nq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = nq
	nr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = nr
	ns = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = ns
	nt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = nt
	Fn1843(m, b+6896, b+2448, b+2432)
	a = m.M
	nu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = nu
	nv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = nv
av:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = bD
	nC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = nC
	if bD&-129 != 67 {
		goto aw
	}
	to = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	p = base.I32_trunc_sat_f64_u(to)
	hb = *(*int32)(unsafe.Add(a, _consts[171]))
	if hb != p {
		goto ch
	}
	hc = 0
	*(*int32)(unsafe.Add(a, _consts[172])) = hc
ch:
	hd = *(*int32)(unsafe.Add(a, _consts[173]))
	if hd != p {
		goto ci
	}
	he = 0
	*(*int32)(unsafe.Add(a, _consts[174])) = he
ci:
	hf = *(*int32)(unsafe.Add(a, _consts[175]))
	if hf != p {
		goto cj
	}
	hg = 0
	*(*int32)(unsafe.Add(a, _consts[176])) = hg
cj:
	hh = *(*int32)(unsafe.Add(a, _consts[177]))
	if hh != p {
		goto ck
	}
	hi = 0
	*(*int32)(unsafe.Add(a, _consts[178])) = hi
ck:
	hj = *(*int32)(unsafe.Add(a, _consts[179]))
	if hj != p {
		goto cl
	}
	hk = 0
	*(*int32)(unsafe.Add(a, _consts[180])) = hk
cl:
	hl = *(*int32)(unsafe.Add(a, _consts[181]))
	if hl != p {
		goto cm
	}
	hm = 0
	*(*int32)(unsafe.Add(a, _consts[182])) = hm
cm:
	hn = *(*int32)(unsafe.Add(a, _consts[183]))
	if hn != p {
		goto cn
	}
	ho = 0
	*(*int32)(unsafe.Add(a, _consts[184])) = ho
cn:
	hp = *(*int32)(unsafe.Add(a, _consts[185]))
	if hp != p {
		goto aw
	}
	hq = 0
	*(*int32)(unsafe.Add(a, _consts[186])) = hq
aw:
	nD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = nD
	nE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = nE
	tp = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	fl = base.F64_add(tp, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = fl
	Z = bD
	cl = 1
	E = fl
	goto b6
b9:
	mC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = mC
	mD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = mD
	mE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = mE
	mF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = mF
	gV = Fn1862(m, b+2816, b+2800)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	if gV != -1 {
		N = Z
		goto l
	}
	goto ar
C:
	dA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = dA
	goto D
cb:
	if ai&-129 != 67 {
		goto co
	}
	mK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = mK
	mL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = mM
	mN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = mN
	Fn584(m, b+6896, b+2752, b+2736)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	mO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = mO
	mP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = mP
	goto E
as:
	if base.F64_gt(E, float64(0)) != 0 {
		goto cp
	}
	cm = 0
cq:
	z = cm
	goto cc
cp:
	cm = -1
	goto cq
at:
	mG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = mG
	mH = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = mI
	mJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = mJ
	Fn1160(m, b+4736, b+2720, b+2704)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	goto E
cd:
	if B&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(B)), float64(2.251799813685248e+15))
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = int64(uint64(B)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = base.F64_convert_i32_u(base.I32_wrap_i64(B))
	goto D
co:
	mQ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = mQ
	mR = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = mR
	mS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = mS
	mT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = mT
	Fn1160(m, b+6896, b+2784, b+2768)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	mU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = mU
	mV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = mV
	goto E
au:
	na = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = na
	nb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = nb
	nc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = nc
	nd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = nd
	Fn1037(m, b+4832, b+2640, b+2624)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	goto cf
F:
	nw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = nw
	nx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = nx
	ny = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = ny
	nz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = nz
	Fn845(m, b+6896, b+2480, b+2464)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	nA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = nA
	nB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = nB
	goto av
cg:
	if Z != 1 {
		goto F
	}
	if dD != 1 {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = 1
	tm = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	tn = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = base.F64_add(tm, tn)
	goto av
cr:
	pu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = pu
	pv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = pv
	Fn1867(m, b+6896, b+2240, 66696, 1254648)
	a = m.M
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	tE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = tE
	eq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = eq
	pw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = pw
	px = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = px
	py = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = py
	pz = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = pz
	pA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = pA
	Fn1159(m, b+6896, b+2224, b+2208, b+2192)
	a = m.M
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	pB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = pB
	pC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = pC
	goto bn
ah:
	n2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = n2
	n3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = n3
	ct = b + 1856
	cu = 7664
	cv = 6
	dN = *(*int64)(unsafe.Add(a, uint32(ct)+8))
	if dN&-129 == 67 {
		goto cs
	}
	T = 0
o:
	if T != 0 {
		goto ct
	}
	tu = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	bJ = 1
	bW = tu
	goto A
bi:
	nR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = nR
	nS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = nS
	I = b + 3872
	hy = 0
	hz = m.G0
	e = hz - 48
	m.G0 = e
	co = *(*int32)(unsafe.Add(a, _consts[5]))
	tq = *(*float64)(unsafe.Add(a, uint32(b+2272)))
	aU = co + base.I32_trunc_sat_f64_u(tq)
	hA = *(*int32)(unsafe.Add(a, uint32(aU)))
	if hA == hy {
		goto cu
	}
	hB = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	if hB != 0 {
		goto cv
	}
cu:
	dJ = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = dJ
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = dJ
p:
	dL = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = dL
	nT = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = nT
	cp = base.I32_wrap_i64(dL)
	if cp == 33 {
		goto cw
	}
	if cp != 6 {
		goto cx
	}
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(I))) = 4665131079630323712
ax:
	m.G0 = e + 48
	nW = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = nW
	nX = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = nX
	cq = b + 2256
	cr = 7648
	cs = 8
	dM = *(*int64)(unsafe.Add(a, uint32(cq)+8))
	if dM&-129 == 67 {
		goto cy
	}
	J = 0
q:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = base.F64_convert_i32_s(J)
	if J != 0 {
		goto cr
	}
	goto ah
bj:
	fm = float64(1)
	goto bk
ai:
	dF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = dF
	Fn1867(m, b+4688, b+2368, 66696, 1066584)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	dH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = dH
	nL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = nL
	nM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = nM
	nN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = nN
	nO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = nO
	Fn1159(m, b+6896, b+2352, b+2336, b+2320)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	nP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = nP
	nQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = nQ
	goto bm
bl:
	if dE == 0 {
		goto aj
	}
	nJ = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = nJ
	nK = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = nK
	aT = b + 2384
	bE = *(*int64)(unsafe.Add(a, uint32(aT)+8))
	if bE != 1 {
		goto cz
	}
	fp = *(*float64)(unsafe.Add(a, uint32(aT)))
	fq = float64(0)
	aj = base.F64_gt(fp, fq) | base.F64_lt(fp, fq)
G:
	if aj == 0 {
		goto aj
	}
	goto ai
cz:
	bS = *(*float64)(unsafe.Add(a, uint32(aT)))
	if bE&-129 == 67 {
		ht = 0
		hu = *(*int32)(unsafe.Add(a, _consts[5]))
		hv = *(*int32)(unsafe.Add(a, uint32(hu+base.I32_trunc_sat_f64_u(bS))))
		aj = base.B2i32(hv != ht)
		goto G
	}
	if bE == 4 {
		aj = base.F64_ne(bS, float64(0))
		goto G
	}
	aj = base.B2i32(base.I32_trunc_sat_f64_u(bS) != 0)
	goto G
cv:
	hC = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	C = *(*int64)(unsafe.Add(a, uint32(co+hC)))
	if C == 0 {
		dK = 0
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = dK
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = dK
		goto p
	}
	if !(18444492273895866367 < uint64(C)) {
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = C
		goto p
	}
	if C&4398046511104 != 0 {
		Fn1739(m, e+32, C)
		a = m.M
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = int64(uint64(C)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(C))
	goto p
cx:
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(I))) = 4665148671816368128
	goto ax
cw:
	nU = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = nU
	nV = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = nV
	Fn732(m, e+32, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 195
	tr = *(*float64)(unsafe.Add(a, uint32(e)+32))
	*(*float64)(unsafe.Add(a, uint32(I))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(tr))
	goto ax
cy:
	ts = *(*float64)(unsafe.Add(a, uint32(cq)))
	aV = base.I32_trunc_sat_f64_u(ts)
	if cr == aV {
		J = 1
		goto q
	}
	hD = 0
	aW = *(*int32)(unsafe.Add(a, _consts[5]))
	aX = aW + aV
	hE = *(*int32)(unsafe.Add(a, uint32(aX)))
	if hE != cs {
		goto cA
	}
	if dM == 195 {
		goto cB
	}
	hF = Fn1848(m, cr, aV, cs)
	a = m.M
	J = hF
	goto q
cA:
	J = hD
	goto q
cB:
	nY = *(*int64)(unsafe.Add(a, uint32(aX+4)))
	nZ = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[28])))
	n0 = *(*int64)(unsafe.Add(a, uint32(aX+4)))
	n1 = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[28])))
	J = base.B2i32(nY == nZ) & base.B2i32(n0 == n1)
	goto q
ct:
	n4 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = n4
	n5 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = n5
	Fn1867(m, b+6896, b+1840, 31320, 1066800)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	dO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = dO
	n6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = n6
	cw = base.I32_wrap_i64(dO)
	if cw != 33 {
		goto cC
	}
	n7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = n7
	n8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = n8
	K = b + 3808
	hO = 0
	hP = m.G0
	f = hP - 48
	m.G0 = f
	cx = *(*int32)(unsafe.Add(a, _consts[5]))
	tv = *(*float64)(unsafe.Add(a, uint32(b+1824)))
	a1 = cx + base.I32_trunc_sat_f64_u(tv)
	hQ = *(*int32)(unsafe.Add(a, uint32(a1)))
	if hQ == hO {
		goto cD
	}
	hR = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	if hR != 0 {
		goto cE
	}
cD:
	dP = 0
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = dP
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = dP
r:
	dR = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = dR
	n9 = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = n9
	cy = base.I32_wrap_i64(dR)
	if cy == 33 {
		goto cF
	}
	if cy != 6 {
		goto cG
	}
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(K))) = 4665131079630323712
ay:
	m.G0 = f + 48
	oc = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = oc
	od = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = od
	cz = b + 1808
	cA = 7648
	cB = 8
	dS = *(*int64)(unsafe.Add(a, uint32(cz)+8))
	if dS&-129 == 67 {
		goto cH
	}
	U = 0
s:
	bT = base.F64_convert_i32_s(U)
cI:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = bT
	if base.F64_eq(bT, float64(0)) != 0 {
		goto cJ
	}
	oi = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = oi
	oj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = oj
	Fn294(m, b+4704, l2, b+1312)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	hX = 0
	hY = *(*int32)(unsafe.Add(a, _consts[6]))
	hZ = Fn1738(m, hX, 6)
	a = m.M
	h0 = *(*int32)(unsafe.Add(a, _consts[5]))
	cC = hZ + h0
	*(*int32)(unsafe.Add(a, uint32(cC)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(cC))) = hY + 28
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = w
	ok = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ok
	ol = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ol
	om = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = om
	on = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = on
	oo = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = oo
	op = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = op
	oq = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = oq
	or = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = or
	os = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = os
	ot = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ot
	ou = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ou
	ov = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ov
	Fn295(m, b+4688, b+1296, l2, b+1280, b+1264, b+1248, b+1232, b+1216, b+1200, b+1184)
	a = m.M
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h2 == 0 {
		goto cK
	}
	ow = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ow
	ox = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ox
	oy = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = oy
	oz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = oz
	a5 = b + 1168
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	if a6 < 6 {
		goto az
	}
	if a6&2147483519 == 67 {
		goto az
	}
	ty = *(*float64)(unsafe.Add(a, uint32(a5)))
	if base.B2i32(a6 != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ty) != 0) != 0 {
		a7 = a5
		goto cL
	}
az:
	a7 = b + 1152
cL:
	oA = *(*int64)(unsafe.Add(a, uint32(a7)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = oA
	oB = *(*int64)(unsafe.Add(a, uint32(a7)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = oB
	goto c
cs:
	tt = *(*float64)(unsafe.Add(a, uint32(ct)))
	aY = base.I32_trunc_sat_f64_u(tt)
	if cu == aY {
		T = 1
		goto o
	}
	hG = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[5]))
	a0 = aZ + aY
	hH = *(*int32)(unsafe.Add(a, uint32(a0)))
	if hH != cv {
		goto cM
	}
	if dN == 195 {
		goto cN
	}
	hI = Fn1848(m, cu, aY, cv)
	a = m.M
	T = hI
	goto o
cM:
	T = hG
	goto o
cN:
	hJ = *(*int32)(unsafe.Add(a, uint32(a0+4)))
	hK = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[103])))
	hL = *(*int32)(unsafe.Add(a, uint32(a0+6)))
	hM = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[104])))
	T = base.B2i32(hJ == hK) & base.B2i32(hL == hM)
	goto o
cC:
	if cw == 6 {
		goto cO
	}
	fr = float64(0)
cP:
	bT = fr
	goto cI
cE:
	hS = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	D = *(*int64)(unsafe.Add(a, uint32(cx+hS)))
	if D == 0 {
		dQ = 0
		*(*int64)(unsafe.Add(a, uint32(f)+40)) = dQ
		*(*int64)(unsafe.Add(a, uint32(f)+32)) = dQ
		goto r
	}
	if !(18444492273895866367 < uint64(D)) {
		*(*int64)(unsafe.Add(a, uint32(f)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(f)+32)) = D
		goto r
	}
	if D&4398046511104 != 0 {
		Fn1739(m, f+32, D)
		a = m.M
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = int64(uint64(D)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(D))
	goto r
cG:
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(K))) = 4665148671816368128
	goto ay
cF:
	oa = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = oa
	ob = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ob
	Fn732(m, f+32, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 195
	tw = *(*float64)(unsafe.Add(a, uint32(f)+32))
	*(*float64)(unsafe.Add(a, uint32(K))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(tw))
	goto ay
cH:
	tx = *(*float64)(unsafe.Add(a, uint32(cz)))
	a2 = base.I32_trunc_sat_f64_u(tx)
	if cA == a2 {
		U = 1
		goto s
	}
	hT = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[5]))
	a4 = a3 + a2
	hU = *(*int32)(unsafe.Add(a, uint32(a4)))
	if hU != cB {
		goto cQ
	}
	if dS == 195 {
		goto cR
	}
	hV = Fn1848(m, cA, a2, cB)
	a = m.M
	U = hV
	goto s
cQ:
	U = hT
	goto s
cR:
	oe = *(*int64)(unsafe.Add(a, uint32(a4+4)))
	of = *(*int64)(unsafe.Add(a, uint32(a3)+uint32(_consts[28])))
	og = *(*int64)(unsafe.Add(a, uint32(a4+4)))
	oh = *(*int64)(unsafe.Add(a, uint32(a3)+uint32(_consts[28])))
	U = base.B2i32(oe == of) & base.B2i32(og == oh)
	goto s
cO:
	fr = float64(1)
	goto cP
cJ:
	cD = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	cE = 72
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(cD<<1)+uint32(_consts[1]))))
	a8 = cD * 12
	ak = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[2])))
	h3 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[3])))
	if uint32(h3) <= uint32(ak) {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[2]))) = ak + cF
	h4 = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*uint8)(unsafe.Add(a, uint32(h4+int32(uint32(ak)>>4)))) = uint8(cE)
	V = ak
cT:
	al = af + V
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = V + 16
	*(*int32)(unsafe.Add(a, uint32(al))) = 0
	oE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = oE
	oF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = oF
	cG = b + 1792
	j = *(*float64)(unsafe.Add(a, uint32(cG)))
	dT = *(*int64)(unsafe.Add(a, uint32(cG)+8))
	dU = dT + -1
	if 3 < uint64(dU) {
		goto H
	}
	switch base.I32_wrap_i64(dU) {
	default:
	case 1, 2:
		goto H
	case 3:
		goto cU
	}
	dV = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(dV) {
		goto cV
	}
	dW = dV
cW:
	av = dW
aA:
	h8 = 0
	h9 = *(*int32)(unsafe.Add(a, _consts[5]))
	cK = h9 + V
	*(*int32)(unsafe.Add(a, uint32(cK))) = 1
	if av == 0 {
		goto cX
	}
	dY = av
cY:
	*(*int64)(unsafe.Add(a, uint32(cK+h8)+16)) = dY
	*(*int32)(unsafe.Add(a, uint32(al))) = 1
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+3728)) = base.F64_convert_i32_u(V)
	dZ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = x
	oG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	oH = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = dZ
	oI = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = oI
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = oH
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = oG
	Fn579(m, l6, b+1776, b+1760, b+1744, b+1728)
	a = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	oJ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = oJ
	oK = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = oK
	cL = b + 1712
	cM = 68328
	cN = 15
	d0 = *(*int64)(unsafe.Add(a, uint32(cL)+8))
	if d0&-129 == 67 {
		goto cZ
	}
	W = 0
t:
	if W == 0 {
		goto c0
	}
	oP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = oP
	oQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = oQ
	Fn1034(m, b+6896, b+1696)
	a = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = d2
	d3 = 4679435176151875584
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = d3
	d4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = d1
	Fn587(m, b+6896, b+1680, b+1664)
	a = m.M
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = d5
	oR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = oR
	bd = base.I32_wrap_i64(d5)
	if bd < 6 {
		goto I
	}
	tA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	if base.B2i32(bd == 7)&base.B2i32(base.I32_trunc_sat_f64_u(tA) == 0) != 0 {
		goto I
	}
	if bd|128 == 195 {
		goto I
	}
	d6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = d6
	oS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = oS
	oT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = oT
	d7 = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = d6
	Fn795(m, b+4688, b+1648, b+1632)
	a = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
c1:
	d8 = 4679433526884433920
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = d8
	d9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = d9
	oW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = oW
	oX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = oX
	Fn740(m, b+6896, b+1616, b+1600)
	a = m.M
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	ea = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))) = ea
	oY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = oY
	be = base.I32_wrap_i64(ea)
	if be < 6 {
		goto J
	}
	tB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	if base.B2i32(be == 7)&base.B2i32(base.I32_trunc_sat_f64_u(tB) == 0) != 0 {
		goto J
	}
	if be|128 == 195 {
		goto J
	}
	eb = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = eb
	ec = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = ec
	oZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = oZ
	o0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = o0
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ec
	Fn795(m, b+6896, b+1584, b+1568)
	a = m.M
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	o1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = o1
	o2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = o2
c2:
	ed = 4679435725907689472
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = ed
	ee = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = ee
	o5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = o5
	o6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = o6
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ee
	Fn740(m, b+6896, b+1552, b+1536)
	a = m.M
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	o7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = o7
	o8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = o8
c3:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	if bf < 6 {
		goto K
	}
	tC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	if base.B2i32(bf == 7)&base.B2i32(base.I32_trunc_sat_f64_u(tC) == 0) != 0 {
		goto K
	}
	if bf|128 == 195 {
		goto K
	}
	ef = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = ef
	eg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = eg
	pb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = pb
	pc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = pc
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = eg
	Fn795(m, b+6896, b+1520, b+1504)
	a = m.M
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	pd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = pd
	pe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = pe
c4:
	eh = 4679428029326295040
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = eh
	ei = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = ei
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = eh
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = ei
	ph = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ph
	pi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = pi
	Fn740(m, b+6896, b+1488, b+1472)
	a = m.M
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	ej = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = ej
	pj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = pj
	bg = base.I32_wrap_i64(ej)
	if bg < 6 {
		goto L
	}
	tD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	if base.B2i32(bg == 7)&base.B2i32(base.I32_trunc_sat_f64_u(tD) == 0) != 0 {
		goto L
	}
	if bg|128 == 195 {
		goto L
	}
	ek = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = ek
	el = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = el
	pk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = pk
	pl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = pl
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = el
	Fn795(m, b+6896, b+1456, b+1440)
	a = m.M
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	pm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = pm
	pn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = pn
c5:
	em = 4679436275663503360
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = em
	en = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = en
	pq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = pq
	pr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = pr
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = em
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = en
	Fn740(m, b+6896, b+1424, b+1408)
	a = m.M
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	eo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = ep
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = h
	Fn471(m, b+3568, b+1392, b+1376, b+1360, b+1344)
	a = m.M
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	ps = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ps
	pt = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = pt
	Fn1756(m, b+1328)
	a = m.M
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cK:
	oC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = oC
	oD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = oD
	goto c
cS:
	h5 = Fn1760(m, cF, cE)
	a = m.M
	V = h5
	goto cT
H:
	av = dT<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto aA
cU:
	if base.F64_ge(j, float64(0)) == 0 {
		goto c6
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto H
	}
c6:
	if base.F64_ge(j, float64(2.251799813685248e+15)) == 0 {
		goto aB
	}
	if base.F64_lt(j, float64(2.251804108652544e+15)) == 0 {
		goto aB
	}
	cJ = base.I32_trunc_sat_f64_u(base.F64_add(j, float64(-2.251799813685248e+15)))
c7:
	av = base.I64_extend_i32_u(cJ) | -2212217395085312
	goto aA
cV:
	dW = 9221120237041090560
	goto cW
aB:
	h6 = 0
	cH = Fn1738(m, h6, 4)
	a = m.M
	h7 = *(*int32)(unsafe.Add(a, _consts[5]))
	a9 = cH + h7
	dX = base.I64_trunc_sat_f64_u(base.F64_abs(j))
	*(*int64)(unsafe.Add(a, uint32(a9)+8)) = dX
	*(*int32)(unsafe.Add(a, uint32(a9))) = base.F64_lt(j, float64(0))
	if uint64(dX) < 4294967296 {
		goto c8
	}
	cI = 2
c9:
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = cI
	cJ = cH
	goto c7
c8:
	cI = 1
	goto c9
cX:
	dY = -2243003720663040
	goto cY
c0:
	o9 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = o9
	pa = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = pa
	goto c3
cZ:
	tz = *(*float64)(unsafe.Add(a, uint32(cL)))
	ba = base.I32_trunc_sat_f64_u(tz)
	if cM == ba {
		W = 1
		goto t
	}
	ib = 0
	bb = *(*int32)(unsafe.Add(a, _consts[5]))
	bc = bb + ba
	ic = *(*int32)(unsafe.Add(a, uint32(bc)))
	if ic != cN {
		goto da
	}
	if d0 == 195 {
		goto db
	}
	id = Fn1848(m, cM, ba, cN)
	a = m.M
	W = id
	goto t
da:
	W = ib
	goto t
db:
	oL = *(*int64)(unsafe.Add(a, uint32(bc+4)))
	oM = *(*int64)(unsafe.Add(a, uint32(bb)+uint32(_consts[189])))
	oN = *(*int64)(unsafe.Add(a, uint32(bc+11)))
	oO = *(*int64)(unsafe.Add(a, uint32(bb)+uint32(_consts[190])))
	W = base.B2i32(oL == oM) & base.B2i32(oN == oO)
	goto t
I:
	oU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = oU
	oV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = oV
	goto c1
J:
	o3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = o3
	o4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = o4
	goto c2
K:
	pf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = pf
	pg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = pg
	goto c4
L:
	po = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = po
	pp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = pp
	goto c5
bo:
	if bF == 0 {
		goto al
	}
	pS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = pS
	pT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = pT
	bi = b + 2144
	bG = *(*int64)(unsafe.Add(a, uint32(bi)+8))
	if bG != 1 {
		goto dc
	}
	fu = *(*float64)(unsafe.Add(a, uint32(bi)))
	fv = float64(0)
	am = base.F64_gt(fu, fv) | base.F64_lt(fu, fv)
M:
	if am != 0 {
		N = L
		goto l
	}
	goto al
dc:
	bU = *(*float64)(unsafe.Add(a, uint32(bi)))
	if bG&-129 == 67 {
		iy = 0
		iz = *(*int32)(unsafe.Add(a, _consts[5]))
		iA = *(*int32)(unsafe.Add(a, uint32(iz+base.I32_trunc_sat_f64_u(bU))))
		am = base.B2i32(iA != iy)
		goto M
	}
	if bG == 4 {
		am = base.F64_ne(bU, float64(0))
		goto M
	}
	am = base.B2i32(base.I32_trunc_sat_f64_u(bU) != 0)
	goto M
am:
	p2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = p2
	p3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = p3
	p4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = p4
	p5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = p5
	Fn1037(m, b+6896, b+2080, b+2064)
	a = m.M
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	p6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = p6
	p7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = p7
	goto bp
v:
	qo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = qo
	qp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = qp
	qq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = qq
	qr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = qr
	Fn845(m, b+6896, b+1920, b+1904)
	a = m.M
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	qs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = qs
	qt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = qt
	goto an
bq:
	if L != 1 {
		goto v
	}
	if eu != 1 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = 1
	tI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	tJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = base.F64_add(tI, tJ)
	goto an
bW:
	qB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = qB
	qC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = qC
	goto c
aW:
	qV = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = qV
	qW = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = qW
	goto aY
aV:
	tM = *(*float64)(unsafe.Add(a, uint32(cQ)))
	bm = base.I32_trunc_sat_f64_u(tM)
	if an == bm {
		X = 1
		goto i
	}
	jh = 0
	ji = *(*int32)(unsafe.Add(a, _consts[5]))
	jj = *(*int32)(unsafe.Add(a, uint32(ji+bm)))
	if jj != an {
		goto dd
	}
	if ev == 195 {
		goto de
	}
	jk = Fn1848(m, an, bm, an)
	a = m.M
	X = jk
	goto i
dd:
	X = jh
	goto i
de:
	X = 1
	goto i
u:
	qR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = qR
	qS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = qS
	goto aX
Z:
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l7))) = 0
	bY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	aa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	if aa&-129 == 67 {
		goto df
	}
	if aa != 0 {
		goto dg
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = 0
aC:
	re = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = re
	rf = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = rf
	rg = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = rg
	rh = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = rh
	cS = 0
	cT = *(*int32)(unsafe.Add(a, _consts[6]))
	cU = Fn1738(m, cS, 6)
	a = m.M
	j1 = *(*int32)(unsafe.Add(a, _consts[5]))
	cV = cU + j1
	*(*int32)(unsafe.Add(a, uint32(cV)+4)) = cS
	*(*int32)(unsafe.Add(a, uint32(cV))) = cT + 29
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = base.F64_convert_i32_u(cU)
	j2 = 0
	j3 = Fn1738(m, j2, 6)
	a = m.M
	j4 = *(*int32)(unsafe.Add(a, _consts[5]))
	cW = j3 + j4
	*(*int32)(unsafe.Add(a, uint32(cW)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(cW))) = cT + 28
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = i
	eL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = eL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = i
	ri = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ri
	rj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = rj
	rk = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = rk
	rl = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = rl
	rm = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = rm
	rn = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = rn
	ro = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ro
	rp = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = rp
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = eL
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = i
	rq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = rq
	rr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = rr
	Fn295(m, b+4736, b+768, l2, b+752, b+736, b+720, b+704, b+688, b+672, b+656)
	a = m.M
	j5 = m.ExcPending
	if j5 != 0 {
		goto a
	}
	goto a1
aZ:
	if eD == 0 {
		goto aa
	}
	q2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = q2
	q3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = q3
	bp = b + 896
	bK = *(*int64)(unsafe.Add(a, uint32(bp)+8))
	if bK != 1 {
		goto dh
	}
	fz = *(*float64)(unsafe.Add(a, uint32(bp)))
	fA = float64(0)
	ao = base.F64_gt(fz, fA) | base.F64_lt(fz, fA)
N:
	if ao == 0 {
		goto aa
	}
	goto Z
dh:
	bX = *(*float64)(unsafe.Add(a, uint32(bp)))
	if bK&-129 == 67 {
		jp = 0
		jq = *(*int32)(unsafe.Add(a, _consts[5]))
		jr = *(*int32)(unsafe.Add(a, uint32(jq+base.I32_trunc_sat_f64_u(bX))))
		ao = base.B2i32(jr != jp)
		goto N
	}
	if bK == 4 {
		ao = base.F64_ne(bX, float64(0))
		goto N
	}
	ao = base.B2i32(base.I32_trunc_sat_f64_u(bX) != 0)
	goto N
aD:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = aa
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = bY
	eE = int64(*(*uint8)(unsafe.Add(a, uint32(s)+160)))
	tP = *(*float64)(unsafe.Add(a, uint32(s)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = tP
	eF = 4679415384942575616
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = eF
	eG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = eG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = eE
	q4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = q4
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = eF
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = eG
	q5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = q5
	Fn1171(m, b+4640, b+880, b+864, b+848)
	a = m.M
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	if bq < 6 {
		goto O
	}
	tQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	if base.B2i32(bq == 7)&base.B2i32(base.I32_trunc_sat_f64_u(tQ) == 0) != 0 {
		goto O
	}
	if bq|128 == 195 {
		goto O
	}
	eH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = eH
	q6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = q6
	q7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = q7
	eI = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = eH
	Fn795(m, b+4624, b+832, b+816)
	a = m.M
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
di:
	eJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = eJ
	ra = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ra
	rb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = rb
	eK = 4674755104908247040
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = eK
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = eK
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = eJ
	Fn740(m, l7, b+800, b+784)
	a = m.M
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	rc = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = rc
	rd = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = rd
	goto aC
df:
	g = base.I32_trunc_sat_f64_u(bY)
	js = *(*int32)(unsafe.Add(a, _consts[171]))
	if js != g {
		goto dj
	}
	jt = 0
	*(*int32)(unsafe.Add(a, _consts[172])) = jt
dj:
	ju = *(*int32)(unsafe.Add(a, _consts[173]))
	if ju != g {
		goto dk
	}
	jv = 0
	*(*int32)(unsafe.Add(a, _consts[174])) = jv
dk:
	jw = *(*int32)(unsafe.Add(a, _consts[175]))
	if jw != g {
		goto dl
	}
	jx = 0
	*(*int32)(unsafe.Add(a, _consts[176])) = jx
dl:
	jy = *(*int32)(unsafe.Add(a, _consts[177]))
	if jy != g {
		goto dm
	}
	jz = 0
	*(*int32)(unsafe.Add(a, _consts[178])) = jz
dm:
	jA = *(*int32)(unsafe.Add(a, _consts[179]))
	if jA != g {
		goto dn
	}
	jB = 0
	*(*int32)(unsafe.Add(a, _consts[180])) = jB
dn:
	jC = *(*int32)(unsafe.Add(a, _consts[181]))
	if jC != g {
		goto do
	}
	jD = 0
	*(*int32)(unsafe.Add(a, _consts[182])) = jD
do:
	jE = *(*int32)(unsafe.Add(a, _consts[183]))
	if jE != g {
		goto dp
	}
	jF = 0
	*(*int32)(unsafe.Add(a, _consts[184])) = jF
dp:
	jG = *(*int32)(unsafe.Add(a, _consts[185]))
	if jG != g {
		goto dq
	}
	jH = 0
	*(*int32)(unsafe.Add(a, _consts[186])) = jH
dq:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = 4607182418800017408
	jI = *(*int32)(unsafe.Add(a, _consts[171]))
	if jI != g {
		goto dr
	}
	jJ = 0
	*(*int32)(unsafe.Add(a, _consts[172])) = jJ
dr:
	jK = *(*int32)(unsafe.Add(a, _consts[173]))
	if jK != g {
		goto ds
	}
	jL = 0
	*(*int32)(unsafe.Add(a, _consts[174])) = jL
ds:
	jM = *(*int32)(unsafe.Add(a, _consts[175]))
	if jM != g {
		goto dt
	}
	jN = 0
	*(*int32)(unsafe.Add(a, _consts[176])) = jN
dt:
	jO = *(*int32)(unsafe.Add(a, _consts[177]))
	if jO != g {
		goto du
	}
	jP = 0
	*(*int32)(unsafe.Add(a, _consts[178])) = jP
du:
	jQ = *(*int32)(unsafe.Add(a, _consts[179]))
	if jQ != g {
		goto dv
	}
	jR = 0
	*(*int32)(unsafe.Add(a, _consts[180])) = jR
dv:
	jS = *(*int32)(unsafe.Add(a, _consts[181]))
	if jS != g {
		goto dw
	}
	jT = 0
	*(*int32)(unsafe.Add(a, _consts[182])) = jT
dw:
	jU = *(*int32)(unsafe.Add(a, _consts[183]))
	if jU != g {
		goto dx
	}
	jV = 0
	*(*int32)(unsafe.Add(a, _consts[184])) = jV
dx:
	jW = *(*int32)(unsafe.Add(a, _consts[185]))
	if jW != g {
		goto dy
	}
	jX = 0
	*(*int32)(unsafe.Add(a, _consts[186])) = jX
dy:
	goto aD
dg:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = 2
	cR = base.B2i32(aa != 7) | base.B2i32(base.I32_trunc_sat_f64_u(bY) != 0)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = base.F64_convert_i32_u(cR)
	if cR != 0 {
		goto aD
	}
	goto aC
O:
	q8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = q8
	q9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = q9
	goto di
a0:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = 2
	tR = *(*float64)(unsafe.Add(a, uint32(l9)))
	cX = base.B2i32(eM != 7) | base.B2i32(base.I32_trunc_sat_f64_u(tR) != 0)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = base.F64_convert_i32_u(cX)
	if cX != 1 {
		goto ab
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = fw
	eN = int64(*(*uint8)(unsafe.Add(a, uint32(s)+176)))
	tS = *(*float64)(unsafe.Add(a, uint32(s)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = tS
	az = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = az
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = az
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = az
	rs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = rs
	rt = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = rt
	ru = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ru
	Fn1159(m, b+4656, b+640, b+624, b+608)
	a = m.M
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
	eO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	if 1 < uint64(eO+-1) {
		goto dz
	}
	fB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	fC = float64(0)
	if base.F64_gt(fB, fC)|base.F64_lt(fB, fC) == 1 {
		goto aE
	}
P:
	kG = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if kG != 72 {
		goto dA
	}
	t0 = *(*float64)(unsafe.Add(a, uint32(l6)))
	kH = *(*int32)(unsafe.Add(a, uint32(bo+base.I32_trunc_sat_f64_u(t0))+12))
	if kH == 0 {
		goto dB
	}
	st = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = st
	su = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = su
	sv = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = sv
	sw = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = sw
	Fn1867(m, b+6896, b+128, 68168, 1066440)
	a = m.M
	kI = m.ExcPending
	if kI != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bN
	sx = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = sx
	sy = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = sy
	sz = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = sz
	sA = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = sA
	Fn1159(m, b+4624, b+112, b+96, b+80)
	a = m.M
	kJ = m.ExcPending
	if kJ != 0 {
		goto a
	}
dC:
	sG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = sG
	sH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = sH
dD:
	sR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = sR
	sS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = sS
	goto ab
aE:
	rx = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = rx
	ry = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = ry
	rz = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = rz
	rA = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = rA
	rB = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = rB
	rC = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = rC
	Fn1867(m, b+4608, b+576, 67952, 1066152)
	a = m.M
	ka = m.ExcPending
	if ka != 0 {
		goto a
	}
	eP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	if eP == 0 {
		goto f
	}
	if eP != 7 {
		goto dE
	}
	tT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[162])))
	if base.I32_trunc_sat_f64_u(tT) == 0 {
		goto f
	}
dE:
	eQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(eQ+-1) {
		goto dF
	}
	fF = *(*float64)(unsafe.Add(a, uint32(l5)))
	fG = float64(0)
	if base.F64_gt(fF, fG)|base.F64_lt(fF, fG) == 1 {
		goto aF
	}
e:
	rP = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = rP
	rQ = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = rQ
	Fn1867(m, b+4576, b+480, 67952, 1066368)
	a = m.M
	kh = m.ExcPending
	if kh != 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[165])))
	if bt < 6 {
		goto Q
	}
	tU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	if base.B2i32(bt == 7)&base.B2i32(base.I32_trunc_sat_f64_u(tU) == 0) != 0 {
		goto Q
	}
	if bt|128 == 195 {
		goto Q
	}
	eT = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = eT
	eU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = eU
	rR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = rR
	rS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = rS
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = eU
	Fn795(m, b+6896, b+464, b+448)
	a = m.M
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
	rT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = rT
	rU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = rU
dG:
	eV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = eV
	eW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = eW
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = eW
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = eV
	rX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = rX
	rY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = rY
	Fn740(m, b+4544, b+432, b+416)
	a = m.M
	kj = m.ExcPending
	if kj != 0 {
		goto a
	}
	tV = *(*float64)(unsafe.Add(a, uint32(s)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = tV
	eX = 4679415384942575616
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = eX
	eY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = eY
	eZ = int64(*(*uint8)(unsafe.Add(a, uint32(s)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = eZ
	rZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = rZ
	r0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = r0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eZ
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = eX
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eY
	r1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = r1
	Fn1171(m, b+4512, b+400, b+384, b+368)
	a = m.M
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	if bu < 6 {
		goto R
	}
	tW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	if base.B2i32(bu == 7)&base.B2i32(base.I32_trunc_sat_f64_u(tW) == 0) != 0 {
		goto R
	}
	if bu|128 == 195 {
		goto R
	}
	e0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = e0
	r2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = r2
	r3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = r3
	e1 = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = e1
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = e1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = e0
	Fn795(m, b+4496, b+352, b+336)
	a = m.M
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
dH:
	e2 = 4674755104908247040
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = e2
	e3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = e3
	r6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = r6
	r7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = r7
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e2
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e3
	Fn740(m, b+6896, b+320, b+304)
	a = m.M
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = e4
	r8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = r8
	r9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159])))
	if r9 != 1 {
		goto S
	}
	if e4 != 1 {
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = 1
	tX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	tY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = base.F64_add(tX, tY)
dI:
	aC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	aA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	if aA&-129 != 67 {
		goto dJ
	}
	t = base.I32_trunc_sat_f64_u(aC)
	ko = *(*int32)(unsafe.Add(a, _consts[171]))
	if ko != t {
		goto dK
	}
	kp = 0
	*(*int32)(unsafe.Add(a, _consts[172])) = kp
dK:
	kq = *(*int32)(unsafe.Add(a, _consts[173]))
	if kq != t {
		goto dL
	}
	kr = 0
	*(*int32)(unsafe.Add(a, _consts[174])) = kr
dL:
	ks = *(*int32)(unsafe.Add(a, _consts[175]))
	if ks != t {
		goto dM
	}
	kt = 0
	*(*int32)(unsafe.Add(a, _consts[176])) = kt
dM:
	ku = *(*int32)(unsafe.Add(a, _consts[177]))
	if ku != t {
		goto dN
	}
	kv = 0
	*(*int32)(unsafe.Add(a, _consts[178])) = kv
dN:
	kw = *(*int32)(unsafe.Add(a, _consts[179]))
	if kw != t {
		goto dO
	}
	kx = 0
	*(*int32)(unsafe.Add(a, _consts[180])) = kx
dO:
	ky = *(*int32)(unsafe.Add(a, _consts[181]))
	if ky != t {
		goto dP
	}
	kz = 0
	*(*int32)(unsafe.Add(a, _consts[182])) = kz
dP:
	kA = *(*int32)(unsafe.Add(a, _consts[183]))
	if kA != t {
		goto dQ
	}
	kB = 0
	*(*int32)(unsafe.Add(a, _consts[184])) = kB
dQ:
	kC = *(*int32)(unsafe.Add(a, _consts[185]))
	if kC != t {
		goto dR
	}
	kD = 0
	*(*int32)(unsafe.Add(a, _consts[186])) = kD
dR:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = aA
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = aC
aG:
	sh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = sh
	si = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = si
	sj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = sj
	sk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = sk
	Fn1037(m, b+6896, b+256, b+240)
	a = m.M
	kE = m.ExcPending
	if kE != 0 {
		goto a
	}
	sl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = sl
	sm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = sm
dS:
	sn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = sn
	so = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = so
	sp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = sp
	sq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = sq
	Fn291(m, l9, l2, b+224, b+208)
	a = m.M
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	sr = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = sr
	ss = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = ss
	goto P
dz:
	if eO == 0 {
		goto P
	}
	rv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = rv
	rw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = rw
	br = b + 592
	bL = *(*int64)(unsafe.Add(a, uint32(br)+8))
	if bL != 1 {
		goto dT
	}
	fD = *(*float64)(unsafe.Add(a, uint32(br)))
	fE = float64(0)
	ap = base.F64_gt(fD, fE) | base.F64_lt(fD, fE)
T:
	if ap == 0 {
		goto P
	}
	goto aE
dT:
	bZ = *(*float64)(unsafe.Add(a, uint32(br)))
	if bL&-129 == 67 {
		j7 = 0
		j8 = *(*int32)(unsafe.Add(a, _consts[5]))
		j9 = *(*int32)(unsafe.Add(a, uint32(j8+base.I32_trunc_sat_f64_u(bZ))))
		ap = base.B2i32(j9 != j7)
		goto T
	}
	if bL == 4 {
		ap = base.F64_ne(bZ, float64(0))
		goto T
	}
	ap = base.B2i32(base.I32_trunc_sat_f64_u(bZ) != 0)
	goto T
S:
	sa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = sa
	sb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = sb
	sc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = sc
	sd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = sd
	Fn1037(m, b+6896, b+288, b+272)
	a = m.M
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	se = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = se
	sf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = sf
	goto dI
f:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = 0
	goto S
aF:
	rF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = rF
	rG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = rG
	Fn1867(m, b+4592, b+544, 67952, 1066224)
	a = m.M
	ke = m.ExcPending
	if ke != 0 {
		goto a
	}
	rH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = rH
	rI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = rI
	rJ = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = rJ
	rK = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = rK
	Fn1867(m, b+4560, b+528, 67952, 1066296)
	a = m.M
	kf = m.ExcPending
	if kf != 0 {
		goto a
	}
	fJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	eR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	fK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	eS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163])))
	if eS != 1 {
		goto dU
	}
	if eR != 1 {
		goto e
	}
	if base.F64_ne(fJ, fK) != 0 {
		goto e
	}
	goto f
dF:
	if eQ == 0 {
		goto e
	}
	rD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = rD
	rE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = rE
	bs = b + 560
	bM = *(*int64)(unsafe.Add(a, uint32(bs)+8))
	if bM != 1 {
		goto dV
	}
	fH = *(*float64)(unsafe.Add(a, uint32(bs)))
	fI = float64(0)
	aq = base.F64_gt(fH, fI) | base.F64_lt(fH, fI)
U:
	if aq == 0 {
		goto e
	}
	goto aF
dV:
	b0 = *(*float64)(unsafe.Add(a, uint32(bs)))
	if bM&-129 == 67 {
		kb = 0
		kc = *(*int32)(unsafe.Add(a, _consts[5]))
		kd = *(*int32)(unsafe.Add(a, uint32(kc+base.I32_trunc_sat_f64_u(b0))))
		aq = base.B2i32(kd != kb)
		goto U
	}
	if bM == 4 {
		aq = base.F64_ne(b0, float64(0))
		goto U
	}
	aq = base.B2i32(base.I32_trunc_sat_f64_u(b0) != 0)
	goto U
dU:
	cY = base.I32_wrap_i64(eR)
	cZ = base.I32_wrap_i64(eS)
	if cZ&-129 != 67 {
		goto dW
	}
	if cY&-129 == 67 {
		goto dX
	}
dW:
	if cZ != cY {
		goto e
	}
	if base.I32_trunc_sat_f64_u(fJ) != base.I32_trunc_sat_f64_u(fK) {
		goto e
	}
	goto f
dX:
	rL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = rL
	rM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = rM
	rN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = rN
	rO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = rO
	kg = Fn1850(m, b+512, b+496)
	a = m.M
	if kg == 0 {
		goto e
	}
	goto f
Q:
	rV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = rV
	rW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = rW
	goto dG
R:
	r4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = r4
	r5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = r5
	goto dH
dJ:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = aA
	if aA != 1 {
		goto aG
	}
	sg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165])))
	if sg != 1 {
		goto aG
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = 1
	tZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = base.F64_add(aC, tZ)
	goto dS
dA:
	sI = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = sI
	sJ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = sJ
	sK = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = sK
	sL = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = sL
	Fn1867(m, b+6896, b+192, 68168, 1254576)
	a = m.M
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	t1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = t1
	fc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = fc
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fc
	sM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = sM
	sN = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = sN
	sO = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = sO
	sP = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = sP
	sQ = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = sQ
	Fn1159(m, b+4640, b+176, b+160, b+144)
	a = m.M
	kT = m.ExcPending
	if kT != 0 {
		goto a
	}
	goto dD
dB:
	c0 = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	c1 = 72
	c2 = int32(*(*uint16)(unsafe.Add(a, uint32(c0<<1)+uint32(_consts[1]))))
	bv = c0 * 12
	ar = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[2])))
	kK = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[3])))
	if uint32(kK) <= uint32(ar) {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[2]))) = ar + c2
	kL = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*uint8)(unsafe.Add(a, uint32(kL+int32(uint32(ar)>>4)))) = uint8(c1)
	Y = ar
dZ:
	as = bo + Y
	*(*int64)(unsafe.Add(a, uint32(as)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = Y + 16
	*(*int32)(unsafe.Add(a, uint32(as))) = 0
	sB = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = sB
	sC = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = sC
	c3 = b + 64
	k = *(*float64)(unsafe.Add(a, uint32(c3)))
	e5 = *(*int64)(unsafe.Add(a, uint32(c3)+8))
	e6 = e5 + -1
	if 3 < uint64(e6) {
		goto V
	}
	switch base.I32_wrap_i64(e6) {
	default:
	case 1, 2:
		goto V
	case 3:
		goto d0
	}
	e7 = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(e7) {
		goto d1
	}
	e8 = e7
d2:
	aB = e8
aH:
	kP = 0
	kQ = *(*int32)(unsafe.Add(a, _consts[5]))
	c7 = kQ + Y
	*(*int32)(unsafe.Add(a, uint32(c7))) = 1
	if aB == 0 {
		goto d3
	}
	fa = aB
d4:
	*(*int64)(unsafe.Add(a, uint32(c7+kP)+16)) = fa
	*(*int32)(unsafe.Add(a, uint32(as))) = 1
	fb = 72
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = fb
	*(*float64)(unsafe.Add(a, uint32(b)+4016)) = base.F64_convert_i32_u(Y)
	sD = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	sE = *(*int64)(unsafe.Add(a, uint32(l6)))
	sF = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = sF
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fb
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = sE
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = sD
	Fn804(m, b+4624, b+48, b+32)
	a = m.M
	kR = m.ExcPending
	if kR != 0 {
		goto a
	}
	goto dC
dY:
	kM = Fn1760(m, c2, c1)
	a = m.M
	Y = kM
	goto dZ
V:
	aB = e5<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto aH
d0:
	if base.F64_ge(k, float64(0)) == 0 {
		goto d5
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto V
	}
d5:
	if base.F64_ge(k, float64(2.251799813685248e+15)) == 0 {
		goto aI
	}
	if base.F64_lt(k, float64(2.251804108652544e+15)) == 0 {
		goto aI
	}
	c6 = base.I32_trunc_sat_f64_u(base.F64_add(k, float64(-2.251799813685248e+15)))
d6:
	aB = base.I64_extend_i32_u(c6) | -2212217395085312
	goto aH
d1:
	e8 = 9221120237041090560
	goto d2
aI:
	kN = 0
	c4 = Fn1738(m, kN, 4)
	a = m.M
	kO = *(*int32)(unsafe.Add(a, _consts[5]))
	bw = c4 + kO
	e9 = base.I64_trunc_sat_f64_u(base.F64_abs(k))
	*(*int64)(unsafe.Add(a, uint32(bw)+8)) = e9
	*(*int32)(unsafe.Add(a, uint32(bw))) = base.F64_lt(k, float64(0))
	if uint64(e9) < 4294967296 {
		goto d7
	}
	c5 = 2
d8:
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = c5
	c6 = c4
	goto d6
d7:
	c5 = 1
	goto d8
d3:
	fa = -2243003720663040
	goto d4
a2:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto c
}
func Fn440(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, f int32
	var c, g, h int64
	d = m.G0
	b = d - 2048
	m.G0 = b
	if 33030144 <= uint32(b) {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[10]))
	if uint32(e-b) < 131073 {
		goto a
	}
	Fn390(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, _consts[191])) = g
	h = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, _consts[192])) = h
	m.G0 = b + 2048
	return
b:
	return
}
