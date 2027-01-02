package p57

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p56"
	"unsafe"
)

func Fn15(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2451(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var fv, b, fw, fx, i, g, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH int32
	var fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX int32
	var fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, a7, j int32
	var k, gc, l, J, gd, a8, a9, ba, ge, gf, bb, d, n, gg, o, K int32
	var gh, bc, bd, be, gi, gj, gk, gl, gm, bf, gn, gp, gq, bg, p, gr int32
	var q, L, gs, bh, bi, bj, gt, gu, bk, e, r, gv, s, N, gw, bl int32
	var bm, bn, gx, gy, gz, gA, gB, bo, gC, gD, gE, bp, t, gF, u, O int32
	var gG, bq, br, bs, gH, gI, gJ, gK, gL, gM, gN, bt, gO, gP, gQ, gR int32
	var gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, bu, g3, g4, g5, g6 int32
	var g7, g8, g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, bv, hk, hl int32
	var hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx, hy, bw, hz, hA int32
	var hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN, hO, hP, bx int32
	var hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0, h1, h2, h3, h4, by int32
	var h5, h6, h7, h8, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, ik, bz int32
	var il, im, in, io, ip, iq, ir, is, it, iu, iv, iw, ix, iy, iz, iA int32
	var iB, iC, iD, iE, iF, iG, iH, iI, iJ, iK, iL, iM, iN, iO, iP, iQ int32
	var iR, iS, iT, iU, iV, iW, iX, iY, iZ, v, w, i0, i1, i2, i3, i4 int32
	var i5, i6, i7, i8, i9, ja, bA, jb, jc, jd, je, jf, jg, jh, ji, jj int32
	var jk, bB, jl, jm, jn, jo, jp, jq, jr, js, jt, ju, jv, jw, jx, jy int32
	var x, y, bC, jz, z, jA, bD, jB, jC, jD, jE, jF, jG, jH, jI, bE int32
	var jJ, jK, jL, jM, jN, jO, jP, jQ, jR, jS, bF, jT, jU, jV, jW, jX int32
	var jY, jZ, j0, j1, j2, bG, j3, j4, j5, j6, j7, j8, bH, f, A, j9 int32
	var B, P, ka, bI, bJ, bK, kb, kc, kd, ke, kf, bL, kg, kh, ki, bM int32
	var C, kj, D, Q, kk, bN, bO, bP, kl, km, kn int32
	var c, R, ko, bQ, bR, kp, kq, bS, bT, kr, ks, bU, bV, kt, ku, bW int64
	var bX, kv, kw, bY, bZ, kx, ky, b0, b1, kz, kA, b2, b3, kB, kC, b4 int64
	var b5, kD, kE, b6, b7, kF, kG, b8, b9, kH, kI, ca, cb, kJ, kK, cc int64
	var cd, kL, kM, ce, cf, kN, kO, cg, ch, kP, kQ, ci, cj, kR, kS, ck int64
	var cl, kT, kU, cm, cn, kV, kW, co, cp, kX, kY, cq, cr, kZ, k0, cs int64
	var ct, k1, k2, cu, cv, k3, k4, cw, cx, k5, k6, cy, cz, k7, k8, cA int64
	var cB, k9, la, cC, cD, lb, lc, cE, cF, ld, le, cG, cH, lf, lg, cI int64
	var cJ, lh, li, cK, cL, lj, lk, cM, cN, ll, lm, cO, cP, ln, lo, cQ int64
	var cR, lp, lq, cS, cT, lr, ls, cU, lt, lu, cV, cW, lv, lw, cX, cY int64
	var lx, ly, cZ, lz, lA, lB, lC, lD, lE, lF, lG, lH, lI, c0, c1, lJ int64
	var lK, lL, lM, lN, lO, S, T, lP, lQ, lR, lS, lT, lU, c2, c3, lV int64
	var lW, lX, lY, lZ, l4, l5, l6, l7, l8, l9, ma, mb, mc, md, me, U int64
	var V, c4, c5, mf, mg, mh, mi, mj, mk, W, X, ml, mm, mn, mo, mp int64
	var mq, c6, c7, mr, ms, mt, mu, mv, mw, mx, my, mz, mA, mB, mC, mD int64
	var mE, mF, mG, Y, Z, c8, c9, mH, mI, mJ, mK, da, db, mL, mM, mN int64
	var mO, mP, mQ, dc, dd, mR, mS, mT, mU, mV, mW, mX, mY, mZ, m0, m1 int64
	var m2, m3, m4, aa, ab, de, df, m5, m6, m7, m8, m9, na, dg, dh, di int64
	var dj, nb, nc, dk, nd, ne, nf, ng, nh, ni, nj, nk, nl, dl, nm, nn int64
	var dm, no, np, nq, nr, ns, dn, nt, nu, do, nv, nw, nx, ny, ac, ad int64
	var E, dp, dq, nz, nA, nB, nC, nD, nE, dr, nF, ds, nG, nH, dt, nI int64
	var du, nJ, nK, dv, nL, nM, nN, nO, nP, nQ, nR, nS, nT, nU, ae, af int64
	var dw, dx, nV, nW, nX, nY, dy, dz, nZ, n0, ag, dA, n1, n2, dB, dC int64
	var n3, n4, n5, n6, n7, n8, n9, oa, ob, oc, od, oe, of, og, ah, ai int64
	var dD, dE, oh, oi, oj, ok, ol, om, aj, ak, dF, dG, on, oo, dH, op int64
	var oq, or, os, ot, ou, ov, ow, ox, dI, oy, oz, dJ, oA, oB, oC, oD int64
	var oE, dK, oF, oG, dL, oH, oI, oJ, oK, al, am, F, dM, dN, oL, oM int64
	var oN, oO, oP, oQ, dO, oR, dP, oS, oT, dQ, oU, dR, oV, oW, dS, oX int64
	var oY, oZ, o0, o1, o2, o3, o4, o5, o6, an, ao, dT, dU, o7, o8, o9 int64
	var pa, dV, dW, pb, pc, ap, dX, pd, pe, dY, dZ, pf, pg, ph, pi, pj int64
	var pk, pl, pm, pn, po, pp, pq, pr, ps, aq, ar, d0, d1, pt, pu, pv int64
	var pw, px, py, as, at, d2, d3, pz, pA, d4, pB, pC, pD, pE, pF, pG int64
	var pH, pI, pJ, d5, pK, pL, d6, pM, pN, pO, pP, pQ, d7, pR, pS, d8 int64
	var pT, pU, pV, pW, au, av, d9, G, ea, pX, pY, pZ, p0, p1, p2, p3 int64
	var p4, p5, p6, p7, p8, eb, ec, p9, ed, qa, qb, ee, qc, qd, qe, qf int64
	var qg, ef, qh, qi, eg, eh, qj, qk, ei, ql, qm, qn, qo, aw, ax, ej int64
	var ek, qp, qq, el, qr, qs, em, en, qt, qu, eo, qv, qw, qx, qy, ay int64
	var az, ep, eq, qz, qA, er, qB, qC, es, et, qD, qE, eu, qF, qG, qH int64
	var qI, aA, aB, ev, ew, qJ, qK, qL, qM, qN, qO, aC, aD, ex, ey, qP int64
	var qQ, qR, qS, qT, qU, aE, aF, qV, qW, qX, qY, qZ, q0, q1, q2, q3 int64
	var q4, q5, q6, q7, q8, aG, aH, q9, ra, rb, rc, rd, re, rf, rg, aI int64
	var aJ, rh, ri, rj, rk, rl, rm, rn, ro, rp, rq, rr, rs, rt, ru, aK int64
	var aL, rv, rw, rx, ry, rz, rA, rB, rC, rD, rE, rF, rG, rH, rI, rJ int64
	var rK, rL, rM, rN, rO, aM, aN, rP, rQ, rR, rS, rT, rU, rV, rW, aO int64
	var aP, ez, H, eA, rX, rY, rZ, r0, r1, r2, r3, r4, r5, r6, r7, r8 int64
	var r9, sa, eB, I, sb, sc, sd, eC, se, sf, sg, sh, si, sj, eD, eE int64
	var sk, sl, sm, sn, so, sp, sq, sr, ss, st, su, sv, sw, sx, eF, eG int64
	var eH, sy, sz, sA, sB, sC, sD, sE, sF, sG, sH, sI, sJ, sK, sL, sM int64
	var sN, sO, sP, sQ, sR, sS, sT, sU, eI, eJ, eK, sV, sW, sX, sY, sZ int64
	var s0, s1, s2, s3, s4, s5, s6, s7, s8, s9, ta, tb, tc, td, te, tf int64
	var tg, th, eL, eM, eN, ti, tj, tk, tl, tm, tn, to, tp, tq, tr, ts int64
	var tt, tu, eO, tv, tw, eP, tx, ty, tz, tA, tB, tC, tD, tE, tF, tG int64
	var tH, tI, tJ, tK, tL, tM, tN, eQ, eR, eS, eT, aQ, eU, tO, tP, eV int64
	var eW, tQ, tR, tS, tT, tU, tV, tW, tX, tY, tZ, t0, t1, t2, t3, aR int64
	var aS, eX, eY, t4, t5, t6, t7, eZ, e0, e1, e2, aT, e3, t8, t9, e4 int64
	var e5, ua, ub, uc, ud, ue, uf, ug, uh, ui, uj, uk, ul, um, un, aU int64
	var aV, e6, e7, uo, up, uq, ur, e8, e9, fa, fb, aW, fc, us, ut, fd int64
	var fe, uu, uv, uw, ux, uy, uz, uA, uB, uC, uD, uE, uF, uG, uH, aX int64
	var aY, ff, fg, uI, uJ, uK, uL, uM, uN, aZ, a0, uO, uP, uQ, uR, uS int64
	var uT, fh, fi, uU, uV, uW, uX, uY, uZ, u0, u1, u2, u3, u4, u5, u6 int64
	var u7, u8, u9, a1, a2, fj, fk, va, vb, fl int64
	var h, vc, vd, ve, vf, vg, vh, vi, vj, vk, vl, vm, vn, vo, vp, vq float64
	var vr, fm, fn, vs, a3, vt, vu, vv, vw, fo, fp, vx, a4, vy, vz, vA float64
	var vB, fq, fr, vC, a5, vD, vE, a6, vF, fs, vG, ft, fu, vH, vI, vJ float64
	var vK, vL, vM, vN, vO, vP, vQ, vR, vS, vT, vU, vV, vW, vX float64
	_, _ = fy, fz
	fv = m.G0
	b = fv - 10400
	m.G0 = b
	if 33030144 <= uint32(b+8352) {
		goto m
	}
	fw = *(*int32)(unsafe.Add(a, _consts[54]))
	if uint32(fw-(b+8352)) < 131073 {
		goto m
	}
	Fn8678(m, b+8352)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
m:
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
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = c
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = R
	ko = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = ko
	h = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	if R != 1 {
		goto Q
	}
	if base.F64_eq(h, float64(46)) != 0 {
		goto n
	}
	if base.F64_eq(h, float64(40)) != 0 {
		goto o
	}
	if base.F64_eq(h, float64(41)) != 0 {
		goto p
	}
	if base.F64_ne(h, float64(59)) != 0 {
		goto k
	}
R:
	bH = 0
	f = *(*int32)(unsafe.Add(a, _consts[55]))
	vS = *(*float64)(unsafe.Add(a, uint32(l2)))
	uK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if uK == 7 {
		goto S
	}
	A = bH
T:
	if A == 0 {
		B = bH
		goto U
	}
	j9 = int32(*(*uint16)(unsafe.Add(a, uint32(f+A)+6)))
	B = j9
U:
	if B == 0 {
		goto q
	}
	P = *(*int32)(unsafe.Add(a, uint32(f+B<<2&28)+uint32(_consts[56])))
	if int32(uint32(P)>>16) != B {
		goto q
	}
	ka = *(*int32)(unsafe.Add(a, uint32(f+A)+12))
	bI = f + ka
	bJ = P & 65535
	bK = bJ << 3
	uL = int64(*(*uint8)(unsafe.Add(a, uint32(bI+bJ+bK&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = uL
	vT = *(*float64)(unsafe.Add(a, uint32(bI+bK+P&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = vT
V:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aZ
	Fn10157(m, b+8272, b+592, 125312, 3040080)
	a = m.M
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
	uO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = uO
	uP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = uP
	Fn9067(m, b+8288, b+576)
	a = m.M
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	uQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uQ
	uR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = uR
	uS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = uS
	uT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uT
	ke = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	if ke != 4 {
		goto W
	}
	fh = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = fh
	fi = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = fi
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fi
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = fh
	Fn9085(m, b+8224, b+560)
	a = m.M
	kf = m.ExcPending
	if kf != 0 {
		goto a
	}
	uU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	bL = base.B2i32(uU == 1)
X:
	uV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	if uV != 1 {
		goto r
	}
	if bL == 0 {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = 1
	vU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	vV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = base.F64_add(vU, vV)
Y:
	kh = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	if kh == 0 {
		goto Z
	}
	u0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = u0
	u1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = u1
	u2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = u2
	u3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = u3
	Fn9166(m, b+8192, b+512, 125312, b+496, 3040152, 1)
	a = m.M
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
	u4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = u4
	u5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = u5
	bM = 0
	vW = *(*float64)(unsafe.Add(a, uint32(l2)))
	u6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if u6 == 7 {
		goto aa
	}
	C = bM
ab:
	if C == 0 {
		D = bM
		goto ac
	}
	kj = int32(*(*uint16)(unsafe.Add(a, uint32(f+C)+6)))
	D = kj
ac:
	if D == 0 {
		goto s
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f+D<<2&28)+uint32(_consts[61])))
	if int32(uint32(Q)>>16) != D {
		goto s
	}
	kk = *(*int32)(unsafe.Add(a, uint32(f+C)+12))
	bN = f + kk
	bO = Q & 65535
	bP = bO << 3
	u7 = int64(*(*uint8)(unsafe.Add(a, uint32(bN+bO+bP&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = u7
	vX = *(*float64)(unsafe.Add(a, uint32(bN+bP+Q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = vX
t:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = a1
	fj = 4623507967449235456
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = fj
	fk = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = fk
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a1
	va = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = va
	vb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = vb
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fk
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fj
	Fn9870(m, b+7408, b+464, b+448, b+432)
	a = m.M
	km = m.ExcPending
	if km != 0 {
		goto a
	}
b:
	fl = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fl
	*(*int64)(unsafe.Add(a, uint32(l0))) = fl
	m.G0 = b + 10400
	return
a:
	return
Z:
	Fn10017(m, 42, 96824)
	a = m.M
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	uq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = uq
	ur = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = ur
	Fn10155(m, b+7408, b+5408, 245536, 3041448, 1)
	a = m.M
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = e8
	Fn10157(m, b+7408, b+5392, 125312, 3041520)
	a = m.M
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	fa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = fb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = fb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = fa
	Fn9067(m, b+7408, b+5376)
	a = m.M
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aW
	fc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = fc
	us = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = us
	ut = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ut
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = fc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aW
	if base.I32_wrap_i64(aW) != 4 {
		goto ad
	}
	fd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = fd
	fe = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = fe
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = fe
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = fd
	Fn9085(m, b+8128, b+5360)
	a = m.M
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	uu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	bG = base.B2i32(uu == 1)
ae:
	uv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if uv != 1 {
		goto u
	}
	if bG == 0 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = 1
	vQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	vR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = base.F64_add(vQ, vR)
af:
	j4 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	if j4 == 0 {
		goto ag
	}
	uA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = uA
	uB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = uB
	uC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = uC
	uD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = uD
	Fn9166(m, b+8096, b+5312, 125312, b+5296, 3041592, 1)
	a = m.M
	j5 = m.ExcPending
	if j5 != 0 {
		goto a
	}
	uE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uE
	uF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = uF
	uG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = uG
	uH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = uH
	Fn10155(m, b+7408, b+5280, 264992, 3041664, 1)
	a = m.M
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aY
	ff = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = ff
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aX
	fg = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = fg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = aX
	uI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	uJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = fg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = ff
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = uJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = uI
	Fn9870(m, b+7408, b+5264, b+5248, b+5232)
	a = m.M
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	goto b
e:
	t6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = t6
	t7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = t7
	Fn10155(m, b+7408, b+4288, 245536, 3042888, 1)
	a = m.M
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = e0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = e0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = eZ
	Fn10157(m, b+7408, b+4272, 125312, 3042960)
	a = m.M
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = e2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = e2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = e1
	Fn9067(m, b+7408, b+4256)
	a = m.M
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aT
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e3
	t8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = t8
	t9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = t9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = e3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aT
	if base.I32_wrap_i64(aT) != 4 {
		goto ah
	}
	e4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = e4
	e5 = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = e5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = e5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = e4
	Fn9085(m, b+8128, b+4240)
	a = m.M
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	ua = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	bF = base.B2i32(ua == 1)
ai:
	ub = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if ub != 1 {
		goto v
	}
	if bF == 0 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = 1
	vO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	vP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = base.F64_add(vO, vP)
aj:
	jU = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	if jU == 0 {
		goto ak
	}
	ug = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = ug
	uh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = uh
	ui = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = ui
	uj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = uj
	Fn9166(m, b+8096, b+4192, 125312, b+4176, 3043032, 1)
	a = m.M
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
	uk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uk
	ul = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ul
	um = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = um
	un = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = un
	Fn10155(m, b+7408, b+4160, 264992, 3043104, 1)
	a = m.M
	jW = m.ExcPending
	if jW != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aV
	e6 = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = e6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aU
	e7 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = e7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = aU
	uo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	up = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = e7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = e6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = up
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = uo
	Fn9870(m, b+7408, b+4144, b+4128, b+4112)
	a = m.M
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
	goto b
f:
	tM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = tM
	tN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = tN
	Fn10155(m, b+7408, b+3536, 245536, 3043824, 1)
	a = m.M
	jF = m.ExcPending
	if jF != 0 {
		goto a
	}
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = eQ
	Fn10157(m, b+7408, b+3520, 125312, 3043896)
	a = m.M
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	eS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = eS
	Fn9067(m, b+7408, b+3504)
	a = m.M
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aQ
	eU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = eU
	tO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = tO
	tP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = tP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = eU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aQ
	if base.I32_wrap_i64(aQ) != 4 {
		goto al
	}
	eV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = eV
	eW = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = eW
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = eW
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = eV
	Fn9085(m, b+8128, b+3488)
	a = m.M
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	tQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	bE = base.B2i32(tQ == 1)
am:
	tR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if tR != 1 {
		goto w
	}
	if bE == 0 {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = 1
	vM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	vN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = base.F64_add(vM, vN)
an:
	jK = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	if jK == 0 {
		goto ao
	}
	tW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = tW
	tX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = tX
	tY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = tY
	tZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = tZ
	Fn9166(m, b+8096, b+3440, 125312, b+3424, 3043968, 1)
	a = m.M
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	t0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = t0
	t1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t1
	t2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = t2
	t3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = t3
	Fn10155(m, b+7408, b+3408, 264992, 3044040, 1)
	a = m.M
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aS
	eX = 4624070917402656768
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = eX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aR
	eY = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = eY
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = aR
	t4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	t5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = eY
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = eX
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = t5
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = t4
	Fn9870(m, b+7408, b+3392, b+3376, b+3360)
	a = m.M
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
	goto b
l:
	te = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = te
	tf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = tf
	tg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = tg
	th = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = th
	Fn10155(m, b+7408, b+864, 245448, 3045768, 1)
	a = m.M
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
	eL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = fs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = eL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = eM
	eN = int64(*(*uint8)(unsafe.Add(a, uint32(w)+144)))
	vJ = *(*float64)(unsafe.Add(a, uint32(w)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = vJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = eN
	ti = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ti
	Fn10157(m, b+8224, b+848, 235816, 3045840)
	a = m.M
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
	tj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = tj
	tk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = tk
	tl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = tl
	tm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = tm
	Fn10155(m, b+8192, b+832, 245536, 3045912, 1)
	a = m.M
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	tn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = tn
	to = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = to
	Fn10157(m, b+8128, b+816, 263688, 3045984)
	a = m.M
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
	tp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = tp
	tq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = tq
	tr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = tr
	ts = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ts
	Fn9881(m, b+8112, b+800, b+784)
	a = m.M
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	jy = int32(*(*uint8)(unsafe.Add(a, _consts[116])))
	x = Fn10049(m, jy, 72)
	a = m.M
	y = v + x
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = x + 16
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(y))) = bC
	tt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = tt
	tu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = tu
	Fn10109(m, x, bC, b+768)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = base.F64_convert_i32_u(x)
	eO = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = eO
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = eO
	tv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = tv
	Fn9100(m, b+8096, b+752)
	a = m.M
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	Fn9120(m, b+8080, 2)
	a = m.M
	vK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	z = v + base.I32_trunc_sat_f64_u(vK)
	vL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*float64)(unsafe.Add(a, uint32(z)+24)) = vL
	tw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*uint8)(unsafe.Add(a, uint32(z)+16)) = uint8(tw)
	jA = 1
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(jA)
	bD = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[119])))
	if bD != 0 {
		goto ap
	}
	jB = Fn10115(m, 265888)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = base.F64_convert_i32_u(jB)
	eP = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = eP
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = eP
	tx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = tx
	ty = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ty
	tz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = tz
	Fn9394(m, b+7408, b+736, 2211864, b+720)
	a = m.M
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
aq:
	tA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = tA
	tB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = tB
	tC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = tC
	tD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = tD
	tE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = tE
	tF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = tF
	tG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = tG
	tH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = tH
	tI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = tI
	tJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = tJ
	Fn9933(m, b+6352, b+704, b+688, b+672, b+656, b+640)
	a = m.M
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	tK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = tK
	tL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = tL
	Fn10015(m, b+624)
	a = m.M
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	Fn10017(m, 42, 96824)
	a = m.M
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
as:
	Fn10017(m, 42, 96824)
	a = m.M
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
at:
	sR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = sR
	sS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = sS
	sT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = sT
	sU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = sU
	Fn10155(m, b+7408, b+4464, 245448, 3042384, 1)
	a = m.M
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	eI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = eJ
	jk = *(*int32)(unsafe.Add(a, _consts[55]))
	bB = jk + l1
	eK = int64(*(*uint8)(unsafe.Add(a, uint32(bB)+144)))
	vI = *(*float64)(unsafe.Add(a, uint32(bB)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = vI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = eK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = eK
	sV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = sV
	Fn10157(m, b+8080, b+4448, 236936, 3042456)
	a = m.M
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	sW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = sW
	sX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = sX
	Fn10155(m, b+8064, b+4432, 245536, 3042528, 1)
	a = m.M
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	sY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = sY
	sZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = sZ
	Fn10157(m, b+8048, b+4416, 263688, 3042600)
	a = m.M
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	s0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = s0
	s1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = s1
	s2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = s2
	s3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = s3
	Fn9881(m, b+8032, b+4400, b+4384)
	a = m.M
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	s4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = s4
	s5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = s5
	s6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	s7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	s8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = s8
	s9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = s9
	ta = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = ta
	tb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))) = tb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = s7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = s6
	Fn9876(m, b+6896, b+4368, b+4352, b+4336, b+4320)
	a = m.M
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	tc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = tc
	td = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = td
	Fn10015(m, b+4304)
	a = m.M
	jq = m.ExcPending
	if jq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
au:
	Fn10017(m, 42, 96824)
	a = m.M
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
av:
	Fn10017(m, 42, 96824)
	a = m.M
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	su = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = su
	sv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = sv
	sw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = sw
	sx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = sx
	Fn10155(m, b+7408, b+5584, 245448, 3040944, 1)
	a = m.M
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
	eF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = eG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = eF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = eG
	ja = *(*int32)(unsafe.Add(a, _consts[55]))
	bA = ja + l1
	eH = int64(*(*uint8)(unsafe.Add(a, uint32(bA)+144)))
	vH = *(*float64)(unsafe.Add(a, uint32(bA)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = vH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = eH
	sy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = sy
	Fn10157(m, b+8080, b+5568, 237344, 3041016)
	a = m.M
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	sz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = sz
	sA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))) = sA
	Fn10155(m, b+8064, b+5552, 245536, 3041088, 1)
	a = m.M
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	sB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = sB
	sC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = sC
	Fn10157(m, b+8048, b+5536, 263688, 3041160)
	a = m.M
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	sD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = sD
	sE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = sE
	sF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = sF
	sG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = sG
	Fn9881(m, b+8032, b+5520, b+5504)
	a = m.M
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	sH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = sH
	sI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = sI
	sJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	sK = *(*int64)(unsafe.Add(a, uint32(l2)))
	sL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = sL
	sM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = sM
	sN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = sN
	sO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = sO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = sK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = sJ
	Fn9876(m, b+7152, b+5488, b+5472, b+5456, b+5440)
	a = m.M
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	sP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = sP
	sQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = sQ
	Fn10015(m, b+5424)
	a = m.M
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	Fn10017(m, 42, 96824)
	a = m.M
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	Fn10017(m, 42, 96824)
	a = m.M
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
az:
	Fn10017(m, 42, 96824)
	a = m.M
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	so = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = so
	sp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = sp
	Fn10155(m, b+8320, b+3312, 265784, 3044112, 1)
	a = m.M
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	sq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = sq
	sr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = sr
	ss = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = ss
	st = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = st
	Fn9881(m, b+7408, b+3296, b+3280)
	a = m.M
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
	goto b
aB:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = 37
	fs = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = fs
	v = *(*int32)(unsafe.Add(a, _consts[55]))
	w = v + l1
	eB = int64(*(*uint8)(unsafe.Add(a, uint32(w)+480)))
	vG = *(*float64)(unsafe.Add(a, uint32(w)+472))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = vG
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = I
	sb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = sb
	sc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = sc
	sd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = sd
	Fn9870(m, b+6416, b+992, b+976, b+960)
	a = m.M
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	eC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174])))
	if 1 < uint64(eC+-1) {
		goto aC
	}
	ft = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	fu = float64(0)
	if base.F64_gt(ft, fu)|base.F64_lt(ft, fu) == 1 {
		goto x
	}
	goto l
aD:
	r5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = r5
	r6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = r6
	Fn10155(m, b+8320, b+1120, 265280, 3045552, 1)
	a = m.M
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	r7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = r7
	r8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = r8
	r9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = r9
	sa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = sa
	Fn9881(m, b+7408, b+1104, b+1088)
	a = m.M
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	goto b
aE:
	rZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = rZ
	r0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = r0
	Fn10155(m, b+8320, b+1200, 265648, 3045480, 1)
	a = m.M
	iW = m.ExcPending
	if iW != 0 {
		goto a
	}
	r1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = r1
	r2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = r2
	r3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = r3
	r4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = r4
	Fn9881(m, b+7408, b+1184, b+1168)
	a = m.M
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	goto b
aF:
	rT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = rT
	rU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = rU
	rV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = rV
	rW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = rW
	Fn10155(m, b+7408, b+1312, 265416, 3045408, 1)
	a = m.M
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aP
	ez = 4630263366890291200
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aO
	H = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = H
	eA = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = eA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aO
	rX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = rX
	rY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = rY
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = eA
	Fn9876(m, b+7408, b+1296, b+1280, b+1264, b+1248)
	a = m.M
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	goto b
y:
	rL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = rL
	rM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = rM
	rN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = rN
	rO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = rO
	Fn10155(m, b+7408, b+1408, 265760, 3045336, 1)
	a = m.M
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aM
	rP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = rP
	rQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = rQ
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aM
	rR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = rR
	rS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = rS
	Fn9870(m, b+7408, b+1392, b+1376, b+1360)
	a = m.M
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	goto b
aG:
	rF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = rF
	rG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = rG
	Fn10155(m, b+8320, b+1520, 265744, 3045264, 1)
	a = m.M
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	rH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = rH
	rI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = rI
	rJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = rJ
	rK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = rK
	Fn9881(m, b+7408, b+1504, b+1488)
	a = m.M
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	goto b
aH:
	rz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = rz
	rA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = rA
	Fn10155(m, b+8320, b+1600, 265728, 3045192, 1)
	a = m.M
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	rB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = rB
	rC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = rC
	rD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = rD
	rE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = rE
	Fn9881(m, b+7408, b+1584, b+1568)
	a = m.M
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	goto b
z:
	rr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = rr
	rs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = rs
	rt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = rt
	ru = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ru
	Fn10155(m, b+7408, b+1696, 265704, 3045120, 1)
	a = m.M
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aK
	rv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = rv
	rw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = rw
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = aK
	rx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = rx
	ry = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = ry
	Fn9870(m, b+7408, b+1680, b+1664, b+1648)
	a = m.M
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
	goto b
aI:
	rl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = rl
	rm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = rm
	Fn10155(m, b+8320, b+1808, 265552, 3045048, 1)
	a = m.M
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	rn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = rn
	ro = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = ro
	rp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = rp
	rq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = rq
	Fn9881(m, b+7408, b+1792, b+1776)
	a = m.M
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	goto b
A:
	rd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = rd
	re = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = re
	rf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = rf
	rg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = rg
	Fn10155(m, b+7408, b+1904, 265528, 3044976, 1)
	a = m.M
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aI
	rh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = rh
	ri = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = ri
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = aI
	rj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = rj
	rk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = rk
	Fn9870(m, b+7408, b+1888, b+1872, b+1856)
	a = m.M
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	goto b
B:
	q5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = q5
	q6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = q6
	q7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = q7
	q8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = q8
	Fn10155(m, b+7408, b+2032, 265496, 3044904, 1)
	a = m.M
	iG = m.ExcPending
	if iG != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aG
	q9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = q9
	ra = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = ra
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = aG
	rb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = rb
	rc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = rc
	Fn9870(m, b+7408, b+2016, b+2000, b+1984)
	a = m.M
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	goto b
aJ:
	qZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = qZ
	q0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = q0
	Fn10155(m, b+8320, b+2144, 265472, 3044832, 1)
	a = m.M
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	q1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = q1
	q2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = q2
	q3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = q3
	q4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = q4
	Fn9881(m, b+7408, b+2128, b+2112)
	a = m.M
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	goto b
C:
	qR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = qR
	qS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = qS
	qT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = qT
	qU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = qU
	Fn10155(m, b+7408, b+2240, 265856, 3044760, 1)
	a = m.M
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aE
	qV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = qV
	qW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = qW
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = aE
	qX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = qX
	qY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = qY
	Fn9870(m, b+7408, b+2224, b+2208, b+2192)
	a = m.M
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	goto b
c:
	qL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = qL
	qM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = qM
	qN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = qN
	qO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = qO
	Fn10155(m, b+7408, b+2368, 265456, 3044688, 1)
	a = m.M
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aD
	ex = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = ex
	ey = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = ex
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = aC
	qP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = qP
	qQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = qQ
	Fn9870(m, b+7408, b+2352, b+2336, b+2320)
	a = m.M
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	goto b
aK:
	p5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = p5
	p6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = p6
	Fn10155(m, b+8320, b+3152, 45304, 3044256, 1)
	a = m.M
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	p7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = p7
	p8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = p8
	Fn10155(m, b+7408, b+3136, 245536, 3044328, 1)
	a = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	eb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = eb
	Fn10157(m, b+8272, b+3120, 125312, 3044400)
	a = m.M
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	p9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	if p9 != 1 {
		goto aL
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = 1
	vE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = base.F64_add(vE, float64(1))
aM:
	ii = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	if ii != 195 {
		goto g
	}
	qc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	if qc != 1 {
		goto g
	}
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	if base.F64_ge(a6, float64(0)) == 0 {
		goto g
	}
	ij = 0
	ik = *(*int32)(unsafe.Add(a, _consts[55]))
	vF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	bz = ik + base.I32_trunc_sat_f64_u(vF)
	il = *(*int32)(unsafe.Add(a, uint32(bz)))
	if base.F64_lt(a6, base.F64_convert_i32_s(il)) == ij {
		goto g
	}
	im = int32(*(*uint8)(unsafe.Add(a, uint32(bz+base.I32_trunc_sat_f64_u(a6))+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = base.F64_convert_i32_u(im)
aN:
	ef = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = ef
	qh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = qh
	qi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = qi
	eg = 4638144666238189568
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = ef
	io = Fn10154(m, b+3040, b+3024)
	a = m.M
	if io != 0 {
		goto aO
	}
	eh = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = eh
	qj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = qj
	qk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = qk
	ei = 4635892866424504320
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = ei
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = ei
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = eh
	ip = Fn10154(m, b+3008, b+2992)
	a = m.M
	if ip == 0 {
		goto aP
	}
aO:
	ql = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = ql
	qm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = qm
	qn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = qn
	qo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = qo
	Fn10155(m, b+7408, b+2976, 265832, 3044472, 1)
	a = m.M
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ax
	ej = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = ej
	ek = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187]))) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = aw
	qp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = qp
	qq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = qq
	Fn9870(m, b+7408, b+2960, b+2944, b+2928)
	a = m.M
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	goto b
aQ:
	pZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = pZ
	p0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = p0
	Fn10155(m, b+8320, b+3232, 265808, 3044184, 1)
	a = m.M
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	p1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = p1
	p2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = p2
	p3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = p3
	p4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = p4
	Fn9881(m, b+7408, b+3216, b+3200)
	a = m.M
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	goto b
aR:
	pv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = pv
	pw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = pw
	px = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = px
	py = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = py
	Fn10155(m, b+7408, b+3840, 245184, 3043464, 1)
	a = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = at
	d2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188]))) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = d2
	d3 = 4687615542662529024
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[189]))) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = at
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = as
	pz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = pz
	pA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = pA
	Fn9870(m, b+6752, b+3824, b+3808, b+3792)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[190])))
	if 1 < uint64(d4+-1) {
		goto aS
	}
	fq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	fr = float64(0)
	if base.F64_gt(fq, fr)|base.F64_lt(fq, fr) == 1 {
		goto D
	}
	goto f
aT:
	o9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = o9
	pa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = pa
	Fn10155(m, b+8320, b+4064, 245536, 3043176, 1)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	dV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = dV
	Fn10157(m, b+8272, b+4048, 125312, 3043248)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	pb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = pb
	pc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = pc
	Fn9067(m, b+7408, b+4032)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ap
	dX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = dX
	pd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = pd
	pe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = pe
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ap
	if base.I32_wrap_i64(ap) != 4 {
		goto aU
	}
	dY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192]))) = dY
	dZ = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193]))) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = dY
	Fn9085(m, b+8224, b+4016)
	a = m.M
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	pf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	bx = base.B2i32(pf == 1)
aV:
	pg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	if pg != 1 {
		goto E
	}
	if bx == 0 {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = 1
	vA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	vB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = base.F64_add(vA, vB)
aW:
	hR = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	if hR == 0 {
		goto ar
	}
	pl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = pl
	pm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = pm
	pn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = pn
	po = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = po
	Fn9166(m, b+8192, b+3968, 125312, b+3952, 3043320, 1)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	pp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = pp
	pq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = pq
	pr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = pr
	ps = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = ps
	Fn10155(m, b+7408, b+3936, 264992, 3043392, 1)
	a = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ar
	d0 = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[194]))) = d0
	d1 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[195]))) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = aq
	pt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = pt
	pu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = pu
	Fn9870(m, b+7408, b+3920, b+3904, b+3888)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	goto b
aX:
	oj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = oj
	ok = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ok
	ol = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[196]))) = ol
	om = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[197]))) = om
	Fn10155(m, b+7408, b+4960, 245184, 3042024, 1)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ak
	dF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198]))) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))) = dF
	dG = 4688302050235121664
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200]))) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[201]))) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[202]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203]))) = aj
	on = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = on
	oo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = oo
	Fn9870(m, b+7008, b+4944, b+4928, b+4912)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	dH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206])))
	if 1 < uint64(dH+-1) {
		goto aY
	}
	fo = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[207])))
	fp = float64(0)
	if base.F64_gt(fo, fp)|base.F64_lt(fo, fp) == 1 {
		goto F
	}
	goto e
aZ:
	nX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208]))) = nX
	nY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209]))) = nY
	Fn10155(m, b+8320, b+5184, 245536, 3041736, 1)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[210]))) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211]))) = dy
	Fn10157(m, b+8272, b+5168, 125312, 3041808)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	nZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212]))) = nZ
	n0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[213]))) = n0
	Fn9067(m, b+7408, b+5152)
	a = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ag
	dA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = dA
	n1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n1
	n2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ag
	if base.I32_wrap_i64(ag) != 4 {
		goto a0
	}
	dB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[214]))) = dB
	dC = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215]))) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[216]))) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[217]))) = dB
	Fn9085(m, b+8224, b+5136)
	a = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	n3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	bv = base.B2i32(n3 == 1)
a1:
	n4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	if n4 != 1 {
		goto G
	}
	if bv == 0 {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = 1
	vv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	vw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = base.F64_add(vv, vw)
a2:
	hl = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	if hl == 0 {
		goto au
	}
	n9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[218]))) = n9
	oa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[219]))) = oa
	ob = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[220]))) = ob
	oc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[221]))) = oc
	Fn9166(m, b+8192, b+5088, 125312, b+5072, 3041880, 1)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	od = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = od
	oe = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = oe
	of = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[222]))) = of
	og = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223]))) = og
	Fn10155(m, b+7408, b+5056, 264992, 3041952, 1)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ai
	dD = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[224]))) = dD
	dE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[225]))) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[226]))) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = ah
	oh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = oh
	oi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = oi
	Fn9870(m, b+7408, b+5040, b+5024, b+5008)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	goto b
a3:
	m7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = m7
	m8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = m8
	m9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = m9
	na = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = na
	Fn10155(m, b+8288, b+6080, 245184, 3040584, 1)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	dg = 4688302050235121664
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = dg
	dh = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = di
	nb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = nb
	nc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = nc
	Fn9870(m, b+7264, b+6064, b+6048, b+6032)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	dk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[242])))
	if 1 < uint64(dk+-1) {
		goto a4
	}
	fm = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[243])))
	fn = float64(0)
	if base.F64_gt(fm, fn)|base.F64_lt(fm, fn) == 1 {
		goto H
	}
	goto d
a5:
	mJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = mJ
	mK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = mK
	Fn10155(m, b+8320, b+6304, 245536, 3040296, 1)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = db
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = db
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = da
	Fn10157(m, b+8272, b+6288, 125312, 3040368)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	mL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244]))) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245]))) = mM
	Fn9067(m, b+8288, b+6272)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	mN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = mN
	mO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = mO
	mP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = mP
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = mQ
	gM = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	if gM != 4 {
		goto a6
	}
	dc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[246]))) = dc
	dd = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247]))) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248]))) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249]))) = dc
	Fn9085(m, b+8224, b+6256)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	mR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	bt = base.B2i32(mR == 1)
a7:
	mS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	if mS != 1 {
		goto I
	}
	if bt == 0 {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = 1
	vq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	vr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = base.F64_add(vq, vr)
a8:
	gP = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	if gP == 0 {
		goto ax
	}
	mX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[250]))) = mX
	mY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251]))) = mY
	mZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252]))) = mZ
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253]))) = m0
	Fn9166(m, b+8192, b+6208, 125312, b+6192, 3040440, 1)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	m1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = m1
	m2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = m2
	m3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254]))) = m3
	m4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255]))) = m4
	Fn10155(m, b+7408, b+6176, 264992, 3040512, 1)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ab
	de = 4622945017495814144
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256]))) = de
	df = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257]))) = df
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = df
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = de
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260]))) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261]))) = aa
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = m5
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263]))) = m6
	Fn9870(m, b+7408, b+6160, b+6144, b+6128)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	goto b
p:
	bk = 0
	e = *(*int32)(unsafe.Add(a, _consts[55]))
	vk = *(*float64)(unsafe.Add(a, uint32(l2)))
	mh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if mh == 7 {
		goto a9
	}
	r = bk
ba:
	if r == 0 {
		s = bk
		goto bb
	}
	gv = int32(*(*uint16)(unsafe.Add(a, uint32(e+r)+6)))
	s = gv
bb:
	if s == 0 {
		goto J
	}
	N = *(*int32)(unsafe.Add(a, uint32(e+s<<2&28)+uint32(_consts[264])))
	if int32(uint32(N)>>16) != s {
		goto J
	}
	gw = *(*int32)(unsafe.Add(a, uint32(e+r)+12))
	bl = e + gw
	bm = N & 65535
	bn = bm << 3
	mi = int64(*(*uint8)(unsafe.Add(a, uint32(bl+bm+bn&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = mi
	vl = *(*float64)(unsafe.Add(a, uint32(bl+bn+N&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = vl
bc:
	W = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = X
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = X
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = W
	Fn10157(m, b+8272, b+400, 125312, 3039792)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	ml = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ml
	mm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = mm
	Fn9067(m, b+8288, b+384)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	mn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = mn
	mo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = mo
	mp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = mp
	mq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = mq
	gA = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	if gA != 4 {
		goto bd
	}
	c6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265]))) = c6
	c7 = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266]))) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c6
	Fn9085(m, b+8224, b+368)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	mr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	bo = base.B2i32(mr == 1)
be:
	ms = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	if ms != 1 {
		goto K
	}
	if bo == 0 {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = 1
	vm = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	vn = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = base.F64_add(vm, vn)
bf:
	gD = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	if gD == 0 {
		goto ay
	}
	mx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = mx
	my = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = my
	mz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = mz
	mA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = mA
	Fn9166(m, b+8192, b+320, 125312, b+304, 3039864, 1)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	mB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = mB
	mC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = mC
	bp = 0
	vo = *(*float64)(unsafe.Add(a, uint32(l2)))
	mD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if mD == 7 {
		goto bg
	}
	t = bp
bh:
	if t == 0 {
		u = bp
		goto bi
	}
	gF = int32(*(*uint16)(unsafe.Add(a, uint32(e+t)+6)))
	u = gF
bi:
	if u == 0 {
		goto L
	}
	O = *(*int32)(unsafe.Add(a, uint32(e+u<<2&28)+uint32(_consts[267])))
	if int32(uint32(O)>>16) != u {
		goto L
	}
	gG = *(*int32)(unsafe.Add(a, uint32(e+t)+12))
	bq = e + gG
	br = O & 65535
	bs = br << 3
	mE = int64(*(*uint8)(unsafe.Add(a, uint32(bq+br+bs&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = mE
	vp = *(*float64)(unsafe.Add(a, uint32(bq+bs+O&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = vp
bj:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = Y
	c8 = 4622382067542392832
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268]))) = c8
	c9 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269]))) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Y
	mH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = mI
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c8
	Fn9870(m, b+7408, b+272, b+256, b+240)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	goto b
o:
	bb = 0
	d = *(*int32)(unsafe.Add(a, _consts[55]))
	ve = *(*float64)(unsafe.Add(a, uint32(l2)))
	lL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if lL == 7 {
		goto bk
	}
	n = bb
bl:
	if n == 0 {
		o = bb
		goto bm
	}
	gg = int32(*(*uint16)(unsafe.Add(a, uint32(d+n)+6)))
	o = gg
bm:
	if o == 0 {
		goto M
	}
	K = *(*int32)(unsafe.Add(a, uint32(d+o<<2&28)+uint32(_consts[270])))
	if int32(uint32(K)>>16) != o {
		goto M
	}
	gh = *(*int32)(unsafe.Add(a, uint32(d+n)+12))
	bc = d + gh
	bd = K & 65535
	be = bd << 3
	lM = int64(*(*uint8)(unsafe.Add(a, uint32(bc+bd+be&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = lM
	vf = *(*float64)(unsafe.Add(a, uint32(bc+be+K&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = vf
bn:
	S = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = S
	Fn10157(m, b+8272, b+208, 125312, 3039504)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	lP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = lP
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = lQ
	Fn9067(m, b+8288, b+192)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	lR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = lR
	lS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = lT
	lU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = lU
	gl = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	if gl != 4 {
		goto bo
	}
	c2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[271]))) = c2
	c3 = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[272]))) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c2
	Fn9085(m, b+8224, b+176)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	lV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	bf = base.B2i32(lV == 1)
bp:
	lW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	if lW != 1 {
		goto N
	}
	if bf == 0 {
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = 1
	vg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	vh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = base.F64_add(vg, vh)
bq:
	gp = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	if gp == 0 {
		goto az
	}
	l5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = l5
	l6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = l6
	l7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = l7
	l8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = l8
	Fn9166(m, b+8192, b+128, 125312, b+112, 3039576, 1)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	l9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = l9
	ma = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ma
	bg = 0
	vi = *(*float64)(unsafe.Add(a, uint32(l2)))
	mb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if mb == 7 {
		goto br
	}
	p = bg
bs:
	if p == 0 {
		q = bg
		goto bt
	}
	gr = int32(*(*uint16)(unsafe.Add(a, uint32(d+p)+6)))
	q = gr
bt:
	if q == 0 {
		goto O
	}
	L = *(*int32)(unsafe.Add(a, uint32(d+q<<2&28)+uint32(_consts[273])))
	if int32(uint32(L)>>16) != q {
		goto O
	}
	gs = *(*int32)(unsafe.Add(a, uint32(d+p)+12))
	bh = d + gs
	bi = L & 65535
	bj = bi << 3
	mc = int64(*(*uint8)(unsafe.Add(a, uint32(bh+bi+bj&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = mc
	vj = *(*float64)(unsafe.Add(a, uint32(bh+bj+L&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = vj
bu:
	U = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = U
	c4 = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274]))) = c4
	c5 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275]))) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = U
	mf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = mf
	mg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = mg
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c4
	Fn9870(m, b+7408, b+80, b+64, b+48)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	goto b
n:
	a7 = 0
	j = *(*int32)(unsafe.Add(a, _consts[55]))
	vc = *(*float64)(unsafe.Add(a, uint32(l2)))
	lF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if lF == 7 {
		goto bv
	}
	k = a7
bw:
	if k == 0 {
		l = a7
		goto bx
	}
	gc = int32(*(*uint16)(unsafe.Add(a, uint32(j+k)+6)))
	l = gc
bx:
	if l == 0 {
		goto P
	}
	J = *(*int32)(unsafe.Add(a, uint32(j+l<<2&28)+uint32(_consts[276])))
	if int32(uint32(J)>>16) != l {
		goto P
	}
	gd = *(*int32)(unsafe.Add(a, uint32(j+k)+12))
	a8 = j + gd
	a9 = J & 65535
	ba = a9 << 3
	lG = int64(*(*uint8)(unsafe.Add(a, uint32(a8+a9+ba&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = lG
	vd = *(*float64)(unsafe.Add(a, uint32(a8+ba+J&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = vd
by:
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c0
	lJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = lK
	Fn9881(m, b+7408, b+16, b)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	goto b
k:
	bQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = bQ
	bR = 4631389266797133824
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = bR
	kp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = kq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = bQ
	fA = Fn10154(m, b+6336, b+6320)
	a = m.M
	if fA != 0 {
		goto a5
	}
	bS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[277]))) = bS
	bT = 4636103972657037312
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[278]))) = bT
	kr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[279]))) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280]))) = ks
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281]))) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[282]))) = bS
	fB = Fn10154(m, b+6112, b+6096)
	a = m.M
	if fB != 0 {
		goto a3
	}
	bU = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[283]))) = bU
	bV = 4636244710145392640
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284]))) = bV
	kt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285]))) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286]))) = ku
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287]))) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[288]))) = bU
	fC = Fn10154(m, b+5216, b+5200)
	a = m.M
	if fC != 0 {
		goto aZ
	}
	bW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[289]))) = bW
	bX = 4638355772470722560
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[290]))) = bX
	kv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[291]))) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[292]))) = kw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[293]))) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[294]))) = bW
	fD = Fn10154(m, b+4992, b+4976)
	a = m.M
	if fD != 0 {
		goto aX
	}
	bY = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[295]))) = bY
	bZ = 4638496509959077888
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[296]))) = bZ
	kx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[297]))) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[298]))) = ky
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = bY
	fE = Fn10154(m, b+4096, b+4080)
	a = m.M
	if fE != 0 {
		goto aT
	}
	b0 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[299]))) = b0
	b1 = 4633359591634108416
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[300]))) = b1
	kz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = kA
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = b0
	fF = Fn10154(m, b+3872, b+3856)
	a = m.M
	if fF != 0 {
		goto aR
	}
	b2 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[301]))) = b2
	b3 = 4634063279075885056
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[302]))) = b3
	kB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = kC
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = b2
	fG = Fn10154(m, b+3344, b+3328)
	a = m.M
	if fG != 0 {
		goto aA
	}
	b4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[303]))) = b4
	b5 = 4636455816377925632
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[304]))) = b5
	kD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = kE
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = b4
	fH = Fn10154(m, b+3264, b+3248)
	a = m.M
	if fH != 0 {
		goto aQ
	}
	b6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[305]))) = b6
	b7 = 4631952216750555136
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[306]))) = b7
	kF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = kG
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = b6
	fI = Fn10154(m, b+3184, b+3168)
	a = m.M
	if fI != 0 {
		goto aK
	}
	b8 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[307]))) = b8
	b9 = 4632092954238910464
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[308]))) = b9
	kH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = kI
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = b8
	fJ = Fn10154(m, b+2656, b+2640)
	a = m.M
	if fJ != 0 {
		goto c
	}
	ca = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[309]))) = ca
	cb = 4632233691727265792
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[310]))) = cb
	kJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = kK
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = ca
	fK = Fn10154(m, b+2624, b+2608)
	a = m.M
	if fK != 0 {
		goto c
	}
	cc = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[311]))) = cc
	cd = 4632374429215621120
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[312]))) = cd
	kL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = kM
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = cc
	fL = Fn10154(m, b+2592, b+2576)
	a = m.M
	if fL != 0 {
		goto c
	}
	ce = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[313]))) = ce
	cf = 4632515166703976448
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[314]))) = cf
	kN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = kN
	kO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = kO
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = ce
	fM = Fn10154(m, b+2560, b+2544)
	a = m.M
	if fM != 0 {
		goto c
	}
	cg = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[315]))) = cg
	ch = 4632655904192331776
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[316]))) = ch
	kP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = kQ
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = cg
	fN = Fn10154(m, b+2528, b+2512)
	a = m.M
	if fN != 0 {
		goto c
	}
	ci = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[317]))) = ci
	cj = 4632796641680687104
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[318]))) = cj
	kR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = kS
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = ci
	fO = Fn10154(m, b+2496, b+2480)
	a = m.M
	if fO != 0 {
		goto c
	}
	ck = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319]))) = ck
	cl = 4632937379169042432
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320]))) = cl
	kT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = kU
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = ck
	fP = Fn10154(m, b+2464, b+2448)
	a = m.M
	if fP != 0 {
		goto c
	}
	cm = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[321]))) = cm
	cn = 4633078116657397760
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[322]))) = cn
	kV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = kW
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = cm
	fQ = Fn10154(m, b+2432, b+2416)
	a = m.M
	if fQ != 0 {
		goto c
	}
	co = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[323]))) = co
	cp = 4633218854145753088
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[324]))) = cp
	kX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = kX
	kY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = kY
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = co
	fR = Fn10154(m, b+2400, b+2384)
	a = m.M
	if fR != 0 {
		goto c
	}
	cq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[325]))) = cq
	cr = 4629981891913580544
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[326]))) = cr
	kZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = k0
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = cq
	fS = Fn10154(m, b+2304, b+2288)
	a = m.M
	if fS != 0 {
		goto C
	}
	cs = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[327]))) = cs
	ct = 4630685579355357184
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[328]))) = ct
	k1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = k2
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = cs
	fT = Fn10154(m, b+2272, b+2256)
	a = m.M
	if fT != 0 {
		goto C
	}
	cu = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329]))) = cu
	cv = 4631811479262199808
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330]))) = cv
	k3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = k3
	k4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = k4
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = cu
	fU = Fn10154(m, b+2176, b+2160)
	a = m.M
	if fU != 0 {
		goto aJ
	}
	cw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[331]))) = cw
	cx = 4630404104378646528
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[332]))) = cx
	k5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = k5
	k6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = k6
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = cw
	fV = Fn10154(m, b+2096, b+2080)
	a = m.M
	if fV != 0 {
		goto B
	}
	cy = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[333]))) = cy
	cz = 4631107791820423168
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[334]))) = cz
	k7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = k7
	k8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = k8
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = cy
	fW = Fn10154(m, b+2064, b+2048)
	a = m.M
	if fW != 0 {
		goto B
	}
	cA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[335]))) = cA
	cB = 4638426141214900224
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336]))) = cB
	k9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = k9
	la = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = la
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = cA
	fX = Fn10154(m, b+1968, b+1952)
	a = m.M
	if fX != 0 {
		goto A
	}
	cC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[337]))) = cC
	cD = 4630544841867001856
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[338]))) = cD
	lb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = lc
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = cC
	fY = Fn10154(m, b+1936, b+1920)
	a = m.M
	if fY != 0 {
		goto A
	}
	cE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[339]))) = cE
	cF = 4636315078889570304
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[340]))) = cF
	ld = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = ld
	le = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = le
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = cE
	fZ = Fn10154(m, b+1840, b+1824)
	a = m.M
	if fZ != 0 {
		goto aI
	}
	cG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[341]))) = cG
	cH = 4631248529308778496
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[342]))) = cH
	lf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = lf
	lg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = lg
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = cG
	f0 = Fn10154(m, b+1760, b+1744)
	a = m.M
	if f0 != 0 {
		goto z
	}
	cI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[343]))) = cI
	cJ = 4631530004285489152
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[344]))) = cJ
	lh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = lh
	li = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = li
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = cI
	f1 = Fn10154(m, b+1728, b+1712)
	a = m.M
	if f1 != 0 {
		goto z
	}
	cK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = cK
	cL = 4633641066610819072
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = cL
	lj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = lk
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = cK
	f2 = Fn10154(m, b+1632, b+1616)
	a = m.M
	if f2 != 0 {
		goto aH
	}
	cM = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[347]))) = cM
	cN = 4633922541587529728
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[348]))) = cN
	ll = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = ll
	lm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = lm
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = cM
	f3 = Fn10154(m, b+1552, b+1536)
	a = m.M
	if f3 != 0 {
		goto aG
	}
	cO = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349]))) = cO
	cP = 4633781804099174400
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[350]))) = cP
	ln = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ln
	lo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = lo
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = cO
	f4 = Fn10154(m, b+1472, b+1456)
	a = m.M
	if f4 != 0 {
		goto y
	}
	cQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351]))) = cQ
	cR = 4629841154425225216
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[352]))) = cR
	lp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = lp
	lq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = lq
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = cQ
	f5 = Fn10154(m, b+1440, b+1424)
	a = m.M
	if f5 != 0 {
		goto y
	}
	cS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[353]))) = cS
	cT = 4638566878703255552
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[354]))) = cT
	lr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = lr
	ls = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ls
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = cS
	f6 = Fn10154(m, b+1344, b+1328)
	a = m.M
	if f6 != 0 {
		goto aF
	}
	cU = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[355]))) = cU
	lt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = lt
	lu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = lu
	cV = 4634204016564240384
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[356]))) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cU
	f7 = Fn10154(m, b+1232, b+1216)
	a = m.M
	if f7 != 0 {
		goto aE
	}
	cW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[357]))) = cW
	lv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = lv
	lw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = lw
	cX = 4630122629401935872
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[358]))) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cW
	f8 = Fn10154(m, b+1152, b+1136)
	a = m.M
	if f8 != 0 {
		goto aD
	}
	cY = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[359]))) = cY
	lx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ly
	cZ = 4636174341401214976
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[360]))) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cY
	f9 = Fn10154(m, b+1072, b+1056)
	a = m.M
	if f9 == 0 {
		goto aB
	}
	lz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = lz
	lA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = lA
	Fn10155(m, b+8320, b+1040, 265872, 3045624, 1)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	lB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = lB
	lC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = lC
	lD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = lE
	Fn9881(m, b+7408, b+1024, b+1008)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	goto b
Q:
	i = base.I32_trunc_sat_f64_u(h)
	g = base.I32_wrap_i64(R)
	fy = base.B2i32(g != 1)
	if g != 1 {
		goto bz
	}
	if i == 46 {
		goto n
	}
bz:
	if g != 1 {
		goto bA
	}
	if i == 40 {
		goto o
	}
bA:
	fz = base.B2i32(g != 1)
	if g != 1 {
		goto bB
	}
	if i == 41 {
		goto p
	}
bB:
	if g != 1 {
		goto k
	}
	if i == 59 {
		goto R
	}
	goto k
bv:
	k = base.I32_trunc_sat_f64_u(vc)
	goto bw
P:
	lH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = lH
	lI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = lI
	Fn9162(m, b+7408, b+32, 265432, 3039360)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	goto by
bk:
	n = base.I32_trunc_sat_f64_u(ve)
	goto bl
M:
	lN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = lO
	Fn9162(m, b+7408, b+224, 245536, 3039432)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	goto bn
bo:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = 4607182418800017408
	bf = 1
	goto bp
N:
	lX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = lX
	lY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = lY
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = lZ
	l4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l4
	Fn9558(m, b+8208, b+160, b+144)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	goto bq
br:
	p = base.I32_trunc_sat_f64_u(vi)
	goto bs
O:
	md = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = md
	me = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = me
	Fn9162(m, b+7408, b+96, 264992, 3039648)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	goto bu
a9:
	r = base.I32_trunc_sat_f64_u(vk)
	goto ba
J:
	mj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = mj
	mk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = mk
	Fn9162(m, b+7408, b+416, 245536, 3039720)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	goto bc
bd:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = 4607182418800017408
	bo = 1
	goto be
K:
	mt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = mt
	mu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = mu
	mv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = mv
	mw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = mw
	Fn9558(m, b+8208, b+352, b+336)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	goto bf
bg:
	t = base.I32_trunc_sat_f64_u(vo)
	goto bh
L:
	mF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = mF
	mG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = mG
	Fn9162(m, b+7408, b+288, 264992, 3039936)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	goto bj
a6:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = 4607182418800017408
	bt = 1
	goto a7
I:
	mT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[361]))) = mT
	mU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[362]))) = mU
	mV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = mV
	mW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = mW
	Fn9558(m, b+8208, b+6240, b+6224)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	goto a8
H:
	nf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[365]))) = nf
	ng = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366]))) = ng
	Fn10155(m, b+8256, b+6000, 45304, 3040656, 1)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	nh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[367]))) = nh
	ni = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[368]))) = ni
	Fn10155(m, b+8240, b+5984, 245536, 3040728, 1)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	nj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[369]))) = nj
	nk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[370]))) = nk
	Fn10157(m, b+8224, b+5968, 125312, 3040800)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	nl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	if nl != 1 {
		goto bC
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = 1
	vs = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = base.F64_add(vs, float64(1))
bD:
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	if g0 != 195 {
		goto h
	}
	no = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	if no != 1 {
		goto h
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if base.F64_ge(a3, float64(0)) == 0 {
		goto h
	}
	g1 = 0
	g2 = *(*int32)(unsafe.Add(a, _consts[55]))
	vt = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	bu = g2 + base.I32_trunc_sat_f64_u(vt)
	g3 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if base.F64_lt(a3, base.F64_convert_i32_s(g3)) == g1 {
		goto h
	}
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(bu+base.I32_trunc_sat_f64_u(a3))+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = base.F64_convert_i32_u(g4)
bE:
	dn = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[371]))) = dn
	nt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[372]))) = nt
	nu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[373]))) = nu
	do = 4638426141214900224
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[374]))) = do
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[375]))) = do
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[376]))) = dn
	g6 = Fn10154(m, b+5888, b+5872)
	a = m.M
	if g6 == 0 {
		goto d
	}
	nv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = nv
	nw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = nw
	nx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[377]))) = nx
	ny = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[378]))) = ny
	Fn10155(m, b+7408, b+5856, 244760, 3040872, 1)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ad
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[379]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[380]))) = E
	dp = 4688302050235121664
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[381]))) = dp
	dq = 4688302737429889024
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[382]))) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[383]))) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[384]))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ac
	nz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[385]))) = nz
	nA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[386]))) = nA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[387]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[388]))) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[389]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[390]))) = dq
	Fn9876(m, b+7200, b+5840, b+5824, b+5808, b+5792)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	nB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[391])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[392]))) = nB
	nC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[393])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[394]))) = nC
	g9 = Fn10129(m, b+5776, 265392, 3)
	a = m.M
	if g9 == 0 {
		goto aw
	}
	nD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[395]))) = nD
	nE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[396]))) = nE
	Fn10155(m, b+7408, b+5760, 245536, 3041232, 1)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = dr
	nF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = nF
	if base.I32_wrap_i64(dr) == 0 {
		goto av
	}
	ds = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[397]))) = ds
	nG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[398]))) = nG
	nH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[399]))) = nH
	dt = 4683347788279316480
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[400]))) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[401]))) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[402]))) = ds
	Fn9303(m, b+8032, b+5744, b+5728, 1558171334)
	a = m.M
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	nI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	if nI != 1 {
		goto bF
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[403]))) = 1
	vu = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[404]))) = base.F64_add(vu, float64(2))
bG:
	nL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[405]))) = nL
	nM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[406]))) = nM
	nN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[404])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[407]))) = nN
	nO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[408]))) = nO
	Fn9166(m, b+7408, b+5680, 125312, b+5664, 3041304, 1)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	nP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = nP
	nQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = nQ
	nR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = nR
	nS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = nS
	nT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[409]))) = nT
	nU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[410]))) = nU
	Fn10155(m, b+7408, b+5648, 264992, 3041376, 1)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = af
	dw = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[411]))) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = af
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ae
	dx = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[412]))) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[413]))) = af
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[414]))) = ae
	nV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	nW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[415]))) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[416]))) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[417]))) = nW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[418]))) = nV
	Fn9870(m, b+7408, b+5632, b+5616, b+5600)
	a = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	goto b
a4:
	if dk == 0 {
		goto d
	}
	nd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[242])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[419]))) = nd
	ne = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[243])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[420]))) = ne
	gV = Fn10003(m, b+6016)
	a = m.M
	if gV == 0 {
		goto d
	}
	goto H
bC:
	dl = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[421]))) = dl
	nm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[422]))) = nm
	nn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[423]))) = nn
	dm = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[424]))) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[425]))) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[426]))) = dl
	Fn9558(m, b+8208, b+5952, b+5936)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	goto bD
h:
	np = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[427]))) = np
	nq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[428]))) = nq
	nr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429]))) = nr
	ns = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[430]))) = ns
	Fn9869(m, b+8192, b+5920, b+5904)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	goto bE
bF:
	du = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[431]))) = du
	nJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432]))) = nJ
	nK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[433]))) = nK
	dv = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434]))) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435]))) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[436]))) = du
	Fn9558(m, b+7120, b+5712, b+5696)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	goto bG
a0:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = 4607182418800017408
	bv = 1
	goto a1
G:
	n5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[437]))) = n5
	n6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[438]))) = n6
	n7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[439]))) = n7
	n8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[440]))) = n8
	Fn9558(m, b+8208, b+5120, b+5104)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	goto a2
F:
	or = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[441]))) = or
	os = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[442]))) = os
	Fn10155(m, b+8256, b+4880, 45304, 3042096, 1)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	ot = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[443]))) = ot
	ou = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[444]))) = ou
	Fn10155(m, b+8240, b+4864, 245536, 3042168, 1)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	ov = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[445]))) = ov
	ow = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[446]))) = ow
	Fn10157(m, b+8224, b+4848, 125312, 3042240)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	ox = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	if ox != 1 {
		goto bH
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = 1
	vx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = base.F64_add(vx, float64(1))
bI:
	hw = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	if hw != 195 {
		goto i
	}
	oA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	if oA != 1 {
		goto i
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if base.F64_ge(a4, float64(0)) == 0 {
		goto i
	}
	hx = 0
	hy = *(*int32)(unsafe.Add(a, _consts[55]))
	vy = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	bw = hy + base.I32_trunc_sat_f64_u(vy)
	hz = *(*int32)(unsafe.Add(a, uint32(bw)))
	if base.F64_lt(a4, base.F64_convert_i32_s(hz)) == hx {
		goto i
	}
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(bw+base.I32_trunc_sat_f64_u(a4))+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = base.F64_convert_i32_u(hA)
bJ:
	dK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[447]))) = dK
	oF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[448]))) = oF
	oG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[449]))) = oG
	dL = 4638426141214900224
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[450]))) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[451]))) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[452]))) = dK
	hC = Fn10154(m, b+4768, b+4752)
	a = m.M
	if hC == 0 {
		goto e
	}
	oH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = oH
	oI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = oI
	oJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[453]))) = oJ
	oK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[454]))) = oK
	Fn10155(m, b+7408, b+4736, 244760, 3042312, 1)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = am
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[455]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[456]))) = F
	dM = 4688302050235121664
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[457]))) = dM
	dN = 4688302737429889024
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[458]))) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[459]))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[460]))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = al
	oL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[461]))) = oL
	oM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[462]))) = oM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[463]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[464]))) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[465]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[466]))) = dN
	Fn9876(m, b+6944, b+4720, b+4704, b+4688, b+4672)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	oN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[467])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[468]))) = oN
	oO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[469])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[470]))) = oO
	hF = Fn10129(m, b+4656, 265392, 3)
	a = m.M
	if hF == 0 {
		goto at
	}
	oP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[471]))) = oP
	oQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[472]))) = oQ
	Fn10155(m, b+7408, b+4640, 245536, 3042672, 1)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	dO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = dO
	oR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = oR
	if base.I32_wrap_i64(dO) == 0 {
		goto as
	}
	dP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[473]))) = dP
	oS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[474]))) = oS
	oT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[475]))) = oT
	dQ = 4683347788279316480
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[476]))) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[477]))) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[478]))) = dP
	Fn9303(m, b+8032, b+4624, b+4608, 1558171334)
	a = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	oU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	if oU != 1 {
		goto bK
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[479]))) = 1
	vz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[480]))) = base.F64_add(vz, float64(2))
bL:
	oX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[481]))) = oX
	oY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[482]))) = oY
	oZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[480])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[483]))) = oZ
	o0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[479])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[484]))) = o0
	Fn9166(m, b+7408, b+4560, 125312, b+4544, 3042744, 1)
	a = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	o1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o1
	o2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = o2
	o3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o3
	o4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o4
	o5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[485]))) = o5
	o6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[486]))) = o6
	Fn10155(m, b+7408, b+4528, 264992, 3042816, 1)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ao
	dT = 4618441417868443648
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[487]))) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = an
	dU = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[488]))) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[489]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[490]))) = an
	o7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	o8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[491]))) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[492]))) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[493]))) = o8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[494]))) = o7
	Fn9870(m, b+7408, b+4512, b+4496, b+4480)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	goto b
aY:
	if dH == 0 {
		goto e
	}
	op = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[495]))) = op
	oq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[207])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[496]))) = oq
	hr = Fn10003(m, b+4896)
	a = m.M
	if hr == 0 {
		goto e
	}
	goto F
bH:
	dI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[497]))) = dI
	oy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[498]))) = oy
	oz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499]))) = oz
	dJ = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[500]))) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[501]))) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = dI
	Fn9558(m, b+8208, b+4832, b+4816)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	goto bI
i:
	oB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = oB
	oC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = oC
	oD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = oD
	oE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = oE
	Fn9869(m, b+8192, b+4800, b+4784)
	a = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	goto bJ
bK:
	dR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = dR
	oV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = oV
	oW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = oW
	dS = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[511]))) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[512]))) = dR
	Fn9558(m, b+6864, b+4592, b+4576)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	goto bL
aU:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = 4607182418800017408
	bx = 1
	goto aV
E:
	ph = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = ph
	pi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = pi
	pj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = pj
	pk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = pk
	Fn9558(m, b+8208, b+4000, b+3984)
	a = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	goto aW
D:
	pD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = pD
	pE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = pE
	Fn10155(m, b+8256, b+3760, 45304, 3043536, 1)
	a = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	pF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = pF
	pG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = pG
	Fn10155(m, b+8240, b+3744, 245536, 3043608, 1)
	a = m.M
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	pH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = pH
	pI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = pI
	Fn10157(m, b+8224, b+3728, 125312, 3043680)
	a = m.M
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	pJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	if pJ != 1 {
		goto bM
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = 1
	vC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = base.F64_add(vC, float64(1))
bN:
	h2 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	if h2 != 195 {
		goto j
	}
	pM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	if pM != 1 {
		goto j
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if base.F64_ge(a5, float64(0)) == 0 {
		goto j
	}
	h3 = 0
	h4 = *(*int32)(unsafe.Add(a, _consts[55]))
	vD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	by = h4 + base.I32_trunc_sat_f64_u(vD)
	h5 = *(*int32)(unsafe.Add(a, uint32(by)))
	if base.F64_lt(a5, base.F64_convert_i32_s(h5)) == h3 {
		goto j
	}
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(by+base.I32_trunc_sat_f64_u(a5))+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = base.F64_convert_i32_u(h6)
bO:
	d7 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[513]))) = d7
	pR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = pR
	pS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = pS
	d8 = 4633359591634108416
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[514]))) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = d7
	h8 = Fn10154(m, b+3648, b+3632)
	a = m.M
	if h8 == 0 {
		goto f
	}
	pT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = pT
	pU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = pU
	pV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = pV
	pW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = pW
	Fn10155(m, b+7408, b+3616, 265416, 3043752, 1)
	a = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = av
	d9 = 4624633867356078080
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[515]))) = d9
	G = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[516]))) = G
	ea = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517]))) = ea
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = av
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = av
	pX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = pX
	pY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = pY
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = ea
	Fn9876(m, b+7408, b+3600, b+3584, b+3568, b+3552)
	a = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	goto b
aS:
	if d4 == 0 {
		goto f
	}
	pB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[190])))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = pB
	pC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = pC
	hX = Fn10003(m, b+3776)
	a = m.M
	if hX == 0 {
		goto f
	}
	goto D
bM:
	d5 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[519]))) = d5
	pK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = pK
	pL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = pL
	d6 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[520]))) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = d5
	Fn9558(m, b+8208, b+3712, b+3696)
	a = m.M
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	goto bN
j:
	pN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = pN
	pO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = pO
	pP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = pP
	pQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = pQ
	Fn9869(m, b+8192, b+3680, b+3664)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	goto bO
aL:
	ed = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[521]))) = ed
	qa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = qa
	qb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = qb
	ee = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[522]))) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = ed
	Fn9558(m, b+8256, b+3104, b+3088)
	a = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	goto aM
g:
	qd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = qd
	qe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = qe
	qf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = qf
	qg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = qg
	Fn9869(m, b+8240, b+3072, b+3056)
	a = m.M
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	goto aN
aP:
	el = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[523]))) = el
	qr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = qr
	qs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = qs
	em = 4637511347540590592
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[524]))) = em
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = em
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = el
	is = Fn10154(m, b+2912, b+2896)
	a = m.M
	if is != 0 {
		goto bP
	}
	en = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[525]))) = en
	qt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = qt
	qu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = qu
	eo = 4635259547726905344
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[526]))) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = en
	it = Fn10154(m, b+2880, b+2864)
	a = m.M
	if it == 0 {
		goto bQ
	}
bP:
	qv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = qv
	qw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = qw
	qx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = qx
	qy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = qy
	Fn10155(m, b+7408, b+2848, 265832, 3044544, 1)
	a = m.M
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = az
	ep = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[527]))) = ep
	eq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[528]))) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = az
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = ay
	qz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = qz
	qA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = qA
	Fn9870(m, b+7408, b+2832, b+2816, b+2800)
	a = m.M
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	goto b
bQ:
	er = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[529]))) = er
	qB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = qB
	qC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = qC
	es = 4636596553866280960
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[530]))) = es
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = er
	iw = Fn10154(m, b+2784, b+2768)
	a = m.M
	if iw != 0 {
		goto bR
	}
	et = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[531]))) = et
	qD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = qD
	qE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = qE
	eu = 4634344754052595712
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[532]))) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = et
	ix = Fn10154(m, b+2752, b+2736)
	a = m.M
	if ix == 0 {
		goto c
	}
bR:
	qF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = qF
	qG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = qG
	qH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = qH
	qI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = qI
	Fn10155(m, b+7408, b+2720, 265832, 3044616, 1)
	a = m.M
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aB
	ev = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[533]))) = ev
	ew = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[534]))) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = aA
	qJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = qJ
	qK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = qK
	Fn9870(m, b+7408, b+2704, b+2688, b+2672)
	a = m.M
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	goto b
x:
	sg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = sg
	sh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = sh
	si = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = si
	sj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = sj
	Fn10155(m, b+8256, b+928, 265872, 3045696, 1)
	a = m.M
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
	eD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = eD
	sk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = sk
	sl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = sl
	sm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = sm
	sn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = sn
	Fn9870(m, b+7408, b+912, b+896, b+880)
	a = m.M
	i3 = m.ExcPending
	if i3 != 0 {
		goto a
	}
	goto b
aC:
	if eC == 0 {
		goto l
	}
	se = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = se
	sf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = sf
	i1 = Fn10003(m, b+944)
	a = m.M
	if i1 == 0 {
		goto l
	}
	goto x
ap:
	*(*uint16)(unsafe.Add(a, uint32(z)+6)) = uint16(bD)
	goto aq
al:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = 4607182418800017408
	bE = 1
	goto am
w:
	tS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = tS
	tT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = tT
	tU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = tU
	tV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = tV
	Fn9558(m, b+8112, b+3472, b+3456)
	a = m.M
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	goto an
ao:
	Fn10017(m, 42, 96824)
	a = m.M
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = 4607182418800017408
	bF = 1
	goto ai
v:
	uc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[535]))) = uc
	ud = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[536]))) = ud
	ue = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[537]))) = ue
	uf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[538]))) = uf
	Fn9558(m, b+8112, b+4224, b+4208)
	a = m.M
	jT = m.ExcPending
	if jT != 0 {
		goto a
	}
	goto aj
ak:
	Fn10017(m, 42, 96824)
	a = m.M
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = 4607182418800017408
	bG = 1
	goto ae
u:
	uw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[539]))) = uw
	ux = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[540]))) = ux
	uy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[541]))) = uy
	uz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = uz
	Fn9558(m, b+8112, b+5344, b+5328)
	a = m.M
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
	goto af
ag:
	Fn10017(m, 42, 96824)
	a = m.M
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	A = base.I32_trunc_sat_f64_u(vS)
	goto T
q:
	uM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = uM
	uN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = uN
	Fn9162(m, b+7408, b+608, 245536, 3040008)
	a = m.M
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
	goto V
W:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = 4607182418800017408
	bL = 1
	goto X
r:
	uW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = uW
	uX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = uX
	uY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = uY
	uZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = uZ
	Fn9558(m, b+8208, b+544, b+528)
	a = m.M
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	goto Y
aa:
	C = base.I32_trunc_sat_f64_u(vW)
	goto ab
s:
	u8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = u8
	u9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = u9
	Fn9162(m, b+7408, b+480, 264992, 3040224)
	a = m.M
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	goto t
	goto t
}
func Fn5129(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var eQ, b, eR, eS, c, f, e, a3, n, eT, o, W, eU, a4, a5, a6 int32
	var eV, eW, eX, eY, eZ, e0, e1, a7, p, e2, q, X, e3, a8, a9, ba int32
	var e4, e5, e6, bb, r, e7, s, Y, e8, bc, bd, be, e9, fa, fb, fc int32
	var fd, fe, ff, bf, t, fg, u, Z, fh, bg, bh, bi, fi, fj, fk, fl int32
	var fm, fn, aa, fo, bj, fp, bk, fq, bl, ab, fr, fs, ft, bm, bn, fu int32
	var bo, ac, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, bp, bq int32
	var fH, fI, fJ, fK, fL, fM, br, v, fN, w, ad, fO, bs, bt, bu, fP int32
	var bv, ae, fQ, fR, bw, x, fS, y, af, fT, bx, by, bz, fU, fV, fW int32
	var ag, z, fX, A, ah, fY, bA, bB, bC, fZ, bD, f0, f1, f2, f3, f4 int32
	var f5, f6, bE, B, f7, C, ai, f8, bF, bG, bH, f9, ga, gb, bI, bJ int32
	var bK, gc, gd, bL, D, ge, E, aj, gf, bM, bN, bO, gg, gh, gi, gj int32
	var gk, gl, gm, gn, gp, bP, i, gq, F, ak, gr, bQ, bR, bS, bT, gs int32
	var al, gt, bU, G, gu, H, am, gv, bV, bW, bX, gw, gx, gy, gz, gA int32
	var gB, gC, gD, gE, gF, gG, gH, an, gI, bY, I, gJ, J, ao, gK, bZ int32
	var b0, b1, gL, gM, gN, gO, b2, K, gP, L, ap, gQ, b3, b4, b5, gR int32
	var gS, gT, aq, gU, b6, N, gV, O, ar, gW, b7, b8, b9, gX, gY, gZ int32
	var g0, g1, g2, g3, g4, g5, g6, ca, j, g7, P, as, g8, cb, cc, cd int32
	var ce, g9, ha, hb, hc, hd, he, hf, cf, k, hg, Q, at, hh, cg, ch int32
	var ci, cj, hi, au, hj, ck, R, hk, S, av, hl, cl, cm, cn, hm, hn int32
	var ho, hp, hq, hr, hs, ht, co, l, hu, T, aw, hv, cp, cq, cr, cs int32
	var hw, hx, hy, hz, hA, hB, hC, hD, hE int32
	var d, ct, cu, cv, g, hF, hG, hH, hI, hJ, hK, ax, ay, cw, cx, hL int64
	var hM, cy, hN, hO, cz, cA, hP, hQ, cB, hR, hS, cC, cD, hT, hU, cE int64
	var hV, hW, hX, hY, hZ, h0, cF, cG, h1, h2, h3, h4, h5, h6, h7, h8 int64
	var h9, ia, ib, ic, cH, id, ie, ig, ih, ii, ij, ik, il, im, cI, in int64
	var io, ip, iq, cJ, cK, ir, is, it, iu, az, iv, iw, ix, aA, cL, cM int64
	var iy, iz, aB, iA, cN, cO, iB, iC, iD, iE, iF, iG, iH, iI, iJ, iK int64
	var U, cP, iL, cQ, cR, iM, iN, iO, iP, iQ, iR, iS, iT, cS, iU, cT int64
	var iV, iW, iX, iY, iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, ja int64
	var jb, jc, jd, je, jf, jg, cU, jh, ji, cV, jj, jk, cW, cX, jl, jm int64
	var cY, jn, jo, cZ, jp, jq, jr, c0, c1, js, jt, ju, jv, c2, c3, jw int64
	var jx, jy, jz, jA, jB, c4, jC, jD, jE, jF, jG, jH, jI, jJ, aC, jK int64
	var c5, jL, jM, jN, jO, jP, jQ, jR, jS, jT, jU, jV, jW, c6, c7, jX int64
	var jY, jZ, j0, j1, j2, j3, j4, j5, j6, j7, j8, c8, c9, da, j9, ka int64
	var kb, kc, kd, ke, kf, db, kg, kh, ki, kj, aD, kk, kl, km, kn, ko int64
	var aE, kp, kq, kr, ks, kt, ku, kv, aF, kw, dc, dd, kx, ky, kz, kA int64
	var kB, kC, kD, kE, aG, kF, kG, kH, kI, kJ, kK, kL, kM, kN, de, df int64
	var kO, kP, kQ, kR, kS, kT, kU, kV, kW, kX, kY, kZ, k0, k1, dg, k2 int64
	var k3, k4, k5, aH, k6, k7, k8, k9, la, lb, lc, ld, dh, le, lf, lg int64
	var lh, li, lj, lk, ll, lm, ln, lo, lp, lq, lr, aI, aJ, di, ls, lt int64
	var lu, lv, lw, dj, dk, lx, ly, dl, dm, lz, lA, lB, lC, lD, lE, aK int64
	var lF, lG, lH, lI, lJ, aL, lK, lL, lM, lN, lO, lP, lQ, lR, lS, lT int64
	var lU, aM, aN, dn, lV, lW, lX, lY, lZ, do, dp, dq, l5, l6, l7, l8 int64
	var l9, ma, mb, mc, aO, aP, dr, ds, md, me, dt, mf, mg, du, mh, mi int64
	var mj, mk, ml, mm, mn, dv, dw, dx, mo, mp, mq, mr, ms, mt, mu, mv int64
	var mw, aQ, mx, my, mz, mA, mB, dy, dz, dA, mC, mD, aR, mE, mF, mG int64
	var mH, mI, mJ, mK, mL, mM, mN, dB, mO, mP, mQ, mR, mS, mT, mU, mV int64
	var dC, dD, mW, mX, aS, mY, mZ, m0, m1, m2, m3, m4, m5, dE, m6, m7 int64
	var m8, m9, na, nb, nc, nd, ne, nf, ng, nh, ni, nj, aT, aU, dF, nk int64
	var nl, nm, nn, no, dG, dH, dI, np, nq, aV, nr, ns, nt, nu, nv, nw int64
	var nx, ny, nz, nA, dJ, nB, nC, nD, nE, nF, nG, nH, nI, dK, dL, dM int64
	var dN, nJ, nK, dO, dP, aW, nL, nM, nN, nO, nP, nQ, nR, aX, nS, nT int64
	var nU, dQ, dR, nV, nW, dS, dT, nX, nY, nZ, n0 int64
	var n1, n2, n3, n4, n5, dU, dV, dW, dX, dY, dZ, n6, n7, n8, n9, d0 float64
	var d1, oa, ob, oc, od, oe, V, of, d2, d3, og, d4, oh, oi, d5, d6 float64
	var d7, d8, oj, d9, ea, ok, ol, eb, ec, om, on, oo, op, ed, ee, ef float64
	var eg, eh, ei, oq, or, os, h, ej, aY, ek, el, aZ, em, en, eo, ot float64
	var ou, ep, eq, er, es, ov, ow, a0, et, ox, oy, oz, eu, ev, ew, ex float64
	var a1, ey, oA, oB, oC, ez, eA, oD, oE, eB, eC, oF, oG, eD, eE, oH float64
	var eF, eG, oI, oJ, eH, eI, oK, oL, a2, eJ, oM, oN, oO, oP, eK, eL float64
	var oQ, oR, oS, eM, eN, eO, eP, oT float64
	eQ = m.G0
	b = eQ - 5200
	m.G0 = b
	if 33030144 <= uint32(b+3136) {
		goto A
	}
	eR = *(*int32)(unsafe.Add(a, _consts[54]))
	if uint32(eR-(b+3136)) < 131073 {
		goto A
	}
	Fn8678(m, b+3136)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
A:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = d
	c = *(*int32)(unsafe.Add(a, _consts[55]))
	f = Fn10114(m, l1, 4)
	a = m.M
	e = c + f
	n1 = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = n1
	ct = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+64)) = uint8(ct)
	if uint32(base.I32_wrap_i64(ct)) < 3 {
		goto au
	}
	Fn10056(m, f)
	a = m.M
au:
	n2 = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = n2
	cu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(cu)
	if uint32(base.I32_wrap_i64(cu)) < 3 {
		goto av
	}
	Fn10056(m, f)
	a = m.M
av:
	n3 = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = n3
	cv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(cv)
	if uint32(base.I32_wrap_i64(cv)) < 3 {
		goto aw
	}
	Fn10056(m, f)
	a = m.M
aw:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = g
	hF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = hG
	a3 = 0
	n4 = *(*float64)(unsafe.Add(a, uint32(l2)))
	hH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hH == 7 {
		goto ax
	}
	n = a3
ay:
	if n == 0 {
		o = a3
		goto az
	}
	eT = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = eT
az:
	if o == 0 {
		goto B
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[543])))
	if int32(uint32(W)>>16) != o {
		goto B
	}
	eU = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	a4 = c + eU
	a5 = W & 65535
	a6 = a5 << 3
	hI = int64(*(*uint8)(unsafe.Add(a, uint32(a4+a5+a6&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208]))) = hI
	n5 = *(*float64)(unsafe.Add(a, uint32(a4+a6+W&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[209]))) = n5
aA:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = ax
	cw = 4688570056194392064
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = cw
	cx = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = ax
	hL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	hM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = hM
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = hL
	Fn9870(m, b+2864, b+2608, b+2592, b+2576)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	if 1 < uint64(cy+-1) {
		goto aB
	}
	dU = *(*float64)(unsafe.Add(a, uint32(b)+2864))
	dV = float64(0)
	if base.F64_gt(dU, dV)|base.F64_lt(dU, dV) == 1 {
		goto C
	}
b:
	cU = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	if cU == 0 {
		goto i
	}
	if cU != 7 {
		goto aC
	}
	oi = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	if base.I32_trunc_sat_f64_u(oi) == 0 {
		goto i
	}
aC:
	jh = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = ji
	Fn10157(m, b+3072, b+1856, 268376, 3601176)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	if 1 < uint64(cV+-1) {
		goto aD
	}
	d5 = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	d6 = float64(0)
	if base.F64_gt(d5, d6)|base.F64_lt(d5, d6) != 1 {
		goto i
	}
m:
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	if 1 < uint64(c4+-1) {
		goto aE
	}
	d9 = *(*float64)(unsafe.Add(a, uint32(b)+3120))
	ea = float64(0)
	if base.F64_gt(d9, ea)|base.F64_lt(d9, ea) == 1 {
		goto D
	}
f:
	bw = 0
	om = *(*float64)(unsafe.Add(a, uint32(l2)))
	jT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if jT == 7 {
		goto aF
	}
	x = bw
aG:
	if x == 0 {
		y = bw
		goto aH
	}
	fS = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	y = fS
aH:
	if y == 0 {
		goto E
	}
	af = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[544])))
	if int32(uint32(af)>>16) != y {
		goto E
	}
	fT = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	bx = c + fT
	by = af & 65535
	bz = by << 3
	jU = int64(*(*uint8)(unsafe.Add(a, uint32(bx+by+bz&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208]))) = jU
	on = *(*float64)(unsafe.Add(a, uint32(bx+bz+af&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[209]))) = on
aI:
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = c6
	Fn10157(m, b+3056, b+1664, 216864, 3601464)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	jX = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = j0
	Fn9881(m, b+5184, b+1648, b+1632)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = j2
g:
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+48)) = uint8(ag)
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 0
	j3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = j4
	oo = *(*float64)(unsafe.Add(a, uint32(l2)))
	j5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if j5 == 7 {
		goto aJ
	}
	z = ag
aK:
	if z == 0 {
		A = ag
		goto aL
	}
	fX = int32(*(*uint16)(unsafe.Add(a, uint32(c+z)+6)))
	A = fX
aL:
	if A == 0 {
		goto F
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c+A<<2&28)+uint32(_consts[545])))
	if int32(uint32(ah)>>16) != A {
		goto F
	}
	fY = *(*int32)(unsafe.Add(a, uint32(c+z)+12))
	bA = c + fY
	bB = ah & 65535
	bC = bB << 3
	j6 = int64(*(*uint8)(unsafe.Add(a, uint32(bA+bB+bC&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208]))) = j6
	op = *(*float64)(unsafe.Add(a, uint32(bA+bC+ah&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[209]))) = op
aM:
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = c8
	bD = *(*int32)(unsafe.Add(a, _consts[546]))
	f0 = Fn10113(m, bD+2405, f)
	a = m.M
	da = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = da
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = j9
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = base.F64_convert_i32_u(f0)
	ka = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	kc = *(*int64)(unsafe.Add(a, uint32(l2)))
	kd = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = ke
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = da
	kf = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = kf
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = kc
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = kb
	Fn9876(m, b+2896, b+1600, b+1584, b+1568, b+1552)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	if 1 < uint64(db+-1) {
		goto aN
	}
	ed = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	ee = float64(0)
	if base.F64_gt(ed, ee)|base.F64_lt(ed, ee) == 1 {
		goto G
	}
c:
	kD = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = kE
	Fn10157(m, b+5184, b+1360, 268376, 3603480)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = aG
	kF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = kF
	if 1 < uint64(aG+-1) {
		goto aO
	}
	en = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	eo = float64(0)
	if base.F64_gt(en, eo)|base.F64_lt(en, eo) == 1 {
		goto H
	}
j:
	lD = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = lE
	Fn10157(m, b+5184, b+992, 268376, 3604200)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = aK
	lF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = lF
	if 1 < uint64(aK+-1) {
		goto aP
	}
	eu = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	ev = float64(0)
	if base.F64_gt(eu, ev)|base.F64_lt(eu, ev) != 1 {
		goto n
	}
o:
	dq = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	if 1 < uint64(dq+-1) {
		goto aQ
	}
	ez = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	eA = float64(0)
	if base.F64_gt(ez, eA)|base.F64_lt(ez, eA) != 1 {
		goto p
	}
q:
	dA = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	if dA == 0 {
		goto l
	}
	if dA != 7 {
		goto aR
	}
	oH = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	if base.I32_trunc_sat_f64_u(oH) == 0 {
		goto l
	}
aR:
	mC = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = mC
	mD = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = mD
	Fn10157(m, b+5184, b+704, 214592, 3604848)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = aR
	mE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = mE
	if 1 < uint64(aR+-1) {
		goto aS
	}
	eF = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	eG = float64(0)
	if base.F64_gt(eF, eG)|base.F64_lt(eF, eG) == 1 {
		goto I
	}
l:
	mW = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = mW
	mX = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = mX
	Fn10157(m, b+5184, b+608, 214592, 3605136)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = aS
	mY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = mY
	if 1 < uint64(aS+-1) {
		goto aT
	}
	eH = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	eI = float64(0)
	if base.F64_gt(eH, eI)|base.F64_lt(eH, eI) == 1 {
		goto J
	}
K:
	dI = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	if dI == 0 {
		goto k
	}
	if dI != 7 {
		goto aU
	}
	oP = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	if base.I32_trunc_sat_f64_u(oP) == 0 {
		goto k
	}
aU:
	np = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = np
	nq = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = nq
	Fn10157(m, b+5184, b+432, 214592, 3605496)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = aV
	nr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = nr
	if 1 < uint64(aV+-1) {
		goto aV
	}
	eK = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	eL = float64(0)
	if base.F64_gt(eK, eL)|base.F64_lt(eK, eL) != 1 {
		goto k
	}
aW:
	nu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = nu
	nv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = nv
	nw = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = nw
	nx = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = nx
	Fn10157(m, b+5184, b+400, 268424, 3605568)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	ny = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = ny
	nz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = nz
	ht = *(*int32)(unsafe.Add(a, uint32(b)+3080))
	if ht == 0 {
		goto aX
	}
	co = 0
	oQ = *(*float64)(unsafe.Add(a, uint32(l2)))
	nA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if nA == 7 {
		goto aY
	}
	l = co
aZ:
	if l == 0 {
		T = co
		goto a0
	}
	hu = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	T = hu
a0:
	if T == 0 {
		goto L
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c+T<<2&28)+uint32(_consts[547])))
	if int32(uint32(aw)>>16) != T {
		goto L
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	hv = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	cp = c + hv
	cq = aw & 65535
	cr = 3
	cs = cq << (uint(cr) % 32)
	oR = *(*float64)(unsafe.Add(a, uint32(b)+3056))
	*(*float64)(unsafe.Add(a, uint32(cp+cs+aw&65528)+8)) = oR
	*(*uint8)(unsafe.Add(a, uint32(cp+cq+cs&524224))) = uint8(dJ)
	if uint32(base.I32_wrap_i64(dJ)) < uint32(cr) {
		goto M
	}
	Fn10056(m, l)
	a = m.M
M:
	nF = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = nF
	nG = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = nG
	nH = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = nH
	nI = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = nI
	Fn10157(m, b+5184, b+352, 214592, 3605712)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	dK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = dL
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dK
	*(*int64)(unsafe.Add(a, uint32(l0))) = dL
d:
	m.G0 = b + 5200
	return
a:
	return
ax:
	n = base.I32_trunc_sat_f64_u(n4)
	goto ay
B:
	hJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = hK
	Fn9162(m, b+5184, b+2624, 245184, 3600312)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	goto aA
N:
	Fn10017(m, 42, 96968)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	cz = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = cz
	cA = 4639270566145032192
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = cA
	hP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = hQ
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = cz
	Fn9906(m, b+2832, b+2544, b+2528)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	if 1 < uint64(cB+-1) {
		goto a1
	}
	dW = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	dX = float64(0)
	if base.F64_gt(dW, dX)|base.F64_lt(dW, dX) != 1 {
		goto r
	}
s:
	a7 = 0
	n6 = *(*float64)(unsafe.Add(a, uint32(l2)))
	hX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hX == 7 {
		goto a2
	}
	p = a7
a3:
	if p == 0 {
		q = a7
		goto a4
	}
	e2 = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = e2
a4:
	if q == 0 {
		goto O
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[548])))
	if int32(uint32(X)>>16) != q {
		goto O
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	a8 = c + e3
	a9 = X & 65535
	ba = a9 << 3
	hY = int64(*(*uint8)(unsafe.Add(a, uint32(a8+a9+ba&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208]))) = hY
	n7 = *(*float64)(unsafe.Add(a, uint32(a8+ba+X&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[209]))) = n7
a5:
	cF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = cF
	Fn10157(m, b+3008, b+2432, 216864, 3600456)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = h4
	Fn9881(m, b+3120, b+2416, b+2400)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	h5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = h6
	bb = 0
	n8 = *(*float64)(unsafe.Add(a, uint32(l2)))
	h7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if h7 == 7 {
		goto a6
	}
	r = bb
a7:
	if r == 0 {
		s = bb
		goto a8
	}
	e7 = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = e7
a8:
	if s == 0 {
		goto P
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[549])))
	if int32(uint32(Y)>>16) != s {
		goto P
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	bc = c + e8
	bd = Y & 65535
	be = bd << 3
	h8 = int64(*(*uint8)(unsafe.Add(a, uint32(bc+bd+be&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208]))) = h8
	n9 = *(*float64)(unsafe.Add(a, uint32(bc+be+Y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[209]))) = n9
a9:
	ib = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = ic
	fa = *(*int32)(unsafe.Add(a, _consts[546]))
	fb = Fn10113(m, fa+2404, f)
	a = m.M
	cH = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = cH
	id = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = id
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = base.F64_convert_i32_u(fb)
	ie = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ih = *(*int64)(unsafe.Add(a, uint32(l2)))
	ii = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = ij
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = cH
	ik = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = ik
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = ih
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = ig
	Fn9876(m, b+3104, b+2368, b+2352, b+2336, b+2320)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	il = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = im
	Fn10157(m, b+3024, b+2304, 268376, 3600672)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	if 1 < uint64(cI+-1) {
		goto ba
	}
	d0 = *(*float64)(unsafe.Add(a, uint32(b)+3024))
	d1 = float64(0)
	if base.F64_gt(d0, d1)|base.F64_lt(d0, d1) != 1 {
		goto t
	}
bb:
	bf = 0
	oa = *(*float64)(unsafe.Add(a, uint32(l2)))
	ir = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ir == 7 {
		goto bc
	}
	t = bf
bd:
	if t == 0 {
		u = bf
		goto be
	}
	fg = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = fg
be:
	if u == 0 {
		goto Q
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[550])))
	if int32(uint32(Z)>>16) != u {
		goto Q
	}
	fh = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	bg = c + fh
	bh = Z & 65535
	bi = bh << 3
	is = int64(*(*uint8)(unsafe.Add(a, uint32(bg+bh+bi&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208]))) = is
	ob = *(*float64)(unsafe.Add(a, uint32(bg+bi+Z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[209]))) = ob
bf:
	az = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = az
	iv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = iv
	if az == 0 {
		goto N
	}
	if az != 7 {
		goto bg
	}
	oc = *(*float64)(unsafe.Add(a, uint32(b)+3024))
	if base.I32_trunc_sat_f64_u(oc) == 0 {
		goto N
	}
bg:
	iw = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = ix
	Fn10157(m, b+5184, b+2256, 263232, 3600888)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = aA
	cL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = cL
	cM = aA & 4294967295
	if cM != 72 {
		goto bh
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = 1
	od = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	fk = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(od))))
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = base.F64_convert_i32_u(fk)
	aa = b + 3024
R:
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = 1
	oe = *(*float64)(unsafe.Add(a, uint32(aa)))
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = base.F64_add(oe, float64(-1))
bi:
	iH = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = iK
	Fn9878(m, b+5184, b+2176, b+2160)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = 37
	U = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = U
	V = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[209])))
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = V
	bj = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = base.F64_convert_i32_u(bj)
	fp = *(*int32)(unsafe.Add(a, uint32(c+bj)))
	bk = c + fp
	cP = int64(*(*uint8)(unsafe.Add(a, uint32(bk)+320)))
	of = *(*float64)(unsafe.Add(a, uint32(bk)+312))
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = of
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = cP
	iL = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = iL
	Fn10157(m, b+2960, b+2144, 245992, 3600960)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	d2 = *(*float64)(unsafe.Add(a, uint32(b)+3024))
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	d3 = *(*float64)(unsafe.Add(a, uint32(b)+2960))
	cR = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	if cR != 1 {
		goto bj
	}
	if cQ != 1 {
		goto h
	}
	if base.F64_ne(d2, d3) != 0 {
		goto h
	}
e:
	if cM != 72 {
		goto bk
	}
	oh = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	fx = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(oh))+12))
	if fx == 0 {
		goto bl
	}
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = i4
	Fn10157(m, b+2944, b+1936, 212544, 3601104)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = i8
	Fn9881(m, b+5184, b+1920, b+1904)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	goto b
aB:
	if cy == 0 {
		goto b
	}
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = hO
	eX = Fn10003(m, b+2560)
	a = m.M
	if eX == 0 {
		goto b
	}
	goto C
r:
	cC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = cC
	cD = 4631811479262199808
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = cD
	hT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = hU
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = cC
	Fn9906(m, b+2800, b+2496, b+2480)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	if 1 < uint64(cE+-1) {
		goto bm
	}
	dY = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	dZ = float64(0)
	if base.F64_gt(dY, dZ)|base.F64_lt(dY, dZ) == 1 {
		goto s
	}
	goto b
a1:
	if cB == 0 {
		goto r
	}
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = hS
	eZ = Fn10003(m, b+2512)
	a = m.M
	if eZ != 0 {
		goto s
	}
	goto r
bm:
	if cE == 0 {
		goto b
	}
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = hW
	e1 = Fn10003(m, b+2464)
	a = m.M
	if e1 == 0 {
		goto b
	}
	goto s
a2:
	p = base.I32_trunc_sat_f64_u(n6)
	goto a3
O:
	hZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = h0
	Fn9162(m, b+5184, b+2448, 245536, 3600384)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	goto a5
a6:
	r = base.I32_trunc_sat_f64_u(n8)
	goto a7
P:
	h9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = ia
	Fn9162(m, b+5184, b+2384, 268336, 3600528)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	goto a9
t:
	ip = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = iq
	Fn10157(m, b+5184, b+1872, 214592, 3600744)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = cK
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cJ
	*(*int64)(unsafe.Add(a, uint32(l0))) = cK
	goto d
ba:
	if cI == 0 {
		goto t
	}
	in = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = io
	fe = Fn10003(m, b+2288)
	a = m.M
	if fe != 0 {
		goto bb
	}
	goto t
bc:
	t = base.I32_trunc_sat_f64_u(oa)
	goto bd
Q:
	it = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = iu
	Fn9162(m, b+5184, b+2272, 245536, 3600816)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	goto bf
bh:
	iy = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = iz
	Fn9872(m, b+5184, b+2240)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = aB
	iA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = iA
	if base.I32_wrap_i64(aB) != 4 {
		goto bn
	}
	cN = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = cN
	cO = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = cO
	iB = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = iC
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = cO
	Fn9070(m, b+5184, 1, b+2208, b+2192)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	iD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = iE
	goto bi
bn:
	if aB == 1 {
		aa = b + 3024
		goto R
	}
	iF = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = iG
	Fn9067(m, b+5184, b+2224)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	aa = b + 5184
	goto R
h:
	ft = *(*int32)(unsafe.Add(a, uint32(e)))
	bm = *(*int32)(unsafe.Add(a, uint32(c+ft)))
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = base.F64_convert_i32_u(bm)
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = 37
	bn = c + bm
	og = *(*float64)(unsafe.Add(a, uint32(bn)+312))
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = og
	cS = int64(*(*uint8)(unsafe.Add(a, uint32(bn)+320)))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = cS
	iU = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = iU
	Fn10157(m, b+2912, b+2064, 246024, 3601032)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[209]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208]))) = U
	cT = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	d4 = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	if U != 1 {
		goto bo
	}
	if cT != 1 {
		goto b
	}
	if base.F64_eq(V, d4) != 0 {
		goto e
	}
	goto b
bj:
	bl = base.I32_wrap_i64(cQ)
	ab = base.I32_wrap_i64(cR)
	if ab&-129 != 67 {
		goto bp
	}
	if bl&-129 == 67 {
		goto bq
	}
bp:
	if ab != bl {
		goto h
	}
	if ab != 4 {
		goto br
	}
	iM = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = iP
	fr = Fn10146(m, b+2128, b+2112)
	a = m.M
	if fr != 0 {
		goto h
	}
	goto e
bq:
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = iT
	fs = Fn10130(m, b+2096, b+2080)
	a = m.M
	if fs != 0 {
		goto e
	}
	goto h
br:
	if base.I32_trunc_sat_f64_u(d2) != base.I32_trunc_sat_f64_u(d3) {
		goto h
	}
	goto e
bo:
	bo = base.I32_wrap_i64(cT)
	ac = base.I32_wrap_i64(U)
	if ac&-129 != 67 {
		goto bs
	}
	if bo&-129 == 67 {
		goto bt
	}
bs:
	if ac != bo {
		goto b
	}
	if ac != 4 {
		goto bu
	}
	iV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = iY
	fv = Fn10146(m, b+2048, b+2032)
	a = m.M
	if fv == 0 {
		goto e
	}
	goto b
bt:
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = i2
	fw = Fn10130(m, b+2016, b+2000)
	a = m.M
	if fw == 0 {
		goto b
	}
	goto e
bu:
	if base.I32_trunc_sat_f64_u(V) == base.I32_trunc_sat_f64_u(d4) {
		goto e
	}
	goto b
bk:
	jb = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = jc
	Fn10157(m, b+2880, b+1984, 212544, 6208872)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	jd = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = jg
	Fn9881(m, b+5184, b+1968, b+1952)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	goto b
bl:
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = ja
	Fn8734(m, b+5184, b+1888)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	goto b
i:
	cW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = cW
	cX = 4631811479262199808
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = cX
	jl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = jm
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = cW
	Fn9906(m, b+2752, b+1824, b+1808)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	cY = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	if 1 < uint64(cY+-1) {
		goto bv
	}
	d7 = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	d8 = float64(0)
	if base.F64_gt(d7, d8)|base.F64_lt(d7, d8) == 1 {
		goto m
	}
S:
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = 37
	bp = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = base.F64_convert_i32_u(bp)
	bq = c + bp
	cZ = int64(*(*uint8)(unsafe.Add(a, uint32(bq)+16)))
	oj = *(*float64)(unsafe.Add(a, uint32(bq)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = oj
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cZ
	jp = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = jp
	Fn10157(m, b+3040, b+128, 376, 3601248)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	jq = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = jr
	Fn8763(m, b+2720, b+112)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	c0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = c0
	c1 = 4688551914252533760
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c0
	js = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = jv
	Fn9218(m, b+5184, b+96, b+80, b+64)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c3
	jw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = jB
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	goto d
aD:
	if cV == 0 {
		goto i
	}
	jj = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = jk
	fE = Fn10003(m, b+1840)
	a = m.M
	if fE != 0 {
		goto m
	}
	goto i
bv:
	if cY == 0 {
		goto S
	}
	jn = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = jo
	fG = Fn10003(m, b+1792)
	a = m.M
	if fG != 0 {
		goto m
	}
	goto S
D:
	jE = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = jF
	br = 0
	ok = *(*float64)(unsafe.Add(a, uint32(l2)))
	jG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if jG == 7 {
		goto bw
	}
	v = br
bx:
	if v == 0 {
		w = br
		goto by
	}
	fN = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = fN
by:
	if w == 0 {
		goto T
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[551])))
	if int32(uint32(ad)>>16) != w {
		goto T
	}
	fO = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	bs = c + fO
	bt = ad & 65535
	bu = bt << 3
	jH = int64(*(*uint8)(unsafe.Add(a, uint32(bs+bt+bu&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208]))) = jH
	ol = *(*float64)(unsafe.Add(a, uint32(bs+bu+ad&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[209]))) = ol
bz:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = aC
	jK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = jK
	eb = *(*float64)(unsafe.Add(a, uint32(b)+3120))
	ec = *(*float64)(unsafe.Add(a, uint32(b)+3056))
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	if c5 != 1 {
		goto bA
	}
	if aC != 1 {
		goto g
	}
	if base.F64_eq(eb, ec) != 0 {
		goto f
	}
	goto g
aE:
	if c4 == 0 {
		goto f
	}
	jC = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = jD
	fM = Fn10003(m, b+1776)
	a = m.M
	if fM == 0 {
		goto f
	}
	goto D
bw:
	v = base.I32_trunc_sat_f64_u(ok)
	goto bx
T:
	jI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = jJ
	Fn9162(m, b+5184, b+1760, 245536, 3601320)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	goto bz
bA:
	bv = base.I32_wrap_i64(aC)
	ae = base.I32_wrap_i64(c5)
	if ae&-129 != 67 {
		goto bB
	}
	if bv&-129 == 67 {
		goto bC
	}
bB:
	if ae != bv {
		goto g
	}
	if ae != 4 {
		goto bD
	}
	jL = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = jO
	fQ = Fn10146(m, b+1744, b+1728)
	a = m.M
	if fQ == 0 {
		goto f
	}
	goto g
bC:
	jP = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = jS
	fR = Fn10130(m, b+1712, b+1696)
	a = m.M
	if fR == 0 {
		goto g
	}
	goto f
bD:
	if base.I32_trunc_sat_f64_u(eb) == base.I32_trunc_sat_f64_u(ec) {
		goto f
	}
	goto g
aF:
	x = base.I32_trunc_sat_f64_u(om)
	goto aG
E:
	jV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = jW
	Fn9162(m, b+5184, b+1680, 245536, 3601392)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	goto aI
aJ:
	z = base.I32_trunc_sat_f64_u(oo)
	goto aK
F:
	j7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = j8
	Fn9162(m, b+5184, b+1616, 268336, 3601536)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	goto aM
u:
	lz = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = lz
	lA = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = lA
	Fn10157(m, b+3040, b+1024, 268376, 3603840)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	lB = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = lB
	lC = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = lC
	Fn10015(m, b+1008)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	Fn10017(m, 42, 96824)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	lx = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ly
	Fn10157(m, b+5184, b+1392, 268376, 3603408)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = dl
	Fn10015(m, b+1376)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	ki = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = kj
	Fn10157(m, b+5184, b+1520, 214592, 3603192)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = aD
	kk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = kk
	if 1 < uint64(aD+-1) {
		goto bG
	}
	ef = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	eg = float64(0)
	if base.F64_gt(ef, eg)|base.F64_lt(ef, eg) == 1 {
		goto U
	}
	goto c
aN:
	if db == 0 {
		goto c
	}
	kg = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = kh
	f2 = Fn10003(m, b+1536)
	a = m.M
	if f2 == 0 {
		goto c
	}
	goto G
U:
	kn = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = ko
	Fn10157(m, b+5184, b+1488, 268376, 3603264)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = aE
	kp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = kp
	if 1 < uint64(aE+-1) {
		goto bH
	}
	eh = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	ei = float64(0)
	if base.F64_gt(eh, ei)|base.F64_lt(eh, ei) == 1 {
		goto V
	}
	goto c
bG:
	if aD == 0 {
		goto c
	}
	kl = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = km
	f4 = Fn10003(m, b+1504)
	a = m.M
	if f4 == 0 {
		goto c
	}
	goto U
V:
	bE = 0
	oq = *(*float64)(unsafe.Add(a, uint32(l2)))
	ks = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ks == 7 {
		goto bI
	}
	B = bE
bJ:
	if B == 0 {
		C = bE
		goto bK
	}
	f7 = int32(*(*uint16)(unsafe.Add(a, uint32(c+B)+6)))
	C = f7
bK:
	if C == 0 {
		goto W
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+C<<2&28)+uint32(_consts[552])))
	if int32(uint32(ai)>>16) != C {
		goto W
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(c+B)+12))
	bF = c + f8
	bG = ai & 65535
	bH = bG << 3
	kt = int64(*(*uint8)(unsafe.Add(a, uint32(bF+bG+bH&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208]))) = kt
	or = *(*float64)(unsafe.Add(a, uint32(bF+bH+ai&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[209]))) = or
bL:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = aF
	kw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = kw
	if base.I32_wrap_i64(aF) != 4 {
		goto bM
	}
	dc = 4656722014701092864
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = dc
	dd = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = dd
	kx = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ky
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = dd
	Fn9070(m, b+5184, 6, b+1424, b+1408)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	kz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = kA
	os = *(*float64)(unsafe.Add(a, uint32(b)+3056))
	aZ = os
bN:
	em = float64(0)
	if base.F64_gt(aZ, em)|base.F64_lt(aZ, em) == 0 {
		goto bF
	}
	goto c
bH:
	if aE == 0 {
		goto c
	}
	kq = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = kr
	f6 = Fn10003(m, b+1472)
	a = m.M
	if f6 == 0 {
		goto c
	}
	goto V
bI:
	B = base.I32_trunc_sat_f64_u(oq)
	goto bJ
W:
	ku = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = kv
	Fn9162(m, b+5184, b+1456, 244056, 3603336)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	goto bL
bM:
	if aF == 1 {
		bI = b + 3072
		goto bO
	}
	kB = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = kC
	Fn9067(m, b+5184, b+1440)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	bI = b + 5184
bO:
	h = *(*float64)(unsafe.Add(a, uint32(bI)))
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto bP
	}
	bK = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
bQ:
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = 1
	el = base.F64_convert_i32_u(bK & 2048)
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = el
	aZ = el
	goto bN
bP:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		bJ = 0
		goto bR
	}
	ej = float64(4.294967296e+09)
	aY = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), ej)), h)
	if base.F64_lt(aY, float64(0)) != 0 {
		goto bS
	}
	ek = aY
bT:
	bJ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ek))
bR:
	bK = bJ
	goto bQ
bS:
	ek = base.F64_add(aY, ej)
	goto bT
H:
	kI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = kJ
	bL = 0
	ot = *(*float64)(unsafe.Add(a, uint32(l2)))
	kK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if kK == 7 {
		goto bU
	}
	D = bL
bV:
	if D == 0 {
		E = bL
		goto bW
	}
	ge = int32(*(*uint16)(unsafe.Add(a, uint32(c+D)+6)))
	E = ge
bW:
	if E == 0 {
		goto X
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+E<<2&28)+uint32(_consts[553])))
	if int32(uint32(aj)>>16) != E {
		goto X
	}
	gf = *(*int32)(unsafe.Add(a, uint32(c+D)+12))
	bM = c + gf
	bN = aj & 65535
	bO = bN << 3
	kL = int64(*(*uint8)(unsafe.Add(a, uint32(bM+bN+bO&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208]))) = kL
	ou = *(*float64)(unsafe.Add(a, uint32(bM+bO+aj&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[209]))) = ou
bX:
	de = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = de
	kO = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = kP
	Fn10157(m, b+5184, b+1312, 268376, 3603624)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = kT
	Fn10157(m, b+2992, b+1296, 128016, 3603696)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	kU = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	kX = *(*int64)(unsafe.Add(a, uint32(l2)))
	kY = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = k1
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = kX
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = kW
	Fn9876(m, b+2672, b+1280, b+1264, b+1248, b+1232)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	dg = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	if 1 < uint64(dg+-1) {
		goto bY
	}
	ep = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	eq = float64(0)
	if base.F64_gt(ep, eq)|base.F64_lt(ep, eq) != 1 {
		goto j
	}
bZ:
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = k4
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = k5
	Fn10157(m, b+5184, b+1200, 214592, 3603768)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = aH
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = k6
	if 1 < uint64(aH+-1) {
		goto b0
	}
	er = *(*float64)(unsafe.Add(a, uint32(b)+3056))
	es = float64(0)
	if base.F64_gt(er, es)|base.F64_lt(er, es) == 1 {
		goto Y
	}
	goto u
aO:
	if aG == 0 {
		goto j
	}
	kG = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = kH
	gd = Fn10003(m, b+1344)
	a = m.M
	if gd == 0 {
		goto j
	}
	goto H
bU:
	D = base.I32_trunc_sat_f64_u(ot)
	goto bV
X:
	kM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = kN
	Fn9162(m, b+5184, b+1328, 308912, 3603552)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	goto bX
bY:
	if dg == 0 {
		goto j
	}
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = k3
	gk = Fn10003(m, b+1216)
	a = m.M
	if gk == 0 {
		goto j
	}
	goto bZ
Y:
	k9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = k9
	la = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = la
	lb = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = lc
	Fn10157(m, b+3040, b+1168, 268424, 3603912)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	gp = *(*int32)(unsafe.Add(a, uint32(b)+3064))
	if gp == 0 {
		goto bE
	}
	bP = 0
	ov = *(*float64)(unsafe.Add(a, uint32(l2)))
	ld = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ld == 7 {
		goto b1
	}
	i = bP
b2:
	if i == 0 {
		F = bP
		goto b3
	}
	gq = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	F = gq
b3:
	if F == 0 {
		goto Z
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c+F<<2&28)+uint32(_consts[554])))
	if int32(uint32(ak)>>16) != F {
		goto Z
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	gr = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	bQ = c + gr
	bR = ak & 65535
	bS = 3
	bT = bR << (uint(bS) % 32)
	ow = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	*(*float64)(unsafe.Add(a, uint32(bQ+bT+ak&65528)+8)) = ow
	*(*uint8)(unsafe.Add(a, uint32(bQ+bR+bT&524224))) = uint8(dh)
	if uint32(base.I32_wrap_i64(dh)) < uint32(bS) {
		goto aa
	}
	Fn10056(m, i)
	a = m.M
aa:
	li = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = lj
	al = int32(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	a0 = *(*float64)(unsafe.Add(a, uint32(e)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[209]))) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208]))) = base.I64_extend_i32_u(al) & 255
	if 1 < uint32((al+-1)&255) {
		goto b4
	}
	et = float64(0)
	if base.F64_gt(a0, et)|base.F64_lt(a0, et) == 1 {
		goto ab
	}
v:
	lv = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = lv
	lw = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = lw
	Fn10157(m, b+5184, b+1040, 214592, 3604128)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = dk
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dj
	*(*int64)(unsafe.Add(a, uint32(l0))) = dk
	goto d
b0:
	if aH == 0 {
		goto u
	}
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = k7
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = k8
	gm = Fn10003(m, b+1184)
	a = m.M
	if gm == 0 {
		goto u
	}
	goto Y
b1:
	i = base.I32_trunc_sat_f64_u(ov)
	goto b2
Z:
	le = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = le
	lf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = lf
	lg = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = lh
	Fn9166(m, b+5184, b+1152, 245536, b+1136, 3603984, 1)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	goto aa
ab:
	lm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = lm
	ln = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = ln
	bU = 0
	ox = *(*float64)(unsafe.Add(a, uint32(l2)))
	lo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if lo == 7 {
		goto b5
	}
	G = bU
b6:
	if G == 0 {
		H = bU
		goto b7
	}
	gu = int32(*(*uint16)(unsafe.Add(a, uint32(c+G)+6)))
	H = gu
b7:
	if H == 0 {
		goto ac
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+H<<2&28)+uint32(_consts[555])))
	if int32(uint32(am)>>16) != H {
		goto ac
	}
	gv = *(*int32)(unsafe.Add(a, uint32(c+G)+12))
	bV = c + gv
	bW = am & 65535
	bX = bW << 3
	lp = int64(*(*uint8)(unsafe.Add(a, uint32(bV+bW+bX&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208]))) = lp
	oy = *(*float64)(unsafe.Add(a, uint32(bV+bX+am&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[209]))) = oy
b8:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = aI
	di = int64(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	oz = *(*float64)(unsafe.Add(a, uint32(e)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = oz
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aI
	ls = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = lt
	lu = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = lu
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = di
	Fn9870(m, b+5184, b+1088, b+1072, b+1056)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	goto v
b4:
	if al&255 == 0 {
		goto v
	}
	lk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = lk
	ll = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ll
	gt = Fn10003(m, b+1120)
	a = m.M
	if gt == 0 {
		goto v
	}
	goto ab
b5:
	G = base.I32_trunc_sat_f64_u(ox)
	goto b6
ac:
	lq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = lq
	lr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = lr
	Fn9162(m, b+5184, b+1104, 309616, 3604056)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	goto b8
n:
	lI = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = lJ
	Fn10157(m, b+5184, b+960, 268408, 3604272)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = aL
	lK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = lK
	if 1 < uint64(aL+-1) {
		goto b9
	}
	ew = *(*float64)(unsafe.Add(a, uint32(b)+3056))
	ex = float64(0)
	if base.F64_gt(ew, ex)|base.F64_lt(ew, ex) == 1 {
		goto o
	}
ad:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	a1 = *(*float64)(unsafe.Add(a, uint32(e)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[209]))) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208]))) = base.I64_extend_i32_u(an) & 255
	if 1 < uint32((an+-1)&255) {
		goto ca
	}
	ey = float64(0)
	if base.F64_gt(a1, ey)|base.F64_lt(a1, ey) == 1 {
		goto ae
	}
w:
	lY = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = lY
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = lZ
	Fn10157(m, b+5184, b+144, 214592, 3604416)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	do = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = dp
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = do
	*(*int64)(unsafe.Add(a, uint32(l0))) = dp
	goto d
aP:
	if aK == 0 {
		goto n
	}
	lG = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = lG
	lH = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = lH
	gF = Fn10003(m, b+976)
	a = m.M
	if gF != 0 {
		goto o
	}
	goto n
b9:
	if aL == 0 {
		goto ad
	}
	lL = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = lM
	gH = Fn10003(m, b+944)
	a = m.M
	if gH != 0 {
		goto o
	}
	goto ad
ae:
	lP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = lP
	lQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = lQ
	bY = 0
	oA = *(*float64)(unsafe.Add(a, uint32(l2)))
	lR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if lR == 7 {
		goto cb
	}
	I = bY
cc:
	if I == 0 {
		J = bY
		goto cd
	}
	gJ = int32(*(*uint16)(unsafe.Add(a, uint32(c+I)+6)))
	J = gJ
cd:
	if J == 0 {
		goto af
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c+J<<2&28)+uint32(_consts[556])))
	if int32(uint32(ao)>>16) != J {
		goto af
	}
	gK = *(*int32)(unsafe.Add(a, uint32(c+I)+12))
	bZ = c + gK
	b0 = ao & 65535
	b1 = b0 << 3
	lS = int64(*(*uint8)(unsafe.Add(a, uint32(bZ+b0+b1&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208]))) = lS
	oB = *(*float64)(unsafe.Add(a, uint32(bZ+b1+ao&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[209]))) = oB
ce:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = aM
	dn = int64(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	oC = *(*float64)(unsafe.Add(a, uint32(e)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = oC
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aM
	lV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = lV
	lW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = lW
	lX = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = lX
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dn
	Fn9870(m, b+5184, b+192, b+176, b+160)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	goto w
ca:
	if an&255 == 0 {
		goto w
	}
	lN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = lO
	gI = Fn10003(m, b+224)
	a = m.M
	if gI == 0 {
		goto w
	}
	goto ae
cb:
	I = base.I32_trunc_sat_f64_u(oA)
	goto cc
af:
	lT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = lT
	lU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = lU
	Fn9162(m, b+5184, b+208, 309616, 3604344)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	goto ce
p:
	l7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = l7
	l8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = l8
	b2 = 0
	oD = *(*float64)(unsafe.Add(a, uint32(l2)))
	l9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if l9 == 7 {
		goto cf
	}
	K = b2
cg:
	if K == 0 {
		L = b2
		goto ch
	}
	gP = int32(*(*uint16)(unsafe.Add(a, uint32(c+K)+6)))
	L = gP
ch:
	if L == 0 {
		goto ag
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+L<<2&28)+uint32(_consts[557])))
	if int32(uint32(ap)>>16) != L {
		goto ag
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(c+K)+12))
	b3 = c + gQ
	b4 = ap & 65535
	b5 = b4 << 3
	ma = int64(*(*uint8)(unsafe.Add(a, uint32(b3+b4+b5&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208]))) = ma
	oE = *(*float64)(unsafe.Add(a, uint32(b3+b5+ap&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[209]))) = oE
ci:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = aO
	dr = 4688570056194392064
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = dr
	ds = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aO
	md = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	me = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = me
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = md
	Fn9870(m, b+2656, b+896, b+880, b+864)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	dt = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	if 1 < uint64(dt+-1) {
		goto cj
	}
	eB = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	eC = float64(0)
	aq = base.F64_gt(eB, eC) | base.F64_lt(eB, eC) ^ 1
ah:
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = base.F64_convert_i32_u(aq)
	du = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = du
	mh = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = mh
	Fn5127(m, b+5184, b+832)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	mi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = mj
	b6 = 0
	oF = *(*float64)(unsafe.Add(a, uint32(l2)))
	mk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if mk == 7 {
		goto ck
	}
	N = b6
cl:
	if N == 0 {
		O = b6
		goto cm
	}
	gV = int32(*(*uint16)(unsafe.Add(a, uint32(c+N)+6)))
	O = gV
cm:
	if O == 0 {
		goto ai
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+O<<2&28)+uint32(_consts[558])))
	if int32(uint32(ar)>>16) != O {
		goto ai
	}
	gW = *(*int32)(unsafe.Add(a, uint32(c+N)+12))
	b7 = c + gW
	b8 = ar & 65535
	b9 = b8 << 3
	ml = int64(*(*uint8)(unsafe.Add(a, uint32(b7+b8+b9&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208]))) = ml
	oG = *(*float64)(unsafe.Add(a, uint32(b7+b9+ar&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[209]))) = oG
cn:
	dv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = dv
	gY = Fn10113(m, bD+2407, f)
	a = m.M
	dx = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = dx
	mo = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = mo
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = base.F64_convert_i32_u(gY)
	mp = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = mp
	mq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	mr = *(*int64)(unsafe.Add(a, uint32(l2)))
	ms = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ms
	mt = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = mt
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dx
	mu = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = mu
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = mr
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = mq
	Fn9876(m, b+3088, b+800, b+784, b+768, b+752)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	mv = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = mv
	mw = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = mw
	Fn10157(m, b+5184, b+736, 268376, 3604704)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = aQ
	mx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = mx
	if 1 < uint64(aQ+-1) {
		goto co
	}
	eD = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	eE = float64(0)
	if base.F64_gt(eD, eE)|base.F64_lt(eD, eE) == 1 {
		goto q
	}
aj:
	mA = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = mA
	mB = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = mB
	Fn10157(m, b+5184, b+240, 214592, 3604776)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = dz
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dy
	*(*int64)(unsafe.Add(a, uint32(l0))) = dz
	goto d
aQ:
	if dq == 0 {
		goto p
	}
	l5 = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = l5
	l6 = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = l6
	gO = Fn10003(m, b+928)
	a = m.M
	if gO != 0 {
		goto q
	}
	goto p
cf:
	K = base.I32_trunc_sat_f64_u(oD)
	goto cg
ag:
	mb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = mb
	mc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = mc
	Fn9162(m, b+5184, b+912, 245184, 3604488)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	goto ci
cj:
	if base.B2i32(dt == 0) != 0 {
		aq = 1
		goto ah
	}
	mf = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = mf
	mg = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = mg
	gT = Fn10003(m, b+848)
	a = m.M
	aq = base.B2i32(gT == 0)
	goto ah
ck:
	N = base.I32_trunc_sat_f64_u(oF)
	goto cl
ai:
	mm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = mm
	mn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = mn
	Fn9162(m, b+5184, b+816, 268336, 3604560)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	goto cn
co:
	if aQ == 0 {
		goto aj
	}
	my = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = my
	mz = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = mz
	g1 = Fn10003(m, b+720)
	a = m.M
	if g1 != 0 {
		goto q
	}
	goto aj
I:
	mH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = mI
	mJ = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = mJ
	mK = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = mK
	Fn10157(m, b+5184, b+672, 268424, 3604920)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	mL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = mM
	g6 = *(*int32)(unsafe.Add(a, uint32(b)+3080))
	if g6 == 0 {
		goto cp
	}
	ca = 0
	oI = *(*float64)(unsafe.Add(a, uint32(l2)))
	mN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if mN == 7 {
		goto cq
	}
	j = ca
cr:
	if j == 0 {
		P = ca
		goto cs
	}
	g7 = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	P = g7
cs:
	if P == 0 {
		goto ak
	}
	as = *(*int32)(unsafe.Add(a, uint32(c+P<<2&28)+uint32(_consts[559])))
	if int32(uint32(as)>>16) != P {
		goto ak
	}
	dB = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	g8 = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	cb = c + g8
	cc = as & 65535
	cd = 3
	ce = cc << (uint(cd) % 32)
	oJ = *(*float64)(unsafe.Add(a, uint32(b)+3056))
	*(*float64)(unsafe.Add(a, uint32(cb+ce+as&65528)+8)) = oJ
	*(*uint8)(unsafe.Add(a, uint32(cb+cc+ce&524224))) = uint8(dB)
	if uint32(base.I32_wrap_i64(dB)) < uint32(cd) {
		goto al
	}
	Fn10056(m, j)
	a = m.M
al:
	mS = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = mS
	mT = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = mT
	mU = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = mU
	mV = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = mV
	Fn10157(m, b+5184, b+624, 214592, 3605064)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	dC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = dD
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dC
	*(*int64)(unsafe.Add(a, uint32(l0))) = dD
	goto d
aS:
	if aR == 0 {
		goto l
	}
	mF = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = mF
	mG = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = mG
	g4 = Fn10003(m, b+688)
	a = m.M
	if g4 == 0 {
		goto l
	}
	goto I
cp:
	Fn10017(m, 42, 96824)
	a = m.M
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cq:
	j = base.I32_trunc_sat_f64_u(oI)
	goto cr
ak:
	mO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = mO
	mP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = mP
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = mQ
	mR = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = mR
	Fn9166(m, b+5184, b+656, 245536, b+640, 3604992, 1)
	a = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	goto al
J:
	m1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = m1
	m2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = m2
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = m3
	m4 = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = m4
	Fn10157(m, b+3040, b+576, 268424, 3605208)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	hf = *(*int32)(unsafe.Add(a, uint32(b)+3064))
	if hf == 0 {
		goto ct
	}
	cf = 0
	oK = *(*float64)(unsafe.Add(a, uint32(l2)))
	m5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if m5 == 7 {
		goto cu
	}
	k = cf
cv:
	if k == 0 {
		Q = cf
		goto cw
	}
	hg = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	Q = hg
cw:
	if Q == 0 {
		goto am
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+Q<<2&28)+uint32(_consts[560])))
	if int32(uint32(at)>>16) != Q {
		goto am
	}
	dE = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	hh = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	cg = c + hh
	ch = at & 65535
	ci = 3
	cj = ch << (uint(ci) % 32)
	oL = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	*(*float64)(unsafe.Add(a, uint32(cg+cj+at&65528)+8)) = oL
	*(*uint8)(unsafe.Add(a, uint32(cg+ch+cj&524224))) = uint8(dE)
	if uint32(base.I32_wrap_i64(dE)) < uint32(ci) {
		goto an
	}
	Fn10056(m, k)
	a = m.M
an:
	na = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = na
	nb = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = nb
	au = int32(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	a2 = *(*float64)(unsafe.Add(a, uint32(e)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[209]))) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208]))) = base.I64_extend_i32_u(au) & 255
	if 1 < uint32((au+-1)&255) {
		goto cx
	}
	eJ = float64(0)
	if base.F64_gt(a2, eJ)|base.F64_lt(a2, eJ) == 1 {
		goto ao
	}
x:
	nn = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = nn
	no = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = no
	Fn10157(m, b+5184, b+448, 214592, 3605424)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = dH
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dG
	*(*int64)(unsafe.Add(a, uint32(l0))) = dH
	goto d
aT:
	if aS == 0 {
		goto K
	}
	mZ = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = mZ
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = m0
	hd = Fn10003(m, b+592)
	a = m.M
	if hd == 0 {
		goto K
	}
	goto J
ct:
	Fn10017(m, 42, 96824)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cu:
	k = base.I32_trunc_sat_f64_u(oK)
	goto cv
am:
	m6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = m6
	m7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = m7
	m8 = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = m8
	m9 = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = m9
	Fn9166(m, b+5184, b+560, 245536, b+544, 3605280, 1)
	a = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	goto an
ao:
	ne = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = ne
	nf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = nf
	ck = 0
	oM = *(*float64)(unsafe.Add(a, uint32(l2)))
	ng = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ng == 7 {
		goto cy
	}
	R = ck
cz:
	if R == 0 {
		S = ck
		goto cA
	}
	hk = int32(*(*uint16)(unsafe.Add(a, uint32(c+R)+6)))
	S = hk
cA:
	if S == 0 {
		goto ap
	}
	av = *(*int32)(unsafe.Add(a, uint32(c+S<<2&28)+uint32(_consts[561])))
	if int32(uint32(av)>>16) != S {
		goto ap
	}
	hl = *(*int32)(unsafe.Add(a, uint32(c+R)+12))
	cl = c + hl
	cm = av & 65535
	cn = cm << 3
	nh = int64(*(*uint8)(unsafe.Add(a, uint32(cl+cm+cn&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208]))) = nh
	oN = *(*float64)(unsafe.Add(a, uint32(cl+cn+av&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[209]))) = oN
cB:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = aT
	dF = int64(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	oO = *(*float64)(unsafe.Add(a, uint32(e)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = oO
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aT
	nk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = nk
	nl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = nl
	nm = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = nm
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dF
	Fn9870(m, b+5184, b+496, b+480, b+464)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	goto x
cx:
	if au&255 == 0 {
		goto x
	}
	nc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = nc
	nd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = nd
	hj = Fn10003(m, b+528)
	a = m.M
	if hj == 0 {
		goto x
	}
	goto ao
cy:
	R = base.I32_trunc_sat_f64_u(oM)
	goto cz
ap:
	ni = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ni
	nj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = nj
	Fn9162(m, b+5184, b+512, 309616, 3605352)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	goto cB
k:
	dM = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	if dM == 0 {
		goto cC
	}
	if dM != 7 {
		goto aq
	}
	oS = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	if base.I32_trunc_sat_f64_u(oS) != 0 {
		goto aq
	}
cC:
	dN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = dN
cD:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = aW
	nL = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = nL
	if 1 < uint64(aW+-1) {
		goto cE
	}
	eM = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	eN = float64(0)
	if base.F64_gt(eM, eN)|base.F64_lt(eM, eN) != 1 {
		goto y
	}
ar:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = aX
	nS = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = nS
	if 1 < uint64(aX+-1) {
		goto cF
	}
	eO = *(*float64)(unsafe.Add(a, uint32(b)+3056))
	eP = float64(0)
	if base.F64_gt(eO, eP)|base.F64_lt(eO, eP) != 1 {
		goto z
	}
as:
	nZ = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = nZ
	n0 = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n0
	Fn10015(m, b+256)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	if aV == 0 {
		goto k
	}
	ns = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ns
	nt = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = nt
	hr = Fn10003(m, b+416)
	a = m.M
	if hr == 0 {
		goto k
	}
	goto aW
aX:
	Fn10017(m, 42, 96824)
	a = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	l = base.I32_trunc_sat_f64_u(oQ)
	goto aZ
L:
	nB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = nB
	nC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = nC
	nD = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = nD
	nE = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = nE
	Fn9166(m, b+5184, b+384, 245536, b+368, 3605640, 1)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	goto M
aq:
	nJ = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = nJ
	nK = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = nK
	Fn10157(m, b+5184, b+336, 268376, 3605784)
	a = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	dO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = dO
	goto cD
y:
	nO = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = nO
	nP = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = nP
	Fn10157(m, b+3040, b+304, 268376, 3605856)
	a = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	nQ = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = nQ
	nR = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = nR
	goto ar
cE:
	if aW == 0 {
		goto y
	}
	nM = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = nM
	nN = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = nN
	hA = Fn10003(m, b+320)
	a = m.M
	if hA != 0 {
		goto ar
	}
	goto y
z:
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	if dQ == 0 {
		goto cG
	}
	if dQ != 7 {
		goto at
	}
	oT = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	if base.I32_trunc_sat_f64_u(oT) != 0 {
		goto at
	}
cG:
	dR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = dR
cH:
	nX = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = nX
	nY = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = nY
	goto as
cF:
	if aX == 0 {
		goto z
	}
	nT = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = nT
	nU = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = nU
	hC = Fn10003(m, b+288)
	a = m.M
	if hC != 0 {
		goto as
	}
	goto z
at:
	nV = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = nV
	nW = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = nW
	Fn10157(m, b+5184, b+272, 268376, 3605928)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	dS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = dS
	goto cH
}
func Fn7656(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) {
	a := m.M
	var hr, b, hs, ht, hu, hv, ak, bL, c, l, hw, bM, hx, hy, y, bN int32
	var hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN, hO int32
	var hP, hQ, hR, bO, al, hS, am, aF, hT, bP, bQ, bR, hU, hV, hW, hX int32
	var hY, ac, an, bS, hZ, h0, h1, h2, h3, h4, h5, h6, ad, ao, bT, h7 int32
	var h8, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, ik, il, im, in, io int32
	var ip, iq, bU, aa, bV, ir, is, it, iu, iv, iw, ix, iy, iz, iA, iB int32
	var iC, iD, bW, ab, bX, iE, iF, iG, iH, iI, iJ, bY, aG, x, k, bZ int32
	var iK, iL, iM, aH, iN, iO, iP, b0, iQ, iR, ae, af, iS, iT, iU, iV int32
	var iW, iX, iY, iZ, b1, n, i0, b2, i1, i2, i3, i4, i5, i6, b3, o int32
	var i7, b4, i8, i9, ap, aq, b5, b6, ja, jb, jc, jd, je, b7, aI, g int32
	var b8, jf, jg, jh, aJ, ji, jj, jk, b9, jl, jm, jn, jo, jp, jq, jr int32
	var js, ca, aK, h, cb, jt, ju, jv, aL, jw, jx, jy, cc, jz, jA, jB int32
	var jC, cd, aM, i, ce, jD, jE, jF, aN, jG, jH, jI, cf, jJ, jK, jL int32
	var z, ag, A, jM, cg, ch, aO, jN, jO, jP, jQ, jR, jS, ci, aP, jT int32
	var jU, jV, jW, jX, jY, jZ, j0, cj, j1, j2, j3, j4, j5, ck, t, j6 int32
	var cl, j7, j8, j9, cm, u, ka, cn, kb, kc, ar, as, co, kd, ke, B int32
	var ah, C, kf, cp, cq, aQ, kg, kh, ki, kj, kk, kl, cr, aR, km, kn int32
	var ko, kp, kq, kr, ks, kt, cs, ku, kv, kw, kx, ky, ct, p, kz, cu int32
	var kA, kB, kC, cv, q, kD, cw, kE, kF, at, au, cx, kG, kH, kI, kJ int32
	var cy, aS, j, cz, kK, kL, kM, aT, kN, kO, kP, cA, kQ, kR, kS, D int32
	var ai, E, kT, cB, cC, aU, kU, kV, kW, kX, kY, kZ, cD, aV, k0, k1 int32
	var k2, k3, k4, k5, k6, k7, cE, k8, k9, la, lb, lc, cF, r, ld, cG int32
	var le, lf, lg, cH, s, lh, cI, li, lj, av, aw, cJ, lk, ll, F, aj int32
	var G, lm, cK, cL, aW, ln, lo, lp, lq, lr, ls, cM, aX, lt, lu, lv int32
	var lw, lx, ly, lz, lA, cN, lB, lC, lD, lE, lF, cO, v, lG, cP, lH int32
	var lI, lJ, cQ, w, lK, cR, lL, lM, ax, ay, cS, lN, cT, lO int32
	var d, cU, cV, cW, lP, lQ, lR, lS, lT, lU, lV, lW, lX, cX, lY, lZ int64
	var ma, mb, mc, cY, md, me, cZ, mf, mg, mh, mi, mj, mk, ml, mm, c0 int64
	var mn, mo, c1, c2, mp, mq, mr, ms, f, c3, c4, mt, mu, mv, mw, mx int64
	var my, c5, mz, mA, c6, c7, c8, c9, da, db, mB, mC, mD, mE, mF, mG int64
	var mH, mI, mJ, mK, mL, mM, az, mN, mO, mP, mQ, mR, mS, mT, dc, mU int64
	var mV, dd, de, df, dg, dh, di, mW, mX, mY, mZ, m0, m1, m2, m3, m4 int64
	var m5, m6, m7, m8, m9, na, nb, nc, nd, ne, nf, dj, dk, ng, nh, aY int64
	var ni, nj, aA, nk, nl, nm, nn, no, dl, dm, dn, do, np, nq, nr, ns int64
	var nt, nu, dp, nv, nw, nx, ny, nz, nA, nB, nC, nD, dq, nE, nF, dr int64
	var ds, dt, du, nG, nH, dv, dw, dx, dy, nI, nJ, nK, nL, dz, nM, nN int64
	var nO, nP, nQ, nR, nS, nT, nU, dA, dB, dC, dD, nV, nW, aZ, nX, nY int64
	var nZ, a0, n0, n1, n2, n3, n4, dE, dF, dG, dH, n5, n6, n7, n8, n9 int64
	var oa, a1, ob, oc, od, dI, dJ, dK, oe, of, og, oh, oi, oj, ok, ol int64
	var om, on, oo, op, oq, or, os, ot, dL, ou, ov, ow, ox, oy, oz, oA int64
	var oB, oC, oD, oE, a2, oF, oG, oH, dM, dN, dO, oI, oJ, oK, oL, oM int64
	var oN, oO, oP, oQ, oR, oS, oT, oU, oV, oW, oX, dP, oY, oZ, o0, o1 int64
	var o2, o3, o4, o5, o6, o7, o8, a3, dQ, dR, dS, o9, pa, dT, dU, H int64
	var pb, pc, I, dV, dW, pd, pe, dX, dY, pf, dZ, pg, ph, pi, a4, a5 int64
	var d0, pj, pk, pl, pm, pn, po, d1, d2, d3, d4, pp, pq, pr, ps, d5 int64
	var pt, pu, pv, pw, px, py, pz, pA, pB, d6, pC, pD, pE, pF, pG, pH int64
	var pI, pJ, pK, pL, pM, pN, pO, d7, d8, pP, pQ, d9, ea, pR, pS, pT int64
	var pU, pV, pW, eb, pX, pY, pZ, p0, p1, ec, p2, p3, p4, p5, p6, p7 int64
	var p8, p9, qa, qb, a6, ed, ee, ef, qc, qd, eg, eh, J, qe, qf, qg int64
	var qh, K, ei, ej, qi, qj, qk, ql, qm, qn, qo, qp, qq, ek, el, em int64
	var en, qr, qs, a7, eo, ep, eq, qt, qu, er, es, L, qv, qw, qx, qy int64
	var N, et, eu, qz, qA, qB, qC, qD, qE, qF, a8, ev, ew, ex, qG, qH int64
	var ey, ez, O, qI, qJ, qK, qL, P, eA, eB, qM, qN, qO, qP, qQ, eC int64
	var eD, qR, eE, qS, qT, qU, eF, a9, ba, eG, qV, qW, eH, eI, bb, eJ int64
	var aB, Q, qX, bc, eK, qY, qZ, bd, be, eL, eM, q0, q1, q2, q3, eN int64
	var eO, q4, q5, q6, q7, bf, eP, eQ, R, eR, eS, q8, q9, eT, eU, ra int64
	var rb, rc, rd, re, eV, eW, rf, rg, rh, ri, eX, bg, rj, eY, rk, eZ int64
	var rl, e0, e1, e2, rm, rn, ro, rp, rq, rr, rs, rt, e3, e4, e5, e6 int64
	var ru, rv, rw, rx, ry, rz, rA, e7, rB, rC, rD, rE, rF, rG, rH, rI int64
	var rJ, rK, rL, rM, rN, rO, e8, rP, rQ, rR, rS, rT, e9, rU, rV, rW int64
	var fa, fb, rX, fc, rY, rZ, r0, fd, bh, bi, fe, r1, r2, ff, fg, bj int64
	var fh, aC, S, r3, bk, fi, r4, r5, bl, bm, fj, fk, r6, r7, r8, r9 int64
	var fl, fm, sa, sb, sc, sd, bn, fn, fo, T, fp, fq, se, sf, fr, fs int64
	var sg, sh, si, sj, sk, ft, fu, sl, sm, sn, so, fv, bo, sp, fw, sq int64
	var fx, sr, fy, fz, fA, ss, st, su, sv, sw, sx, sy, sz, fB, fC, fD int64
	var fE, sA, sB, sC, sD, sE, sF, sG, sH, sI, sJ, fF, sK, sL, sM, sN int64
	var sO, sP, sQ, sR, sS, sT, sU, sV, sW, sX, sY, sZ, s0, fG, s1, s2 int64
	var s3, s4, s5, fH, s6, s7, s8, s9, ta, tb, tc, bp, fI, fJ, fK, td int64
	var te, fL, fM, U, tf, tg, th, ti, V, fN, fO, tj, tk, tl, tm, tn int64
	var fP, fQ, to, fR, tp, tq, tr, fS, bq, br, fT, ts, tt, fU, fV, bs int64
	var fW, aD, W, tu, bt, fX, tv, tw, bu, bv, fY, fZ, tx, ty, tz, tA int64
	var f0, f1, tB, tC, tD, tE, bw, f2, f3, X, f4, f5, tF, tG, f6, f7 int64
	var tH, tI, tJ, tK, tL, f8, f9, tM, tN, tO, tP, ga, bx, tQ, gb, tR int64
	var gc, tS, gd, ge, gf, tT, tU, tV, tW, tX, tY, tZ, t0, gg, gh, gi int64
	var gj, t1, t2, t3, t4, t5, t6, t7, t8, t9, ua, gk, ub, uc, ud, ue int64
	var uf, ug, uh, ui, uj, uk, ul, um, un, uo, up, uq, ur, gl, us, ut int64
	var uu, uv, uw, gm, ux, uy, uz, gn, gp, uA, gq, uB, uC, uD, gr, by int64
	var bz, gs, uE, uF, gt, gu, bA, gv, aE, Y, uG, bB, gw, uH, uI, bC int64
	var bD, gx, gy, uJ, uK, uL, uM, gz, gA, uN, uO, uP, uQ, bE, gB, gC int64
	var Z, gD, gE, uR, uS, gF, gG, uT, uU, uV, uW, uX, gH, gI, uY, uZ int64
	var u0, u1, gJ, bF, u2, gK, u3, gL, u4, gM, gN, gO, u5, u6, u7, u8 int64
	var u9, va, vb, vc, gP, gQ, gR, gS, vd, ve, vf, vg, vh, vi, gT, vj int64
	var vk, vl, vm, vn, vo, vp, vq, vr, vs, vt, vu, vv, vw, vx, vy, vz int64
	var gU, vA, vB, vC, vD, vE, gV, vF, vG, vH, gW int64
	var vI, vJ, vK, vL, vM, e, gX, gY, bG, vN, gZ, g0, vO, vP, vQ, g1 float64
	var vR, vS, vT, g2, vU, vV, vW, vX, vY, vZ, v0, v1, v2, v3, v4, v5 float64
	var v6, v7, g3, g4, v8, v9, wa, g5, wb, wc, wd, we, wf, wg, wh, wi float64
	var g6, g7, wj, wk, wl, g8, g9, wm, wn, wo, ha, hb, wp, hc, wq, wr float64
	var hd, ws, bH, wt, wu, he, wv, ww, wx, wy, wz, wA, wB, hf, wC, wD float64
	var hg, wE, bI, wF, wG, hh, wH, wI, wJ, wK, wL, wM, wN, wO, wP, hi float64
	var wQ, wR, hj, hk, wS, hl, wT, wU, hm, wV, bJ, wW, wX, hn, wY, wZ float64
	var w0, w1, w2, w3, w4, w5, w6, ho, w7, w8, hp, w9, bK, xa, xb, hq float64
	var xc, xd, xe, xf, xg, xh, xi, xj, xk, xl float64
	_ = ik
	hr = m.G0
	b = hr - 7760
	m.G0 = b
	if 33030144 <= uint32(b+5696) {
		goto ac
	}
	hs = *(*int32)(unsafe.Add(a, _consts[54]))
	if uint32(hs-(b+5696)) < 131073 {
		goto ac
	}
	Fn8678(m, b+5696)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
ac:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[408]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[407]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[539]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[540]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[541]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = d
	cU = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = cU
	cV = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = cV
	cW = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[535]))) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[536]))) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[538]))) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[537]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = d
	Fn9121(m, b+5680, b+4224, b+4208, b+4192)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	hv = 0
	ak = Fn10106(m, hv, 2)
	a = m.M
	lP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[410]))) = lP
	lQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[409]))) = lQ
	lR = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[413]))) = lR
	lS = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[414]))) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[417]))) = lT
	lU = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[418]))) = lU
	bL = 4
	Fn9120(m, b+5600, bL)
	a = m.M
	c = *(*int32)(unsafe.Add(a, _consts[55]))
	vI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[416])))
	l = c + base.I32_trunc_sat_f64_u(vI)
	vJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[409])))
	*(*float64)(unsafe.Add(a, uint32(l)+24)) = vJ
	lV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[410])))
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(lV)
	vK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[413])))
	*(*float64)(unsafe.Add(a, uint32(l)+32)) = vK
	lW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[414])))
	*(*int64)(unsafe.Add(a, uint32(l)+40)) = 4695931905017643008
	*(*uint8)(unsafe.Add(a, uint32(l)+17)) = uint8(lW)
	hw = 195
	*(*uint8)(unsafe.Add(a, uint32(l)+18)) = uint8(hw)
	vL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[417])))
	*(*float64)(unsafe.Add(a, uint32(l)+48)) = vL
	lX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[418])))
	*(*uint8)(unsafe.Add(a, uint32(l)+19)) = uint8(lX)
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(bL)
	bM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[562])))
	if bM != 0 {
		goto aQ
	}
	hx = Fn10115(m, 894632)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = base.F64_convert_i32_u(hx)
	cX = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = cX
	lY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[416])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = lY
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[415])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = lZ
	ma = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = ma
	Fn9394(m, b+7744, b+4176, 2612544, b+4160)
	a = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
aR:
	mb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[415])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = mb
	mc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[416])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = mc
	Fn10112(m, ak, 0, b+4144)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+ak))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[408]))) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[407]))) = base.F64_convert_i32_u(ak)
	y = int32(*(*uint8)(unsafe.Add(a, _consts[116])))
	bN = ak
aS:
	hz = *(*int32)(unsafe.Add(a, uint32(c+bN)+12))
	if hz == 0 {
		goto aT
	}
	cY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = cY
	md = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[407])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = md
	me = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = me
	cZ = 4686542969069633536
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = cY
	Fn9303(m, b+5632, b+4128, b+4112, 394662465)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	mf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[414])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[298]))) = mf
	mg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[413])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[297]))) = mg
	mh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[407])))
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = mh
	mi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = mi
	Fn9881(m, b+5648, b+4096, b+4080)
	a = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
aU:
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[410])))
	if c0 == 0 {
		goto ad
	}
	if c0 != 7 {
		goto aV
	}
	vM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[409])))
	if base.I32_trunc_sat_f64_u(vM) == 0 {
		goto ad
	}
aV:
	mn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = mn
	mo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[410])))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = mo
	Fn10157(m, b+7744, b+4048, 594416, 6111240)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[414]))) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[413]))) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = c1
	mp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = mp
	mq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[410])))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = mq
	Fn10157(m, b+5616, b+4032, 660608, 6111312)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	mr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[410])))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = ms
	f = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[418])))
	e = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[417])))
	Fn10157(m, b+7744, b+4016, 743256, 6111384)
	a = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[415]))) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[416]))) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = c3
	mt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = mt
	mu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[410])))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = mu
	Fn10157(m, b+5536, b+4000, 139696, 6111456)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	mv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = mv
	mw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))) = mw
	mx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[406])))
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = mx
	my = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[405])))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = my
	Fn8778(m, b+5216, b+3984)
	a = m.M
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286])))
	if 1 < uint64(c5+-1) {
		goto aW
	}
	gX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[285])))
	gY = float64(0)
	if base.F64_gt(gX, gY)|base.F64_lt(gX, gY) == 1 {
		goto ae
	}
af:
	mH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[406])))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[405])))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = mI
	mJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[413])))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = mJ
	mK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[414])))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = mK
	Fn8757(m, b+7744, b+3872, b+3856)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	mL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[410]))) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[409]))) = mM
aX:
	az = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[410])))
	if az == 0 {
		goto f
	}
	bG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[409])))
	if az != 7 {
		goto aY
	}
	if base.I32_trunc_sat_f64_u(bG) == 0 {
		goto f
	}
aY:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[320]))) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319]))) = az
	if az != 1 {
		goto ag
	}
	mN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	if mN != 1 {
		goto ag
	}
	vN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	if base.F64_ge(bG, vN) == 0 {
		goto f
	}
b:
	xl = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[407])))
	cT = base.I32_trunc_sat_f64_u(xl)
	lO = *(*int32)(unsafe.Add(a, uint32(c+cT)))
	if lO != 0 {
		bN = cT
		goto aS
	}
	gW = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gW
	*(*int64)(unsafe.Add(a, uint32(l0))) = gW
	m.G0 = b + 7760
	return
a:
	return
aQ:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(bM)
	goto aR
aT:
	mj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[407])))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = mj
	mk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = mk
	Fn8734(m, b+7744, b+4064)
	a = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	ml = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[410]))) = ml
	mm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[409]))) = mm
	goto aU
ad:
	Fn10017(m, 42, 96968)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[405])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[414]))) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[406])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[413]))) = c7
	c8 = 4659079367631044608
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287]))) = c8
	c9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[288]))) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = c9
	Fn9303(m, b+7744, b+3952, b+3936, -1892672149)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[418]))) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[417]))) = db
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = da
	mB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[406])))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = mB
	mC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[405])))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = mC
	mD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = mD
	mE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = mE
	Fn9870(m, b+7744, b+3920, b+3904, b+3888)
	a = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	mF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[410]))) = mF
	mG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[409]))) = mG
	goto aX
aW:
	if c5 == 0 {
		goto af
	}
	mz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = mz
	mA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285])))
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = mA
	hH = Fn10003(m, b+3968)
	a = m.M
	if hH == 0 {
		goto af
	}
	goto ae
f:
	mS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[405])))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = mS
	mT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[406])))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = mT
	Fn8778(m, b+5184, b+3808)
	a = m.M
	dc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	if 1 < uint64(dc+-1) {
		goto aZ
	}
	gZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[209])))
	g0 = float64(0)
	if base.F64_gt(gZ, g0)|base.F64_lt(gZ, g0) == 1 {
		goto ah
	}
ai:
	m4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[406])))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = m4
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[405])))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = m5
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = m6
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = m7
	m8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = m8
	m9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = m9
	Fn8759(m, b+7744, b+3680, b+3664, b+3648)
	a = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	na = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[410]))) = na
	nb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[409]))) = nb
a0:
	bO = 0
	vO = *(*float64)(unsafe.Add(a, uint32(l2)))
	nc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if nc == 7 {
		goto a1
	}
	al = bO
a2:
	if al == 0 {
		am = bO
		goto a3
	}
	hS = int32(*(*uint16)(unsafe.Add(a, uint32(c+al)+6)))
	am = hS
a3:
	if am == 0 {
		goto aj
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c+6111528+am<<2&28)))
	if int32(uint32(aF)>>16) != am {
		goto aj
	}
	hT = *(*int32)(unsafe.Add(a, uint32(c+al)+12))
	bP = c + hT
	bQ = aF & 65535
	bR = bQ << 3
	nd = int64(*(*uint8)(unsafe.Add(a, uint32(bP+bQ+bR&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319]))) = nd
	vP = *(*float64)(unsafe.Add(a, uint32(bP+bR+aF&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[320]))) = vP
a4:
	dj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[410]))) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[409]))) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = dj
	ng = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = ng
	nh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = nh
	Fn9900(m, b+5520, b+3616, b+3600)
	a = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	if aY == 0 {
		goto b
	}
	if aY != 7 {
		goto a5
	}
	vQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	if base.I32_trunc_sat_f64_u(vQ) == 0 {
		goto b
	}
a5:
	ni = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = ni
	nj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = nj
	Fn10157(m, b+7744, b+3584, 661216, 6111600)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[410]))) = aA
	nk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[409]))) = nk
	if aA == 0 {
		goto ak
	}
	g1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[409])))
	if aA != 7 {
		goto a6
	}
	if base.I32_trunc_sat_f64_u(g1) == 0 {
		goto ak
	}
a6:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[414]))) = aA
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[413]))) = g1
a7:
	dn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[410]))) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[409]))) = do
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = dn
	Fn10157(m, b+7744, b+3536, 662016, 6111744)
	a = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	np = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[414]))) = np
	nq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[413]))) = nq
	ac = Fn10049(m, y, 72)
	a = m.M
	an = c + ac
	*(*int64)(unsafe.Add(a, uint32(an)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = ac + 16
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(an))) = bS
	nr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[414])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = nr
	ns = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[413])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = ns
	Fn10109(m, ac, bS, b+3520)
	a = m.M
	nt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = nt
	nu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = nu
	Fn10109(m, ac, 1, b+3504)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[212]))) = base.F64_convert_i32_u(ac)
	dp = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[213]))) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = dp
	nv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = nv
	Fn8761(m, b+7744, b+3488)
	a = m.M
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	nw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[418]))) = nw
	nx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[417]))) = nx
	h0 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[410])))
	if h0 == 0 {
		goto a8
	}
	ny = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = ny
	nz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = nz
	nA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[417])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = nA
	nB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[418])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = nB
	Fn9166(m, b+7744, b+3472, 662016, b+3456, 6111816, 1)
	a = m.M
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	nC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[415]))) = nC
	nD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[416]))) = nD
	dq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if dq == 0 {
		goto al
	}
	if dq != 7 {
		goto a9
	}
	vR = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(vR) == 0 {
		goto al
	}
a9:
	nE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = nE
	nF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = nF
	Fn10157(m, b+7744, b+3440, 111736, 6111888)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[410]))) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[409]))) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = dr
	Fn10157(m, b+7744, b+3424, 621704, 6111960)
	a = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	dt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[414]))) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[413]))) = du
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[417]))) = du
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[418]))) = dt
	nG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = nG
	nH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = nH
	Fn10157(m, b+7744, b+3408, 111736, 6112032)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[415]))) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[416]))) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = dv
	Fn10157(m, b+7744, b+3392, 621704, 6112104)
	a = m.M
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = dx
	Fn10157(m, b+5504, b+3376, 128040, 6112176)
	a = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	ad = Fn10049(m, y, 72)
	a = m.M
	ao = c + ad
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = ad + 16
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(ao))) = bT
	nI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = nI
	nJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = nJ
	Fn10109(m, ad, bT, b+3360)
	a = m.M
	nK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = nK
	nL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = nL
	Fn10109(m, ad, 1, b+3344)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[216]))) = base.F64_convert_i32_u(ad)
	dz = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[217]))) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = dz
	nM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[216])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = nM
	Fn8761(m, b+5488, b+3328)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	nN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = nN
	nO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = nO
	Fn3492(m, b+5472, l1, b+3312)
	a = m.M
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[418])))
	if h9 == 0 {
		goto ba
	}
	nP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[413])))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = nP
	nQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[414])))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = nQ
	nR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = nR
	nS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = nS
	Fn9166(m, b+7744, b+3296, 128040, b+3280, 6112248, 1)
	a = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
al:
	nT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = nT
	nU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = nU
	Fn10157(m, b+7744, b+3264, 3152, 6112320)
	a = m.M
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	dA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[410]))) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[409]))) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = dA
	Fn10157(m, b+7744, b+3248, 139696, 6112392)
	a = m.M
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	dC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[414]))) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[413]))) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = dC
	id = Fn10129(m, b+3232, 135696, 8)
	a = m.M
	if id == 0 {
		goto c
	}
	nV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = nV
	nW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = nW
	Fn10157(m, b+7744, b+3216, 660608, 6112464)
	a = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[418]))) = aZ
	nX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[417]))) = nX
	if aZ == 0 {
		goto bb
	}
	if aZ != 7 {
		goto c
	}
	vS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[417])))
	if base.I32_trunc_sat_f64_u(vS) != 0 {
		goto c
	}
bb:
	nY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = nY
	nZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = nZ
	Fn10157(m, b+7744, b+3200, 147544, 6112536)
	a = m.M
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[418]))) = a0
	n0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[417]))) = n0
	if a0 == 0 {
		goto bc
	}
	if a0 != 7 {
		goto c
	}
	vT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[417])))
	if base.I32_trunc_sat_f64_u(vT) != 0 {
		goto c
	}
bc:
	n1 = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[418]))) = n1
	n2 = *(*int64)(unsafe.Add(a, uint32(l10)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[417]))) = n2
	n3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = n3
	n4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = n4
	Fn10157(m, b+7744, b+3184, 3152, 6112608)
	a = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	dE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[415]))) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[416]))) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = dE
	Fn10157(m, b+7744, b+3168, 96600, 6112680)
	a = m.M
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = dH
	n5 = *(*int64)(unsafe.Add(a, uint32(l10)))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = n5
	n6 = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = n6
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = dG
	Fn7654(m, b+7744, b+3152, b+3136)
	a = m.M
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
c:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[320]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319]))) = f
	ik = base.B2i32(1 < uint64(f+-1))
	if 1 < uint64(f+-1) {
		goto bd
	}
	g2 = float64(0)
	if base.F64_gt(e, g2)|base.F64_lt(e, g2) == 1 {
		goto am
	}
an:
	oD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = oD
	oE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = oE
	Fn10157(m, b+7744, b+2960, 147544, 6113040)
	a = m.M
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[410]))) = a2
	oF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[409]))) = oF
	if a2 == 0 {
		goto g
	}
	if a2 != 7 {
		goto be
	}
	v0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[409])))
	if base.I32_trunc_sat_f64_u(v0) == 0 {
		goto g
	}
be:
	oG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = oG
	oH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = oH
	Fn10157(m, b+7744, b+2944, 147544, 6113112)
	a = m.M
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	dM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[414]))) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[413]))) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = dM
	Fn10157(m, b+7744, b+2928, 139696, 6113184)
	a = m.M
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	dO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[418]))) = dO
	oI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[417]))) = oI
	if dO != 1 {
		goto ao
	}
	oJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	if oJ != 1 {
		goto ao
	}
	v1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[417])))
	v2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	if base.F64_lt(v1, v2) != 0 {
		goto g
	}
d:
	o7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = o7
	o8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = o8
	Fn10157(m, b+7744, b+2816, 894152, 6113328)
	a = m.M
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[410]))) = a3
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[409]))) = dQ
	dR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[417]))) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[418]))) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[414]))) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[413]))) = dQ
	dS = a3 & 4294967295
	if dS == 72 {
		goto bf
	}
	o9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = o9
	pa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[410])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = pa
	Fn9115(m, b+7744, b+2800)
	a = m.M
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	dT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[418]))) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[417]))) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = dT
	Fn10116(m, b+2784)
	a = m.M
bf:
	v6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[413])))
	bY = base.I32_trunc_sat_f64_u(v6)
	aG = c + bY
	x = base.I32_wrap_i64(f)
	k = 0
ap:
	if dS != 72 {
		goto bg
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(aG)))
	if bZ <= k {
		goto e
	}
	if uint32(bZ) <= uint32(k) {
		goto q
	}
	iK = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	if uint32(iK) <= uint32(k) {
		goto q
	}
	iL = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	H = *(*int64)(unsafe.Add(a, uint32(c+iL+k<<3)))
	if H == 0 {
		goto q
	}
	if 18444492273895866367 < uint64(H) {
		goto bh
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320]))) = H
r:
	dY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = dY
	pf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = pf
	if base.I32_wrap_i64(dY) != 0 {
		goto bi
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[219]))) = base.F64_convert_i32_u(bY)
	dZ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[218]))) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = dZ
	pg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = pg
	Fn9424(m, b+7744, b+2736, k)
	a = m.M
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	ph = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = ph
	pi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = pi
bi:
	ae = k + 1
	af = b + 5504
s:
	a4 = *(*int64)(unsafe.Add(a, uint32(af)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(af)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[416]))) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[415]))) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = a4
	Fn10157(m, b+7744, b+2720, 45288, 6113400)
	a = m.M
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = d0
	pj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = pj
	if d0 != 1 {
		goto aq
	}
	pk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if pk != 1 {
		goto aq
	}
	v8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	v9 = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_ge(v8, v9) != 0 {
		goto e
	}
bj:
	wa = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[407])))
	iV = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(wa))+12))
	if iV == 0 {
		goto bk
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[407])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = d2
	d3 = 4682411004372451328
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[222]))) = d3
	d4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223]))) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d4
	Fn9303(m, b+7744, b+272, b+256, -378767545)
	a = m.M
	iW = m.ExcPending
	if iW != 0 {
		goto a
	}
	pp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = pp
	pq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = pq
	pr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = pr
	ps = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ps
	Fn10157(m, b+7744, b+240, 214592, 6113472)
	a = m.M
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = e
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = d5
	g5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = g5
	pt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = pt
	pu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = pu
	Fn10157(m, b+5424, b+224, 139696, 6113544)
	a = m.M
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	pv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = pv
	pw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = pw
	iZ = Fn10129(m, b+208, 660592, 10)
	a = m.M
	if iZ == 0 {
		goto bl
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = 4607182418800017408
bm:
	pz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = pz
	pA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = pA
	b1 = 4
	Fn9120(m, b+5376, b1)
	a = m.M
	wb = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	n = c + base.I32_trunc_sat_f64_u(wb)
	*(*float64)(unsafe.Add(a, uint32(n)+32)) = e
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(d5)
	*(*float64)(unsafe.Add(a, uint32(n)+24)) = g5
	*(*int64)(unsafe.Add(a, uint32(n)+40)) = 4695933004529270784
	*(*uint8)(unsafe.Add(a, uint32(n)+17)) = uint8(x)
	i0 = 195
	*(*uint8)(unsafe.Add(a, uint32(n)+18)) = uint8(i0)
	wc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*float64)(unsafe.Add(a, uint32(n)+48)) = wc
	pB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*uint8)(unsafe.Add(a, uint32(n)+19)) = uint8(pB)
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(b1)
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[563])))
	if b2 != 0 {
		goto bn
	}
	i1 = Fn10115(m, 894760)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = base.F64_convert_i32_u(i1)
	d6 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d6
	pC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = pC
	pD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = pD
	pE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = pE
	Fn9394(m, b+7744, b+192, 2612760, b+176)
	a = m.M
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
bo:
	pF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = pF
	pG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = pG
	pH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[407])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = pH
	pI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = pI
	pJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = pJ
	pK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = pK
	Fn9870(m, b+7744, b+160, b+144, b+128)
	a = m.M
	i3 = m.ExcPending
	if i3 != 0 {
		goto a
	}
	pL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = pL
	pM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = pM
	k = ae
	goto ap
ag:
	mO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = mO
	mP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = mP
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = mQ
	mR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = mR
	hM = Fn10149(m, b+3840, b+3824)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	if uint32(hM) < 2 {
		goto b
	}
	goto f
ah:
	dd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[405])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[414]))) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[406])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[413]))) = de
	df = 4659096959817089024
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[210]))) = df
	dg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211]))) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = dg
	Fn9303(m, b+7744, b+3776, b+3760, 1512546099)
	a = m.M
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[418]))) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[417]))) = di
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = dh
	mW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[406])))
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = mW
	mX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[405])))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = mX
	mY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = mY
	mZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = mZ
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = m0
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = m1
	Fn9876(m, b+7744, b+3744, b+3728, b+3712, b+3696)
	a = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[410]))) = m2
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[409]))) = m3
	goto a0
aZ:
	if dc == 0 {
		goto ai
	}
	mU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = mU
	mV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = mV
	hO = Fn10003(m, b+3792)
	a = m.M
	if hO == 0 {
		goto ai
	}
	goto ah
a1:
	al = base.I32_trunc_sat_f64_u(vO)
	goto a2
aj:
	ne = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = ne
	nf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = nf
	Fn9162(m, b+7744, b+3632, 427392, 6111528)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	goto a4
e:
	p7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[418])))
	if p7 != 0 {
		goto bp
	}
	wg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[417])))
	if base.I32_trunc_sat_f64_u(wg) == 0 {
		goto bq
	}
bp:
	Fn10117(m)
	a = m.M
	p8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[417])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = p8
	p9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[418])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = p9
	Fn9116(m, b+7744, b+2672)
	a = m.M
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
bq:
	qa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = qa
	qb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = qb
	Fn10157(m, b+7744, b+2656, 894120, 6113760)
	a = m.M
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[410]))) = a6
	ed = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[409]))) = ed
	ee = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[417]))) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[418]))) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[414]))) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[413]))) = ed
	ef = a6 & 4294967295
	if ef == 72 {
		goto br
	}
	qc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = qc
	qd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[410])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = qd
	Fn9115(m, b+7744, b+2640)
	a = m.M
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[418]))) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[417]))) = eh
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = eh
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = eg
	Fn10116(m, b+2624)
	a = m.M
br:
	wh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[413])))
	b7 = base.I32_trunc_sat_f64_u(wh)
	aI = c + b7
	g = 0
h:
	if ef != 72 {
		goto bs
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if b8 <= g {
		goto t
	}
	if uint32(b8) <= uint32(g) {
		goto u
	}
	jf = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	if uint32(jf) <= uint32(g) {
		goto u
	}
	jg = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	J = *(*int64)(unsafe.Add(a, uint32(c+jg+g<<3)))
	if J == 0 {
		goto u
	}
	if 18444492273895866367 < uint64(J) {
		goto bt
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320]))) = J
v:
	gp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = gp
	uA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = uA
	if base.I32_wrap_i64(gp) != 0 {
		goto bu
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[291]))) = base.F64_convert_i32_u(b7)
	gq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[292]))) = gq
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = gq
	uB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = uB
	Fn9424(m, b+7744, b+752, g)
	a = m.M
	ll = m.ExcPending
	if ll != 0 {
		goto a
	}
	uC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = uC
	uD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = uD
bu:
	F = g + 1
	aj = b + 5504
w:
	gr = *(*int64)(unsafe.Add(a, uint32(aj)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = gr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[416]))) = gr
	by = *(*int64)(unsafe.Add(a, uint32(aj)+8))
	bz = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = by
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[415]))) = by
	ho = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	G = base.I32_wrap_i64(by)
	if uint32(G+-80) < 12 {
		bD = bz
		goto ar
	}
	gs = 0
	if G == 72 {
		aE = gs
		goto as
	}
	if G == 195 {
		aE = gs
		goto as
	}
	uE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = uE
	uF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = uF
	Fn9115(m, b+7744, b+736)
	a = m.M
	lm = m.ExcPending
	if lm != 0 {
		goto a
	}
	gt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = gu
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = gu
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = gt
	Fn10116(m, b+720)
	a = m.M
	w7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	cK = base.I32_trunc_sat_f64_u(w7)
	bA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159])))
	gv = bA & 4294967295
	if gv != 0 {
		goto at
	}
	if cK != 0 {
		goto at
	}
	aE = bA
as:
	if G != 72 {
		bD = aE
		goto ar
	}
	cL = base.I32_trunc_sat_f64_u(ho)
	aW = c + cL
	ln = *(*int32)(unsafe.Add(a, uint32(aW)))
	if ln == 0 {
		goto i
	}
	lo = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	if lo == 0 {
		goto i
	}
	lp = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	Y = *(*int64)(unsafe.Add(a, uint32(c+lp)))
	if Y == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(Y) {
		goto bv
	}
	bC = 1
	bK = base.F64_reinterpret_i64(Y)
au:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = bC
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = bK
	bE = aE
av:
	gB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = gC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = gC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = gB
	if G != 72 {
		goto bw
	}
	cM = base.I32_trunc_sat_f64_u(ho)
	aX = c + cM
	lt = *(*int32)(unsafe.Add(a, uint32(aX)))
	if uint32(lt) < 2 {
		goto x
	}
	lu = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	if uint32(lu) <= 1 {
		goto x
	}
	lv = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	Z = *(*int64)(unsafe.Add(a, uint32(c+lv)+8))
	if Z == 0 {
		goto x
	}
	if 18444492273895866367 < uint64(Z) {
		goto bx
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320]))) = Z
y:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = bF
	u2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = u2
	if base.I32_wrap_i64(bF) != 0 {
		gM = bF
		goto by
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[200]))) = base.F64_convert_i32_u(cM)
	gK = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))) = gK
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = gK
	u3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = u3
	Fn9424(m, b+7744, b+528, 1)
	a = m.M
	lA = m.ExcPending
	if lA != 0 {
		goto a
	}
	gL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = gL
	u4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = u4
	gM = gL
by:
	xb = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[162])))
	gN = gM
	hq = xb
bz:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = gN
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = hq
	cN = 0
	gO = bE
bA:
	if gO != 0 {
		goto bB
	}
	if cN == 0 {
		goto bC
	}
bB:
	Fn10117(m)
	a = m.M
	u5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = u5
	u6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = u6
	Fn9116(m, b+7744, b+512)
	a = m.M
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
bC:
	u7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	if u7 != 1 {
		goto aw
	}
	u8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if u8 != 1 {
		goto aw
	}
	xc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	xd = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_ge(xc, xd) != 0 {
		g = F
		goto h
	}
bD:
	xe = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[407])))
	lE = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(xe))+12))
	if lE == 0 {
		goto bE
	}
	gP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[407])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = gQ
	gR = 4682411004372451328
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[444]))) = gR
	gS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[443]))) = gS
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = gQ
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = gP
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = gR
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = gS
	Fn9303(m, b+5440, b+464, b+448, -378767545)
	a = m.M
	lF = m.ExcPending
	if lF != 0 {
		goto a
	}
	vd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = vd
	ve = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = ve
	vf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = vf
	vg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = vg
	cO = 4
	Fn9120(m, b+5392, cO)
	a = m.M
	xf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	v = c + base.I32_trunc_sat_f64_u(xf)
	xg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*float64)(unsafe.Add(a, uint32(v)+24)) = xg
	vh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = 4607182418800017408
	*(*uint8)(unsafe.Add(a, uint32(v)+16)) = uint8(vh)
	*(*int64)(unsafe.Add(a, uint32(v)+40)) = 4695931905017643008
	lG = 49922
	*(*uint16)(unsafe.Add(a, uint32(v)+17)) = uint16(lG)
	xh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*float64)(unsafe.Add(a, uint32(v)+48)) = xh
	vi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*uint8)(unsafe.Add(a, uint32(v)+19)) = uint8(vi)
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(cO)
	cP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[564])))
	if cP != 0 {
		goto bF
	}
	lH = Fn10115(m, 894856)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[446]))) = base.F64_convert_i32_u(lH)
	gT = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[445]))) = gT
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = gT
	vj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = vj
	vk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = vk
	vl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[446])))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = vl
	Fn9394(m, b+7744, b+432, 2612904, b+416)
	a = m.M
	lI = m.ExcPending
	if lI != 0 {
		goto a
	}
bG:
	vm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = vm
	vn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = vn
	vo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[407])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = vo
	vp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = vp
	vq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = vq
	vr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = vr
	Fn9870(m, b+7744, b+400, b+384, b+368)
	a = m.M
	lJ = m.ExcPending
	if lJ != 0 {
		goto a
	}
	g = F
	goto h
bH:
	Fn10017(m, 42, 96824)
	a = m.M
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	Fn10017(m, 42, 96824)
	a = m.M
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	Fn10017(m, 42, 96824)
	a = m.M
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	Fn10017(m, 42, 96824)
	a = m.M
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	Fn10017(m, 42, 96824)
	a = m.M
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	if base.I32_wrap_i64(aY) == 0 {
		goto bJ
	}
	nl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = nl
	nm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = nm
	nn = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = nn
	no = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = no
	Fn9166(m, b+7744, b+3568, 661216, b+3552, 6111672, 1)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[418]))) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[417]))) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[413]))) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[414]))) = dl
	goto a7
am:
	n9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = n9
	oa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = oa
	Fn10157(m, b+7744, b+3104, 660608, 6112752)
	a = m.M
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[410]))) = a1
	ob = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[409]))) = ob
	if a1 == 0 {
		goto j
	}
	if a1 != 7 {
		goto bK
	}
	vU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[409])))
	if base.I32_trunc_sat_f64_u(vU) == 0 {
		goto j
	}
bK:
	oc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = oc
	od = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = od
	Fn10157(m, b+7744, b+3088, 660608, 6112824)
	a = m.M
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	dI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[414]))) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[413]))) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = dI
	Fn10157(m, b+7744, b+3072, 139696, 6112896)
	a = m.M
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	dK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[418]))) = dK
	oe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[417]))) = oe
	if dK != 1 {
		goto ax
	}
	of = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	if of != 1 {
		goto ax
	}
	vV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[417])))
	vW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	if base.F64_lt(vV, vW) != 0 {
		goto j
	}
	goto d
bd:
	if f == 0 {
		goto an
	}
	n7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = n7
	n8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = n8
	il = Fn10003(m, b+3120)
	a = m.M
	if il == 0 {
		goto an
	}
	goto am
j:
	ok = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[414]))) = ok
	ol = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[413]))) = ol
	om = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[417]))) = om
	on = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[418]))) = on
	oo = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[416]))) = oo
	op = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[415]))) = op
	bU = 2
	Fn9120(m, b+7744, bU)
	a = m.M
	oq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = oq
	or = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = or
	vX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	aa = c + base.I32_trunc_sat_f64_u(vX)
	vY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[417])))
	*(*float64)(unsafe.Add(a, uint32(aa)+24)) = vY
	os = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[418])))
	*(*uint8)(unsafe.Add(a, uint32(aa)+16)) = uint8(os)
	vZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[416])))
	*(*float64)(unsafe.Add(a, uint32(aa)+32)) = vZ
	ot = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[415])))
	*(*uint8)(unsafe.Add(a, uint32(aa)+17)) = uint8(ot)
	*(*uint16)(unsafe.Add(a, uint32(aa))) = uint16(bU)
	bV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[565])))
	if bV != 0 {
		goto bL
	}
	ir = Fn10115(m, 894680)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[438]))) = base.F64_convert_i32_u(ir)
	dL = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[437]))) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = dL
	ou = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = ou
	ov = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = ov
	ow = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[438])))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = ow
	Fn9394(m, b+7744, b+3024, 2612616, b+3008)
	a = m.M
	is = m.ExcPending
	if is != 0 {
		goto a
	}
bM:
	it = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[414])))
	if it == 0 {
		goto bI
	}
	ox = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = ox
	oy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = oy
	oz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = oz
	oA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = oA
	Fn9166(m, b+7744, b+2992, 660608, b+2976, 6112968, 1)
	a = m.M
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	oB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = oB
	oC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = oC
	goto d
ax:
	og = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[418])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = og
	oh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[417])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = oh
	oi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = oi
	oj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = oj
	ip = Fn10149(m, b+3056, b+3040)
	a = m.M
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	if ip != -1 {
		goto d
	}
	goto j
bL:
	*(*uint16)(unsafe.Add(a, uint32(aa)+6)) = uint16(bV)
	goto bM
g:
	oO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[414]))) = oO
	oP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[413]))) = oP
	oQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[417]))) = oQ
	oR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[418]))) = oR
	oS = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[416]))) = oS
	oT = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[415]))) = oT
	bW = 2
	Fn9120(m, b+7744, bW)
	a = m.M
	oU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = oU
	oV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = oV
	v3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	ab = c + base.I32_trunc_sat_f64_u(v3)
	v4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[417])))
	*(*float64)(unsafe.Add(a, uint32(ab)+24)) = v4
	oW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[418])))
	*(*uint8)(unsafe.Add(a, uint32(ab)+16)) = uint8(oW)
	v5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[416])))
	*(*float64)(unsafe.Add(a, uint32(ab)+32)) = v5
	oX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[415])))
	*(*uint8)(unsafe.Add(a, uint32(ab)+17)) = uint8(oX)
	*(*uint16)(unsafe.Add(a, uint32(ab))) = uint16(bW)
	bX = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[566])))
	if bX != 0 {
		goto bN
	}
	iE = Fn10115(m, 894712)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[439]))) = base.F64_convert_i32_u(iE)
	dP = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[440]))) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = dP
	oY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = oY
	oZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = oZ
	o0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[439])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = o0
	Fn9394(m, b+7744, b+2880, 2612688, b+2864)
	a = m.M
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
bO:
	iG = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[414])))
	if iG == 0 {
		goto bH
	}
	o1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = o1
	o2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = o2
	o3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = o3
	o4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = o4
	Fn9166(m, b+7744, b+2848, 147544, b+2832, 6113256, 1)
	a = m.M
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	o5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = o5
	o6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = o6
	goto d
ao:
	oK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[418])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = oK
	oL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[417])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = oL
	oM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = oM
	oN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = oN
	iC = Fn10149(m, b+2912, b+2896)
	a = m.M
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	if iC != -1 {
		goto d
	}
	goto g
bN:
	*(*uint16)(unsafe.Add(a, uint32(ab)+6)) = uint16(bX)
	goto bO
q:
	dX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319]))) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320]))) = dX
	goto r
bg:
	pb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[418])))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = pb
	pc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[417])))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = pc
	Fn9207(m, b+5456, b+2768)
	a = m.M
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	v7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[417])))
	aH = c + base.I32_trunc_sat_f64_u(v7)
	iN = *(*int32)(unsafe.Add(a, uint32(aH)))
	if uint32(iN) < 3 {
		goto z
	}
	iO = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	if uint32(iO) <= 2 {
		goto z
	}
	iP = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	I = *(*int64)(unsafe.Add(a, uint32(c+iP)+16))
	if I == 0 {
		goto z
	}
	if 18444492273895866367 < uint64(I) {
		goto bP
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[221]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[220]))) = I
A:
	dW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[221])))
	if 1 < uint64(dW+-1) {
		goto bQ
	}
	g3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[220])))
	g4 = float64(0)
	if base.F64_gt(g3, g4)|base.F64_lt(g3, g4) != 1 {
		ae = k
		af = b + 5456
		goto s
	}
	goto e
bh:
	if H&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[320]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(H)), float64(2.251799813685248e+15))
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319]))) = int64(uint64(H)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[320]))) = base.F64_convert_i32_u(base.I32_wrap_i64(H))
	goto r
z:
	dV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[221]))) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[220]))) = dV
	goto A
bP:
	if I&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[221]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[220]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(I)), float64(2.251799813685248e+15))
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[221]))) = int64(uint64(I)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[220]))) = base.F64_convert_i32_u(base.I32_wrap_i64(I))
	goto A
bQ:
	b0 = b + 5456
	if dW == 0 {
		ae = k
		af = b0
		goto s
	}
	pd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = pd
	pe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = pe
	iQ = Fn10003(m, b+2752)
	a = m.M
	if iQ != 0 {
		goto e
	}
	ae = k
	af = b0
	goto s
aq:
	pl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = pl
	pm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = pm
	pn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = pn
	po = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = po
	iT = Fn10149(m, b+2704, b+2688)
	a = m.M
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	if uint32(iT) < 2 {
		goto e
	}
	goto bj
bk:
	pN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = pN
	pO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = pO
	Fn10157(m, b+7744, b+112, 214592, 6113616)
	a = m.M
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = d7
	pP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = pP
	pQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = pQ
	Fn10157(m, b+7744, b+96, 139696, 6113688)
	a = m.M
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = ea
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ea
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d9
	i6 = Fn10129(m, b+80, 660592, 10)
	a = m.M
	if i6 == 0 {
		goto bR
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = 4607182418800017408
bS:
	pT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = pT
	pU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = pU
	b3 = 4
	Fn9120(m, b+5408, b3)
	a = m.M
	wd = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	o = c + base.I32_trunc_sat_f64_u(wd)
	we = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*float64)(unsafe.Add(a, uint32(o)+24)) = we
	pV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*float64)(unsafe.Add(a, uint32(o)+32)) = e
	*(*uint8)(unsafe.Add(a, uint32(o)+16)) = uint8(pV)
	*(*int64)(unsafe.Add(a, uint32(o)+40)) = 4695933004529270784
	*(*uint8)(unsafe.Add(a, uint32(o)+17)) = uint8(x)
	i7 = 195
	*(*uint8)(unsafe.Add(a, uint32(o)+18)) = uint8(i7)
	wf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*float64)(unsafe.Add(a, uint32(o)+48)) = wf
	pW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	*(*uint8)(unsafe.Add(a, uint32(o)+19)) = uint8(pW)
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(b3)
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[567])))
	if b4 != 0 {
		goto bT
	}
	i8 = Fn10115(m, 894808)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = base.F64_convert_i32_u(i8)
	eb = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eb
	pX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = pX
	pY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = pY
	pZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[230])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = pZ
	Fn9394(m, b+7744, b+64, 2612832, b+48)
	a = m.M
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
bU:
	ap = Fn10049(m, y, 72)
	a = m.M
	aq = c + ap
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = 2
	b5 = 16
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = ap + b5
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(aq))) = b6
	p0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p0
	p1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p1
	Fn10109(m, ap, b6, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = base.F64_convert_i32_u(ap)
	ec = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[226]))) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ec
	p2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[407])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p2
	p3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p3
	p4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227])))
	*(*int64)(unsafe.Add(a, uint32(b))) = p4
	Fn9301(m, b+7744, b+b5, b)
	a = m.M
	ja = m.ExcPending
	if ja != 0 {
		goto a
	}
	p5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = p5
	p6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = p6
	k = ae
	goto ap
bl:
	px = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = px
	py = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = py
	goto bm
bn:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(b2)
	goto bo
bR:
	pR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = pR
	pS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = pS
	goto bS
bT:
	*(*uint16)(unsafe.Add(a, uint32(o)+6)) = uint16(b4)
	goto bU
u:
	gn = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319]))) = gn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320]))) = gn
	goto v
t:
	qk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[418])))
	if qk != 0 {
		goto bV
	}
	wj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[417])))
	if base.I32_trunc_sat_f64_u(wj) == 0 {
		goto bW
	}
bV:
	Fn10117(m)
	a = m.M
	ql = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[417])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = ql
	qm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[418])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = qm
	Fn9116(m, b+7744, b+2576)
	a = m.M
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
bW:
	qn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = qn
	qo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = qo
	jn = Fn10129(m, b+2560, 894616, 9)
	a = m.M
	if jn != 0 {
		goto bX
	}
	qp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = qp
	qq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = qq
	Fn10157(m, b+7744, b+2544, 3152, 6113832)
	a = m.M
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	ek = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[410]))) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[409]))) = el
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = el
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = ek
	Fn10157(m, b+7744, b+2528, 139696, 6113904)
	a = m.M
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	em = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[414]))) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[413]))) = en
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = en
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = em
	jq = Fn10129(m, b+2512, 285544, 3)
	a = m.M
	if jq != 0 {
		goto B
	}
bX:
	qr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = qr
	qs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = qs
	Fn10157(m, b+7744, b+2496, 129680, 6113976)
	a = m.M
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[410]))) = a7
	eo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[409]))) = eo
	ep = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[417]))) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[418]))) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[414]))) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[413]))) = eo
	eq = a7 & 4294967295
	if eq == 72 {
		goto bY
	}
	qt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = qt
	qu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[410])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = qu
	Fn9115(m, b+7744, b+2480)
	a = m.M
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	er = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[418]))) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[417]))) = es
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = er
	Fn10116(m, b+2464)
	a = m.M
bY:
	wk = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[413])))
	ca = base.I32_trunc_sat_f64_u(wk)
	aK = c + ca
	h = 0
k:
	if eq != 72 {
		goto bZ
	}
	cb = *(*int32)(unsafe.Add(a, uint32(aK)))
	if cb <= h {
		goto C
	}
	if uint32(cb) <= uint32(h) {
		goto D
	}
	jt = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	if uint32(jt) <= uint32(h) {
		goto D
	}
	ju = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	L = *(*int64)(unsafe.Add(a, uint32(c+ju+h<<3)))
	if L == 0 {
		goto D
	}
	if 18444492273895866367 < uint64(L) {
		goto b0
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320]))) = L
E:
	fb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = fb
	rX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = rX
	if base.I32_wrap_i64(fb) != 0 {
		goto b1
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = base.F64_convert_i32_u(ca)
	fc = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = fc
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = fc
	rY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[504])))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = rY
	Fn9424(m, b+7744, b+1232, h)
	a = m.M
	ke = m.ExcPending
	if ke != 0 {
		goto a
	}
	rZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = rZ
	r0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = r0
b1:
	B = h + 1
	ah = b + 5504
F:
	fd = *(*int64)(unsafe.Add(a, uint32(ah)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = fd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[416]))) = fd
	bh = *(*int64)(unsafe.Add(a, uint32(ah)+8))
	bi = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[415]))) = bh
	hf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	C = base.I32_wrap_i64(bh)
	if uint32(C+-80) < 12 {
		bm = bi
		goto ay
	}
	fe = 0
	if C == 72 {
		aC = fe
		goto az
	}
	if C == 195 {
		aC = fe
		goto az
	}
	r1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = r1
	r2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = r2
	Fn9115(m, b+7744, b+1216)
	a = m.M
	kf = m.ExcPending
	if kf != 0 {
		goto a
	}
	ff = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = fg
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = fg
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ff
	Fn10116(m, b+1200)
	a = m.M
	wC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	cp = base.I32_trunc_sat_f64_u(wC)
	bj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159])))
	fh = bj & 4294967295
	if fh != 0 {
		goto aA
	}
	if cp != 0 {
		goto aA
	}
	aC = bj
az:
	if C != 72 {
		bm = aC
		goto ay
	}
	cq = base.I32_trunc_sat_f64_u(hf)
	aQ = c + cq
	kg = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if kg == 0 {
		goto l
	}
	kh = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	if kh == 0 {
		goto l
	}
	ki = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	S = *(*int64)(unsafe.Add(a, uint32(c+ki)))
	if S == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(S) {
		goto b2
	}
	bl = 1
	bI = base.F64_reinterpret_i64(S)
aB:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = bl
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = bI
	bn = aC
aC:
	fn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = fo
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[540]))) = fo
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[539]))) = fn
	if C != 72 {
		goto b3
	}
	cr = base.I32_trunc_sat_f64_u(hf)
	aR = c + cr
	km = *(*int32)(unsafe.Add(a, uint32(aR)))
	if uint32(km) < 2 {
		goto G
	}
	kn = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	if uint32(kn) <= 1 {
		goto G
	}
	ko = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	T = *(*int64)(unsafe.Add(a, uint32(c+ko)+8))
	if T == 0 {
		goto G
	}
	if 18444492273895866367 < uint64(T) {
		goto b4
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320]))) = T
H:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = bo
	sp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = sp
	if base.I32_wrap_i64(bo) != 0 {
		fy = bo
		goto b5
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[460]))) = base.F64_convert_i32_u(cr)
	fw = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[459]))) = fw
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = fw
	sq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[460])))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = sq
	Fn9424(m, b+7744, b+1008, 1)
	a = m.M
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	fx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = fx
	sr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = sr
	fy = fx
b5:
	wG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[162])))
	fz = fy
	hh = wG
b6:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = fz
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = hh
	cs = 0
	fA = bn
b7:
	if fA != 0 {
		goto b8
	}
	if cs == 0 {
		goto b9
	}
b8:
	Fn10117(m)
	a = m.M
	ss = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ss
	st = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = st
	Fn9116(m, b+7744, b+992)
	a = m.M
	ku = m.ExcPending
	if ku != 0 {
		goto a
	}
b9:
	su = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	if su != 1 {
		goto aD
	}
	sv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if sv != 1 {
		goto aD
	}
	wH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	wI = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_ge(wH, wI) != 0 {
		h = B
		goto k
	}
ca:
	wJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[407])))
	kx = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(wJ))+12))
	if kx == 0 {
		goto cb
	}
	fB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[407])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = fC
	fD = 4682411004372451328
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[466]))) = fD
	fE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[465]))) = fE
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = fC
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = fB
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = fD
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = fE
	Fn9303(m, b+7744, b+944, b+928, -378767545)
	a = m.M
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	sA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = sA
	sB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = sB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = e
	sC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[540])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = sC
	sD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[539])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = sD
	sE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = sE
	sF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = sF
	ct = 4
	Fn9120(m, b+7744, ct)
	a = m.M
	sG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = sG
	sH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = sH
	wK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	p = c + base.I32_trunc_sat_f64_u(wK)
	wL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*float64)(unsafe.Add(a, uint32(p)+24)) = wL
	sI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	*(*float64)(unsafe.Add(a, uint32(p)+32)) = e
	*(*uint8)(unsafe.Add(a, uint32(p)+16)) = uint8(sI)
	*(*int64)(unsafe.Add(a, uint32(p)+40)) = 4695931905017643008
	*(*uint8)(unsafe.Add(a, uint32(p)+17)) = uint8(x)
	kz = 195
	*(*uint8)(unsafe.Add(a, uint32(p)+18)) = uint8(kz)
	wM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*float64)(unsafe.Add(a, uint32(p)+48)) = wM
	sJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*uint8)(unsafe.Add(a, uint32(p)+19)) = uint8(sJ)
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(ct)
	cu = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[568])))
	if cu != 0 {
		goto cc
	}
	kA = Fn10115(m, 894952)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[470]))) = base.F64_convert_i32_u(kA)
	fF = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[468]))) = fF
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = fF
	sK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = sK
	sL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = sL
	sM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[470])))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = sM
	Fn9394(m, b+7744, b+912, 2613048, b+896)
	a = m.M
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
cd:
	sN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = sN
	sO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = sO
	sP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[407])))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = sP
	sQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = sQ
	sR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = sR
	sS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = sS
	Fn9870(m, b+7744, b+880, b+864, b+848)
	a = m.M
	kC = m.ExcPending
	if kC != 0 {
		goto a
	}
	h = B
	goto k
bs:
	qe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[417])))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = qe
	qf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[418])))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = qf
	Fn9207(m, b+7744, b+2608)
	a = m.M
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	qg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = qg
	qh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = qh
	wi = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[417])))
	aJ = c + base.I32_trunc_sat_f64_u(wi)
	ji = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if uint32(ji) < 3 {
		goto I
	}
	jj = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	if uint32(jj) <= 2 {
		goto I
	}
	jk = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	K = *(*int64)(unsafe.Add(a, uint32(c+jk)+16))
	if K == 0 {
		goto I
	}
	if 18444492273895866367 < uint64(K) {
		goto ce
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[294]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[293]))) = K
J:
	ej = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[294])))
	if 1 < uint64(ej+-1) {
		goto cf
	}
	g6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[293])))
	g7 = float64(0)
	if base.F64_gt(g6, g7)|base.F64_lt(g6, g7) != 1 {
		F = g
		aj = b + 5408
		goto w
	}
	goto t
bt:
	if J&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[320]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(J)), float64(2.251799813685248e+15))
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319]))) = int64(uint64(J)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[320]))) = base.F64_convert_i32_u(base.I32_wrap_i64(J))
	goto v
I:
	ei = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[294]))) = ei
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[293]))) = ei
	goto J
ce:
	if K&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[294]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[293]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(K)), float64(2.251799813685248e+15))
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[294]))) = int64(uint64(K)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[293]))) = base.F64_convert_i32_u(base.I32_wrap_i64(K))
	goto J
cf:
	b9 = b + 5408
	if ej == 0 {
		F = g
		aj = b9
		goto w
	}
	qi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[294])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = qi
	qj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[293])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = qj
	jl = Fn10003(m, b+2592)
	a = m.M
	if jl == 0 {
		F = g
		aj = b9
		goto w
	}
	goto t
B:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[320]))) = e
	if 1 < uint64(f+-1) {
		goto cg
	}
	hi = float64(0)
	if base.F64_gt(e, hi)|base.F64_lt(e, hi) != 1 {
		goto b
	}
ch:
	tb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = tb
	tc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = tc
	Fn10157(m, b+7744, b+2288, 624480, 6114120)
	a = m.M
	kI = m.ExcPending
	if kI != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[410]))) = bp
	fI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[409]))) = fI
	fJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[417]))) = fJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[418]))) = fJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[414]))) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[413]))) = fI
	fK = bp & 4294967295
	if fK == 72 {
		goto ci
	}
	td = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = td
	te = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[410])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = te
	Fn9115(m, b+7744, b+2272)
	a = m.M
	kJ = m.ExcPending
	if kJ != 0 {
		goto a
	}
	fL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[418]))) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[417]))) = fM
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = fM
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = fL
	Fn10116(m, b+2256)
	a = m.M
ci:
	wQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[413])))
	cy = base.I32_trunc_sat_f64_u(wQ)
	aS = c + cy
	j = 0
m:
	if fK != 72 {
		goto cj
	}
	cz = *(*int32)(unsafe.Add(a, uint32(aS)))
	if cz <= j {
		goto K
	}
	if uint32(cz) <= uint32(j) {
		goto L
	}
	kK = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	if uint32(kK) <= uint32(j) {
		goto L
	}
	kL = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	U = *(*int64)(unsafe.Add(a, uint32(c+kL+j<<3)))
	if U == 0 {
		goto L
	}
	if 18444492273895866367 < uint64(U) {
		goto ck
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320]))) = U
M:
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = fQ
	to = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = to
	if base.I32_wrap_i64(fQ) != 0 {
		goto cl
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = base.F64_convert_i32_u(cy)
	fR = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = fR
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = fR
	tp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = tp
	Fn9424(m, b+7744, b+2192, j)
	a = m.M
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	tq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = tq
	tr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = tr
cl:
	D = j + 1
	ai = b + 5504
N:
	fS = *(*int64)(unsafe.Add(a, uint32(ai)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = fS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[416]))) = fS
	bq = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	br = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = br
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = br
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[415]))) = bq
	hl = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	E = base.I32_wrap_i64(bq)
	if uint32(E+-80) < 12 {
		bv = br
		goto aE
	}
	fT = 0
	if E == 72 {
		aD = fT
		goto aF
	}
	if E == 195 {
		aD = fT
		goto aF
	}
	ts = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = ts
	tt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = tt
	Fn9115(m, b+7744, b+2176)
	a = m.M
	kT = m.ExcPending
	if kT != 0 {
		goto a
	}
	fU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = fV
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = fV
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = fU
	Fn10116(m, b+2160)
	a = m.M
	wT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	cB = base.I32_trunc_sat_f64_u(wT)
	bs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159])))
	fW = bs & 4294967295
	if fW != 0 {
		goto aG
	}
	if cB != 0 {
		goto aG
	}
	aD = bs
aF:
	if E != 72 {
		bv = aD
		goto aE
	}
	cC = base.I32_trunc_sat_f64_u(hl)
	aU = c + cC
	kU = *(*int32)(unsafe.Add(a, uint32(aU)))
	if kU == 0 {
		goto n
	}
	kV = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	if kV == 0 {
		goto n
	}
	kW = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	W = *(*int64)(unsafe.Add(a, uint32(c+kW)))
	if W == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(W) {
		goto cm
	}
	bu = 1
	bJ = base.F64_reinterpret_i64(W)
aH:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = bu
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = bJ
	bw = aD
aI:
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = f3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = f3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = f2
	if E != 72 {
		goto cn
	}
	cD = base.I32_trunc_sat_f64_u(hl)
	aV = c + cD
	k0 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if uint32(k0) < 2 {
		goto O
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	if uint32(k1) <= 1 {
		goto O
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	X = *(*int64)(unsafe.Add(a, uint32(c+k2)+8))
	if X == 0 {
		goto O
	}
	if 18444492273895866367 < uint64(X) {
		goto co
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320]))) = X
P:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = bx
	tQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = tQ
	if base.I32_wrap_i64(bx) != 0 {
		gd = bx
		goto cp
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = base.F64_convert_i32_u(cD)
	gb = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = gb
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = gb
	tR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = tR
	Fn9424(m, b+7744, b+1968, 1)
	a = m.M
	k7 = m.ExcPending
	if k7 != 0 {
		goto a
	}
	gc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = gc
	tS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = tS
	gd = gc
cp:
	wX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[162])))
	ge = gd
	hn = wX
cq:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = ge
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = hn
	cE = 0
	gf = bw
cr:
	if gf != 0 {
		goto cs
	}
	if cE == 0 {
		goto ct
	}
cs:
	Fn10117(m)
	a = m.M
	tT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = tT
	tU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = tU
	Fn9116(m, b+7744, b+1952)
	a = m.M
	k8 = m.ExcPending
	if k8 != 0 {
		goto a
	}
ct:
	tV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	if tV != 1 {
		goto aJ
	}
	tW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if tW != 1 {
		goto aJ
	}
	wY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	wZ = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_ge(wY, wZ) != 0 {
		j = D
		goto m
	}
cu:
	w0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[407])))
	lb = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(w0))+12))
	if lb == 0 {
		goto cv
	}
	gg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[407])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = gh
	gi = 4682411004372451328
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = gi
	gj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = gj
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = gh
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = gg
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = gi
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = gj
	Fn9303(m, b+7744, b+1904, b+1888, -378767545)
	a = m.M
	lc = m.ExcPending
	if lc != 0 {
		goto a
	}
	t1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = t1
	t2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = t2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = e
	t3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = t3
	t4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = t4
	t5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = t5
	t6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = t6
	cF = 4
	Fn9120(m, b+7744, cF)
	a = m.M
	t7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = t7
	t8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = t8
	w1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	r = c + base.I32_trunc_sat_f64_u(w1)
	w2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*float64)(unsafe.Add(a, uint32(r)+24)) = w2
	t9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	*(*float64)(unsafe.Add(a, uint32(r)+32)) = e
	*(*uint8)(unsafe.Add(a, uint32(r)+16)) = uint8(t9)
	*(*int64)(unsafe.Add(a, uint32(r)+40)) = 4695931905017643008
	*(*uint8)(unsafe.Add(a, uint32(r)+17)) = uint8(x)
	ld = 195
	*(*uint8)(unsafe.Add(a, uint32(r)+18)) = uint8(ld)
	w3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*float64)(unsafe.Add(a, uint32(r)+48)) = w3
	ua = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*uint8)(unsafe.Add(a, uint32(r)+19)) = uint8(ua)
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(cF)
	cG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[569])))
	if cG != 0 {
		goto cw
	}
	le = Fn10115(m, 895144)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = base.F64_convert_i32_u(le)
	gk = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = gk
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = gk
	ub = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = ub
	uc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = uc
	ud = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = ud
	Fn9394(m, b+7744, b+1872, 2613336, b+1856)
	a = m.M
	lf = m.ExcPending
	if lf != 0 {
		goto a
	}
cx:
	ue = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = ue
	uf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = uf
	ug = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[407])))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = ug
	uh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = uh
	ui = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = ui
	uj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = uj
	Fn9870(m, b+7744, b+1840, b+1824, b+1808)
	a = m.M
	lg = m.ExcPending
	if lg != 0 {
		goto a
	}
	j = D
	goto m
D:
	fa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319]))) = fa
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320]))) = fa
	goto E
C:
	qB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[418])))
	if qB != 0 {
		goto cy
	}
	wm = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[417])))
	if base.I32_trunc_sat_f64_u(wm) == 0 {
		goto cz
	}
cy:
	Fn10117(m)
	a = m.M
	qC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[417])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = qC
	qD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[418])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = qD
	Fn9116(m, b+7744, b+2416)
	a = m.M
	jA = m.ExcPending
	if jA != 0 {
		goto a
	}
cz:
	qE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = qE
	qF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = qF
	Fn10157(m, b+7744, b+2400, 894136, 6114048)
	a = m.M
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[410]))) = a8
	ev = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[409]))) = ev
	ew = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[417]))) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[418]))) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[414]))) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[413]))) = ev
	ex = a8 & 4294967295
	if ex == 72 {
		goto cA
	}
	qG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = qG
	qH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[410])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = qH
	Fn9115(m, b+7744, b+2384)
	a = m.M
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
	ey = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[418]))) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[417]))) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = ey
	Fn10116(m, b+2368)
	a = m.M
cA:
	wn = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[413])))
	cd = base.I32_trunc_sat_f64_u(wn)
	aM = c + cd
	i = 0
o:
	if ex != 72 {
		goto cB
	}
	ce = *(*int32)(unsafe.Add(a, uint32(aM)))
	if ce <= i {
		goto Q
	}
	if uint32(ce) <= uint32(i) {
		goto R
	}
	jD = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	if uint32(jD) <= uint32(i) {
		goto R
	}
	jE = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	O = *(*int64)(unsafe.Add(a, uint32(c+jE+i<<3)))
	if O == 0 {
		goto R
	}
	if 18444492273895866367 < uint64(O) {
		goto cC
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320]))) = O
S:
	eD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = eD
	qR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = qR
	if base.I32_wrap_i64(eD) != 0 {
		goto cD
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[477]))) = base.F64_convert_i32_u(cd)
	eE = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[478]))) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = eE
	qS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[477])))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = qS
	Fn9424(m, b+7744, b+1712, i)
	a = m.M
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	qT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = qT
	qU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = qU
cD:
	z = i + 1
	ag = b + 5504
T:
	eF = *(*int64)(unsafe.Add(a, uint32(ag)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = eF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[416]))) = eF
	a9 = *(*int64)(unsafe.Add(a, uint32(ag)+8))
	ba = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[415]))) = a9
	hc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	A = base.I32_wrap_i64(a9)
	if uint32(A+-80) < 12 {
		be = ba
		goto aK
	}
	eG = 0
	if A == 72 {
		aB = eG
		goto aL
	}
	if A == 195 {
		aB = eG
		goto aL
	}
	qV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = qV
	qW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = qW
	Fn9115(m, b+7744, b+1696)
	a = m.M
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	eH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = eH
	Fn10116(m, b+1680)
	a = m.M
	wq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	cg = base.I32_trunc_sat_f64_u(wq)
	bb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159])))
	eJ = bb & 4294967295
	if eJ != 0 {
		goto aM
	}
	if cg != 0 {
		goto aM
	}
	aB = bb
aL:
	if A != 72 {
		be = aB
		goto aK
	}
	ch = base.I32_trunc_sat_f64_u(hc)
	aO = c + ch
	jN = *(*int32)(unsafe.Add(a, uint32(aO)))
	if jN == 0 {
		goto p
	}
	jO = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	if jO == 0 {
		goto p
	}
	jP = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	Q = *(*int64)(unsafe.Add(a, uint32(c+jP)))
	if Q == 0 {
		goto p
	}
	if 18444492273895866367 < uint64(Q) {
		goto cE
	}
	bd = 1
	bH = base.F64_reinterpret_i64(Q)
aN:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = bd
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = bH
	bf = aB
aO:
	eP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[541]))) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = eP
	if A != 72 {
		goto cF
	}
	ci = base.I32_trunc_sat_f64_u(hc)
	aP = c + ci
	jT = *(*int32)(unsafe.Add(a, uint32(aP)))
	if uint32(jT) < 2 {
		goto U
	}
	jU = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	if uint32(jU) <= 1 {
		goto U
	}
	jV = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	R = *(*int64)(unsafe.Add(a, uint32(c+jV)+8))
	if R == 0 {
		goto U
	}
	if 18444492273895866367 < uint64(R) {
		goto cG
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320]))) = R
V:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = bg
	rj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = rj
	if base.I32_wrap_i64(bg) != 0 {
		e0 = bg
		goto cH
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[485]))) = base.F64_convert_i32_u(ci)
	eY = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[486]))) = eY
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = eY
	rk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[485])))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = rk
	Fn9424(m, b+7744, b+1488, 1)
	a = m.M
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = eZ
	rl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = rl
	e0 = eZ
cH:
	wu = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[162])))
	e1 = e0
	he = wu
cI:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = e1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = he
	cj = 0
	e2 = bf
cJ:
	if e2 != 0 {
		goto cK
	}
	if cj == 0 {
		goto cL
	}
cK:
	Fn10117(m)
	a = m.M
	rm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = rm
	rn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = rn
	Fn9116(m, b+7744, b+1472)
	a = m.M
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
cL:
	ro = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	if ro != 1 {
		goto aP
	}
	rp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if rp != 1 {
		goto aP
	}
	wv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	ww = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_ge(wv, ww) != 0 {
		i = z
		goto o
	}
cM:
	wx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[407])))
	j4 = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(wx))+12))
	if j4 == 0 {
		goto cN
	}
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[407])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = e4
	e5 = 4682411004372451328
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[492]))) = e5
	e6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[491]))) = e6
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = e4
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = e3
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = e5
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = e6
	Fn9303(m, b+7744, b+1424, b+1408, -378767545)
	a = m.M
	j5 = m.ExcPending
	if j5 != 0 {
		goto a
	}
	ru = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = ru
	rv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = rv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = e
	rw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[541])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = rw
	rx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[542])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = rx
	ck = 4
	Fn9120(m, b+7744, ck)
	a = m.M
	ry = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = ry
	rz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = rz
	wy = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	t = c + base.I32_trunc_sat_f64_u(wy)
	wz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*float64)(unsafe.Add(a, uint32(t)+24)) = wz
	rA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	*(*uint8)(unsafe.Add(a, uint32(t)+16)) = uint8(rA)
	*(*uint8)(unsafe.Add(a, uint32(t)+17)) = uint8(x)
	j6 = 451
	*(*uint16)(unsafe.Add(a, uint32(t)+18)) = uint16(j6)
	*(*float64)(unsafe.Add(a, uint32(t)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(t)+40)) = 4695931905017643008
	*(*int64)(unsafe.Add(a, uint32(t)+48)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(ck)
	cl = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[570])))
	if cl != 0 {
		goto cO
	}
	j7 = Fn10115(m, 895048)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = base.F64_convert_i32_u(j7)
	e7 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = e7
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = e7
	rB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = rB
	rC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = rC
	rD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = rD
	Fn9394(m, b+7744, b+1392, 2613192, b+1376)
	a = m.M
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
cP:
	rE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = rE
	rF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = rF
	rG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[407])))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = rG
	rH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = rH
	rI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = rI
	rJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = rJ
	Fn9870(m, b+7744, b+1360, b+1344, b+1328)
	a = m.M
	j9 = m.ExcPending
	if j9 != 0 {
		goto a
	}
	i = z
	goto o
bZ:
	qv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[417])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = qv
	qw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[418])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = qw
	Fn9207(m, b+7744, b+2448)
	a = m.M
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	qx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = qx
	qy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = qy
	wl = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[417])))
	aL = c + base.I32_trunc_sat_f64_u(wl)
	jw = *(*int32)(unsafe.Add(a, uint32(aL)))
	if uint32(jw) < 3 {
		goto W
	}
	jx = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	if uint32(jx) <= 2 {
		goto W
	}
	jy = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	N = *(*int64)(unsafe.Add(a, uint32(c+jy)+16))
	if N == 0 {
		goto W
	}
	if 18444492273895866367 < uint64(N) {
		goto cQ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = N
X:
	eu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[506])))
	if 1 < uint64(eu+-1) {
		goto cR
	}
	g8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[505])))
	g9 = float64(0)
	if base.F64_gt(g8, g9)|base.F64_lt(g8, g9) != 1 {
		B = h
		ah = b + 5408
		goto F
	}
	goto C
b0:
	if L&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[320]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(L)), float64(2.251799813685248e+15))
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319]))) = int64(uint64(L)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[320]))) = base.F64_convert_i32_u(base.I32_wrap_i64(L))
	goto E
W:
	et = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = et
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = et
	goto X
cQ:
	if N&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(N)), float64(2.251799813685248e+15))
		goto X
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = int64(uint64(N)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = base.F64_convert_i32_u(base.I32_wrap_i64(N))
	goto X
cR:
	cc = b + 5408
	if eu == 0 {
		B = h
		ah = cc
		goto F
	}
	qz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[506])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = qz
	qA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[505])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = qA
	jz = Fn10003(m, b+2432)
	a = m.M
	if jz == 0 {
		B = h
		ah = cc
		goto F
	}
	goto C
R:
	eC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319]))) = eC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320]))) = eC
	goto S
Q:
	qO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[418])))
	if qO != 0 {
		goto cS
	}
	wp = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[417])))
	if base.I32_trunc_sat_f64_u(wp) == 0 {
		goto B
	}
cS:
	Fn10117(m)
	a = m.M
	qP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[417])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = qP
	qQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[418])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = qQ
	Fn9116(m, b+7744, b+2320)
	a = m.M
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
	goto B
cB:
	qI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[417])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = qI
	qJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[418])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = qJ
	Fn9207(m, b+7744, b+2352)
	a = m.M
	jF = m.ExcPending
	if jF != 0 {
		goto a
	}
	qK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = qK
	qL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = qL
	wo = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[417])))
	aN = c + base.I32_trunc_sat_f64_u(wo)
	jG = *(*int32)(unsafe.Add(a, uint32(aN)))
	if uint32(jG) < 3 {
		goto Y
	}
	jH = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	if uint32(jH) <= 2 {
		goto Y
	}
	jI = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	P = *(*int64)(unsafe.Add(a, uint32(c+jI)+16))
	if P == 0 {
		goto Y
	}
	if 18444492273895866367 < uint64(P) {
		goto cT
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = P
Z:
	eB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[509])))
	if 1 < uint64(eB+-1) {
		goto cU
	}
	ha = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[508])))
	hb = float64(0)
	if base.F64_gt(ha, hb)|base.F64_lt(ha, hb) != 1 {
		z = i
		ag = b + 5408
		goto T
	}
	goto Q
cC:
	if O&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[320]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(O)), float64(2.251799813685248e+15))
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319]))) = int64(uint64(O)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[320]))) = base.F64_convert_i32_u(base.I32_wrap_i64(O))
	goto S
Y:
	eA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = eA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = eA
	goto Z
cT:
	if P&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(P)), float64(2.251799813685248e+15))
		goto Z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = int64(uint64(P)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = base.F64_convert_i32_u(base.I32_wrap_i64(P))
	goto Z
cU:
	cf = b + 5408
	if eB == 0 {
		z = i
		ag = cf
		goto T
	}
	qM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[509])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = qM
	qN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[508])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = qN
	jJ = Fn10003(m, b+2336)
	a = m.M
	if jJ == 0 {
		z = i
		ag = cf
		goto T
	}
	goto Q
U:
	eX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319]))) = eX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320]))) = eX
	goto V
aM:
	rd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = rd
	re = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = re
	Fn9207(m, b+7744, b+1648)
	a = m.M
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	eV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = eW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[541]))) = eW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = eV
	rf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = rf
	rg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = rg
	Fn9207(m, b+7744, b+1632)
	a = m.M
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	rh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = rh
	ri = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = ri
	cj = base.B2i32(eJ == 0) | base.B2i32(cg != 0)
	e2 = bb
	goto cJ
aK:
	if A&-129 != 67 {
		goto cV
	}
	eL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[482]))) = eL
	eM = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[481]))) = eM
	q0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = q0
	q1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = q1
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = eL
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = eM
	Fn9060(m, b+7744, b+1584, b+1568)
	a = m.M
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	q2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = q2
	q3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = q3
	bf = be
	goto aO
p:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[511]))) = base.F64_convert_i32_u(ch)
	eK = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[512]))) = eK
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = eK
	qY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[511])))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = qY
	Fn9424(m, b+7744, b+1664, 0)
	a = m.M
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	qZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	ws = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	bd = qZ
	bH = ws
	goto aN
cE:
	if Q&4398046511104 == 0 {
		goto cW
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[320]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(Q)), float64(2.251799813685248e+15))
	qX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	wr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	bc = qX
	hd = wr
cX:
	if base.I32_wrap_i64(bc) != 0 {
		bd = bc
		bH = hd
		goto aN
	}
	goto p
cW:
	bc = int64(uint64(Q)>>43) & 255
	hd = base.F64_convert_i32_u(base.I32_wrap_i64(Q))
	goto cX
cV:
	eN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[483]))) = eN
	eO = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[484]))) = eO
	q4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = q4
	q5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = q5
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = eO
	Fn9878(m, b+7744, b+1616, b+1600)
	a = m.M
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	q6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = q6
	q7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = q7
	bf = be
	goto aO
cF:
	if A&-129 != 67 {
		goto cY
	}
	eR = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[489]))) = eR
	eS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[490]))) = eS
	q8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = q8
	q9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = q9
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = eS
	Fn9060(m, b+7744, b+1520, b+1504)
	a = m.M
	jW = m.ExcPending
	if jW != 0 {
		goto a
	}
cZ:
	rc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	wt = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	e1 = rc
	he = wt
	goto cI
cG:
	if R&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[320]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(R)), float64(2.251799813685248e+15))
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319]))) = int64(uint64(R)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[320]))) = base.F64_convert_i32_u(base.I32_wrap_i64(R))
	goto V
cY:
	eT = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[493]))) = eT
	eU = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[494]))) = eU
	ra = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = ra
	rb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = rb
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = eU
	Fn9878(m, b+7744, b+1552, b+1536)
	a = m.M
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
	goto cZ
aP:
	rq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = rq
	rr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = rr
	rs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = rs
	rt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = rt
	j2 = Fn10149(m, b+1456, b+1440)
	a = m.M
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
	if uint32(j2) < 2 {
		i = z
		goto o
	}
	goto cM
cN:
	rK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[542])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = rK
	rL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[541])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = rL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = e
	cm = 4
	Fn9120(m, b+7744, cm)
	a = m.M
	rM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = rM
	rN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = rN
	wA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	u = c + base.I32_trunc_sat_f64_u(wA)
	wB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[162])))
	*(*float64)(unsafe.Add(a, uint32(u)+24)) = wB
	rO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163])))
	*(*uint8)(unsafe.Add(a, uint32(u)+16)) = uint8(rO)
	*(*uint8)(unsafe.Add(a, uint32(u)+17)) = uint8(x)
	ka = 451
	*(*uint16)(unsafe.Add(a, uint32(u)+18)) = uint16(ka)
	*(*float64)(unsafe.Add(a, uint32(u)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(u)+40)) = 4695931905017643008
	*(*int64)(unsafe.Add(a, uint32(u)+48)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(cm)
	cn = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[571])))
	if cn != 0 {
		goto c0
	}
	kb = Fn10115(m, 895096)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = base.F64_convert_i32_u(kb)
	e8 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = e8
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = e8
	rP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = rP
	rQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = rQ
	rR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = rR
	Fn9394(m, b+7744, b+1312, 2613264, b+1296)
	a = m.M
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
c1:
	ar = Fn10049(m, y, 72)
	a = m.M
	as = c + ar
	*(*int64)(unsafe.Add(a, uint32(as)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = ar + 16
	co = 0
	*(*int32)(unsafe.Add(a, uint32(as))) = co
	rS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = rS
	rT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = rT
	Fn10109(m, ar, co, b+1280)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = base.F64_convert_i32_u(ar)
	e9 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = e9
	rU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[407])))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = rU
	rV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = rV
	rW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = rW
	Fn9301(m, b+7744, b+1264, b+1248)
	a = m.M
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	i = z
	goto o
cO:
	*(*uint16)(unsafe.Add(a, uint32(t)+6)) = uint16(cl)
	goto cP
c0:
	*(*uint16)(unsafe.Add(a, uint32(u)+6)) = uint16(cn)
	goto c1
G:
	fv = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319]))) = fv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320]))) = fv
	goto H
aA:
	sj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = sj
	sk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = sk
	Fn9207(m, b+7744, b+1168)
	a = m.M
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
	ft = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = fu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[540]))) = fu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[539]))) = ft
	sl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = sl
	sm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = sm
	Fn9207(m, b+7744, b+1152)
	a = m.M
	ks = m.ExcPending
	if ks != 0 {
		goto a
	}
	sn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = sn
	so = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = so
	cs = base.B2i32(fh == 0) | base.B2i32(cp != 0)
	fA = bj
	goto b7
ay:
	if C&-129 != 67 {
		goto c2
	}
	fj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[451]))) = fj
	fk = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[452]))) = fk
	r6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = r6
	r7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = r7
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = fk
	Fn9060(m, b+7744, b+1104, b+1088)
	a = m.M
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	r8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = r8
	r9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = r9
	bn = bm
	goto aC
l:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[448]))) = base.F64_convert_i32_u(cq)
	fi = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[449]))) = fi
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = fi
	r4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[448])))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = r4
	Fn9424(m, b+7744, b+1184, 0)
	a = m.M
	kj = m.ExcPending
	if kj != 0 {
		goto a
	}
	r5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	wE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	bl = r5
	bI = wE
	goto aB
b2:
	if S&4398046511104 == 0 {
		goto c3
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[320]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(S)), float64(2.251799813685248e+15))
	r3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	wD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	bk = r3
	hg = wD
c4:
	if base.I32_wrap_i64(bk) != 0 {
		bl = bk
		bI = hg
		goto aB
	}
	goto l
c3:
	bk = int64(uint64(S)>>43) & 255
	hg = base.F64_convert_i32_u(base.I32_wrap_i64(S))
	goto c4
c2:
	fl = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[453]))) = fl
	fm = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[454]))) = fm
	sa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = sa
	sb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = sb
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = fl
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = fm
	Fn9878(m, b+7744, b+1136, b+1120)
	a = m.M
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	sc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = sc
	sd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = sd
	bn = bm
	goto aC
b3:
	if C&-129 != 67 {
		goto c5
	}
	fp = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[461]))) = fp
	fq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[462]))) = fq
	se = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = se
	sf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = sf
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = fp
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = fq
	Fn9060(m, b+7744, b+1040, b+1024)
	a = m.M
	kp = m.ExcPending
	if kp != 0 {
		goto a
	}
c6:
	si = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	wF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	fz = si
	hh = wF
	goto b6
b4:
	if T&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[320]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(T)), float64(2.251799813685248e+15))
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319]))) = int64(uint64(T)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[320]))) = base.F64_convert_i32_u(base.I32_wrap_i64(T))
	goto H
c5:
	fr = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[464]))) = fr
	fs = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[463]))) = fs
	sg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = sg
	sh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = sh
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = fr
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = fs
	Fn9878(m, b+7744, b+1072, b+1056)
	a = m.M
	kq = m.ExcPending
	if kq != 0 {
		goto a
	}
	goto c6
aD:
	sw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = sw
	sx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = sx
	sy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = sy
	sz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = sz
	kv = Fn10149(m, b+976, b+960)
	a = m.M
	kw = m.ExcPending
	if kw != 0 {
		goto a
	}
	if uint32(kv) < 2 {
		h = B
		goto k
	}
	goto ca
cb:
	sT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[539])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = sT
	sU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[540])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = sU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = e
	sV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = sV
	sW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = sW
	cv = 4
	Fn9120(m, b+7744, cv)
	a = m.M
	sX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = sX
	sY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = sY
	wN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	q = c + base.I32_trunc_sat_f64_u(wN)
	wO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[162])))
	*(*float64)(unsafe.Add(a, uint32(q)+24)) = wO
	sZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163])))
	*(*float64)(unsafe.Add(a, uint32(q)+32)) = e
	*(*uint8)(unsafe.Add(a, uint32(q)+16)) = uint8(sZ)
	*(*int64)(unsafe.Add(a, uint32(q)+40)) = 4695931905017643008
	*(*uint8)(unsafe.Add(a, uint32(q)+17)) = uint8(x)
	kD = 195
	*(*uint8)(unsafe.Add(a, uint32(q)+18)) = uint8(kD)
	wP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*float64)(unsafe.Add(a, uint32(q)+48)) = wP
	s0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	*(*uint8)(unsafe.Add(a, uint32(q)+19)) = uint8(s0)
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(cv)
	cw = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[572])))
	if cw != 0 {
		goto c7
	}
	kE = Fn10115(m, 895000)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[471]))) = base.F64_convert_i32_u(kE)
	fG = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[472]))) = fG
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fG
	s1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = s1
	s2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = s2
	s3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[471])))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = s3
	Fn9394(m, b+7744, b+832, 2613120, b+816)
	a = m.M
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
c8:
	at = Fn10049(m, y, 72)
	a = m.M
	au = c + at
	*(*int64)(unsafe.Add(a, uint32(au)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = at + 16
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(au))) = cx
	s4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = s4
	s5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = s5
	Fn10109(m, at, cx, b+800)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[474]))) = base.F64_convert_i32_u(at)
	fH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[475]))) = fH
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = fH
	s6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[407])))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = s6
	s7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = s7
	s8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[474])))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = s8
	Fn9301(m, b+7744, b+784, b+768)
	a = m.M
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
	h = B
	goto k
cc:
	*(*uint16)(unsafe.Add(a, uint32(p)+6)) = uint16(cu)
	goto cd
c7:
	*(*uint16)(unsafe.Add(a, uint32(q)+6)) = uint16(cw)
	goto c8
cg:
	if f == 0 {
		goto b
	}
	s9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = s9
	ta = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = ta
	kH = Fn10003(m, b+2304)
	a = m.M
	if kH == 0 {
		goto b
	}
	goto ch
L:
	fP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319]))) = fP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320]))) = fP
	goto M
K:
	tl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[418])))
	if tl != 0 {
		goto c9
	}
	wS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[417])))
	if base.I32_trunc_sat_f64_u(wS) == 0 {
		goto b
	}
c9:
	Fn10117(m)
	a = m.M
	tm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[417])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = tm
	tn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[418])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = tn
	Fn9116(m, b+7744, b+2208)
	a = m.M
	kR = m.ExcPending
	if kR != 0 {
		goto a
	}
	goto b
cj:
	tf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[417])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = tf
	tg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[418])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = tg
	Fn9207(m, b+7744, b+2240)
	a = m.M
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	th = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = th
	ti = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = ti
	wR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[417])))
	aT = c + base.I32_trunc_sat_f64_u(wR)
	kN = *(*int32)(unsafe.Add(a, uint32(aT)))
	if uint32(kN) < 3 {
		goto aa
	}
	kO = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	if uint32(kO) <= 2 {
		goto aa
	}
	kP = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	V = *(*int64)(unsafe.Add(a, uint32(c+kP)+16))
	if V == 0 {
		goto aa
	}
	if 18444492273895866367 < uint64(V) {
		goto da
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = V
ab:
	fO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	if 1 < uint64(fO+-1) {
		goto db
	}
	hj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	hk = float64(0)
	if base.F64_gt(hj, hk)|base.F64_lt(hj, hk) != 1 {
		D = j
		ai = b + 5408
		goto N
	}
	goto K
ck:
	if U&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[320]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(U)), float64(2.251799813685248e+15))
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319]))) = int64(uint64(U)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[320]))) = base.F64_convert_i32_u(base.I32_wrap_i64(U))
	goto M
aa:
	fN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = fN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = fN
	goto ab
da:
	if V&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(V)), float64(2.251799813685248e+15))
		goto ab
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = int64(uint64(V)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = base.F64_convert_i32_u(base.I32_wrap_i64(V))
	goto ab
db:
	cA = b + 5408
	if fO == 0 {
		D = j
		ai = cA
		goto N
	}
	tj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = tj
	tk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = tk
	kQ = Fn10003(m, b+2224)
	a = m.M
	if kQ == 0 {
		D = j
		ai = cA
		goto N
	}
	goto K
O:
	ga = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319]))) = ga
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320]))) = ga
	goto P
aG:
	tK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = tK
	tL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = tL
	Fn9207(m, b+7744, b+2128)
	a = m.M
	k5 = m.ExcPending
	if k5 != 0 {
		goto a
	}
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = f9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = f9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = f8
	tM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = tM
	tN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = tN
	Fn9207(m, b+7744, b+2112)
	a = m.M
	k6 = m.ExcPending
	if k6 != 0 {
		goto a
	}
	tO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = tO
	tP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = tP
	cE = base.B2i32(fW == 0) | base.B2i32(cB != 0)
	gf = bs
	goto cr
aE:
	if E&-129 != 67 {
		goto dc
	}
	fY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = fY
	fZ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = fZ
	tx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = tx
	ty = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = ty
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = fY
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = fZ
	Fn9060(m, b+7744, b+2064, b+2048)
	a = m.M
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
	tz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = tz
	tA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = tA
	bw = bv
	goto aI
n:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = base.F64_convert_i32_u(cC)
	fX = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = fX
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = fX
	tv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = tv
	Fn9424(m, b+7744, b+2144, 0)
	a = m.M
	kX = m.ExcPending
	if kX != 0 {
		goto a
	}
	tw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	wV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	bu = tw
	bJ = wV
	goto aH
cm:
	if W&4398046511104 == 0 {
		goto dd
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[320]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(W)), float64(2.251799813685248e+15))
	tu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	wU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	bt = tu
	hm = wU
de:
	if base.I32_wrap_i64(bt) != 0 {
		bu = bt
		bJ = hm
		goto aH
	}
	goto n
dd:
	bt = int64(uint64(W)>>43) & 255
	hm = base.F64_convert_i32_u(base.I32_wrap_i64(W))
	goto de
dc:
	f0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = f0
	f1 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = f1
	tB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = tB
	tC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = tC
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = f0
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = f1
	Fn9878(m, b+7744, b+2096, b+2080)
	a = m.M
	kZ = m.ExcPending
	if kZ != 0 {
		goto a
	}
	tD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = tD
	tE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = tE
	bw = bv
	goto aI
cn:
	if E&-129 != 67 {
		goto df
	}
	f4 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = f4
	f5 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))) = f5
	tF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = tF
	tG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = tG
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = f4
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = f5
	Fn9060(m, b+7744, b+2000, b+1984)
	a = m.M
	k3 = m.ExcPending
	if k3 != 0 {
		goto a
	}
dg:
	tJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	wW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	ge = tJ
	hn = wW
	goto cq
co:
	if X&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[320]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(X)), float64(2.251799813685248e+15))
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319]))) = int64(uint64(X)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[320]))) = base.F64_convert_i32_u(base.I32_wrap_i64(X))
	goto P
df:
	f6 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = f6
	f7 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = f7
	tH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = tH
	tI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = tI
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = f6
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = f7
	Fn9878(m, b+7744, b+2032, b+2016)
	a = m.M
	k4 = m.ExcPending
	if k4 != 0 {
		goto a
	}
	goto dg
aJ:
	tX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = tX
	tY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = tY
	tZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = tZ
	t0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = t0
	k9 = Fn10149(m, b+1936, b+1920)
	a = m.M
	la = m.ExcPending
	if la != 0 {
		goto a
	}
	if uint32(k9) < 2 {
		j = D
		goto m
	}
	goto cu
cv:
	uk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = uk
	ul = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = ul
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = e
	um = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = um
	un = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = un
	cH = 4
	Fn9120(m, b+7744, cH)
	a = m.M
	uo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = uo
	up = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = up
	w4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	s = c + base.I32_trunc_sat_f64_u(w4)
	w5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[162])))
	*(*float64)(unsafe.Add(a, uint32(s)+24)) = w5
	uq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163])))
	*(*float64)(unsafe.Add(a, uint32(s)+32)) = e
	*(*uint8)(unsafe.Add(a, uint32(s)+16)) = uint8(uq)
	*(*int64)(unsafe.Add(a, uint32(s)+40)) = 4695931905017643008
	*(*uint8)(unsafe.Add(a, uint32(s)+17)) = uint8(x)
	lh = 195
	*(*uint8)(unsafe.Add(a, uint32(s)+18)) = uint8(lh)
	w6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*float64)(unsafe.Add(a, uint32(s)+48)) = w6
	ur = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	*(*uint8)(unsafe.Add(a, uint32(s)+19)) = uint8(ur)
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(cH)
	cI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[573])))
	if cI != 0 {
		goto dh
	}
	li = Fn10115(m, 895192)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = base.F64_convert_i32_u(li)
	gl = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = gl
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = gl
	us = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = us
	ut = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = ut
	uu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = uu
	Fn9394(m, b+7744, b+1792, 2613408, b+1776)
	a = m.M
	lj = m.ExcPending
	if lj != 0 {
		goto a
	}
di:
	av = Fn10049(m, y, 72)
	a = m.M
	aw = c + av
	*(*int64)(unsafe.Add(a, uint32(aw)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = av + 16
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(aw))) = cJ
	uv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = uv
	uw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = uw
	Fn10109(m, av, cJ, b+1760)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = base.F64_convert_i32_u(av)
	gm = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = gm
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = gm
	ux = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[407])))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = ux
	uy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = uy
	uz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = uz
	Fn9301(m, b+7744, b+1744, b+1728)
	a = m.M
	lk = m.ExcPending
	if lk != 0 {
		goto a
	}
	j = D
	goto m
cw:
	*(*uint16)(unsafe.Add(a, uint32(r)+6)) = uint16(cG)
	goto cx
dh:
	*(*uint16)(unsafe.Add(a, uint32(s)+6)) = uint16(cI)
	goto di
x:
	gJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319]))) = gJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320]))) = gJ
	goto y
at:
	uW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = uW
	uX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = uX
	Fn9207(m, b+7744, b+688)
	a = m.M
	ly = m.ExcPending
	if ly != 0 {
		goto a
	}
	gH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = gI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = gI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = gH
	uY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = uY
	uZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = uZ
	Fn9207(m, b+7744, b+672)
	a = m.M
	lz = m.ExcPending
	if lz != 0 {
		goto a
	}
	u0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = u0
	u1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = u1
	cN = base.B2i32(gv == 0) | base.B2i32(cK != 0)
	gO = bA
	goto bA
ar:
	if G&-129 != 67 {
		goto dj
	}
	gx = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[202]))) = gx
	gy = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203]))) = gy
	uJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = uJ
	uK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = uK
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = gx
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = gy
	Fn9060(m, b+7744, b+624, b+608)
	a = m.M
	lr = m.ExcPending
	if lr != 0 {
		goto a
	}
	uL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = uL
	uM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = uM
	bE = bD
	goto av
i:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[196]))) = base.F64_convert_i32_u(cL)
	gw = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[197]))) = gw
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = gw
	uH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = uH
	Fn9424(m, b+7744, b+704, 0)
	a = m.M
	lq = m.ExcPending
	if lq != 0 {
		goto a
	}
	uI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	w9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	bC = uI
	bK = w9
	goto au
bv:
	if Y&4398046511104 == 0 {
		goto dk
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[320]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(Y)), float64(2.251799813685248e+15))
	uG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	w8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	bB = uG
	hp = w8
dl:
	if base.I32_wrap_i64(bB) != 0 {
		bC = bB
		bK = hp
		goto au
	}
	goto i
dk:
	bB = int64(uint64(Y)>>43) & 255
	hp = base.F64_convert_i32_u(base.I32_wrap_i64(Y))
	goto dl
dj:
	gz = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = gz
	gA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = gA
	uN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = uN
	uO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = uO
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = gz
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = gA
	Fn9878(m, b+7744, b+656, b+640)
	a = m.M
	ls = m.ExcPending
	if ls != 0 {
		goto a
	}
	uP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = uP
	uQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = uQ
	bE = bD
	goto av
bw:
	if G&-129 != 67 {
		goto dm
	}
	gD = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[496]))) = gD
	gE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[495]))) = gE
	uR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = uR
	uS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = uS
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = gD
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = gE
	Fn9060(m, b+7744, b+560, b+544)
	a = m.M
	lw = m.ExcPending
	if lw != 0 {
		goto a
	}
dn:
	uV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	xa = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	gN = uV
	hq = xa
	goto bz
bx:
	if Z&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[320]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(Z)), float64(2.251799813685248e+15))
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319]))) = int64(uint64(Z)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[320]))) = base.F64_convert_i32_u(base.I32_wrap_i64(Z))
	goto y
dm:
	gF = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[442]))) = gF
	gG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[441]))) = gG
	uT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = uT
	uU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = uU
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = gF
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = gG
	Fn9878(m, b+7744, b+592, b+576)
	a = m.M
	lx = m.ExcPending
	if lx != 0 {
		goto a
	}
	goto dn
aw:
	u9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = u9
	va = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = va
	vb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = vb
	vc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = vc
	lC = Fn10149(m, b+496, b+480)
	a = m.M
	lD = m.ExcPending
	if lD != 0 {
		goto a
	}
	if uint32(lC) < 2 {
		g = F
		goto h
	}
	goto bD
bE:
	vs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = vs
	vt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = vt
	vu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = vu
	vv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = vv
	cQ = 4
	Fn9120(m, b+7744, cQ)
	a = m.M
	vw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = vw
	vx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = vx
	xi = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	w = c + base.I32_trunc_sat_f64_u(xi)
	xj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[162])))
	*(*float64)(unsafe.Add(a, uint32(w)+24)) = xj
	vy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = 4607182418800017408
	*(*uint8)(unsafe.Add(a, uint32(w)+16)) = uint8(vy)
	*(*int64)(unsafe.Add(a, uint32(w)+40)) = 4695931905017643008
	lK = 49922
	*(*uint16)(unsafe.Add(a, uint32(w)+17)) = uint16(lK)
	xk = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	*(*float64)(unsafe.Add(a, uint32(w)+48)) = xk
	vz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165])))
	*(*uint8)(unsafe.Add(a, uint32(w)+19)) = uint8(vz)
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(cQ)
	cR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[574])))
	if cR != 0 {
		goto do
	}
	lL = Fn10115(m, 894904)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[498]))) = base.F64_convert_i32_u(lL)
	gU = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499]))) = gU
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = gU
	vA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = vA
	vB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = vB
	vC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[498])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = vC
	Fn9394(m, b+7744, b+352, 2612976, b+336)
	a = m.M
	lM = m.ExcPending
	if lM != 0 {
		goto a
	}
dp:
	ax = Fn10049(m, y, 72)
	a = m.M
	ay = c + ax
	*(*int64)(unsafe.Add(a, uint32(ay)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = ax + 16
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(ay))) = cS
	vD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = vD
	vE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = vE
	Fn10109(m, ax, cS, b+320)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[501]))) = base.F64_convert_i32_u(ax)
	gV = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = gV
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gV
	vF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[407])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = vF
	vG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = vG
	vH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[501])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = vH
	Fn9301(m, b+7744, b+304, b+288)
	a = m.M
	lN = m.ExcPending
	if lN != 0 {
		goto a
	}
	g = F
	goto h
bF:
	*(*uint16)(unsafe.Add(a, uint32(v)+6)) = uint16(cP)
	goto bG
do:
	*(*uint16)(unsafe.Add(a, uint32(w)+6)) = uint16(cR)
	goto dp
}
func Fn9156(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e int32
	_ = b
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[55]))
	d = *(*int32)(unsafe.Add(a, _consts[575]))
	e = *(*int32)(unsafe.Add(a, uint32(c+d+l0*24)+8))
	return e
}
