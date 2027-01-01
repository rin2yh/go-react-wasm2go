package p10

import (
	base "github.com/rin2yh/goreact/internal/engineserver/base"
	_ "github.com/rin2yh/goreact/internal/engineserver/p9"
	"math"
	"unsafe"
)

func Fn181(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn474(m, b+3248)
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
	aK = Fn1981(m, aJ, 6)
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
	aP = Fn1981(m, gA, 6)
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
	aU = Fn1981(m, gH, 6)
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
	aZ = Fn1981(m, gO, 6)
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
	a5 = Fn1981(m, a4, 6)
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
	ba = Fn1981(m, g1, 6)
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
	bf = Fn1981(m, g8, 6)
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
	eD = 4679708404791377920
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = eD
	eE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = eD
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = eE
	Fn840(m, b+5312, b+2432)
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
	eG = 4679710603814633472
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = eG
	eH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = eG
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = eH
	Fn840(m, b+5312, b+2416)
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
	eK = 4679711703326261248
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = eK
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = eK
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = eJ
	Fn840(m, b+3232, b+2400)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	eL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = eL
	eM = 4679713352593702912
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = eL
	Fn840(m, b+3216, b+2384)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	eN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = eN
	eO = 4679715001861144576
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = eO
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = eO
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = eN
	Fn840(m, b+3200, b+2368)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	eP = 4679716651128586240
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = eP
	eQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = eP
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = eQ
	Fn840(m, b+5312, b+2352)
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
	eS = 4679718300396027904
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = eS
	eT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = eS
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = eT
	Fn840(m, b+5312, b+2336)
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
	eV = 4679719949663469568
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = eV
	eW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = eW
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = eV
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = eW
	Fn840(m, b+5312, b+2320)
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
	eZ = 4679721598930911232
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = eZ
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = eZ
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = eY
	Fn840(m, b+3184, b+2304)
	a = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	e0 = 4679723248198352896
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = e0
	e1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = e1
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = e0
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = e1
	Fn840(m, b+5312, b+2288)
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
	e3 = 4679724347709980672
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = e3
	e4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = e4
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = e3
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = e4
	Fn840(m, b+5312, b+2272)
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
	e7 = 4679725447221608448
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = e7
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = e7
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = e6
	Fn840(m, b+3168, b+2256)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	e8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = e8
	e9 = 4679727096489050112
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = e8
	Fn840(m, b+3152, b+2240)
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
	bJ = Fn1981(m, bI, 6)
	a = m.M
	hY = *(*int32)(unsafe.Add(a, _consts[5]))
	bK = bJ + hY
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(bK))) = e + 9
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = base.F64_convert_i32_u(bJ)
	bL = 0
	bM = Fn1981(m, bL, 6)
	a = m.M
	hZ = *(*int32)(unsafe.Add(a, _consts[5]))
	bN = bM + hZ
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(bN))) = e + 10
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = base.F64_convert_i32_u(bM)
	bO = 0
	bP = Fn1981(m, bO, 6)
	a = m.M
	h0 = *(*int32)(unsafe.Add(a, _consts[5]))
	bQ = bP + h0
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = bO
	*(*int32)(unsafe.Add(a, uint32(bQ))) = e + 11
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = 6
	f9 = base.F64_convert_i32_u(bP)
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = f9
	bR = 0
	bS = Fn1981(m, bR, 6)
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
	Z = Fn2071(m, q, q)
	a = m.M
	b1 = q << 3
	if b1 == ib {
		goto aa
	}
	aa = *(*int32)(unsafe.Add(a, _consts[5]))
	ie = *(*int32)(unsafe.Add(a, uint32(aa+Z)+4))
	base.MemoryCopy(m, aa+ie, aa+72760, b1)
aa:
	if q < 1 {
		goto ab
	}
	ig = 0
	ih = *(*int32)(unsafe.Add(a, _consts[5]))
	ab = 72760
	ac = ig
	ad = ih
ac:
	fb = *(*int64)(unsafe.Add(a, uint32(ad+ab)))
	if fb&-8796093022208 != -1618481116086272 {
		b2 = ad
		goto ad
	}
	ii = Fn2080(m, base.I32_wrap_i64(fb))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(k)+16)) = base.F64_convert_i32_u(ii)
	fc = 72
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = fc
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = fc
	n2 = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(k))) = n2
	Fn2077(m, Z, ac, k)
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
	Fn1003(m, b+5312, b+2224, 1052352, b+2208)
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
	*(*int64)(unsafe.Add(a, uint32(d)+264)) = 4678971732000768000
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
	ci = Fn1981(m, iF, 6)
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
	Fn671(m, b+5312, b+2192, b+2176, 132808088)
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
	Fn727(m, b+3104, b+2160, 72888, b+2144, 1065888, 1)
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
	Fn671(m, b+5312, b+2128, b+2112, 132808088)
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
	cq = Fn1981(m, cp, 6)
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
	Fn727(m, b+5312, b+2096, 72912, b+2080, 1066104, 1)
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
	Fn671(m, b+5312, b+2064, b+2048, 132808088)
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
	ct = Fn1981(m, cs, 6)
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
	Fn727(m, b+5312, b+2032, 73040, b+2016, 1066320, 1)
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
	cw = Fn1981(m, cv, 6)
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
	Fn671(m, b+5312, b+2000, b+1984, 132808088)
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
	Fn674(m, b+5312, b+1968, b+1952, b+1936, 132808088)
	a = m.M
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	i2 = 0
	cy = Fn1981(m, i2, 6)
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
	Fn671(m, b+2672, b+1920, b+1904, 132808088)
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
	Fn681(m, b+5312, b+1888, b+1872)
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
	Fn474(m, b+5312)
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
	Fn674(m, b+3040, b+1856, b+1840, b+1824, 132808088)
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
	Fn727(m, b+5312, b+1808, 16, b+1792, 1066680, 1)
	a = m.M
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = 4678971732000768000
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
	Fn671(m, b+5312, b+1776, b+1760, 132808088)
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
	Fn1307(m, b+5312, b+1744, b+1728, b+1712, b+1696)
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
	Fn727(m, b+5312, b+1680, 73056, b+1664, 1066752, 1)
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
	*(*int64)(unsafe.Add(a, uint32(d)+136)) = 4678837591582179328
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
	ai = Fn2071(m, r, r)
	a = m.M
	cP = r << 3
	if cP == jy {
		goto aE
	}
	aj = *(*int32)(unsafe.Add(a, _consts[5]))
	jB = *(*int32)(unsafe.Add(a, uint32(aj+ai)+4))
	base.MemoryCopy(m, aj+jB, aj+73128, cP)
aE:
	if r < 1 {
		goto aF
	}
	jC = 0
	jD = *(*int32)(unsafe.Add(a, _consts[5]))
	ak = 73128
	al = jC
	am = jD
aG:
	fG = *(*int64)(unsafe.Add(a, uint32(am+ak)))
	if fG&-8796093022208 != -1618481116086272 {
		cQ = am
		goto aH
	}
	jE = Fn2080(m, base.I32_wrap_i64(fG))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(l)+16)) = base.F64_convert_i32_u(jE)
	fH = 72
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = fH
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = fH
	pg = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(l))) = pg
	Fn2077(m, ai, al, l)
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
	Fn1003(m, b+5312, b+1648, 1052424, b+1632)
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
	jL = Fn975(m)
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
	Fn2110(m, b+5312, b+1616, 72264, 1052496)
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
	fL = 4679763930128580608
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = fL
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = V
	fM = 4679764479884394496
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = fM
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = fL
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = fM
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = V
	Fn695(m, b+5312, b+1600, b+1584)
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
	Fn2110(m, b+5312, b+1568, 73176, 1066824)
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
	c8 = Fn1981(m, c7, 6)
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
	dd = Fn1981(m, kd, 6)
	a = m.M
	ke = *(*int32)(unsafe.Add(a, _consts[5]))
	de = dd + ke
	*(*int32)(unsafe.Add(a, uint32(de)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(de))) = e + 38
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = base.F64_convert_i32_u(dd)
	kf = 0
	df = Fn1981(m, kf, 6)
	a = m.M
	kg = *(*int32)(unsafe.Add(a, _consts[5]))
	dg = df + kg
	*(*int32)(unsafe.Add(a, uint32(dg)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(dg))) = e + 40
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = 6
	ge = base.F64_convert_i32_u(df)
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = ge
	kh = 0
	dh = Fn1981(m, kh, 6)
	a = m.M
	ki = *(*int32)(unsafe.Add(a, _consts[5]))
	di = dh + ki
	*(*int32)(unsafe.Add(a, uint32(di)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(di))) = e + 42
	kj = 0
	dj = Fn1981(m, kj, 6)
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
	as = Fn2071(m, t, t)
	a = m.M
	ds = t << 3
	if ds == kv {
		goto a1
	}
	at = *(*int32)(unsafe.Add(a, _consts[5]))
	ky = *(*int32)(unsafe.Add(a, uint32(at+as)+4))
	base.MemoryCopy(m, at+ky, at+74216, ds)
a1:
	if t < 1 {
		goto a2
	}
	kz = 0
	kA = *(*int32)(unsafe.Add(a, _consts[5]))
	au = 74216
	av = kz
	aw = kA
a3:
	fT = *(*int64)(unsafe.Add(a, uint32(aw+au)))
	if fT&-8796093022208 != -1618481116086272 {
		dt = aw
		goto a4
	}
	kB = Fn2080(m, base.I32_wrap_i64(fT))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(n)+16)) = base.F64_convert_i32_u(kB)
	fU = 72
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = fU
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = fU
	pN = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(n))) = pN
	Fn2077(m, as, av, n)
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
	Fn1003(m, b+5312, b+1504, 1052856, b+1488)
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
	Fn727(m, b+5312, b+1472, 74256, b+1456, 1070352, 1)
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
	Fn727(m, b+5312, b+1440, 74272, b+1424, 1070424, 1)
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
	Fn727(m, b+5312, b+1408, 74288, b+1392, 1070496, 1)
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
	Fn727(m, b+5312, b+1376, 74304, b+1360, 1070568, 1)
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
	Fn727(m, b+5312, b+1344, 74320, b+1328, 1070640, 1)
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
	Fn727(m, b+5312, b+1312, 74336, b+1296, 1070712, 1)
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
	Fn727(m, b+5312, b+1280, 74360, b+1264, 1070784, 1)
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
	Fn727(m, b+5312, b+1248, 74376, b+1232, 1070856, 1)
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
	Fn727(m, b+5312, b+1216, 74392, b+1200, 1070928, 1)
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
	Fn727(m, b+5312, b+1184, 74416, b+1168, 1071000, 1)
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
	Fn681(m, b+5312, b+1152, b+1136)
	a = m.M
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
	kX = 0
	dA = Fn1981(m, kX, 6)
	a = m.M
	kY = *(*int32)(unsafe.Add(a, _consts[5]))
	dB = dA + kY
	*(*int32)(unsafe.Add(a, uint32(dB)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(dB))) = e + 45
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = base.F64_convert_i32_u(dA)
	f0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = f0
	f1 = 4679856838861127680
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
	Fn631(m, b+5312, b+1120, b+1104, b+1088)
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
	Fn727(m, b+5312, b+1072, 74488, b+1056, 1071216, 1)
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
	Fn727(m, b+5312, b+1040, 74536, b+1024, 1072080, 1)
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
	dD = Fn1981(m, dC, 6)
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
	Fn727(m, b+5312, b+1008, 74584, b+992, 1072224, 1)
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
	dG = Fn1981(m, dF, 6)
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
	Fn727(m, b+5312, b+976, 74600, b+960, 1072296, 1)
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
	dI = Fn1981(m, k9, 6)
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
	Fn727(m, b+5312, b+944, 74616, b+928, 1073016, 1)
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
	dK = Fn1981(m, ld, 6)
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
	Fn727(m, b+5312, b+912, 74744, b+896, 1073088, 1)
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
	dM = Fn1981(m, lh, 6)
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
	Fn727(m, b+5312, b+880, 74976, b+864, 1073520, 1)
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
	dP = Fn1981(m, dO, 6)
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
	Fn727(m, b+5312, b+848, 75016, b+832, 1073592, 1)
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
	dR = Fn1981(m, lo, 6)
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
	Fn727(m, b+5312, b+816, 75072, b+800, 1073664, 1)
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
	Fn727(m, b+5312, b+784, 75136, b+768, 1073736, 1)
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
	dT = Fn1981(m, lt, 6)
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
	Fn727(m, b+5312, b+752, 75160, b+736, 1075464, 1)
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
	dV = Fn1981(m, lx, 6)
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
	Fn727(m, b+5312, b+720, 75272, b+704, 1075536, 1)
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
	Fn727(m, b+5312, b+688, 75336, b+672, 1075608, 1)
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
	dX = Fn1981(m, lC, 6)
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
	Fn727(m, b+5312, b+656, 75360, b+640, 1075824, 1)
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
	dZ = Fn1981(m, lG, 6)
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
	Fn727(m, b+5312, b+624, 75416, b+608, 1075968, 1)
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
	d1 = Fn1981(m, lK, 6)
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
	Fn727(m, b+5312, b+592, 75424, b+576, 1076184, 1)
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
	d3 = Fn1981(m, lO, 6)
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
	Fn727(m, b+5312, b+560, 75448, b+544, 1076400, 1)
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
	d5 = Fn1981(m, lS, 6)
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
	Fn727(m, b+5312, b+528, 75464, b+512, 1076616, 1)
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
	d8 = Fn1981(m, d7, 6)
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
	Fn727(m, b+5312, b+496, 75480, b+480, 1076688, 1)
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
	ea = Fn1981(m, lZ, 6)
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
	Fn727(m, b+5312, b+464, 75504, b+448, 1076904, 1)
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
	ec = Fn1981(m, l6, 6)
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
	Fn727(m, b+5312, b+432, 75528, b+416, 1077120, 1)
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
	ee = Fn1981(m, ma, 6)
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
	Fn727(m, b+5312, b+400, 75544, b+384, 1077336, 1)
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
	eg = Fn1981(m, me, 6)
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
	Fn727(m, b+5312, b+368, 75568, b+352, 1077552, 1)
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
	ei = Fn1981(m, mi, 6)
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
	Fn727(m, b+5312, b+336, 75584, b+320, 1077768, 1)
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
	ek = Fn1981(m, mm, 6)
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
	Fn727(m, b+5312, b+304, 75608, b+288, 1077984, 1)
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
	em = Fn1981(m, mq, 6)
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
	Fn727(m, b+5312, b+272, 75632, b+256, 1078200, 1)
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
	eo = Fn1981(m, mu, 6)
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
	Fn727(m, b+5312, b+240, 75656, b+224, 1078416, 1)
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
	eq = Fn1981(m, my, 6)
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
	Fn727(m, b+5312, b+208, 75672, b+192, 1078632, 1)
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
	es = Fn1981(m, mC, 6)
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
	Fn727(m, b+5312, b+176, 75696, b+160, 1078848, 1)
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
	eu = Fn1981(m, mG, 6)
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
	Fn727(m, b+5312, b+144, 75712, b+128, 1079064, 1)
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
	ew = Fn1981(m, mK, 6)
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
	Fn727(m, b+5312, b+112, 75728, b+96, 1079280, 1)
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
	ey = Fn1981(m, mO, 6)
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
	Fn727(m, b+5312, b+80, 75744, b+64, 1079496, 1)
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
	eA = Fn1981(m, mS, 6)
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
	Fn727(m, b+5312, b+48, 75768, b+32, 1079712, 1)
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
	f7 = 4679945899302977536
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = f7
	uX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	uY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = f7
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f6
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = uY
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = uX
	Fn727(m, b+5312, b+16, 75792, b, 1079784, 1)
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
	gm = Fn2003(m, aD, 37)
	a = m.M
	c = gm
	goto E
V:
	h6 = Fn2003(m, bW, 7)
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
	iy = Fn2003(m, cb, 7)
	a = m.M
	A = iy
	goto ai
aj:
	ce = cc
	goto ak
am:
	iM = Fn2003(m, cl, 7)
	a = m.M
	D = iM
	goto an
ao:
	co = cm
	goto ap
bE:
	Fn2001(m, 42, 72808)
	a = m.M
	nv = m.ExcPending
	if nv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	Fn2001(m, 42, 72808)
	a = m.M
	nu = m.ExcPending
	if nu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	Fn2001(m, 42, 72808)
	a = m.M
	nt = m.ExcPending
	if nt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	Fn2001(m, 42, 72808)
	a = m.M
	ns = m.ExcPending
	if ns != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	Fn2001(m, 42, 72808)
	a = m.M
	nr = m.ExcPending
	if nr != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	Fn2001(m, 42, 72808)
	a = m.M
	nq = m.ExcPending
	if nq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
by:
	Fn2001(m, 42, 72808)
	a = m.M
	np = m.ExcPending
	if np != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	Fn2001(m, 42, 72808)
	a = m.M
	no = m.ExcPending
	if no != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	Fn2001(m, 42, 72808)
	a = m.M
	nn = m.ExcPending
	if nn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	Fn2001(m, 42, 72808)
	a = m.M
	nm = m.ExcPending
	if nm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	Fn2001(m, 42, 72808)
	a = m.M
	nl = m.ExcPending
	if nl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	Fn2001(m, 42, 72808)
	a = m.M
	nk = m.ExcPending
	if nk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	Fn2001(m, 42, 72808)
	a = m.M
	nj = m.ExcPending
	if nj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
br:
	Fn2001(m, 42, 72808)
	a = m.M
	ni = m.ExcPending
	if ni != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	Fn2001(m, 42, 72808)
	a = m.M
	nh = m.ExcPending
	if nh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	Fn2001(m, 42, 72808)
	a = m.M
	ng = m.ExcPending
	if ng != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	Fn2001(m, 42, 72808)
	a = m.M
	nf = m.ExcPending
	if nf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	Fn2001(m, 42, 72808)
	a = m.M
	ne = m.ExcPending
	if ne != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	Fn2001(m, 42, 72808)
	a = m.M
	nd = m.ExcPending
	if nd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	Fn2001(m, 42, 72808)
	a = m.M
	nc = m.ExcPending
	if nc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	Fn2001(m, 42, 72808)
	a = m.M
	nb = m.ExcPending
	if nb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	Fn2001(m, 42, 72808)
	a = m.M
	na = m.ExcPending
	if na != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	Fn2001(m, 42, 72808)
	a = m.M
	m9 = m.ExcPending
	if m9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	Fn2001(m, 42, 72808)
	a = m.M
	m8 = m.ExcPending
	if m8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	Fn2001(m, 42, 72808)
	a = m.M
	m7 = m.ExcPending
	if m7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	Fn2001(m, 42, 72808)
	a = m.M
	m6 = m.ExcPending
	if m6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
be:
	Fn2001(m, 42, 72808)
	a = m.M
	m5 = m.ExcPending
	if m5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	Fn2001(m, 42, 72808)
	a = m.M
	m4 = m.ExcPending
	if m4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	Fn2001(m, 42, 72808)
	a = m.M
	m3 = m.ExcPending
	if m3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	Fn2001(m, 42, 72808)
	a = m.M
	m2 = m.ExcPending
	if m2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	Fn2001(m, 42, 72808)
	a = m.M
	m1 = m.ExcPending
	if m1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	Fn2001(m, 42, 72808)
	a = m.M
	m0 = m.ExcPending
	if m0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
as:
	Fn2001(m, 42, 72808)
	a = m.M
	mZ = m.ExcPending
	if mZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	Fn2001(m, 42, 72808)
	a = m.M
	mY = m.ExcPending
	if mY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	Fn2001(m, 42, 72808)
	a = m.M
	mX = m.ExcPending
	if mX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
at:
	i8 = Fn2003(m, cB, 7)
	a = m.M
	G = i8
	goto au
av:
	cE = cC
	goto aw
az:
	ju = Fn2003(m, cJ, 7)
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
		Fn1982(m, g+32, o)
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
	Fn1045(m, g+32, g)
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
	j5 = Fn2091(m, c5, ao, c6)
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
	Fn2110(m, b+5312, b+1520, 73176, 1066896)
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
	kp = Fn2003(m, dn, 7)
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
	kT = Fn2003(m, dw, 7)
	a = m.M
	R = kT
	goto a8
a9:
	dz = dx
	goto ba
}
func Fn349(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	a := m.M
	var fJ, b, fK, fL, bY, fM, fN, d, bZ, aD, fO, fP, fQ, b0, b1, b2 int32
	var b3, aE, fR, aF, aG, fS, fT, O, b4, b5, b6, aH, fU, aI, aJ, fV int32
	var fW, fX, fY, fZ, f0, P, aK, b7, b8, aL, f1, f2, f3, b9, f4, f5 int32
	var f6, f7, F, ab, ca, f8, Q, G, f9, l, cb, cc, ga, ac, R, H int32
	var gb, n, cd, ce, gc, ad, gd, o, ge, gf, gg, gh, gi, gj, gk, gl int32
	var gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, cf, gB int32
	var gC, aM, aN, aO, gD, cg, ae, aP, gE, gF, gG, gH, S, aQ, gI, gJ int32
	var af, ch, gK, aR, gL, gM, gN, ag, ah, gO, gP, ai, gQ, ci, gR, gS int32
	var gT, gU, cj, z, gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6 int32
	var ck, g7, g8, p, g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, hk int32
	var hl, hm, hn, ho, hp, aS, hq, aT, hr, hs, ht, aj, hu, hv, I, hw int32
	var hx, e, cl, aU, hy, hz, hA, cm, cn, co, cp, aV, hB, aW, aX, hC int32
	var hD, J, cq, cr, cs, aY, hE, aZ, a0, hF, hG, hH, hI, hJ, hK, T int32
	var hL, ct, K, hM, hN, f, cu, a1, hO, hP, hQ, cv, cw, cx, cy, a2 int32
	var hR, a3, a4, hS, hT, U, hU, hV, hW, hX, hY, cz, hZ, h0, a5, a6 int32
	var a7, cA, cB, cC, a8, ak, h1, h2, h3, V, al, cD, h4, cE, h5, a9 int32
	var cF, cG, h6, h7, cH, h8, cI, cJ, cK, ba, h9, bb, bc, ia, ib, W int32
	var ic, id, bd, ie, ig, be, ih, ii, bf, ij, ik, bg, il, im, in, io int32
	var ip, iq, ir, is, it, bh, iu, iv, bi, iw, ix, iy, am, iz, iA, iB int32
	var iC, iD, iE, cL, iF, iG, cM, q, iH, iI, iJ, iK, iL, iM, iN, iO int32
	var iP, iQ, iR, iS, iT, iU, iV, iW, r, iX, iY, iZ, i0, i1, i2, i3 int32
	var i4, i5, i6, i7, i8, i9, ja, jb, jc, jd, bj, bk, bl, je, cN, an int32
	var bm, jf, jg, jh, ji, X, jj, bn, jk, jl, cO, s, jm, bo, jn, jo int32
	var jp, ao, cP, g, jq, jr, js, jt, ju, jv, jw, jx, jy, jz, jA, jB int32
	var jC, jD, jE, jF, jG, jH, jI, jJ, jK, jL, jM, jN, jO, jP, jQ, jR int32
	var jS, jT, jU, jV, jW, bp, jX, jY, cQ, cR, cS, jZ, cT, j0, j1, j2 int32
	var cU, j3, cV, j4, bq, j5, j6, j7, ap, j8, br, j9, ka, kb, aq, kc int32
	var kd, cW, cX, ke, kf, bs, kg, kh, ki, bt, kj, kk, kl, t, km, kn int32
	var ko, kp, kq, kr, ks, kt, ku, kv, kw, kx, ky, kz, kA, kB, kC, kD int32
	var kE, cY, cZ, c0, bu, ar, kF, kG, kH, Y, as, c1, kI, c2, kJ, bv int32
	var c3, c4, kK, kL, c5, kM, kN, kO, kP, bw, bx, by int32
	var c, c6, kQ, kR, c7, A, c8, c9, kS, kT, kU, da, db, dc, kV, kW int64
	var kX, kY, kZ, k0, dd, de, df, k1, k2, dg, dh, k3, k4, di, dj, k5 int64
	var k6, dk, k7, k8, bz, k9, la, lb, lc, ld, dl, le, lf, lg, dm, lh int64
	var li, lj, lk, ll, dn, lm, ln, lo, do, lp, lq, lr, ls, lt, lu, lv int64
	var lw, bA, lx, ly, at, lz, lA, lB, lC, u, lD, lE, lF, lG, lH, lI int64
	var lJ, lK, lL, lM, lN, lO, lP, lQ, lR, lS, lT, lU, lV, lW, dp, lX int64
	var lY, dq, lZ, ma, dr, ds, dt, mb, mc, md, me, mf, mg, du, dv, mh int64
	var mi, mj, mk, ml, mm, dw, au, mn, mo, mp, dx, mq, mr, bB, Z, ms int64
	var mt, mu, mv, mw, mx, my, mz, mA, B, mB, mC, mD, mE, mF, mG, mH int64
	var mI, mJ, mK, mL, mM, mN, mO, mP, mQ, dy, dz, mR, dA, mS, mT, mU int64
	var mV, mW, mX, mY, mZ, m0, m1, m2, m3, m4, m5, m6, m7, m8, m9, na int64
	var v, nb, nc, nd, ne, nf, ng, nh, ni, nj, nk, dB, nl, nm, nn, no int64
	var np, nq, nr, ns, nt, nu, nv, nw, bC, nx, ny, nz, nA, nB, nC, nD int64
	var dC, nE, nF, bD, dD, dE, dF, dG, nG, nH, nI, nJ, nK, nL, nM, nN int64
	var dH, C, dI, dJ, nO, nP, nQ, nR, nS, dK, nT, nU, nV, nW, nX, nY int64
	var dL, nZ, n0, dM, n1, n2, n3, dN, D, dO, dP, n4, n5, n6, n7, n8 int64
	var dQ, n9, oa, ob, oc, od, oe, w, of, og, oh, oi, oj, ok, ol, om int64
	var on, oo, op, oq, or, os, ot, ou, ov, ow, ox, oy, oz, oA, dR, dS int64
	var dT, dU, dV, av, dW, x, dX, oB, oC, oD, oE, oF, dY, oG, oH, oI int64
	var oJ, oK, oL, dZ, d0, d1, d2, d3, oM, d4, oN, oO, d5, oP, oQ, d6 int64
	var d7, oR, oS, d8, oT, d9, ea, oU, oV, oW, oX, oY, oZ, eb, ec, o0 int64
	var o1, o2, o3, o4, o5, ed, ee, o6, o7, o8, o9, pa, pb, ef, eg, pc int64
	var pd, eh, pe, ei, ej, pf, pg, ph, pi, pj, pk, ek, el, pl, pm, em int64
	var en, h, pn, po, pp, pq, eo, pr, ps, pt, pu, pv, pw, px, py, pz int64
	var pA, pB, pC, pD, pE, pF, pG, pH, ep, L, pI, pJ, pK, pL, bE, pM int64
	var pN, pO, bF, pP, pQ, bG, bH, eq, pR, pS, er, pT, pU, pV, pW, pX int64
	var pY, pZ, p0, p1, p2, p3, p4, y, p5, p6, p7, p8, p9, qa, qb, qc int64
	var qd, qe, es, qf, qg, qh, qi, qj, qk, ql, qm, qn, qo, aw, qp, N int64
	var bI, qq, qr, qs, qt, qu, qv, qw, qx, qy, qz, ax, qA, qB, qC, qD int64
	var qE, qF, qG, qH, et, eu, ev, qI, qJ, ew, qK, qL, ex, qM, qN, ey int64
	var ez, qO, qP, qQ, qR, eA, qS, qT, ay, qU, qV, qW, eB, qX, qY, bJ int64
	var aa, eC, eD, eE, qZ, q0, eF, q1, q2, eG, q3, q4, eH, q5, q6, eI int64
	var q7, q8, q9, ra, rb, rc, i, eJ, rd, re, rf, rg, rh, ri, rj, rk int64
	var rl, rm, eK, eL, az, rn, ro, rp, eM, rq, rr, bK, rs, rt, ru, rv int64
	var rw, rx, eN, eO, ry, rz, bL, rA, rB, rC, rD, rE, rF, eP, eQ, rG int64
	var rH, rI, rJ, rK, rL, eR, eS, rM, rN, rO, rP, rQ, rR, eT, eU, rS int64
	var rT, eV, eW, eX, rU, rV, rW, eY, rX, rY, eZ, rZ, r0, e0, e1, r1 int64
	var r2, e2, r3, r4, r5, r6, r7, r8, r9, sa, aA, sb, sc, sd, se, sf int64
	var sg, sh, si, sj, sk, sl, sm, sn, so, sp, e3, e4, e5, e6, e7, aB int64
	var e8, e9, sq, sr, ss, st, su, sv, sw, fa, sx, sy, sz, sA, sB, sC int64
	var sD, sE, sF, fb, fc, sG, sH, sI, sJ int64
	var sK, sL, sM, sN, sO, sP, bM, bN, fd, sQ, sR, sS, sT, sU, sV, sW float64
	var sX, sY, sZ, fe, s0, s1, s2, s3, ff, fg, fh, fi, bO, E, s4, s5 float64
	var s6, s7, s8, s9, ta, fj, fk, fl, fm, fn, fo, bP, tb, tc, td, te float64
	var tf, tg, th, ti, fp, bQ, tj, j, tk, tl, tm, tn, to, tp, fq, fr float64
	var fs, ft, bR, tq, tr, ts, tt, tu, tv, bS, bT, tw, tx, ty, tz, fu float64
	var fv, fw, fx, fy, bU, bV, tA, tB, tC, tD, fz, fA, fB, fC, bW, tE float64
	var fD, fE, fF, fG, bX, fH, fI, tF, tG, tH, tI, tJ, aC, tK, k, tL float64
	var tM float64
	_ = gQ
	fJ = m.G0
	b = fJ - 6832
	m.G0 = b
	if 33030144 <= uint32(b+4768) {
		goto W
	}
	fK = *(*int32)(unsafe.Add(a, _consts[10]))
	if uint32(fK-(b+4768)) < 131073 {
		goto W
	}
	Fn474(m, b+4768)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
W:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = c
	c6 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	bY = base.I32_wrap_i64(c6)
	switch bY {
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
	if bY == 195 {
		goto X
	}
aM:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = 4665148671816368128
b:
	da = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = db
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = da
	b1 = b + 3424
	b2 = 2584
	b3 = 9
	dc = *(*int64)(unsafe.Add(a, uint32(b1)+8))
	if dc&-129 == 67 {
		goto aQ
	}
	O = 0
g:
	if O != 0 {
		goto aR
	}
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = k0
	b4 = b + 3408
	b5 = 73208
	b6 = 7
	dd = *(*int64)(unsafe.Add(a, uint32(b4)+8))
	if dd&-129 == 67 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 4607182418800017408
Y:
	qy = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = qy
	qz = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = qz
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = ax
	qA = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = qA
	qB = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = qB
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ax
	qC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = qC
	qD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = qD
	Fn1300(m, b+6816, b+1040, b+1024, b+1008)
	a = m.M
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	qE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(l9)+8)) = qE
	qF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(l9))) = qF
	qG = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = qG
	qH = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = qH
	cN = b + 992
	an = 0
	et = *(*int64)(unsafe.Add(a, uint32(cN)+8))
	if et&-129 == 67 {
		goto aV
	}
	X = 0
i:
	if X == 0 {
		goto aW
	}
	eu = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = eu
	ev = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = ev
	qI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = qI
	qJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = qJ
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = eu
	Fn347(m, b+4688, b, b+976, b+960)
	a = m.M
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	if bn < 6 {
		goto u
	}
	ty = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	if base.B2i32(bn == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ty) == 0) != 0 {
		goto u
	}
	if bn|128 == 195 {
		goto u
	}
	ew = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = ew
	qK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = qK
	qL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = qL
	ex = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ex
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ex
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ew
	Fn660(m, b+4672, b+944, b+928)
	a = m.M
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
aX:
	ey = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = ey
	ez = 4679789768651833344
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ey
	qO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = qO
	qP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = qP
	Fn897(m, b+4704, b+912, b+896)
	a = m.M
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
aY:
	cO = *(*int32)(unsafe.Add(a, _consts[5]))
	s = cO + l2
	eA = int64(*(*uint8)(unsafe.Add(a, uint32(s)+144)))
	tz = *(*float64)(unsafe.Add(a, uint32(s)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = tz
	qS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = qS
	qT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = qT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 37
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = ay
	fu = base.F64_convert_i32_u(l2)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = fu
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = eA
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = eA
	qU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = qU
	qV = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = qV
	qW = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = qW
	Fn1300(m, b+4176, b+880, b+864, b+848)
	a = m.M
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	eB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	if 1 < uint64(eB+-1) {
		goto aZ
	}
	fv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	fw = float64(0)
	if base.F64_gt(fv, fw)|base.F64_lt(fv, fw) == 1 {
		goto Z
	}
aa:
	eK = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	if eK != 0 {
		goto a0
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = 0
ab:
	sE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = sE
	sF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = sF
a1:
	kP = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if kP == 0 {
		goto a2
	}
	fb = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = fb
	fc = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = fc
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fc
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fb
	sG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = sG
	sH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = sH
	bw = b + 16
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	if bx < 6 {
		goto ac
	}
	if bx&2147483519 == 67 {
		goto ac
	}
	tM = *(*float64)(unsafe.Add(a, uint32(bw)))
	if base.B2i32(bx != 7)|base.B2i32(base.I32_trunc_sat_f64_u(tM) != 0) != 0 {
		by = bw
		goto a3
	}
ac:
	by = b
a3:
	sI = *(*int64)(unsafe.Add(a, uint32(by)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = sI
	sJ = *(*int64)(unsafe.Add(a, uint32(by)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = sJ
c:
	m.G0 = b + 6832
	return
a:
	return
X:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = 4642648265865560064
	goto b
aP:
	kQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = kR
	fM = 0
	fN = m.G0
	d = fN - 48
	m.G0 = d
	bZ = *(*int32)(unsafe.Add(a, _consts[5]))
	sK = *(*float64)(unsafe.Add(a, uint32(b+3440)))
	aD = bZ + base.I32_trunc_sat_f64_u(sK)
	fO = *(*int32)(unsafe.Add(a, uint32(aD)))
	if fO == fM {
		goto a4
	}
	fP = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	if fP != 0 {
		goto a5
	}
a4:
	c7 = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = c7
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = c7
j:
	c9 = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = c9
	kS = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = kS
	b0 = base.I32_wrap_i64(c9)
	if b0 == 33 {
		goto a6
	}
	if b0 != 6 {
		goto a7
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = 4665131079630323712
ad:
	m.G0 = d + 48
	goto b
aN:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = 4679768328175091712
	goto b
aO:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = 4665131079630323712
	goto b
aJ:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = 4657900691166068736
	goto b
aL:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = 4679767228663463936
	goto b
aK:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = 4658340495817179136
	goto b
a5:
	fQ = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	A = *(*int64)(unsafe.Add(a, uint32(bZ+fQ)))
	if A == 0 {
		c8 = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = c8
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = c8
		goto j
	}
	if !(18444492273895866367 < uint64(A)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = A
		goto j
	}
	if A&4398046511104 != 0 {
		Fn1982(m, d+32, A)
		a = m.M
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(A)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(A))
	goto j
a7:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = 4665148671816368128
	goto ad
a6:
	kT = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = kU
	Fn1045(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = 195
	sL = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(sL))
	goto ad
ae:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	if b7|128 != 195 {
		goto d
	}
	b8 = *(*int32)(unsafe.Add(a, _consts[5]))
	sP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	aL = b8 + base.I32_trunc_sat_f64_u(sP)
	f1 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if f1 != 6 {
		goto d
	}
	if b7 != 195 {
		goto a8
	}
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+4)))
	b9 = f2
a9:
	switch b9&65535 + -98 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 0
	lZ = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = lZ
	ma = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = ma
	cg = b + 2912
	ae = 0
	dr = *(*int64)(unsafe.Add(a, uint32(cg)+8))
	if dr&-129 == 67 {
		goto be
	}
	S = 0
k:
	if S == 0 {
		goto bf
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = 4679789768651833344
bg:
	ml = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = 37
	mm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = base.F64_convert_i32_u(l2)
	af = *(*int32)(unsafe.Add(a, _consts[5]))
	ch = af + l2
	dw = int64(*(*uint8)(unsafe.Add(a, uint32(ch)+144)))
	s3 = *(*float64)(unsafe.Add(a, uint32(ch)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = s3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = ml
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = mm
	au = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = dw
	mn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = mn
	mo = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = mo
	mp = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = mp
	Fn1300(m, b+3888, b+2832, b+2816, b+2800)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	if 1 < uint64(dx+-1) {
		goto bh
	}
	ff = *(*float64)(unsafe.Add(a, uint32(b)+3888))
	fg = float64(0)
	if base.F64_gt(ff, fg)|base.F64_lt(ff, fg) == 1 {
		goto af
	}
ag:
	nA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = nA
	nB = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = nB
	Fn342(m, b+4400, l2, b+2352)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	if aS == 33 {
		goto bi
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 2
	hq = base.B2i32(aS == 6)
	if aS == 6 {
		goto bj
	}
	fk = float64(0)
bk:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = fk
	if hq == 0 {
		goto ah
	}
	nC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = nC
	nD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = nD
	Fn581(m, b+3792, b+2336)
	a = m.M
	dC = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	if 1 < uint64(dC+-1) {
		goto bl
	}
	fl = *(*float64)(unsafe.Add(a, uint32(b)+3792))
	fm = float64(0)
	if base.F64_gt(fl, fm)|base.F64_lt(fl, fm) == 1 {
		goto ai
	}
aj:
	py = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = py
	pz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = pz
	pA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = pA
	pB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = pB
	Fn1311(m, b+6816, b+2240, b+2224)
	a = m.M
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	pC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = pC
	pD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = pD
bm:
	pE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = pE
	pF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = pF
bn:
	pG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = pG
	pH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(l5))) = pH
	ep = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = 0
	is = 0
	it = *(*int32)(unsafe.Add(a, _consts[6]))
	bh = is
	L = ep
ak:
	pI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = pI
	pJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = pJ
	Fn1309(m, l8, b+2112)
	a = m.M
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	pK = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = pK
	pL = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = pL
	Fn2110(m, b+6816, b+2096, 4384, 1068984)
	a = m.M
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = bE
	pM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = pM
	if 1 < uint64(bE+-1) {
		goto bo
	}
	fq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	fr = float64(0)
	if base.F64_gt(fq, fr)|base.F64_lt(fq, fr) == 1 {
		N = L
		goto l
	}
al:
	pP = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = pP
	pQ = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = pQ
	Fn2110(m, b+6816, b+2064, 4392, 1069056)
	a = m.M
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = bH
	*(*int64)(unsafe.Add(a, uint32(l8)+8)) = bG
	*(*int64)(unsafe.Add(a, uint32(l8))) = bH
	eq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = eq
	pR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = pR
	pS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = pS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = bG
	er = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = er
	tq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = base.F64_add(tq, float64(1))
	pT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = pT
	pU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = pU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = eq
	Fn347(m, b+4576, b, b+2048, b+2032)
	a = m.M
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	pV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	if pV != 1 {
		goto am
	}
	pW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	if pW != 1 {
		goto am
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = 1
	tr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	ts = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = base.F64_add(tr, ts)
bp:
	if bh&1 == 0 {
		iC = 0
		iD = Fn1981(m, iC, 6)
		a = m.M
		iE = *(*int32)(unsafe.Add(a, _consts[5]))
		cL = iD + iE
		*(*int32)(unsafe.Add(a, uint32(cL)+4)) = l2
		*(*int32)(unsafe.Add(a, uint32(cL))) = it + 28
	}
	p3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = p3
	p4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = p4
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = y
	p5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = p5
	p6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = p6
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = y
	p7 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = p7
	p8 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = p8
	p9 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = p9
	qa = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = qa
	qb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = qb
	qc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = qc
	qd = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = qd
	qe = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = qe
	Fn349(m, b+4560, b+1984, l2, b+1968, b+1952, b+1936, b+1920, b+1904, b+1888, b+1872)
	a = m.M
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	es = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	if L&4294967167 != 67 {
		goto bq
	}
	if es&4294967167 != 67 {
		goto v
	}
	qf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = qf
	qg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = qg
	qh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = qh
	qi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = qi
	Fn2086(m, b+4544, b+1824, b+1808)
	a = m.M
an:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aw
	qp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = qp
	cM = 1
	if aw&-129 != 67 {
		bh = cM
		L = aw
		goto ak
	}
	tv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	q = base.I32_trunc_sat_f64_u(tv)
	iH = *(*int32)(unsafe.Add(a, _consts[89]))
	if iH != q {
		goto br
	}
	iI = 0
	*(*int32)(unsafe.Add(a, _consts[90])) = iI
br:
	iJ = *(*int32)(unsafe.Add(a, _consts[91]))
	if iJ != q {
		goto bs
	}
	iK = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = iK
bs:
	iL = *(*int32)(unsafe.Add(a, _consts[93]))
	if iL != q {
		goto bt
	}
	iM = 0
	*(*int32)(unsafe.Add(a, _consts[94])) = iM
bt:
	iN = *(*int32)(unsafe.Add(a, _consts[95]))
	if iN != q {
		goto bu
	}
	iO = 0
	*(*int32)(unsafe.Add(a, _consts[96])) = iO
bu:
	iP = *(*int32)(unsafe.Add(a, _consts[97]))
	if iP != q {
		goto bv
	}
	iQ = 0
	*(*int32)(unsafe.Add(a, _consts[98])) = iQ
bv:
	iR = *(*int32)(unsafe.Add(a, _consts[99]))
	if iR != q {
		goto bw
	}
	iS = 0
	*(*int32)(unsafe.Add(a, _consts[100])) = iS
bw:
	iT = *(*int32)(unsafe.Add(a, _consts[101]))
	if iT != q {
		goto bx
	}
	iU = 0
	*(*int32)(unsafe.Add(a, _consts[102])) = iU
bx:
	iV = *(*int32)(unsafe.Add(a, _consts[103]))
	if iV != q {
		goto by
	}
	iW = 0
	*(*int32)(unsafe.Add(a, _consts[104])) = iW
by:
	bh = cM
	L = aw
	goto ak
aT:
	sO = *(*float64)(unsafe.Add(a, uint32(l5)))
	aK = base.I32_trunc_sat_f64_u(sO)
	de = c6 & 4294967295
	if de != 7 {
		goto ae
	}
	if aK != 0 {
		goto ae
	}
	goto aU
aQ:
	sM = *(*float64)(unsafe.Add(a, uint32(b1)))
	aE = base.I32_trunc_sat_f64_u(sM)
	if b2 == aE {
		O = 1
		goto g
	}
	fR = 0
	aF = *(*int32)(unsafe.Add(a, _consts[5]))
	aG = aF + aE
	fS = *(*int32)(unsafe.Add(a, uint32(aG)))
	if fS != b3 {
		goto bz
	}
	if dc == 195 {
		goto bA
	}
	fT = Fn2091(m, b2, aE, b3)
	a = m.M
	O = fT
	goto g
bz:
	O = fR
	goto g
bA:
	kV = *(*int64)(unsafe.Add(a, uint32(aG+4)))
	kW = *(*int64)(unsafe.Add(a, uint32(aF+2588)))
	kX = *(*int64)(unsafe.Add(a, uint32(aG+5)))
	kY = *(*int64)(unsafe.Add(a, uint32(aF+2589)))
	O = base.B2i32(kV == kW) & base.B2i32(kX == kY)
	goto g
aS:
	sN = *(*float64)(unsafe.Add(a, uint32(b4)))
	aH = base.I32_trunc_sat_f64_u(sN)
	if b5 == aH {
		P = 1
		goto h
	}
	fU = 0
	aI = *(*int32)(unsafe.Add(a, _consts[5]))
	aJ = aI + aH
	fV = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if fV != b6 {
		goto bB
	}
	if dd == 195 {
		goto bC
	}
	fW = Fn2091(m, b5, aH, b6)
	a = m.M
	P = fW
	goto h
bB:
	P = fU
	goto h
bC:
	fX = *(*int32)(unsafe.Add(a, uint32(aJ+4)))
	fY = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[105])))
	fZ = *(*int32)(unsafe.Add(a, uint32(aJ+7)))
	f0 = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[106])))
	P = base.B2i32(fX == fY) & base.B2i32(fZ == f0)
	goto h
w:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 4607182418800017408
	goto Y
m:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 4607182418800017408
	goto Y
a8:
	f3 = int32(*(*uint16)(unsafe.Add(a, uint32(aL)+4)))
	b9 = f3
	goto a9
ba:
	dp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = dp
	lX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = lX
	lY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = lY
	dq = 4679785370605322240
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = dp
	gD = Fn2093(m, b+2944, b+2928)
	a = m.M
	if gD != 0 {
		goto w
	}
	goto d
bc:
	dj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = dj
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = k5
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = k6
	dk = 4665148671816368128
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = dj
	f6 = Fn2093(m, b+3392, b+3376)
	a = m.M
	if f6 == 0 {
		goto d
	}
	k7 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = k7
	k8 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = k8
	Fn2110(m, b+6816, b+3360, 73488, 1067904)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = bz
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = k9
	bM = base.F64_convert_i32_u(l2)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = 37
	F = b8 + l2
	bN = *(*float64)(unsafe.Add(a, uint32(F)+56))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(F)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = base.I64_extend_i32_u(ab)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = bN
	fd = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	if bz != 1 {
		goto bD
	}
	if ab != 1 {
		goto n
	}
	if base.F64_eq(fd, bN) != 0 {
		goto m
	}
n:
	sQ = *(*float64)(unsafe.Add(a, uint32(F)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = sQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = bM
	dl = int64(*(*uint8)(unsafe.Add(a, uint32(F)+96)))
	le = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = le
	lf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = lf
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = dl
	lg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = lg
	Q = b + 3312
	G = b + 3296
	f9 = m.G0
	l = f9 - 32
	m.G0 = l
	dm = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	if dm != 1 {
		goto bE
	}
	lh = *(*int64)(unsafe.Add(a, uint32(G)+8))
	sR = *(*float64)(unsafe.Add(a, uint32(Q)))
	sS = *(*float64)(unsafe.Add(a, uint32(G)))
	ac = base.B2i32(lh == 1) & base.F64_eq(sR, sS)
x:
	m.G0 = l + 32
	if ac != 0 {
		goto m
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = 37
	sV = *(*float64)(unsafe.Add(a, uint32(F)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = sV
	dn = int64(*(*uint8)(unsafe.Add(a, uint32(F)+128)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = dn
	lm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = lm
	ln = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = ln
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = dn
	lo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = lo
	R = b + 3280
	H = b + 3264
	gb = m.G0
	n = gb - 32
	m.G0 = n
	do = *(*int64)(unsafe.Add(a, uint32(R)+8))
	if do != 1 {
		goto bF
	}
	lp = *(*int64)(unsafe.Add(a, uint32(H)+8))
	sW = *(*float64)(unsafe.Add(a, uint32(R)))
	sX = *(*float64)(unsafe.Add(a, uint32(H)))
	ad = base.B2i32(lp == 1) & base.F64_eq(sW, sX)
y:
	m.G0 = n + 32
	if ad == 0 {
		goto d
	}
	lu = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = lu
	lv = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = lv
	Fn2110(m, b+4704, b+3248, 73504, 1067976)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	lw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = lw
	bA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = bA
	fe = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	if bA&-129 != 67 {
		goto ao
	}
	o = base.I32_trunc_sat_f64_u(fe)
	ge = *(*int32)(unsafe.Add(a, _consts[89]))
	if ge != o {
		goto bG
	}
	gf = 0
	*(*int32)(unsafe.Add(a, _consts[90])) = gf
bG:
	gg = *(*int32)(unsafe.Add(a, _consts[91]))
	if gg != o {
		goto bH
	}
	gh = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = gh
bH:
	gi = *(*int32)(unsafe.Add(a, _consts[93]))
	if gi != o {
		goto bI
	}
	gj = 0
	*(*int32)(unsafe.Add(a, _consts[94])) = gj
bI:
	gk = *(*int32)(unsafe.Add(a, _consts[95]))
	if gk != o {
		goto bJ
	}
	gl = 0
	*(*int32)(unsafe.Add(a, _consts[96])) = gl
bJ:
	gm = *(*int32)(unsafe.Add(a, _consts[97]))
	if gm != o {
		goto bK
	}
	gn = 0
	*(*int32)(unsafe.Add(a, _consts[98])) = gn
bK:
	gp = *(*int32)(unsafe.Add(a, _consts[99]))
	if gp != o {
		goto bL
	}
	gq = 0
	*(*int32)(unsafe.Add(a, _consts[100])) = gq
bL:
	gr = *(*int32)(unsafe.Add(a, _consts[101]))
	if gr != o {
		goto bM
	}
	gs = 0
	*(*int32)(unsafe.Add(a, _consts[102])) = gs
bM:
	gt = *(*int32)(unsafe.Add(a, _consts[103]))
	if gt != o {
		goto ao
	}
	gu = 0
	*(*int32)(unsafe.Add(a, _consts[104])) = gu
ao:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = bA
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = fe
	lx = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = ly
	Fn2110(m, b+4672, b+3232, 73520, 1068048)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	at = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = at
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = at
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = at
	lz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = lz
	lA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = lA
	lB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = lB
	lC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = lC
	Fn1300(m, b+4656, b+3216, b+3200, b+3184)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	gx = 0
	gy = *(*int32)(unsafe.Add(a, _consts[6]))
	gz = Fn1981(m, gx, 6)
	a = m.M
	gA = *(*int32)(unsafe.Add(a, _consts[5]))
	cf = gz + gA
	*(*int32)(unsafe.Add(a, uint32(cf)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(cf))) = gy + 28
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = u
	lD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = lG
	lH = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = lH
	lI = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = lK
	lL = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = lO
	Fn349(m, b+4624, b+3168, l2, b+3152, b+3136, b+3120, b+3104, b+3088, b+3072, b+3056)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	gC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if gC == 0 {
		goto bN
	}
	lP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = lP
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = lQ
	lR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = lR
	lS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = lS
	aM = b + 3040
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	if aN < 6 {
		goto ap
	}
	if aN&2147483519 == 67 {
		goto ap
	}
	s0 = *(*float64)(unsafe.Add(a, uint32(aM)))
	if base.B2i32(aN != 7)|base.B2i32(base.I32_trunc_sat_f64_u(s0) != 0) != 0 {
		aO = aM
		goto bO
	}
ap:
	aO = b + 3024
bO:
	lT = *(*int64)(unsafe.Add(a, uint32(aO)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lT
	lU = *(*int64)(unsafe.Add(a, uint32(aO)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = lU
	goto c
bd:
	dh = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = dh
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = k3
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = k4
	di = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = di
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = dh
	f5 = Fn2093(m, b+2976, b+2960)
	a = m.M
	if f5 == 0 {
		goto d
	}
	goto w
bb:
	df = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = df
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = k2
	dg = 4658340495817179136
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = df
	f4 = Fn2093(m, b+3008, b+2992)
	a = m.M
	if f4 != 0 {
		goto w
	}
	goto d
bD:
	ca = base.I32_wrap_i64(bz)
	if ca&-129 != 67 {
		goto bP
	}
	if ab&127 == 67 {
		goto bQ
	}
bP:
	if ca != ab {
		goto n
	}
	if base.I32_trunc_sat_f64_u(fd) != base.I32_trunc_sat_f64_u(bN) {
		goto n
	}
	goto m
bQ:
	la = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = la
	lb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = lc
	ld = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = ld
	f8 = Fn2093(m, b+3344, b+3328)
	a = m.M
	if f8 != 0 {
		goto m
	}
	goto n
bE:
	cb = *(*int32)(unsafe.Add(a, uint32(G)+8))
	cc = base.I32_wrap_i64(dm)
	if cc&-129 != 67 {
		goto bR
	}
	if cb&-129 == 67 {
		li = *(*int64)(unsafe.Add(a, uint32(Q)+8))
		*(*int64)(unsafe.Add(a, uint32(l)+24)) = li
		lj = *(*int64)(unsafe.Add(a, uint32(Q)))
		*(*int64)(unsafe.Add(a, uint32(l)+16)) = lj
		lk = *(*int64)(unsafe.Add(a, uint32(G)))
		*(*int64)(unsafe.Add(a, uint32(l))) = lk
		ll = *(*int64)(unsafe.Add(a, uint32(G)+8))
		*(*int64)(unsafe.Add(a, uint32(l)+8)) = ll
		ga = Fn2093(m, l+16, l)
		a = m.M
		ac = ga
		goto x
	}
bR:
	if cc != cb {
		ac = 0
		goto x
	}
	sT = *(*float64)(unsafe.Add(a, uint32(Q)))
	sU = *(*float64)(unsafe.Add(a, uint32(G)))
	ac = base.B2i32(base.I32_trunc_sat_f64_u(sT) == base.I32_trunc_sat_f64_u(sU))
	goto x
bF:
	cd = *(*int32)(unsafe.Add(a, uint32(H)+8))
	ce = base.I32_wrap_i64(do)
	if ce&-129 != 67 {
		goto bS
	}
	if cd&-129 == 67 {
		lq = *(*int64)(unsafe.Add(a, uint32(R)+8))
		*(*int64)(unsafe.Add(a, uint32(n)+24)) = lq
		lr = *(*int64)(unsafe.Add(a, uint32(R)))
		*(*int64)(unsafe.Add(a, uint32(n)+16)) = lr
		ls = *(*int64)(unsafe.Add(a, uint32(H)))
		*(*int64)(unsafe.Add(a, uint32(n))) = ls
		lt = *(*int64)(unsafe.Add(a, uint32(H)+8))
		*(*int64)(unsafe.Add(a, uint32(n)+8)) = lt
		gc = Fn2093(m, n+16, n)
		a = m.M
		ad = gc
		goto y
	}
bS:
	if ce != cd {
		ad = 0
		goto y
	}
	sY = *(*float64)(unsafe.Add(a, uint32(R)))
	sZ = *(*float64)(unsafe.Add(a, uint32(H)))
	ad = base.B2i32(base.I32_trunc_sat_f64_u(sY) == base.I32_trunc_sat_f64_u(sZ))
	goto y
bN:
	lV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lV
	lW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = lW
	goto c
bf:
	aQ = *(*int32)(unsafe.Add(a, uint32(l8)+8))
	if aQ < 6 {
		goto z
	}
	s2 = *(*float64)(unsafe.Add(a, uint32(l8)))
	if base.B2i32(aQ == 7)&base.B2i32(base.I32_trunc_sat_f64_u(s2) == 0) != 0 {
		goto z
	}
	if aQ|128 == 195 {
		goto z
	}
	ds = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = ds
	dt = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = dt
	mb = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	mc = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = mc
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = mb
	Fn660(m, b+6816, b+2896, b+2880)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	md = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = md
	me = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = me
bT:
	du = 4679792517430902784
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = du
	dv = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = dv
	mh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = mh
	mi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = mi
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = dv
	Fn897(m, b+6816, b+2864, b+2848)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	mj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = mj
	mk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = mk
	goto bg
be:
	s1 = *(*float64)(unsafe.Add(a, uint32(cg)))
	aP = base.I32_trunc_sat_f64_u(s1)
	if ae == aP {
		S = 1
		goto k
	}
	gE = 0
	gF = *(*int32)(unsafe.Add(a, _consts[5]))
	gG = *(*int32)(unsafe.Add(a, uint32(gF+aP)))
	if gG != ae {
		goto bU
	}
	if dr == 195 {
		goto bV
	}
	gH = Fn2091(m, ae, aP, ae)
	a = m.M
	S = gH
	goto k
bU:
	S = gE
	goto k
bV:
	S = 1
	goto k
z:
	mf = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = mf
	mg = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = mg
	goto bT
A:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = bI
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = bT
	jd = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if jd == 0 {
		goto bW
	}
	qq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = qq
	qr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = qr
	qs = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = qs
	qt = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = qt
	bj = b + 1072
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	if bk < 6 {
		goto aq
	}
	if bk&2147483519 == 67 {
		goto aq
	}
	tw = *(*float64)(unsafe.Add(a, uint32(bj)))
	if base.B2i32(bk != 7)|base.B2i32(base.I32_trunc_sat_f64_u(tw) != 0) != 0 {
		bl = bj
		goto bX
	}
aq:
	bl = b + 1056
bX:
	qu = *(*int64)(unsafe.Add(a, uint32(bl)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = qu
	qv = *(*int64)(unsafe.Add(a, uint32(bl)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = qv
	goto c
l:
	bS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	if N&-129 != 67 {
		bI = N
		bT = bS
		goto A
	}
	r = base.I32_trunc_sat_f64_u(bS)
	iX = *(*int32)(unsafe.Add(a, _consts[89]))
	if iX != r {
		goto bY
	}
	iY = 0
	*(*int32)(unsafe.Add(a, _consts[90])) = iY
bY:
	iZ = *(*int32)(unsafe.Add(a, _consts[91]))
	if iZ != r {
		goto bZ
	}
	i0 = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = i0
bZ:
	i1 = *(*int32)(unsafe.Add(a, _consts[93]))
	if i1 != r {
		goto b0
	}
	i2 = 0
	*(*int32)(unsafe.Add(a, _consts[94])) = i2
b0:
	i3 = *(*int32)(unsafe.Add(a, _consts[95]))
	if i3 != r {
		goto b1
	}
	i4 = 0
	*(*int32)(unsafe.Add(a, _consts[96])) = i4
b1:
	i5 = *(*int32)(unsafe.Add(a, _consts[97]))
	if i5 != r {
		goto b2
	}
	i6 = 0
	*(*int32)(unsafe.Add(a, _consts[98])) = i6
b2:
	i7 = *(*int32)(unsafe.Add(a, _consts[99]))
	if i7 != r {
		goto b3
	}
	i8 = 0
	*(*int32)(unsafe.Add(a, _consts[100])) = i8
b3:
	i9 = *(*int32)(unsafe.Add(a, _consts[101]))
	if i9 != r {
		goto b4
	}
	ja = 0
	*(*int32)(unsafe.Add(a, _consts[102])) = ja
b4:
	jb = *(*int32)(unsafe.Add(a, _consts[103]))
	if jb != r {
		goto b5
	}
	jc = 0
	*(*int32)(unsafe.Add(a, _consts[104])) = jc
b5:
	bI = N
	bT = bS
	goto A
af:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = 0
	ah = af + aK
	gO = 0
	gP = *(*int32)(unsafe.Add(a, _consts[6]))
	ai = base.I32_wrap_i64(de)
	gQ = base.B2i32(ai != 72)
	Z = 1
	ci = gO
	E = float64(0)
b6:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = 1
	if ai != 72 {
		goto b7
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = 1
	gR = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = base.F64_convert_i32_u(gR)
b8:
	mw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	if mw != 1 {
		goto b9
	}
	s4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	if base.F64_lt(E, s4) != 0 {
		goto ar
	}
	N = Z
	goto l
bh:
	if dx == 0 {
		goto ag
	}
	mq = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = mq
	mr = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = mr
	aR = b + 2784
	bB = *(*int64)(unsafe.Add(a, uint32(aR)+8))
	if bB != 1 {
		goto ca
	}
	fh = *(*float64)(unsafe.Add(a, uint32(aR)))
	fi = float64(0)
	ag = base.F64_gt(fh, fi) | base.F64_lt(fh, fi)
B:
	if ag == 0 {
		goto ag
	}
	goto af
ca:
	bO = *(*float64)(unsafe.Add(a, uint32(aR)))
	if bB&-129 == 67 {
		gL = 0
		gM = *(*int32)(unsafe.Add(a, _consts[5]))
		gN = *(*int32)(unsafe.Add(a, uint32(gM+base.I32_trunc_sat_f64_u(bO))))
		ag = base.B2i32(gN != gL)
		goto B
	}
	if bB == 4 {
		ag = base.F64_ne(bO, float64(0))
		goto B
	}
	ag = base.B2i32(base.I32_trunc_sat_f64_u(bO) != 0)
	goto B
b7:
	ms = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = ms
	mt = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = mt
	Fn1308(m, b+6816, b+2768)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	mu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = mu
	mv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = mv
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
	gV = *(*int32)(unsafe.Add(a, uint32(ah)))
	if uint32(gV) <= uint32(z) {
		goto C
	}
	gW = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if uint32(gW) <= uint32(z) {
		goto C
	}
	gX = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	B = *(*int64)(unsafe.Add(a, uint32(af+gX+z<<3)))
	if B == 0 {
		goto C
	}
	if 18444492273895866367 < uint64(B) {
		goto cd
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = B
D:
	dz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = dz
	mR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = mR
	if base.I32_wrap_i64(dz) != 0 {
		goto ce
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = base.F64_convert_i32_u(aK)
	dA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = dA
	mS = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = mS
	Fn1095(m, b+4624, b+2624, z)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
ce:
	mT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = mT
	mU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = mU
E:
	mV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(l8)+8)) = mV
	mW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(l8))) = mW
	mX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = mX
	mY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = mY
	mZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = mZ
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = m0
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = m1
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = m2
	Fn347(m, b+4608, b, b+2608, b+2592)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	if m3 != 1 {
		goto au
	}
	m4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	if m4 != 1 {
		goto au
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = 1
	s5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	s6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = base.F64_add(s5, s6)
cf:
	if ci&1 == 0 {
		g4 = 0
		g5 = Fn1981(m, g4, 6)
		a = m.M
		g6 = *(*int32)(unsafe.Add(a, _consts[5]))
		ck = g5 + g6
		*(*int32)(unsafe.Add(a, uint32(ck)+4)) = l2
		*(*int32)(unsafe.Add(a, uint32(ck))) = gP + 28
	}
	m9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = m9
	na = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = na
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = v
	nb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = nb
	nc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = nc
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = v
	nd = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = nd
	ne = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = ne
	nf = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = nf
	ng = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = ng
	nh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = nh
	ni = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = ni
	nj = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = nj
	nk = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = nk
	Fn349(m, b+4592, b+2544, l2, b+2528, b+2512, b+2496, b+2480, b+2464, b+2448, b+2432)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	dB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	if Z&4294967167 != 67 {
		goto cg
	}
	if dB&4294967167 != 67 {
		goto F
	}
	nl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = nl
	nm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = nm
	nn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = nn
	no = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = no
	Fn2086(m, b+6816, b+2384, b+2368)
	a = m.M
	np = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = np
	nq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = nq
av:
	bC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = bC
	nx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = nx
	if bC&-129 != 67 {
		goto aw
	}
	s9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	p = base.I32_trunc_sat_f64_u(s9)
	g9 = *(*int32)(unsafe.Add(a, _consts[89]))
	if g9 != p {
		goto ch
	}
	ha = 0
	*(*int32)(unsafe.Add(a, _consts[90])) = ha
ch:
	hb = *(*int32)(unsafe.Add(a, _consts[91]))
	if hb != p {
		goto ci
	}
	hc = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = hc
ci:
	hd = *(*int32)(unsafe.Add(a, _consts[93]))
	if hd != p {
		goto cj
	}
	he = 0
	*(*int32)(unsafe.Add(a, _consts[94])) = he
cj:
	hf = *(*int32)(unsafe.Add(a, _consts[95]))
	if hf != p {
		goto ck
	}
	hg = 0
	*(*int32)(unsafe.Add(a, _consts[96])) = hg
ck:
	hh = *(*int32)(unsafe.Add(a, _consts[97]))
	if hh != p {
		goto cl
	}
	hi = 0
	*(*int32)(unsafe.Add(a, _consts[98])) = hi
cl:
	hj = *(*int32)(unsafe.Add(a, _consts[99]))
	if hj != p {
		goto cm
	}
	hk = 0
	*(*int32)(unsafe.Add(a, _consts[100])) = hk
cm:
	hl = *(*int32)(unsafe.Add(a, _consts[101]))
	if hl != p {
		goto cn
	}
	hm = 0
	*(*int32)(unsafe.Add(a, _consts[102])) = hm
cn:
	hn = *(*int32)(unsafe.Add(a, _consts[103]))
	if hn != p {
		goto aw
	}
	ho = 0
	*(*int32)(unsafe.Add(a, _consts[104])) = ho
aw:
	ny = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ny
	nz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = nz
	ta = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	fj = base.F64_add(ta, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = fj
	Z = bC
	ci = 1
	E = fj
	goto b6
b9:
	mx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = mx
	my = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = my
	mz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = mz
	mA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = mA
	gT = Fn2105(m, b+2752, b+2736)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	if gT != -1 {
		N = Z
		goto l
	}
	goto ar
C:
	dy = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = dy
	goto D
cb:
	if ai&-129 != 67 {
		goto co
	}
	mF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = mF
	mG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = mG
	mH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = mI
	Fn697(m, b+6816, b+2688, b+2672)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	mJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = mJ
	mK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = mK
	goto E
as:
	if base.F64_gt(E, float64(0)) != 0 {
		goto cp
	}
	cj = 0
cq:
	z = cj
	goto cc
cp:
	cj = -1
	goto cq
at:
	mB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = mB
	mC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = mC
	mD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = mD
	mE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = mE
	Fn1301(m, b+4656, b+2656, b+2640)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	goto E
cd:
	if B&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(B)), float64(2.251799813685248e+15))
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = int64(uint64(B)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = base.F64_convert_i32_u(base.I32_wrap_i64(B))
	goto D
co:
	mL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = mM
	mN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = mN
	mO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = mO
	Fn1301(m, b+6816, b+2720, b+2704)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	mP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = mP
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = mQ
	goto E
au:
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = m5
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = m6
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = m7
	m8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = m8
	Fn611(m, b+4752, b+2576, b+2560)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	goto cf
F:
	nr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = nr
	ns = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = ns
	nt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = nt
	nu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = nu
	Fn856(m, b+6816, b+2416, b+2400)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	nv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = nv
	nw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = nw
	goto av
cg:
	if Z != 1 {
		goto F
	}
	if dB != 1 {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = 1
	s7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	s8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = base.F64_add(s7, s8)
	goto av
cr:
	pp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = pp
	pq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = pq
	Fn2110(m, b+6816, b+2176, 72288, 1251216)
	a = m.M
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	tp = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = tp
	eo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = eo
	pr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = pr
	ps = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = ps
	pt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = pt
	pu = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = pu
	pv = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = pv
	Fn1300(m, b+6816, b+2160, b+2144, b+2128)
	a = m.M
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	pw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = pw
	px = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = px
	goto bn
ah:
	nX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = nX
	nY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = nY
	cq = b + 1792
	cr = 7664
	cs = 6
	dL = *(*int64)(unsafe.Add(a, uint32(cq)+8))
	if dL&-129 == 67 {
		goto cs
	}
	T = 0
o:
	if T != 0 {
		goto ct
	}
	tf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	bI = 1
	bT = tf
	goto A
bi:
	nM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = nM
	nN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = nN
	I = b + 3808
	hw = 0
	hx = m.G0
	e = hx - 48
	m.G0 = e
	cl = *(*int32)(unsafe.Add(a, _consts[5]))
	tb = *(*float64)(unsafe.Add(a, uint32(b+2208)))
	aU = cl + base.I32_trunc_sat_f64_u(tb)
	hy = *(*int32)(unsafe.Add(a, uint32(aU)))
	if hy == hw {
		goto cu
	}
	hz = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	if hz != 0 {
		goto cv
	}
cu:
	dH = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = dH
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = dH
p:
	dJ = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = dJ
	nO = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = nO
	cm = base.I32_wrap_i64(dJ)
	if cm == 33 {
		goto cw
	}
	if cm != 6 {
		goto cx
	}
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(I))) = 4665131079630323712
ax:
	m.G0 = e + 48
	nR = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = nR
	nS = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = nS
	cn = b + 2192
	co = 7648
	cp = 8
	dK = *(*int64)(unsafe.Add(a, uint32(cn)+8))
	if dK&-129 == 67 {
		goto cy
	}
	J = 0
q:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = base.F64_convert_i32_s(J)
	if J != 0 {
		goto cr
	}
	goto ah
bj:
	fk = float64(1)
	goto bk
ai:
	dD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = dD
	Fn2110(m, b+4608, b+2304, 72288, 1068912)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	dF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = dF
	nG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = nG
	nH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = nH
	nI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = nI
	nJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = nJ
	Fn1300(m, b+6816, b+2288, b+2272, b+2256)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	nK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = nK
	nL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = nL
	goto bm
bl:
	if dC == 0 {
		goto aj
	}
	nE = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = nE
	nF = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = nF
	aT = b + 2320
	bD = *(*int64)(unsafe.Add(a, uint32(aT)+8))
	if bD != 1 {
		goto cz
	}
	fn = *(*float64)(unsafe.Add(a, uint32(aT)))
	fo = float64(0)
	aj = base.F64_gt(fn, fo) | base.F64_lt(fn, fo)
G:
	if aj == 0 {
		goto aj
	}
	goto ai
cz:
	bP = *(*float64)(unsafe.Add(a, uint32(aT)))
	if bD&-129 == 67 {
		hr = 0
		hs = *(*int32)(unsafe.Add(a, _consts[5]))
		ht = *(*int32)(unsafe.Add(a, uint32(hs+base.I32_trunc_sat_f64_u(bP))))
		aj = base.B2i32(ht != hr)
		goto G
	}
	if bD == 4 {
		aj = base.F64_ne(bP, float64(0))
		goto G
	}
	aj = base.B2i32(base.I32_trunc_sat_f64_u(bP) != 0)
	goto G
cv:
	hA = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	C = *(*int64)(unsafe.Add(a, uint32(cl+hA)))
	if C == 0 {
		dI = 0
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = dI
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = dI
		goto p
	}
	if !(18444492273895866367 < uint64(C)) {
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = C
		goto p
	}
	if C&4398046511104 != 0 {
		Fn1982(m, e+32, C)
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
	nP = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = nP
	nQ = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = nQ
	Fn1045(m, e+32, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 195
	tc = *(*float64)(unsafe.Add(a, uint32(e)+32))
	*(*float64)(unsafe.Add(a, uint32(I))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(tc))
	goto ax
cy:
	td = *(*float64)(unsafe.Add(a, uint32(cn)))
	aV = base.I32_trunc_sat_f64_u(td)
	if co == aV {
		J = 1
		goto q
	}
	hB = 0
	aW = *(*int32)(unsafe.Add(a, _consts[5]))
	aX = aW + aV
	hC = *(*int32)(unsafe.Add(a, uint32(aX)))
	if hC != cp {
		goto cA
	}
	if dK == 195 {
		goto cB
	}
	hD = Fn2091(m, co, aV, cp)
	a = m.M
	J = hD
	goto q
cA:
	J = hB
	goto q
cB:
	nT = *(*int64)(unsafe.Add(a, uint32(aX+4)))
	nU = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[28])))
	nV = *(*int64)(unsafe.Add(a, uint32(aX+4)))
	nW = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[28])))
	J = base.B2i32(nT == nU) & base.B2i32(nV == nW)
	goto q
ct:
	nZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = nZ
	n0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = n0
	Fn2110(m, b+6816, b+1776, 31320, 1069128)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	dM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = dM
	n1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = n1
	ct = base.I32_wrap_i64(dM)
	if ct != 33 {
		goto cC
	}
	n2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = n2
	n3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = n3
	K = b + 3744
	hM = 0
	hN = m.G0
	f = hN - 48
	m.G0 = f
	cu = *(*int32)(unsafe.Add(a, _consts[5]))
	tg = *(*float64)(unsafe.Add(a, uint32(b+1760)))
	a1 = cu + base.I32_trunc_sat_f64_u(tg)
	hO = *(*int32)(unsafe.Add(a, uint32(a1)))
	if hO == hM {
		goto cD
	}
	hP = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	if hP != 0 {
		goto cE
	}
cD:
	dN = 0
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = dN
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = dN
r:
	dP = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = dP
	n4 = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = n4
	cv = base.I32_wrap_i64(dP)
	if cv == 33 {
		goto cF
	}
	if cv != 6 {
		goto cG
	}
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(K))) = 4665131079630323712
ay:
	m.G0 = f + 48
	n7 = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = n7
	n8 = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = n8
	cw = b + 1744
	cx = 7648
	cy = 8
	dQ = *(*int64)(unsafe.Add(a, uint32(cw)+8))
	if dQ&-129 == 67 {
		goto cH
	}
	U = 0
s:
	bQ = base.F64_convert_i32_s(U)
cI:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = bQ
	if base.F64_eq(bQ, float64(0)) != 0 {
		goto cJ
	}
	od = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = od
	oe = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = oe
	Fn348(m, b+4624, l2, b+1248)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	hV = 0
	hW = *(*int32)(unsafe.Add(a, _consts[6]))
	hX = Fn1981(m, hV, 6)
	a = m.M
	hY = *(*int32)(unsafe.Add(a, _consts[5]))
	cz = hX + hY
	*(*int32)(unsafe.Add(a, uint32(cz)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(cz))) = hW + 28
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = w
	of = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = of
	og = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = og
	oh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = oh
	oi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = oi
	oj = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = oj
	ok = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ok
	ol = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ol
	om = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = om
	on = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = on
	oo = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = oo
	op = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = op
	oq = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = oq
	Fn349(m, b+4608, b+1232, l2, b+1216, b+1200, b+1184, b+1168, b+1152, b+1136, b+1120)
	a = m.M
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h0 == 0 {
		goto cK
	}
	or = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = or
	os = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = os
	ot = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ot
	ou = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ou
	a5 = b + 1104
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	if a6 < 6 {
		goto az
	}
	if a6&2147483519 == 67 {
		goto az
	}
	tj = *(*float64)(unsafe.Add(a, uint32(a5)))
	if base.B2i32(a6 != 7)|base.B2i32(base.I32_trunc_sat_f64_u(tj) != 0) != 0 {
		a7 = a5
		goto cL
	}
az:
	a7 = b + 1088
cL:
	ov = *(*int64)(unsafe.Add(a, uint32(a7)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ov
	ow = *(*int64)(unsafe.Add(a, uint32(a7)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ow
	goto c
cs:
	te = *(*float64)(unsafe.Add(a, uint32(cq)))
	aY = base.I32_trunc_sat_f64_u(te)
	if cr == aY {
		T = 1
		goto o
	}
	hE = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[5]))
	a0 = aZ + aY
	hF = *(*int32)(unsafe.Add(a, uint32(a0)))
	if hF != cs {
		goto cM
	}
	if dL == 195 {
		goto cN
	}
	hG = Fn2091(m, cr, aY, cs)
	a = m.M
	T = hG
	goto o
cM:
	T = hE
	goto o
cN:
	hH = *(*int32)(unsafe.Add(a, uint32(a0+4)))
	hI = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[125])))
	hJ = *(*int32)(unsafe.Add(a, uint32(a0+6)))
	hK = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[126])))
	T = base.B2i32(hH == hI) & base.B2i32(hJ == hK)
	goto o
cC:
	if ct == 6 {
		goto cO
	}
	fp = float64(0)
cP:
	bQ = fp
	goto cI
cE:
	hQ = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	D = *(*int64)(unsafe.Add(a, uint32(cu+hQ)))
	if D == 0 {
		dO = 0
		*(*int64)(unsafe.Add(a, uint32(f)+40)) = dO
		*(*int64)(unsafe.Add(a, uint32(f)+32)) = dO
		goto r
	}
	if !(18444492273895866367 < uint64(D)) {
		*(*int64)(unsafe.Add(a, uint32(f)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(f)+32)) = D
		goto r
	}
	if D&4398046511104 != 0 {
		Fn1982(m, f+32, D)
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
	n5 = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = n5
	n6 = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = n6
	Fn1045(m, f+32, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 195
	th = *(*float64)(unsafe.Add(a, uint32(f)+32))
	*(*float64)(unsafe.Add(a, uint32(K))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(th))
	goto ay
cH:
	ti = *(*float64)(unsafe.Add(a, uint32(cw)))
	a2 = base.I32_trunc_sat_f64_u(ti)
	if cx == a2 {
		U = 1
		goto s
	}
	hR = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[5]))
	a4 = a3 + a2
	hS = *(*int32)(unsafe.Add(a, uint32(a4)))
	if hS != cy {
		goto cQ
	}
	if dQ == 195 {
		goto cR
	}
	hT = Fn2091(m, cx, a2, cy)
	a = m.M
	U = hT
	goto s
cQ:
	U = hR
	goto s
cR:
	n9 = *(*int64)(unsafe.Add(a, uint32(a4+4)))
	oa = *(*int64)(unsafe.Add(a, uint32(a3)+uint32(_consts[28])))
	ob = *(*int64)(unsafe.Add(a, uint32(a4+4)))
	oc = *(*int64)(unsafe.Add(a, uint32(a3)+uint32(_consts[28])))
	U = base.B2i32(n9 == oa) & base.B2i32(ob == oc)
	goto s
cO:
	fp = float64(1)
	goto cP
cJ:
	cA = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	cB = 72
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(cA<<1)+uint32(_consts[1]))))
	a8 = cA * 12
	ak = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[2])))
	h1 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[3])))
	if uint32(h1) <= uint32(ak) {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[2]))) = ak + cC
	h2 = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*uint8)(unsafe.Add(a, uint32(h2+int32(uint32(ak)>>4)))) = uint8(cB)
	V = ak
cT:
	al = af + V
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = V + 16
	*(*int32)(unsafe.Add(a, uint32(al))) = 0
	oz = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = oz
	oA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = oA
	cD = b + 1728
	j = *(*float64)(unsafe.Add(a, uint32(cD)))
	dR = *(*int64)(unsafe.Add(a, uint32(cD)+8))
	dS = dR + -1
	if 3 < uint64(dS) {
		goto H
	}
	switch base.I32_wrap_i64(dS) {
	default:
	case 1, 2:
		goto H
	case 3:
		goto cU
	}
	dT = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(dT) {
		goto cV
	}
	dU = dT
cW:
	av = dU
aA:
	h6 = 0
	h7 = *(*int32)(unsafe.Add(a, _consts[5]))
	cH = h7 + V
	*(*int32)(unsafe.Add(a, uint32(cH))) = 1
	if av == 0 {
		goto cX
	}
	dW = av
cY:
	*(*int64)(unsafe.Add(a, uint32(cH+h6)+16)) = dW
	*(*int32)(unsafe.Add(a, uint32(al))) = 1
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+3664)) = base.F64_convert_i32_u(V)
	dX = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = x
	oB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	oC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = dX
	oD = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = oD
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = oC
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = oB
	Fn759(m, l6, b+1712, b+1696, b+1680, b+1664)
	a = m.M
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	oE = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = oE
	oF = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = oF
	cI = b + 1648
	cJ = 73912
	cK = 15
	dY = *(*int64)(unsafe.Add(a, uint32(cI)+8))
	if dY&-129 == 67 {
		goto cZ
	}
	W = 0
t:
	if W == 0 {
		goto c0
	}
	oK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = oK
	oL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = oL
	Fn1091(m, b+6816, b+1632)
	a = m.M
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = d0
	d1 = 4679818905709969408
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = d1
	d2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = dZ
	Fn770(m, b+6816, b+1616, b+1600)
	a = m.M
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = d3
	oM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = oM
	bd = base.I32_wrap_i64(d3)
	if bd < 6 {
		goto I
	}
	tl = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	if base.B2i32(bd == 7)&base.B2i32(base.I32_trunc_sat_f64_u(tl) == 0) != 0 {
		goto I
	}
	if bd|128 == 195 {
		goto I
	}
	d4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = d4
	oN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = oN
	oO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = oO
	d5 = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = d4
	Fn660(m, b+4608, b+1584, b+1568)
	a = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
c1:
	d6 = 4679817256442527744
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = d6
	d7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = d7
	oR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = oR
	oS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = oS
	Fn897(m, b+6816, b+1552, b+1536)
	a = m.M
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = d8
	oT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = oT
	be = base.I32_wrap_i64(d8)
	if be < 6 {
		goto J
	}
	tm = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	if base.B2i32(be == 7)&base.B2i32(base.I32_trunc_sat_f64_u(tm) == 0) != 0 {
		goto J
	}
	if be|128 == 195 {
		goto J
	}
	d9 = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = d9
	ea = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = ea
	oU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = oU
	oV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = oV
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = ea
	Fn660(m, b+6816, b+1520, b+1504)
	a = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	oW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = oW
	oX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = oX
c2:
	eb = 4679819455465783296
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = eb
	ec = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = ec
	o0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = o0
	o1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = o1
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ec
	Fn897(m, b+6816, b+1488, b+1472)
	a = m.M
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	o2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = o2
	o3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = o3
c3:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	if bf < 6 {
		goto K
	}
	tn = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	if base.B2i32(bf == 7)&base.B2i32(base.I32_trunc_sat_f64_u(tn) == 0) != 0 {
		goto K
	}
	if bf|128 == 195 {
		goto K
	}
	ed = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = ed
	ee = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = ee
	o6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = o6
	o7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = o7
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ee
	Fn660(m, b+6816, b+1456, b+1440)
	a = m.M
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	o8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = o8
	o9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = o9
c4:
	ef = 4679811758884388864
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = ef
	eg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = eg
	pc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = pc
	pd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = pd
	Fn897(m, b+6816, b+1424, b+1408)
	a = m.M
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	eh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = eh
	pe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = pe
	bg = base.I32_wrap_i64(eh)
	if bg < 6 {
		goto L
	}
	to = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	if base.B2i32(bg == 7)&base.B2i32(base.I32_trunc_sat_f64_u(to) == 0) != 0 {
		goto L
	}
	if bg|128 == 195 {
		goto L
	}
	ei = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = ei
	ej = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = ej
	pf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = pf
	pg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = pg
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = ei
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ej
	Fn660(m, b+6816, b+1392, b+1376)
	a = m.M
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	ph = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = ph
	pi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = pi
c5:
	ek = 4679820005221597184
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = ek
	el = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = el
	pl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = pl
	pm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = pm
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = el
	Fn897(m, b+6816, b+1360, b+1344)
	a = m.M
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	em = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = en
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = em
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = en
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = h
	Fn751(m, b+3504, b+1328, b+1312, b+1296, b+1280)
	a = m.M
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	pn = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = pn
	po = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = po
	Fn1999(m, b+1264)
	a = m.M
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cK:
	ox = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ox
	oy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = oy
	goto c
cS:
	h3 = Fn2003(m, cC, cB)
	a = m.M
	V = h3
	goto cT
H:
	av = dR<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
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
	cG = base.I32_trunc_sat_f64_u(base.F64_add(j, float64(-2.251799813685248e+15)))
c7:
	av = base.I64_extend_i32_u(cG) | -2212217395085312
	goto aA
cV:
	dU = 9221120237041090560
	goto cW
aB:
	h4 = 0
	cE = Fn1981(m, h4, 4)
	a = m.M
	h5 = *(*int32)(unsafe.Add(a, _consts[5]))
	a9 = cE + h5
	dV = base.I64_trunc_sat_f64_u(base.F64_abs(j))
	*(*int64)(unsafe.Add(a, uint32(a9)+8)) = dV
	*(*int32)(unsafe.Add(a, uint32(a9))) = base.F64_lt(j, float64(0))
	if uint64(dV) < 4294967296 {
		goto c8
	}
	cF = 2
c9:
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = cF
	cG = cE
	goto c7
c8:
	cF = 1
	goto c9
cX:
	dW = -2243003720663040
	goto cY
c0:
	o4 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = o4
	o5 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = o5
	goto c3
cZ:
	tk = *(*float64)(unsafe.Add(a, uint32(cI)))
	ba = base.I32_trunc_sat_f64_u(tk)
	if cJ == ba {
		W = 1
		goto t
	}
	h9 = 0
	bb = *(*int32)(unsafe.Add(a, _consts[5]))
	bc = bb + ba
	ia = *(*int32)(unsafe.Add(a, uint32(bc)))
	if ia != cK {
		goto da
	}
	if dY == 195 {
		goto db
	}
	ib = Fn2091(m, cJ, ba, cK)
	a = m.M
	W = ib
	goto t
da:
	W = h9
	goto t
db:
	oG = *(*int64)(unsafe.Add(a, uint32(bc+4)))
	oH = *(*int64)(unsafe.Add(a, uint32(bb)+uint32(_consts[128])))
	oI = *(*int64)(unsafe.Add(a, uint32(bc+11)))
	oJ = *(*int64)(unsafe.Add(a, uint32(bb)+uint32(_consts[129])))
	W = base.B2i32(oG == oH) & base.B2i32(oI == oJ)
	goto t
I:
	oP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = oP
	oQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = oQ
	goto c1
J:
	oY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = oY
	oZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = oZ
	goto c2
K:
	pa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = pa
	pb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = pb
	goto c4
L:
	pj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = pj
	pk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = pk
	goto c5
bo:
	if bE == 0 {
		goto al
	}
	pN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = pN
	pO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = pO
	bi = b + 2080
	bF = *(*int64)(unsafe.Add(a, uint32(bi)+8))
	if bF != 1 {
		goto dc
	}
	fs = *(*float64)(unsafe.Add(a, uint32(bi)))
	ft = float64(0)
	am = base.F64_gt(fs, ft) | base.F64_lt(fs, ft)
M:
	if am != 0 {
		N = L
		goto l
	}
	goto al
dc:
	bR = *(*float64)(unsafe.Add(a, uint32(bi)))
	if bF&-129 == 67 {
		iw = 0
		ix = *(*int32)(unsafe.Add(a, _consts[5]))
		iy = *(*int32)(unsafe.Add(a, uint32(ix+base.I32_trunc_sat_f64_u(bR))))
		am = base.B2i32(iy != iw)
		goto M
	}
	if bF == 4 {
		am = base.F64_ne(bR, float64(0))
		goto M
	}
	am = base.B2i32(base.I32_trunc_sat_f64_u(bR) != 0)
	goto M
am:
	pX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = pX
	pY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = pY
	pZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = pZ
	p0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = p0
	Fn611(m, b+6816, b+2016, b+2000)
	a = m.M
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	p1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = p1
	p2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = p2
	goto bp
v:
	qj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = qj
	qk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = qk
	ql = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = ql
	qm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = qm
	Fn856(m, b+6816, b+1856, b+1840)
	a = m.M
	iG = m.ExcPending
	if iG != 0 {
		goto a
	}
	qn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = qn
	qo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = qo
	goto an
bq:
	if L != 1 {
		goto v
	}
	if es != 1 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = 1
	tt = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	tu = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = base.F64_add(tt, tu)
	goto an
bW:
	qw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = qw
	qx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = qx
	goto c
aW:
	qQ = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = qQ
	qR = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = qR
	goto aY
aV:
	tx = *(*float64)(unsafe.Add(a, uint32(cN)))
	bm = base.I32_trunc_sat_f64_u(tx)
	if an == bm {
		X = 1
		goto i
	}
	jf = 0
	jg = *(*int32)(unsafe.Add(a, _consts[5]))
	jh = *(*int32)(unsafe.Add(a, uint32(jg+bm)))
	if jh != an {
		goto dd
	}
	if et == 195 {
		goto de
	}
	ji = Fn2091(m, an, bm, an)
	a = m.M
	X = ji
	goto i
dd:
	X = jf
	goto i
de:
	X = 1
	goto i
u:
	qM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = qM
	qN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = qN
	goto aX
Z:
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l7))) = 0
	bV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	aa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	if aa&-129 == 67 {
		goto df
	}
	if aa != 0 {
		goto dg
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = 0
aC:
	q9 = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = q9
	ra = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = ra
	rb = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = rb
	rc = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = rc
	cQ = 0
	cR = *(*int32)(unsafe.Add(a, _consts[6]))
	cS = Fn1981(m, cQ, 6)
	a = m.M
	jZ = *(*int32)(unsafe.Add(a, _consts[5]))
	cT = cS + jZ
	*(*int32)(unsafe.Add(a, uint32(cT)+4)) = cQ
	*(*int32)(unsafe.Add(a, uint32(cT))) = cR + 29
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = base.F64_convert_i32_u(cS)
	j0 = 0
	j1 = Fn1981(m, j0, 6)
	a = m.M
	j2 = *(*int32)(unsafe.Add(a, _consts[5]))
	cU = j1 + j2
	*(*int32)(unsafe.Add(a, uint32(cU)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(cU))) = cR + 28
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = i
	eJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = i
	rd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = rd
	re = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = re
	rf = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = rf
	rg = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = rg
	rh = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = rh
	ri = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ri
	rj = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = rj
	rk = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = rk
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = i
	rl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = rl
	rm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = rm
	Fn349(m, b+4656, b+704, l2, b+688, b+672, b+656, b+640, b+624, b+608, b+592)
	a = m.M
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
	goto a1
aZ:
	if eB == 0 {
		goto aa
	}
	qX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = qX
	qY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = qY
	bo = b + 832
	bJ = *(*int64)(unsafe.Add(a, uint32(bo)+8))
	if bJ != 1 {
		goto dh
	}
	fx = *(*float64)(unsafe.Add(a, uint32(bo)))
	fy = float64(0)
	ao = base.F64_gt(fx, fy) | base.F64_lt(fx, fy)
N:
	if ao == 0 {
		goto aa
	}
	goto Z
dh:
	bU = *(*float64)(unsafe.Add(a, uint32(bo)))
	if bJ&-129 == 67 {
		jn = 0
		jo = *(*int32)(unsafe.Add(a, _consts[5]))
		jp = *(*int32)(unsafe.Add(a, uint32(jo+base.I32_trunc_sat_f64_u(bU))))
		ao = base.B2i32(jp != jn)
		goto N
	}
	if bJ == 4 {
		ao = base.F64_ne(bU, float64(0))
		goto N
	}
	ao = base.B2i32(base.I32_trunc_sat_f64_u(bU) != 0)
	goto N
aD:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = aa
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = bV
	eC = int64(*(*uint8)(unsafe.Add(a, uint32(s)+160)))
	tA = *(*float64)(unsafe.Add(a, uint32(s)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = tA
	eD = 4679799664256483328
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = eD
	eE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = eC
	qZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = qZ
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = eC
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = eD
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = eE
	q0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = q0
	Fn1312(m, b+4560, b+816, b+800, b+784)
	a = m.M
	jW = m.ExcPending
	if jW != 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	if bp < 6 {
		goto O
	}
	tB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	if base.B2i32(bp == 7)&base.B2i32(base.I32_trunc_sat_f64_u(tB) == 0) != 0 {
		goto O
	}
	if bp|128 == 195 {
		goto O
	}
	eF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = eF
	q1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = q1
	q2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = q2
	eG = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = eG
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = eG
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = eF
	Fn660(m, b+4544, b+768, b+752)
	a = m.M
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
di:
	eH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = eH
	q5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = q5
	q6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = q6
	eI = 4674755104908247040
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = eH
	Fn897(m, l7, b+736, b+720)
	a = m.M
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	q7 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = q7
	q8 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = q8
	goto aC
df:
	g = base.I32_trunc_sat_f64_u(bV)
	jq = *(*int32)(unsafe.Add(a, _consts[89]))
	if jq != g {
		goto dj
	}
	jr = 0
	*(*int32)(unsafe.Add(a, _consts[90])) = jr
dj:
	js = *(*int32)(unsafe.Add(a, _consts[91]))
	if js != g {
		goto dk
	}
	jt = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = jt
dk:
	ju = *(*int32)(unsafe.Add(a, _consts[93]))
	if ju != g {
		goto dl
	}
	jv = 0
	*(*int32)(unsafe.Add(a, _consts[94])) = jv
dl:
	jw = *(*int32)(unsafe.Add(a, _consts[95]))
	if jw != g {
		goto dm
	}
	jx = 0
	*(*int32)(unsafe.Add(a, _consts[96])) = jx
dm:
	jy = *(*int32)(unsafe.Add(a, _consts[97]))
	if jy != g {
		goto dn
	}
	jz = 0
	*(*int32)(unsafe.Add(a, _consts[98])) = jz
dn:
	jA = *(*int32)(unsafe.Add(a, _consts[99]))
	if jA != g {
		goto do
	}
	jB = 0
	*(*int32)(unsafe.Add(a, _consts[100])) = jB
do:
	jC = *(*int32)(unsafe.Add(a, _consts[101]))
	if jC != g {
		goto dp
	}
	jD = 0
	*(*int32)(unsafe.Add(a, _consts[102])) = jD
dp:
	jE = *(*int32)(unsafe.Add(a, _consts[103]))
	if jE != g {
		goto dq
	}
	jF = 0
	*(*int32)(unsafe.Add(a, _consts[104])) = jF
dq:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = 4607182418800017408
	jG = *(*int32)(unsafe.Add(a, _consts[89]))
	if jG != g {
		goto dr
	}
	jH = 0
	*(*int32)(unsafe.Add(a, _consts[90])) = jH
dr:
	jI = *(*int32)(unsafe.Add(a, _consts[91]))
	if jI != g {
		goto ds
	}
	jJ = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = jJ
ds:
	jK = *(*int32)(unsafe.Add(a, _consts[93]))
	if jK != g {
		goto dt
	}
	jL = 0
	*(*int32)(unsafe.Add(a, _consts[94])) = jL
dt:
	jM = *(*int32)(unsafe.Add(a, _consts[95]))
	if jM != g {
		goto du
	}
	jN = 0
	*(*int32)(unsafe.Add(a, _consts[96])) = jN
du:
	jO = *(*int32)(unsafe.Add(a, _consts[97]))
	if jO != g {
		goto dv
	}
	jP = 0
	*(*int32)(unsafe.Add(a, _consts[98])) = jP
dv:
	jQ = *(*int32)(unsafe.Add(a, _consts[99]))
	if jQ != g {
		goto dw
	}
	jR = 0
	*(*int32)(unsafe.Add(a, _consts[100])) = jR
dw:
	jS = *(*int32)(unsafe.Add(a, _consts[101]))
	if jS != g {
		goto dx
	}
	jT = 0
	*(*int32)(unsafe.Add(a, _consts[102])) = jT
dx:
	jU = *(*int32)(unsafe.Add(a, _consts[103]))
	if jU != g {
		goto dy
	}
	jV = 0
	*(*int32)(unsafe.Add(a, _consts[104])) = jV
dy:
	goto aD
dg:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = 2
	cP = base.B2i32(aa != 7) | base.B2i32(base.I32_trunc_sat_f64_u(bV) != 0)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = base.F64_convert_i32_u(cP)
	if cP != 0 {
		goto aD
	}
	goto aC
O:
	q3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = q3
	q4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = q4
	goto di
a0:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = 2
	tC = *(*float64)(unsafe.Add(a, uint32(l9)))
	cV = base.B2i32(eK != 7) | base.B2i32(base.I32_trunc_sat_f64_u(tC) != 0)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = base.F64_convert_i32_u(cV)
	if cV != 1 {
		goto ab
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = fu
	eL = int64(*(*uint8)(unsafe.Add(a, uint32(s)+176)))
	tD = *(*float64)(unsafe.Add(a, uint32(s)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = tD
	az = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = eL
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = eL
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = az
	rn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = rn
	ro = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ro
	rp = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = rp
	Fn1300(m, b+4576, b+576, b+560, b+544)
	a = m.M
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	eM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	if 1 < uint64(eM+-1) {
		goto dz
	}
	fz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	fA = float64(0)
	if base.F64_gt(fz, fA)|base.F64_lt(fz, fA) == 1 {
		goto aE
	}
P:
	kE = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if kE != 72 {
		goto dA
	}
	cY = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	cZ = 72
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(cY<<1)+uint32(_consts[1]))))
	bu = cY * 12
	ar = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[2])))
	kF = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[3])))
	if uint32(kF) <= uint32(ar) {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[2]))) = ar + c0
	kG = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*uint8)(unsafe.Add(a, uint32(kG+int32(uint32(ar)>>4)))) = uint8(cZ)
	Y = ar
dC:
	as = cO + Y
	*(*int64)(unsafe.Add(a, uint32(as)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = Y + 16
	*(*int32)(unsafe.Add(a, uint32(as))) = 0
	so = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = so
	sp = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = sp
	c1 = b + 64
	k = *(*float64)(unsafe.Add(a, uint32(c1)))
	e3 = *(*int64)(unsafe.Add(a, uint32(c1)+8))
	e4 = e3 + -1
	if 3 < uint64(e4) {
		goto Q
	}
	switch base.I32_wrap_i64(e4) {
	default:
	case 1, 2:
		goto Q
	case 3:
		goto dD
	}
	e5 = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(e5) {
		goto dE
	}
	e6 = e5
dF:
	aB = e6
aF:
	kK = 0
	kL = *(*int32)(unsafe.Add(a, _consts[5]))
	c5 = kL + Y
	*(*int32)(unsafe.Add(a, uint32(c5))) = 1
	if aB == 0 {
		goto dG
	}
	e8 = aB
dH:
	*(*int64)(unsafe.Add(a, uint32(c5+kK)+16)) = e8
	*(*int32)(unsafe.Add(a, uint32(as))) = 1
	e9 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = e9
	*(*float64)(unsafe.Add(a, uint32(b)+3952)) = base.F64_convert_i32_u(Y)
	sq = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	sr = *(*int64)(unsafe.Add(a, uint32(l6)))
	ss = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ss
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = sr
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = sq
	Fn669(m, b+4560, b+48, b+32)
	a = m.M
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
dI:
	sC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = sC
	sD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = sD
	goto ab
aE:
	rs = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = rs
	rt = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = rt
	ru = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = ru
	rv = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = rv
	rw = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = rw
	rx = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = rx
	Fn2110(m, b+6816, b+512, 73544, 1068552)
	a = m.M
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	eN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	if eN == 0 {
		goto f
	}
	if eN != 7 {
		goto dJ
	}
	tE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	if base.I32_trunc_sat_f64_u(tE) == 0 {
		goto f
	}
dJ:
	eO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(eO+-1) {
		goto dK
	}
	fD = *(*float64)(unsafe.Add(a, uint32(l5)))
	fE = float64(0)
	if base.F64_gt(fD, fE)|base.F64_lt(fD, fE) == 1 {
		goto aG
	}
e:
	rK = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = rK
	rL = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = rL
	Fn2110(m, b+4512, b+416, 73544, 1068768)
	a = m.M
	kf = m.ExcPending
	if kf != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	if bs < 6 {
		goto R
	}
	tF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	if base.B2i32(bs == 7)&base.B2i32(base.I32_trunc_sat_f64_u(tF) == 0) != 0 {
		goto R
	}
	if bs|128 == 195 {
		goto R
	}
	eR = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = eR
	eS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = eS
	rM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = rM
	rN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = rN
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eS
	Fn660(m, b+6816, b+400, b+384)
	a = m.M
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	rO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = rO
	rP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = rP
dL:
	eT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = eT
	eU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = eU
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = eU
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eT
	rS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = rS
	rT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = rT
	Fn897(m, b+4480, b+368, b+352)
	a = m.M
	kh = m.ExcPending
	if kh != 0 {
		goto a
	}
	tG = *(*float64)(unsafe.Add(a, uint32(s)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = tG
	eV = 4679799664256483328
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = eV
	eW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = eW
	eX = int64(*(*uint8)(unsafe.Add(a, uint32(s)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = eX
	rU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = rU
	rV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = rV
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = eX
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eV
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eW
	rW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = rW
	Fn1312(m, b+4448, b+336, b+320, b+304)
	a = m.M
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	if bt < 6 {
		goto S
	}
	tH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	if base.B2i32(bt == 7)&base.B2i32(base.I32_trunc_sat_f64_u(tH) == 0) != 0 {
		goto S
	}
	if bt|128 == 195 {
		goto S
	}
	eY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = eY
	rX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = rX
	rY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = rY
	eZ = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = eZ
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eZ
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eY
	Fn660(m, b+4432, b+288, b+272)
	a = m.M
	kj = m.ExcPending
	if kj != 0 {
		goto a
	}
dM:
	e0 = 4674755104908247040
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = e0
	e1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = e1
	r1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = r1
	r2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = r2
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e1
	Fn897(m, b+6816, b+256, b+240)
	a = m.M
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = e2
	r3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = r3
	r4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	if r4 != 1 {
		goto T
	}
	if e2 != 1 {
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = 1
	tI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	tJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = base.F64_add(tI, tJ)
dN:
	aC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	aA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	if aA&-129 != 67 {
		goto dO
	}
	t = base.I32_trunc_sat_f64_u(aC)
	km = *(*int32)(unsafe.Add(a, _consts[89]))
	if km != t {
		goto dP
	}
	kn = 0
	*(*int32)(unsafe.Add(a, _consts[90])) = kn
dP:
	ko = *(*int32)(unsafe.Add(a, _consts[91]))
	if ko != t {
		goto dQ
	}
	kp = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = kp
dQ:
	kq = *(*int32)(unsafe.Add(a, _consts[93]))
	if kq != t {
		goto dR
	}
	kr = 0
	*(*int32)(unsafe.Add(a, _consts[94])) = kr
dR:
	ks = *(*int32)(unsafe.Add(a, _consts[95]))
	if ks != t {
		goto dS
	}
	kt = 0
	*(*int32)(unsafe.Add(a, _consts[96])) = kt
dS:
	ku = *(*int32)(unsafe.Add(a, _consts[97]))
	if ku != t {
		goto dT
	}
	kv = 0
	*(*int32)(unsafe.Add(a, _consts[98])) = kv
dT:
	kw = *(*int32)(unsafe.Add(a, _consts[99]))
	if kw != t {
		goto dU
	}
	kx = 0
	*(*int32)(unsafe.Add(a, _consts[100])) = kx
dU:
	ky = *(*int32)(unsafe.Add(a, _consts[101]))
	if ky != t {
		goto dV
	}
	kz = 0
	*(*int32)(unsafe.Add(a, _consts[102])) = kz
dV:
	kA = *(*int32)(unsafe.Add(a, _consts[103]))
	if kA != t {
		goto dW
	}
	kB = 0
	*(*int32)(unsafe.Add(a, _consts[104])) = kB
dW:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = aA
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = aC
aH:
	sc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = sc
	sd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = sd
	se = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = se
	sf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = sf
	Fn611(m, b+6816, b+192, b+176)
	a = m.M
	kC = m.ExcPending
	if kC != 0 {
		goto a
	}
	sg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = sg
	sh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = sh
dX:
	si = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = si
	sj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = sj
	sk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = sk
	sl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = sl
	Fn345(m, l9, l2, b+160, b+144)
	a = m.M
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	sm = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = sm
	sn = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = sn
	goto P
dz:
	if eM == 0 {
		goto P
	}
	rq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = rq
	rr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = rr
	bq = b + 528
	bK = *(*int64)(unsafe.Add(a, uint32(bq)+8))
	if bK != 1 {
		goto dY
	}
	fB = *(*float64)(unsafe.Add(a, uint32(bq)))
	fC = float64(0)
	ap = base.F64_gt(fB, fC) | base.F64_lt(fB, fC)
U:
	if ap == 0 {
		goto P
	}
	goto aE
dY:
	bW = *(*float64)(unsafe.Add(a, uint32(bq)))
	if bK&-129 == 67 {
		j5 = 0
		j6 = *(*int32)(unsafe.Add(a, _consts[5]))
		j7 = *(*int32)(unsafe.Add(a, uint32(j6+base.I32_trunc_sat_f64_u(bW))))
		ap = base.B2i32(j7 != j5)
		goto U
	}
	if bK == 4 {
		ap = base.F64_ne(bW, float64(0))
		goto U
	}
	ap = base.B2i32(base.I32_trunc_sat_f64_u(bW) != 0)
	goto U
T:
	r5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = r5
	r6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = r6
	r7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = r7
	r8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = r8
	Fn611(m, b+6816, b+224, b+208)
	a = m.M
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	r9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = r9
	sa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = sa
	goto dN
f:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = 0
	goto T
aG:
	rA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = rA
	rB = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = rB
	Fn2110(m, b+4528, b+480, 73544, 1068624)
	a = m.M
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
	rC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = rC
	rD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = rD
	rE = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = rE
	rF = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = rF
	Fn2110(m, b+4496, b+464, 73544, 1068696)
	a = m.M
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	fH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	eP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	fI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	if eQ != 1 {
		goto dZ
	}
	if eP != 1 {
		goto e
	}
	if base.F64_ne(fH, fI) != 0 {
		goto e
	}
	goto f
dK:
	if eO == 0 {
		goto e
	}
	ry = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ry
	rz = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = rz
	br = b + 496
	bL = *(*int64)(unsafe.Add(a, uint32(br)+8))
	if bL != 1 {
		goto d0
	}
	fF = *(*float64)(unsafe.Add(a, uint32(br)))
	fG = float64(0)
	aq = base.F64_gt(fF, fG) | base.F64_lt(fF, fG)
V:
	if aq == 0 {
		goto e
	}
	goto aG
d0:
	bX = *(*float64)(unsafe.Add(a, uint32(br)))
	if bL&-129 == 67 {
		j9 = 0
		ka = *(*int32)(unsafe.Add(a, _consts[5]))
		kb = *(*int32)(unsafe.Add(a, uint32(ka+base.I32_trunc_sat_f64_u(bX))))
		aq = base.B2i32(kb != j9)
		goto V
	}
	if bL == 4 {
		aq = base.F64_ne(bX, float64(0))
		goto V
	}
	aq = base.B2i32(base.I32_trunc_sat_f64_u(bX) != 0)
	goto V
dZ:
	cW = base.I32_wrap_i64(eP)
	cX = base.I32_wrap_i64(eQ)
	if cX&-129 != 67 {
		goto d1
	}
	if cW&-129 == 67 {
		goto d2
	}
d1:
	if cX != cW {
		goto e
	}
	if base.I32_trunc_sat_f64_u(fH) != base.I32_trunc_sat_f64_u(fI) {
		goto e
	}
	goto f
d2:
	rG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = rG
	rH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = rH
	rI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = rI
	rJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = rJ
	ke = Fn2093(m, b+448, b+432)
	a = m.M
	if ke == 0 {
		goto e
	}
	goto f
R:
	rQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = rQ
	rR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = rR
	goto dL
S:
	rZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = rZ
	r0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = r0
	goto dM
dO:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = aA
	if aA != 1 {
		goto aH
	}
	sb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	if sb != 1 {
		goto aH
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = 1
	tK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = base.F64_add(aC, tK)
	goto dX
dA:
	st = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = st
	su = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = su
	sv = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = sv
	sw = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = sw
	Fn2110(m, b+6816, b+128, 108584, 1251144)
	a = m.M
	kN = m.ExcPending
	if kN != 0 {
		goto a
	}
	tL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = tL
	fa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = fa
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fa
	sx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = sx
	sy = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = sy
	sz = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = sz
	sA = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = sA
	sB = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = sB
	Fn1300(m, b+4560, b+112, b+96, b+80)
	a = m.M
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	goto dI
dB:
	kH = Fn2003(m, c0, cZ)
	a = m.M
	Y = kH
	goto dC
Q:
	aB = e3<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto aF
dD:
	if base.F64_ge(k, float64(0)) == 0 {
		goto d3
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto Q
	}
d3:
	if base.F64_ge(k, float64(2.251799813685248e+15)) == 0 {
		goto aI
	}
	if base.F64_lt(k, float64(2.251804108652544e+15)) == 0 {
		goto aI
	}
	c4 = base.I32_trunc_sat_f64_u(base.F64_add(k, float64(-2.251799813685248e+15)))
d4:
	aB = base.I64_extend_i32_u(c4) | -2212217395085312
	goto aF
dE:
	e6 = 9221120237041090560
	goto dF
aI:
	kI = 0
	c2 = Fn1981(m, kI, 4)
	a = m.M
	kJ = *(*int32)(unsafe.Add(a, _consts[5]))
	bv = c2 + kJ
	e7 = base.I64_trunc_sat_f64_u(base.F64_abs(k))
	*(*int64)(unsafe.Add(a, uint32(bv)+8)) = e7
	*(*int32)(unsafe.Add(a, uint32(bv))) = base.F64_lt(k, float64(0))
	if uint64(e7) < 4294967296 {
		goto d5
	}
	c3 = 2
d6:
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = c3
	c4 = c2
	goto d4
d5:
	c3 = 1
	goto d6
dG:
	e8 = -2243003720663040
	goto dH
a2:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto c
}
func Fn550(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e int32
	_ = c
	c = 0
	b = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, _consts[138])) = b + 1
	d = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int64)(unsafe.Add(a, uint32(d+l0<<3))) = 0
	e = *(*int32)(unsafe.Add(a, _consts[140]))
	*(*int32)(unsafe.Add(a, uint32(e+b<<2))) = l0
	return
}
func Fn702(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var v, ep, b, bY, c, d, g, h, i, j, k, l, e, f, af, bZ int32
	var aX, b0, eq, o, b1, er, ag, aY, es, s, b2, et, b3, aZ, eu, ev int32
	var ew, ex, ey, ez, b4, a0, p, b5, ah, q, eA, eB, a1, ao, b6, b7 int32
	var b8, a2, ap, eC, eD, eE, eF, Q, eG, b9, aq, ca, cb, eH, a3, eI int32
	var eJ, cc, I, cd, eK, eL, a4, eM, ar, a5, a6, O, D, L, eN, ce int32
	var eO, eP, cf, eQ, eR, eS, eT, cg, a7, eU, eV, eW, as, eX, eY, E int32
	var ch, a8, eZ, e0, e1, e2, e3, at, e4, a9, au, av, e5, e6, ci, cj int32
	var e7, e8, ck, e9, cl, cm, ba, aw, fa, fb, fc, fd, ax, fe, ff, ay int32
	var cn, co, cp, fg, fh, cq, fi, cr, cs, bb, az, fj, fk, fl, fm, aA int32
	var fn, ct, aB, cu, fo, bc, cv, fp, fq, cw, fr, fs, bd, ft, fu, cx int32
	var fv, cy, cz, be, aC, fw, fx, fy, fz, aD, fA, fB, aE, cA, cB, cC int32
	var fC, fD, bf, fE, fF, cD, bg, bh, ai, bi, bj, aF, cE, aG, aH, cF int32
	var fG, cG, cH, bk, aI, fH, fI, fJ, fK, R, cI, cJ, aJ, cK, bl, bm int32
	var aa, aK, bn, bo, bp, cL, cM, fL, fM, bq, ab, ac, fN, fO, fP, fQ int32
	var fR, cN, w, x, y, z, A, B, F, C, aL, br, cO, S, fS, bs int32
	var cP, fT, fU, aM, fV, fW, fX, fY, fZ, bt, f0, f1, f2, aN, f3, f4 int32
	var cQ, cR, f5, f6, cS, bu, bv, aj, cT, f7, f8, cU, f9, cV, ga, cW int32
	var cX, gb, gc, gd, ge, cY, gf, gg, cZ, gh, bw, gi, gj, c0, J, c1 int32
	var gk, gl, bx, gm, aO, by, bz, N, H, K, gn, c2, gp, gq, c3, gr int32
	var gs, gt, gu, c4, bA, gv, gw, gx, aP, gy, gz, G, c5, bB, gA, gB int32
	var gC, gD, gE, ak, bC, al, aQ, c6, bD, gF, am, aR, aS, c7, ad, aT int32
	var bE, bF, bG, c8, c9, gG, gH, bH, gI, da, db, bI, dc, dd, gJ, bJ int32
	var gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, aU int32
	var n, gY, gZ, g0, ae, g1, g2, g3, g4, de, df, dg, dh, bK, g5, aV float64
	var g6, g7, g8, g9, u, an, di, dj, t, ha, dk, dl, dm, dn, bL, hb float64
	var hc, hd, do, dp, dq, dr, bM, he, bN, hf float64
	var r, ds, bO, bP, dt, hg, hh, du, T, dv, dw, dx, bQ, dy, hi, dz int64
	var dA, hj, hk, hl, hm, hn, ho, dB, hp, hq, hr, U, hs, ht, V, dC int64
	var dD, hu, hv, bR, hw, dE, W, dF, hx, hy, hz, hA, dG, hB, hC, dH int64
	var dI, hD, hE, dJ, hF, hG, hH, hI, hJ, hK, hL, hM, hN, hO, hP, hQ int64
	var hR, dK, hS, hT, hU, hV, hW, hX, hY, hZ, h0, aW, h1, dL, dM, h2 int64
	var h3, h4, h5, h6, h7, dN, dO, h8, h9, ia, ib, ic, id, ie, ig, ih int64
	var ii, ij, ik, il, im, dP, bS, dQ, dR, in, io, bT, dS, bU, P, ip int64
	var iq, ir, is, dT, dU, dV, dW, it, iu, iv, iw, ix, iy, dX, bV, dY int64
	var dZ, d0, iz, iA, iB, iC, iD, iE, iF, iG, iH, iI, d1, iJ, iK, iL int64
	var iM, iN, d2, iO, iP, iQ, iR, iS, iT, iU, d3, d4, d5, iV, iW, iX int64
	var iY, iZ, d6, i0, i1, i2, i3, i4, i5, i6, d7, d8, d9, i7, i8, i9 int64
	var ja, jb, ea, jc, jd, je, jf, jg, jh, ji, jj, jk, jl, eb, ec, jm int64
	var jn, jo, jp, jq, jr, js, jt, bW, ed, ju, jv, jw, ee, ef, eg, jx int64
	var jy, jz, jA, jB, jC, jD, jE, jF, jG, jH, jI, jJ, jK, jL, eh, jM int64
	var jN, jO, X, jP, jQ, jR, jS, Y, ei, ej, jT, jU, bX, jV, ek, Z int64
	var el, jW, jX, jY, jZ, em, j0, j1, en, eo, j2, j3, j4, j5, j6, j7 int64
	var j8, j9, ka, kb, kc, kd, ke, kf, kg int64
	_, _, _, _, _, _, _, _, _, _, _ = eI, eX, e2, fY, f4, f6, f7, gd, gi, gy, gD
	v = 0
	ep = m.G0
	b = ep - 2208
	m.G0 = b
	bY = -1
	c = v
	d = v
	n = float64(0)
	g = v
	h = v
	i = v
	j = v
	k = v
	l = v
	e = v
	f = v
	af = v
	bZ = v
	aX = v
	b0 = v
V:
	if bY == 1 {
		goto W
	}
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = r
	ds = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if ds != r {
		bP = ds
		goto X
	}
	bO = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = bO
	*(*int64)(unsafe.Add(a, uint32(l3))) = bO
	bP = bO
X:
	eq = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if eq != 0 {
		goto Y
	}
	dt = 0
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = dt
	*(*int64)(unsafe.Add(a, uint32(l4))) = dt
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = af
	o = l3 + 8
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	b1 = aX & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(b1)
	er = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gY = *(*float64)(unsafe.Add(a, uint32(l1)))
	hg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = hh
	ag = b + 1840
	aY = b + 1240
	es = m.G0
	s = es - 48
	m.G0 = s
	b2 = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	if b2 == 6 {
		goto Z
	}
	if b2 != 33 {
		goto aa
	}
	et = 0
	b3 = *(*int32)(unsafe.Add(a, _consts[5]))
	gZ = *(*float64)(unsafe.Add(a, uint32(aY)))
	aZ = b3 + base.I32_trunc_sat_f64_u(gZ)
	eu = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if eu == et {
		goto ab
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	if ev != 0 {
		goto ac
	}
ab:
	du = 0
	*(*int64)(unsafe.Add(a, uint32(s)+40)) = du
	*(*int64)(unsafe.Add(a, uint32(s)+32)) = du
c:
	dw = *(*int64)(unsafe.Add(a, uint32(s)+40))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(s)+32))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = dx
	*(*int64)(unsafe.Add(a, uint32(s))) = dx
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = dw
	Fn1040(m, ag, s)
	a = m.M
z:
	m.G0 = s + 48
	ae = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	if base.F64_gt(ae, float64(-2.147483649e+09)) == 0 {
		goto A
	}
	if base.F64_lt(ae, float64(2.147483648e+09)) == 0 {
		goto A
	}
	p = af
	b5 = base.I32_trunc_sat_f64_s(ae)
ad:
	ah = base.I32_wrap_i64(bP)
	q = base.B2i32(ah == 0)
	switch ah {
	case 0, 6:
		goto ae
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	Fn2001(m, 42, 36976)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	kf = *(*int64)(unsafe.Add(a, uint32(aU)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(aU)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kg
	m.G0 = b + 2208
	return
h:
	goto af
a:
	gI = int32(m.ExcTag)
	ke = int64(m.ExcVals[0])
	m.ExcPending = 0
	if gI == 0 {
		goto ag
	}
	m.ExcPending = 1
ah:
	return
d:
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = aS
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	c7 = 0
	if c7 < am {
		goto ai
	}
	ad = c7
aj:
	aT = *(*int32)(unsafe.Add(a, _consts[5]))
	bE = aT + Q
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	if uint32(bF) <= uint32(ad) {
		bH = aT
		goto B
	}
	bG = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	if uint32(bG) <= uint32(ad) {
		bH = aT
		goto B
	}
	if uint32(bF) < uint32(bG) {
		goto ak
	}
	c8 = bG
al:
	c9 = (c8 - ad) << 3
	if c9 == 0 {
		goto am
	}
	gG = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	base.MemoryFill(m, aT+gG+ad<<3, int32(0), c9)
am:
	gH = *(*int32)(unsafe.Add(a, _consts[5]))
	bH = gH
B:
	*(*int32)(unsafe.Add(a, uint32(bH+Q))) = ad
	aU = b + 2096
	goto h
an:
	cZ = 0
	if dA == 72 {
		bx = cZ
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	jG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = jH
	Fn703(m, b+2064, b+1016)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	jI = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = jJ
	bw = b + 1000
	gi = 0
	gj = m.G0
	c0 = 48
	J = gj - c0
	m.G0 = J
	hb = *(*float64)(unsafe.Add(a, uint32(bw)))
	jK = *(*int64)(unsafe.Add(a, _consts[141]))
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = jK
	jL = *(*int64)(unsafe.Add(a, _consts[142]))
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = jL
	c1 = base.I32_trunc_sat_f64_u(hb)
	Fn2077(m, c1, 4, J+16)
	a = m.M
	gk = *(*int32)(unsafe.Add(a, _consts[143]))
	gl = *(*int32)(unsafe.Add(a, _consts[144]))
	*(*float64)(unsafe.Add(a, uint32(J)+32)) = base.F64_convert_i32_s(gk - gl)
	eh = 1
	*(*int64)(unsafe.Add(a, uint32(J)+40)) = eh
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = eh
	jM = *(*int64)(unsafe.Add(a, uint32(J)+32))
	*(*int64)(unsafe.Add(a, uint32(J))) = jM
	Fn2077(m, c1, 5, J)
	a = m.M
	jN = *(*int64)(unsafe.Add(a, uint32(bw)+8))
	*(*int64)(unsafe.Add(a, _consts[141])) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(bw)))
	*(*int64)(unsafe.Add(a, _consts[142])) = jO
	m.G0 = J + c0
	hc = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	bx = base.I32_trunc_sat_f64_u(hc)
ao:
	gm = 0
	aO = *(*int32)(unsafe.Add(a, _consts[5]))
	hd = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	by = aO + base.I32_trunc_sat_f64_u(hd)
	bz = aO + bx
	N = cZ
	H = e
	K = gm
C:
	gn = *(*int32)(unsafe.Add(a, uint32(b)+2088))
	if gn != 72 {
		goto ap
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(by)))
	if c2 <= K {
		goto i
	}
	if uint32(c2) <= uint32(K) {
		goto j
	}
	gp = *(*int32)(unsafe.Add(a, uint32(by)+8))
	if uint32(gp) <= uint32(K) {
		goto j
	}
	gq = *(*int32)(unsafe.Add(a, uint32(by)+4))
	X = *(*int64)(unsafe.Add(a, uint32(aO+gq+K<<3)))
	if X == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(X) {
		goto aq
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = X
k:
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = j1
	ak = K + 1
l:
	en = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = en
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = 1
	bN = base.F64_convert_i32_s(N)
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = bN
	if N <= -1 {
		goto ar
	}
	al = H
	aQ = N
as:
	c6 = N + 1
	if c6 < N {
		goto at
	}
	bD = c6
au:
	if 2147483646 < uint32(aQ) {
		goto D
	}
	if base.F64_ne(bN, base.F64_convert_i32_u(aQ)) != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = j3
	Fn2077(m, Q, aQ, b+888)
	a = m.M
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = j5
	N = bD
	H = al
	K = ak
	goto C
E:
	br = cN
	t = dj
	cO = b0
F:
	switch br {
	case 0:
		goto av
	default:
	}
	if cO != 0 {
		goto aw
	}
	aM = aL & 1
	if aM != 0 {
		goto ax
	}
	fV = *(*int32)(unsafe.Add(a, uint32(C)))
	if fV != 6 {
		goto ay
	}
	jc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = jd
	*(*int64)(unsafe.Add(a, uint32(y))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(aM)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = C
	je = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	jh = *(*int64)(unsafe.Add(a, uint32(l4)))
	ji = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ji
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = jh
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = jg
	jj = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = jl
	Fn1307(m, b+1456, b+248, b+232, b+216, b+200)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = ec
ax:
	*(*int64)(unsafe.Add(a, uint32(x))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(aM)
	jm = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = jr
	Fn658(m, b+1440, b+184, b+168, b+152)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	fY = 0
	fZ = *(*int32)(unsafe.Add(a, _consts[143]))
	*(*int32)(unsafe.Add(a, _consts[143])) = fZ + -1
	br = 0
	t = base.F64_add(t, float64(1))
	goto F
m:
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	hX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = hY
	hZ = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = hZ
	h0 = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = h0
	Fn656(m, b+2080, b+872, b+856)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = aW
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = h1
	if aW == 0 {
		goto G
	}
	if aW != 7 {
		goto az
	}
	g7 = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	if base.I32_trunc_sat_f64_u(g7) == 0 {
		goto G
	}
az:
	if base.I32_wrap_i64(aW) == 6 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	Fn2001(m, 42, 37128)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	b7 = int32(*(*uint8)(unsafe.Add(a, _consts[145])))
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(b7<<1)+uint32(_consts[1]))))
	a2 = b7 * 12
	ap = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[2])))
	eC = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[3])))
	if uint32(eC) <= uint32(ap) {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[2]))) = ap + b8
	eD = *(*int32)(unsafe.Add(a, _consts[4]))
	eE = 72
	*(*uint8)(unsafe.Add(a, uint32(eD+int32(uint32(ap)>>4)))) = uint8(eE)
	Q = ap
aC:
	eG = 0
	b9 = *(*int32)(unsafe.Add(a, _consts[5]))
	aq = b9 + Q
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = eG
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = 4
	ca = Q + 16
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = ca
	*(*int32)(unsafe.Add(a, uint32(aq))) = 0
	base.MemoryFill(m, b9+ca, int32(0), int32(32))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = 72
	dy = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = dy
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = base.F64_convert_i32_u(Q)
	hi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = hi
	dz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = dz
	dA = dz & 4294967295
	if ah == 0 {
		goto an
	}
	cb = 0
	if dA == 72 {
		a4 = cb
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	hj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = hk
	Fn703(m, b+2064, b+1224)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = hm
	a3 = b + 1208
	eI = 0
	eJ = m.G0
	cc = 48
	I = eJ - cc
	m.G0 = I
	g2 = *(*float64)(unsafe.Add(a, uint32(a3)))
	hn = *(*int64)(unsafe.Add(a, _consts[141]))
	*(*int64)(unsafe.Add(a, uint32(I)+24)) = hn
	ho = *(*int64)(unsafe.Add(a, _consts[142]))
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = ho
	cd = base.I32_trunc_sat_f64_u(g2)
	Fn2077(m, cd, 4, I+16)
	a = m.M
	eK = *(*int32)(unsafe.Add(a, _consts[143]))
	eL = *(*int32)(unsafe.Add(a, _consts[144]))
	*(*float64)(unsafe.Add(a, uint32(I)+32)) = base.F64_convert_i32_s(eK - eL)
	dB = 1
	*(*int64)(unsafe.Add(a, uint32(I)+40)) = dB
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = dB
	hp = *(*int64)(unsafe.Add(a, uint32(I)+32))
	*(*int64)(unsafe.Add(a, uint32(I))) = hp
	Fn2077(m, cd, 5, I)
	a = m.M
	hq = *(*int64)(unsafe.Add(a, uint32(a3)+8))
	*(*int64)(unsafe.Add(a, _consts[141])) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(a3)))
	*(*int64)(unsafe.Add(a, _consts[142])) = hr
	m.G0 = I + cc
	g3 = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	a4 = base.I32_trunc_sat_f64_u(g3)
aD:
	eM = 0
	ar = *(*int32)(unsafe.Add(a, _consts[5]))
	g4 = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	a5 = ar + base.I32_trunc_sat_f64_u(g4)
	a6 = ar + a4
	O = cb
	D = f
	L = eM
aE:
	eN = *(*int32)(unsafe.Add(a, uint32(b)+2088))
	if eN != 72 {
		goto aF
	}
	ce = *(*int32)(unsafe.Add(a, uint32(a5)))
	if ce <= L {
		goto n
	}
	if uint32(ce) <= uint32(L) {
		goto o
	}
	eO = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	if uint32(eO) <= uint32(L) {
		goto o
	}
	eP = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	U = *(*int64)(unsafe.Add(a, uint32(ar+eP+L<<3)))
	if U == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(U) {
		goto aG
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = U
p:
	hB = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = hC
	at = L + 1
q:
	dH = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = dH
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = hE
	if ah != 6 {
		goto aH
	}
	dJ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = dJ
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = D
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	hF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = hG
	aV = base.F64_convert_i32_s(O)
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	hH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	hK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = hK
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = hJ
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = hN
	Fn1307(m, b+2000, b+1144, b+1128, b+1112, b+1096)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	g6 = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	if O <= -1 {
		goto aI
	}
	au = D
	av = O
aJ:
	if 2147483646 < uint32(av) {
		goto H
	}
	if base.F64_ne(aV, base.F64_convert_i32_u(av)) != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = au
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = hP
	Fn2077(m, base.I32_trunc_sat_f64_u(g6), av, b+1032)
	a = m.M
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = hR
aK:
	ci = O + 1
	if ci < O {
		goto aL
	}
	cj = ci
aM:
	O = cj
	D = au
	L = at
	goto aE
I:
	switch ao + -67 {
	case 0, 5:
		goto e
	case 1, 2, 3, 4:
		goto m
	default:
	}
	if ao != 195 {
		goto m
	}
	goto e
W:
	cN = 1
	dj = n
	w = g
	x = h
	y = i
	z = j
	A = k
	B = l
	F = af
	C = bZ
	aL = aX
	goto E
Z:
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = 2
	ex = *(*int32)(unsafe.Add(a, _consts[5]))
	g0 = *(*float64)(unsafe.Add(a, uint32(aY)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex+base.I32_trunc_sat_f64_u(g0))))
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(ey)+uint32(_consts[146]))))
	*(*float64)(unsafe.Add(a, uint32(ag))) = base.F64_convert_i32_u(int32(uint32(ez)>>4) & 1)
	goto z
aa:
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(ag))) = 0
	goto z
ac:
	ew = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	T = *(*int64)(unsafe.Add(a, uint32(b3+ew)))
	if T == 0 {
		dv = 0
		*(*int64)(unsafe.Add(a, uint32(s)+40)) = dv
		*(*int64)(unsafe.Add(a, uint32(s)+32)) = dv
		goto c
	}
	if !(18444492273895866367 < uint64(T)) {
		*(*int64)(unsafe.Add(a, uint32(s)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(s)+32)) = T
		goto c
	}
	if T&4398046511104 != 0 {
		Fn1982(m, s+32, T)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(s)+40)) = int64(uint64(T)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(s)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(T))
	goto c
A:
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(b1)
	if base.F64_lt(ae, float64(0)) != 0 {
		goto aN
	}
	b4 = 2147483647
aO:
	if base.F64_ne(ae, ae) != 0 {
		goto aP
	}
	a0 = b4
aQ:
	p = a0
	b5 = a0
	goto ad
aN:
	b4 = -2147483648
	goto aO
aP:
	a0 = 0
	goto aQ
ae:
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bQ == 0 {
		goto aR
	}
	if bQ != 7 {
		goto J
	}
	g1 = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(g1) != 0 {
		goto J
	}
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	Fn2001(m, 42, 37024)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	goto b
J:
	a1 = (base.B2i32(er != 6) | base.B2i32(base.I32_trunc_sat_f64_u(gY) != 62296)) & base.B2i32(b5&1 != 0)
	if a1 != 0 {
		goto m
	}
	ao = base.I32_wrap_i64(bQ)
	if uint32(ao+-80) < 12 {
		goto e
	}
	b6 = ao + -11
	if 27 < uint32(b6) {
		goto I
	}
	if int32(1)<<(uint(b6)%32)&134217731 == 0 {
		goto I
	}
	goto e
aB:
	eF = Fn2003(m, b8, 72)
	a = m.M
	Q = eF
	goto aC
o:
	dG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = dG
	goto p
n:
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	if hw != 0 {
		goto aS
	}
	if a4 == 0 {
		am = O
		aR = e
		aS = D
		goto d
	}
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = D
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	eX = 0
	eY = m.G0
	E = eY - 16
	m.G0 = E
	ch = *(*int32)(unsafe.Add(a, _consts[5]))
	g5 = *(*float64)(unsafe.Add(a, _consts[142]))
	a8 = ch + base.I32_trunc_sat_f64_u(g5)
	eZ = *(*int32)(unsafe.Add(a, uint32(a8)))
	if uint32(eZ) < 5 {
		goto aT
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	if 4 < uint32(e0) {
		goto aU
	}
aT:
	dE = 0
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = dE
	*(*int64)(unsafe.Add(a, uint32(E))) = dE
f:
	e2 = 0
	hx = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, _consts[141])) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, _consts[142])) = hy
	m.G0 = E + 16
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = D
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = hA
	Fn850(m, b+1760, b+1160)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	am = O
	aR = e
	aS = D
	goto d
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = D
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ht
	Fn1135(m, b+2016, b+1192)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	eR = *(*int32)(unsafe.Add(a, uint32(a6)))
	if uint32(eR) < 3 {
		goto r
	}
	eS = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	if uint32(eS) <= 2 {
		goto r
	}
	eT = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	V = *(*int64)(unsafe.Add(a, uint32(ar+eT)+16))
	if V == 0 {
		goto r
	}
	if 18444492273895866367 < uint64(V) {
		goto aV
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = V
s:
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	if 1 < uint64(dD+-1) {
		goto aW
	}
	de = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	df = float64(0)
	if base.F64_gt(de, df)|base.F64_lt(de, df) != 1 {
		at = L
		goto q
	}
	goto n
aG:
	if U&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
		*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
		*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
		*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
		*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
		*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
		*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
		*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+2192)) = D
		*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
		*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
		*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
		cf = b + 1824
		*(*int64)(unsafe.Add(a, uint32(cf)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cf))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(U)), float64(2.251799813685248e+15))
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = int64(uint64(U)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = base.F64_convert_i32_u(base.I32_wrap_i64(U))
	goto p
r:
	dC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = dC
	goto s
aV:
	if V&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
		*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
		*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
		*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
		*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
		*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
		*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
		*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+2192)) = D
		*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
		*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
		*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
		cg = b + 1808
		*(*int64)(unsafe.Add(a, uint32(cg)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cg))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(V)), float64(2.251799813685248e+15))
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = int64(uint64(V)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = base.F64_convert_i32_u(base.I32_wrap_i64(V))
	goto s
aW:
	if dD == 0 {
		at = L
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = D
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	hu = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = hv
	a7 = b + 1176
	bR = *(*int64)(unsafe.Add(a, uint32(a7)+8))
	if bR != 1 {
		goto aX
	}
	dg = *(*float64)(unsafe.Add(a, uint32(a7)))
	dh = float64(0)
	as = base.F64_gt(dg, dh) | base.F64_lt(dg, dh)
t:
	if as == 0 {
		at = L
		goto q
	}
	goto n
aX:
	bK = *(*float64)(unsafe.Add(a, uint32(a7)))
	if bR&-129 == 67 {
		eU = 0
		eV = *(*int32)(unsafe.Add(a, _consts[5]))
		eW = *(*int32)(unsafe.Add(a, uint32(eV+base.I32_trunc_sat_f64_u(bK))))
		as = base.B2i32(eW != eU)
		goto t
	}
	if bR == 4 {
		as = base.F64_ne(bK, float64(0))
		goto t
	}
	as = base.B2i32(base.I32_trunc_sat_f64_u(bK) != 0)
	goto t
aU:
	e1 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	W = *(*int64)(unsafe.Add(a, uint32(ch+e1)+32))
	if W == 0 {
		dF = 0
		*(*int64)(unsafe.Add(a, uint32(E)+8)) = dF
		*(*int64)(unsafe.Add(a, uint32(E))) = dF
		goto f
	}
	if !(18444492273895866367 < uint64(W)) {
		*(*int64)(unsafe.Add(a, uint32(E)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(E))) = W
		goto f
	}
	if W&4398046511104 != 0 {
		Fn1982(m, E, W)
		a = m.M
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = int64(uint64(W)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(E))) = base.F64_convert_i32_u(base.I32_wrap_i64(W))
	goto f
H:
	dK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = dK
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = au
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = hU
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dK
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = hW
	Fn659(m, b+1984, b+1080, b+1064, b+1048)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	goto aK
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = D
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	Fn2001(m, 42, 37056)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	goto b
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = D
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	if base.F64_gt(aV, float64(0)) != 0 {
		goto aY
	}
	a9 = 0
aZ:
	au = a9
	av = a9
	goto aJ
aY:
	a9 = -1
	goto aZ
aL:
	cj = 2147483647
	goto aM
G:
	bU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bU == 0 {
		goto a0
	}
	if bU != 7 {
		goto K
	}
	g9 = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(g9) != 0 {
		goto K
	}
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	Fn2001(m, 42, 5024)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	goto b
aA:
	if a1 == 0 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	ck = b + 2064
	e9 = 4
	cl = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(cl<<1)+uint32(_consts[1]))))
	ba = cl * 12
	aw = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[2])))
	fa = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[3])))
	if uint32(fa) <= uint32(aw) {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[2]))) = aw + cm
	fb = *(*int32)(unsafe.Add(a, _consts[4]))
	fc = 7
	*(*uint8)(unsafe.Add(a, uint32(fb+int32(uint32(aw)>>4)))) = uint8(fc)
	ax = aw
a3:
	*(*int64)(unsafe.Add(a, uint32(ck)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ck))) = base.F64_convert_i32_u(ax)
	fe = 0
	ff = *(*int32)(unsafe.Add(a, _consts[5]))
	ay = ff + ax
	*(*uint16)(unsafe.Add(a, uint32(ay)+2)) = uint16(e9)
	*(*uint16)(unsafe.Add(a, uint32(ay))) = uint16(fe)
	*(*int64)(unsafe.Add(a, uint32(ay)+4)) = 65536
	cn = ax + 16
	co = 2147483647
	if uint32(cn) < uint32(co) {
		goto a4
	}
	cp = co
a5:
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = cp
	dL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = dL
	dM = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = dM
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	h2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = h3
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dL
	Fn671(m, b+2048, b+840, b+824, 132808088)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = h7
	Fn681(m, b+1648, b+808, b+792)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[147]))) = 2
	*(*int64)(unsafe.Add(a, uint32(cq)+uint32(_consts[148]))) = 4505592492195840
	dN = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = dN
	dO = 4697256335492775936
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = dO
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	h8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	h9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ia = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ia
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = h9
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = h8
	ib = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	id = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = id
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ic
	Fn1946(m, b+1632, b+776, b+760, b+744, b+728)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	ie = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = ig
a6:
	ih = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = ii
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	ij = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = il
	im = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = im
	Fn1311(m, b+1600, b+712, b+696)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = dP
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = bS
	bc = base.I32_wrap_i64(bS)
	if bc&-129 == 67 {
		goto L
	}
	if bc < 6 {
		goto L
	}
	g8 = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	cv = 0
	if base.B2i32(bc == 7)&base.B2i32(base.I32_trunc_sat_f64_u(g8) == cv) == cv {
		goto a7
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	Fn2001(m, 42, 37168)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	goto b
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	cr = int32(*(*uint8)(unsafe.Add(a, _consts[145])))
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(cr<<1)+uint32(_consts[1]))))
	bb = cr * 12
	az = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[2])))
	fj = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[3])))
	if uint32(fj) <= uint32(az) {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[2]))) = az + cs
	fk = *(*int32)(unsafe.Add(a, _consts[4]))
	fl = 72
	*(*uint8)(unsafe.Add(a, uint32(fk+int32(uint32(az)>>4)))) = uint8(fl)
	aA = az
a9:
	fn = 0
	ct = *(*int32)(unsafe.Add(a, _consts[5]))
	aB = ct + aA
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = fn
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = 4
	cu = aA + 16
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = cu
	*(*int32)(unsafe.Add(a, uint32(aB))) = 0
	base.MemoryFill(m, ct+cu, int32(0), int32(32))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = base.F64_convert_i32_u(aA)
	goto a6
a2:
	fd = Fn2003(m, cm, 7)
	a = m.M
	ax = fd
	goto a3
a4:
	cp = cn
	goto a5
a8:
	fm = Fn2003(m, cs, 72)
	a = m.M
	aA = fm
	goto a9
a7:
	dQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = dQ
	dR = 4661348759630774272
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = dR
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	in = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = io
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dQ
	Fn671(m, b+1584, b+680, b+664, 1083501751)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = bT
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = bT
	if base.I32_wrap_i64(bT) == 6 {
		cw = b + 2088
		cN = 0
		dj = float64(0)
		w = cw
		x = cw
		y = b + 2056
		z = b + 1480
		A = b + 1528
		B = b + 1912
		F = p
		C = o
		aL = q
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	Fn2001(m, 42, 37056)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	goto b
K:
	bd = base.I32_wrap_i64(bU)
	if uint32(bd+-1) < 2 {
		goto M
	}
	if bd == 195 {
		goto M
	}
	if bd != 67 {
		goto ba
	}
M:
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = P
	ip = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = iq
	Fn1133(m, b+1408, b+648, b+632, b+616)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
bb:
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = dU
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dT
	Fn704(m, b+1392, b+600)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	u = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	if a1 == 0 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	cx = b + 2064
	fv = 4
	cy = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(cy<<1)+uint32(_consts[1]))))
	be = cy * 12
	aC = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[2])))
	fw = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[3])))
	if uint32(fw) <= uint32(aC) {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[2]))) = aC + cz
	fx = *(*int32)(unsafe.Add(a, _consts[4]))
	fy = 7
	*(*uint8)(unsafe.Add(a, uint32(fx+int32(uint32(aC)>>4)))) = uint8(fy)
	aD = aC
be:
	*(*int64)(unsafe.Add(a, uint32(cx)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(cx))) = base.F64_convert_i32_u(aD)
	fA = 0
	fB = *(*int32)(unsafe.Add(a, _consts[5]))
	aE = fB + aD
	*(*uint16)(unsafe.Add(a, uint32(aE)+2)) = uint16(fv)
	*(*uint16)(unsafe.Add(a, uint32(aE))) = uint16(fA)
	*(*int64)(unsafe.Add(a, uint32(aE)+4)) = 65536
	cA = aD + 16
	cB = 2147483647
	if uint32(cA) < uint32(cB) {
		goto bf
	}
	cC = cB
bg:
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = cC
	dV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = dV
	dW = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = dW
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	it = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = iu
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dV
	Fn671(m, b+2048, b+584, b+568, 132808088)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	iv = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = iy
	Fn681(m, b+1360, b+552, b+536)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[149]))) = 2
	*(*int64)(unsafe.Add(a, uint32(bf)+uint32(_consts[150]))) = 4506210967486465
	dX = base.I64_reinterpret_f64(u)
	if 18444492273895866367 < uint64(dX) {
		goto bh
	}
	bV = dX
bi:
	if bV == 0 {
		goto bj
	}
	dY = bV
bk:
	*(*int64)(unsafe.Add(a, uint32(bf)+uint32(_consts[151]))) = dY
	dZ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dZ
	d0 = 4697256953968066560
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = d0
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	iz = *(*int64)(unsafe.Add(a, uint32(l1)))
	iA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	iB = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = iB
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = iA
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = iz
	iC = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	iE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = iE
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = iD
	Fn1946(m, b+1344, b+520, b+504, b+488, b+472)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	iF = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = iG
	ab = c
	ac = d
bl:
	iH = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = iI
	if base.F64_gt(u, float64(0)) == 0 {
		goto bm
	}
	an = float64(0)
bn:
	d1 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = d1
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = ac
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = iL
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d1
	Fn657(m, b+1312, b+456, b+440)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	iM = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = iN
	if ah == 0 {
		goto bo
	}
	if bP != 6 {
		goto bp
	}
	d2 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = d2
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = ac
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	iO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	iR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = iR
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = iQ
	iS = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = iU
	Fn1307(m, b+1296, b+424, b+408, b+392, b+376)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = d4
bo:
	d5 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = d5
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = ac
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	iV = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = iX
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d5
	iY = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = iZ
	Fn658(m, b+1280, b+360, b+344, b+328)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	di = base.F64_add(an, float64(1))
	if base.F64_lt(di, u) != 0 {
		an = di
		goto bn
	}
bm:
	d6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = d6
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = ac
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = i2
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d6
	Fn587(m, b+1264, b+312, b+296)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	aU = b + 1952
	goto h
ba:
	ir = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = is
	goto bb
bc:
	if base.F64_gt(u, float64(2.147483647e+09)) == 0 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	Fn2001(m, 45, 5936)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	goto b
bd:
	fz = Fn2003(m, cz, 7)
	a = m.M
	aD = fz
	goto be
bf:
	cC = cA
	goto bg
bh:
	bV = 9221120237041090560
	goto bi
bj:
	dY = -2243003720663040
	goto bk
bq:
	if base.F64_gt(u, float64(-2.147483649e+09)) == 0 {
		goto N
	}
	if base.F64_lt(u, float64(2.147483648e+09)) == 0 {
		goto N
	}
	bh = base.I32_trunc_sat_f64_s(u)
	ai = d
br:
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	bi = 0
	if 65536 < bh {
		goto bs
	}
	bj = bh
bt:
	if bi < bj {
		goto bu
	}
	aF = bi
bv:
	cE = 4
	if cE < aF {
		goto bw
	}
	aG = cE
bx:
	if 16777217 <= aF {
		goto by
	}
	aH = aG << 3
	cF = aH + 16
	if uint32(cF) < 8193 {
		goto bz
	}
	fG = Fn2003(m, cF, 72)
	a = m.M
	R = fG
O:
	cI = 0
	cJ = *(*int32)(unsafe.Add(a, _consts[5]))
	aJ = cJ + R
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = cI
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = aG
	cK = R + 16
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = cK
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bi
	if aH == cI {
		goto bA
	}
	base.MemoryFill(m, cJ+cK, int32(0), aH)
bA:
	if base.F64_gt(u, float64(-1)) == 0 {
		goto P
	}
	if base.F64_lt(u, float64(4.294967296e+09)) == 0 {
		goto P
	}
	bm = c
	aa = base.I32_trunc_sat_f64_u(u)
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = bm
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	aK = *(*int32)(unsafe.Add(a, _consts[5]))
	bn = aK + R
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	if uint32(bo) <= uint32(aa) {
		bq = aK
		goto Q
	}
	bp = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	if uint32(bp) <= uint32(aa) {
		bq = aK
		goto Q
	}
	if uint32(bo) < uint32(bp) {
		goto bC
	}
	cL = bp
bD:
	cM = (cL - aa) << 3
	if cM == 0 {
		goto bE
	}
	fL = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	base.MemoryFill(m, aK+fL+aa<<3, int32(0), cM)
bE:
	fM = *(*int32)(unsafe.Add(a, _consts[5]))
	bq = fM
Q:
	*(*int32)(unsafe.Add(a, uint32(bq+R))) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = base.F64_convert_i32_u(R)
	ab = bm
	ac = ai
	goto bl
N:
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	if base.F64_lt(u, float64(0)) != 0 {
		goto bF
	}
	cD = 2147483647
bG:
	if base.F64_ne(u, u) != 0 {
		goto bH
	}
	bg = cD
bI:
	bh = bg
	ai = bg
	goto br
bF:
	cD = -2147483648
	goto bG
bH:
	bg = 0
	goto bI
bs:
	bj = 4
	goto bt
bu:
	aF = bj
	goto bv
bw:
	aG = aF
	goto bx
by:
	Fn2070(m, base.I64_extend_i32_u(aG))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aH+23)>>3))+uint32(_consts[152]))))
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(cG<<1)+uint32(_consts[1]))))
	bk = cG * 12
	aI = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[2])))
	fH = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[3])))
	if !(uint32(fH) <= uint32(aI)) {
		*(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[2]))) = aI + cH
		fI = *(*int32)(unsafe.Add(a, _consts[4]))
		fJ = 72
		*(*uint8)(unsafe.Add(a, uint32(fI+int32(uint32(aI)>>4)))) = uint8(fJ)
		R = aI
		goto O
	}
	fK = Fn2003(m, cH, 72)
	a = m.M
	R = fK
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	if base.F64_gt(u, float64(0)) != 0 {
		goto bJ
	}
	bl = 0
bK:
	bm = bl
	aa = bl
	goto bB
bJ:
	bl = -1
	goto bK
bC:
	cL = bo
	goto bD
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	Fn2001(m, 42, 37056)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	goto b
aw:
	gd = 0
	ge = *(*int32)(unsafe.Add(a, _consts[143]))
	*(*int32)(unsafe.Add(a, _consts[143])) = ge + -1
	jA = *(*int64)(unsafe.Add(a, _consts[153]))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = jA
	jB = *(*int64)(unsafe.Add(a, _consts[154]))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = jB
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	cY = aL & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(cY)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = C
	jC = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = jD
	Fn1094(m, b+1424, b+280)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = C
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(cY)
	jE = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = jF
	Fn1999(m, b+264)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	goto b
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = C
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(aM)
	Fn2001(m, 42, 37056)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	goto b
R:
	eg = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = eg
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = C
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(S)
	jx = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = jz
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eg
	Fn587(m, b+1504, b+56, b+40)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	aU = b + 1952
	goto h
u:
	*(*int64)(unsafe.Add(a, uint32(z))) = 195
	ed = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ed
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(S)
	ju = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = jv
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ed
	jw = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = jw
	Fn671(m, b+1488, b+24, b+8, 344506837)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	f4 = 0
	cQ = *(*int32)(unsafe.Add(a, _consts[143]))
	cR = cQ + 1
	*(*int32)(unsafe.Add(a, _consts[143])) = cR
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = ef
	f5 = *(*int32)(unsafe.Add(a, _consts[155]))
	if cQ < f5 {
		cV = cR
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = C
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(S)
	f6 = 0
	cS = *(*int32)(unsafe.Add(a, _consts[143]))
	bu = *(*int32)(unsafe.Add(a, _consts[155]))
	if cS <= bu {
		cT = bu
		goto bL
	}
	bv = bu
bM:
	if bv != 0 {
		goto bN
	}
	aj = 8
bO:
	if aj < cS {
		bv = aj
		goto bM
	}
	*(*int32)(unsafe.Add(a, _consts[155])) = aj
	cT = aj
bL:
	f7 = 0
	f8 = *(*int32)(unsafe.Add(a, _consts[156]))
	cU = Fn470(m, f8, cT*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[156])) = cU
	if cU != 0 {
		goto bP
	}
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	if ea == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = C
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(S)
	js = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = jt
	bt = b + 72
	bW = *(*int64)(unsafe.Add(a, uint32(bt)+8))
	if bW != 1 {
		goto bR
	}
	dm = *(*float64)(unsafe.Add(a, uint32(bt)))
	dn = float64(0)
	aN = base.F64_gt(dm, dn) | base.F64_lt(dm, dn)
v:
	if aN != 0 {
		goto R
	}
	goto u
av:
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = C
	S = aL & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(S)
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = i6
	Fn1311(m, b+1552, b+136, b+120)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = d8
	bs = *(*int32)(unsafe.Add(a, uint32(B)))
	if bs&-129 == 67 {
		goto T
	}
	if bs < 6 {
		goto T
	}
	ha = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	cP = 0
	if base.B2i32(bs == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ha) == cP) == cP {
		goto bS
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = C
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(S)
	Fn2001(m, 42, 37200)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	goto b
bS:
	*(*int64)(unsafe.Add(a, uint32(A))) = 195
	d9 = 4661542273677262848
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = d9
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(S)
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = i8
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d9
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = i9
	Fn671(m, b+1536, b+104, b+88, 931225541)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	ja = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = jb
	ea = *(*int64)(unsafe.Add(a, uint32(w)))
	if 1 < uint64(ea+-1) {
		goto bQ
	}
	dk = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	dl = float64(0)
	if base.F64_gt(dk, dl)|base.F64_lt(dk, dl) == 1 {
		goto R
	}
	goto u
bR:
	bL = *(*float64)(unsafe.Add(a, uint32(bt)))
	if bW&-129 == 67 {
		f0 = 0
		f1 = *(*int32)(unsafe.Add(a, _consts[5]))
		f2 = *(*int32)(unsafe.Add(a, uint32(f1+base.I32_trunc_sat_f64_u(bL))))
		aN = base.B2i32(f2 != f0)
		goto v
	}
	if bW == 4 {
		aN = base.F64_ne(bL, float64(0))
		goto v
	}
	aN = base.B2i32(base.I32_trunc_sat_f64_u(bL) != 0)
	goto v
S:
	ga = *(*int32)(unsafe.Add(a, _consts[156]))
	cW = ga + cV*164 + -164
	cX = b + 1260
	if cX == 0 {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(cW)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(cW))) = cX
	br = 1
	cO = 0
	goto F
bP:
	f9 = *(*int32)(unsafe.Add(a, _consts[143]))
	cV = f9
	goto S
bN:
	aj = bv << 1
	goto bO
bT:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	em = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = em
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = em
	goto k
i:
	jV = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	if jV != 0 {
		goto bU
	}
	if bx == 0 {
		am = N
		aR = H
		aS = f
		goto d
	}
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	gy = 0
	gz = m.G0
	G = gz - 16
	m.G0 = G
	c5 = *(*int32)(unsafe.Add(a, _consts[5]))
	he = *(*float64)(unsafe.Add(a, _consts[142]))
	bB = c5 + base.I32_trunc_sat_f64_u(he)
	gA = *(*int32)(unsafe.Add(a, uint32(bB)))
	if uint32(gA) < 5 {
		goto bV
	}
	gB = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	if 4 < uint32(gB) {
		goto bW
	}
bV:
	ek = 0
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = ek
	*(*int64)(unsafe.Add(a, uint32(G))) = ek
g:
	gD = 0
	jW = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, _consts[141])) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, _consts[142])) = jX
	m.G0 = G + 16
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	jY = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = jZ
	Fn850(m, b+1680, b+952)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	am = N
	aR = H
	aS = f
	goto d
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	jP = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = jQ
	Fn1135(m, b+1728, b+984)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	jR = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = jS
	gs = *(*int32)(unsafe.Add(a, uint32(bz)))
	if uint32(gs) < 3 {
		goto w
	}
	gt = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	if uint32(gt) <= 2 {
		goto w
	}
	gu = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	Y = *(*int64)(unsafe.Add(a, uint32(aO+gu)+16))
	if Y == 0 {
		goto w
	}
	if 18444492273895866367 < uint64(Y) {
		goto bX
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = Y
x:
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	if 1 < uint64(ej+-1) {
		goto bY
	}
	do = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	dp = float64(0)
	if base.F64_gt(do, dp)|base.F64_lt(do, dp) != 1 {
		ak = K
		goto l
	}
	goto i
aq:
	if X&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
		*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
		*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
		*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
		*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
		*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
		*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
		*(*int32)(unsafe.Add(a, uint32(b)+2188)) = H
		*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
		*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
		*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
		*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
		c3 = b + 1744
		*(*int64)(unsafe.Add(a, uint32(c3)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(c3))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(X)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = int64(uint64(X)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_u(base.I32_wrap_i64(X))
	goto k
w:
	ei = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = ei
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = ei
	goto x
bX:
	if Y&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
		*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
		*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
		*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
		*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
		*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
		*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
		*(*int32)(unsafe.Add(a, uint32(b)+2188)) = H
		*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
		*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
		*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
		*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
		c4 = b + 1712
		*(*int64)(unsafe.Add(a, uint32(c4)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(c4))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(Y)), float64(2.251799813685248e+15))
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = int64(uint64(Y)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = base.F64_convert_i32_u(base.I32_wrap_i64(Y))
	goto x
bY:
	if ej == 0 {
		ak = K
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	jT = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = jU
	bA = b + 968
	bX = *(*int64)(unsafe.Add(a, uint32(bA)+8))
	if bX != 1 {
		goto bZ
	}
	dq = *(*float64)(unsafe.Add(a, uint32(bA)))
	dr = float64(0)
	aP = base.F64_gt(dq, dr) | base.F64_lt(dq, dr)
y:
	if aP == 0 {
		ak = K
		goto l
	}
	goto i
bZ:
	bM = *(*float64)(unsafe.Add(a, uint32(bA)))
	if bX&-129 == 67 {
		gv = 0
		gw = *(*int32)(unsafe.Add(a, _consts[5]))
		gx = *(*int32)(unsafe.Add(a, uint32(gw+base.I32_trunc_sat_f64_u(bM))))
		aP = base.B2i32(gx != gv)
		goto y
	}
	if bX == 4 {
		aP = base.F64_ne(bM, float64(0))
		goto y
	}
	aP = base.B2i32(base.I32_trunc_sat_f64_u(bM) != 0)
	goto y
bW:
	gC = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	Z = *(*int64)(unsafe.Add(a, uint32(c5+gC)+32))
	if Z == 0 {
		el = 0
		*(*int64)(unsafe.Add(a, uint32(G)+8)) = el
		*(*int64)(unsafe.Add(a, uint32(G))) = el
		goto g
	}
	if !(18444492273895866367 < uint64(Z)) {
		*(*int64)(unsafe.Add(a, uint32(G)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(G))) = Z
		goto g
	}
	if Z&4398046511104 != 0 {
		Fn1982(m, G, Z)
		a = m.M
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = int64(uint64(Z)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(G))) = base.F64_convert_i32_u(base.I32_wrap_i64(Z))
	goto g
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	if base.F64_gt(bN, float64(0)) != 0 {
		goto b0
	}
	bC = 0
b1:
	al = bC
	aQ = bC
	goto as
b0:
	bC = -1
	goto b1
at:
	bD = 2147483647
	goto au
D:
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+2199)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2204)) = o
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = kb
	Fn659(m, b+1696, b+936, b+920, b+904)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	kc = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = kd
	N = bD
	H = al
	K = ak
	goto C
ai:
	ad = am
	goto aj
ak:
	c8 = bF
	goto al
ag:
	da = int32(ke)
	m.G0 = b
	db = *(*int32)(unsafe.Add(a, uint32(da+4)))
	bI = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = b + 1260
	dd = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	if dd == 0 {
		goto U
	}
	if dc == 0 {
		goto U
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if gJ == dc {
		goto b2
	}
	bJ = 0
b3:
	if bJ != 0 {
		gK = *(*int32)(unsafe.Add(a, uint32(b)+2204))
		gL = *(*int32)(unsafe.Add(a, uint32(b)+2200))
		gM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2199)))
		gN = *(*int32)(unsafe.Add(a, uint32(b)+2192))
		gO = *(*int32)(unsafe.Add(a, uint32(b)+2188))
		gP = *(*int32)(unsafe.Add(a, uint32(b)+2184))
		gQ = *(*int32)(unsafe.Add(a, uint32(b)+2180))
		gR = *(*int32)(unsafe.Add(a, uint32(b)+2176))
		gS = *(*int32)(unsafe.Add(a, uint32(b)+2172))
		gT = *(*int32)(unsafe.Add(a, uint32(b)+2168))
		gU = *(*int32)(unsafe.Add(a, uint32(b)+2164))
		hf = *(*float64)(unsafe.Add(a, uint32(b)+2152))
		gV = *(*int32)(unsafe.Add(a, uint32(b)+2148))
		gW = *(*int32)(unsafe.Add(a, uint32(b)+2144))
		bY = bJ
		c = gW
		d = gV
		n = hf
		g = gU
		h = gT
		i = gS
		j = gR
		k = gQ
		l = gP
		e = gO
		f = gN
		af = gL
		bZ = gK
		aX = gM
		b0 = db
		goto V
	}
	Fn23(m, bI, db)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	base.Wasm_trap_unreachable()
	for {
	}
b2:
	bJ = dd
	goto b3
}
func Fn845(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aY, ce, cf, cg, ch, k, ci, cj, ck, cl, cm, cn, co, cp, cq, cr int64
	var cs, ct, cu, Z, aZ, cv, cw, cx, cy, a0, a1, cz, cA, cB, a2, a3 int64
	var a4, aa, cC, cD, cE, cF, B, cG, cH, cI, cJ, a5, cK, cL, cM, cN int64
	var cO, cP, cQ, cR, cS, a6, cT, cU, cV, C, cW, cX, cY, cZ, a7, c0 int64
	var D, c1, c2, c3, c4, a8, c5, c6, c7, a9, ba, c8, c9, da, db, l int64
	var bb, dc, dd, bc, de, df, dg, E, dh, di, dj, dk, bd, dl, F, dm int64
	var dn, do, dp, be, dq int64
	var dr, b, n, bf, ds, bg, dt, bh, du, bi, bj, ab, G, dv, dw, dx int32
	var dy, c, dz, bk, H, bl, bm, dA, I, J, ac, ad, ae, bn, bo, dB int32
	var bp, dC, af, K, L, ag, ah, ai, bq, br, dD, dE, aj, dF, bs, dG int32
	var ak, bt, bu, bv, dH, dI, N, O, al, am, an, bw, bx, dJ, by, dK int32
	var ao, P, ap, h, i, bz, dL, Q, R, u, bA, bB, v, aq, bC, bD int32
	var ar, bE, bF, bG, e, bH, bI, as, at, au, dM, bJ, av, bK, dN, dO int32
	var dP, dQ, dR, bL, bM, bN, aw, w, ax, x, dS, dT, bO, o, S, ay int32
	var az, aA, bP, bQ, dU, dV, aB, dW, aC, aD, bR, aE, dX, aF, aG, bS int32
	var bT, bU, bV, bW, y, z, A, p, dY, dZ, d0, d1, bX, bY, bZ, d2 int32
	var b0, b1, aH, d3, b2, q, T, aI, aJ, aK, b3, b4, d4, d5, aL, d6 int32
	var b5, aM, b6, aN, U, aO, d7, f, b7, r, V, aP, aQ, aR, b8, b9 int32
	var d8, d9, aS, ea int32
	var eb, aT, aU, aV, ca, aW, cb, aX, cc, W, g, s, ec, ed, X, t float64
	var d, ee, ef, eg, j, eh, ei, cd, ej, ek, el, em, Y, en, eo, ep float64
	var eq float64
	aY = 0
	dr = m.G0
	b = dr - 960
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aY
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n&-129 == 67 {
		goto c
	}
	if n < 6 {
		goto c
	}
	eb = *(*float64)(unsafe.Add(a, uint32(l2)))
	bf = 0
	if base.B2i32(n != 7)|base.B2i32(base.I32_trunc_sat_f64_u(eb) != bf) == bf {
		goto c
	}
	ce = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cf
	cg = *(*int64)(unsafe.Add(a, _consts[157]))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cg
	ch = *(*int64)(unsafe.Add(a, _consts[158]))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ch
	Fn579(m, b+944, b+688, b+672)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	aT = *(*float64)(unsafe.Add(a, uint32(b)+944))
	k = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if k == 1 {
		goto g
	}
	if base.I32_wrap_i64(k) != 6 {
		goto F
	}
	bg = base.I32_trunc_sat_f64_u(aT)
	if bg != 67944 {
		bh = bg
		goto n
	}
	ci = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cn
	Fn938(m, l0, b+96, b+80, b+64)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
h:
	m.G0 = b + 960
	return
G:
	Fn2001(m, 42, 33920)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bi = int32(*(*uint8)(unsafe.Add(a, _consts[145])))
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(bi<<1)+uint32(_consts[1]))))
	ab = bi * 12
	G = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[2])))
	dv = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[3])))
	if uint32(dv) <= uint32(G) {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[2]))) = G + bj
	dw = *(*int32)(unsafe.Add(a, _consts[4]))
	dx = 72
	*(*uint8)(unsafe.Add(a, uint32(dw+int32(uint32(G)>>4)))) = uint8(dx)
	c = G
I:
	dz = 0
	bk = *(*int32)(unsafe.Add(a, _consts[5]))
	H = bk + c
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = dz
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = 4
	bl = c + 16
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(H))) = 0
	base.MemoryFill(m, bk+bl, int32(0), int32(32))
	aU = base.F64_convert_i32_u(c)
	aV = *(*float64)(unsafe.Add(a, uint32(l3)))
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aZ = Z & 4294967295
	if aZ != 0 {
		goto J
	}
	bm = base.I32_trunc_sat_f64_u(aV)
	if bm == 0 {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = aV
	if bm == 0 {
		goto L
	}
M:
	cx = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cy
	Fn749(m, b+944, b+656)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
N:
	ca = *(*float64)(unsafe.Add(a, uint32(b)+944))
	if 9218868437227405311 < base.I64_reinterpret_f64(ca)&9223372036854775807 {
		W = float64(0)
		goto O
	}
	aW = base.F64_trunc(ca)
	cb = float64(4.294967296e+09)
	aX = base.F64_copysign(base.F64_sub(aW, base.F64_mul(base.F64_trunc(base.F64_mul(aW, float64(2.3283064365386963e-10))), cb)), aW)
	if base.F64_lt(aX, float64(0)) != 0 {
		goto P
	}
	cc = aX
Q:
	W = cc
O:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l3))) = W
	if n != 0 {
		s = W
		goto o
	}
	if base.F64_ne(W, float64(0)) != 0 {
		goto i
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[5]))
	ac = J + c
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if uint32(ad) <= uint32(I) {
		af = J
		goto p
	}
	ae = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if uint32(ae) <= uint32(I) {
		af = J
		goto p
	}
	if uint32(ad) < uint32(ae) {
		goto R
	}
	bn = ae
S:
	bo = (bn - I) << 3
	if bo == 0 {
		goto T
	}
	dB = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	bp = 0
	base.MemoryFill(m, J+dB+bp, bp, bo)
T:
	dC = *(*int32)(unsafe.Add(a, _consts[5]))
	af = dC
p:
	*(*int32)(unsafe.Add(a, uint32(af+c))) = I
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
d:
	*(*float64)(unsafe.Add(a, uint32(l0))) = aU
	goto h
a:
	return
g:
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = k
	co = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cu
	Fn1307(m, l0, b+48, b+32, b+16, b)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	goto h
n:
	if k != 7 {
		goto g
	}
	if bh == 0 {
		goto c
	}
	goto g
F:
	if k == 0 {
		goto c
	}
	bh = base.I32_trunc_sat_f64_u(aT)
	goto n
H:
	dy = Fn2003(m, bj, 72)
	a = m.M
	c = dy
	goto I
q:
	cE = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(l2))) = cF
	if base.F64_ne(s, float64(0)) != 0 {
		goto U
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[5]))
	al = O + c
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if uint32(am) <= uint32(N) {
		ao = O
		goto r
	}
	an = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if uint32(an) <= uint32(N) {
		ao = O
		goto r
	}
	if uint32(am) < uint32(an) {
		goto V
	}
	bw = an
W:
	bx = (bw - N) << 3
	if bx == 0 {
		goto X
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(al)+4))
	by = 0
	base.MemoryFill(m, O+dJ+by, by, bx)
X:
	dK = *(*int32)(unsafe.Add(a, _consts[5]))
	ao = dK
r:
	*(*int32)(unsafe.Add(a, uint32(ao+c))) = N
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	goto d
Y:
	cC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cD
	Fn575(m, b+944, b+640)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	goto q
j:
	bv = *(*int32)(unsafe.Add(a, _consts[5]))
	dH = *(*int32)(unsafe.Add(a, uint32(bv+c)+4))
	*(*int64)(unsafe.Add(a, uint32(bv+dH))) = aa
	*(*float64)(unsafe.Add(a, uint32(l0))) = aU
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	goto h
k:
	aa = a0<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto j
Z:
	if base.F64_ge(g, float64(0)) == 0 {
		goto aa
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto k
	}
aa:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto s
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto s
	}
	bu = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
ab:
	aa = base.I64_extend_i32_u(bu) | -2212217395085312
	goto j
ac:
	a2 = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(a2) {
		goto ad
	}
	a3 = a2
ae:
	aa = a3
	goto j
o:
	cz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cz&4294967167 != 67 {
		goto Y
	}
	cA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cB
	goto q
i:
	K = 1
	L = *(*int32)(unsafe.Add(a, _consts[5]))
	ag = L + c
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if uint32(ah) <= uint32(K) {
		aj = L
		goto t
	}
	ai = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if uint32(ai) <= uint32(K) {
		aj = L
		goto t
	}
	if uint32(ah) < uint32(ai) {
		goto af
	}
	bq = ai
ag:
	br = (bq - K) << 3
	if br == 0 {
		goto ah
	}
	dD = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	base.MemoryFill(m, L+dD+8, int32(0), br)
ah:
	dE = *(*int32)(unsafe.Add(a, _consts[5]))
	aj = dE
t:
	*(*int32)(unsafe.Add(a, uint32(aj+c))) = K
	g = *(*float64)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	a1 = a0 + -1
	if 3 < uint64(a1) {
		goto k
	}
	switch base.I32_wrap_i64(a1) {
	default:
		goto ac
	case 1, 2:
		goto k
	case 3:
		goto Z
	}
u:
	s = float64(4.294967295e+09)
	goto o
K:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4751297606873776128
	if n == 0 {
		goto i
	}
	goto u
L:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4751297606873776128
	if n != 0 {
		goto u
	}
	goto i
J:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = aV
	if aZ != 1 {
		goto M
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cw
	goto N
P:
	cc = base.F64_add(aX, cb)
	goto Q
R:
	bn = ad
	goto S
af:
	bq = ah
	goto ag
ad:
	a3 = 9221120237041090560
	goto ae
s:
	dF = 0
	bs = Fn1981(m, dF, 4)
	a = m.M
	dG = *(*int32)(unsafe.Add(a, _consts[5]))
	ak = bs + dG
	a4 = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(ak))) = base.F64_lt(g, float64(0))
	if uint64(a4) < 4294967296 {
		goto ai
	}
	bt = 2
aj:
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = bt
	bu = bs
	goto ab
ai:
	bt = 1
	goto aj
U:
	P = *(*int32)(unsafe.Add(a, _consts[5]))
	ec = *(*float64)(unsafe.Add(a, uint32(l1)))
	ap = P + base.I32_trunc_sat_f64_u(ec)
	h = *(*int32)(unsafe.Add(a, uint32(ap)))
	ed = *(*float64)(unsafe.Add(a, uint32(l2)))
	i = P + base.I32_trunc_sat_f64_u(ed)
	bz = *(*int32)(unsafe.Add(a, uint32(i)))
	if bz != -1 {
		e = bz
		goto v
	}
	X = float64(0)
	dL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(i)+8))
	R = *(*int32)(unsafe.Add(a, uint32(P+(dL-Q)+-4)))
	if R < 0 {
		d = X
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 83 <= u {
		goto ak
	}
	v = 1
l:
	aq = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if -1 < aq {
		goto al
	}
	if R < Q {
		d = X
		goto e
	}
	t = base.F64_floor(base.F64_div(base.F64_convert_i32_s(R-Q), base.F64_convert_i32_u(v)))
	if base.F64_gt(t, float64(-2.147483649e+09)) == 0 {
		goto w
	}
	if base.F64_lt(t, float64(2.147483648e+09)) == 0 {
		goto w
	}
	ar = base.I32_trunc_sat_f64_s(t)
am:
	if ar < 0 {
		d = X
		goto e
	}
	bE = ar
an:
	d = base.F64_convert_i32_u(bE)
e:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto x
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto x
	}
	e = base.I32_trunc_sat_f64_s(d)
v:
	switch e {
	case 0:
		goto ao
	case 1:
		goto ap
	default:
	}
	if e <= h {
		goto aq
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c7
	Fn2085(m, b+944, c, b+112)
	a = m.M
	el = *(*float64)(unsafe.Add(a, uint32(b)+944))
	f = base.I32_trunc_sat_f64_s(el)
b:
	b7 = 0
	if b7 < f {
		goto ar
	}
	r = b7
as:
	V = *(*int32)(unsafe.Add(a, _consts[5]))
	aP = V + c
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if uint32(aQ) <= uint32(r) {
		aS = V
		goto y
	}
	aR = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	if uint32(aR) <= uint32(r) {
		aS = V
		goto y
	}
	if uint32(aQ) < uint32(aR) {
		goto at
	}
	b8 = aR
au:
	b9 = (b8 - r) << 3
	if b9 == 0 {
		goto av
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	base.MemoryFill(m, V+d8+r<<3, int32(0), b9)
av:
	d9 = *(*int32)(unsafe.Add(a, _consts[5]))
	aS = d9
y:
	*(*int32)(unsafe.Add(a, uint32(aS+c))) = r
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	goto d
V:
	bw = am
	goto W
ak:
	if !(85 <= uint32(u)) {
		v = 2
		goto l
	}
	if !(87 <= uint32(u)) {
		v = 4
		goto l
	}
	if u == 90 {
		goto aw
	}
	bA = 8
ax:
	if u == 89 {
		goto ay
	}
	bB = bA
az:
	v = bB
	goto l
aw:
	bA = 4
	goto ax
ay:
	bB = 2
	goto az
w:
	if base.F64_lt(t, float64(0)) != 0 {
		goto aA
	}
	bC = 2147483647
aB:
	if base.F64_ne(t, t) != 0 {
		goto aC
	}
	bD = bC
aD:
	ar = bD
	goto am
al:
	if aq*v+Q <= R {
		bE = aq
		goto an
	}
	d = X
	goto e
aA:
	bC = -2147483648
	goto aB
aC:
	bD = 0
	goto aD
x:
	if base.F64_lt(d, float64(0)) != 0 {
		goto aE
	}
	bF = 2147483647
aF:
	if base.F64_ne(d, d) != 0 {
		goto aG
	}
	bG = bF
aH:
	e = bG
	goto v
aE:
	bF = -2147483648
	goto aF
aG:
	bG = 0
	goto aH
ap:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = 0
	bK = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bK == 67 {
		goto aI
	}
	if bK != 195 {
		goto aJ
	}
	dN = *(*int32)(unsafe.Add(a, uint32(i)))
	if dN < 1 {
		goto aK
	}
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	j = base.F64_convert_i32_u(dO)
aL:
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto z
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto z
	}
	bN = base.I32_trunc_sat_f64_s(j)
aM:
	if 1 <= h {
		goto aN
	}
	cd = float64(0)
	aE = 0
aO:
	if base.F64_gt(s, base.F64_convert_i32_s(aE)) == 0 {
		f = aE
		goto b
	}
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(h)
	c1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	c2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = D
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c1
	Fn1154(m, b+944, b+400, b+384, b+368)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	ej = *(*float64)(unsafe.Add(a, uint32(b)+944))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a8
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c5
	Fn2085(m, b+944, c, b+352)
	a = m.M
	ek = *(*float64)(unsafe.Add(a, uint32(b)+944))
	f = base.I32_trunc_sat_f64_s(ek)
	goto b
ao:
	bH = 0
	if h < 1 {
		f = bH
		goto b
	}
	if base.F64_gt(s, float64(0)) == 0 {
		f = bH
		goto b
	}
	bI = 0
	as = bI
	at = bI
aP:
	B = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(at)
	au = at + 1
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(au)
	cG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = B
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = B
	Fn1154(m, b+944, b+624, b+608, b+592)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	ee = *(*float64)(unsafe.Add(a, uint32(b)+944))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a5
	cK = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cK
	Fn2085(m, b+944, c, b+576)
	a = m.M
	if h <= au {
		goto aQ
	}
	bJ = as + 1
	if bJ < as {
		goto aR
	}
	av = bJ
aS:
	if base.F64_gt(s, base.F64_convert_i32_s(av)) != 0 {
		as = av
		at = au
		goto aP
	}
aQ:
	ef = *(*float64)(unsafe.Add(a, uint32(b)+944))
	f = base.I32_trunc_sat_f64_s(ef)
	goto b
aR:
	av = 2147483647
	goto aS
A:
	eg = *(*float64)(unsafe.Add(a, uint32(b)+944))
	j = eg
	goto aL
aI:
	cP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cS
	Fn576(m, b+944, b+560, b+544)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	goto A
aJ:
	Fn2001(m, 42, 33920)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	cL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cO
	Fn594(m, b+944, b+528, b+512)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	goto A
z:
	if base.F64_lt(j, float64(0)) != 0 {
		goto aT
	}
	bL = 2147483647
aU:
	if base.F64_ne(j, j) != 0 {
		goto aV
	}
	bM = bL
aW:
	bN = bM
	goto aM
aT:
	bL = -2147483648
	goto aU
aV:
	bM = 0
	goto aW
aN:
	aw = 0
	w = aw
	ax = aw
	x = aw
aX:
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(ap+4+w))))
	if bN != dS {
		aC = ax
		aD = x
		goto B
	}
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_s(x)
	a6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a6
	cT = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cV
	dT = Fn2104(m, b+496, b+480)
	a = m.M
	if 1 < uint32(dT) {
		goto aY
	}
	bO = 0
	if bO < x {
		goto aZ
	}
	o = bO
a0:
	S = *(*int32)(unsafe.Add(a, _consts[5]))
	ay = S + c
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if uint32(az) <= uint32(o) {
		aB = S
		goto C
	}
	aA = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	if uint32(aA) <= uint32(o) {
		aB = S
		goto C
	}
	if uint32(az) < uint32(aA) {
		goto a1
	}
	bP = aA
a2:
	bQ = (bP - o) << 3
	if bQ == 0 {
		goto a3
	}
	dU = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	base.MemoryFill(m, S+dU+o<<3, int32(0), bQ)
a3:
	dV = *(*int32)(unsafe.Add(a, _consts[5]))
	aB = dV
C:
	*(*int32)(unsafe.Add(a, uint32(aB+c))) = o
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	goto d
a4:
	cd = base.F64_convert_i32_s(aC)
	aE = aD
	goto aO
B:
	bR = w + 1
	if bR < h {
		w = bR
		ax = aC
		x = aD
		goto aX
	}
	goto a4
aY:
	C = 1
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_s(ax)
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(w)
	cW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cX = *(*int64)(unsafe.Add(a, uint32(l1)))
	cY = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = C
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cW
	Fn1154(m, b+944, b+464, b+448, b+432)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	eh = *(*float64)(unsafe.Add(a, uint32(b)+944))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = eh
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a7
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c0
	Fn2085(m, b+944, c, b+416)
	a = m.M
	ei = *(*float64)(unsafe.Add(a, uint32(b)+944))
	aC = w + 1
	aD = base.I32_trunc_sat_f64_s(ei)
	goto B
aZ:
	o = x
	goto a0
a1:
	bP = az
	goto a2
aq:
	aF = 0
	aG = h - e
	if aG < aF {
		U = aF
		aO = aF
		goto m
	}
	bS = 1
	if bS < e {
		goto a5
	}
	bT = bS
a6:
	bU = 4
	bV = 0
	bW = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	y = bV
	z = bV
a7:
	A = z
a8:
	if 1 <= e {
		goto a9
	}
	aH = z
ba:
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_s(y)
	bc = 1
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bc
	de = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dg
	d3 = Fn2104(m, b+272, b+256)
	a = m.M
	if 1 < uint32(d3) {
		goto bb
	}
	b2 = 0
	if b2 < y {
		goto bc
	}
	q = b2
bd:
	T = *(*int32)(unsafe.Add(a, _consts[5]))
	aI = T + c
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if uint32(aJ) <= uint32(q) {
		aL = T
		goto D
	}
	aK = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	if uint32(aK) <= uint32(q) {
		aL = T
		goto D
	}
	if uint32(aJ) < uint32(aK) {
		goto be
	}
	b3 = aK
bf:
	b4 = (b3 - q) << 3
	if b4 == 0 {
		goto bg
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	base.MemoryFill(m, T+d4+q<<3, int32(0), b4)
bg:
	d5 = *(*int32)(unsafe.Add(a, _consts[5]))
	aL = d5
D:
	*(*int32)(unsafe.Add(a, uint32(aL+c))) = q
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	goto d
m:
	if base.F64_gt(s, base.F64_convert_i32_s(U)) == 0 {
		f = U
		goto b
	}
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_s(aO)
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_s(h)
	dm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	dn = *(*int64)(unsafe.Add(a, uint32(l1)))
	do = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = F
	dp = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dm
	Fn1154(m, b+944, b+176, b+160, b+144)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+952))
	ep = *(*float64)(unsafe.Add(a, uint32(b)+944))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = be
	dq = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dq
	Fn2085(m, b+944, c, b+128)
	a = m.M
	eq = *(*float64)(unsafe.Add(a, uint32(b)+944))
	f = base.I32_trunc_sat_f64_s(eq)
	goto b
a5:
	bT = e
	goto a6
bh:
	U = y
	aO = z
	goto m
f:
	b6 = A + 1
	if b6 < A {
		goto bi
	}
	aN = b6
bj:
	if aN <= aG {
		A = aN
		goto a8
	}
	goto bh
a9:
	if base.B2i32(bW|128 == 195) == 0 {
		goto G
	}
	p = 0
bk:
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(ap+bU+A+p))))
	if bW != 195 {
		goto bl
	}
	a9 = 1
	dZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if dZ <= p {
		Y = math.Float64frombits(uint64(0x7ff8000000000000))
		l = a9
		goto E
	}
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(i+bU+p))))
	Y = base.F64_convert_i32_u(d0)
	l = a9
E:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = Y
	bX = dY & 255
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(bX)
	bb = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bb
	dc = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dd
	bY = Fn2106(m, b+304, b+288)
	a = m.M
	if bY != 2 {
		b0 = bY
		goto bm
	}
	if base.I32_wrap_i64(l) == 2 {
		goto f
	}
	if l&4294967167 != 67 {
		goto f
	}
	if bX != 0 {
		goto f
	}
	bZ = base.I32_trunc_sat_f64_u(Y)
	if bZ == 0 {
		goto bn
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(P+bZ)))
	b0 = base.B2i32(d2 == 0)
bm:
	if b0 == 0 {
		goto f
	}
bn:
	b1 = p + 1
	if bT != b1 {
		p = b1
		goto bk
	}
	aH = A
	goto ba
bl:
	ba = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ba
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(p)
	c8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	c9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	da = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c8
	Fn576(m, b+944, b+336, b+320)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+952))
	em = *(*float64)(unsafe.Add(a, uint32(b)+944))
	Y = em
	l = db
	goto E
bb:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = aU
	E = 1
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_s(z)
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_s(aH)
	dh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = E
	dk = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = E
	Fn1154(m, b+944, b+240, b+224, b+208)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+952))
	en = *(*float64)(unsafe.Add(a, uint32(b)+944))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = en
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bd
	dl = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dl
	Fn2085(m, b+944, c, b+192)
	a = m.M
	eo = *(*float64)(unsafe.Add(a, uint32(b)+944))
	b5 = base.I32_trunc_sat_f64_s(eo)
	aM = aH + e
	if aM <= aG {
		y = b5
		z = aM
		goto a7
	}
	U = b5
	aO = aM
	goto m
bc:
	q = y
	goto bd
be:
	b3 = aJ
	goto bf
bi:
	aN = 2147483647
	goto bj
ar:
	r = f
	goto as
at:
	b8 = aQ
	goto au
}
func Fn1337(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var jo, b, e6, e7, c, jp, be, cT, bf, e8, bg, bh, e9, jq, fa, fb int32
	var cU, bi, jr, js, jt, ju, d, fc, fd, bj, fe, ff, cV, fg, jv, bk int32
	var cW, bl, fh, bm, bn, fi, jw, fj, fk, cX, bo, jx, jy, jz, jA, e int32
	var fl, fm, bp, fn, fo, cY, fp, jB, bq, cZ, br, fq, bs, bt, fr, jC int32
	var fs, ft, c0, bu, jD, jE, jF, jG, f, fu, fv, bv, fw, fx, c1, fy int32
	var jH, jI, fz, c2, bw, fA, bx, by, fB, jJ, fC, fD, c3, bz, jK, jL int32
	var jM, jN, g, fE, fF, bA, fG, c4, c5, fH, bB, c6, bC, fI, bD, bE int32
	var fJ, jO, fK, fL, c7, bF, jP, jQ, jR, jS, h, fM, fN, bG, fO, fP int32
	var c8, fQ, jT, fR, c9, bH, fS, bI, bJ, fT, jU, fU, fV, da, bK, jV int32
	var jW, jX, jY, i, fW, fX, bL, fY, db, dc, fZ, dd, f0, de, bM, f1 int32
	var bN, bO, f2, jZ, f3, f4, df, bP, j0, j1, j2, j3, j, f5, f6, bQ int32
	var f7, f8, dg, f9, ga, dh, bR, gb, bS, bT, gc, j4, gd, ge, di, bU int32
	var j5, j6, j7, j8, k, gf, gg, bV, gh, dj, dk, gi, gj, gk, dl, dm int32
	var bW, gl, bX, bY, gm, j9, gn, gp, dn, bZ, ka, kb, kc, kd, l, gq int32
	var gr, b0, gs, gt, do, gu, gv, b1, dp, b2, gw, b3, b4, gx, ke, gy int32
	var gz, dq, b5, kf, kg, kh, ki, n, gA, gB, b6, gC, gD, dr, gE, gF int32
	var kj, ds, dt, b7, gG, b8, b9, gH, kk, gI, gJ, du, ca, kl, km, kn int32
	var ko, o, gK, gL, cb, gM, dv, gN, gO, gP, dw, cc, gQ, kp, dx, cd int32
	var gR, ce, cf, gS, kq, gT, gU, dy, cg, kr, ks, kt, ku, p, gV, gW int32
	var ch, gX, dz, gY, gZ, g0, kv, dA, dB, ci, g1, cj, ck, g2, kw, g3 int32
	var g4, dC, cl, kx, ky, kz, kA, q, g5, g6, cm, g7, dD, g8, g9, ha int32
	var hb, hc, hd, he, hf, dE, cn, hg, co, cp, hh, kB, hi, hj, dF, cq int32
	var kC, kD, kE, kF, r, hk, hl, cr, hm, dG, dH, hn, ho, kG, hp, dI int32
	var cs, hq, ct, cu, hr, kH, hs, ht, dJ, cv, kI, kJ, kK, kL, s, hu int32
	var hv, cw, hw, dK, dL, hx, hy, hz, hA, hB, dM, cx, hC, cy, cz, hD int32
	var kM, hE, hF, dN, cA, kN, kO, kP, kQ, t, hG, hH, cB, hI, dO, dP int32
	var hJ, hK, hL, kR, hM, hN, hO, hP, hQ, hR, dQ, hS, dR, cC, hT, cD int32
	var cE, hU, kS, hV, hW, dS, cF, kT, kU, kV, kW, u, hX, hY, cG, hZ int32
	var dT, h0, h1, h2, cH, dU, cI, h3, cJ, cK, h4, kX, h5, h6, dV, cL int32
	var kY, kZ, k0, k1, v, h7, h8, cM, h9, ia, dW, ib, ic, k2, k3, V int32
	var W, X, Y, k4, id, ie, k5, ig, ih, k6, ii, ij, ik, k7, il, im int32
	var in, io, ip, k8, iq, ir, is, it, iu, iv, iw, ix, iy, iz, k9, iA int32
	var la, iB, iC, iD, lb, iE, lc, iF, ld, iG, iH, le, lf, iI, iJ, iK int32
	var iL, lg, lh, iM, iN, li, iO, lj, iP, iQ, iR, lk, iS, ll, iT, lm int32
	var ln, iU, dX, cN, iV, cO, cP, iW, lo, iX, iY, dY, cQ, lp, lq, lr int32
	var ls, w, iZ, i0, cR, i1, dZ, d0, i2, lt, lu, lv, lw, lx, ly int32
	var x, lz, lA, i3, lB, lC, lD, lE, lF, y, lG, lH, i4, lI, Z, z int64
	var lJ, lK, i5, lL, lM, lN, lO, lP, aa, ab, lQ, lR, lS, lT, A, lU int64
	var lV, ac, B, lW, lX, i6, lY, lZ, l8, C, l9, ma, ad, D, mb, mc int64
	var E, md, me, ae, F, mf, mg, G, mh, mi, i7, mj, H, mk, ml, I int64
	var mm, mn, mo, mp, mq, mr, J, ms, mt, af, ag, ah, ai, K, mu, mv int64
	var i8, mw, mx, my, mz, mA, L, mB, mC, aj, ak, N, mD, mE, al, mF int64
	var mG, mH, mI, mJ, mK, am, an, ao, ap, aq, ar, O, mL, mM, P, mN int64
	var mO, i9, mP, mQ, mR, mS, mT, mU, mV, ja, Q, jb, R, jc, S, T int64
	var jd, mW, mX, mY, mZ, m0, m1, m2, m3, m4, m5, as, d1, at, d2, je int64
	var m6, m7, m8, m9, na, d3, au, d4, av, d5, nb, nc, nd, ne, nf, ng int64
	var nh, ni, nj, nk, nl, nm, d6, aw, d7, ax, d8, ay, d9, nn, no, np int64
	var nq, nr, ns, nt, nu, nv, nw, nx, ny, nz, nA, ea, az, eb, aA, ec int64
	var aB, ed, aC, ee, aD, ef, nB, nC, nD, nE, nF, nG, nH, nI, nJ, nK int64
	var nL, nM, nN, nO, nP, nQ, nR, nS, eg, aE, eh, aF, ei, aG, ej, aH int64
	var ek, aI, el, aJ, em, aK, en, aL, eo, aM, ep, aN, eq, nT, nU, nV int64
	var nW, nX, nY, nZ, n0, n1, n2, n3, n4, n5, n6, n7, n8, n9, oa, ob int64
	var oc, od, oe, of, og, oh, oi, er, aO, es, oj, ok, ol, om, on, oo int64
	var op, oq, or, os, et, aP, eu, aQ, ev, aR, ew, ot, ou, ov, ow, ox int64
	var oy, oz, oA, oB, oC, oD, oE, ex, aS, ey, jf, oF, oG, oH, oI, oJ int64
	var oK, oL, oM, oN, ez, aT, eA, oO, oP, oQ, oR, oS, oT, oU, oV, eB int64
	var aU, eC, aV, eD, jg, oW, oX, oY, oZ, o0, o1, o2, o3, o4, o5, o6 int64
	var eE, o7, o8, o9, pa, pb, pc, pd, pe, eF, aW, eG, aX, eH, aY, eI int64
	var aZ, eJ, pf, pg, ph, pi, pj, pk, pl, pm, pn, po, pp, pq, pr, ps int64
	var pt, pu, eK, pv, pw, px, py, pz, pA, eL, a0, eM, a1, eN, pB, pC int64
	var pD, pE, pF, pG, pH, pI, pJ, pK, a2, eO, jh, pL, pM, pN, pO, pP int64
	var pQ, pR, a3, eP, a4, eQ, a5, eR, ji, pS, pT, pU, pV, pW, pX, pY int64
	var a6, eS, jj, pZ, p0, p1, a7, eT, jk, p2, p3, p4, p5, p6, eU, jl int64
	var p7, p8, p9, qa, qb, U, qc, qd, a8, eV, a9, eW, cS, qe, qf, qg int64
	var qh, qi, qj, qk, ql, eX, ba, eY, jm, qm, qn, qo, qp, qq, qr, qs int64
	var eZ, jn, qt, qu, qv, qw, qx, qy, qz, e0, qA, qB, qC, qD, qE, qF int64
	var e1, bb, e2, qG, qH, qI, qJ, qK, qL, qM, qN, e3, bc, e4, bd, e5 int64
	var qO, qP, qQ, qR, qS, qT, qU, qV, qW, qX int64
	var qY float64
	_ = kp
	jo = m.G0
	b = jo - 4528
	m.G0 = b
	e6 = 1
	e7 = int32(*(*uint16)(unsafe.Add(a, uint32(l1<<(uint(e6)%32))+uint32(_consts[159]))))
	c = *(*int32)(unsafe.Add(a, uint32(e7<<2)+uint32(_consts[160])))
	jp = int32(*(*uint16)(unsafe.Add(a, uint32(e7<<(uint(e6)%32))+uint32(_consts[161]))))
	switch jp + -1 {
	case 0:
		goto cc
	case 1:
		goto cd
	case 2:
		goto ce
	case 3:
		goto cf
	case 4:
		goto cg
	case 5:
		goto ch
	case 6:
		goto ci
	case 7:
		goto cj
	case 8:
		goto ck
	case 9:
		goto cl
	case 10:
		goto cm
	case 11:
		goto cn
	case 12:
		goto co
	case 13:
		goto cp
	case 14:
		goto cq
	case 15:
		goto cr
	case 16:
		goto cs
	case 17:
		goto ct
	case 18:
		goto cu
	case 19:
		goto cv
	case 20:
		goto cw
	case 21:
		goto cx
	case 22:
		goto cy
	case 23:
		goto cz
	case 24:
		goto cA
	case 25:
		goto cB
	case 26:
		goto cC
	case 27:
		goto cD
	case 28:
		goto cE
	case 29:
		goto cF
	case 30:
		goto cG
	case 31:
		goto cH
	case 32:
		goto cI
	case 33:
		goto cJ
	case 34:
		goto cK
	default:
	}
	qY = *(*float64)(unsafe.Add(a, uint32(l2)))
	k3 = *(*int32)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[162])))
	if 0 < l6 {
		goto cL
	}
	ja = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = ja
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = ja
cM:
	jb = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = jb
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = jb
cN:
	jc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = jc
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = jc
cO:
	jd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = jd
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = jd
cP:
	mW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = mW
	mX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = mX
	mY = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = mY
	mZ = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = mZ
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = m0
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = m1
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = m2
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = m3
	m4 = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b))) = m4
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = m5
	m.T0[k3].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, l0, base.I64_extend_i32_u(l6)<<32|base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(qY)), b+64, b+48, b+32, b+16, b)
	a = m.M
	k4 = m.ExcPending
	if k4 != 0 {
		goto a
	}
b:
	m.G0 = b + 4528
	return
c:
	if l6 < 2 {
		e4 = -2251799813685248
		goto w
	}
	bc = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if 18444492273895866367 < uint64(bc) {
		goto cQ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = bc
x:
	if l6 < 3 {
		e5 = -2251799813685248
		goto y
	}
	bd = *(*int64)(unsafe.Add(a, uint32(l7)+16))
	if 18444492273895866367 < uint64(bd) {
		goto cR
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = bd
d:
	qO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = qO
	qP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = qP
	qQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = qQ
	qR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = qR
	qS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = qS
	qT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = qT
	qU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = qU
	qV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = qV
	qW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = qW
	qX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = qX
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, l0, b+240, b+224, b+208, b+192, b+176)
	a = m.M
	ly = m.ExcPending
	if ly != 0 {
		goto a
	}
	goto b
z:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = int64(uint64(e3)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = base.F64_convert_i32_u(base.I32_wrap_i64(e3))
	goto c
e:
	if l6 < 2 {
		e2 = -2251799813685248
		goto A
	}
	bb = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if 18444492273895866367 < uint64(bb) {
		goto cS
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = bb
B:
	qG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = qG
	qH = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = qH
	qI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = qI
	qJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = qJ
	qK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = qK
	qL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = qL
	qM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = qM
	qN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = qN
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, b+368, b+352, b+336, b+320)
	a = m.M
	lx = m.ExcPending
	if lx != 0 {
		goto a
	}
	goto b
C:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = int64(uint64(e1)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = base.F64_convert_i32_u(base.I32_wrap_i64(e1))
	goto e
f:
	qA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = qA
	qB = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = qB
	qC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = qC
	qD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = qD
	qE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = qE
	qF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = qF
	m.T0[c].(func(*base.Module, int32, int32, int32, int32))(m, l0, b+416, b+400, b+384)
	a = m.M
	lw = m.ExcPending
	if lw != 0 {
		goto a
	}
	goto b
D:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = int64(uint64(e0)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = base.F64_convert_i32_u(base.I32_wrap_i64(e0))
	goto f
g:
	jn = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = jn
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = base.F64_convert_i32_u(g)
	qt = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = qt
	qu = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = qu
	qv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = qv
	qw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = qw
	qx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = qx
	qy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = qy
	qz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = qz
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = jn
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, b+512, b+496, b+480, b+464)
	a = m.M
	lv = m.ExcPending
	if lv != 0 {
		goto a
	}
	goto b
E:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = int64(uint64(eZ)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = base.F64_convert_i32_u(base.I32_wrap_i64(eZ))
	goto g
h:
	if l6 < 2 {
		eY = -2251799813685248
		goto F
	}
	ba = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if 18444492273895866367 < uint64(ba) {
		goto cT
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = ba
G:
	jm = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = jm
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = base.F64_convert_i32_u(i)
	qm = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = qm
	qn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = qn
	qo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = qo
	qp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = qp
	qq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = qq
	qr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = qr
	qs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = qs
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = jm
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, b+640, b+624, b+608, b+592)
	a = m.M
	lu = m.ExcPending
	if lu != 0 {
		goto a
	}
	goto b
H:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = int64(uint64(eX)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = base.F64_convert_i32_u(base.I32_wrap_i64(eX))
	goto h
I:
	iU = 4
	if iU < l6 {
		goto cU
	}
	dX = iU
cV:
	if l6 < dX {
		goto cW
	}
	cN = l6
cX:
	iV = 4
	if iV < cN {
		goto cY
	}
	cO = iV
cZ:
	if 16777217 <= cN {
		goto c0
	}
	cP = cO << 3
	iW = cP + 16
	if uint32(iW) < 8193 {
		goto c1
	}
	lo = Fn2003(m, iW, 72)
	a = m.M
	w = lo
J:
	iZ = 0
	i0 = *(*int32)(unsafe.Add(a, _consts[5]))
	cR = i0 + w
	*(*int32)(unsafe.Add(a, uint32(cR)+12)) = iZ
	*(*int32)(unsafe.Add(a, uint32(cR)+8)) = cO
	i1 = w + 16
	*(*int32)(unsafe.Add(a, uint32(cR)+4)) = i1
	*(*int32)(unsafe.Add(a, uint32(cR))) = l6
	if cP == iZ {
		goto c2
	}
	base.MemoryFill(m, i0+i1, int32(0), cP)
c2:
	if 1 <= l6 {
		goto c3
	}
	eV = -2251799813685248
c4:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = int64(uint64(eV)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = base.F64_convert_i32_u(base.I32_wrap_i64(eV))
K:
	if l6 < 2 {
		eW = -2251799813685248
		goto L
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if 18444492273895866367 < uint64(a9) {
		goto c5
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = a9
M:
	cS = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = cS
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = base.F64_convert_i32_u(j)
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = base.F64_convert_i32_u(w)
	qe = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = qe
	qf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = qf
	qg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = qg
	qh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = qh
	qi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = qi
	qj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = qj
	qk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = qk
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cS
	ql = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ql
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, l0, b+736, b+720, b+704, b+688, b+672)
	a = m.M
	lt = m.ExcPending
	if lt != 0 {
		goto a
	}
	goto b
i:
	jl = 72
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = jl
	*(*float64)(unsafe.Add(a, uint32(b)+4032)) = base.F64_convert_i32_u(k)
	p7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = p7
	p8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = p8
	p9 = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = p9
	qa = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = qa
	qb = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = qb
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = jl
	m.T0[c].(func(*base.Module, int32, int32, int32, int32))(m, l0, b+816, b+800, b+784)
	a = m.M
	ln = m.ExcPending
	if ln != 0 {
		goto a
	}
	goto b
N:
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = int64(uint64(eU)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+4048)) = base.F64_convert_i32_u(base.I32_wrap_i64(eU))
	goto i
O:
	if 0 < l6 {
		goto c6
	}
	eT = -2251799813685248
c7:
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = int64(uint64(eT)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+4000)) = base.F64_convert_i32_u(base.I32_wrap_i64(eT))
P:
	jk = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = jk
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = base.F64_convert_i32_u(l)
	p2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = p2
	p3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = p3
	p4 = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = p4
	p5 = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = p5
	p6 = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = p6
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = jk
	m.T0[c].(func(*base.Module, int32, int32, int32, int32))(m, l0, b+880, b+864, b+848)
	a = m.M
	lm = m.ExcPending
	if lm != 0 {
		goto a
	}
	goto b
Q:
	if 0 < l6 {
		goto c8
	}
	eS = -2251799813685248
c9:
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = int64(uint64(eS)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3920)) = base.F64_convert_i32_u(base.I32_wrap_i64(eS))
R:
	*(*float64)(unsafe.Add(a, uint32(b)+3904)) = base.F64_convert_i32_u(o)
	jj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = jj
	pZ = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = pZ
	p0 = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = p0
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = jj
	p1 = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = p1
	m.T0[c].(func(*base.Module, int32, int32, int32))(m, l0, b+960, b+944)
	a = m.M
	ll = m.ExcPending
	if ll != 0 {
		goto a
	}
	goto b
S:
	if 0 < l6 {
		goto da
	}
	eP = -2251799813685248
db:
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = int64(uint64(eP)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = base.F64_convert_i32_u(base.I32_wrap_i64(eP))
T:
	if l6 < 2 {
		eQ = -2251799813685248
		goto U
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if 18444492273895866367 < uint64(a4) {
		goto dc
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = a4
V:
	if l6 < 3 {
		eR = -2251799813685248
		goto W
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(l7)+16))
	if 18444492273895866367 < uint64(a5) {
		goto dd
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = a5
X:
	*(*float64)(unsafe.Add(a, uint32(b)+3824)) = base.F64_convert_i32_u(p)
	ji = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = ji
	pS = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = pS
	pT = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = pT
	pU = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = pU
	pV = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = pV
	pW = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = pW
	pX = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = pX
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ji
	pY = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = pY
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, b+1040, b+1024, b+1008, b+992)
	a = m.M
	lk = m.ExcPending
	if lk != 0 {
		goto a
	}
	goto b
Y:
	if 0 < l6 {
		goto de
	}
	eO = -2251799813685248
df:
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = int64(uint64(eO)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3792)) = base.F64_convert_i32_u(base.I32_wrap_i64(eO))
Z:
	jh = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = jh
	*(*float64)(unsafe.Add(a, uint32(b)+3776)) = base.F64_convert_i32_u(q)
	pL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = pL
	pM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = pM
	pN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = pN
	pO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = pO
	pP = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = pP
	pQ = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = pQ
	pR = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = pR
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = jh
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, b+1152, b+1136, b+1120, b+1104)
	a = m.M
	lj = m.ExcPending
	if lj != 0 {
		goto a
	}
	goto b
j:
	if l6 < 2 {
		eM = -2251799813685248
		goto aa
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if 18444492273895866367 < uint64(a0) {
		goto dg
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = a0
ab:
	if l6 < 3 {
		eN = -2251799813685248
		goto ac
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(l7)+16))
	if 18444492273895866367 < uint64(a1) {
		goto dh
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = a1
ad:
	pB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = pB
	pC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = pC
	pD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = pD
	pE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = pE
	pF = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = pF
	pG = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = pG
	pH = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = pH
	pI = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = pI
	pJ = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = pJ
	pK = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = pK
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, l0, l3, b+1248, b+1232, b+1216, b+1200, b+1184)
	a = m.M
	li = m.ExcPending
	if li != 0 {
		goto a
	}
	goto b
ae:
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = int64(uint64(eL)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = base.F64_convert_i32_u(base.I32_wrap_i64(eL))
	goto j
k:
	pv = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = pv
	pw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = pw
	px = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = px
	py = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = py
	pz = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = pz
	pA = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = pA
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, l3, b+1296, b+1280, b+1264)
	a = m.M
	lh = m.ExcPending
	if lh != 0 {
		goto a
	}
	goto b
af:
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = int64(uint64(eK)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3712)) = base.F64_convert_i32_u(base.I32_wrap_i64(eK))
	goto k
l:
	if l6 < 2 {
		eG = -2251799813685248
		goto ag
	}
	aW = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if 18444492273895866367 < uint64(aW) {
		goto di
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = aW
ah:
	if l6 < 3 {
		eH = -2251799813685248
		goto ai
	}
	aX = *(*int64)(unsafe.Add(a, uint32(l7)+16))
	if 18444492273895866367 < uint64(aX) {
		goto dj
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = aX
aj:
	if l6 < 4 {
		eI = -2251799813685248
		goto ak
	}
	aY = *(*int64)(unsafe.Add(a, uint32(l7)+24))
	if 18444492273895866367 < uint64(aY) {
		goto dk
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = aY
al:
	if l6 < 5 {
		eJ = -2251799813685248
		goto am
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(l7)+32))
	if 18444492273895866367 < uint64(aZ) {
		goto dl
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = aZ
an:
	pf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = pf
	pg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = pg
	ph = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = ph
	pi = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = pi
	pj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = pj
	pk = *(*int64)(unsafe.Add(a, uint32(l4)))
	pl = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = pl
	pm = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = pm
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = pk
	pn = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = pn
	po = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = po
	pp = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = pp
	pq = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = pq
	pr = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = pr
	ps = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = ps
	pt = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = pt
	pu = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = pu
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32))(m, l0, b+1424, l3, b+1408, b+1392, b+1376, b+1360, b+1344, b+1328, b+1312)
	a = m.M
	lg = m.ExcPending
	if lg != 0 {
		goto a
	}
	goto b
ao:
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = int64(uint64(eF)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3696)) = base.F64_convert_i32_u(base.I32_wrap_i64(eF))
	goto l
m:
	o7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = o7
	o8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = o8
	o9 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = o9
	pa = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = pa
	pb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = pb
	pc = *(*int64)(unsafe.Add(a, uint32(l4)))
	pd = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = pd
	pe = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = pe
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = pc
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, l0, b+1488, l3, b+1472, b+1456, b+1440)
	a = m.M
	lf = m.ExcPending
	if lf != 0 {
		goto a
	}
	goto b
ap:
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = int64(uint64(eE)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3616)) = base.F64_convert_i32_u(base.I32_wrap_i64(eE))
	goto m
n:
	if l6 < 2 {
		eC = -2251799813685248
		goto aq
	}
	aU = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if 18444492273895866367 < uint64(aU) {
		goto dm
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = aU
ar:
	if l6 < 3 {
		eD = -2251799813685248
		goto as
	}
	aV = *(*int64)(unsafe.Add(a, uint32(l7)+16))
	if 18444492273895866367 < uint64(aV) {
		goto dn
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = aV
at:
	jg = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = jg
	*(*float64)(unsafe.Add(a, uint32(b)+3504)) = base.F64_convert_i32_u(s)
	oW = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = oW
	oX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = oX
	oY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = oY
	oZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = oZ
	o0 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = o0
	o1 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = o1
	o2 = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = o2
	o3 = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = o3
	o4 = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = o4
	o5 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = o5
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = jg
	o6 = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = o6
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32))(m, l0, l3, b+1648, b+1632, b+1616, b+1600, b+1584, b+1568)
	a = m.M
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	goto b
au:
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = int64(uint64(eB)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = base.F64_convert_i32_u(base.I32_wrap_i64(eB))
	goto n
o:
	if l6 < 2 {
		eA = -2251799813685248
		goto av
	}
	aT = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if 18444492273895866367 < uint64(aT) {
		goto do
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = aT
aw:
	oO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = oO
	oP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = oP
	oQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = oQ
	oR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = oR
	oS = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = oS
	oT = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = oT
	oU = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = oU
	oV = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = oV
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, l0, l3, b+1728, b+1712, b+1696, b+1680)
	a = m.M
	ld = m.ExcPending
	if ld != 0 {
		goto a
	}
	goto b
ax:
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = int64(uint64(ez)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = base.F64_convert_i32_u(base.I32_wrap_i64(ez))
	goto o
p:
	if l6 < 2 {
		ey = -2251799813685248
		goto ay
	}
	aS = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if 18444492273895866367 < uint64(aS) {
		goto dp
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = aS
az:
	jf = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = jf
	*(*float64)(unsafe.Add(a, uint32(b)+3408)) = base.F64_convert_i32_u(t)
	oF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = oF
	oG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = oG
	oH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = oH
	oI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = oI
	oJ = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = oJ
	oK = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = oK
	oL = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = oL
	oM = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = oM
	oN = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = oN
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = jf
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, l0, l3, b+1808, b+1792, b+1776, b+1760, b+1744)
	a = m.M
	lc = m.ExcPending
	if lc != 0 {
		goto a
	}
	goto b
aA:
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = int64(uint64(ex)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = base.F64_convert_i32_u(base.I32_wrap_i64(ex))
	goto p
q:
	if l6 < 2 {
		eu = -2251799813685248
		goto aB
	}
	aP = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if 18444492273895866367 < uint64(aP) {
		goto dq
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = aP
aC:
	if l6 < 3 {
		ev = -2251799813685248
		goto aD
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(l7)+16))
	if 18444492273895866367 < uint64(aQ) {
		goto dr
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = aQ
aE:
	if l6 < 4 {
		ew = -2251799813685248
		goto aF
	}
	aR = *(*int64)(unsafe.Add(a, uint32(l7)+24))
	if 18444492273895866367 < uint64(aR) {
		goto ds
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = aR
aG:
	ot = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = ot
	ou = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = ou
	ov = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = ov
	ow = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = ow
	ox = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = ox
	oy = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = oy
	oz = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = oz
	oA = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = oA
	oB = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = oB
	oC = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = oC
	oD = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = oD
	oE = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = oE
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, l0, b+1968, b+1952, b+1936, b+1920, b+1904, b+1888)
	a = m.M
	lb = m.ExcPending
	if lb != 0 {
		goto a
	}
	goto b
aH:
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = int64(uint64(et)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3392)) = base.F64_convert_i32_u(base.I32_wrap_i64(et))
	goto q
r:
	if l6 < 2 {
		es = -2251799813685248
		goto aI
	}
	aO = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if 18444492273895866367 < uint64(aO) {
		goto dt
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = aO
aJ:
	oj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = oj
	ok = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = ok
	ol = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = ol
	om = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = om
	on = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = on
	oo = *(*int64)(unsafe.Add(a, uint32(l4)))
	op = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = op
	oq = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = oq
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = oo
	or = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = or
	os = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = os
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, l0, b+2048, l3, b+2032, b+2016, b+2000, b+1984)
	a = m.M
	la = m.ExcPending
	if la != 0 {
		goto a
	}
	goto b
aK:
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = int64(uint64(er)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3328)) = base.F64_convert_i32_u(base.I32_wrap_i64(er))
	goto r
s:
	if l6 < 2 {
		eh = -2251799813685248
		goto aL
	}
	aE = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if 18444492273895866367 < uint64(aE) {
		goto du
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = aE
aM:
	if l6 < 3 {
		ei = -2251799813685248
		goto aN
	}
	aF = *(*int64)(unsafe.Add(a, uint32(l7)+16))
	if 18444492273895866367 < uint64(aF) {
		goto dv
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = aF
aO:
	if l6 < 4 {
		ej = -2251799813685248
		goto aP
	}
	aG = *(*int64)(unsafe.Add(a, uint32(l7)+24))
	if 18444492273895866367 < uint64(aG) {
		goto dw
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = aG
aQ:
	if l6 < 5 {
		ek = -2251799813685248
		goto aR
	}
	aH = *(*int64)(unsafe.Add(a, uint32(l7)+32))
	if 18444492273895866367 < uint64(aH) {
		goto dx
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = aH
aS:
	if l6 < 6 {
		el = -2251799813685248
		goto aT
	}
	aI = *(*int64)(unsafe.Add(a, uint32(l7)+40))
	if 18444492273895866367 < uint64(aI) {
		goto dy
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = aI
aU:
	if l6 < 7 {
		em = -2251799813685248
		goto aV
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(l7)+48))
	if 18444492273895866367 < uint64(aJ) {
		goto dz
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = aJ
aW:
	if l6 < 8 {
		en = -2251799813685248
		goto aX
	}
	aK = *(*int64)(unsafe.Add(a, uint32(l7)+56))
	if 18444492273895866367 < uint64(aK) {
		goto dA
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = aK
aY:
	if l6 < 9 {
		eo = -2251799813685248
		goto aZ
	}
	aL = *(*int64)(unsafe.Add(a, uint32(l7)+64))
	if 18444492273895866367 < uint64(aL) {
		goto dB
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = aL
a0:
	if l6 < 10 {
		ep = -2251799813685248
		goto a1
	}
	aM = *(*int64)(unsafe.Add(a, uint32(l7)+72))
	if 18444492273895866367 < uint64(aM) {
		goto dC
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = aM
a2:
	if l6 < 11 {
		eq = -2251799813685248
		goto a3
	}
	aN = *(*int64)(unsafe.Add(a, uint32(l7)+80))
	if 18444492273895866367 < uint64(aN) {
		goto dD
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = aN
a4:
	nT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = nT
	nU = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = nU
	nV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = nV
	nW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = nW
	nX = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = nX
	nY = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = nY
	nZ = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = nZ
	n0 = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = n0
	n1 = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = n1
	n2 = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = n2
	n3 = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = n3
	n4 = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = n4
	n5 = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = n5
	n6 = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = n6
	n7 = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = n7
	n8 = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = n8
	n9 = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = n9
	oa = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = oa
	ob = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = ob
	oc = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = oc
	od = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = od
	oe = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = oe
	of = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = of
	og = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = og
	oh = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = oh
	oi = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = oi
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32))(m, l0, l3, b+2256, b+2240, b+2224, b+2208, b+2192, b+2176, b+2160, b+2144, b+2128, b+2112, b+2096, b+2080, b+2064)
	a = m.M
	k9 = m.ExcPending
	if k9 != 0 {
		goto a
	}
	goto b
a5:
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = int64(uint64(eg)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = base.F64_convert_i32_u(base.I32_wrap_i64(eg))
	goto s
t:
	if l6 < 2 {
		eb = -2251799813685248
		goto a6
	}
	az = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if 18444492273895866367 < uint64(az) {
		goto dE
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = az
a7:
	if l6 < 3 {
		ec = -2251799813685248
		goto a8
	}
	aA = *(*int64)(unsafe.Add(a, uint32(l7)+16))
	if 18444492273895866367 < uint64(aA) {
		goto dF
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = aA
a9:
	if l6 < 4 {
		ed = -2251799813685248
		goto ba
	}
	aB = *(*int64)(unsafe.Add(a, uint32(l7)+24))
	if 18444492273895866367 < uint64(aB) {
		goto dG
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = aB
bb:
	if l6 < 5 {
		ee = -2251799813685248
		goto bc
	}
	aC = *(*int64)(unsafe.Add(a, uint32(l7)+32))
	if 18444492273895866367 < uint64(aC) {
		goto dH
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = aC
bd:
	if l6 < 6 {
		ef = -2251799813685248
		goto be
	}
	aD = *(*int64)(unsafe.Add(a, uint32(l7)+40))
	if 18444492273895866367 < uint64(aD) {
		goto dI
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = aD
bf:
	nB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = nB
	nC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = nC
	nD = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = nD
	nE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = nE
	nF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = nF
	nG = *(*int64)(unsafe.Add(a, uint32(l4)))
	nH = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = nH
	nI = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = nI
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = nG
	nJ = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = nJ
	nK = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = nK
	nL = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = nL
	nM = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = nM
	nN = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = nN
	nO = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = nO
	nP = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = nP
	nQ = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = nQ
	nR = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = nR
	nS = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = nS
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32))(m, l0, b+2400, l3, b+2384, b+2368, b+2352, b+2336, b+2320, b+2304, b+2288, b+2272)
	a = m.M
	k8 = m.ExcPending
	if k8 != 0 {
		goto a
	}
	goto b
bg:
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = int64(uint64(ea)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = base.F64_convert_i32_u(base.I32_wrap_i64(ea))
	goto t
u:
	if l6 < 2 {
		d7 = -2251799813685248
		goto bh
	}
	aw = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if 18444492273895866367 < uint64(aw) {
		goto dJ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = aw
bi:
	if l6 < 3 {
		d8 = -2251799813685248
		goto bj
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l7)+16))
	if 18444492273895866367 < uint64(ax) {
		goto dK
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = ax
bk:
	if l6 < 4 {
		d9 = -2251799813685248
		goto bl
	}
	ay = *(*int64)(unsafe.Add(a, uint32(l7)+24))
	if 18444492273895866367 < uint64(ay) {
		goto dL
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = ay
bm:
	nn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = nn
	no = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = no
	np = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = np
	nq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = nq
	nr = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = nr
	ns = *(*int64)(unsafe.Add(a, uint32(l4)))
	nt = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = nt
	nu = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = nu
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = ns
	nv = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = nv
	nw = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = nw
	nx = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = nx
	ny = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = ny
	nz = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = nz
	nA = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = nA
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32))(m, l0, b+2512, l3, b+2496, b+2480, b+2464, b+2448, b+2432, b+2416)
	a = m.M
	k7 = m.ExcPending
	if k7 != 0 {
		goto a
	}
	goto b
bn:
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = int64(uint64(d6)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = base.F64_convert_i32_u(base.I32_wrap_i64(d6))
	goto u
v:
	if l6 < 2 {
		d4 = -2251799813685248
		goto bo
	}
	au = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if 18444492273895866367 < uint64(au) {
		goto dM
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = au
bp:
	if l6 < 3 {
		d5 = -2251799813685248
		goto bq
	}
	av = *(*int64)(unsafe.Add(a, uint32(l7)+16))
	if 18444492273895866367 < uint64(av) {
		goto dN
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = av
br:
	nb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = nb
	nc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = nc
	nd = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = nd
	ne = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = ne
	nf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = nf
	ng = *(*int64)(unsafe.Add(a, uint32(l4)))
	nh = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = nh
	ni = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = ni
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = ng
	nj = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = nj
	nk = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = nk
	nl = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = nl
	nm = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = nm
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32))(m, l0, b+2608, l3, b+2592, b+2576, b+2560, b+2544, b+2528)
	a = m.M
	k6 = m.ExcPending
	if k6 != 0 {
		goto a
	}
	goto b
bs:
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = int64(uint64(d3)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = base.F64_convert_i32_u(base.I32_wrap_i64(d3))
	goto v
bt:
	if 0 < l6 {
		goto dO
	}
	d1 = -2251799813685248
dP:
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = int64(uint64(d1)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = base.F64_convert_i32_u(base.I32_wrap_i64(d1))
bu:
	if l6 < 2 {
		d2 = -2251799813685248
		goto bv
	}
	at = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if 18444492273895866367 < uint64(at) {
		goto dQ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = at
bw:
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = base.F64_convert_i32_u(u)
	je = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = je
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = m6
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = m7
	m8 = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = m8
	m9 = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = m9
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = je
	na = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = na
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, l3, b+2656, b+2640, b+2624)
	a = m.M
	k5 = m.ExcPending
	if k5 != 0 {
		goto a
	}
	goto b
cK:
	cH = 0
	if cH < l6 {
		goto dR
	}
	dU = 4
dS:
	if cH < dU {
		goto dT
	}
	cI = cH
dU:
	h3 = 4
	if h3 < cI {
		goto dV
	}
	cJ = h3
dW:
	if 16777217 <= cI {
		goto dX
	}
	cK = cJ << 3
	h4 = cK + 16
	if uint32(h4) < 8193 {
		goto dY
	}
	kX = Fn2003(m, h4, 72)
	a = m.M
	v = kX
bx:
	h7 = 0
	h8 = *(*int32)(unsafe.Add(a, _consts[5]))
	cM = h8 + v
	*(*int32)(unsafe.Add(a, uint32(cM)+12)) = h7
	*(*int32)(unsafe.Add(a, uint32(cM)+8)) = cJ
	h9 = v + 16
	*(*int32)(unsafe.Add(a, uint32(cM)+4)) = h9
	*(*int32)(unsafe.Add(a, uint32(cM))) = cH
	if cK == h7 {
		goto dZ
	}
	base.MemoryFill(m, h8+h9, int32(0), cK)
dZ:
	if l6 < 1 {
		goto d0
	}
	ia = l6
	dW = l7
d1:
	P = *(*int64)(unsafe.Add(a, uint32(dW)))
	if 18444492273895866367 < uint64(P) {
		goto d2
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = P
by:
	mN = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = mN
	mO = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = mO
	Fn2085(m, b+4496, v, b+2752)
	a = m.M
	ic = ia + -1
	if ic != 0 {
		ia = ic
		dW = dW + 8
		goto d1
	}
d0:
	i9 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = i9
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = base.F64_convert_i32_u(v)
	mP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = mP
	mQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = mQ
	mR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = mR
	mS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = mS
	mT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = mT
	mU = *(*int64)(unsafe.Add(a, uint32(l4)))
	mV = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = mV
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = i9
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = mU
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, b+2736, b+2720, b+2704, b+2688)
	a = m.M
	k2 = m.ExcPending
	if k2 != 0 {
		goto a
	}
	goto b
cJ:
	dQ = 0
	hS = l6 + -2
	if 2 < l6 {
		goto d3
	}
	dR = 4
d4:
	if dQ < dR {
		goto d5
	}
	cC = dQ
d6:
	hT = 4
	if hT < cC {
		goto d7
	}
	cD = hT
d8:
	if 16777217 <= cC {
		goto d9
	}
	cE = cD << 3
	hU = cE + 16
	if uint32(hU) < 8193 {
		goto ea
	}
	kS = Fn2003(m, hU, 72)
	a = m.M
	u = kS
bz:
	hX = 0
	hY = *(*int32)(unsafe.Add(a, _consts[5]))
	cG = hY + u
	*(*int32)(unsafe.Add(a, uint32(cG)+12)) = hX
	*(*int32)(unsafe.Add(a, uint32(cG)+8)) = cD
	hZ = u + 16
	*(*int32)(unsafe.Add(a, uint32(cG)+4)) = hZ
	*(*int32)(unsafe.Add(a, uint32(cG))) = dQ
	if cE == hX {
		goto eb
	}
	base.MemoryFill(m, hY+hZ, int32(0), cE)
eb:
	if l6 < 3 {
		goto bt
	}
	dT = l7 + 16
	h0 = hS
ec:
	O = *(*int64)(unsafe.Add(a, uint32(dT)))
	if 18444492273895866367 < uint64(O) {
		goto ed
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = O
bA:
	mL = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = mM
	Fn2085(m, b+4496, u, b+2672)
	a = m.M
	h2 = h0 + -1
	if h2 != 0 {
		dT = dT + 8
		h0 = h2
		goto ec
	}
	goto bt
cI:
	if 1 <= l6 {
		goto ee
	}
	d3 = -2251799813685248
	goto bs
cH:
	if 1 <= l6 {
		goto ef
	}
	d6 = -2251799813685248
	goto bn
cG:
	if 1 <= l6 {
		goto eg
	}
	ea = -2251799813685248
	goto bg
cF:
	if 1 <= l6 {
		goto eh
	}
	eg = -2251799813685248
	goto a5
cE:
	if 1 <= l6 {
		goto ei
	}
	er = -2251799813685248
	goto aK
cD:
	if 1 <= l6 {
		goto ej
	}
	et = -2251799813685248
	goto aH
cC:
	mF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = mF
	mG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = mG
	mH = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = mI
	mJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = mJ
	mK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = mK
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, b+1872, l3, b+1856, b+1840)
	a = m.M
	kR = m.ExcPending
	if kR != 0 {
		goto a
	}
	goto b
cB:
	hB = 4
	if hB < l6 {
		goto ek
	}
	dM = hB
el:
	if l6 < dM {
		goto em
	}
	cx = l6
en:
	hC = 4
	if hC < cx {
		goto eo
	}
	cy = hC
ep:
	if 16777217 <= cx {
		goto eq
	}
	cz = cy << 3
	hD = cz + 16
	if uint32(hD) < 8193 {
		goto er
	}
	kM = Fn2003(m, hD, 72)
	a = m.M
	t = kM
bB:
	hG = 0
	hH = *(*int32)(unsafe.Add(a, _consts[5]))
	cB = hH + t
	*(*int32)(unsafe.Add(a, uint32(cB)+12)) = hG
	*(*int32)(unsafe.Add(a, uint32(cB)+8)) = cy
	hI = t + 16
	*(*int32)(unsafe.Add(a, uint32(cB)+4)) = hI
	*(*int32)(unsafe.Add(a, uint32(cB))) = l6
	if cz == hG {
		goto es
	}
	base.MemoryFill(m, hH+hI, int32(0), cz)
es:
	if 1 <= l6 {
		goto et
	}
	ex = -2251799813685248
	goto aA
cA:
	if 1 <= l6 {
		goto eu
	}
	ez = -2251799813685248
	goto ax
cz:
	hp = 4
	if hp < l6 {
		goto ev
	}
	dI = hp
ew:
	if l6 < dI {
		goto ex
	}
	cs = l6
ey:
	hq = 4
	if hq < cs {
		goto ez
	}
	ct = hq
eA:
	if 16777217 <= cs {
		goto eB
	}
	cu = ct << 3
	hr = cu + 16
	if uint32(hr) < 8193 {
		goto eC
	}
	kH = Fn2003(m, hr, 72)
	a = m.M
	s = kH
bC:
	hu = 0
	hv = *(*int32)(unsafe.Add(a, _consts[5]))
	cw = hv + s
	*(*int32)(unsafe.Add(a, uint32(cw)+12)) = hu
	*(*int32)(unsafe.Add(a, uint32(cw)+8)) = ct
	hw = s + 16
	*(*int32)(unsafe.Add(a, uint32(cw)+4)) = hw
	*(*int32)(unsafe.Add(a, uint32(cw))) = l6
	if cu == hu {
		goto eD
	}
	base.MemoryFill(m, hv+hw, int32(0), cu)
eD:
	if 1 <= l6 {
		goto eE
	}
	eB = -2251799813685248
	goto au
cy:
	hf = 4
	if hf < l6 {
		goto eF
	}
	dE = hf
eG:
	if l6 < dE {
		goto eH
	}
	cn = l6
eI:
	hg = 4
	if hg < cn {
		goto eJ
	}
	co = hg
eK:
	if 16777217 <= cn {
		goto eL
	}
	cp = co << 3
	hh = cp + 16
	if uint32(hh) < 8193 {
		goto eM
	}
	kB = Fn2003(m, hh, 72)
	a = m.M
	r = kB
bD:
	hk = 0
	hl = *(*int32)(unsafe.Add(a, _consts[5]))
	cr = hl + r
	*(*int32)(unsafe.Add(a, uint32(cr)+12)) = hk
	*(*int32)(unsafe.Add(a, uint32(cr)+8)) = co
	hm = r + 16
	*(*int32)(unsafe.Add(a, uint32(cr)+4)) = hm
	*(*int32)(unsafe.Add(a, uint32(cr))) = l6
	if cp == hk {
		goto eN
	}
	base.MemoryFill(m, hl+hm, int32(0), cp)
eN:
	if l6 < 1 {
		goto eO
	}
	dG = 0
	dH = l7
eP:
	K = *(*int64)(unsafe.Add(a, uint32(dH)))
	if 18444492273895866367 < uint64(K) {
		goto eQ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = K
bE:
	mu = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = mu
	mv = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = mv
	Fn2077(m, r, dG, b+1552)
	a = m.M
	ho = dG + 1
	if l6 != ho {
		dG = ho
		dH = dH + 8
		goto eP
	}
eO:
	i8 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = i8
	*(*float64)(unsafe.Add(a, uint32(b)+3584)) = base.F64_convert_i32_u(r)
	mw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = mw
	mx = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = mx
	my = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = my
	mz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = mz
	mA = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = mA
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = i8
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, l3, b+1536, b+1520, b+1504)
	a = m.M
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
	goto b
cx:
	if 1 <= l6 {
		goto eR
	}
	eE = -2251799813685248
	goto ap
cw:
	if 1 <= l6 {
		goto eS
	}
	eF = -2251799813685248
	goto ao
cv:
	if 1 <= l6 {
		goto eT
	}
	eK = -2251799813685248
	goto af
cu:
	if 1 <= l6 {
		goto eU
	}
	eL = -2251799813685248
	goto ae
ct:
	dA = 0
	if 1 < l6 {
		goto eV
	}
	dB = 4
eW:
	if dA < dB {
		goto eX
	}
	ci = dA
eY:
	g1 = 4
	if g1 < ci {
		goto eZ
	}
	cj = g1
e0:
	if 16777217 <= ci {
		goto e1
	}
	ck = cj << 3
	g2 = ck + 16
	if uint32(g2) < 8193 {
		goto e2
	}
	kw = Fn2003(m, g2, 72)
	a = m.M
	q = kw
bF:
	g5 = 0
	g6 = *(*int32)(unsafe.Add(a, _consts[5]))
	cm = g6 + q
	*(*int32)(unsafe.Add(a, uint32(cm)+12)) = g5
	*(*int32)(unsafe.Add(a, uint32(cm)+8)) = cj
	g7 = q + 16
	*(*int32)(unsafe.Add(a, uint32(cm)+4)) = g7
	*(*int32)(unsafe.Add(a, uint32(cm))) = dA
	if ck == g5 {
		goto e3
	}
	base.MemoryFill(m, g6+g7, int32(0), ck)
e3:
	if l6 < 2 {
		goto Y
	}
	dD = l7 + 8
	g8 = l6 + -1
e4:
	J = *(*int64)(unsafe.Add(a, uint32(dD)))
	if 18444492273895866367 < uint64(J) {
		goto e5
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = J
bG:
	ms = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ms
	mt = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = mt
	Fn2085(m, b+4496, q, b+1168)
	a = m.M
	ha = g8 + -1
	if ha != 0 {
		dD = dD + 8
		g8 = ha
		goto e4
	}
	goto Y
cs:
	mo = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = mo
	mp = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = mp
	mq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = mq
	mr = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = mr
	m.T0[c].(func(*base.Module, int32, int32, int32, int32))(m, l0, l3, b+1088, b+1072)
	a = m.M
	kv = m.ExcPending
	if kv != 0 {
		goto a
	}
	goto b
cr:
	dw = 0
	cc = 4
	gQ = l6 + -3
	kp = base.B2i32(l6 < cc)
	if l6 < cc {
		goto e6
	}
	dx = gQ
e7:
	if dw < dx {
		goto e8
	}
	cd = dw
e9:
	gR = 4
	if gR < cd {
		goto fa
	}
	ce = gR
fb:
	if 16777217 <= cd {
		goto fc
	}
	cf = ce << 3
	gS = cf + 16
	if uint32(gS) < 8193 {
		goto fd
	}
	kq = Fn2003(m, gS, 72)
	a = m.M
	p = kq
bH:
	gV = 0
	gW = *(*int32)(unsafe.Add(a, _consts[5]))
	ch = gW + p
	*(*int32)(unsafe.Add(a, uint32(ch)+12)) = gV
	*(*int32)(unsafe.Add(a, uint32(ch)+8)) = ce
	gX = p + 16
	*(*int32)(unsafe.Add(a, uint32(ch)+4)) = gX
	*(*int32)(unsafe.Add(a, uint32(ch))) = dw
	if cf == gV {
		goto fe
	}
	base.MemoryFill(m, gW+gX, int32(0), cf)
fe:
	if l6 < cc {
		goto S
	}
	dz = l7 + 24
	gY = gQ
ff:
	I = *(*int64)(unsafe.Add(a, uint32(dz)))
	if 18444492273895866367 < uint64(I) {
		goto fg
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = I
bI:
	mm = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = mm
	mn = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = mn
	Fn2085(m, b+4496, p, b+1056)
	a = m.M
	g0 = gY + -1
	if g0 != 0 {
		dz = dz + 8
		gY = g0
		goto ff
	}
	goto S
cq:
	ds = 0
	if 1 < l6 {
		goto fh
	}
	dt = 4
fi:
	if ds < dt {
		goto fj
	}
	b7 = ds
fk:
	gG = 4
	if gG < b7 {
		goto fl
	}
	b8 = gG
fm:
	if 16777217 <= b7 {
		goto fn
	}
	b9 = b8 << 3
	gH = b9 + 16
	if uint32(gH) < 8193 {
		goto fo
	}
	kk = Fn2003(m, gH, 72)
	a = m.M
	o = kk
bJ:
	gK = 0
	gL = *(*int32)(unsafe.Add(a, _consts[5]))
	cb = gL + o
	*(*int32)(unsafe.Add(a, uint32(cb)+12)) = gK
	*(*int32)(unsafe.Add(a, uint32(cb)+8)) = b8
	gM = o + 16
	*(*int32)(unsafe.Add(a, uint32(cb)+4)) = gM
	*(*int32)(unsafe.Add(a, uint32(cb))) = ds
	if b9 == gK {
		goto fp
	}
	base.MemoryFill(m, gL+gM, int32(0), b9)
fp:
	if l6 < 2 {
		goto Q
	}
	dv = l7 + 8
	gN = l6 + -1
fq:
	H = *(*int64)(unsafe.Add(a, uint32(dv)))
	if 18444492273895866367 < uint64(H) {
		goto fr
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = H
bK:
	mk = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = mk
	ml = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ml
	Fn2085(m, b+4496, o, b+976)
	a = m.M
	gP = gN + -1
	if gP != 0 {
		dv = dv + 8
		gN = gP
		goto fq
	}
	goto Q
cp:
	b1 = 0
	if b1 < l6 {
		goto fs
	}
	dp = 4
ft:
	if b1 < dp {
		goto fu
	}
	b2 = b1
fv:
	gw = 4
	if gw < b2 {
		goto fw
	}
	b3 = gw
fx:
	if 16777217 <= b2 {
		goto fy
	}
	b4 = b3 << 3
	gx = b4 + 16
	if uint32(gx) < 8193 {
		goto fz
	}
	ke = Fn2003(m, gx, 72)
	a = m.M
	n = ke
bL:
	gA = 0
	gB = *(*int32)(unsafe.Add(a, _consts[5]))
	b6 = gB + n
	*(*int32)(unsafe.Add(a, uint32(b6)+12)) = gA
	*(*int32)(unsafe.Add(a, uint32(b6)+8)) = b3
	gC = n + 16
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = gC
	*(*int32)(unsafe.Add(a, uint32(b6))) = b1
	if b4 == gA {
		goto fA
	}
	base.MemoryFill(m, gB+gC, int32(0), b4)
fA:
	if l6 < 1 {
		goto fB
	}
	gD = l6
	dr = l7
fC:
	G = *(*int64)(unsafe.Add(a, uint32(dr)))
	if 18444492273895866367 < uint64(G) {
		goto fD
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = G
bM:
	mh = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = mh
	mi = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = mi
	Fn2085(m, b+4496, n, b+928)
	a = m.M
	gF = gD + -1
	if gF != 0 {
		gD = gF
		dr = dr + 8
		goto fC
	}
fB:
	*(*float64)(unsafe.Add(a, uint32(b)+3952)) = base.F64_convert_i32_u(n)
	i7 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = i7
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = i7
	mj = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = mj
	m.T0[c].(func(*base.Module, int32, int32))(m, l0, b+912)
	a = m.M
	kj = m.ExcPending
	if kj != 0 {
		goto a
	}
	goto b
co:
	dl = 0
	if 1 < l6 {
		goto fE
	}
	dm = 4
fF:
	if dl < dm {
		goto fG
	}
	bW = dl
fH:
	gl = 4
	if gl < bW {
		goto fI
	}
	bX = gl
fJ:
	if 16777217 <= bW {
		goto fK
	}
	bY = bX << 3
	gm = bY + 16
	if uint32(gm) < 8193 {
		goto fL
	}
	j9 = Fn2003(m, gm, 72)
	a = m.M
	l = j9
bN:
	gq = 0
	gr = *(*int32)(unsafe.Add(a, _consts[5]))
	b0 = gr + l
	*(*int32)(unsafe.Add(a, uint32(b0)+12)) = gq
	*(*int32)(unsafe.Add(a, uint32(b0)+8)) = bX
	gs = l + 16
	*(*int32)(unsafe.Add(a, uint32(b0)+4)) = gs
	*(*int32)(unsafe.Add(a, uint32(b0))) = dl
	if bY == gq {
		goto fM
	}
	base.MemoryFill(m, gr+gs, int32(0), bY)
fM:
	if l6 < 2 {
		goto O
	}
	gt = l6 + -1
	do = l7 + 8
fN:
	F = *(*int64)(unsafe.Add(a, uint32(do)))
	if 18444492273895866367 < uint64(F) {
		goto fO
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = F
bO:
	mf = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = mf
	mg = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = mg
	Fn2085(m, b+4496, l, b+896)
	a = m.M
	gv = gt + -1
	if gv != 0 {
		gt = gv
		do = do + 8
		goto fN
	}
	goto O
cn:
	ga = 4
	if ga < l6 {
		goto fP
	}
	dh = ga
fQ:
	if l6 < dh {
		goto fR
	}
	bR = l6
fS:
	gb = 4
	if gb < bR {
		goto fT
	}
	bS = gb
fU:
	if 16777217 <= bR {
		goto fV
	}
	bT = bS << 3
	gc = bT + 16
	if uint32(gc) < 8193 {
		goto fW
	}
	j4 = Fn2003(m, gc, 72)
	a = m.M
	k = j4
bP:
	gf = 0
	gg = *(*int32)(unsafe.Add(a, _consts[5]))
	bV = gg + k
	*(*int32)(unsafe.Add(a, uint32(bV)+12)) = gf
	*(*int32)(unsafe.Add(a, uint32(bV)+8)) = bS
	gh = k + 16
	*(*int32)(unsafe.Add(a, uint32(bV)+4)) = gh
	*(*int32)(unsafe.Add(a, uint32(bV))) = l6
	if bT == gf {
		goto fX
	}
	base.MemoryFill(m, gg+gh, int32(0), bT)
fX:
	if 1 <= l6 {
		goto fY
	}
	eU = -2251799813685248
	goto N
cm:
	dd = 0
	f0 = l6 + -2
	if 2 < l6 {
		goto fZ
	}
	de = 4
f0:
	if dd < de {
		goto f1
	}
	bM = dd
f2:
	f1 = 4
	if f1 < bM {
		goto f3
	}
	bN = f1
f4:
	if 16777217 <= bM {
		goto f5
	}
	bO = bN << 3
	f2 = bO + 16
	if uint32(f2) < 8193 {
		goto f6
	}
	jZ = Fn2003(m, f2, 72)
	a = m.M
	j = jZ
bQ:
	f5 = 0
	f6 = *(*int32)(unsafe.Add(a, _consts[5]))
	bQ = f6 + j
	*(*int32)(unsafe.Add(a, uint32(bQ)+12)) = f5
	*(*int32)(unsafe.Add(a, uint32(bQ)+8)) = bN
	f7 = j + 16
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = f7
	*(*int32)(unsafe.Add(a, uint32(bQ))) = dd
	if bO == f5 {
		goto f7
	}
	base.MemoryFill(m, f6+f7, int32(0), bO)
f7:
	if l6 < 3 {
		goto I
	}
	f8 = f0
	dg = l7 + 16
f8:
	D = *(*int64)(unsafe.Add(a, uint32(dg)))
	if 18444492273895866367 < uint64(D) {
		goto f9
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = D
bR:
	mb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = mb
	mc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = mc
	Fn2085(m, b+4496, j, b+768)
	a = m.M
	f9 = f8 + -1
	if f9 != 0 {
		f8 = f9
		dg = dg + 8
		goto f8
	}
	goto I
cl:
	fR = 4
	if fR < l6 {
		goto ga
	}
	c9 = fR
gb:
	if l6 < c9 {
		goto gc
	}
	bH = l6
gd:
	fS = 4
	if fS < bH {
		goto ge
	}
	bI = fS
gf:
	if 16777217 <= bH {
		goto gg
	}
	bJ = bI << 3
	fT = bJ + 16
	if uint32(fT) < 8193 {
		goto gh
	}
	jU = Fn2003(m, fT, 72)
	a = m.M
	i = jU
bS:
	fW = 0
	fX = *(*int32)(unsafe.Add(a, _consts[5]))
	bL = fX + i
	*(*int32)(unsafe.Add(a, uint32(bL)+12)) = fW
	*(*int32)(unsafe.Add(a, uint32(bL)+8)) = bI
	fY = i + 16
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = fY
	*(*int32)(unsafe.Add(a, uint32(bL))) = l6
	if bJ == fW {
		goto gi
	}
	base.MemoryFill(m, fX+fY, int32(0), bJ)
gi:
	if 1 <= l6 {
		goto gj
	}
	eX = -2251799813685248
	goto H
ck:
	bB = 0
	if bB < l6 {
		goto gk
	}
	c6 = 4
gl:
	if bB < c6 {
		goto gm
	}
	bC = bB
gn:
	fI = 4
	if fI < bC {
		goto gp
	}
	bD = fI
gq:
	if 16777217 <= bC {
		goto gr
	}
	bE = bD << 3
	fJ = bE + 16
	if uint32(fJ) < 8193 {
		goto gs
	}
	jO = Fn2003(m, fJ, 72)
	a = m.M
	h = jO
bT:
	fM = 0
	fN = *(*int32)(unsafe.Add(a, _consts[5]))
	bG = fN + h
	*(*int32)(unsafe.Add(a, uint32(bG)+12)) = fM
	*(*int32)(unsafe.Add(a, uint32(bG)+8)) = bD
	fO = h + 16
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = fO
	*(*int32)(unsafe.Add(a, uint32(bG))) = bB
	if bE == fM {
		goto gt
	}
	base.MemoryFill(m, fN+fO, int32(0), bE)
gt:
	if l6 < 1 {
		goto gu
	}
	fP = l6
	c8 = l7
gv:
	B = *(*int64)(unsafe.Add(a, uint32(c8)))
	if 18444492273895866367 < uint64(B) {
		goto gw
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = B
bU:
	lW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = lW
	lX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = lX
	Fn2085(m, b+4496, h, b+576)
	a = m.M
	fQ = fP + -1
	if fQ != 0 {
		fP = fQ
		c8 = c8 + 8
		goto gv
	}
gu:
	i6 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = i6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = base.F64_convert_i32_u(h)
	lY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = lY
	lZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = lZ
	l8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = l8
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = i6
	m.T0[c].(func(*base.Module, int32, int32, int32))(m, l0, b+560, b+544)
	a = m.M
	jT = m.ExcPending
	if jT != 0 {
		goto a
	}
	goto b
cj:
	fz = 4
	if fz < l6 {
		goto gx
	}
	c2 = fz
gy:
	if l6 < c2 {
		goto gz
	}
	bw = l6
gA:
	fA = 4
	if fA < bw {
		goto gB
	}
	bx = fA
gC:
	if 16777217 <= bw {
		goto gD
	}
	by = bx << 3
	fB = by + 16
	if uint32(fB) < 8193 {
		goto gE
	}
	jJ = Fn2003(m, fB, 72)
	a = m.M
	g = jJ
bV:
	fE = 0
	fF = *(*int32)(unsafe.Add(a, _consts[5]))
	bA = fF + g
	*(*int32)(unsafe.Add(a, uint32(bA)+12)) = fE
	*(*int32)(unsafe.Add(a, uint32(bA)+8)) = bx
	fG = g + 16
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = fG
	*(*int32)(unsafe.Add(a, uint32(bA))) = l6
	if by == fE {
		goto gF
	}
	base.MemoryFill(m, fF+fG, int32(0), by)
gF:
	if 1 <= l6 {
		goto gG
	}
	eZ = -2251799813685248
	goto E
ci:
	lQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = lQ
	lR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = lR
	lS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = lT
	m.T0[c].(func(*base.Module, int32, int32, int32))(m, l0, b+448, b+432)
	a = m.M
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	goto b
ch:
	if 1 <= l6 {
		goto gH
	}
	e0 = -2251799813685248
	goto D
cg:
	if 1 <= l6 {
		goto gI
	}
	e1 = -2251799813685248
	goto C
cf:
	bq = 0
	if bq < l6 {
		goto gJ
	}
	cZ = 4
gK:
	if bq < cZ {
		goto gL
	}
	br = bq
gM:
	fq = 4
	if fq < br {
		goto gN
	}
	bs = fq
gO:
	if 16777217 <= br {
		goto gP
	}
	bt = bs << 3
	fr = bt + 16
	if uint32(fr) < 8193 {
		goto gQ
	}
	jC = Fn2003(m, fr, 72)
	a = m.M
	f = jC
bW:
	fu = 0
	fv = *(*int32)(unsafe.Add(a, _consts[5]))
	bv = fv + f
	*(*int32)(unsafe.Add(a, uint32(bv)+12)) = fu
	*(*int32)(unsafe.Add(a, uint32(bv)+8)) = bs
	fw = f + 16
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = fw
	*(*int32)(unsafe.Add(a, uint32(bv))) = bq
	if bt == fu {
		goto gR
	}
	base.MemoryFill(m, fv+fw, int32(0), bt)
gR:
	if l6 < 1 {
		goto gS
	}
	fx = l6
	c1 = l7
gT:
	z = *(*int64)(unsafe.Add(a, uint32(c1)))
	if 18444492273895866367 < uint64(z) {
		goto gU
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = z
bX:
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = lK
	Fn2085(m, b+4496, f, b+304)
	a = m.M
	fy = fx + -1
	if fy != 0 {
		fx = fy
		c1 = c1 + 8
		goto gT
	}
gS:
	i5 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = i5
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = base.F64_convert_i32_u(f)
	lL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = lO
	lP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = lP
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = i5
	m.T0[c].(func(*base.Module, int32, int32, int32, int32))(m, l0, b+288, b+272, b+256)
	a = m.M
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
	goto b
ce:
	if 1 <= l6 {
		goto gV
	}
	e3 = -2251799813685248
	goto z
cd:
	bk = 0
	if bk < l6 {
		goto gW
	}
	cW = 4
gX:
	if bk < cW {
		goto gY
	}
	bl = bk
gZ:
	fh = 4
	if fh < bl {
		goto g0
	}
	bm = fh
g1:
	if 16777217 <= bl {
		goto g2
	}
	bn = bm << 3
	fi = bn + 16
	if uint32(fi) < 8193 {
		goto g3
	}
	jw = Fn2003(m, fi, 72)
	a = m.M
	e = jw
bY:
	fl = 0
	fm = *(*int32)(unsafe.Add(a, _consts[5]))
	bp = fm + e
	*(*int32)(unsafe.Add(a, uint32(bp)+12)) = fl
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = bm
	fn = e + 16
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = fn
	*(*int32)(unsafe.Add(a, uint32(bp))) = bk
	if bn == fl {
		goto g4
	}
	base.MemoryFill(m, fm+fn, int32(0), bn)
g4:
	if l6 < 1 {
		goto g5
	}
	fo = l6
	cY = l7
g6:
	y = *(*int64)(unsafe.Add(a, uint32(cY)))
	if 18444492273895866367 < uint64(y) {
		goto g7
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = y
bZ:
	lG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = lG
	lH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = lH
	Fn2085(m, b+4496, e, b+160)
	a = m.M
	fp = fo + -1
	if fp != 0 {
		fo = fp
		cY = cY + 8
		goto g6
	}
g5:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = base.F64_convert_i32_u(e)
	i4 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = i4
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i4
	lI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = lI
	m.T0[c].(func(*base.Module, int32, int32, int32))(m, l0, l3, b+144)
	a = m.M
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	goto b
cc:
	be = 0
	if be < l6 {
		goto g8
	}
	cT = 4
g9:
	if be < cT {
		goto ha
	}
	bf = be
hb:
	e8 = 4
	if e8 < bf {
		goto hc
	}
	bg = e8
hd:
	if 16777217 <= bf {
		goto he
	}
	bh = bg << 3
	e9 = bh + 16
	if uint32(e9) < 8193 {
		goto hf
	}
	jq = Fn2003(m, e9, 72)
	a = m.M
	d = jq
b0:
	fc = 0
	fd = *(*int32)(unsafe.Add(a, _consts[5]))
	bj = fd + d
	*(*int32)(unsafe.Add(a, uint32(bj)+12)) = fc
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = bg
	fe = d + 16
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = fe
	*(*int32)(unsafe.Add(a, uint32(bj))) = be
	if bh == fc {
		goto hg
	}
	base.MemoryFill(m, fd+fe, int32(0), bh)
hg:
	if l6 < 1 {
		goto hh
	}
	ff = l6
	cV = l7
hi:
	x = *(*int64)(unsafe.Add(a, uint32(cV)))
	if 18444492273895866367 < uint64(x) {
		goto hj
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = x
b1:
	lz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = lz
	lA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = lA
	Fn2085(m, b+4496, d, b+128)
	a = m.M
	fg = ff + -1
	if fg != 0 {
		ff = fg
		cV = cV + 8
		goto hi
	}
hh:
	i3 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = i3
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = base.F64_convert_i32_u(d)
	lB = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = lB
	lC = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = lC
	lD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = lF
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i3
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, l3, b+112, b+96, b+80)
	a = m.M
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	goto b
g8:
	cT = l6
	goto g9
ha:
	bf = cT
	goto hb
hc:
	bg = bf
	goto hd
he:
	Fn2070(m, base.I64_extend_i32_u(bg))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hf:
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bh+23)>>3))+uint32(_consts[152]))))
	fb = int32(*(*uint16)(unsafe.Add(a, uint32(fa<<1)+uint32(_consts[1]))))
	cU = fa * 12
	bi = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[2])))
	jr = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[3])))
	if !(uint32(jr) <= uint32(bi)) {
		*(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[2]))) = bi + fb
		js = *(*int32)(unsafe.Add(a, _consts[4]))
		jt = 72
		*(*uint8)(unsafe.Add(a, uint32(js+int32(uint32(bi)>>4)))) = uint8(jt)
		d = bi
		goto b0
	}
	ju = Fn2003(m, fb, 72)
	a = m.M
	d = ju
	goto b0
hj:
	if x&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(x)), float64(2.251799813685248e+15))
		goto b1
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = int64(uint64(x)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = base.F64_convert_i32_u(base.I32_wrap_i64(x))
	goto b1
a:
	return
gW:
	cW = l6
	goto gX
gY:
	bl = cW
	goto gZ
g0:
	bm = bl
	goto g1
g2:
	Fn2070(m, base.I64_extend_i32_u(bm))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g3:
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bn+23)>>3))+uint32(_consts[152]))))
	fk = int32(*(*uint16)(unsafe.Add(a, uint32(fj<<1)+uint32(_consts[1]))))
	cX = fj * 12
	bo = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[2])))
	jx = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[3])))
	if !(uint32(jx) <= uint32(bo)) {
		*(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[2]))) = bo + fk
		jy = *(*int32)(unsafe.Add(a, _consts[4]))
		jz = 72
		*(*uint8)(unsafe.Add(a, uint32(jy+int32(uint32(bo)>>4)))) = uint8(jz)
		e = bo
		goto bY
	}
	jA = Fn2003(m, fk, 72)
	a = m.M
	e = jA
	goto bY
g7:
	if y&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(y)), float64(2.251799813685248e+15))
		goto bZ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = int64(uint64(y)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = base.F64_convert_i32_u(base.I32_wrap_i64(y))
	goto bZ
gV:
	Z = *(*int64)(unsafe.Add(a, uint32(l7)))
	if !(18444492273895866367 < uint64(Z)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = Z
		goto c
	}
	if Z&4398046511104 == 0 {
		e3 = Z
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(Z)), float64(2.251799813685248e+15))
	goto c
gJ:
	cZ = l6
	goto gK
gL:
	br = cZ
	goto gM
gN:
	bs = br
	goto gO
gP:
	Fn2070(m, base.I64_extend_i32_u(bs))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gQ:
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bt+23)>>3))+uint32(_consts[152]))))
	ft = int32(*(*uint16)(unsafe.Add(a, uint32(fs<<1)+uint32(_consts[1]))))
	c0 = fs * 12
	bu = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[2])))
	jD = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[3])))
	if !(uint32(jD) <= uint32(bu)) {
		*(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[2]))) = bu + ft
		jE = *(*int32)(unsafe.Add(a, _consts[4]))
		jF = 72
		*(*uint8)(unsafe.Add(a, uint32(jE+int32(uint32(bu)>>4)))) = uint8(jF)
		f = bu
		goto bW
	}
	jG = Fn2003(m, ft, 72)
	a = m.M
	f = jG
	goto bW
gU:
	if z&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(z)), float64(2.251799813685248e+15))
		goto bX
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = int64(uint64(z)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = base.F64_convert_i32_u(base.I32_wrap_i64(z))
	goto bX
gI:
	aa = *(*int64)(unsafe.Add(a, uint32(l7)))
	if !(18444492273895866367 < uint64(aa)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = aa
		goto e
	}
	if aa&4398046511104 == 0 {
		e1 = aa
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aa)), float64(2.251799813685248e+15))
	goto e
gH:
	ab = *(*int64)(unsafe.Add(a, uint32(l7)))
	if !(18444492273895866367 < uint64(ab)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = ab
		goto f
	}
	if ab&4398046511104 == 0 {
		e0 = ab
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ab)), float64(2.251799813685248e+15))
	goto f
gx:
	c2 = l6
	goto gy
gz:
	bw = c2
	goto gA
gB:
	bx = bw
	goto gC
gD:
	Fn2070(m, base.I64_extend_i32_u(bx))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gE:
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(by+23)>>3))+uint32(_consts[152]))))
	fD = int32(*(*uint16)(unsafe.Add(a, uint32(fC<<1)+uint32(_consts[1]))))
	c3 = fC * 12
	bz = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[2])))
	jK = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[3])))
	if !(uint32(jK) <= uint32(bz)) {
		*(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[2]))) = bz + fD
		jL = *(*int32)(unsafe.Add(a, _consts[4]))
		jM = 72
		*(*uint8)(unsafe.Add(a, uint32(jL+int32(uint32(bz)>>4)))) = uint8(jM)
		g = bz
		goto bV
	}
	jN = Fn2003(m, fD, 72)
	a = m.M
	g = jN
	goto bV
gG:
	c4 = 0
	c5 = l7
hk:
	A = *(*int64)(unsafe.Add(a, uint32(c5)))
	if 18444492273895866367 < uint64(A) {
		goto hl
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = A
b2:
	lU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = lU
	lV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = lV
	Fn2077(m, g, c4, b+528)
	a = m.M
	fH = c4 + 1
	if l6 != fH {
		c4 = fH
		c5 = c5 + 8
		goto hk
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l7)))
	if 18444492273895866367 < uint64(ac) {
		goto hm
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = ac
	goto g
hl:
	if A&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(A)), float64(2.251799813685248e+15))
		goto b2
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = int64(uint64(A)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = base.F64_convert_i32_u(base.I32_wrap_i64(A))
	goto b2
hm:
	if ac&4398046511104 == 0 {
		eZ = ac
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ac)), float64(2.251799813685248e+15))
	goto g
gk:
	c6 = l6
	goto gl
gm:
	bC = c6
	goto gn
gp:
	bD = bC
	goto gq
gr:
	Fn2070(m, base.I64_extend_i32_u(bD))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gs:
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bE+23)>>3))+uint32(_consts[152]))))
	fL = int32(*(*uint16)(unsafe.Add(a, uint32(fK<<1)+uint32(_consts[1]))))
	c7 = fK * 12
	bF = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[2])))
	jP = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[3])))
	if !(uint32(jP) <= uint32(bF)) {
		*(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[2]))) = bF + fL
		jQ = *(*int32)(unsafe.Add(a, _consts[4]))
		jR = 72
		*(*uint8)(unsafe.Add(a, uint32(jQ+int32(uint32(bF)>>4)))) = uint8(jR)
		h = bF
		goto bT
	}
	jS = Fn2003(m, fL, 72)
	a = m.M
	h = jS
	goto bT
gw:
	if B&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(B)), float64(2.251799813685248e+15))
		goto bU
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = int64(uint64(B)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = base.F64_convert_i32_u(base.I32_wrap_i64(B))
	goto bU
ga:
	c9 = l6
	goto gb
gc:
	bH = c9
	goto gd
ge:
	bI = bH
	goto gf
gg:
	Fn2070(m, base.I64_extend_i32_u(bI))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gh:
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bJ+23)>>3))+uint32(_consts[152]))))
	fV = int32(*(*uint16)(unsafe.Add(a, uint32(fU<<1)+uint32(_consts[1]))))
	da = fU * 12
	bK = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[2])))
	jV = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[3])))
	if !(uint32(jV) <= uint32(bK)) {
		*(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[2]))) = bK + fV
		jW = *(*int32)(unsafe.Add(a, _consts[4]))
		jX = 72
		*(*uint8)(unsafe.Add(a, uint32(jW+int32(uint32(bK)>>4)))) = uint8(jX)
		i = bK
		goto bS
	}
	jY = Fn2003(m, fV, 72)
	a = m.M
	i = jY
	goto bS
gj:
	db = l7
	dc = 0
hn:
	C = *(*int64)(unsafe.Add(a, uint32(db)))
	if 18444492273895866367 < uint64(C) {
		goto ho
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = C
b3:
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = l9
	ma = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ma
	Fn2077(m, i, dc, b+656)
	a = m.M
	fZ = dc + 1
	if l6 != fZ {
		db = db + 8
		dc = fZ
		goto hn
	}
	ad = *(*int64)(unsafe.Add(a, uint32(l7)))
	if 18444492273895866367 < uint64(ad) {
		goto hp
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ad
	goto h
ho:
	if C&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(C)), float64(2.251799813685248e+15))
		goto b3
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = int64(uint64(C)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = base.F64_convert_i32_u(base.I32_wrap_i64(C))
	goto b3
hp:
	if ad&4398046511104 == 0 {
		eX = ad
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ad)), float64(2.251799813685248e+15))
	goto h
fZ:
	de = f0
	goto f0
f1:
	bM = de
	goto f2
f3:
	bN = bM
	goto f4
f5:
	Fn2070(m, base.I64_extend_i32_u(bN))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f6:
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bO+23)>>3))+uint32(_consts[152]))))
	f4 = int32(*(*uint16)(unsafe.Add(a, uint32(f3<<1)+uint32(_consts[1]))))
	df = f3 * 12
	bP = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[2])))
	j0 = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[3])))
	if !(uint32(j0) <= uint32(bP)) {
		*(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[2]))) = bP + f4
		j1 = *(*int32)(unsafe.Add(a, _consts[4]))
		j2 = 72
		*(*uint8)(unsafe.Add(a, uint32(j1+int32(uint32(bP)>>4)))) = uint8(j2)
		j = bP
		goto bQ
	}
	j3 = Fn2003(m, f4, 72)
	a = m.M
	j = j3
	goto bQ
f9:
	if D&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(D)), float64(2.251799813685248e+15))
		goto bR
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = int64(uint64(D)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = base.F64_convert_i32_u(base.I32_wrap_i64(D))
	goto bR
fP:
	dh = l6
	goto fQ
fR:
	bR = dh
	goto fS
fT:
	bS = bR
	goto fU
fV:
	Fn2070(m, base.I64_extend_i32_u(bS))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fW:
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bT+23)>>3))+uint32(_consts[152]))))
	ge = int32(*(*uint16)(unsafe.Add(a, uint32(gd<<1)+uint32(_consts[1]))))
	di = gd * 12
	bU = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[2])))
	j5 = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[3])))
	if !(uint32(j5) <= uint32(bU)) {
		*(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[2]))) = bU + ge
		j6 = *(*int32)(unsafe.Add(a, _consts[4]))
		j7 = 72
		*(*uint8)(unsafe.Add(a, uint32(j6+int32(uint32(bU)>>4)))) = uint8(j7)
		k = bU
		goto bP
	}
	j8 = Fn2003(m, ge, 72)
	a = m.M
	k = j8
	goto bP
fY:
	dj = l7
	dk = 0
hq:
	E = *(*int64)(unsafe.Add(a, uint32(dj)))
	if 18444492273895866367 < uint64(E) {
		goto hr
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = E
b4:
	md = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = md
	me = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = me
	Fn2077(m, k, dk, b+832)
	a = m.M
	gj = dk + 1
	if l6 != gj {
		dj = dj + 8
		dk = gj
		goto hq
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l7)))
	if 18444492273895866367 < uint64(ae) {
		goto hs
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = ae
	goto i
hr:
	if E&4398046511104 != 0 {
		gi = b + 4064
		*(*int64)(unsafe.Add(a, uint32(gi)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(gi))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(E)), float64(2.251799813685248e+15))
		goto b4
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = int64(uint64(E)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+4064)) = base.F64_convert_i32_u(base.I32_wrap_i64(E))
	goto b4
hs:
	if ae&4398046511104 == 0 {
		eU = ae
		goto N
	}
	gk = b + 4048
	*(*int64)(unsafe.Add(a, uint32(gk)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(gk))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ae)), float64(2.251799813685248e+15))
	goto i
fE:
	dm = l6 + -1
	goto fF
fG:
	bW = dm
	goto fH
fI:
	bX = bW
	goto fJ
fK:
	Fn2070(m, base.I64_extend_i32_u(bX))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fL:
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bY+23)>>3))+uint32(_consts[152]))))
	gp = int32(*(*uint16)(unsafe.Add(a, uint32(gn<<1)+uint32(_consts[1]))))
	dn = gn * 12
	bZ = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[2])))
	ka = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[3])))
	if !(uint32(ka) <= uint32(bZ)) {
		*(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[2]))) = bZ + gp
		kb = *(*int32)(unsafe.Add(a, _consts[4]))
		kc = 72
		*(*uint8)(unsafe.Add(a, uint32(kb+int32(uint32(bZ)>>4)))) = uint8(kc)
		l = bZ
		goto bN
	}
	kd = Fn2003(m, gp, 72)
	a = m.M
	l = kd
	goto bN
fO:
	if F&4398046511104 != 0 {
		gu = b + 4016
		*(*int64)(unsafe.Add(a, uint32(gu)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(gu))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(F)), float64(2.251799813685248e+15))
		goto bO
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = int64(uint64(F)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+4016)) = base.F64_convert_i32_u(base.I32_wrap_i64(F))
	goto bO
fs:
	dp = l6
	goto ft
fu:
	b2 = dp
	goto fv
fw:
	b3 = b2
	goto fx
fy:
	Fn2070(m, base.I64_extend_i32_u(b3))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fz:
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b4+23)>>3))+uint32(_consts[152]))))
	gz = int32(*(*uint16)(unsafe.Add(a, uint32(gy<<1)+uint32(_consts[1]))))
	dq = gy * 12
	b5 = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[2])))
	kf = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[3])))
	if !(uint32(kf) <= uint32(b5)) {
		*(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[2]))) = b5 + gz
		kg = *(*int32)(unsafe.Add(a, _consts[4]))
		kh = 72
		*(*uint8)(unsafe.Add(a, uint32(kg+int32(uint32(b5)>>4)))) = uint8(kh)
		n = b5
		goto bL
	}
	ki = Fn2003(m, gz, 72)
	a = m.M
	n = ki
	goto bL
fD:
	if G&4398046511104 != 0 {
		gE = b + 3968
		*(*int64)(unsafe.Add(a, uint32(gE)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(gE))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(G)), float64(2.251799813685248e+15))
		goto bM
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = int64(uint64(G)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3968)) = base.F64_convert_i32_u(base.I32_wrap_i64(G))
	goto bM
fh:
	dt = l6 + -1
	goto fi
fj:
	b7 = dt
	goto fk
fl:
	b8 = b7
	goto fm
fn:
	Fn2070(m, base.I64_extend_i32_u(b8))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fo:
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b9+23)>>3))+uint32(_consts[152]))))
	gJ = int32(*(*uint16)(unsafe.Add(a, uint32(gI<<1)+uint32(_consts[1]))))
	du = gI * 12
	ca = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[2])))
	kl = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[3])))
	if !(uint32(kl) <= uint32(ca)) {
		*(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[2]))) = ca + gJ
		km = *(*int32)(unsafe.Add(a, _consts[4]))
		kn = 72
		*(*uint8)(unsafe.Add(a, uint32(km+int32(uint32(ca)>>4)))) = uint8(kn)
		o = ca
		goto bJ
	}
	ko = Fn2003(m, gJ, 72)
	a = m.M
	o = ko
	goto bJ
fr:
	if H&4398046511104 != 0 {
		gO = b + 3936
		*(*int64)(unsafe.Add(a, uint32(gO)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(gO))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(H)), float64(2.251799813685248e+15))
		goto bK
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = int64(uint64(H)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3936)) = base.F64_convert_i32_u(base.I32_wrap_i64(H))
	goto bK
e6:
	dx = cc
	goto e7
e8:
	cd = dx
	goto e9
fa:
	ce = cd
	goto fb
fc:
	Fn2070(m, base.I64_extend_i32_u(ce))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fd:
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(cf+23)>>3))+uint32(_consts[152]))))
	gU = int32(*(*uint16)(unsafe.Add(a, uint32(gT<<1)+uint32(_consts[1]))))
	dy = gT * 12
	cg = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[2])))
	kr = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[3])))
	if !(uint32(kr) <= uint32(cg)) {
		*(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[2]))) = cg + gU
		ks = *(*int32)(unsafe.Add(a, _consts[4]))
		kt = 72
		*(*uint8)(unsafe.Add(a, uint32(ks+int32(uint32(cg)>>4)))) = uint8(kt)
		p = cg
		goto bH
	}
	ku = Fn2003(m, gU, 72)
	a = m.M
	p = ku
	goto bH
fg:
	if I&4398046511104 != 0 {
		gZ = b + 3888
		*(*int64)(unsafe.Add(a, uint32(gZ)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(gZ))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(I)), float64(2.251799813685248e+15))
		goto bI
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = int64(uint64(I)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3888)) = base.F64_convert_i32_u(base.I32_wrap_i64(I))
	goto bI
eV:
	dB = l6 + -1
	goto eW
eX:
	ci = dB
	goto eY
eZ:
	cj = ci
	goto e0
e1:
	Fn2070(m, base.I64_extend_i32_u(cj))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e2:
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ck+23)>>3))+uint32(_consts[152]))))
	g4 = int32(*(*uint16)(unsafe.Add(a, uint32(g3<<1)+uint32(_consts[1]))))
	dC = g3 * 12
	cl = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[2])))
	kx = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[3])))
	if !(uint32(kx) <= uint32(cl)) {
		*(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[2]))) = cl + g4
		ky = *(*int32)(unsafe.Add(a, _consts[4]))
		kz = 72
		*(*uint8)(unsafe.Add(a, uint32(ky+int32(uint32(cl)>>4)))) = uint8(kz)
		q = cl
		goto bF
	}
	kA = Fn2003(m, g4, 72)
	a = m.M
	q = kA
	goto bF
e5:
	if J&4398046511104 != 0 {
		g9 = b + 3808
		*(*int64)(unsafe.Add(a, uint32(g9)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(g9))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(J)), float64(2.251799813685248e+15))
		goto bG
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = int64(uint64(J)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3808)) = base.F64_convert_i32_u(base.I32_wrap_i64(J))
	goto bG
eU:
	af = *(*int64)(unsafe.Add(a, uint32(l7)))
	if !(18444492273895866367 < uint64(af)) {
		*(*int64)(unsafe.Add(a, uint32(b)+3768)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+3760)) = af
		goto j
	}
	if af&4398046511104 == 0 {
		eL = af
		goto ae
	}
	hb = b + 3760
	*(*int64)(unsafe.Add(a, uint32(hb)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(hb))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(af)), float64(2.251799813685248e+15))
	goto j
eT:
	ag = *(*int64)(unsafe.Add(a, uint32(l7)))
	if !(18444492273895866367 < uint64(ag)) {
		*(*int64)(unsafe.Add(a, uint32(b)+3720)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+3712)) = ag
		goto k
	}
	if ag&4398046511104 == 0 {
		eK = ag
		goto af
	}
	hc = b + 3712
	*(*int64)(unsafe.Add(a, uint32(hc)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(hc))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ag)), float64(2.251799813685248e+15))
	goto k
eS:
	ah = *(*int64)(unsafe.Add(a, uint32(l7)))
	if !(18444492273895866367 < uint64(ah)) {
		*(*int64)(unsafe.Add(a, uint32(b)+3704)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+3696)) = ah
		goto l
	}
	if ah&4398046511104 == 0 {
		eF = ah
		goto ao
	}
	hd = b + 3696
	*(*int64)(unsafe.Add(a, uint32(hd)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(hd))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ah)), float64(2.251799813685248e+15))
	goto l
eR:
	ai = *(*int64)(unsafe.Add(a, uint32(l7)))
	if !(18444492273895866367 < uint64(ai)) {
		*(*int64)(unsafe.Add(a, uint32(b)+3624)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+3616)) = ai
		goto m
	}
	if ai&4398046511104 == 0 {
		eE = ai
		goto ap
	}
	he = b + 3616
	*(*int64)(unsafe.Add(a, uint32(he)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(he))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ai)), float64(2.251799813685248e+15))
	goto m
eF:
	dE = l6
	goto eG
eH:
	cn = dE
	goto eI
eJ:
	co = cn
	goto eK
eL:
	Fn2070(m, base.I64_extend_i32_u(co))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eM:
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(cp+23)>>3))+uint32(_consts[152]))))
	hj = int32(*(*uint16)(unsafe.Add(a, uint32(hi<<1)+uint32(_consts[1]))))
	dF = hi * 12
	cq = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[2])))
	kC = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[3])))
	if !(uint32(kC) <= uint32(cq)) {
		*(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[2]))) = cq + hj
		kD = *(*int32)(unsafe.Add(a, _consts[4]))
		kE = 72
		*(*uint8)(unsafe.Add(a, uint32(kD+int32(uint32(cq)>>4)))) = uint8(kE)
		r = cq
		goto bD
	}
	kF = Fn2003(m, hj, 72)
	a = m.M
	r = kF
	goto bD
eQ:
	if K&4398046511104 != 0 {
		hn = b + 3600
		*(*int64)(unsafe.Add(a, uint32(hn)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(hn))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(K)), float64(2.251799813685248e+15))
		goto bE
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = int64(uint64(K)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = base.F64_convert_i32_u(base.I32_wrap_i64(K))
	goto bE
ev:
	dI = l6
	goto ew
ex:
	cs = dI
	goto ey
ez:
	ct = cs
	goto eA
eB:
	Fn2070(m, base.I64_extend_i32_u(ct))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eC:
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(cu+23)>>3))+uint32(_consts[152]))))
	ht = int32(*(*uint16)(unsafe.Add(a, uint32(hs<<1)+uint32(_consts[1]))))
	dJ = hs * 12
	cv = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[2])))
	kI = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[3])))
	if !(uint32(kI) <= uint32(cv)) {
		*(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[2]))) = cv + ht
		kJ = *(*int32)(unsafe.Add(a, _consts[4]))
		kK = 72
		*(*uint8)(unsafe.Add(a, uint32(kJ+int32(uint32(cv)>>4)))) = uint8(kK)
		s = cv
		goto bC
	}
	kL = Fn2003(m, ht, 72)
	a = m.M
	s = kL
	goto bC
eE:
	dK = 0
	dL = l7
ht:
	L = *(*int64)(unsafe.Add(a, uint32(dL)))
	if 18444492273895866367 < uint64(L) {
		goto hu
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = L
b5:
	mB = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = mB
	mC = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = mC
	Fn2077(m, s, dK, b+1664)
	a = m.M
	hy = dK + 1
	if l6 != hy {
		dK = hy
		dL = dL + 8
		goto ht
	}
	aj = *(*int64)(unsafe.Add(a, uint32(l7)))
	if 18444492273895866367 < uint64(aj) {
		goto hv
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = aj
	goto n
hu:
	if L&4398046511104 != 0 {
		hx = b + 3568
		*(*int64)(unsafe.Add(a, uint32(hx)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(hx))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(L)), float64(2.251799813685248e+15))
		goto b5
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = int64(uint64(L)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3568)) = base.F64_convert_i32_u(base.I32_wrap_i64(L))
	goto b5
hv:
	if aj&4398046511104 == 0 {
		eB = aj
		goto au
	}
	hz = b + 3552
	*(*int64)(unsafe.Add(a, uint32(hz)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(hz))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aj)), float64(2.251799813685248e+15))
	goto n
eu:
	ak = *(*int64)(unsafe.Add(a, uint32(l7)))
	if !(18444492273895866367 < uint64(ak)) {
		*(*int64)(unsafe.Add(a, uint32(b)+3496)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+3488)) = ak
		goto o
	}
	if ak&4398046511104 == 0 {
		ez = ak
		goto ax
	}
	hA = b + 3488
	*(*int64)(unsafe.Add(a, uint32(hA)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(hA))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ak)), float64(2.251799813685248e+15))
	goto o
ek:
	dM = l6
	goto el
em:
	cx = dM
	goto en
eo:
	cy = cx
	goto ep
eq:
	Fn2070(m, base.I64_extend_i32_u(cy))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
er:
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(cz+23)>>3))+uint32(_consts[152]))))
	hF = int32(*(*uint16)(unsafe.Add(a, uint32(hE<<1)+uint32(_consts[1]))))
	dN = hE * 12
	cA = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[2])))
	kN = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[3])))
	if !(uint32(kN) <= uint32(cA)) {
		*(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[2]))) = cA + hF
		kO = *(*int32)(unsafe.Add(a, _consts[4]))
		kP = 72
		*(*uint8)(unsafe.Add(a, uint32(kO+int32(uint32(cA)>>4)))) = uint8(kP)
		t = cA
		goto bB
	}
	kQ = Fn2003(m, hF, 72)
	a = m.M
	t = kQ
	goto bB
et:
	dO = 0
	dP = l7
hw:
	N = *(*int64)(unsafe.Add(a, uint32(dP)))
	if 18444492273895866367 < uint64(N) {
		goto hx
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = N
b6:
	mD = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = mD
	mE = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = mE
	Fn2077(m, t, dO, b+1824)
	a = m.M
	hK = dO + 1
	if l6 != hK {
		dO = hK
		dP = dP + 8
		goto hw
	}
	al = *(*int64)(unsafe.Add(a, uint32(l7)))
	if 18444492273895866367 < uint64(al) {
		goto hy
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = al
	goto p
hx:
	if N&4398046511104 != 0 {
		hJ = b + 3456
		*(*int64)(unsafe.Add(a, uint32(hJ)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(hJ))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(N)), float64(2.251799813685248e+15))
		goto b6
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = int64(uint64(N)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = base.F64_convert_i32_u(base.I32_wrap_i64(N))
	goto b6
hy:
	if al&4398046511104 == 0 {
		ex = al
		goto aA
	}
	hL = b + 3440
	*(*int64)(unsafe.Add(a, uint32(hL)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(hL))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(al)), float64(2.251799813685248e+15))
	goto p
ej:
	am = *(*int64)(unsafe.Add(a, uint32(l7)))
	if !(18444492273895866367 < uint64(am)) {
		*(*int64)(unsafe.Add(a, uint32(b)+3400)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+3392)) = am
		goto q
	}
	if am&4398046511104 == 0 {
		et = am
		goto aH
	}
	hM = b + 3392
	*(*int64)(unsafe.Add(a, uint32(hM)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(hM))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(am)), float64(2.251799813685248e+15))
	goto q
ei:
	an = *(*int64)(unsafe.Add(a, uint32(l7)))
	if !(18444492273895866367 < uint64(an)) {
		*(*int64)(unsafe.Add(a, uint32(b)+3336)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+3328)) = an
		goto r
	}
	if an&4398046511104 == 0 {
		er = an
		goto aK
	}
	hN = b + 3328
	*(*int64)(unsafe.Add(a, uint32(hN)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(hN))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(an)), float64(2.251799813685248e+15))
	goto r
eh:
	ao = *(*int64)(unsafe.Add(a, uint32(l7)))
	if !(18444492273895866367 < uint64(ao)) {
		*(*int64)(unsafe.Add(a, uint32(b)+3304)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+3296)) = ao
		goto s
	}
	if ao&4398046511104 == 0 {
		eg = ao
		goto a5
	}
	hO = b + 3296
	*(*int64)(unsafe.Add(a, uint32(hO)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(hO))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ao)), float64(2.251799813685248e+15))
	goto s
eg:
	ap = *(*int64)(unsafe.Add(a, uint32(l7)))
	if !(18444492273895866367 < uint64(ap)) {
		*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+3120)) = ap
		goto t
	}
	if ap&4398046511104 == 0 {
		ea = ap
		goto bg
	}
	hP = b + 3120
	*(*int64)(unsafe.Add(a, uint32(hP)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(hP))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ap)), float64(2.251799813685248e+15))
	goto t
ef:
	aq = *(*int64)(unsafe.Add(a, uint32(l7)))
	if !(18444492273895866367 < uint64(aq)) {
		*(*int64)(unsafe.Add(a, uint32(b)+3032)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+3024)) = aq
		goto u
	}
	if aq&4398046511104 == 0 {
		d6 = aq
		goto bn
	}
	hQ = b + 3024
	*(*int64)(unsafe.Add(a, uint32(hQ)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(hQ))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aq)), float64(2.251799813685248e+15))
	goto u
ee:
	ar = *(*int64)(unsafe.Add(a, uint32(l7)))
	if !(18444492273895866367 < uint64(ar)) {
		*(*int64)(unsafe.Add(a, uint32(b)+2968)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+2960)) = ar
		goto v
	}
	if ar&4398046511104 == 0 {
		d3 = ar
		goto bs
	}
	hR = b + 2960
	*(*int64)(unsafe.Add(a, uint32(hR)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(hR))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ar)), float64(2.251799813685248e+15))
	goto v
d3:
	dR = hS
	goto d4
d5:
	cC = dR
	goto d6
d7:
	cD = cC
	goto d8
d9:
	Fn2070(m, base.I64_extend_i32_u(cD))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ea:
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(cE+23)>>3))+uint32(_consts[152]))))
	hW = int32(*(*uint16)(unsafe.Add(a, uint32(hV<<1)+uint32(_consts[1]))))
	dS = hV * 12
	cF = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[2])))
	kT = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[3])))
	if !(uint32(kT) <= uint32(cF)) {
		*(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[2]))) = cF + hW
		kU = *(*int32)(unsafe.Add(a, _consts[4]))
		kV = 72
		*(*uint8)(unsafe.Add(a, uint32(kU+int32(uint32(cF)>>4)))) = uint8(kV)
		u = cF
		goto bz
	}
	kW = Fn2003(m, hW, 72)
	a = m.M
	u = kW
	goto bz
ed:
	if O&4398046511104 != 0 {
		h1 = b + 2912
		*(*int64)(unsafe.Add(a, uint32(h1)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(h1))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(O)), float64(2.251799813685248e+15))
		goto bA
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = int64(uint64(O)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = base.F64_convert_i32_u(base.I32_wrap_i64(O))
	goto bA
dR:
	dU = l6
	goto dS
dT:
	cI = dU
	goto dU
dV:
	cJ = cI
	goto dW
dX:
	Fn2070(m, base.I64_extend_i32_u(cJ))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dY:
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(cK+23)>>3))+uint32(_consts[152]))))
	h6 = int32(*(*uint16)(unsafe.Add(a, uint32(h5<<1)+uint32(_consts[1]))))
	dV = h5 * 12
	cL = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[2])))
	kY = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[3])))
	if !(uint32(kY) <= uint32(cL)) {
		*(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[2]))) = cL + h6
		kZ = *(*int32)(unsafe.Add(a, _consts[4]))
		k0 = 72
		*(*uint8)(unsafe.Add(a, uint32(kZ+int32(uint32(cL)>>4)))) = uint8(k0)
		v = cL
		goto bx
	}
	k1 = Fn2003(m, h6, 72)
	a = m.M
	v = k1
	goto bx
d2:
	if P&4398046511104 != 0 {
		ib = b + 2848
		*(*int64)(unsafe.Add(a, uint32(ib)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ib))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(P)), float64(2.251799813685248e+15))
		goto by
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = int64(uint64(P)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = base.F64_convert_i32_u(base.I32_wrap_i64(P))
	goto by
hz:
	X = b + 2784
	S = *(*int64)(unsafe.Add(a, uint32(l7)+16))
	if 18444492273895866367 < uint64(S) {
		goto hA
	}
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(X))) = S
b7:
	if l6 == 3 {
		goto cO
	}
	Y = b + 2768
	T = *(*int64)(unsafe.Add(a, uint32(l7)+24))
	if 18444492273895866367 < uint64(T) {
		goto hB
	}
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(Y))) = T
b8:
	goto cP
hC:
	W = b + 2800
	R = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if 18444492273895866367 < uint64(R) {
		goto hD
	}
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(W))) = R
b9:
	if 2 < uint32(l6) {
		goto hz
	}
	goto cN
cL:
	V = b + 2816
	Q = *(*int64)(unsafe.Add(a, uint32(l7)))
	if 18444492273895866367 < uint64(Q) {
		goto hE
	}
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(V))) = Q
ca:
	if l6 != 1 {
		goto hC
	}
	goto cM
hE:
	if Q&4398046511104 != 0 {
		Fn1982(m, V, Q)
		a = m.M
		goto ca
	}
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = int64(uint64(Q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(V))) = base.F64_convert_i32_u(base.I32_wrap_i64(Q))
	goto ca
hD:
	if R&4398046511104 != 0 {
		Fn1982(m, W, R)
		a = m.M
		goto b9
	}
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = int64(uint64(R)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(W))) = base.F64_convert_i32_u(base.I32_wrap_i64(R))
	goto b9
hA:
	if S&4398046511104 != 0 {
		Fn1982(m, X, S)
		a = m.M
		goto b7
	}
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = int64(uint64(S)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(X))) = base.F64_convert_i32_u(base.I32_wrap_i64(S))
	goto b7
hB:
	if T&4398046511104 != 0 {
		Fn1982(m, Y, T)
		a = m.M
		goto b8
	}
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = int64(uint64(T)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(Y))) = base.F64_convert_i32_u(base.I32_wrap_i64(T))
	goto b8
dO:
	as = *(*int64)(unsafe.Add(a, uint32(l7)))
	if !(18444492273895866367 < uint64(as)) {
		*(*int64)(unsafe.Add(a, uint32(b)+2904)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+2896)) = as
		goto bu
	}
	if as&4398046511104 == 0 {
		d1 = as
		goto dP
	}
	id = b + 2896
	*(*int64)(unsafe.Add(a, uint32(id)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(id))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(as)), float64(2.251799813685248e+15))
	goto bu
bv:
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = int64(uint64(d2)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = base.F64_convert_i32_u(base.I32_wrap_i64(d2))
	goto bw
dQ:
	if at&4398046511104 == 0 {
		d2 = at
		goto bv
	}
	ie = b + 2880
	*(*int64)(unsafe.Add(a, uint32(ie)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ie))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(at)), float64(2.251799813685248e+15))
	goto bw
bo:
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = int64(uint64(d4)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = base.F64_convert_i32_u(base.I32_wrap_i64(d4))
	goto bp
dM:
	if au&4398046511104 == 0 {
		d4 = au
		goto bo
	}
	ig = b + 2944
	*(*int64)(unsafe.Add(a, uint32(ig)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ig))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(au)), float64(2.251799813685248e+15))
	goto bp
bq:
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = int64(uint64(d5)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = base.F64_convert_i32_u(base.I32_wrap_i64(d5))
	goto br
dN:
	if av&4398046511104 == 0 {
		d5 = av
		goto bq
	}
	ih = b + 2928
	*(*int64)(unsafe.Add(a, uint32(ih)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ih))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(av)), float64(2.251799813685248e+15))
	goto br
bh:
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = int64(uint64(d7)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = base.F64_convert_i32_u(base.I32_wrap_i64(d7))
	goto bi
dJ:
	if aw&4398046511104 == 0 {
		d7 = aw
		goto bh
	}
	ii = b + 3008
	*(*int64)(unsafe.Add(a, uint32(ii)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ii))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aw)), float64(2.251799813685248e+15))
	goto bi
bj:
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = int64(uint64(d8)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = base.F64_convert_i32_u(base.I32_wrap_i64(d8))
	goto bk
dK:
	if ax&4398046511104 == 0 {
		d8 = ax
		goto bj
	}
	ij = b + 2992
	*(*int64)(unsafe.Add(a, uint32(ij)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ij))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ax)), float64(2.251799813685248e+15))
	goto bk
bl:
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = int64(uint64(d9)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = base.F64_convert_i32_u(base.I32_wrap_i64(d9))
	goto bm
dL:
	if ay&4398046511104 == 0 {
		d9 = ay
		goto bl
	}
	ik = b + 2976
	*(*int64)(unsafe.Add(a, uint32(ik)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ik))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ay)), float64(2.251799813685248e+15))
	goto bm
a6:
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = int64(uint64(eb)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = base.F64_convert_i32_u(base.I32_wrap_i64(eb))
	goto a7
dE:
	if az&4398046511104 == 0 {
		eb = az
		goto a6
	}
	il = b + 3104
	*(*int64)(unsafe.Add(a, uint32(il)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(il))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(az)), float64(2.251799813685248e+15))
	goto a7
a8:
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = int64(uint64(ec)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = base.F64_convert_i32_u(base.I32_wrap_i64(ec))
	goto a9
dF:
	if aA&4398046511104 == 0 {
		ec = aA
		goto a8
	}
	im = b + 3088
	*(*int64)(unsafe.Add(a, uint32(im)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(im))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aA)), float64(2.251799813685248e+15))
	goto a9
ba:
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = int64(uint64(ed)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = base.F64_convert_i32_u(base.I32_wrap_i64(ed))
	goto bb
dG:
	if aB&4398046511104 == 0 {
		ed = aB
		goto ba
	}
	in = b + 3072
	*(*int64)(unsafe.Add(a, uint32(in)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(in))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aB)), float64(2.251799813685248e+15))
	goto bb
bc:
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = int64(uint64(ee)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = base.F64_convert_i32_u(base.I32_wrap_i64(ee))
	goto bd
dH:
	if aC&4398046511104 == 0 {
		ee = aC
		goto bc
	}
	io = b + 3056
	*(*int64)(unsafe.Add(a, uint32(io)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(io))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aC)), float64(2.251799813685248e+15))
	goto bd
be:
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = int64(uint64(ef)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = base.F64_convert_i32_u(base.I32_wrap_i64(ef))
	goto bf
dI:
	if aD&4398046511104 == 0 {
		ef = aD
		goto be
	}
	ip = b + 3040
	*(*int64)(unsafe.Add(a, uint32(ip)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ip))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aD)), float64(2.251799813685248e+15))
	goto bf
aL:
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = int64(uint64(eh)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3280)) = base.F64_convert_i32_u(base.I32_wrap_i64(eh))
	goto aM
du:
	if aE&4398046511104 == 0 {
		eh = aE
		goto aL
	}
	iq = b + 3280
	*(*int64)(unsafe.Add(a, uint32(iq)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(iq))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aE)), float64(2.251799813685248e+15))
	goto aM
aN:
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = int64(uint64(ei)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3264)) = base.F64_convert_i32_u(base.I32_wrap_i64(ei))
	goto aO
dv:
	if aF&4398046511104 == 0 {
		ei = aF
		goto aN
	}
	ir = b + 3264
	*(*int64)(unsafe.Add(a, uint32(ir)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ir))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aF)), float64(2.251799813685248e+15))
	goto aO
aP:
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = int64(uint64(ej)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = base.F64_convert_i32_u(base.I32_wrap_i64(ej))
	goto aQ
dw:
	if aG&4398046511104 == 0 {
		ej = aG
		goto aP
	}
	is = b + 3248
	*(*int64)(unsafe.Add(a, uint32(is)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(is))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aG)), float64(2.251799813685248e+15))
	goto aQ
aR:
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = int64(uint64(ek)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = base.F64_convert_i32_u(base.I32_wrap_i64(ek))
	goto aS
dx:
	if aH&4398046511104 == 0 {
		ek = aH
		goto aR
	}
	it = b + 3232
	*(*int64)(unsafe.Add(a, uint32(it)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(it))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aH)), float64(2.251799813685248e+15))
	goto aS
aT:
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = int64(uint64(el)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3216)) = base.F64_convert_i32_u(base.I32_wrap_i64(el))
	goto aU
dy:
	if aI&4398046511104 == 0 {
		el = aI
		goto aT
	}
	iu = b + 3216
	*(*int64)(unsafe.Add(a, uint32(iu)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(iu))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aI)), float64(2.251799813685248e+15))
	goto aU
aV:
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = int64(uint64(em)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = base.F64_convert_i32_u(base.I32_wrap_i64(em))
	goto aW
dz:
	if aJ&4398046511104 == 0 {
		em = aJ
		goto aV
	}
	iv = b + 3200
	*(*int64)(unsafe.Add(a, uint32(iv)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(iv))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aJ)), float64(2.251799813685248e+15))
	goto aW
aX:
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = int64(uint64(en)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = base.F64_convert_i32_u(base.I32_wrap_i64(en))
	goto aY
dA:
	if aK&4398046511104 == 0 {
		en = aK
		goto aX
	}
	iw = b + 3184
	*(*int64)(unsafe.Add(a, uint32(iw)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(iw))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aK)), float64(2.251799813685248e+15))
	goto aY
aZ:
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = int64(uint64(eo)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = base.F64_convert_i32_u(base.I32_wrap_i64(eo))
	goto a0
dB:
	if aL&4398046511104 == 0 {
		eo = aL
		goto aZ
	}
	ix = b + 3168
	*(*int64)(unsafe.Add(a, uint32(ix)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ix))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aL)), float64(2.251799813685248e+15))
	goto a0
a1:
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = int64(uint64(ep)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3152)) = base.F64_convert_i32_u(base.I32_wrap_i64(ep))
	goto a2
dC:
	if aM&4398046511104 == 0 {
		ep = aM
		goto a1
	}
	iy = b + 3152
	*(*int64)(unsafe.Add(a, uint32(iy)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(iy))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aM)), float64(2.251799813685248e+15))
	goto a2
a3:
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = int64(uint64(eq)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = base.F64_convert_i32_u(base.I32_wrap_i64(eq))
	goto a4
dD:
	if aN&4398046511104 == 0 {
		eq = aN
		goto a3
	}
	iz = b + 3136
	*(*int64)(unsafe.Add(a, uint32(iz)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(iz))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aN)), float64(2.251799813685248e+15))
	goto a4
aI:
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = int64(uint64(es)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3312)) = base.F64_convert_i32_u(base.I32_wrap_i64(es))
	goto aJ
dt:
	if aO&4398046511104 == 0 {
		es = aO
		goto aI
	}
	iA = b + 3312
	*(*int64)(unsafe.Add(a, uint32(iA)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(iA))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aO)), float64(2.251799813685248e+15))
	goto aJ
aB:
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = int64(uint64(eu)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = base.F64_convert_i32_u(base.I32_wrap_i64(eu))
	goto aC
dq:
	if aP&4398046511104 == 0 {
		eu = aP
		goto aB
	}
	iB = b + 3376
	*(*int64)(unsafe.Add(a, uint32(iB)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(iB))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aP)), float64(2.251799813685248e+15))
	goto aC
aD:
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = int64(uint64(ev)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = base.F64_convert_i32_u(base.I32_wrap_i64(ev))
	goto aE
dr:
	if aQ&4398046511104 == 0 {
		ev = aQ
		goto aD
	}
	iC = b + 3360
	*(*int64)(unsafe.Add(a, uint32(iC)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(iC))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aQ)), float64(2.251799813685248e+15))
	goto aE
aF:
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = int64(uint64(ew)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3344)) = base.F64_convert_i32_u(base.I32_wrap_i64(ew))
	goto aG
ds:
	if aR&4398046511104 == 0 {
		ew = aR
		goto aF
	}
	iD = b + 3344
	*(*int64)(unsafe.Add(a, uint32(iD)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(iD))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aR)), float64(2.251799813685248e+15))
	goto aG
ay:
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = int64(uint64(ey)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3424)) = base.F64_convert_i32_u(base.I32_wrap_i64(ey))
	goto az
dp:
	if aS&4398046511104 == 0 {
		ey = aS
		goto ay
	}
	iE = b + 3424
	*(*int64)(unsafe.Add(a, uint32(iE)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(iE))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aS)), float64(2.251799813685248e+15))
	goto az
av:
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = int64(uint64(eA)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = base.F64_convert_i32_u(base.I32_wrap_i64(eA))
	goto aw
do:
	if aT&4398046511104 == 0 {
		eA = aT
		goto av
	}
	iF = b + 3472
	*(*int64)(unsafe.Add(a, uint32(iF)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(iF))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aT)), float64(2.251799813685248e+15))
	goto aw
aq:
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = int64(uint64(eC)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = base.F64_convert_i32_u(base.I32_wrap_i64(eC))
	goto ar
dm:
	if aU&4398046511104 == 0 {
		eC = aU
		goto aq
	}
	iG = b + 3536
	*(*int64)(unsafe.Add(a, uint32(iG)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(iG))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aU)), float64(2.251799813685248e+15))
	goto ar
as:
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = int64(uint64(eD)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = base.F64_convert_i32_u(base.I32_wrap_i64(eD))
	goto at
dn:
	if aV&4398046511104 == 0 {
		eD = aV
		goto as
	}
	iH = b + 3520
	*(*int64)(unsafe.Add(a, uint32(iH)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(iH))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aV)), float64(2.251799813685248e+15))
	goto at
ag:
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = int64(uint64(eG)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3680)) = base.F64_convert_i32_u(base.I32_wrap_i64(eG))
	goto ah
di:
	if aW&4398046511104 == 0 {
		eG = aW
		goto ag
	}
	iI = b + 3680
	*(*int64)(unsafe.Add(a, uint32(iI)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(iI))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aW)), float64(2.251799813685248e+15))
	goto ah
ai:
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = int64(uint64(eH)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3664)) = base.F64_convert_i32_u(base.I32_wrap_i64(eH))
	goto aj
dj:
	if aX&4398046511104 == 0 {
		eH = aX
		goto ai
	}
	iJ = b + 3664
	*(*int64)(unsafe.Add(a, uint32(iJ)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(iJ))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aX)), float64(2.251799813685248e+15))
	goto aj
ak:
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = int64(uint64(eI)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = base.F64_convert_i32_u(base.I32_wrap_i64(eI))
	goto al
dk:
	if aY&4398046511104 == 0 {
		eI = aY
		goto ak
	}
	iK = b + 3648
	*(*int64)(unsafe.Add(a, uint32(iK)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(iK))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aY)), float64(2.251799813685248e+15))
	goto al
am:
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = int64(uint64(eJ)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3632)) = base.F64_convert_i32_u(base.I32_wrap_i64(eJ))
	goto an
dl:
	if aZ&4398046511104 == 0 {
		eJ = aZ
		goto am
	}
	iL = b + 3632
	*(*int64)(unsafe.Add(a, uint32(iL)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(iL))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aZ)), float64(2.251799813685248e+15))
	goto an
aa:
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = int64(uint64(eM)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3744)) = base.F64_convert_i32_u(base.I32_wrap_i64(eM))
	goto ab
dg:
	if a0&4398046511104 == 0 {
		eM = a0
		goto aa
	}
	iM = b + 3744
	*(*int64)(unsafe.Add(a, uint32(iM)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(iM))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(a0)), float64(2.251799813685248e+15))
	goto ab
ac:
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = int64(uint64(eN)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3728)) = base.F64_convert_i32_u(base.I32_wrap_i64(eN))
	goto ad
dh:
	if a1&4398046511104 == 0 {
		eN = a1
		goto ac
	}
	iN = b + 3728
	*(*int64)(unsafe.Add(a, uint32(iN)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(iN))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(a1)), float64(2.251799813685248e+15))
	goto ad
de:
	a2 = *(*int64)(unsafe.Add(a, uint32(l7)))
	if !(18444492273895866367 < uint64(a2)) {
		*(*int64)(unsafe.Add(a, uint32(b)+3800)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+3792)) = a2
		goto Z
	}
	if a2&4398046511104 == 0 {
		eO = a2
		goto df
	}
	iO = b + 3792
	*(*int64)(unsafe.Add(a, uint32(iO)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(iO))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(a2)), float64(2.251799813685248e+15))
	goto Z
da:
	a3 = *(*int64)(unsafe.Add(a, uint32(l7)))
	if !(18444492273895866367 < uint64(a3)) {
		*(*int64)(unsafe.Add(a, uint32(b)+3880)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+3872)) = a3
		goto T
	}
	if a3&4398046511104 == 0 {
		eP = a3
		goto db
	}
	iP = b + 3872
	*(*int64)(unsafe.Add(a, uint32(iP)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(iP))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(a3)), float64(2.251799813685248e+15))
	goto T
U:
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = int64(uint64(eQ)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = base.F64_convert_i32_u(base.I32_wrap_i64(eQ))
	goto V
dc:
	if a4&4398046511104 == 0 {
		eQ = a4
		goto U
	}
	iQ = b + 3856
	*(*int64)(unsafe.Add(a, uint32(iQ)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(iQ))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(a4)), float64(2.251799813685248e+15))
	goto V
W:
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = int64(uint64(eR)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3840)) = base.F64_convert_i32_u(base.I32_wrap_i64(eR))
	goto X
dd:
	if a5&4398046511104 == 0 {
		eR = a5
		goto W
	}
	iR = b + 3840
	*(*int64)(unsafe.Add(a, uint32(iR)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(iR))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(a5)), float64(2.251799813685248e+15))
	goto X
c8:
	a6 = *(*int64)(unsafe.Add(a, uint32(l7)))
	if !(18444492273895866367 < uint64(a6)) {
		*(*int64)(unsafe.Add(a, uint32(b)+3928)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+3920)) = a6
		goto R
	}
	if a6&4398046511104 == 0 {
		eS = a6
		goto c9
	}
	iS = b + 3920
	*(*int64)(unsafe.Add(a, uint32(iS)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(iS))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(a6)), float64(2.251799813685248e+15))
	goto R
c6:
	a7 = *(*int64)(unsafe.Add(a, uint32(l7)))
	if !(18444492273895866367 < uint64(a7)) {
		*(*int64)(unsafe.Add(a, uint32(b)+4008)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+4000)) = a7
		goto P
	}
	if a7&4398046511104 == 0 {
		eT = a7
		goto c7
	}
	iT = b + 4000
	*(*int64)(unsafe.Add(a, uint32(iT)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(iT))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(a7)), float64(2.251799813685248e+15))
	goto P
cU:
	dX = l6
	goto cV
cW:
	cN = dX
	goto cX
cY:
	cO = cN
	goto cZ
c0:
	Fn2070(m, base.I64_extend_i32_u(cO))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c1:
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(cP+23)>>3))+uint32(_consts[152]))))
	iY = int32(*(*uint16)(unsafe.Add(a, uint32(iX<<1)+uint32(_consts[1]))))
	dY = iX * 12
	cQ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[2])))
	lp = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[3])))
	if !(uint32(lp) <= uint32(cQ)) {
		*(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[2]))) = cQ + iY
		lq = *(*int32)(unsafe.Add(a, _consts[4]))
		lr = 72
		*(*uint8)(unsafe.Add(a, uint32(lq+int32(uint32(cQ)>>4)))) = uint8(lr)
		w = cQ
		goto J
	}
	ls = Fn2003(m, iY, 72)
	a = m.M
	w = ls
	goto J
c3:
	dZ = l7
	d0 = 0
hF:
	U = *(*int64)(unsafe.Add(a, uint32(dZ)))
	if 18444492273895866367 < uint64(U) {
		goto hG
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = U
cb:
	qc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = qc
	qd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = qd
	Fn2077(m, w, d0, b+752)
	a = m.M
	i2 = d0 + 1
	if l6 != i2 {
		dZ = dZ + 8
		d0 = i2
		goto hF
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(l7)))
	if 18444492273895866367 < uint64(a8) {
		goto hH
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = a8
	goto K
hG:
	if U&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(U)), float64(2.251799813685248e+15))
		goto cb
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = int64(uint64(U)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = base.F64_convert_i32_u(base.I32_wrap_i64(U))
	goto cb
hH:
	if a8&4398046511104 == 0 {
		eV = a8
		goto c4
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(a8)), float64(2.251799813685248e+15))
	goto K
L:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = int64(uint64(eW)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = base.F64_convert_i32_u(base.I32_wrap_i64(eW))
	goto M
c5:
	if a9&4398046511104 == 0 {
		eW = a9
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(a9)), float64(2.251799813685248e+15))
	goto M
F:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = int64(uint64(eY)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = base.F64_convert_i32_u(base.I32_wrap_i64(eY))
	goto G
cT:
	if ba&4398046511104 == 0 {
		eY = ba
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ba)), float64(2.251799813685248e+15))
	goto G
A:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = int64(uint64(e2)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = base.F64_convert_i32_u(base.I32_wrap_i64(e2))
	goto B
cS:
	if bb&4398046511104 == 0 {
		e2 = bb
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bb)), float64(2.251799813685248e+15))
	goto B
w:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = int64(uint64(e4)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = base.F64_convert_i32_u(base.I32_wrap_i64(e4))
	goto x
cQ:
	if bc&4398046511104 == 0 {
		e4 = bc
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bc)), float64(2.251799813685248e+15))
	goto x
y:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = int64(uint64(e5)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = base.F64_convert_i32_u(base.I32_wrap_i64(e5))
	goto d
cR:
	if bd&4398046511104 == 0 {
		e5 = bd
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bd)), float64(2.251799813685248e+15))
	goto d
	goto d
}
