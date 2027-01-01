package p14

import (
	base "github.com/rin2yh/goreact/internal/engine/base"
	_ "github.com/rin2yh/goreact/internal/engine/p13"
	"unsafe"
)

func Fn44(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var hG, b, hH, hI, hJ, hK, hL, hM, b7, b8, b9, hN, hO, hP, hQ, ca int32
	var hR, hS, cb, cc, cd, ce, hT, hU, hV, cf, cg, ch, hW, aO, hX, hY int32
	var hZ, ci, cj, ck, h0, h1, cl, cm, cn, h2, h3, e, d, aP, h4, h5 int32
	var h6, h7, h8, h9, ia, ib, ic, id, ie, ig, ih, co, ii, cp, cq, aQ int32
	var ad, ij, ik, il, im, ae, in, io, af, cr, cs, ct, f, w, ip, iq int32
	var cu, ir, is, l, it, R, aR, cv, aS, iu, iv, iw, aT, aU, aV, ix int32
	var iy, cw, cx, iz, iA, iB, iC, cy, cz, cA, iD, iE, iF, iG, iH, iI int32
	var iJ, iK, iL, iM, cB, cC, cD, iN, iO, iP, iQ, iR, iS, iT, iU, iV int32
	var iW, iX, iY, cE, cF, aW, ag, iZ, i0, i1, i2, ah, i3, i4, ai, cG int32
	var cH, cI, x, i5, cJ, i6, i7, n, i8, S, aX, cK, aY, i9, ja, jb int32
	var aZ, a0, a1, jc, jd, cL, cM, je, jf, cN, jg, jh, cO, cP, ji, cQ int32
	var jj, cR, cS, a2, aj, jk, jl, jm, jn, ak, jo, jp, al, cT, cU, cV int32
	var y, jq, cW, jr, js, o, jt, T, a3, cX, a4, ju, jv, jw, a5, a6 int32
	var a7, jx, jy, cY, cZ, jz, z, jA, jB, jC, c0, c1, c2, jD, c3, c4 int32
	var c5, jE, c6, c7, a8, am, jF, jG, jH, jI, an, jJ, jK, ao, c8, c9 int32
	var da, A, jL, jM, db, jN, jO, p, jP, U, a9, dc, ba, jQ, jR, jS int32
	var bb, bc, bd, jT, jU, dd, de, jV, jW, jX, jY, jZ, df, j0, j1, j2 int32
	var j3, j4, j5, j6, j7, j8, j9, ka, kb, kc, kd, ke, kf, kg, kh, dg int32
	var dh, be, ap, ki, kj, kk, kl, aq, km, kn, ar, di, dj, dk, V, B int32
	var ko, kp, dl, kq, kr, q, ks, W, bf, dm, bg, kt, ku, kv, bh, bi int32
	var bj, kw, kx, dn, do, ky, kz, kA, kB, kC, kD, dp, kE, dq, dr, ds int32
	var bk, as, kF, kG, kH, kI, C, kJ, dt, at, du, dv, kK, dw, kL, bl int32
	var dx, dy, kM, kN, dz, kO, kP, kQ, kR, dA, dB, dC, kS, kT, kU, kV int32
	var dD, dE, dF, bm, au, kW, kX, kY, X, av, dG, kZ, dH, k0, bn, dI int32
	var dJ, k1, k2, dK, k3, k4, k5, k6, k7, k8, k9, la, lb, lc, bo, ld int32
	var le, lf, lg, lh, dL, dM, li, dN, lj, dO, lk, dP, dQ, bp, aw, ll int32
	var lm, ln, lo, ax, lp, lq, ay, dR, dS, dT, D, lr, dU, ls, lt, r int32
	var lu, Y, bq, dV, br, lv, lw, lx, bs, bt, bu, ly, lz, dW, dX, lA int32
	var lB, dY, dZ, lC, d0, d1, bv, az, lD, lE, lF, lG, aA, lH, lI, aB int32
	var d2, d3, d4, h, lJ, lK, d5, lL, lM, s, lN, Z, bw, d6, bx, lO int32
	var lP, lQ, by, bz, bA, lR, lS, d7, d8, lT, lU, lV, lW, lX, lY, lZ int32
	var l5, d9, l6, ea, eb, l7, l8, l9, ma, ec, mb, ed, ee, mc, md, me int32
	var mf, mg, mh, mi, mj, mk, ml, ef, eg, eh, bB, aC, mm, mn, mo, aa int32
	var aD, ei, mp, ej, mq, bC, ek, el, mr, ms, em, mt, mu, mv, mw, mx int32
	var my, mz, en, mA, eo, ep, bD, aE, mB, mC, mD, mE, aF, mF, mG, aG int32
	var eq, er, es, E, mH, mI, et, mJ, mK, t, mL, ab, bE, eu, bF, mM int32
	var mN, mO, bG, bH, bI, mP, mQ, ev, ew, mR, mS, mT, mU, mV, mW, mX int32
	var mY, mZ, m0, m1, m2, m3, m4, m5, m6, m7, m8, m9, na, ex, ey, bJ int32
	var aH, nb, nc, nd, ne, aI, nf, ng, aJ, ez, eA, eB, F, nh, eC, ni int32
	var nj, u, nk, ac, bK, eD, bL, nl, nm, nn, bM, bN, bO, no, np, eE int32
	var eF, nq, nr, ns, nt, nu, nv, nw, nx, ny, nz, nA, nB, nC, nD, nE int32
	var nF, nG int32
	var c, nH, nI, nJ, nK, g, nL, nM, nN, nO, nP, nQ, nR, nS, nT, nU int64
	var nV, bP, eG, nW, nX, eH, nY, nZ, n0, n1, bQ, n2, n3, n4, eI, eJ int64
	var n5, n6, n7, n8, n9, eK, oa, ob, oc, od, oe, of, og, oh, oi, oj int64
	var ok, ol, om, on, eL, eM, oo, op, eN, oq, or, os, eO, ot, ou, ov int64
	var ow, ox, oy, oz, eP, oA, oB, oC, oD, oE, oF, bR, eQ, oG, oH, eR int64
	var oI, oJ, oK, oL, oM, oN, oO, oP, oQ, oR, oS, oT, oU, oV, oW, oX int64
	var oY, eS, oZ, o0, o1, o2, eT, eU, o3, o4, o5, o6, o7, eV, eW, o8 int64
	var o9, pa, eX, eY, pb, eZ, e0, pc, e1, pd, pe, pf, pg, ph, pi, pj int64
	var pk, pl, pm, pn, po, pp, pq, pr, ps, pt, pu, pv, pw, px, py, pz int64
	var pA, pB, e2, e3, pC, pD, pE, pF, pG, pH, pI, pJ, pK, pL, e4, pM int64
	var e5, e6, pN, pO, e7, pP, pQ, pR, e8, pS, pT, pU, e9, pV, pW, pX int64
	var pY, pZ, p0, p1, p2, p3, p4, p5, p6, p7, p8, p9, qa, qb, qc, fa int64
	var fb, qd, qe, qf, qg, fc, qh, qi, fd, fe, ff, qj, qk, ql, fg, fh int64
	var qm, fi, qn, qo, qp, qq, qr, qs, qt, fj, qu, fk, qv, bS, qw, qx int64
	var fl, qy, qz, qA, qB, fm, fn, qC, qD, fo, fp, qE, fq, qF, qG, qH int64
	var fr, fs, qI, qJ, qK, qL, qM, qN, qO, qP, qQ, qR, qS, ft, fu, qT int64
	var fv, qU, qV, qW, qX, qY, qZ, q0, q1, q2, q3, q4, q5, q6, q7, q8 int64
	var q9, ra, rb, rc, rd, re, rf, rg, fw, rh, ri, rj, rk, rl, rm, rn int64
	var ro, rp, rq, rr, rs, rt, fx, fy, ru, rv, fz, fA, rw, rx, ry, rz int64
	var fB, rA, rB, fC, fD, rC, fE, rD, rE, rF, rG, rH, rI, rJ, rK, rL int64
	var rM, rN, rO, rP, rQ, rR, fF, fG, rS, rT, rU, rV, rW, rX, fH, rY int64
	var rZ, r0, r1, fI, fJ, fK, fL, fM, aK, fN, r2, r3, r4, r5, r6, r7 int64
	var fO, fP, r8, r9, sa, sb, sc, fQ, sd, se, sf, fR, fS, fT, fU, fV int64
	var fW, sg, sh, si, sj, sk, sl, sm, sn, fX, fY, fZ, f0, f1, aL, f2 int64
	var f3, so, sp, sq, sr, ss, st, su, f4, f5, sv, sw, sx, sy, sz, sA int64
	var sB, sC, sD, sE, sF, sG, sH, sI, sJ, sK, f6, f7, sL, sM, sN, sO int64
	var sP, sQ, f8, sR, sS, sT, sU, sV, sW, sX, f9, ga, sY, sZ, s0, gb int64
	var gc, s1, s2, s3, s4, gd, ge, s5, gf, s6, s7, s8, s9, gg, gh, ta int64
	var gi, tb, tc, td, te, tf, tg, th, ti, tj, tk, tl, tm, tn, to, tp int64
	var tq, tr, ts, tt, tu, tv, tw, tx, ty, tz, tA, tB, gj, tC, tD, gk int64
	var gl, tE, tF, gm, gn, tG, tH, gp, gq, tI, tJ, gr, gs, gt, gu, gv int64
	var aM, gw, v, gx, tK, tL, tM, tN, tO, tP, tQ, gy, gz, tR, tS, gA int64
	var gB, gC, tT, tU, tV, tW, gD, gE, tX, gF, gG, tY, gH, tZ, t0, t1 int64
	var t2, t3, gI, gJ, gK, gL, t4, t5, t6, t7, gM, gN, t8, t9, ua, ub int64
	var uc, ud, gO, gP, ue, uf, ug, uh, ui, uj, uk, ul, um, un, uo, up int64
	var uq, ur, us, ut, uu, uv, uw, ux, uy, uz, uA, uB, uC, uD, uE, uF int64
	var uG, uH, uI, uJ, uK, uL, gQ, gR, uM, uN, gS, gT, uO, gU, uP, uQ int64
	var uR, uS, uT, uU, uV, uW, uX, uY, uZ, u0, u1, u2, u3, u4, u5, u6 int64
	var u7, gV, u8, u9, va, gW, gX, vb, vc, vd, ve, vf, vg, vh, vi int64
	var G, gY, bT, gZ, bU, g0, vj, vk, vl, H, g1, bV, g2, g3, g4, g5 float64
	var I, g6, bW, g7, J, g8, bX, g9, K, ha, bY, hb, vm, aN, bZ, hc float64
	var hd, he, vn, vo, hf, hg, vp, vq, vr, vs, L, hh, b0, hi, N, hj float64
	var b1, hk, vt, vu, vv, vw, vx, vy, vz, b2, hl, vA, vB, vC, O, hm float64
	var b3, hn, P, ho, b4, hp, hq, vD, vE, vF, hr, vG, vH, hs, b5, i float64
	var Q, ht, b6, hu, j, vI, hv, hw, vJ, vK, hx, hy, vL, hz, vM, hA float64
	var hB, vN, vO, vP, hC, hD, k, hE, hF, vQ, vR, vS, vT, vU, vV float64
	hG = m.G0
	b = hG - 8336
	m.G0 = b
	if 33030144 <= uint32(b+4160) {
		goto l
	}
	hH = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(hH-(b+4160)) < 131073 {
		goto l
	}
	Fn946(m, b+4160)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
l:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = c
	nH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = nH
	nI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = nI
	Fn2673(m, b+4128, b+3296, 87784, 1409120)
	a = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = 0
	nJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = nJ
	nK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = nK
	g = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if g != 9 {
		goto Q
	}
	nL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = nL
	nM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = nM
	Fn1082(m, b+6272, b+3264)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	nN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = nN
	nO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = nO
R:
	nT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	if nT == 1 {
		b7 = b + 4128
		goto S
	}
	nU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = nU
	nV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = nV
	Fn1125(m, b+6272, b+3248)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	b7 = b + 6272
S:
	G = *(*float64)(unsafe.Add(a, uint32(b7)))
	if base.F64_lt(base.F64_abs(G), float64(9.223372036854776e+18)) == 0 {
		goto T
	}
	b9 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(G))
U:
	bP = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = bP
	bU = base.F64_convert_i32_u(int32(uint32(b9)>>7) & 1)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = bU
	eG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = eG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = eG
	g0 = float64(0)
	if base.F64_gt(bU, g0)|base.F64_lt(bU, g0) != 0 {
		goto V
	}
	hN = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if hN != 7 {
		goto W
	}
	vj = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(vj) == 0 {
		goto m
	}
W:
	nW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = nW
	nX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = nX
	Fn2673(m, b+6272, b+3232, 87816, 1409264)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	hP = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	if hP != 7 {
		goto m
	}
	vk = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	if base.I32_trunc_sat_f64_u(vk) == 0 {
		g3 = float64(0)
		goto X
	}
m:
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+4064)) = base.F64_convert_i32_u(l1)
	hQ = *(*int32)(unsafe.Add(a, _consts[11]))
	ca = hQ + l1
	eH = int64(*(*uint8)(unsafe.Add(a, uint32(ca)+2672)))
	vl = *(*float64)(unsafe.Add(a, uint32(ca)+2664))
	*(*float64)(unsafe.Add(a, uint32(b)+4048)) = vl
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = eH
	nY = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = nY
	Fn2673(m, b+4032, b+3216, 69896, 1409336)
	a = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	nZ = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	if nZ == 1 {
		cb = b + 4032
		goto Y
	}
	n0 = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = n0
	n1 = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = n1
	Fn1125(m, b+6272, b+3200)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	cb = b + 6272
Y:
	H = *(*float64)(unsafe.Add(a, uint32(cb)))
	if base.F64_lt(base.F64_abs(H), float64(9.223372036854776e+18)) == 0 {
		goto Z
	}
	cd = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(H))
aa:
	ce = 1
	g3 = base.F64_convert_i32_u(int32(uint32(cd)>>(uint(ce)%32)) & ce)
X:
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = g3
V:
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = bQ
	n2 = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n2
	if 1 < uint64(bQ+-1) {
		goto ab
	}
	g4 = *(*float64)(unsafe.Add(a, uint32(b)+4080))
	g5 = float64(0)
	if base.F64_gt(g4, g5)|base.F64_lt(g4, g5) == 1 {
		goto n
	}
e:
	aO = base.I32_wrap_i64(g)
	if aO != 9 {
		goto ac
	}
	od = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = od
	oe = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = oe
	Fn1082(m, b+6272, b+3072)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	of = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = of
	og = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = og
ad:
	ol = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	if ol == 1 {
		ci = b + 4128
		goto ae
	}
	om = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = om
	on = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = on
	Fn1125(m, b+6272, b+3056)
	a = m.M
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	ci = b + 6272
ae:
	J = *(*float64)(unsafe.Add(a, uint32(ci)))
	if base.F64_lt(base.F64_abs(J), float64(9.223372036854776e+18)) == 0 {
		goto af
	}
	ck = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(J))
ag:
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = base.F64_convert_i32_u(int32(uint32(ck)>>5) & 1)
	if aO == 0 {
		goto ah
	}
	eL = 4674752905884991488
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = eL
	eM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = eM
	oo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = oo
	op = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = op
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = eL
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = eM
	Fn1266(m, b+6272, b+3040, b+3024, -1554927784)
	a = m.M
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	eN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = eN
	oq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = oq
	if eN == 1 {
		cl = b + 4016
		goto ai
	}
	or = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = or
	os = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = os
	Fn1125(m, b+8320, b+3008)
	a = m.M
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	cl = b + 8320
ai:
	K = *(*float64)(unsafe.Add(a, uint32(cl)))
	if base.F64_lt(base.F64_abs(K), float64(9.223372036854776e+18)) == 0 {
		goto aj
	}
	cn = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(K))
ak:
	eO = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = eO
	*(*float64)(unsafe.Add(a, uint32(b)+3680)) = base.F64_convert_i32_s(cn & -33)
	ot = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = ot
	ou = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = ou
	ov = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = ov
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = eO
	Fn1576(m, b+6272, b+2992, 32888, b+2976, 1409552, 1)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	ow = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ow
	ox = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ox
	h3 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h3 != 7 {
		goto o
	}
	vm = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(vm) != 0 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 37
	aN = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aN
	e = *(*int32)(unsafe.Add(a, _consts[11]))
	d = e + l1
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2048)))
	bZ = *(*float64)(unsafe.Add(a, uint32(d)+2040))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = base.I64_extend_i32_u(aP) & 255
	if 1 < uint32((aP+-1)&255) {
		goto al
	}
	hc = float64(0)
	if base.F64_gt(bZ, hc)|base.F64_lt(bZ, hc) == 1 {
		goto p
	}
q:
	tP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = tP
	tQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = tQ
	Fn2673(m, b+6272, b+672, 69592, 1410632)
	a = m.M
	mv = m.ExcPending
	if mv != 0 {
		goto a
	}
	gy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = gz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = gz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = gy
	tR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = tR
	tS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = tS
	Fn2673(m, b+6272, b+656, 106808, 1410704)
	a = m.M
	mw = m.ExcPending
	if mw != 0 {
		goto a
	}
	gA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = gB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = gB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = gA
	gC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	if 1 < uint64(gC+-1) {
		goto am
	}
	hE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	hF = float64(0)
	if base.F64_gt(hE, hF)|base.F64_lt(hE, hF) == 1 {
		goto r
	}
s:
	vd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = vd
	ve = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ve
	Fn129(m, b+6272, l1, b+32)
	a = m.M
	nF = m.ExcPending
	if nF != 0 {
		goto a
	}
	vf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = vf
	vg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = vg
	vh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b))) = vh
	vi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = vi
	Fn46(m, l0, l1, b+16, b)
	a = m.M
	nG = m.ExcPending
	if nG != 0 {
		goto a
	}
b:
	m.G0 = b + 8336
	return
a:
	return
Q:
	nP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = nP
	nQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = nQ
	Fn2673(m, b+6272, b+3280, 32888, 1409192)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	nR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = nR
	nS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = nS
	goto R
T:
	if 9218868437227405311 < base.I64_reinterpret_f64(G)&9223372036854775807 {
		b8 = 0
		goto an
	}
	gY = float64(4.294967296e+09)
	bT = base.F64_copysign(base.F64_sub(G, base.F64_mul(base.F64_trunc(base.F64_mul(G, float64(2.3283064365386963e-10))), gY)), G)
	if base.F64_lt(bT, float64(0)) != 0 {
		goto ao
	}
	gZ = bT
ap:
	b8 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(gZ))
an:
	b9 = b8
	goto U
ao:
	gZ = base.F64_add(bT, gY)
	goto ap
Z:
	if 9218868437227405311 < base.I64_reinterpret_f64(H)&9223372036854775807 {
		cc = 0
		goto aq
	}
	g1 = float64(4.294967296e+09)
	bV = base.F64_copysign(base.F64_sub(H, base.F64_mul(base.F64_trunc(base.F64_mul(H, float64(2.3283064365386963e-10))), g1)), H)
	if base.F64_lt(bV, float64(0)) != 0 {
		goto ar
	}
	g2 = bV
as:
	cc = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g2))
aq:
	cd = cc
	goto aa
ar:
	g2 = base.F64_add(bV, g1)
	goto as
t:
	vI = *(*float64)(unsafe.Add(a, uint32(d)+2056))
	*(*float64)(unsafe.Add(a, uint32(l2))) = vI
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2064)))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = base.I64_extend_i32_u(bo) & 255
	if 1 < uint32((bo+-1)&255) {
		goto at
	}
	hv = *(*float64)(unsafe.Add(a, uint32(l2)))
	hw = float64(0)
	if base.F64_gt(hv, hw)|base.F64_lt(hv, hw) == 1 {
		goto u
	}
v:
	gp = 7
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = gp
	gq = 0
	*(*int64)(unsafe.Add(a, uint32(l2))) = gq
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = gq
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = gp
au:
	ef = 72
	eg = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	eh = int32(*(*uint16)(unsafe.Add(a, uint32(eg<<1)+uint32(_consts[13]))))
	bB = eg * 12
	aC = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[14])))
	mm = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[15])))
	if uint32(mm) <= uint32(aC) {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[14]))) = aC + eh
	mn = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*uint8)(unsafe.Add(a, uint32(mn+int32(uint32(aC)>>4)))) = uint8(ef)
	aa = aC
aw:
	aD = e + aa
	*(*int64)(unsafe.Add(a, uint32(aD)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = aa + 16
	*(*int32)(unsafe.Add(a, uint32(aD))) = 0
	tI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = tI
	tJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = tJ
	ei = b + 768
	k = *(*float64)(unsafe.Add(a, uint32(ei)))
	gr = *(*int64)(unsafe.Add(a, uint32(ei)+8))
	gs = gr + -1
	if 3 < uint64(gs) {
		goto f
	}
	switch base.I32_wrap_i64(gs) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto ax
	}
	gt = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(gt) {
		goto ay
	}
	gu = gt
az:
	aM = gu
w:
	mr = 0
	ms = *(*int32)(unsafe.Add(a, _consts[11]))
	em = ms + aa
	*(*int32)(unsafe.Add(a, uint32(em))) = 1
	if aM == 0 {
		goto aA
	}
	gw = aM
aB:
	*(*int64)(unsafe.Add(a, uint32(em+mr)+16)) = gw
	*(*int32)(unsafe.Add(a, uint32(aD))) = 1
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+3584)) = base.F64_convert_i32_u(aa)
	gx = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = gx
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = v
	tK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	tL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = gx
	tM = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = tM
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = tL
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = tK
	Fn744(m, b+3632, l1, b+752, b+736, b+720, b+704)
	a = m.M
	mt = m.ExcPending
	if mt != 0 {
		goto a
	}
	tN = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = tN
	tO = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = tO
	Fn2560(m, b+688)
	a = m.M
	mu = m.ExcPending
	if mu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn132(m, b+6272, l1)
	a = m.M
	lc = m.ExcPending
	if lc != 0 {
		goto a
	}
	goto t
h:
	rq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = rq
	rr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = rr
	Fn129(m, b+6272, l1, b+1744)
	a = m.M
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	rs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = rs
	rt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = rt
	Fn2673(m, b+6272, b+1728, 87720, 1417112)
	a = m.M
	ke = m.ExcPending
	if ke != 0 {
		goto a
	}
	fx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = fy
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = fx
	*(*int64)(unsafe.Add(a, uint32(l4))) = fy
	ru = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = ru
	rv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = rv
	Fn2673(m, b+6272, b+1712, 87688, 1417184)
	a = m.M
	kf = m.ExcPending
	if kf != 0 {
		goto a
	}
	fz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = fA
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = fz
	*(*int64)(unsafe.Add(a, uint32(l2))) = fA
	rw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = rw
	rx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = rx
	ry = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ry
	rz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = rz
	Fn2673(m, b+6272, b+1696, 69592, 1417256)
	a = m.M
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	fB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = fB
	hr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*float64)(unsafe.Add(a, uint32(b)+4064)) = hr
	kh = 2
	dg = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	dh = int32(*(*uint16)(unsafe.Add(a, uint32(dg<<1)+uint32(_consts[13]))))
	be = dg * 12
	ap = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[14])))
	ki = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[15])))
	if uint32(ki) <= uint32(ap) {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[14]))) = ap + dh
	kj = *(*int32)(unsafe.Add(a, _consts[16]))
	kk = 7
	*(*uint8)(unsafe.Add(a, uint32(kj+int32(uint32(ap)>>4)))) = uint8(kk)
	aq = ap
aD:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = base.F64_convert_i32_u(aq)
	km = 0
	kn = *(*int32)(unsafe.Add(a, _consts[11]))
	ar = kn + aq
	*(*uint16)(unsafe.Add(a, uint32(ar)+2)) = uint16(kh)
	*(*uint16)(unsafe.Add(a, uint32(ar))) = uint16(km)
	*(*int64)(unsafe.Add(a, uint32(ar)+4)) = 65536
	di = aq + 16
	dj = 2147483647
	if uint32(di) < uint32(dj) {
		goto aE
	}
	dk = dj
aF:
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = dk
	rA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = rA
	rB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = rB
	V = *(*int32)(unsafe.Add(a, _consts[11]))
	vG = *(*float64)(unsafe.Add(a, uint32(b)+4048))
	B = V + base.I32_trunc_sat_f64_u(vG)
	ko = 195
	*(*uint8)(unsafe.Add(a, uint32(B)+16)) = uint8(ko)
	*(*uint8)(unsafe.Add(a, uint32(B)+17)) = uint8(fB)
	*(*float64)(unsafe.Add(a, uint32(B)+32)) = hr
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = 4682147121581785088
	kp = 2
	*(*uint16)(unsafe.Add(a, uint32(B))) = uint16(kp)
	dl = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[18])))
	if dl != 0 {
		goto aG
	}
	kq = 0
	kr = m.G0
	q = kr - 32
	m.G0 = q
	ks = *(*int32)(unsafe.Add(a, _consts[11]))
	W = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[19])))
	bf = Fn2633(m, W, W)
	a = m.M
	dm = W << 3
	if dm == kq {
		goto aH
	}
	bg = *(*int32)(unsafe.Add(a, _consts[11]))
	kt = *(*int32)(unsafe.Add(a, uint32(bg+bf)+4))
	base.MemoryCopy(m, bg+kt, bg+110560, dm)
aH:
	if W < 1 {
		goto aI
	}
	ku = 0
	kv = *(*int32)(unsafe.Add(a, _consts[11]))
	bh = 110560
	bi = ku
	bj = kv
aJ:
	fC = *(*int64)(unsafe.Add(a, uint32(bj+bh)))
	if fC&-8796093022208 != -1618481116086272 {
		dn = bj
		goto aK
	}
	kw = Fn2642(m, base.I32_wrap_i64(fC))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(q)+16)) = base.F64_convert_i32_u(kw)
	fD = 72
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = fD
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = fD
	rC = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(q))) = rC
	Fn2639(m, bf, bi, q)
	a = m.M
	kx = *(*int32)(unsafe.Add(a, _consts[11]))
	dn = kx
aK:
	do = bi + 1
	if W != do {
		bh = bh + 8
		bi = do
		bj = dn
		goto aJ
	}
aI:
	m.G0 = q + 32
	*(*float64)(unsafe.Add(a, uint32(b)+3392)) = base.F64_convert_i32_u(bf)
	fE = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = fE
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = fE
	rD = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = rD
	rE = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = rE
	rF = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = rF
	Fn1500(m, b+6272, b+1680, 1072592, b+1664)
	a = m.M
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
aL:
	rG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = rG
	rH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = rH
	rI = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = rI
	rJ = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = rJ
	Fn116(m, b+6272, l1, b+1648, b+1632)
	a = m.M
	kz = m.ExcPending
	if kz != 0 {
		goto a
	}
	rK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = rK
	rL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(l4))) = rL
	kA = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if kA == 0 {
		goto aM
	}
	rM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = rM
	rN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = rN
	rO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = rO
	rP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = rP
	Fn1576(m, b+6272, b+1616, 4488, b+1600, 1417328, 1)
	a = m.M
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
	rQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = rQ
	rR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = rR
	fF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = fF
	fG = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = fG
	rS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = rS
	rT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = rT
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = fF
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = fG
	Fn1576(m, b+6272, b+1584, 87688, b+1568, 1417400, 1)
	a = m.M
	kC = m.ExcPending
	if kC != 0 {
		goto a
	}
	rU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = rU
	rV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = rV
	kD = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if kD == 7 {
		goto aN
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = 4607182418800017408
aO:
	rW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = rW
	rX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = rX
	Fn2673(m, b+6272, b+1552, 87672, 1417472)
	a = m.M
	kE = m.ExcPending
	if kE != 0 {
		goto a
	}
	fH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = fH
	b5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = b5
	dq = base.I32_wrap_i64(fH)
	if dq == 72 {
		goto aP
	}
	if dq != 7 {
		goto x
	}
	if base.I32_trunc_sat_f64_u(b5) != 0 {
		goto x
	}
	rY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = rY
	rZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = rZ
	dr = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(dr<<1)+uint32(_consts[13]))))
	bk = dr * 12
	as = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[14])))
	kF = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[15])))
	if uint32(kF) <= uint32(as) {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[14]))) = as + ds
	kG = *(*int32)(unsafe.Add(a, _consts[16]))
	kH = 72
	*(*uint8)(unsafe.Add(a, uint32(kG+int32(uint32(as)>>4)))) = uint8(kH)
	C = as
aR:
	kJ = 0
	dt = *(*int32)(unsafe.Add(a, _consts[11]))
	at = dt + C
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = kJ
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = 4
	du = C + 16
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = du
	*(*int32)(unsafe.Add(a, uint32(at))) = 0
	base.MemoryFill(m, dt+du, int32(0), int32(32))
	r0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = r0
	r1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = r1
	dv = b + 1424
	i = *(*float64)(unsafe.Add(a, uint32(dv)))
	fI = *(*int64)(unsafe.Add(a, uint32(dv)+8))
	fJ = fI + -1
	if 3 < uint64(fJ) {
		goto i
	}
	switch base.I32_wrap_i64(fJ) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto aS
	}
	fK = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(fK) {
		goto aT
	}
	fL = fK
aU:
	aK = fL
y:
	kM = 0
	kN = *(*int32)(unsafe.Add(a, _consts[11]))
	dz = kN + C
	*(*int32)(unsafe.Add(a, uint32(dz))) = 1
	if aK == 0 {
		goto aV
	}
	fN = aK
aW:
	*(*int64)(unsafe.Add(a, uint32(dz+kM)+16)) = fN
	*(*int32)(unsafe.Add(a, uint32(V+C))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+4032)) = base.F64_convert_i32_u(C)
	kO = *(*int32)(unsafe.Add(a, uint32(b)+4056))
	if kO == 0 {
		goto aX
	}
	r2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = r2
	r3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = r3
	r4 = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = r4
	r5 = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = r5
	Fn1576(m, b+6272, b+1408, 87672, b+1392, 1417544, 1)
	a = m.M
	kP = m.ExcPending
	if kP != 0 {
		goto a
	}
	r6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = r6
	r7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = r7
	if g == 0 {
		goto aY
	}
	fO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = fO
	fP = 4674752905884991488
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = fP
	r8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = r8
	r9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = r9
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = fP
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = fO
	Fn1266(m, b+3760, b+1376, b+1360, -1554927784)
	a = m.M
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	sa = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	if sa == 1 {
		dA = b + 3760
		goto aZ
	}
	sb = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = sb
	sc = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = sc
	Fn1125(m, b+8320, b+1344)
	a = m.M
	kR = m.ExcPending
	if kR != 0 {
		goto a
	}
	dA = b + 8320
aZ:
	Q = *(*float64)(unsafe.Add(a, uint32(dA)))
	if base.F64_lt(base.F64_abs(Q), float64(9.223372036854776e+18)) == 0 {
		goto a0
	}
	dC = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Q))
a1:
	fQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = fQ
	*(*float64)(unsafe.Add(a, uint32(b)+3344)) = base.F64_convert_i32_s(dC | 16)
	sd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = sd
	se = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = se
	sf = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = sf
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = fQ
	Fn1576(m, b+6272, b+1328, 32888, b+1312, 1417616, 1)
	a = m.M
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	fR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = fS
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = fS
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = fR
a2:
	sF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = sF
	sG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = sG
	sH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = sH
	sI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = sI
	Fn1576(m, b+6272, b+1232, 87720, b+1216, 1417760, 1)
	a = m.M
	k6 = m.ExcPending
	if k6 != 0 {
		goto a
	}
	sJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = sJ
	sK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = sK
	f6 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = f6
	f7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = f7
	sL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	sM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = f7
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = f6
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = sM
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = sL
	Fn1576(m, b+6272, b+1200, 87816, b+1184, 1417832, 1)
	a = m.M
	k7 = m.ExcPending
	if k7 != 0 {
		goto a
	}
	sN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = sN
	sO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = sO
	goto b
a3:
	Fn2562(m, 42, 67664)
	a = m.M
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	Fn2562(m, 42, 67664)
	a = m.M
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	Fn2562(m, 42, 67664)
	a = m.M
	ka = m.ExcPending
	if ka != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	Fn2562(m, 42, 67664)
	a = m.M
	j9 = m.ExcPending
	if j9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	Fn2562(m, 42, 67664)
	a = m.M
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	Fn2562(m, 42, 67664)
	a = m.M
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	Fn2562(m, 42, 67664)
	a = m.M
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	Fn2562(m, 42, 67664)
	a = m.M
	j5 = m.ExcPending
	if j5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	Fn2562(m, 42, 67664)
	a = m.M
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	Fn2562(m, 42, 67664)
	a = m.M
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = 4607182418800017408
	if g == 0 {
		goto bb
	}
	eI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = eI
	eJ = 4674752905884991488
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = eJ
	n5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = n5
	n6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = n6
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = eI
	Fn1266(m, b+4016, b+3168, b+3152, -1554927784)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	n7 = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	if n7 == 1 {
		cf = b + 4016
		goto bc
	}
	n8 = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = n8
	n9 = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = n9
	Fn1125(m, b+8320, b+3136)
	a = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	cf = b + 8320
bc:
	I = *(*float64)(unsafe.Add(a, uint32(cf)))
	if base.F64_lt(base.F64_abs(I), float64(9.223372036854776e+18)) == 0 {
		goto bd
	}
	ch = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(I))
be:
	eK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = eK
	*(*float64)(unsafe.Add(a, uint32(b)+3712)) = base.F64_convert_i32_s(ch & -129)
	oa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = oa
	ob = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = ob
	oc = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = oc
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = eK
	Fn1576(m, b+6272, b+3120, 32888, b+3104, 1409408, 1)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	goto e
ab:
	if bQ == 0 {
		goto e
	}
	n3 = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = n3
	n4 = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = n4
	hT = Fn2548(m, b+3184)
	a = m.M
	if hT == 0 {
		goto e
	}
	goto n
bd:
	if 9218868437227405311 < base.I64_reinterpret_f64(I)&9223372036854775807 {
		cg = 0
		goto bf
	}
	g6 = float64(4.294967296e+09)
	bW = base.F64_copysign(base.F64_sub(I, base.F64_mul(base.F64_trunc(base.F64_mul(I, float64(2.3283064365386963e-10))), g6)), I)
	if base.F64_lt(bW, float64(0)) != 0 {
		goto bg
	}
	g7 = bW
bh:
	cg = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g7))
bf:
	ch = cg
	goto be
bg:
	g7 = base.F64_add(bW, g6)
	goto bh
ac:
	oh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = oh
	oi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = oi
	Fn2673(m, b+6272, b+3088, 32888, 1409480)
	a = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	oj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = oj
	ok = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ok
	goto ad
af:
	if 9218868437227405311 < base.I64_reinterpret_f64(J)&9223372036854775807 {
		cj = 0
		goto bi
	}
	g8 = float64(4.294967296e+09)
	bX = base.F64_copysign(base.F64_sub(J, base.F64_mul(base.F64_trunc(base.F64_mul(J, float64(2.3283064365386963e-10))), g8)), J)
	if base.F64_lt(bX, float64(0)) != 0 {
		goto bj
	}
	g9 = bX
bk:
	cj = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g9))
bi:
	ck = cj
	goto ag
bj:
	g9 = base.F64_add(bX, g8)
	goto bk
aj:
	if 9218868437227405311 < base.I64_reinterpret_f64(K)&9223372036854775807 {
		cm = 0
		goto bl
	}
	ha = float64(4.294967296e+09)
	bY = base.F64_copysign(base.F64_sub(K, base.F64_mul(base.F64_trunc(base.F64_mul(K, float64(2.3283064365386963e-10))), ha)), K)
	if base.F64_lt(bY, float64(0)) != 0 {
		goto bm
	}
	hb = bY
bn:
	cm = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(hb))
bl:
	cn = cm
	goto ak
bm:
	hb = base.F64_add(bY, ha)
	goto bn
o:
	oE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = oE
	oF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = oF
	Fn2673(m, b+6272, b+2960, 87816, 1412288)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = bR
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = eQ
	if base.I32_wrap_i64(bR) != 7 {
		goto bo
	}
	vn = *(*float64)(unsafe.Add(a, uint32(b)+3888))
	if base.I32_trunc_sat_f64_u(vn) == 0 {
		goto z
	}
bo:
	oG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = oG
	oH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = oH
	Fn2673(m, b+6272, b+2944, 93936, 1412360)
	a = m.M
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	eR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = eR
	oI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = oI
	if base.I32_wrap_i64(eR) != 7 {
		goto bp
	}
	vo = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	if base.I32_trunc_sat_f64_u(vo) == 0 {
		goto z
	}
bp:
	oJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = oJ
	oK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = oK
	oL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = oL
	oM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = oM
	oN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = oN
	oO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = oO
	oP = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = oP
	oQ = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = oQ
	oR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = oR
	oS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = oS
	oT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = oT
	oU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = oU
	oV = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = oV
	oW = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = oW
	oX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = oX
	oY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = oY
	Fn45(m, l0, l1, b+2928, b+2912, b+2896, b+2880, b+2864, b+2848, b+2832, b+2816)
	a = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	goto b
p:
	eP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	if 1 < uint64(eP+-1) {
		goto bq
	}
	hd = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	he = float64(0)
	if base.F64_gt(hd, he)|base.F64_lt(hd, he) == 1 {
		goto A
	}
	goto g
al:
	if aP&255 == 0 {
		goto q
	}
	oy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = oy
	oz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = oz
	h4 = Fn2548(m, b+1168)
	a = m.M
	if h4 == 0 {
		goto q
	}
	goto p
A:
	oC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = oC
	oD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = oD
	Fn129(m, b+6272, l1, b+1136)
	a = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	goto t
bq:
	if eP == 0 {
		goto g
	}
	oA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = oA
	oB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = oB
	h5 = Fn2548(m, b+1152)
	a = m.M
	if h5 == 0 {
		goto g
	}
	goto A
z:
	eS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	if 1 < uint64(eS+-1) {
		goto br
	}
	hf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	hg = float64(0)
	if base.F64_gt(hf, hg)|base.F64_lt(hf, hg) != 1 {
		goto h
	}
bs:
	Fn132(m, b+6272, l1)
	a = m.M
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	o1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = o1
	o2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = o2
	Fn2673(m, b+6272, b+2784, 106808, 1415456)
	a = m.M
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	eT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = eU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = eU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = eT
	o3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = o3
	o4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = o4
	Fn2673(m, b+6272, b+2768, 87880, 1415528)
	a = m.M
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	o5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = o5
	vp = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = vp
	o6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = o6
	o7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = o7
	Fn2673(m, b+4064, b+2752, 87720, 1415600)
	a = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	eV = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = eW
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = eW
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = eV
	Fn2673(m, b+4048, b+2736, 87688, 1415672)
	a = m.M
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	o8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = o8
	o9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = o9
	pa = int64(*(*uint32)(unsafe.Add(a, uint32(b)+4056)))
	vq = *(*float64)(unsafe.Add(a, uint32(b)+4048))
	Fn2673(m, b+6272, b+2720, 69592, 1415744)
	a = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	eX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = eY
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = eY
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = eX
	co = b + 4000
	ii = 2
	cp = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(cp<<1)+uint32(_consts[13]))))
	aQ = cp * 12
	ad = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[14])))
	ij = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[15])))
	if uint32(ij) <= uint32(ad) {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[14]))) = ad + cq
	ik = *(*int32)(unsafe.Add(a, _consts[16]))
	il = 7
	*(*uint8)(unsafe.Add(a, uint32(ik+int32(uint32(ad)>>4)))) = uint8(il)
	ae = ad
bu:
	*(*int64)(unsafe.Add(a, uint32(co)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(co))) = base.F64_convert_i32_u(ae)
	in = 0
	io = *(*int32)(unsafe.Add(a, _consts[11]))
	af = io + ae
	*(*uint16)(unsafe.Add(a, uint32(af)+2)) = uint16(ii)
	*(*uint16)(unsafe.Add(a, uint32(af))) = uint16(in)
	*(*int64)(unsafe.Add(a, uint32(af)+4)) = 65536
	cr = ae + 16
	cs = 2147483647
	if uint32(cr) < uint32(cs) {
		goto bv
	}
	ct = cs
bw:
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = ct
	f = *(*int32)(unsafe.Add(a, _consts[11]))
	vr = *(*float64)(unsafe.Add(a, uint32(b)+4000))
	w = f + base.I32_trunc_sat_f64_u(vr)
	ip = 195
	*(*uint8)(unsafe.Add(a, uint32(w)+16)) = uint8(ip)
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = 4681100386512142336
	vs = *(*float64)(unsafe.Add(a, uint32(b)+4016))
	*(*float64)(unsafe.Add(a, uint32(w)+32)) = vs
	pb = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*uint8)(unsafe.Add(a, uint32(w)+17)) = uint8(pb)
	iq = 2
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(iq)
	cu = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[21])))
	if cu != 0 {
		goto bx
	}
	ir = 0
	is = m.G0
	l = is - 32
	m.G0 = l
	it = *(*int32)(unsafe.Add(a, _consts[11]))
	R = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[22])))
	aR = Fn2633(m, R, R)
	a = m.M
	cv = R << 3
	if cv == ir {
		goto by
	}
	aS = *(*int32)(unsafe.Add(a, _consts[11]))
	iu = *(*int32)(unsafe.Add(a, uint32(aS+aR)+4))
	base.MemoryCopy(m, aS+iu, aS+110464, cv)
by:
	if R < 1 {
		goto bz
	}
	iv = 0
	iw = *(*int32)(unsafe.Add(a, _consts[11]))
	aT = 110464
	aU = iv
	aV = iw
bA:
	eZ = *(*int64)(unsafe.Add(a, uint32(aV+aT)))
	if eZ&-8796093022208 != -1618481116086272 {
		cw = aV
		goto bB
	}
	ix = Fn2642(m, base.I32_wrap_i64(eZ))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(l)+16)) = base.F64_convert_i32_u(ix)
	e0 = 72
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = e0
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = e0
	pc = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(l))) = pc
	Fn2639(m, aR, aU, l)
	a = m.M
	iy = *(*int32)(unsafe.Add(a, _consts[11]))
	cw = iy
bB:
	cx = aU + 1
	if R != cx {
		aT = aT + 8
		aU = cx
		aV = cw
		goto bA
	}
bz:
	m.G0 = l + 32
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = base.F64_convert_i32_u(aR)
	e1 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = e1
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = e1
	pd = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = pd
	pe = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = pe
	pf = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = pf
	Fn1500(m, b+6272, b+2704, 1072376, b+2688)
	a = m.M
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
bC:
	pg = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = pg
	ph = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = ph
	pi = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = pi
	pj = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = pj
	Fn116(m, b+4144, l1, b+2672, b+2656)
	a = m.M
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	pk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = pk
	pl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = pl
	pm = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = pm
	pn = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = pn
	Fn2673(m, b+3968, b+2640, 87888, 1415816)
	a = m.M
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	po = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	if po == 1 {
		cy = b + 3968
		goto bD
	}
	pp = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = pp
	pq = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = pq
	Fn1125(m, b+6272, b+2624)
	a = m.M
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	cy = b + 6272
bD:
	L = *(*float64)(unsafe.Add(a, uint32(cy)))
	if base.F64_lt(base.F64_abs(L), float64(9.223372036854776e+18)) == 0 {
		goto bE
	}
	cA = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(L))
bF:
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3952)) = base.F64_convert_i32_u(cA & 1206910976)
	iD = *(*int32)(unsafe.Add(a, uint32(b)+3992))
	if iD == 0 {
		goto ba
	}
	pr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = pr
	ps = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = ps
	pt = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = pt
	pu = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = pu
	Fn1576(m, b+6272, b+2608, 87888, b+2592, 1415888, 1)
	a = m.M
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	if pa != 7 {
		goto bG
	}
	if base.I32_trunc_sat_f64_u(vq) == 0 {
		goto bH
	}
bG:
	pv = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = pv
	pw = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = pw
	px = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = px
	py = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = py
	Fn116(m, b+4112, l1, b+2576, b+2560)
	a = m.M
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	pz = int64(*(*uint32)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))))
	e9 = pz
bI:
	if base.I32_wrap_i64(e9) == 0 {
		goto a7
	}
	pV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = pV
	pW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = pW
	pX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = pX
	pY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = pY
	Fn1576(m, b+6272, b+2368, 4488, b+2352, 1416032, 1)
	a = m.M
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	pZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = pZ
	p0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = p0
	iP = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	if iP == 0 {
		goto a6
	}
	p1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = p1
	p2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = p2
	p3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = p3
	p4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = p4
	Fn1576(m, b+6272, b+2336, 4488, b+2320, 1416104, 1)
	a = m.M
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	p5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = p5
	p6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = p6
	p7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = p7
	p8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = p8
	Fn1576(m, b+6272, b+2304, 87688, b+2288, 1416176, 1)
	a = m.M
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	if g == 0 {
		goto a5
	}
	p9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = p9
	qa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = qa
	qb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = qb
	qc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = qc
	Fn1576(m, b+3920, b+2272, 87720, b+2256, 1416248, 1)
	a = m.M
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	fa = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = fa
	fb = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = fb
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = fb
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = fa
	qd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = qd
	qe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = qe
	Fn459(m, b+6272, b+2240, b+2224)
	a = m.M
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	qf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = qf
	qg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = qg
	Fn2673(m, b+6272, b+2208, 87720, 1416320)
	a = m.M
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	fc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = fc
	vt = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = vt
	qh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = qh
	qi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = qi
	Fn2673(m, b+6272, b+2192, 87720, 1416392)
	a = m.M
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	fd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = fe
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = fe
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = fd
	Fn2673(m, b+3872, b+2176, 87816, 1416464)
	a = m.M
	iW = m.ExcPending
	if iW != 0 {
		goto a
	}
	ff = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = ff
	qj = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = qj
	if base.I32_wrap_i64(ff) != 7 {
		goto B
	}
	vu = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	if base.I32_trunc_sat_f64_u(vu) != 0 {
		goto B
	}
	vv = *(*float64)(unsafe.Add(a, uint32(l4)))
	qk = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	Fn456(m, b+6272, l1)
	a = m.M
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	vw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	ql = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	iY = 2
	cE = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(cE<<1)+uint32(_consts[13]))))
	aW = cE * 12
	ag = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[14])))
	iZ = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[15])))
	if uint32(iZ) <= uint32(ag) {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[14]))) = ag + cF
	i0 = *(*int32)(unsafe.Add(a, _consts[16]))
	i1 = 7
	*(*uint8)(unsafe.Add(a, uint32(i0+int32(uint32(ag)>>4)))) = uint8(i1)
	ah = ag
bK:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = base.F64_convert_i32_u(ah)
	i3 = 0
	i4 = *(*int32)(unsafe.Add(a, _consts[11]))
	ai = i4 + ah
	*(*uint16)(unsafe.Add(a, uint32(ai)+2)) = uint16(iY)
	*(*uint16)(unsafe.Add(a, uint32(ai))) = uint16(i3)
	*(*int64)(unsafe.Add(a, uint32(ai)+4)) = 65536
	cG = ah + 16
	cH = 2147483647
	if uint32(cG) < uint32(cH) {
		goto bL
	}
	cI = cH
bM:
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = cI
	vx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	x = f + base.I32_trunc_sat_f64_u(vx)
	*(*uint8)(unsafe.Add(a, uint32(x)+16)) = uint8(qk)
	*(*uint8)(unsafe.Add(a, uint32(x)+17)) = uint8(ql)
	*(*float64)(unsafe.Add(a, uint32(x)+32)) = vw
	*(*float64)(unsafe.Add(a, uint32(x)+24)) = vv
	i5 = 2
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(i5)
	cJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[25])))
	if cJ != 0 {
		goto bN
	}
	i6 = 0
	i7 = m.G0
	n = i7 - 32
	m.G0 = n
	i8 = *(*int32)(unsafe.Add(a, _consts[11]))
	S = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[26])))
	aX = Fn2633(m, S, S)
	a = m.M
	cK = S << 3
	if cK == i6 {
		goto bO
	}
	aY = *(*int32)(unsafe.Add(a, _consts[11]))
	i9 = *(*int32)(unsafe.Add(a, uint32(aY+aX)+4))
	base.MemoryCopy(m, aY+i9, aY+110216, cK)
bO:
	if S < 1 {
		goto bP
	}
	ja = 0
	jb = *(*int32)(unsafe.Add(a, _consts[11]))
	aZ = 110216
	a0 = ja
	a1 = jb
bQ:
	fg = *(*int64)(unsafe.Add(a, uint32(a1+aZ)))
	if fg&-8796093022208 != -1618481116086272 {
		cL = a1
		goto bR
	}
	jc = Fn2642(m, base.I32_wrap_i64(fg))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(n)+16)) = base.F64_convert_i32_u(jc)
	fh = 72
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = fh
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = fh
	qm = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(n))) = qm
	Fn2639(m, aX, a0, n)
	a = m.M
	jd = *(*int32)(unsafe.Add(a, _consts[11]))
	cL = jd
bR:
	cM = a0 + 1
	if S != cM {
		aZ = aZ + 8
		a0 = cM
		a1 = cL
		goto bQ
	}
bP:
	m.G0 = n + 32
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = base.F64_convert_i32_u(aX)
	fi = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = fi
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = fi
	qn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = qn
	qo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = qo
	qp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = qp
	Fn1500(m, b+8320, b+1968, 1072016, b+1952)
	a = m.M
	je = m.ExcPending
	if je != 0 {
		goto a
	}
bS:
	qq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = qq
	qr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = qr
bT:
	if base.I32_wrap_i64(fc) == 0 {
		goto a4
	}
	qZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = qZ
	q0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = q0
	q1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = q1
	q2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = q2
	Fn1576(m, b+6272, b+1936, 87816, b+1920, 1416824, 1)
	a = m.M
	jW = m.ExcPending
	if jW != 0 {
		goto a
	}
	q3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = q3
	q4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = q4
	jX = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	q5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = q5
	q6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = q6
	q7 = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = q7
	q8 = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = q8
	q9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = q9
	ra = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = ra
	Fn257(m, b+6272, l1, b+1904, b+1888, b+1872)
	a = m.M
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	rb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = rb
	rc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = rc
	if jX == 0 {
		goto a3
	}
	rd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = rd
	re = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = re
	rf = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = rf
	rg = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = rg
	Fn1576(m, b+3824, b+1856, 87904, b+1840, 1416896, 1)
	a = m.M
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	df = f + l1
	fw = int64(*(*uint8)(unsafe.Add(a, uint32(df)+3488)))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = fw
	vF = *(*float64)(unsafe.Add(a, uint32(df)+3480))
	*(*float64)(unsafe.Add(a, uint32(b)+3808)) = vF
	rh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = rh
	ri = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = ri
	rj = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = rj
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = fw
	Fn1576(m, b+3792, b+1824, 87816, b+1808, 1416968, 1)
	a = m.M
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	rk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = rk
	rl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = rl
	Fn2673(m, b+3776, b+1792, 87720, 1417040)
	a = m.M
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
	rm = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = rm
	rn = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = rn
	ro = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = ro
	rp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = rp
	Fn459(m, l0, b+1776, b+1760)
	a = m.M
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	goto b
br:
	if eS == 0 {
		goto h
	}
	oZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = oZ
	o0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = o0
	ia = Fn2548(m, b+2800)
	a = m.M
	if ia == 0 {
		goto h
	}
	goto bs
bt:
	im = Fn2564(m, cq, 7)
	a = m.M
	ae = im
	goto bu
bv:
	ct = cr
	goto bw
bx:
	*(*uint16)(unsafe.Add(a, uint32(w)+6)) = uint16(cu)
	goto bC
bE:
	if 9218868437227405311 < base.I64_reinterpret_f64(L)&9223372036854775807 {
		cz = 0
		goto bU
	}
	hh = float64(4.294967296e+09)
	b0 = base.F64_copysign(base.F64_sub(L, base.F64_mul(base.F64_trunc(base.F64_mul(L, float64(2.3283064365386963e-10))), hh)), L)
	if base.F64_lt(b0, float64(0)) != 0 {
		goto bV
	}
	hi = b0
bW:
	cz = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(hi))
bU:
	cA = cz
	goto bF
bV:
	hi = base.F64_add(b0, hh)
	goto bW
bH:
	pA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = pA
	pB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = pB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = 0
	if 33030144 <= uint32(b+6272) {
		goto C
	}
	iG = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(iG-(b+6272)) < 131073 {
		goto C
	}
	Fn946(m, b+6272)
	a = m.M
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
C:
	e2 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = e2
	e3 = 4619567317775286272
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e3
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = e3
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = e2
	pC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = pC
	pD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = pD
	pE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = pE
	pF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = pF
	pG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = pG
	pH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = pH
	Fn818(m, b+6224, l1, b+2544, b+2528, b+2512, b+2496)
	a = m.M
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	if iJ == 0 {
		goto a9
	}
	pI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = pI
	pJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = pJ
	pK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = pK
	pL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = pL
	Fn1576(m, b+6256, b+2480, 87920, b+2464, 1119104, 1)
	a = m.M
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = e4
	pM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = pM
	e5 = e4 & 4294967295
	if e5 == 0 {
		goto a8
	}
	e6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = e6
	pN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = pN
	pO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = pO
	e7 = 4674752905884991488
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = e7
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = e7
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = e6
	Fn1266(m, b+3904, b+2448, b+2432, -1554927784)
	a = m.M
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	pP = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	if pP == 1 {
		cB = b + 3904
		goto bX
	}
	pQ = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = pQ
	pR = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = pR
	Fn1125(m, b+6272, b+2416)
	a = m.M
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	cB = b + 6272
bX:
	N = *(*float64)(unsafe.Add(a, uint32(cB)))
	if base.F64_lt(base.F64_abs(N), float64(9.223372036854776e+18)) == 0 {
		goto bY
	}
	cD = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(N))
bZ:
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = base.F64_convert_i32_s(cD | 2)
	e8 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = e8
	pS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = pS
	pT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = pT
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = e8
	pU = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = pU
	Fn1576(m, b+3936, b+2400, 32888, b+2384, 1415960, 1)
	a = m.M
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
	e9 = e5
	goto bI
bY:
	if 9218868437227405311 < base.I64_reinterpret_f64(N)&9223372036854775807 {
		cC = 0
		goto b0
	}
	hj = float64(4.294967296e+09)
	b1 = base.F64_copysign(base.F64_sub(N, base.F64_mul(base.F64_trunc(base.F64_mul(N, float64(2.3283064365386963e-10))), hj)), N)
	if base.F64_lt(b1, float64(0)) != 0 {
		goto b1
	}
	hk = b1
b2:
	cC = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(hk))
b0:
	cD = cC
	goto bZ
b1:
	hk = base.F64_add(b1, hj)
	goto b2
B:
	qs = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = qs
	qt = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = qt
	Fn2673(m, b+3856, b+2160, 99432, 1416536)
	a = m.M
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	fj = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = fj
	qu = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = qu
	if base.I32_wrap_i64(fj) != 7 {
		goto b3
	}
	vy = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	if base.I32_trunc_sat_f64_u(vy) == 0 {
		goto b4
	}
b3:
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3840)) = base.F64_convert_i32_u(l1)
	cN = f + l1
	fk = int64(*(*uint8)(unsafe.Add(a, uint32(cN)+2416)))
	vz = *(*float64)(unsafe.Add(a, uint32(cN)+2408))
	*(*float64)(unsafe.Add(a, uint32(b)+3824)) = vz
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = fk
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = fk
	qv = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = qv
	Fn2673(m, b+6272, b+2144, 69632, 1416608)
	a = m.M
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = bS
	b2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*float64)(unsafe.Add(a, uint32(b)+3888)) = b2
	qw = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = qw
	qx = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = qx
	Fn2673(m, b+3808, b+2128, 110136, 1416680)
	a = m.M
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	hl = *(*float64)(unsafe.Add(a, uint32(b)+3808))
	fl = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	if fl != 1 {
		goto b5
	}
	if bS != 1 {
		goto c
	}
	if base.F64_ne(hl, b2) != 0 {
		goto c
	}
	z = b + 3856
d:
	fr = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = fs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = fs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = fr
b6:
	qI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = qI
	qJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = qJ
	Fn2673(m, b+3840, b+2048, 110184, 1416752)
	a = m.M
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	qK = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	if qK == 1 {
		c0 = b + 3840
		goto b7
	}
	qL = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = qL
	qM = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = qM
	Fn1125(m, b+6272, b+2032)
	a = m.M
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
	c0 = b + 6272
b7:
	O = *(*float64)(unsafe.Add(a, uint32(c0)))
	if base.F64_lt(base.F64_abs(O), float64(9.223372036854776e+18)) == 0 {
		goto b8
	}
	c2 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(O))
b9:
	qN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if qN == 1 {
		c3 = l4
		goto ca
	}
	qO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = qO
	qP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = qP
	Fn1125(m, b+8320, b+2016)
	a = m.M
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	c3 = b + 8320
ca:
	P = *(*float64)(unsafe.Add(a, uint32(c3)))
	if base.F64_lt(base.F64_abs(P), float64(9.223372036854776e+18)) == 0 {
		goto cb
	}
	c5 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(P))
cc:
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = 1
	hq = base.F64_convert_i32_s(c5 | c2)
	*(*float64)(unsafe.Add(a, uint32(b)+3824)) = hq
	vD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	qQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	jE = 2
	c6 = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	c7 = int32(*(*uint16)(unsafe.Add(a, uint32(c6<<1)+uint32(_consts[13]))))
	a8 = c6 * 12
	am = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[14])))
	jF = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[15])))
	if uint32(jF) <= uint32(am) {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[14]))) = am + c7
	jG = *(*int32)(unsafe.Add(a, _consts[16]))
	jH = 7
	*(*uint8)(unsafe.Add(a, uint32(jG+int32(uint32(am)>>4)))) = uint8(jH)
	an = am
ce:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = base.F64_convert_i32_u(an)
	jJ = 0
	jK = *(*int32)(unsafe.Add(a, _consts[11]))
	ao = jK + an
	*(*uint16)(unsafe.Add(a, uint32(ao)+2)) = uint16(jE)
	*(*uint16)(unsafe.Add(a, uint32(ao))) = uint16(jJ)
	*(*int64)(unsafe.Add(a, uint32(ao)+4)) = 65536
	c8 = an + 16
	c9 = 2147483647
	if uint32(c8) < uint32(c9) {
		goto cf
	}
	da = c9
cg:
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = da
	qR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = qR
	qS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = qS
	vE = *(*float64)(unsafe.Add(a, uint32(b)+3808))
	A = f + base.I32_trunc_sat_f64_u(vE)
	jL = 1
	*(*uint8)(unsafe.Add(a, uint32(A)+16)) = uint8(jL)
	*(*uint8)(unsafe.Add(a, uint32(A)+17)) = uint8(qQ)
	*(*float64)(unsafe.Add(a, uint32(A)+32)) = vD
	*(*float64)(unsafe.Add(a, uint32(A)+24)) = hq
	jM = 2
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(jM)
	db = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[33])))
	if db != 0 {
		goto ch
	}
	jN = 0
	jO = m.G0
	p = jO - 32
	m.G0 = p
	jP = *(*int32)(unsafe.Add(a, _consts[11]))
	U = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[34])))
	a9 = Fn2633(m, U, U)
	a = m.M
	dc = U << 3
	if dc == jN {
		goto ci
	}
	ba = *(*int32)(unsafe.Add(a, _consts[11]))
	jQ = *(*int32)(unsafe.Add(a, uint32(ba+a9)+4))
	base.MemoryCopy(m, ba+jQ, ba+110528, dc)
ci:
	if U < 1 {
		goto cj
	}
	jR = 0
	jS = *(*int32)(unsafe.Add(a, _consts[11]))
	bb = 110528
	bc = jR
	bd = jS
ck:
	ft = *(*int64)(unsafe.Add(a, uint32(bd+bb)))
	if ft&-8796093022208 != -1618481116086272 {
		dd = bd
		goto cl
	}
	jT = Fn2642(m, base.I32_wrap_i64(ft))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(p)+16)) = base.F64_convert_i32_u(jT)
	fu = 72
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = fu
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = fu
	qT = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(p))) = qT
	Fn2639(m, a9, bc, p)
	a = m.M
	jU = *(*int32)(unsafe.Add(a, _consts[11]))
	dd = jU
cl:
	de = bc + 1
	if U != de {
		bb = bb + 8
		bc = de
		bd = dd
		goto ck
	}
cj:
	m.G0 = p + 32
	*(*float64)(unsafe.Add(a, uint32(b)+3408)) = base.F64_convert_i32_u(a9)
	fv = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = fv
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = fv
	qU = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = qU
	qV = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = qV
	qW = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = qW
	Fn1500(m, b+6272, b+2000, 1072520, b+1984)
	a = m.M
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
cm:
	qX = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = qX
	qY = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = qY
	goto bT
bJ:
	i2 = Fn2564(m, cF, 7)
	a = m.M
	ah = i2
	goto bK
bL:
	cI = cG
	goto bM
bN:
	*(*uint16)(unsafe.Add(a, uint32(x)+6)) = uint16(cJ)
	goto bS
b4:
	Fn456(m, b+4096, l1)
	a = m.M
	jA = m.ExcPending
	if jA != 0 {
		goto a
	}
	goto b6
c:
	fm = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = fn
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = fn
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = fm
	cQ = b + 3744
	jj = 2
	cR = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(cR<<1)+uint32(_consts[13]))))
	a2 = cR * 12
	aj = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[14])))
	jk = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[15])))
	if uint32(jk) <= uint32(aj) {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[14]))) = aj + cS
	jl = *(*int32)(unsafe.Add(a, _consts[16]))
	jm = 7
	*(*uint8)(unsafe.Add(a, uint32(jl+int32(uint32(aj)>>4)))) = uint8(jm)
	ak = aj
co:
	*(*int64)(unsafe.Add(a, uint32(cQ)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(cQ))) = base.F64_convert_i32_u(ak)
	jo = 0
	jp = *(*int32)(unsafe.Add(a, _consts[11]))
	al = jp + ak
	*(*uint16)(unsafe.Add(a, uint32(al)+2)) = uint16(jj)
	*(*uint16)(unsafe.Add(a, uint32(al))) = uint16(jo)
	*(*int64)(unsafe.Add(a, uint32(al)+4)) = 65536
	cT = ak + 16
	cU = 2147483647
	if uint32(cT) < uint32(cU) {
		goto cp
	}
	cV = cU
cq:
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = cV
	vA = *(*float64)(unsafe.Add(a, uint32(b)+3744))
	y = f + base.I32_trunc_sat_f64_u(vA)
	vB = *(*float64)(unsafe.Add(a, uint32(b)+3776))
	*(*float64)(unsafe.Add(a, uint32(y)+24)) = vB
	qC = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*uint8)(unsafe.Add(a, uint32(y)+16)) = uint8(qC)
	vC = *(*float64)(unsafe.Add(a, uint32(b)+3760))
	*(*float64)(unsafe.Add(a, uint32(y)+32)) = vC
	qD = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*uint8)(unsafe.Add(a, uint32(y)+17)) = uint8(qD)
	jq = 2
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(jq)
	cW = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[35])))
	if cW != 0 {
		goto cr
	}
	jr = 0
	js = m.G0
	o = js - 32
	m.G0 = o
	jt = *(*int32)(unsafe.Add(a, _consts[11]))
	T = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[36])))
	a3 = Fn2633(m, T, T)
	a = m.M
	cX = T << 3
	if cX == jr {
		goto cs
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[11]))
	ju = *(*int32)(unsafe.Add(a, uint32(a4+a3)+4))
	base.MemoryCopy(m, a4+ju, a4+110496, cX)
cs:
	if T < 1 {
		goto ct
	}
	jv = 0
	jw = *(*int32)(unsafe.Add(a, _consts[11]))
	a5 = 110496
	a6 = jv
	a7 = jw
cu:
	fo = *(*int64)(unsafe.Add(a, uint32(a7+a5)))
	if fo&-8796093022208 != -1618481116086272 {
		cY = a7
		goto cv
	}
	jx = Fn2642(m, base.I32_wrap_i64(fo))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(o)+16)) = base.F64_convert_i32_u(jx)
	fp = 72
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = fp
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = fp
	qE = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(o))) = qE
	Fn2639(m, a3, a6, o)
	a = m.M
	jy = *(*int32)(unsafe.Add(a, _consts[11]))
	cY = jy
cv:
	cZ = a6 + 1
	if T != cZ {
		a5 = a5 + 8
		a6 = cZ
		a7 = cY
		goto cu
	}
ct:
	m.G0 = o + 32
	*(*float64)(unsafe.Add(a, uint32(b)+3424)) = base.F64_convert_i32_u(a3)
	fq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = fq
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = fq
	qF = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = qF
	qG = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = qG
	qH = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = qH
	Fn1500(m, b+6272, b+2080, 1072448, b+2064)
	a = m.M
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	z = b + 3744
	goto d
b5:
	cO = base.I32_wrap_i64(bS)
	cP = base.I32_wrap_i64(fl)
	if cP&-129 != 67 {
		goto cw
	}
	if cO&-129 == 67 {
		goto cx
	}
cw:
	if cP != cO {
		goto c
	}
	if base.I32_trunc_sat_f64_u(hl) != base.I32_trunc_sat_f64_u(b2) {
		goto c
	}
	z = b + 3856
	goto d
cx:
	qy = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = qy
	qz = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = qz
	qA = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = qA
	qB = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = qB
	ji = Fn2655(m, b+2112, b+2096)
	a = m.M
	if ji == 0 {
		goto c
	}
	z = b + 3856
	goto d
cn:
	jn = Fn2564(m, cS, 7)
	a = m.M
	ak = jn
	goto co
cp:
	cV = cT
	goto cq
cr:
	*(*uint16)(unsafe.Add(a, uint32(y)+6)) = uint16(cW)
	z = b + 3744
	goto d
b8:
	if 9218868437227405311 < base.I64_reinterpret_f64(O)&9223372036854775807 {
		c1 = 0
		goto cy
	}
	hm = float64(4.294967296e+09)
	b3 = base.F64_copysign(base.F64_sub(O, base.F64_mul(base.F64_trunc(base.F64_mul(O, float64(2.3283064365386963e-10))), hm)), O)
	if base.F64_lt(b3, float64(0)) != 0 {
		goto cz
	}
	hn = b3
cA:
	c1 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(hn))
cy:
	c2 = c1
	goto b9
cz:
	hn = base.F64_add(b3, hm)
	goto cA
cb:
	if 9218868437227405311 < base.I64_reinterpret_f64(P)&9223372036854775807 {
		c4 = 0
		goto cB
	}
	ho = float64(4.294967296e+09)
	b4 = base.F64_copysign(base.F64_sub(P, base.F64_mul(base.F64_trunc(base.F64_mul(P, float64(2.3283064365386963e-10))), ho)), P)
	if base.F64_lt(b4, float64(0)) != 0 {
		goto cC
	}
	hp = b4
cD:
	c4 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(hp))
cB:
	c5 = c4
	goto cc
cC:
	hp = base.F64_add(b4, ho)
	goto cD
cd:
	jI = Fn2564(m, c7, 7)
	a = m.M
	an = jI
	goto ce
cf:
	da = c8
	goto cg
ch:
	*(*uint16)(unsafe.Add(a, uint32(A)+6)) = uint16(db)
	goto cm
aC:
	kl = Fn2564(m, dh, 7)
	a = m.M
	aq = kl
	goto aD
aE:
	dk = di
	goto aF
aG:
	*(*uint16)(unsafe.Add(a, uint32(B)+6)) = uint16(dl)
	goto aL
cE:
	Fn2562(m, 42, 67664)
	a = m.M
	lb = m.ExcPending
	if lb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	Fn2562(m, 42, 67664)
	a = m.M
	la = m.ExcPending
	if la != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	Fn2562(m, 42, 67664)
	a = m.M
	k9 = m.ExcPending
	if k9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	Fn2562(m, 42, 67664)
	a = m.M
	k8 = m.ExcPending
	if k8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	if g == 0 {
		goto cE
	}
	goto a2
aN:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 2
	vH = *(*float64)(unsafe.Add(a, uint32(l2)))
	dp = base.I32_trunc_sat_f64_u(vH)
	if dp != 0 {
		goto cF
	}
	hs = float64(0)
cG:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = hs
	if dp == 0 {
		goto D
	}
	goto aO
cF:
	hs = float64(1)
	goto cG
E:
	sD = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = sD
	sE = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = sE
	goto D
x:
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = f5
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = f5
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = f4
	Fn2673(m, b+3744, b+1296, 68616, 1481984)
	a = m.M
	k4 = m.ExcPending
	if k4 != 0 {
		goto a
	}
	sv = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = sv
	sw = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = sw
	sx = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = sx
	sy = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = sy
	sz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = sz
	sA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = sA
	Fn1728(m, b+6272, b+1280, b+1264, b+1248)
	a = m.M
	k5 = m.ExcPending
	if k5 != 0 {
		goto a
	}
	sB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = sB
	sC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = sC
	goto E
aP:
	kT = *(*int32)(unsafe.Add(a, uint32(V+base.I32_trunc_sat_f64_u(b5))+12))
	if kT == 0 {
		goto cH
	}
	fT = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = fU
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = fU
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = fT
	Fn2673(m, b+6272, b+1536, 68616, 1417688)
	a = m.M
	kU = m.ExcPending
	if kU != 0 {
		goto a
	}
	fV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = fW
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = fW
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = fV
	sg = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = sg
	sh = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = sh
	si = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = si
	sj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = sj
	Fn1728(m, b+6272, b+1520, b+1504, b+1488)
	a = m.M
	kV = m.ExcPending
	if kV != 0 {
		goto a
	}
	sk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = sk
	sl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = sl
cI:
	st = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = st
	su = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = su
	goto E
aQ:
	kI = Fn2564(m, ds, 72)
	a = m.M
	C = kI
	goto aR
i:
	aK = fI<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto y
aS:
	if base.F64_ge(i, float64(0)) == 0 {
		goto cJ
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto i
	}
cJ:
	if base.F64_ge(i, float64(2.251799813685248e+15)) == 0 {
		goto F
	}
	if base.F64_lt(i, float64(2.251804108652544e+15)) == 0 {
		goto F
	}
	dy = base.I32_trunc_sat_f64_u(base.F64_add(i, float64(-2.251799813685248e+15)))
cK:
	aK = base.I64_extend_i32_u(dy) | -2212217395085312
	goto y
aT:
	fL = 9221120237041090560
	goto aU
F:
	kK = 0
	dw = Fn2542(m, kK, 4)
	a = m.M
	kL = *(*int32)(unsafe.Add(a, _consts[11]))
	bl = dw + kL
	fM = base.I64_trunc_sat_f64_u(base.F64_abs(i))
	*(*int64)(unsafe.Add(a, uint32(bl)+8)) = fM
	*(*int32)(unsafe.Add(a, uint32(bl))) = base.F64_lt(i, float64(0))
	if uint64(fM) < 4294967296 {
		goto cL
	}
	dx = 2
cM:
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = dx
	dy = dw
	goto cK
cL:
	dx = 1
	goto cM
aV:
	fN = -2243003720663040
	goto aW
a0:
	if 9218868437227405311 < base.I64_reinterpret_f64(Q)&9223372036854775807 {
		dB = 0
		goto cN
	}
	ht = float64(4.294967296e+09)
	b6 = base.F64_copysign(base.F64_sub(Q, base.F64_mul(base.F64_trunc(base.F64_mul(Q, float64(2.3283064365386963e-10))), ht)), Q)
	if base.F64_lt(b6, float64(0)) != 0 {
		goto cO
	}
	hu = b6
cP:
	dB = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(hu))
cN:
	dC = dB
	goto a1
cO:
	hu = base.F64_add(b6, ht)
	goto cP
cH:
	dD = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	dE = 72
	dF = int32(*(*uint16)(unsafe.Add(a, uint32(dD<<1)+uint32(_consts[13]))))
	bm = dD * 12
	au = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[14])))
	kW = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[15])))
	if uint32(kW) <= uint32(au) {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[14]))) = au + dF
	kX = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*uint8)(unsafe.Add(a, uint32(kX+int32(uint32(au)>>4)))) = uint8(dE)
	X = au
cR:
	av = V + X
	*(*int64)(unsafe.Add(a, uint32(av)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = X + 16
	*(*int32)(unsafe.Add(a, uint32(av))) = 0
	sm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = sm
	sn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = sn
	dG = b + 1472
	j = *(*float64)(unsafe.Add(a, uint32(dG)))
	fX = *(*int64)(unsafe.Add(a, uint32(dG)+8))
	fY = fX + -1
	if 3 < uint64(fY) {
		goto j
	}
	switch base.I32_wrap_i64(fY) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto cS
	}
	fZ = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(fZ) {
		goto cT
	}
	f0 = fZ
cU:
	aL = f0
G:
	k1 = 0
	k2 = *(*int32)(unsafe.Add(a, _consts[11]))
	dK = k2 + X
	*(*int32)(unsafe.Add(a, uint32(dK))) = 1
	if aL == 0 {
		goto cV
	}
	f2 = aL
cW:
	*(*int64)(unsafe.Add(a, uint32(dK+k1)+16)) = f2
	*(*int32)(unsafe.Add(a, uint32(av))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3328)) = base.F64_convert_i32_u(X)
	f3 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = f3
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = f3
	so = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = so
	sp = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = sp
	sq = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = sq
	Fn1263(m, b+6272, b+1456, b+1440)
	a = m.M
	k3 = m.ExcPending
	if k3 != 0 {
		goto a
	}
	sr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = sr
	ss = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = ss
	goto cI
cQ:
	kY = Fn2564(m, dF, dE)
	a = m.M
	X = kY
	goto cR
j:
	aL = fX<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto G
cS:
	if base.F64_ge(j, float64(0)) == 0 {
		goto cX
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto j
	}
cX:
	if base.F64_ge(j, float64(2.251799813685248e+15)) == 0 {
		goto H
	}
	if base.F64_lt(j, float64(2.251804108652544e+15)) == 0 {
		goto H
	}
	dJ = base.I32_trunc_sat_f64_u(base.F64_add(j, float64(-2.251799813685248e+15)))
cY:
	aL = base.I64_extend_i32_u(dJ) | -2212217395085312
	goto G
cT:
	f0 = 9221120237041090560
	goto cU
H:
	kZ = 0
	dH = Fn2542(m, kZ, 4)
	a = m.M
	k0 = *(*int32)(unsafe.Add(a, _consts[11]))
	bn = dH + k0
	f1 = base.I64_trunc_sat_f64_u(base.F64_abs(j))
	*(*int64)(unsafe.Add(a, uint32(bn)+8)) = f1
	*(*int32)(unsafe.Add(a, uint32(bn))) = base.F64_lt(j, float64(0))
	if uint64(f1) < 4294967296 {
		goto cZ
	}
	dI = 2
c0:
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = dI
	dJ = dH
	goto cY
cZ:
	dI = 1
	goto c0
cV:
	f2 = -2243003720663040
	goto cW
u:
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+4048)) = aN
	f8 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2032)))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = f8
	vJ = *(*float64)(unsafe.Add(a, uint32(d)+2024))
	*(*float64)(unsafe.Add(a, uint32(b)+4032)) = vJ
	sR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = sR
	sS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = sS
	sT = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = sT
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = f8
	Fn736(m, b+6272, l1, b+1104, b+1088)
	a = m.M
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	sU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = sU
	sV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(l2))) = sV
	lf = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if lf != 7 {
		goto c1
	}
	vK = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(vK) == 0 {
		goto I
	}
c1:
	sW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = sW
	sX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = sX
	Fn2673(m, b+6272, b+1072, 73776, 1410128)
	a = m.M
	lg = m.ExcPending
	if lg != 0 {
		goto a
	}
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = ga
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ga
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = f9
	lh = Fn2654(m, b+1056, 93912, 1)
	a = m.M
	if lh != 0 {
		goto I
	}
	sY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = sY
	sZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = sZ
c2:
	s0 = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(l2))) = s0
	gb = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = gb
	hx = *(*float64)(unsafe.Add(a, uint32(l2)))
	gc = gb & 4294967295
	if gc == 7 {
		goto c3
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = 4607182418800017408
c4:
	s1 = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = s1
	s2 = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = s2
	s3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = s3
	s4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = s4
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3952)) = aN
	dM = 7
	li = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1936)))
	if li != dM {
		goto J
	}
	vL = *(*float64)(unsafe.Add(a, uint32(d)+1928))
	if base.I32_trunc_sat_f64_u(vL) != 0 {
		goto J
	}
	dY = dM
	hB = float64(0)
c5:
	dZ = b + 3936
	lC = 4
	d0 = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	d1 = int32(*(*uint16)(unsafe.Add(a, uint32(d0<<1)+uint32(_consts[13]))))
	bv = d0 * 12
	az = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[14])))
	lD = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[15])))
	if uint32(lD) <= uint32(az) {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[14]))) = az + d1
	lE = *(*int32)(unsafe.Add(a, _consts[16]))
	lF = 7
	*(*uint8)(unsafe.Add(a, uint32(lE+int32(uint32(az)>>4)))) = uint8(lF)
	aA = az
c7:
	*(*int64)(unsafe.Add(a, uint32(dZ)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(dZ))) = base.F64_convert_i32_u(aA)
	lH = 0
	lI = *(*int32)(unsafe.Add(a, _consts[11]))
	aB = lI + aA
	*(*uint16)(unsafe.Add(a, uint32(aB)+2)) = uint16(lC)
	*(*uint16)(unsafe.Add(a, uint32(aB))) = uint16(lH)
	*(*int64)(unsafe.Add(a, uint32(aB)+4)) = 65536
	d2 = aA + 16
	d3 = 2147483647
	if uint32(d2) < uint32(d3) {
		goto c8
	}
	d4 = d3
c9:
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = d4
	vN = *(*float64)(unsafe.Add(a, uint32(b)+3936))
	h = e + base.I32_trunc_sat_f64_u(vN)
	vO = *(*float64)(unsafe.Add(a, uint32(b)+3968))
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = vO
	s9 = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(s9)
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(dY)
	lJ = 1793
	*(*uint16)(unsafe.Add(a, uint32(h)+18)) = uint16(lJ)
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = hB
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = 4737786807993761792
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = 0
	lK = 4
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(lK)
	d5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[38])))
	if d5 != 0 {
		goto da
	}
	lL = 0
	lM = m.G0
	s = lM - 32
	m.G0 = s
	lN = *(*int32)(unsafe.Add(a, _consts[11]))
	Z = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[39])))
	bw = Fn2633(m, Z, Z)
	a = m.M
	d6 = Z << 3
	if d6 == lL {
		goto db
	}
	bx = *(*int32)(unsafe.Add(a, _consts[11]))
	lO = *(*int32)(unsafe.Add(a, uint32(bx+bw)+4))
	base.MemoryCopy(m, bx+lO, bx+110072, d6)
db:
	if Z < 1 {
		goto dc
	}
	lP = 0
	lQ = *(*int32)(unsafe.Add(a, _consts[11]))
	by = 110072
	bz = lP
	bA = lQ
dd:
	gg = *(*int64)(unsafe.Add(a, uint32(bA+by)))
	if gg&-8796093022208 != -1618481116086272 {
		d7 = bA
		goto de
	}
	lR = Fn2642(m, base.I32_wrap_i64(gg))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(s)+16)) = base.F64_convert_i32_u(lR)
	gh = 72
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = gh
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = gh
	ta = *(*int64)(unsafe.Add(a, uint32(s)+16))
	*(*int64)(unsafe.Add(a, uint32(s))) = ta
	Fn2639(m, bw, bz, s)
	a = m.M
	lS = *(*int32)(unsafe.Add(a, _consts[11]))
	d7 = lS
de:
	d8 = bz + 1
	if Z != d8 {
		by = by + 8
		bz = d8
		bA = d7
		goto dd
	}
dc:
	m.G0 = s + 32
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = base.F64_convert_i32_u(bw)
	gi = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = gi
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = gi
	tb = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = tb
	tc = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = tc
	td = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = td
	Fn1500(m, b+6272, b+1008, 1071800, b+992)
	a = m.M
	lT = m.ExcPending
	if lT != 0 {
		goto a
	}
df:
	lU = *(*int32)(unsafe.Add(a, uint32(b)+3992))
	if lU == 0 {
		goto dg
	}
	te = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = te
	tf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = tf
	tg = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = tg
	th = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = th
	Fn1576(m, b+6272, b+976, 87816, b+960, 1410200, 1)
	a = m.M
	lV = m.ExcPending
	if lV != 0 {
		goto a
	}
	ti = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ti
	tj = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = tj
	Fn28(m, l4, l1, b+944)
	a = m.M
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
	lX = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if lX == 0 {
		goto dh
	}
	tk = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = tk
	tl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = tl
	tm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = tm
	tn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = tn
	Fn1576(m, b+6272, b+928, 4488, b+912, 1410344, 1)
	a = m.M
	lY = m.ExcPending
	if lY != 0 {
		goto a
	}
	to = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = to
	tp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = tp
	tq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = tq
	tr = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = tr
	Fn1576(m, b+6272, b+896, 87720, b+880, 1410416, 1)
	a = m.M
	lZ = m.ExcPending
	if lZ != 0 {
		goto a
	}
	ts = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = ts
	tt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = tt
	*(*uint8)(unsafe.Add(a, uint32(d)+2016)) = uint8(g)
	vP = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(d)+2008)) = vP
	if uint32(aO) < 3 {
		goto k
	}
	l5 = 0
	d9 = *(*int32)(unsafe.Add(a, _consts[40]))
	if d9 == l5 {
		goto k
	}
	if uint32(l1) < uint32(d9) {
		goto di
	}
	l6 = *(*int32)(unsafe.Add(a, _consts[41]))
	ea = int32(uint32(l1) >> 5)
	eb = l6 + ea&134217472 + ea&224
	tu = *(*int64)(unsafe.Add(a, uint32(eb)))
	tv = *(*int64)(unsafe.Add(a, uint32(eb)+16))
	if tu&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(tv^-1) == 0 {
		goto k
	}
di:
	l7 = *(*int32)(unsafe.Add(a, _consts[42]))
	l8 = 1
	*(*uint8)(unsafe.Add(a, uint32(l7+int32(uint32(l1)>>9)))) = uint8(l8)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3904)) = aN
	l9 = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+2064)) = uint8(l9)
	*(*int64)(unsafe.Add(a, uint32(d)+2056)) = 0
	ma = 0
	ec = *(*int32)(unsafe.Add(a, _consts[40]))
	if ec == ma {
		goto K
	}
	if uint32(l1) < uint32(ec) {
		goto dj
	}
	mb = *(*int32)(unsafe.Add(a, _consts[41]))
	ed = int32(uint32(l1) >> 5)
	ee = mb + ed&134217472 + ed&224
	tw = *(*int64)(unsafe.Add(a, uint32(ee)))
	tx = *(*int64)(unsafe.Add(a, uint32(ee)+16))
	if tw&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(tx^-1) == 0 {
		goto K
	}
dj:
	mc = *(*int32)(unsafe.Add(a, _consts[42]))
	md = 1
	*(*uint8)(unsafe.Add(a, uint32(mc+int32(uint32(l1)>>9)))) = uint8(md)
K:
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = 0
dk:
	ty = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = ty
	tz = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = tz
	if gc != 7 {
		goto dl
	}
	if base.I32_trunc_sat_f64_u(hx) == 0 {
		goto au
	}
dl:
	tA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = tA
	tB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = tB
	Fn592(m, b+3568, b+864)
	a = m.M
	me = m.ExcPending
	if me != 0 {
		goto a
	}
	gj = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	if 1 < uint64(gj+-1) {
		goto dm
	}
	hC = *(*float64)(unsafe.Add(a, uint32(b)+3568))
	hD = float64(0)
	if base.F64_gt(hC, hD)|base.F64_lt(hC, hD) == 1 {
		goto L
	}
M:
	if g == 0 {
		goto dn
	}
	gm = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = gm
	gn = 4737786807993761792
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = gn
	tG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = tG
	tH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = tH
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = gn
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = gm
	Fn1576(m, b+4064, b+800, 87920, b+784, 1410560, 1)
	a = m.M
	mk = m.ExcPending
	if mk != 0 {
		goto a
	}
do:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
at:
	if bo&255 == 0 {
		goto v
	}
	sP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = sP
	sQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = sQ
	ld = Fn2548(m, b+1120)
	a = m.M
	if ld == 0 {
		goto v
	}
	goto u
I:
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = 0
	goto c2
dn:
	Fn2562(m, 42, 67664)
	a = m.M
	ml = m.ExcPending
	if ml != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dp:
	Fn2562(m, 42, 67664)
	a = m.M
	mj = m.ExcPending
	if mj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dh:
	Fn2562(m, 42, 67664)
	a = m.M
	mi = m.ExcPending
	if mi != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dg:
	Fn2562(m, 42, 67664)
	a = m.M
	mh = m.ExcPending
	if mh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c3:
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = 2
	dL = base.I32_trunc_sat_f64_u(hx)
	if dL != 0 {
		goto dq
	}
	hy = float64(0)
dr:
	*(*float64)(unsafe.Add(a, uint32(b)+4000)) = hy
	if dL == 0 {
		goto dk
	}
	goto c4
dq:
	hy = float64(1)
	goto dr
J:
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1904)))
	hz = *(*float64)(unsafe.Add(a, uint32(d)+1896))
	*(*float64)(unsafe.Add(a, uint32(b)+3936)) = hz
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = base.I64_extend_i32_u(dN) & 255
	vM = *(*float64)(unsafe.Add(a, uint32(d)+1912))
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1920)))
	dO = b + 3920
	lk = 2
	dP = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	dQ = int32(*(*uint16)(unsafe.Add(a, uint32(dP<<1)+uint32(_consts[13]))))
	bp = dP * 12
	aw = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[14])))
	ll = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[15])))
	if uint32(ll) <= uint32(aw) {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[14]))) = aw + dQ
	lm = *(*int32)(unsafe.Add(a, _consts[16]))
	ln = 7
	*(*uint8)(unsafe.Add(a, uint32(lm+int32(uint32(aw)>>4)))) = uint8(ln)
	ax = aw
dt:
	*(*int64)(unsafe.Add(a, uint32(dO)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(dO))) = base.F64_convert_i32_u(ax)
	lp = 0
	lq = *(*int32)(unsafe.Add(a, _consts[11]))
	ay = lq + ax
	*(*uint16)(unsafe.Add(a, uint32(ay)+2)) = uint16(lk)
	*(*uint16)(unsafe.Add(a, uint32(ay))) = uint16(lp)
	*(*int64)(unsafe.Add(a, uint32(ay)+4)) = 65536
	dR = ax + 16
	dS = 2147483647
	if uint32(dR) < uint32(dS) {
		goto du
	}
	dT = dS
dv:
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = dT
	hA = *(*float64)(unsafe.Add(a, uint32(b)+3920))
	D = e + base.I32_trunc_sat_f64_u(hA)
	*(*uint8)(unsafe.Add(a, uint32(D)+16)) = uint8(dN)
	*(*uint8)(unsafe.Add(a, uint32(D)+17)) = uint8(lj)
	*(*float64)(unsafe.Add(a, uint32(D)+32)) = vM
	*(*float64)(unsafe.Add(a, uint32(D)+24)) = hz
	lr = 2
	*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(lr)
	dU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[43])))
	if dU != 0 {
		goto dw
	}
	ls = 0
	lt = m.G0
	r = lt - 32
	m.G0 = r
	lu = *(*int32)(unsafe.Add(a, _consts[11]))
	Y = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[44])))
	bq = Fn2633(m, Y, Y)
	a = m.M
	dV = Y << 3
	if dV == ls {
		goto dx
	}
	br = *(*int32)(unsafe.Add(a, _consts[11]))
	lv = *(*int32)(unsafe.Add(a, uint32(br+bq)+4))
	base.MemoryCopy(m, br+lv, br+110040, dV)
dx:
	if Y < 1 {
		goto dy
	}
	lw = 0
	lx = *(*int32)(unsafe.Add(a, _consts[11]))
	bs = 110040
	bt = lw
	bu = lx
dz:
	gd = *(*int64)(unsafe.Add(a, uint32(bu+bs)))
	if gd&-8796093022208 != -1618481116086272 {
		dW = bu
		goto dA
	}
	ly = Fn2642(m, base.I32_wrap_i64(gd))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(r)+16)) = base.F64_convert_i32_u(ly)
	ge = 72
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = ge
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = ge
	s5 = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(r))) = s5
	Fn2639(m, bq, bt, r)
	a = m.M
	lz = *(*int32)(unsafe.Add(a, _consts[11]))
	dW = lz
dA:
	dX = bt + 1
	if Y != dX {
		bs = bs + 8
		bt = dX
		bu = dW
		goto dz
	}
dy:
	m.G0 = r + 32
	*(*float64)(unsafe.Add(a, uint32(b)+3664)) = base.F64_convert_i32_u(bq)
	gf = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = gf
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = gf
	s6 = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = s6
	s7 = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = s7
	s8 = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = s8
	Fn1500(m, b+6272, b+1040, 1071728, b+1024)
	a = m.M
	lA = m.ExcPending
	if lA != 0 {
		goto a
	}
dB:
	lB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3928)))
	dY = lB
	hB = hA
	goto c5
ds:
	lo = Fn2564(m, dQ, 7)
	a = m.M
	ax = lo
	goto dt
du:
	dT = dR
	goto dv
dw:
	*(*uint16)(unsafe.Add(a, uint32(D)+6)) = uint16(dU)
	goto dB
c6:
	lG = Fn2564(m, d1, 7)
	a = m.M
	aA = lG
	goto c7
c8:
	d4 = d2
	goto c9
da:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(d5)
	goto df
L:
	if g == 0 {
		goto dp
	}
	gk = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = gk
	gl = 4629700416936869888
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = gl
	tE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = tE
	tF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = tF
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = gl
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = gk
	Fn1576(m, b+4064, b+832, 87920, b+816, 1410488, 1)
	a = m.M
	mg = m.ExcPending
	if mg != 0 {
		goto a
	}
	goto do
dm:
	if gj == 0 {
		goto M
	}
	tC = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = tC
	tD = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = tD
	mf = Fn2548(m, b+848)
	a = m.M
	if mf == 0 {
		goto M
	}
	goto L
av:
	mo = Fn2564(m, eh, ef)
	a = m.M
	aa = mo
	goto aw
f:
	aM = gr<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto w
ax:
	if base.F64_ge(k, float64(0)) == 0 {
		goto dC
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto f
	}
dC:
	if base.F64_ge(k, float64(2.251799813685248e+15)) == 0 {
		goto N
	}
	if base.F64_lt(k, float64(2.251804108652544e+15)) == 0 {
		goto N
	}
	el = base.I32_trunc_sat_f64_u(base.F64_add(k, float64(-2.251799813685248e+15)))
dD:
	aM = base.I64_extend_i32_u(el) | -2212217395085312
	goto w
ay:
	gu = 9221120237041090560
	goto az
N:
	mp = 0
	ej = Fn2542(m, mp, 4)
	a = m.M
	mq = *(*int32)(unsafe.Add(a, _consts[11]))
	bC = ej + mq
	gv = base.I64_trunc_sat_f64_u(base.F64_abs(k))
	*(*int64)(unsafe.Add(a, uint32(bC)+8)) = gv
	*(*int32)(unsafe.Add(a, uint32(bC))) = base.F64_lt(k, float64(0))
	if uint64(gv) < 4294967296 {
		goto dE
	}
	ek = 2
dF:
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = ek
	el = ej
	goto dD
dE:
	ek = 1
	goto dF
aA:
	gw = -2243003720663040
	goto aB
r:
	Fn132(m, b+6272, l1)
	a = m.M
	my = m.ExcPending
	if my != 0 {
		goto a
	}
	tV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = tV
	tW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = tW
	Fn2673(m, b+6272, b+624, 87880, 1410776)
	a = m.M
	mz = m.ExcPending
	if mz != 0 {
		goto a
	}
	gD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = gE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = gE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = gD
	vQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	tX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	en = b + 4064
	mA = 2
	eo = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	ep = int32(*(*uint16)(unsafe.Add(a, uint32(eo<<1)+uint32(_consts[13]))))
	bD = eo * 12
	aE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[14])))
	mB = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[15])))
	if uint32(mB) <= uint32(aE) {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[14]))) = aE + ep
	mC = *(*int32)(unsafe.Add(a, _consts[16]))
	mD = 7
	*(*uint8)(unsafe.Add(a, uint32(mC+int32(uint32(aE)>>4)))) = uint8(mD)
	aF = aE
dH:
	*(*int64)(unsafe.Add(a, uint32(en)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(en))) = base.F64_convert_i32_u(aF)
	mF = 0
	mG = *(*int32)(unsafe.Add(a, _consts[11]))
	aG = mG + aF
	*(*uint16)(unsafe.Add(a, uint32(aG)+2)) = uint16(mA)
	*(*uint16)(unsafe.Add(a, uint32(aG))) = uint16(mF)
	*(*int64)(unsafe.Add(a, uint32(aG)+4)) = 65536
	eq = aF + 16
	er = 2147483647
	if uint32(eq) < uint32(er) {
		goto dI
	}
	es = er
dJ:
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = es
	vR = *(*float64)(unsafe.Add(a, uint32(b)+4064))
	E = e + base.I32_trunc_sat_f64_u(vR)
	mH = 195
	*(*uint8)(unsafe.Add(a, uint32(E)+16)) = uint8(mH)
	*(*uint8)(unsafe.Add(a, uint32(E)+17)) = uint8(tX)
	*(*float64)(unsafe.Add(a, uint32(E)+32)) = vQ
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = 4681100386512142336
	mI = 2
	*(*uint16)(unsafe.Add(a, uint32(E))) = uint16(mI)
	et = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[45])))
	if et != 0 {
		goto dK
	}
	mJ = 0
	mK = m.G0
	t = mK - 32
	m.G0 = t
	mL = *(*int32)(unsafe.Add(a, _consts[11]))
	ab = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[46])))
	bE = Fn2633(m, ab, ab)
	a = m.M
	eu = ab << 3
	if eu == mJ {
		goto dL
	}
	bF = *(*int32)(unsafe.Add(a, _consts[11]))
	mM = *(*int32)(unsafe.Add(a, uint32(bF+bE)+4))
	base.MemoryCopy(m, bF+mM, bF+110120, eu)
dL:
	if ab < 1 {
		goto dM
	}
	mN = 0
	mO = *(*int32)(unsafe.Add(a, _consts[11]))
	bG = 110120
	bH = mN
	bI = mO
dN:
	gF = *(*int64)(unsafe.Add(a, uint32(bI+bG)))
	if gF&-8796093022208 != -1618481116086272 {
		ev = bI
		goto dO
	}
	mP = Fn2642(m, base.I32_wrap_i64(gF))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(t)+16)) = base.F64_convert_i32_u(mP)
	gG = 72
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = gG
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = gG
	tY = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(t))) = tY
	Fn2639(m, bE, bH, t)
	a = m.M
	mQ = *(*int32)(unsafe.Add(a, _consts[11]))
	ev = mQ
dO:
	ew = bH + 1
	if ab != ew {
		bG = bG + 8
		bH = ew
		bI = ev
		goto dN
	}
dM:
	m.G0 = t + 32
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = base.F64_convert_i32_u(bE)
	gH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = gH
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = gH
	tZ = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = tZ
	t0 = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = t0
	t1 = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = t1
	Fn1500(m, b+6272, b+608, 1071872, b+592)
	a = m.M
	mR = m.ExcPending
	if mR != 0 {
		goto a
	}
dP:
	t2 = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = t2
	t3 = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = t3
	if 33030144 <= uint32(b+6272) {
		goto O
	}
	mS = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(mS-(b+6272)) < 131073 {
		goto O
	}
	Fn946(m, b+6272)
	a = m.M
	mT = m.ExcPending
	if mT != 0 {
		goto a
	}
O:
	gI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = gI
	gJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = gJ
	gK = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = gK
	gL = 4626885667169763328
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = gL
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = gL
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = gI
	t4 = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = t4
	t5 = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = t5
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = gJ
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = gK
	t6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = t6
	t7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = t7
	Fn818(m, b+6208, l1, b+576, b+560, b+544, b+528)
	a = m.M
	mU = m.ExcPending
	if mU != 0 {
		goto a
	}
	mV = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	if mV == 0 {
		goto dQ
	}
	gM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = gM
	gN = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = gN
	t8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = t8
	t9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = t9
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = gM
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = gN
	Fn1576(m, b+6240, b+512, 87920, b+496, 1410848, 1)
	a = m.M
	mW = m.ExcPending
	if mW != 0 {
		goto a
	}
	ua = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ua
	ub = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ub
	uc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uc
	ud = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = ud
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = 0
	if 33030144 <= uint32(b+6272) {
		goto P
	}
	mX = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(mX-(b+6272)) < 131073 {
		goto P
	}
	Fn946(m, b+6272)
	a = m.M
	mY = m.ExcPending
	if mY != 0 {
		goto a
	}
P:
	gO = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = gO
	gP = 4619567317775286272
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = gP
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = gP
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = gO
	ue = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ue
	uf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = uf
	ug = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ug
	uh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = uh
	ui = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ui
	uj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = uj
	Fn818(m, b+6224, l1, b+480, b+464, b+448, b+432)
	a = m.M
	mZ = m.ExcPending
	if mZ != 0 {
		goto a
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	if m0 == 0 {
		goto dR
	}
	uk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = uk
	ul = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ul
	um = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = um
	un = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = un
	Fn1576(m, b+6256, b+416, 87920, b+400, 1119104, 1)
	a = m.M
	m1 = m.ExcPending
	if m1 != 0 {
		goto a
	}
	uo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = uo
	up = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = up
	m2 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if m2 == 0 {
		goto dS
	}
	uq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = uq
	ur = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ur
	us = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = us
	ut = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ut
	Fn1576(m, b+4048, b+384, 4488, b+368, 1410920, 1)
	a = m.M
	m3 = m.ExcPending
	if m3 != 0 {
		goto a
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	if m4 == 0 {
		goto dT
	}
	uu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = uu
	uv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = uv
	uw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = uw
	ux = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ux
	Fn1576(m, b+6272, b+352, 4488, b+336, 1410992, 1)
	a = m.M
	m5 = m.ExcPending
	if m5 != 0 {
		goto a
	}
	uy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = uy
	uz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = uz
	uA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = uA
	uB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = uB
	uC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = uC
	uD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = uD
	Fn1576(m, b+6272, b+320, 87688, b+304, 1411064, 1)
	a = m.M
	m6 = m.ExcPending
	if m6 != 0 {
		goto a
	}
	uE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = uE
	uF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = uF
	if g == 0 {
		goto dU
	}
	uG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = uG
	uH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = uH
	uI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = uI
	uJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = uJ
	Fn1576(m, b+4000, b+288, 87720, b+272, 1411136, 1)
	a = m.M
	m7 = m.ExcPending
	if m7 != 0 {
		goto a
	}
	uK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = uK
	uL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = uL
	Fn2673(m, b+3984, b+256, 87720, 1411208)
	a = m.M
	m8 = m.ExcPending
	if m8 != 0 {
		goto a
	}
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = gR
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = gR
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = gQ
	vS = *(*float64)(unsafe.Add(a, uint32(l4)))
	uM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	Fn456(m, b+6272, l1)
	a = m.M
	m9 = m.ExcPending
	if m9 != 0 {
		goto a
	}
	vT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	uN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	na = 2
	ex = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	ey = int32(*(*uint16)(unsafe.Add(a, uint32(ex<<1)+uint32(_consts[13]))))
	bJ = ex * 12
	aH = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[14])))
	nb = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[15])))
	if uint32(nb) <= uint32(aH) {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[14]))) = aH + ey
	nc = *(*int32)(unsafe.Add(a, _consts[16]))
	nd = 7
	*(*uint8)(unsafe.Add(a, uint32(nc+int32(uint32(aH)>>4)))) = uint8(nd)
	aI = aH
dW:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = base.F64_convert_i32_u(aI)
	nf = 0
	ng = *(*int32)(unsafe.Add(a, _consts[11]))
	aJ = ng + aI
	*(*uint16)(unsafe.Add(a, uint32(aJ)+2)) = uint16(na)
	*(*uint16)(unsafe.Add(a, uint32(aJ))) = uint16(nf)
	*(*int64)(unsafe.Add(a, uint32(aJ)+4)) = 65536
	ez = aI + 16
	eA = 2147483647
	if uint32(ez) < uint32(eA) {
		goto dX
	}
	eB = eA
dY:
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = eB
	vU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	F = e + base.I32_trunc_sat_f64_u(vU)
	*(*uint8)(unsafe.Add(a, uint32(F)+16)) = uint8(uM)
	*(*uint8)(unsafe.Add(a, uint32(F)+17)) = uint8(uN)
	*(*float64)(unsafe.Add(a, uint32(F)+32)) = vT
	*(*float64)(unsafe.Add(a, uint32(F)+24)) = vS
	nh = 2
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(nh)
	eC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[25])))
	if eC != 0 {
		goto dZ
	}
	ni = 0
	nj = m.G0
	u = nj - 32
	m.G0 = u
	nk = *(*int32)(unsafe.Add(a, _consts[11]))
	ac = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[26])))
	bK = Fn2633(m, ac, ac)
	a = m.M
	eD = ac << 3
	if eD == ni {
		goto d0
	}
	bL = *(*int32)(unsafe.Add(a, _consts[11]))
	nl = *(*int32)(unsafe.Add(a, uint32(bL+bK)+4))
	base.MemoryCopy(m, bL+nl, bL+110216, eD)
d0:
	if ac < 1 {
		goto d1
	}
	nm = 0
	nn = *(*int32)(unsafe.Add(a, _consts[11]))
	bM = 110216
	bN = nm
	bO = nn
d2:
	gS = *(*int64)(unsafe.Add(a, uint32(bO+bM)))
	if gS&-8796093022208 != -1618481116086272 {
		eE = bO
		goto d3
	}
	no = Fn2642(m, base.I32_wrap_i64(gS))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(u)+16)) = base.F64_convert_i32_u(no)
	gT = 72
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = gT
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = gT
	uO = *(*int64)(unsafe.Add(a, uint32(u)+16))
	*(*int64)(unsafe.Add(a, uint32(u))) = uO
	Fn2639(m, bK, bN, u)
	a = m.M
	np = *(*int32)(unsafe.Add(a, _consts[11]))
	eE = np
d3:
	eF = bN + 1
	if ac != eF {
		bM = bM + 8
		bN = eF
		bO = eE
		goto d2
	}
d1:
	m.G0 = u + 32
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = base.F64_convert_i32_u(bK)
	gU = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = gU
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = gU
	uP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = uP
	uQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = uQ
	uR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = uR
	Fn1500(m, b+8320, b+240, 1072016, b+224)
	a = m.M
	nq = m.ExcPending
	if nq != 0 {
		goto a
	}
d4:
	uS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = uS
	uT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = uT
	nr = *(*int32)(unsafe.Add(a, uint32(b)+3976))
	if nr == 0 {
		goto d5
	}
	uU = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = uU
	uV = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = uV
	uW = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = uW
	uX = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = uX
	Fn1576(m, b+6272, b+208, 87816, b+192, 1411496, 1)
	a = m.M
	ns = m.ExcPending
	if ns != 0 {
		goto a
	}
	uY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	uZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	u0 = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = u0
	u1 = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = u1
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = uZ
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = uY
	u2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = u2
	u3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = u3
	nt = *(*int32)(unsafe.Add(a, uint32(b)+3992))
	Fn257(m, b+3936, l1, b+176, b+160, b+144)
	a = m.M
	nu = m.ExcPending
	if nu != 0 {
		goto a
	}
	if nt == 0 {
		goto d6
	}
	u4 = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u4
	u5 = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = u5
	u6 = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = u6
	u7 = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = u7
	Fn1576(m, b+6272, b+128, 87904, b+112, 1411640, 1)
	a = m.M
	nv = m.ExcPending
	if nv != 0 {
		goto a
	}
	gV = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3488)))
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = gV
	vV = *(*float64)(unsafe.Add(a, uint32(d)+3480))
	*(*float64)(unsafe.Add(a, uint32(b)+3920)) = vV
	u8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u8
	u9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = u9
	va = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = va
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gV
	Fn1576(m, b+6272, b+96, 87816, b+80, 1411712, 1)
	a = m.M
	nw = m.ExcPending
	if nw != 0 {
		goto a
	}
	gW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = gW
	gX = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = gX
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gW
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gX
	vb = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = vb
	vc = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = vc
	Fn459(m, l0, b+64, b+48)
	a = m.M
	nx = m.ExcPending
	if nx != 0 {
		goto a
	}
	goto b
am:
	if gC == 0 {
		goto s
	}
	tT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = tT
	tU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = tU
	mx = Fn2548(m, b+640)
	a = m.M
	if mx == 0 {
		goto s
	}
	goto r
dG:
	mE = Fn2564(m, ep, 7)
	a = m.M
	aF = mE
	goto dH
dI:
	es = eq
	goto dJ
dK:
	*(*uint16)(unsafe.Add(a, uint32(E)+6)) = uint16(et)
	goto dP
d6:
	Fn2562(m, 42, 67664)
	a = m.M
	nE = m.ExcPending
	if nE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d5:
	Fn2562(m, 42, 67664)
	a = m.M
	nD = m.ExcPending
	if nD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dU:
	Fn2562(m, 42, 67664)
	a = m.M
	nC = m.ExcPending
	if nC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dT:
	Fn2562(m, 42, 67664)
	a = m.M
	nB = m.ExcPending
	if nB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dS:
	Fn2562(m, 42, 67664)
	a = m.M
	nA = m.ExcPending
	if nA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dR:
	Fn2562(m, 42, 67664)
	a = m.M
	nz = m.ExcPending
	if nz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dQ:
	Fn2562(m, 42, 67664)
	a = m.M
	ny = m.ExcPending
	if ny != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dV:
	ne = Fn2564(m, ey, 7)
	a = m.M
	aI = ne
	goto dW
dX:
	eB = ez
	goto dY
dZ:
	*(*uint16)(unsafe.Add(a, uint32(F)+6)) = uint16(eC)
	goto d4
}
func Fn73(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, b, s, t, u, v, f, g, h, w, x, y, z, A, B, C int32
	var D, i, E int32
	var j, F, G, H, I, J, K, L, N, O, P, Q, R, S, T, U int64
	var k, l, c, n, V, W, X, Y, o int64
	var d, p, e, q, Z float64
	r = m.G0
	b = r - 2336
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(s-(b+288)) < 131073 {
		goto c
	}
	Fn946(m, b+288)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = j
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = G
	Fn2673(m, b+272, b+160, 87888, 1353608)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+280))
	if H == 1 {
		f = b + 272
		goto d
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = J
	Fn1125(m, b+240, b+144)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = b + 240
d:
	d = *(*float64)(unsafe.Add(a, uint32(f)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto e
	}
	h = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
f:
	if h&9270 == 0 {
		goto g
	}
	K = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = L
	Fn2673(m, b+256, b+128, 87720, 1353680)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l3))) = O
h:
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x != 7 {
		goto i
	}
	Z = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(Z) == 0 {
		goto b
	}
i:
	P = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = S
	Fn74(m, b+240, l1, b+112, b+96)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = U
	Fn2673(m, b+240, b+80, 87688, 1353752)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		k = *(*int64)(unsafe.Add(a, uint32(b)+248))
		*(*int64)(unsafe.Add(a, uint32(b)+264)) = k
		l = *(*int64)(unsafe.Add(a, uint32(b)+240))
		*(*int64)(unsafe.Add(a, uint32(b)+256)) = l
		*(*int64)(unsafe.Add(a, uint32(l3)+8)) = k
		*(*int64)(unsafe.Add(a, uint32(l3))) = l
		goto h
	}
a:
	return
e:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		g = 0
		goto j
	}
	p = float64(4.294967296e+09)
	e = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), p)), d)
	if base.F64_lt(e, float64(0)) != 0 {
		goto k
	}
	q = e
l:
	g = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(q))
j:
	h = g
	goto f
k:
	q = base.F64_add(e, p)
	goto l
b:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	m.G0 = b + 2336
	return
g:
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[49]))
	C = Fn2542(m, A, 6)
	a = m.M
	D = *(*int32)(unsafe.Add(a, _consts[11]))
	i = C + D
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(i))) = B + 587
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	n = 2
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	V = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	Fn69(m, b+176, b+64, l1, b+48, b+32, b+16, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn74(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var hk, b, hl, hm, hn, ho, hp, hq, hr, cE, hs, ht, a8, aI, hu, ai int32
	var U, hv, n, cF, cG, hw, aJ, aj, V, hx, o, cH, cI, hy, aK, hz int32
	var e, f, cJ, hA, hB, hC, hD, cK, hE, cL, cM, hF, hG, hH, a9, hI int32
	var ba, hJ, h, bb, i, hK, hL, hM, hN, hO, hP, cN, J, hQ, hR, hS int32
	var hT, hU, hV, hW, cO, K, hX, hY, hZ, h0, h1, h2, h3, cP, L, h4 int32
	var h5, h6, h7, h8, h9, ia, ib, ic, id, cQ, ie, ig, ih, p, ii, ak int32
	var bc, cR, bd, ij, ik, il, be, bf, bg, im, in, cS, cT, io, ip, q int32
	var iq, al, bh, cU, bi, ir, is, it, bj, bk, bl, iu, iv, cV, cW, cX int32
	var iw, cY, cZ, bm, aL, ix, iy, iz, iA, aM, iB, iC, aN, c0, c1, c2 int32
	var am, iD, iE, c3, iF, iG, r, iH, an, bn, c4, bo, iI, iJ, iK, bp int32
	var bq, br, iL, iM, c5, c6, iN, bs, iO, iP, bt, iQ, iR, c7, iS, c8 int32
	var c9, bu, aO, iT, iU, iV, iW, aP, iX, iY, aQ, da, db, dc, N, iZ int32
	var i0, dd, i1, i2, s, i3, ao, bv, de, bw, i4, i5, i6, bx, by, bz int32
	var i7, i8, df, dg, i9, ja, dh, d, aR, jb, jc, jd, bA, je, jf, jg int32
	var jh, di, dj, dk, ji, jj, jk, jl, jm, jn, jo, jp, jq, jr, js, jt int32
	var ju, jv, jw, jx, dl, jy, dm, jz, ap, W, jA, t, dn, do, jB, aS int32
	var jC, jD, jE, aq, X, jF, u, dp, dq, jG, ar, dr, jH, jI, jJ, ds int32
	var dt, du, jK, aT, jL, jM, jN, dv, dw, dx, jO, jP, jQ, jR, dy, jS int32
	var dz, jT, dA, dB, jU, jV, jW, jX, jY, as, Y, jZ, v, dC, dD, j0 int32
	var at, dE, j1, j2, j3, j4, j5, j6, j7, j8, dF, j9, dG, dH, ka, kb int32
	var au, kc, kd, ke, dI, dJ, dK, kf, w, kg, kh, ki, kj, kk, kl, km int32
	var kn, ko, kp, kq, kr, ks, kt, ku, kv, kw, av, Z, kx, x, dL, dM int32
	var ky, aw, kz, ax, aa, kA, y, dN, dO, kB, aU, kC, kD, kE, kF, dP int32
	var kG, kH, kI, kJ, kK, kL, kM, kN, bB, dQ, kO, kP, dR, kQ, kR, kS int32
	var kT, kU, kV, kW, z, kX, ay, bC, dS, bD, kY, kZ, k0, bE, bF, bG int32
	var k1, k2, dT, dU, k3, k4, A, k5, az, bH, dV, bI, k6, k7, k8, bJ int32
	var bK, bL, k9, la, dW, dX, dY, lb, dZ, d0, bM, aV, lc, ld, le, lf int32
	var aW, lg, lh, aX, d1, d2, d3, aA, li, lj, d4, lk, ll, B, lm, aB int32
	var bN, d5, bO, ln, lo, lp, bP, bQ, bR, lq, lr, d6, d7, ls, lt, d8 int32
	var d9, bS, aY, lu, lv, lw, lx, aZ, ly, lz, a0, ea, eb, ec, O, lA int32
	var lB, lC, ed, lD, lE, C, lF, aC, bT, ee, bU, lG, lH, lI, bV, bW int32
	var bX, lJ, lK, ef, eg, lL, lM, lN, lO, lP, D, lQ, aD, bY, eh, bZ int32
	var lR, lS, lT, b0, b1, b2, lU, lV, ei, ej, lW, lX, E, lY, aE, b3 int32
	var ek, b4, lZ, l4, l5, b5, b6, b7, l6, l7, el, em, en, l8, eo, ep int32
	var b8, a1, l9, ma, mb, mc, a2, md, me, a3, eq, er, es, aF, mf, mg int32
	var et, mh, mi, F, mj, aG, b9, eu, ca, mk, ml, mm, cb, cc, cd, mn int32
	var mo, ev, ew, mp, ex, mq, ey, ez, ce, a4, mr, ms, mt, mu, a5, mv int32
	var mw, a6, eA, eB, eC, P, mx, my, mz, eD, mA, mB, G, mC, aH, cf int32
	var eE, cg, mD, mE, mF, ch, ci, cj, mG, mH, eF, eG, mI, mJ, mK, mL int32
	var mM, mN, j, ck, mO, mP, cl, mQ, mR, H, mS, mT, mU, mV, mW, mX int32
	var mY, mZ, m0, m1, m2, m3, m4, m5, m6, m7, m8, eH, m9, eI, eJ, na int32
	var nb int32
	var c, nc, nd, eK, ne, eL, k, eM, nf, ng, nh, ni, nj, nk, cm, nl int64
	var cn, nm, nn, eN, eO, no, np, nq, nr, ns, co, nt, nu, eP, eQ, nv int64
	var nw, nx, ny, nz, nA, nB, nC, nD, eR, eS, nE, nF, nG, nH, nI, nJ int64
	var nK, nL, nM, nN, nO, nP, nQ, nR, nS, nT, nU, nV, Q, nW, nX, nY int64
	var nZ, n0, n1, n2, n3, n4, n5, n6, n7, n8, n9, oa, ob, eT, eU, oc int64
	var eV, od, oe, of, og, oh, eW, R, oi, oj, ok, ol, om, on, oo, op int64
	var oq, or, os, ot, ou, ov, ow, ox, oy, oz, eX, eY, oA, eZ, oB, oC int64
	var oD, oE, oF, e0, S, oG, oH, oI, oJ, oK, oL, oM, oN, oO, oP, oQ int64
	var oR, oS, oT, oU, oV, oW, oX, e1, e2, oY, e3, oZ, o0, o1, o2, o3 int64
	var o4, o5, o6, o7, o8, o9, pa, pb, cp, e4, pc, pd, e5, e6, e7, e8 int64
	var pe, e9, fa, pf, fb, fc, pg, fd, ph, pi, pj, pk, pl, fe, pm, pn int64
	var ff, po, pp, fg, fh, pq, pr, fi, ps, pt, fj, pu, pv, fk, fl, pw int64
	var px, py, fm, fn, pz, fo, pA, pB, pC, pD, pE, pF, pG, pH, pI, pJ int64
	var pK, pL, pM, pN, pO, pP, pQ, fp, fq, pR, pS, fr, pT, pU, pV, fs int64
	var pW, pX, pY, pZ, p0, p1, p2, p3, p4, p5, p6, cq, cr, p7, p8, p9 int64
	var qa, ft, fu, qb, qc, qd, qe, qf, qg, fv, fw, qh, qi, fx, fy, qj int64
	var qk, ql, qm, qn, qo, qp, qq, fz, fA, qr, qs, qt, qu, qv, qw, fB int64
	var fC, fD, I, fE, fF, qx, qy, qz, qA, qB, qC, qD, qE, qF, qG, qH int64
	var qI, qJ, qK, qL, fG, fH, qM, qN, qO, fI, qP, qQ, qR, qS, qT, qU int64
	var qV, qW, qX, qY, qZ, q0, q1, fJ, q2, q3, q4, q5, q6, fK, fL, q7 int64
	var q8, fM, q9, ra, rb, fN, rc, rd, re, fO, fP, rf, rg, fQ, rh, ri int64
	var rj, rk, rl, rm, rn, ro, rp, rq, rr, fR, rs, rt, ru, rv, fS, fT int64
	var fU, fV, rw, rx, fW, ry, rz, fX, fY, rA, rB, fZ, rC, rD, rE, rF int64
	var rG, rH, rI, f0, rJ, rK, rL, f1, rM, rN, rO, rP, f2, f3, f4, rQ int64
	var rR, rS, rT, rU, rV, rW, rX, rY, f5, f6, rZ, r0, r1, r2, r3, r4 int64
	var f7, r5, r6, r7, r8, r9, sa, sb, f8, sc, sd, se, sf, sg, sh, si int64
	var sj, sk, sl, sm, sn, so, sp, sq, sr, ss, st, su, f9, ga, sv, sw int64
	var gb, sx, sy, sz, sA, sB, sC, sD, gc, gd, ge, gf, gg, sE, sF, sG int64
	var sH, sI, l, gh, sJ, sK, sL, sM, sN, sO, sP, sQ, sR, sS, sT, sU int64
	var sV, sW, sX, sY, sZ, s0, gi, s1, s2, s3, s4, s5, s6, s7, gj, gk int64
	var s8, s9, gl, cs, ta, tb, gm, gn, gp, gq, ct, tc, td, te, tf, tg int64
	var gr, th, gs, gt, ti, tj, tk, tl, tm, tn, to, tp, tq, tr, gu, gv int64
	var ts, gw, gx, tt, gy, gz, tu, gA, tv, tw, tx, ty, tz, tA, tB, gB int64
	var gC, tC, gD, tD, tE, tF, tG, tH, tI, tJ, tK, tL, tM, tN, tO, tP int64
	var tQ, tR, tS, gE, gF, tT, gG, gH, tU, gI, gJ, tV, gK, tW, tX, tY int64
	var gL, gM, tZ, gN, t0, t1, t2, t3, t4, t5, t6, t7, t8, t9, ua, ub int64
	var uc, ud, ue, gO, gP, uf, ug, uh, ui, gQ int64
	var uj, a7, uk, ul, um, un, uo, up, uq, ur, T, cu, gR, cv, gS, gT float64
	var cw, g, us, ut, ab, ac, uu, gU, gV, gW, uv, uw, ux, uy, uz, ad float64
	var cx, uA, gX, gY, ae, gZ, cy, g0, uB, uC, uD, uE, uF, uG, uH, uI float64
	var uJ, uK, g1, af, g2, cz, g3, ag, g4, cA, g5, g6, g7, uL, uM, uN float64
	var uO, uP, g8, g9, ha, uQ, uR, uS, uT, uU, ah, hb, cB, hc, uV, uW float64
	var uX, uY, uZ, u0, u1, u2, u3, u4, hd, he, hf, hg, hh, u5, u6, u7 float64
	var u8, u9, cC, cD, va, hi, hj float64
	_, _, _ = hu, hK, hL
	hk = m.G0
	b = hk - 8032
	m.G0 = b
	if 33030144 <= uint32(b+3936) {
		goto H
	}
	hl = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(hl-(b+3936)) < 131073 {
		goto H
	}
	Fn946(m, b+3936)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
H:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = c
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
	nc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = nc
	nd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = nd
	Fn2673(m, b+3904, b+2912, 87704, 1351376)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	eK = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = eK
	ne = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = ne
	eL = eK & 4294967295
	if eL != 7 {
		goto I
	}
	uj = *(*float64)(unsafe.Add(a, uint32(b)+3920))
	if base.I32_trunc_sat_f64_u(uj) != 0 {
		goto I
	}
	ho = 0
	hp = *(*int32)(unsafe.Add(a, _consts[49]))
	hq = Fn2542(m, ho, 6)
	a = m.M
	hr = *(*int32)(unsafe.Add(a, _consts[11]))
	cE = hq + hr
	*(*int32)(unsafe.Add(a, uint32(cE)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(cE))) = hp + 579
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = k
	eM = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	nf = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = nf
	ng = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ng
	nh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = nh
	ni = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ni
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eM
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	Fn62(m, b+5984, b+64, l1, b+48, b+32, b+16, b)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
b:
	gQ = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gQ
	*(*int64)(unsafe.Add(a, uint32(l0))) = gQ
	m.G0 = b + 8032
	return
a:
	return
I:
	nj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = nj
	nk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = nk
	Fn2673(m, b+5984, b+2896, 87664, 1353536)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = cm
	nl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = nl
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+3904))
	if cm != 1 {
		goto ag
	}
	if base.F64_eq(a7, float64(3)) != 0 {
		goto J
	}
	if base.F64_eq(a7, float64(5)) != 0 {
		goto K
	}
	if base.F64_ne(a7, float64(4)) != 0 {
		goto d
	}
ah:
	cC = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = cC
	mN = *(*int32)(unsafe.Add(a, _consts[11]))
	j = mN + l1
	cD = *(*float64)(unsafe.Add(a, uint32(j)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[52]))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = 37
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[53]))))
	mO = 2
	*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[53]))) = uint8(mO)
	ub = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = ub
	uc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = uc
	ud = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ud
	ue = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ue
	Fn73(m, b+5984, l1, b+1408, b+1392)
	a = m.M
	mP = m.ExcPending
	if mP != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = cC
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[53]))))
	va = *(*float64)(unsafe.Add(a, uint32(j)+uint32(_consts[52])))
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = va
	gO = 255
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = base.I64_extend_i32_u(cl) & gO
	gP = base.I64_extend_i32_u(ck) & gO
	if 1 < uint32((cl+-1)&255) {
		goto ai
	}
	hi = *(*float64)(unsafe.Add(a, uint32(b)+3856))
	hj = float64(0)
	if base.F64_gt(hi, hj)|base.F64_lt(hi, hj) == 1 {
		goto e
	}
f:
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = cC
	if gP&127 != 67 {
		goto L
	}
	H = base.I32_trunc_sat_f64_u(cD)
	mS = *(*int32)(unsafe.Add(a, _consts[54]))
	if mS != H {
		goto aj
	}
	mT = 0
	*(*int32)(unsafe.Add(a, _consts[55])) = mT
aj:
	mU = *(*int32)(unsafe.Add(a, _consts[56]))
	if mU != H {
		goto ak
	}
	mV = 0
	*(*int32)(unsafe.Add(a, _consts[57])) = mV
ak:
	mW = *(*int32)(unsafe.Add(a, _consts[58]))
	if mW != H {
		goto al
	}
	mX = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = mX
al:
	mY = *(*int32)(unsafe.Add(a, _consts[60]))
	if mY != H {
		goto am
	}
	mZ = 0
	*(*int32)(unsafe.Add(a, _consts[61])) = mZ
am:
	m0 = *(*int32)(unsafe.Add(a, _consts[62]))
	if m0 != H {
		goto an
	}
	m1 = 0
	*(*int32)(unsafe.Add(a, _consts[63])) = m1
an:
	m2 = *(*int32)(unsafe.Add(a, _consts[64]))
	if m2 != H {
		goto ao
	}
	m3 = 0
	*(*int32)(unsafe.Add(a, _consts[65])) = m3
ao:
	m4 = *(*int32)(unsafe.Add(a, _consts[66]))
	if m4 != H {
		goto ap
	}
	m5 = 0
	*(*int32)(unsafe.Add(a, _consts[67])) = m5
ap:
	m6 = *(*int32)(unsafe.Add(a, _consts[68]))
	if m6 != H {
		goto L
	}
	m7 = 0
	*(*int32)(unsafe.Add(a, _consts[69])) = m7
L:
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = gP
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = cD
	*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[53]))) = uint8(ck)
	*(*float64)(unsafe.Add(a, uint32(j)+uint32(_consts[52]))) = cD
	if uint32(ck&255) < 3 {
		goto b
	}
g:
	m8 = 0
	eH = *(*int32)(unsafe.Add(a, _consts[40]))
	if eH == m8 {
		goto M
	}
	if uint32(l1) < uint32(eH) {
		goto aq
	}
	m9 = *(*int32)(unsafe.Add(a, _consts[41]))
	eI = int32(uint32(l1) >> 5)
	eJ = m9 + eI&134217472 + eI&224
	uh = *(*int64)(unsafe.Add(a, uint32(eJ)))
	ui = *(*int64)(unsafe.Add(a, uint32(eJ)+16))
	if uh&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(ui^-1) == 0 {
		goto M
	}
aq:
	na = *(*int32)(unsafe.Add(a, _consts[42]))
	nb = 1
	*(*uint8)(unsafe.Add(a, uint32(na+int32(uint32(l1)>>9)))) = uint8(nb)
M:
	goto b
ar:
	Fn2562(m, 42, 67664)
	a = m.M
	mM = m.ExcPending
	if mM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = T
	mL = 7
	*(*uint8)(unsafe.Add(a, uint32(f)+3648)) = uint8(mL)
	*(*int64)(unsafe.Add(a, uint32(f)+3640)) = 0
	goto g
h:
	sV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = sV
	sW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = sW
	Fn2673(m, b+3856, b+544, 71480, 1358288)
	a = m.M
	kJ = m.ExcPending
	if kJ != 0 {
		goto a
	}
	sX = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = sX
	sY = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(l2))) = sY
	sZ = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = sZ
	s0 = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = s0
	Fn2673(m, b+5984, b+528, 71464, 1358360)
	a = m.M
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
	gi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = gi
	s1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = s1
	if gi != 1 {
		goto N
	}
	u3 = *(*float64)(unsafe.Add(a, uint32(b)+3856))
	if base.F64_ne(u3, float64(9)) != 0 {
		goto N
	}
	s2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = s2
	s3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = s3
	Fn2673(m, b+5984, b+512, 97048, 1358432)
	a = m.M
	kL = m.ExcPending
	if kL != 0 {
		goto a
	}
	s4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = s4
	s5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = s5
	bB = b + 3824
as:
	gl = *(*int64)(unsafe.Add(a, uint32(bB)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = gl
	cs = *(*int64)(unsafe.Add(a, uint32(bB)+8))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = gl
	if base.I32_wrap_i64(cs) == 7 {
		goto at
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = 4607182418800017408
au:
	ta = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ta
	tb = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = tb
	Fn2673(m, b+5984, b+464, 71744, 1358648)
	a = m.M
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	gm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = gn
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = gn
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = gm
	Fn2673(m, b+5984, b+448, 99456, 1358720)
	a = m.M
	kP = m.ExcPending
	if kP != 0 {
		goto a
	}
	gp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = gq
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = gq
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = gp
	dR = 0
	kQ = Fn2654(m, b+432, dR, dR)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = base.F64_convert_i32_s(kQ)
av:
	ct = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = ct
	tc = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = tc
	if 1 < uint64(ct+-1) {
		goto aw
	}
	he = *(*float64)(unsafe.Add(a, uint32(b)+3856))
	hf = float64(0)
	if base.F64_gt(he, hf)|base.F64_lt(he, hf) == 1 {
		goto O
	}
i:
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = T
	mK = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[70]))) = uint8(mK)
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[71]))) = 4607182418800017408
	goto c
K:
	sR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = sR
	sS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = sS
	sT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = sT
	sU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = sU
	Fn73(m, b+5984, l1, b+1360, b+1344)
	a = m.M
	kI = m.ExcPending
	if kI != 0 {
		goto a
	}
	goto b
ax:
	st = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = st
	su = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = su
	Fn2673(m, b+3872, b+2848, 87816, 1359080)
	a = m.M
	kw = m.ExcPending
	if kw != 0 {
		goto a
	}
	f9 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = f9
	ga = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = ga
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = ga
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = f9
	sv = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = sv
	sw = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = sw
	av = b + 2832
	Z = b + 2816
	kx = m.G0
	x = kx - 32
	m.G0 = x
	gb = *(*int64)(unsafe.Add(a, uint32(av)+8))
	if gb != 1 {
		goto ay
	}
	sx = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	uV = *(*float64)(unsafe.Add(a, uint32(av)))
	uW = *(*float64)(unsafe.Add(a, uint32(Z)))
	aw = base.B2i32(sx == 1) & base.F64_eq(uV, uW)
j:
	m.G0 = x + 32
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = base.F64_convert_i32_s(aw)
	if aw == 0 {
		goto b
	}
	sC = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = sC
	sD = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = sD
	Fn2673(m, b+5984, b+2800, 87816, 1359152)
	a = m.M
	kz = m.ExcPending
	if kz != 0 {
		goto a
	}
	gc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = gd
	ge = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = ge
	gf = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = gf
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = ge
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = gf
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = gd
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = gc
	ax = b + 2784
	aa = b + 2768
	kA = m.G0
	y = kA - 32
	m.G0 = y
	gg = *(*int64)(unsafe.Add(a, uint32(ax)+8))
	if gg != 1 {
		goto az
	}
	sE = *(*int64)(unsafe.Add(a, uint32(aa)+8))
	uZ = *(*float64)(unsafe.Add(a, uint32(ax)))
	u0 = *(*float64)(unsafe.Add(a, uint32(aa)))
	aU = base.B2i32(sE == 1) & base.F64_eq(uZ, u0)
k:
	m.G0 = y + 32
	if aU != 0 {
		goto aA
	}
	kC = 0
	kD = *(*int32)(unsafe.Add(a, _consts[49]))
	kE = Fn2542(m, kC, 6)
	a = m.M
	kF = *(*int32)(unsafe.Add(a, _consts[11]))
	dP = kE + kF
	*(*int32)(unsafe.Add(a, uint32(dP)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(dP))) = kD + 579
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = l
	gh = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = gh
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = l
	sJ = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = sJ
	sK = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = sK
	sL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = sL
	sM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = sM
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = gh
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = l
	Fn62(m, b+3824, b+2720, l1, b+2704, b+2688, b+2672, b+2656)
	a = m.M
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
	goto b
aB:
	ad = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = 37
	dh = *(*int32)(unsafe.Add(a, _consts[11]))
	d = dh + l1
	cx = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[52])))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[53]))))
	Fn58(m, b+3776, l1)
	a = m.M
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = ad
	jc = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[53]))) = uint8(jc)
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[52]))) = 0
	pL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = pL
	pM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = pM
	pN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = pN
	pO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = pO
	Fn73(m, b+5984, l1, b+2608, b+2592)
	a = m.M
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = ad
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[53]))))
	uA = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[52])))
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = uA
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = base.I64_extend_i32_u(bA) & 255
	if 1 < uint32((bA+-1)&255) {
		goto aC
	}
	gX = *(*float64)(unsafe.Add(a, uint32(b)+3856))
	gY = float64(0)
	if base.F64_gt(gX, gY)|base.F64_lt(gX, gY) == 1 {
		goto P
	}
l:
	p1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = p1
	p2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = p2
	Fn2673(m, b+3872, b+2480, 87856, 1359296)
	a = m.M
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	p3 = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = p3
	p4 = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = p4
	p5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = p5
	p6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = p6
	Fn2673(m, b+5984, b+2464, 87736, 1359368)
	a = m.M
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = cq
	p7 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = p7
	p8 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = p8
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = cq
	Fn849(m, l3, l1, b+2448, b+2432)
	a = m.M
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	p9 = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = p9
	qa = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = qa
	Fn2673(m, b+5984, b+2416, 87856, 1359440)
	a = m.M
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	ft = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = fu
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = fu
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = ft
	qb = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = qb
	qc = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = qc
	Fn849(m, b+5984, l1, b+2400, b+2384)
	a = m.M
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	qd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = qd
	qe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = qe
	qf = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = qf
	qg = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = qg
	Fn2673(m, b+5984, b+2368, 30584, 1359512)
	a = m.M
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	fv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = fw
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = fw
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = fv
	qh = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = qh
	qi = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = qi
	Fn2673(m, b+5984, b+2352, 98408, 1359584)
	a = m.M
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	fx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = fy
	qj = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = qj
	qk = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = qk
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = fy
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = fx
	Fn56(m, b+3520, l1, b+2336, b+2320)
	a = m.M
	jq = m.ExcPending
	if jq != 0 {
		goto a
	}
	ql = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = ql
	qm = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = qm
	jr = Fn2654(m, b+2304, 98320, 4)
	a = m.M
	if jr == 0 {
		goto aD
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l3))) = 0
	aT = l3
Q:
	rf = *(*int64)(unsafe.Add(a, uint32(aT)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = rf
	rg = *(*int64)(unsafe.Add(a, uint32(aT)))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = rg
	fQ = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if fQ != 9 {
		goto aE
	}
	rh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = rh
	ri = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = ri
	Fn1082(m, b+5984, b+1888)
	a = m.M
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	rj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = rj
	rk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = rk
aF:
	rp = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	if rp == 1 {
		dv = b + 3872
		goto aG
	}
	rq = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = rq
	rr = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = rr
	Fn1125(m, b+5984, b+1872)
	a = m.M
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
	dv = b + 5984
aG:
	ag = *(*float64)(unsafe.Add(a, uint32(dv)))
	if base.F64_lt(base.F64_abs(ag), float64(9.223372036854776e+18)) == 0 {
		goto aH
	}
	dx = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ag))
aI:
	if dx&4 == 0 {
		goto m
	}
	fR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(fR+-1) {
		goto aJ
	}
	g6 = *(*float64)(unsafe.Add(a, uint32(l3)))
	g7 = float64(0)
	if base.F64_gt(g6, g7)|base.F64_lt(g6, g7) == 1 {
		goto R
	}
m:
	fX = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = fX
	fY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = fY
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = fY
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = fX
	rA = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = rA
	rB = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = rB
	as = b + 1776
	Y = b + 1760
	jZ = m.G0
	v = jZ - 32
	m.G0 = v
	fZ = *(*int64)(unsafe.Add(a, uint32(as)+8))
	if fZ != 1 {
		goto aK
	}
	rC = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	uM = *(*float64)(unsafe.Add(a, uint32(as)))
	uN = *(*float64)(unsafe.Add(a, uint32(Y)))
	at = base.B2i32(rC == 1) & base.F64_eq(uM, uN)
n:
	m.G0 = v + 32
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = 2
	if at != 0 {
		goto aL
	}
	g8 = float64(1)
aM:
	*(*float64)(unsafe.Add(a, uint32(b)+3840)) = g8
	dE = b + 3840
	if at != 0 {
		au = dE
		goto o
	}
	rH = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = rH
	rI = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = rI
	Fn2673(m, b+5984, b+1744, 68616, 1360160)
	a = m.M
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = f0
	rJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = rJ
	if base.I32_wrap_i64(f0) != 6 {
		goto aN
	}
	rK = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = rK
	rL = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = rL
	Fn1552(m, b+2928, b+1648)
	a = m.M
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	if 1 < uint64(f1+-1) {
		goto aO
	}
	g9 = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	ha = float64(0)
	if base.F64_gt(g9, ha)|base.F64_lt(g9, ha) == 1 {
		goto S
	}
T:
	f7 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3648)))
	uT = *(*float64)(unsafe.Add(a, uint32(d)+3640))
	*(*float64)(unsafe.Add(a, uint32(b)+3744)) = uT
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = f7
	r5 = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = r5
	r6 = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = r6
	r7 = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = r7
	r8 = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = r8
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = f7
	r9 = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = r9
	Fn1428(m, b+5984, b+1536, b+1520, b+1504)
	a = m.M
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	sa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = sa
	sb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = sb
U:
	uU = *(*float64)(unsafe.Add(a, uint32(b)+3776))
	*(*float64)(unsafe.Add(a, uint32(d)+3640)) = uU
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*uint8)(unsafe.Add(a, uint32(d)+3648)) = uint8(f8)
	if uint32(base.I32_wrap_i64(f8)) < 3 {
		goto p
	}
	j8 = 0
	dF = *(*int32)(unsafe.Add(a, _consts[40]))
	if dF == j8 {
		goto p
	}
	if uint32(l1) < uint32(dF) {
		goto aP
	}
	j9 = *(*int32)(unsafe.Add(a, _consts[41]))
	dG = int32(uint32(l1) >> 5)
	dH = j9 + dG&134217472 + dG&224
	sc = *(*int64)(unsafe.Add(a, uint32(dH)))
	sd = *(*int64)(unsafe.Add(a, uint32(dH)+16))
	if sc&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(sd^-1) == 0 {
		goto p
	}
aP:
	ka = *(*int32)(unsafe.Add(a, _consts[42]))
	kb = 1
	*(*uint8)(unsafe.Add(a, uint32(ka+int32(uint32(l1)>>9)))) = uint8(kb)
p:
	se = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = se
	sf = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = sf
	au = dE
o:
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = ad
	sg = *(*int64)(unsafe.Add(a, uint32(au)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = sg
	sh = *(*int64)(unsafe.Add(a, uint32(au)))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = sh
	if fQ != 9 {
		goto aQ
	}
	si = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = si
	sj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = sj
	Fn1082(m, b+5984, b+1472)
	a = m.M
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
	sk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = sk
	sl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = sl
aR:
	sq = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	if sq == 1 {
		dI = b + 3856
		goto aS
	}
	sr = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = sr
	ss = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ss
	Fn1125(m, b+5984, b+1456)
	a = m.M
	ke = m.ExcPending
	if ke != 0 {
		goto a
	}
	dI = b + 5984
aS:
	ah = *(*float64)(unsafe.Add(a, uint32(dI)))
	if base.F64_lt(base.F64_abs(ah), float64(9.223372036854776e+18)) == 0 {
		goto aT
	}
	dK = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ah))
aU:
	if dK&32 == 0 {
		goto aV
	}
	kf = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[53]))) = uint8(kf)
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[52]))) = 4607182418800017408
	goto b
J:
	T = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = T
	e = *(*int32)(unsafe.Add(a, _consts[11]))
	f = e + l1
	eR = 0
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[52]))) = eR
	eS = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = eS
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = eS
	cJ = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[53]))) = uint8(cJ)
	*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[70]))) = uint8(cJ)
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[71]))) = eR
	if 33030144 <= uint32(b+5984) {
		goto V
	}
	hA = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(hA-(b+5984)) < 131073 {
		goto V
	}
	Fn946(m, b+5984)
	a = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
V:
	hC = 7
	*(*uint8)(unsafe.Add(a, uint32(f)+3648)) = uint8(hC)
	*(*int64)(unsafe.Add(a, uint32(f)+3640)) = 0
	hD = 0
	cK = *(*int32)(unsafe.Add(a, _consts[40]))
	if cK == hD {
		goto W
	}
	if uint32(l1) < uint32(cK) {
		goto aW
	}
	hE = *(*int32)(unsafe.Add(a, _consts[41]))
	cL = int32(uint32(l1) >> 5)
	cM = hE + cL&134217472 + cL&224
	nE = *(*int64)(unsafe.Add(a, uint32(cM)))
	nF = *(*int64)(unsafe.Add(a, uint32(cM)+16))
	if nE&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(nF^-1) == 0 {
		goto W
	}
aW:
	hF = *(*int32)(unsafe.Add(a, _consts[42]))
	hG = 1
	*(*uint8)(unsafe.Add(a, uint32(hF+int32(uint32(l1)>>9)))) = uint8(hG)
W:
	nG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = nG
	nH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = nH
	nI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = nI
	nJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = nJ
	Fn73(m, b+5984, l1, b+1328, b+1312)
	a = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = T
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[53]))))
	cu = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[52])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = base.I64_extend_i32_u(a9) & 255
	if 1 < uint32((a9+-1)&255) {
		goto aX
	}
	gR = float64(0)
	if base.F64_gt(cu, gR)|base.F64_lt(cu, gR) != 1 {
		goto q
	}
	goto c
d:
	cn = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = cn
	nm = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = nm
	nn = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = nn
	eN = 4626885667169763328
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = cn
	ai = b + 2880
	U = b + 2864
	hv = m.G0
	n = hv - 32
	m.G0 = n
	eO = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	if eO != cn {
		goto aY
	}
	no = *(*int64)(unsafe.Add(a, uint32(U)+8))
	uk = *(*float64)(unsafe.Add(a, uint32(ai)))
	ul = *(*float64)(unsafe.Add(a, uint32(U)))
	aJ = base.B2i32(no == 1) & base.F64_eq(uk, ul)
r:
	m.G0 = n + 32
	if aJ != 0 {
		goto ax
	}
	co = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = co
	nt = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = nt
	nu = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = nu
	eP = 4629137466983448576
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = eP
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = eP
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = co
	aj = b + 2640
	V = b + 2624
	hx = m.G0
	o = hx - 32
	m.G0 = o
	eQ = *(*int64)(unsafe.Add(a, uint32(aj)+8))
	if eQ != co {
		goto aZ
	}
	nv = *(*int64)(unsafe.Add(a, uint32(V)+8))
	uo = *(*float64)(unsafe.Add(a, uint32(aj)))
	up = *(*float64)(unsafe.Add(a, uint32(V)))
	aK = base.B2i32(nv == 1) & base.F64_eq(uo, up)
s:
	m.G0 = o + 32
	if aK != 0 {
		goto aB
	}
	nA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = nA
	nB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = nB
	nC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = nC
	nD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = nD
	Fn73(m, b+5984, l1, b+1440, b+1424)
	a = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	goto b
ag:
	a8 = base.I32_trunc_sat_f64_u(a7)
	aI = base.I32_wrap_i64(cm)
	hu = base.B2i32(aI != 1)
	if aI != 1 {
		goto a0
	}
	if a8 == 3 {
		goto J
	}
a0:
	if aI != 1 {
		goto a1
	}
	if a8 == 5 {
		goto K
	}
a1:
	if aI != 1 {
		goto d
	}
	if a8 == 4 {
		goto ah
	}
	goto d
aY:
	cF = *(*int32)(unsafe.Add(a, uint32(U)+8))
	cG = base.I32_wrap_i64(eO)
	if cG&-129 != 67 {
		goto a2
	}
	if cF&-129 == 67 {
		np = *(*int64)(unsafe.Add(a, uint32(ai)+8))
		*(*int64)(unsafe.Add(a, uint32(n)+24)) = np
		nq = *(*int64)(unsafe.Add(a, uint32(ai)))
		*(*int64)(unsafe.Add(a, uint32(n)+16)) = nq
		nr = *(*int64)(unsafe.Add(a, uint32(U)))
		*(*int64)(unsafe.Add(a, uint32(n))) = nr
		ns = *(*int64)(unsafe.Add(a, uint32(U)+8))
		*(*int64)(unsafe.Add(a, uint32(n)+8)) = ns
		hw = Fn2655(m, n+16, n)
		a = m.M
		aJ = hw
		goto r
	}
a2:
	if cG != cF {
		aJ = 0
		goto r
	}
	um = *(*float64)(unsafe.Add(a, uint32(ai)))
	un = *(*float64)(unsafe.Add(a, uint32(U)))
	aJ = base.B2i32(base.I32_trunc_sat_f64_u(um) == base.I32_trunc_sat_f64_u(un))
	goto r
aZ:
	cH = *(*int32)(unsafe.Add(a, uint32(V)+8))
	cI = base.I32_wrap_i64(eQ)
	if cI&-129 != 67 {
		goto a3
	}
	if cH&-129 == 67 {
		nw = *(*int64)(unsafe.Add(a, uint32(aj)+8))
		*(*int64)(unsafe.Add(a, uint32(o)+24)) = nw
		nx = *(*int64)(unsafe.Add(a, uint32(aj)))
		*(*int64)(unsafe.Add(a, uint32(o)+16)) = nx
		ny = *(*int64)(unsafe.Add(a, uint32(V)))
		*(*int64)(unsafe.Add(a, uint32(o))) = ny
		nz = *(*int64)(unsafe.Add(a, uint32(V)+8))
		*(*int64)(unsafe.Add(a, uint32(o)+8)) = nz
		hy = Fn2655(m, o+16, o)
		a = m.M
		aK = hy
		goto s
	}
a3:
	if cI != cH {
		aK = 0
		goto s
	}
	uq = *(*float64)(unsafe.Add(a, uint32(aj)))
	ur = *(*float64)(unsafe.Add(a, uint32(V)))
	aK = base.B2i32(base.I32_trunc_sat_f64_u(uq) == base.I32_trunc_sat_f64_u(ur))
	goto s
q:
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = T
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[72]))))
	cv = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[73])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = base.I64_extend_i32_u(ba) & 255
	if 1 < uint32((ba+-1)&255) {
		goto a4
	}
	gS = float64(0)
	if base.F64_gt(cv, gS)|base.F64_lt(cv, gS) != 1 {
		goto t
	}
	goto c
aX:
	if a9&255 == 0 {
		goto q
	}
	nK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = nK
	nL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = nL
	hI = Fn2548(m, b+1296)
	a = m.M
	if hI != 0 {
		goto c
	}
	goto q
t:
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = T
	gT = *(*float64)(unsafe.Add(a, uint32(f)+3640))
	*(*float64)(unsafe.Add(a, uint32(l2))) = gT
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = 37
	h = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3648)))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = base.I64_extend_i32_u(h)
	bb = base.I32_trunc_sat_f64_u(gT)
	if h != 7 {
		goto a5
	}
	if bb == 0 {
		goto h
	}
a5:
	i = e + bb
	cw = base.F64_convert_i32_u(bb)
	hK = base.B2i32(h != 72)
	hL = base.B2i32(h&127 != 67)
	g = float64(0)
a6:
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = g
	if h != 72 {
		goto a7
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = 1
	hM = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*float64)(unsafe.Add(a, uint32(b)+3840)) = base.F64_convert_i32_u(hM)
a8:
	nQ = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	if nQ != 1 {
		goto X
	}
	nR = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	if nR != 1 {
		goto X
	}
	us = *(*float64)(unsafe.Add(a, uint32(b)+3856))
	ut = *(*float64)(unsafe.Add(a, uint32(b)+3840))
	if base.F64_lt(us, ut) != 0 {
		goto Y
	}
	goto h
a4:
	if ba&255 == 0 {
		goto t
	}
	nM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = nM
	nN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = nN
	hJ = Fn2548(m, b+1280)
	a = m.M
	if hJ != 0 {
		goto c
	}
	goto t
a7:
	nO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = nO
	nP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = nP
	Fn1736(m, b+3840, b+1264)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	goto a8
Y:
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3824)) = g
	if h != 72 {
		goto a9
	}
	if base.F64_gt(g, float64(-1)) == 0 {
		goto Z
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto Z
	}
	J = base.I32_trunc_sat_f64_u(g)
ba:
	if 2147483646 < uint32(J) {
		goto aa
	}
	if base.F64_ne(g, base.F64_convert_i32_u(J)) != 0 {
		goto aa
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(hQ) <= uint32(J) {
		goto u
	}
	hR = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(hR) <= uint32(J) {
		goto u
	}
	hS = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Q = *(*int64)(unsafe.Add(a, uint32(e+hS+J<<3)))
	if Q == 0 {
		goto u
	}
	if 18444492273895866367 < uint64(Q) {
		goto bb
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = Q
v:
	eU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = eU
	oc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = oc
	if base.I32_wrap_i64(eU) != 0 {
		goto bc
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3408)) = cw
	eV = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = eV
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = eV
	od = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = od
	Fn1554(m, b+3792, b+1120, J)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
bc:
	oe = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = oe
	of = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = of
w:
	og = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = og
	oh = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = oh
	eW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = eW
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = eW
	*(*float64)(unsafe.Add(a, uint32(b)+3824)) = g
	ab = base.F64_add(g, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+3808)) = ab
	if h != 72 {
		goto bd
	}
	if base.F64_gt(ab, float64(-1)) == 0 {
		goto ab
	}
	if base.F64_lt(ab, float64(4.294967296e+09)) == 0 {
		goto ab
	}
	K = base.I32_trunc_sat_f64_u(ab)
be:
	if 2147483646 < uint32(K) {
		goto ac
	}
	if base.F64_ne(ab, base.F64_convert_i32_u(K)) != 0 {
		goto ac
	}
	hX = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(hX) <= uint32(K) {
		goto x
	}
	hY = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(hY) <= uint32(K) {
		goto x
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	R = *(*int64)(unsafe.Add(a, uint32(e+hZ+K<<3)))
	if R == 0 {
		goto x
	}
	if 18444492273895866367 < uint64(R) {
		goto bf
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = R
y:
	eY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = eY
	oA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = oA
	if base.I32_wrap_i64(eY) != 0 {
		goto bg
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3392)) = cw
	eZ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = eZ
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = eZ
	oB = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = oB
	Fn1554(m, b+3760, b+1008, K)
	a = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
bg:
	oC = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = oC
	oD = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = oD
z:
	oE = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = oE
	oF = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = oF
	e0 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = e0
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = e0
	*(*float64)(unsafe.Add(a, uint32(b)+3824)) = g
	ac = base.F64_add(g, float64(2))
	*(*float64)(unsafe.Add(a, uint32(b)+3808)) = ac
	if h != 72 {
		goto bh
	}
	if base.F64_gt(ac, float64(-1)) == 0 {
		goto ad
	}
	if base.F64_lt(ac, float64(4.294967296e+09)) == 0 {
		goto ad
	}
	L = base.I32_trunc_sat_f64_u(ac)
bi:
	if 2147483646 < uint32(L) {
		goto ae
	}
	if base.F64_ne(ac, base.F64_convert_i32_u(L)) != 0 {
		goto ae
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(h4) <= uint32(L) {
		goto A
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(h5) <= uint32(L) {
		goto A
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	S = *(*int64)(unsafe.Add(a, uint32(e+h6+L<<3)))
	if S == 0 {
		goto A
	}
	if 18444492273895866367 < uint64(S) {
		goto bj
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = S
B:
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = e2
	oY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = oY
	if base.I32_wrap_i64(e2) != 0 {
		goto bk
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = cw
	e3 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = e3
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = e3
	oZ = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = oZ
	Fn1554(m, b+5984, b+896, L)
	a = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	o0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = o0
	o1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = o1
bk:
	o2 = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = o2
	o3 = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = o3
C:
	o4 = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = o4
	o5 = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = o5
	o6 = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = o6
	o7 = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = o7
	Fn586(m, b+5984, b+880, b+864)
	a = m.M
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	o8 = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = o8
	o9 = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = o9
	Fn2673(m, b+3824, b+848, 94696, 1358072)
	a = m.M
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	pa = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = pa
	pb = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = pb
	Fn2673(m, b+5984, b+832, 97048, 1358144)
	a = m.M
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = cp
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = e4
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = e4
	if base.I32_wrap_i64(cp) == 7 {
		goto bl
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = 4607182418800017408
bm:
	pc = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = pc
	pd = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = pd
	Fn2673(m, b+5984, b+816, 102912, 1358216)
	a = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = e6
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = e6
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = e5
	ig = 0
	ih = m.G0
	p = ih - 32
	m.G0 = p
	ii = *(*int32)(unsafe.Add(a, _consts[11]))
	ak = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[74])))
	bc = Fn2633(m, ak, ak)
	a = m.M
	cR = ak << 3
	if cR == ig {
		goto bn
	}
	bd = *(*int32)(unsafe.Add(a, _consts[11]))
	ij = *(*int32)(unsafe.Add(a, uint32(bd+bc)+4))
	base.MemoryCopy(m, bd+ij, bd+108824, cR)
bn:
	if ak < 1 {
		goto bo
	}
	ik = 0
	il = *(*int32)(unsafe.Add(a, _consts[11]))
	be = 108824
	bf = ik
	bg = il
bp:
	e7 = *(*int64)(unsafe.Add(a, uint32(bg+be)))
	if e7&-8796093022208 != -1618481116086272 {
		cS = bg
		goto bq
	}
	im = Fn2642(m, base.I32_wrap_i64(e7))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(p)+16)) = base.F64_convert_i32_u(im)
	e8 = 72
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = e8
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = e8
	pe = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(p))) = pe
	Fn2639(m, bc, bf, p)
	a = m.M
	in = *(*int32)(unsafe.Add(a, _consts[11]))
	cS = in
bq:
	cT = bf + 1
	if ak != cT {
		be = be + 8
		bf = cT
		bg = cS
		goto bp
	}
bo:
	m.G0 = p + 32
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = 72
	gV = base.F64_convert_i32_u(bc)
	*(*float64)(unsafe.Add(a, uint32(b)+3744)) = gV
	io = 0
	ip = m.G0
	q = ip - 32
	m.G0 = q
	iq = *(*int32)(unsafe.Add(a, _consts[11]))
	al = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[75])))
	bh = Fn2633(m, al, al)
	a = m.M
	cU = al << 3
	if cU == io {
		goto br
	}
	bi = *(*int32)(unsafe.Add(a, _consts[11]))
	ir = *(*int32)(unsafe.Add(a, uint32(bi+bh)+4))
	base.MemoryCopy(m, bi+ir, bi+108856, cU)
br:
	if al < 1 {
		goto bs
	}
	is = 0
	it = *(*int32)(unsafe.Add(a, _consts[11]))
	bj = 108856
	bk = is
	bl = it
bt:
	e9 = *(*int64)(unsafe.Add(a, uint32(bl+bj)))
	if e9&-8796093022208 != -1618481116086272 {
		cV = bl
		goto bu
	}
	iu = Fn2642(m, base.I32_wrap_i64(e9))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(q)+16)) = base.F64_convert_i32_u(iu)
	fa = 72
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = fa
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = fa
	pf = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(q))) = pf
	Fn2639(m, bh, bk, q)
	a = m.M
	iv = *(*int32)(unsafe.Add(a, _consts[11]))
	cV = iv
bu:
	cW = bk + 1
	if al != cW {
		bj = bj + 8
		bk = cW
		bl = cV
		goto bt
	}
bs:
	m.G0 = q + 32
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = 72
	gW = base.F64_convert_i32_u(bh)
	*(*float64)(unsafe.Add(a, uint32(b)+3728)) = gW
	cX = b + 3712
	iw = 2
	cY = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(cY<<1)+uint32(_consts[13]))))
	bm = cY * 12
	aL = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[14])))
	ix = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[15])))
	if uint32(ix) <= uint32(aL) {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[14]))) = aL + cZ
	iy = *(*int32)(unsafe.Add(a, _consts[16]))
	iz = 7
	*(*uint8)(unsafe.Add(a, uint32(iy+int32(uint32(aL)>>4)))) = uint8(iz)
	aM = aL
bw:
	*(*int64)(unsafe.Add(a, uint32(cX)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(cX))) = base.F64_convert_i32_u(aM)
	iB = 0
	iC = *(*int32)(unsafe.Add(a, _consts[11]))
	aN = iC + aM
	*(*uint16)(unsafe.Add(a, uint32(aN)+2)) = uint16(iw)
	*(*uint16)(unsafe.Add(a, uint32(aN))) = uint16(iB)
	*(*int64)(unsafe.Add(a, uint32(aN)+4)) = 65536
	c0 = aM + 16
	c1 = 2147483647
	if uint32(c0) < uint32(c1) {
		goto bx
	}
	c2 = c1
by:
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = c2
	uv = *(*float64)(unsafe.Add(a, uint32(b)+3712))
	am = e + base.I32_trunc_sat_f64_u(uv)
	iD = 18504
	*(*uint16)(unsafe.Add(a, uint32(am)+16)) = uint16(iD)
	*(*float64)(unsafe.Add(a, uint32(am)+32)) = gW
	*(*float64)(unsafe.Add(a, uint32(am)+24)) = gV
	iE = 2
	*(*uint16)(unsafe.Add(a, uint32(am))) = uint16(iE)
	c3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[76])))
	if c3 != 0 {
		goto bz
	}
	iF = 0
	iG = m.G0
	r = iG - 32
	m.G0 = r
	iH = *(*int32)(unsafe.Add(a, _consts[11]))
	an = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[77])))
	bn = Fn2633(m, an, an)
	a = m.M
	c4 = an << 3
	if c4 == iF {
		goto bA
	}
	bo = *(*int32)(unsafe.Add(a, _consts[11]))
	iI = *(*int32)(unsafe.Add(a, uint32(bo+bn)+4))
	base.MemoryCopy(m, bo+iI, bo+108904, c4)
bA:
	if an < 1 {
		goto bB
	}
	iJ = 0
	iK = *(*int32)(unsafe.Add(a, _consts[11]))
	bp = 108904
	bq = iJ
	br = iK
bC:
	fb = *(*int64)(unsafe.Add(a, uint32(br+bp)))
	if fb&-8796093022208 != -1618481116086272 {
		c5 = br
		goto bD
	}
	iL = Fn2642(m, base.I32_wrap_i64(fb))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(r)+16)) = base.F64_convert_i32_u(iL)
	fc = 72
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = fc
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = fc
	pg = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(r))) = pg
	Fn2639(m, bn, bq, r)
	a = m.M
	iM = *(*int32)(unsafe.Add(a, _consts[11]))
	c5 = iM
bD:
	c6 = bq + 1
	if an != c6 {
		bp = bp + 8
		bq = c6
		br = c5
		goto bC
	}
bB:
	m.G0 = r + 32
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = base.F64_convert_i32_u(bn)
	fd = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = fd
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = fd
	ph = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ph
	pi = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = pi
	pj = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = pj
	Fn1500(m, b+5984, b+800, 1070576, b+784)
	a = m.M
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
bE:
	pk = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = pk
	pl = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = pl
	bs = *(*int32)(unsafe.Add(a, uint32(b)+3784))
	if bs < 6 {
		goto D
	}
	uw = *(*float64)(unsafe.Add(a, uint32(b)+3776))
	if base.B2i32(bs == 7)&base.B2i32(base.I32_trunc_sat_f64_u(uw) == 0) != 0 {
		goto D
	}
	if bs|128 == 195 {
		goto D
	}
	fe = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = fe
	pm = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = pm
	pn = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = pn
	ff = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = ff
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ff
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = fe
	Fn1254(m, b+3680, b+768, b+752)
	a = m.M
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
bF:
	fg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = fg
	fh = 4682222438128287744
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = fh
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = fh
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = fg
	pq = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = pq
	pr = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = pr
	Fn1295(m, b+3664, b+736, b+720)
	a = m.M
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+3672))
	if bt < 6 {
		goto E
	}
	ux = *(*float64)(unsafe.Add(a, uint32(b)+3664))
	if base.B2i32(bt == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ux) == 0) != 0 {
		goto E
	}
	if bt|128 == 195 {
		goto E
	}
	fi = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = fi
	ps = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ps
	pt = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = pt
	fj = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = fi
	Fn1254(m, b+3648, b+704, b+688)
	a = m.M
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
bG:
	fk = 4662351514235305984
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = fk
	fl = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = fl
	pw = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = pw
	px = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = px
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fk
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = fl
	Fn1295(m, b+5984, b+672, b+656)
	a = m.M
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	uy = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	py = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	c7 = b + 3632
	iS = 3
	c8 = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	c9 = int32(*(*uint16)(unsafe.Add(a, uint32(c8<<1)+uint32(_consts[13]))))
	bu = c8 * 12
	aO = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[14])))
	iT = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[15])))
	if uint32(iT) <= uint32(aO) {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[14]))) = aO + c9
	iU = *(*int32)(unsafe.Add(a, _consts[16]))
	iV = 7
	*(*uint8)(unsafe.Add(a, uint32(iU+int32(uint32(aO)>>4)))) = uint8(iV)
	aP = aO
bI:
	*(*int64)(unsafe.Add(a, uint32(c7)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(c7))) = base.F64_convert_i32_u(aP)
	iX = 0
	iY = *(*int32)(unsafe.Add(a, _consts[11]))
	aQ = iY + aP
	*(*uint16)(unsafe.Add(a, uint32(aQ)+2)) = uint16(iS)
	*(*uint16)(unsafe.Add(a, uint32(aQ))) = uint16(iX)
	*(*int64)(unsafe.Add(a, uint32(aQ)+4)) = 65536
	da = aP + 16
	db = 2147483647
	if uint32(da) < uint32(db) {
		goto bJ
	}
	dc = db
bK:
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = dc
	uz = *(*float64)(unsafe.Add(a, uint32(b)+3632))
	N = e + base.I32_trunc_sat_f64_u(uz)
	iZ = 49921
	*(*uint16)(unsafe.Add(a, uint32(N)+16)) = uint16(iZ)
	*(*uint8)(unsafe.Add(a, uint32(N)+18)) = uint8(py)
	*(*int64)(unsafe.Add(a, uint32(N)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(N)+32)) = 4682221338616659968
	*(*float64)(unsafe.Add(a, uint32(N)+40)) = uy
	i0 = 3
	*(*uint16)(unsafe.Add(a, uint32(N))) = uint16(i0)
	dd = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[78])))
	if dd != 0 {
		goto bL
	}
	i1 = 0
	i2 = m.G0
	s = i2 - 32
	m.G0 = s
	i3 = *(*int32)(unsafe.Add(a, _consts[11]))
	ao = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[79])))
	bv = Fn2633(m, ao, ao)
	a = m.M
	de = ao << 3
	if de == i1 {
		goto bM
	}
	bw = *(*int32)(unsafe.Add(a, _consts[11]))
	i4 = *(*int32)(unsafe.Add(a, uint32(bw+bv)+4))
	base.MemoryCopy(m, bw+i4, bw+108992, de)
bM:
	if ao < 1 {
		goto bN
	}
	i5 = 0
	i6 = *(*int32)(unsafe.Add(a, _consts[11]))
	bx = 108992
	by = i5
	bz = i6
bO:
	fm = *(*int64)(unsafe.Add(a, uint32(bz+bx)))
	if fm&-8796093022208 != -1618481116086272 {
		df = bz
		goto bP
	}
	i7 = Fn2642(m, base.I32_wrap_i64(fm))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(s)+16)) = base.F64_convert_i32_u(i7)
	fn = 72
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = fn
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = fn
	pz = *(*int64)(unsafe.Add(a, uint32(s)+16))
	*(*int64)(unsafe.Add(a, uint32(s))) = pz
	Fn2639(m, bv, by, s)
	a = m.M
	i8 = *(*int32)(unsafe.Add(a, _consts[11]))
	df = i8
bP:
	dg = by + 1
	if ao != dg {
		bx = bx + 8
		by = dg
		bz = df
		goto bO
	}
bN:
	m.G0 = s + 32
	*(*float64)(unsafe.Add(a, uint32(b)+3280)) = base.F64_convert_i32_u(bv)
	fo = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = fo
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = fo
	pA = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = pA
	pB = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = pB
	pC = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = pC
	Fn1500(m, b+5984, b+640, 1070648, b+624)
	a = m.M
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
bQ:
	pD = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = pD
	pE = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = pE
	pF = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = pF
	pG = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = pG
	pH = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = pH
	pI = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = pI
	pJ = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = pJ
	pK = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = pK
	Fn1735(m, b+5984, b+608, b+592, b+576, b+560)
	a = m.M
	ja = m.ExcPending
	if ja != 0 {
		goto a
	}
bR:
	g = base.F64_add(g, float64(3))
	goto a6
X:
	nS = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = nS
	nT = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = nT
	nU = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = nU
	nV = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = nV
	hO = Fn2667(m, b+1248, b+1232)
	a = m.M
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	if hO != -1 {
		goto h
	}
	goto Y
u:
	eT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = eT
	goto v
a9:
	if h&127 != 67 {
		goto bS
	}
	n0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = n0
	n1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = n1
	n2 = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = n2
	n3 = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = n3
	Fn1070(m, b+5984, b+1184, b+1168)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	n4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = n4
	n5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = n5
	goto w
Z:
	if base.F64_gt(g, float64(0)) != 0 {
		goto bT
	}
	cN = 0
bU:
	J = cN
	goto ba
bT:
	cN = -1
	goto bU
aa:
	nW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = nW
	nX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = nX
	nY = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = nY
	nZ = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = nZ
	Fn1729(m, b+3808, b+1152, b+1136)
	a = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	goto w
bb:
	if Q&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(Q)), float64(2.251799813685248e+15))
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = int64(uint64(Q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = base.F64_convert_i32_u(base.I32_wrap_i64(Q))
	goto v
bS:
	n6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = n6
	n7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = n7
	n8 = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = n8
	n9 = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = n9
	Fn1729(m, b+5984, b+1216, b+1200)
	a = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	oa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = oa
	ob = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = ob
	goto w
x:
	eX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = eX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = eX
	goto y
bd:
	if h&127 != 67 {
		goto bV
	}
	oo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = oo
	op = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = op
	oq = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = oq
	or = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = or
	Fn1070(m, b+5984, b+1072, b+1056)
	a = m.M
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	os = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = os
	ot = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = ot
	goto z
ab:
	if base.F64_gt(ab, float64(0)) != 0 {
		goto bW
	}
	cO = 0
bX:
	K = cO
	goto be
bW:
	cO = -1
	goto bX
ac:
	oi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = oi
	oj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = oj
	ok = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ok
	ol = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ol
	Fn1729(m, b+5984, b+1040, b+1024)
	a = m.M
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	om = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = om
	on = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = on
	goto z
bf:
	if R&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(R)), float64(2.251799813685248e+15))
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = int64(uint64(R)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = base.F64_convert_i32_u(base.I32_wrap_i64(R))
	goto y
bV:
	ou = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ou
	ov = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ov
	ow = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ow
	ox = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ox
	Fn1729(m, b+5984, b+1104, b+1088)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	oy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = oy
	oz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = oz
	goto z
A:
	e1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = e1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = e1
	goto B
bh:
	if h&127 != 67 {
		goto bY
	}
	oM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = oM
	oN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = oN
	oO = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = oO
	oP = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = oP
	Fn1070(m, b+5984, b+960, b+944)
	a = m.M
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	oQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = oQ
	oR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = oR
	goto C
ad:
	if base.F64_gt(ac, float64(0)) != 0 {
		goto bZ
	}
	cP = 0
b0:
	L = cP
	goto bi
bZ:
	cP = -1
	goto b0
ae:
	oG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = oG
	oH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = oH
	oI = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = oI
	oJ = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = oJ
	Fn1729(m, b+5984, b+928, b+912)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	oK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = oK
	oL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = oL
	goto C
bj:
	if S&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(S)), float64(2.251799813685248e+15))
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = int64(uint64(S)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = base.F64_convert_i32_u(base.I32_wrap_i64(S))
	goto B
bY:
	oS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = oS
	oT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = oT
	oU = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = oU
	oV = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = oV
	Fn1729(m, b+5984, b+992, b+976)
	a = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	oW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = oW
	oX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = oX
	goto C
bl:
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = 2
	uu = *(*float64)(unsafe.Add(a, uint32(b)+3920))
	cQ = base.I32_trunc_sat_f64_u(uu)
	if cQ != 0 {
		goto b1
	}
	gU = float64(0)
b2:
	*(*float64)(unsafe.Add(a, uint32(b)+3824)) = gU
	if cQ == 0 {
		goto bR
	}
	goto bm
b1:
	gU = float64(1)
	goto b2
bv:
	iA = Fn2564(m, cZ, 7)
	a = m.M
	aM = iA
	goto bw
bx:
	c2 = c0
	goto by
bz:
	*(*uint16)(unsafe.Add(a, uint32(am)+6)) = uint16(c3)
	goto bE
D:
	po = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = po
	pp = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = pp
	goto bF
E:
	pu = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = pu
	pv = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = pv
	goto bG
bH:
	iW = Fn2564(m, c9, 7)
	a = m.M
	aP = iW
	goto bI
bJ:
	dc = da
	goto bK
bL:
	*(*uint16)(unsafe.Add(a, uint32(N)+6)) = uint16(dd)
	goto bQ
b3:
	Fn2562(m, 42, 67664)
	a = m.M
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b4:
	Fn2562(m, 42, 67664)
	a = m.M
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b5:
	Fn2562(m, 42, 67664)
	a = m.M
	jW = m.ExcPending
	if jW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	jf = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if jf == 0 {
		goto b5
	}
	fp = 4674752905884991488
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = fp
	fq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = fq
	pR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = pR
	pS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = pS
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = fp
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = fq
	Fn1266(m, b+5984, b+2560, b+2544, -1554927784)
	a = m.M
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	fr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = fr
	pT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = pT
	if fr == 1 {
		di = b + 3632
		goto b6
	}
	pU = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = pU
	pV = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = pV
	Fn1125(m, b+3072, b+2528)
	a = m.M
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	di = b + 3072
b6:
	ae = *(*float64)(unsafe.Add(a, uint32(di)))
	if base.F64_lt(base.F64_abs(ae), float64(9.223372036854776e+18)) == 0 {
		goto b7
	}
	dk = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ae))
b8:
	fs = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = fs
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = base.F64_convert_i32_s(dk | 4)
	pW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = pW
	pX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = pX
	pY = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = pY
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = fs
	Fn1576(m, b+5984, b+2512, 32888, b+2496, 1359224, 1)
	a = m.M
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	pZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = pZ
	p0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = p0
	goto l
aC:
	if bA&255 == 0 {
		goto l
	}
	pP = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = pP
	pQ = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = pQ
	je = Fn2548(m, b+2576)
	a = m.M
	if je == 0 {
		goto l
	}
	goto P
b7:
	if 9218868437227405311 < base.I64_reinterpret_f64(ae)&9223372036854775807 {
		dj = 0
		goto b9
	}
	gZ = float64(4.294967296e+09)
	cy = base.F64_copysign(base.F64_sub(ae, base.F64_mul(base.F64_trunc(base.F64_mul(ae, float64(2.3283064365386963e-10))), gZ)), ae)
	if base.F64_lt(cy, float64(0)) != 0 {
		goto ca
	}
	g0 = cy
cb:
	dj = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g0))
b9:
	dk = dj
	goto b8
ca:
	g0 = base.F64_add(cy, gZ)
	goto cb
aD:
	qn = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = qn
	qo = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = qo
	Fn2673(m, b+3856, b+2288, 87816, 1359656)
	a = m.M
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	qp = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = qp
	qq = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = qq
	if eL == 0 {
		goto b4
	}
	fz = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = fz
	fA = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = fA
	qr = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = qr
	qs = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = qs
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = fz
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = fA
	Fn1576(m, b+5984, b+2272, 87816, b+2256, 1359728, 1)
	a = m.M
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
	qt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = qt
	qu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = qu
	qv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = qv
	qw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = qw
	Fn2673(m, b+5984, b+2240, 87720, 1359800)
	a = m.M
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
	fB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = fC
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3808)) = ad
	jv = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+3664)) = uint8(jv)
	*(*int64)(unsafe.Add(a, uint32(d)+3656)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = fC
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = fB
	jw = 0
	jx = *(*int32)(unsafe.Add(a, _consts[49]))
	dl = Fn2542(m, jw, 6)
	a = m.M
	jy = *(*int32)(unsafe.Add(a, _consts[11]))
	dm = dl + jy
	*(*int32)(unsafe.Add(a, uint32(dm)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(dm))) = jx + 586
	*(*float64)(unsafe.Add(a, uint32(b)+3504)) = base.F64_convert_i32_u(dl)
	fD = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = fD
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = I
	fE = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = fE
	fF = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = fF
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = fD
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = I
	qx = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = qx
	qy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = qy
	qz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = qz
	qA = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = qA
	qB = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = qB
	qC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = qC
	qD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = qD
	qE = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = qE
	qF = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = qF
	qG = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = qG
	qH = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = qH
	qI = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = qI
	qJ = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = qJ
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = fE
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = fF
	Fn497(m, b+5984, b+2224, l1, b+2208, b+2192, b+2176, b+2160, b+2144, b+2128, b+2112, b+2096, b+2080)
	a = m.M
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	qK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = qK
	qL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(l3))) = qL
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3792)) = ad
	fG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = fG
	fH = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = fH
	qM = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3664)))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = qM
	uB = *(*float64)(unsafe.Add(a, uint32(d)+3656))
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = uB
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = fG
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = fH
	qN = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = qN
	qO = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = qO
	ap = b + 2064
	W = b + 2048
	jA = m.G0
	t = jA - 32
	m.G0 = t
	fI = *(*int64)(unsafe.Add(a, uint32(ap)+8))
	if fI != 1 {
		goto cc
	}
	qP = *(*int64)(unsafe.Add(a, uint32(W)+8))
	uC = *(*float64)(unsafe.Add(a, uint32(ap)))
	uD = *(*float64)(unsafe.Add(a, uint32(W)))
	aS = base.B2i32(qP == 1) & base.F64_eq(uC, uD)
F:
	m.G0 = t + 32
	if aS == 0 {
		goto cd
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = 0
ce:
	qY = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = qY
	qZ = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = qZ
	q0 = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = q0
	q1 = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = q1
	aq = b + 2016
	X = b + 2000
	jF = m.G0
	u = jF - 32
	m.G0 = u
	fJ = *(*int64)(unsafe.Add(a, uint32(aq)+8))
	if fJ != 1 {
		goto cf
	}
	q2 = *(*int64)(unsafe.Add(a, uint32(X)+8))
	uH = *(*float64)(unsafe.Add(a, uint32(aq)))
	uI = *(*float64)(unsafe.Add(a, uint32(X)))
	ar = base.B2i32(q2 == 1) & base.F64_eq(uH, uI)
G:
	m.G0 = u + 32
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = 2
	if ar != 0 {
		goto cg
	}
	g1 = float64(1)
ch:
	*(*float64)(unsafe.Add(a, uint32(b)+3728)) = g1
	dr = b + 3728
	if ar != 0 {
		aT = dr
		goto Q
	}
	jH = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if jH == 0 {
		goto b3
	}
	fK = 4674752905884991488
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = fK
	fL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = fL
	q7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = q7
	q8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = q8
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = fK
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = fL
	Fn1266(m, b+5984, b+1984, b+1968, -1554927784)
	a = m.M
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	fM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = fM
	q9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = q9
	if fM == 1 {
		ds = b + 3632
		goto ci
	}
	ra = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = ra
	rb = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = rb
	Fn1125(m, b+3072, b+1952)
	a = m.M
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	ds = b + 3072
ci:
	af = *(*float64)(unsafe.Add(a, uint32(ds)))
	if base.F64_lt(base.F64_abs(af), float64(9.223372036854776e+18)) == 0 {
		goto cj
	}
	du = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(af))
ck:
	fN = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = fN
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = base.F64_convert_i32_s(du | 32)
	rc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = rc
	rd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = rd
	re = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = re
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = fN
	Fn1576(m, b+5984, b+1936, 32888, b+1920, 1359872, 1)
	a = m.M
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
	fO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = fP
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = fP
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = fO
	aT = dr
	goto Q
cd:
	jC = *(*int32)(unsafe.Add(a, uint32(b)+3560))
	if jC != 72 {
		goto cl
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = 1
	uG = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	jD = *(*int32)(unsafe.Add(a, uint32(dh+base.I32_trunc_sat_f64_u(uG))))
	*(*float64)(unsafe.Add(a, uint32(b)+3728)) = base.F64_convert_i32_u(jD)
cm:
	qW = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = qW
	qX = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = qX
	goto ce
cc:
	dn = *(*int32)(unsafe.Add(a, uint32(W)+8))
	do = base.I32_wrap_i64(fI)
	if do&-129 != 67 {
		goto cn
	}
	if dn&-129 == 67 {
		qQ = *(*int64)(unsafe.Add(a, uint32(ap)+8))
		*(*int64)(unsafe.Add(a, uint32(t)+24)) = qQ
		qR = *(*int64)(unsafe.Add(a, uint32(ap)))
		*(*int64)(unsafe.Add(a, uint32(t)+16)) = qR
		qS = *(*int64)(unsafe.Add(a, uint32(W)))
		*(*int64)(unsafe.Add(a, uint32(t))) = qS
		qT = *(*int64)(unsafe.Add(a, uint32(W)+8))
		*(*int64)(unsafe.Add(a, uint32(t)+8)) = qT
		jB = Fn2655(m, t+16, t)
		a = m.M
		aS = jB
		goto F
	}
cn:
	if do != dn {
		aS = 0
		goto F
	}
	uE = *(*float64)(unsafe.Add(a, uint32(ap)))
	uF = *(*float64)(unsafe.Add(a, uint32(W)))
	aS = base.B2i32(base.I32_trunc_sat_f64_u(uE) == base.I32_trunc_sat_f64_u(uF))
	goto F
cl:
	qU = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = qU
	qV = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = qV
	Fn1736(m, b+3728, b+2032)
	a = m.M
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	goto cm
cf:
	dp = *(*int32)(unsafe.Add(a, uint32(X)+8))
	dq = base.I32_wrap_i64(fJ)
	if dq&-129 != 67 {
		goto co
	}
	if dp&-129 == 67 {
		q3 = *(*int64)(unsafe.Add(a, uint32(aq)+8))
		*(*int64)(unsafe.Add(a, uint32(u)+24)) = q3
		q4 = *(*int64)(unsafe.Add(a, uint32(aq)))
		*(*int64)(unsafe.Add(a, uint32(u)+16)) = q4
		q5 = *(*int64)(unsafe.Add(a, uint32(X)))
		*(*int64)(unsafe.Add(a, uint32(u))) = q5
		q6 = *(*int64)(unsafe.Add(a, uint32(X)+8))
		*(*int64)(unsafe.Add(a, uint32(u)+8)) = q6
		jG = Fn2655(m, u+16, u)
		a = m.M
		ar = jG
		goto G
	}
co:
	if dq != dp {
		ar = 0
		goto G
	}
	uJ = *(*float64)(unsafe.Add(a, uint32(aq)))
	uK = *(*float64)(unsafe.Add(a, uint32(X)))
	ar = base.B2i32(base.I32_trunc_sat_f64_u(uJ) == base.I32_trunc_sat_f64_u(uK))
	goto G
cg:
	g1 = float64(0)
	goto ch
cj:
	if 9218868437227405311 < base.I64_reinterpret_f64(af)&9223372036854775807 {
		dt = 0
		goto cp
	}
	g2 = float64(4.294967296e+09)
	cz = base.F64_copysign(base.F64_sub(af, base.F64_mul(base.F64_trunc(base.F64_mul(af, float64(2.3283064365386963e-10))), g2)), af)
	if base.F64_lt(cz, float64(0)) != 0 {
		goto cq
	}
	g3 = cz
cr:
	dt = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g3))
cp:
	du = dt
	goto ck
cq:
	g3 = base.F64_add(cz, g2)
	goto cr
aE:
	rl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = rl
	rm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = rm
	Fn2673(m, b+5984, b+1904, 32888, 1359944)
	a = m.M
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	rn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = rn
	ro = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = ro
	goto aF
aH:
	if 9218868437227405311 < base.I64_reinterpret_f64(ag)&9223372036854775807 {
		dw = 0
		goto cs
	}
	g4 = float64(4.294967296e+09)
	cA = base.F64_copysign(base.F64_sub(ag, base.F64_mul(base.F64_trunc(base.F64_mul(ag, float64(2.3283064365386963e-10))), g4)), ag)
	if base.F64_lt(cA, float64(0)) != 0 {
		goto ct
	}
	g5 = cA
cu:
	dw = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g5))
cs:
	dx = dw
	goto aI
ct:
	g5 = base.F64_add(cA, g4)
	goto cu
R:
	ru = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = ru
	rv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = rv
	Fn2673(m, b+5984, b+1840, 87856, 1360016)
	a = m.M
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
	fS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = fT
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = fT
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = fS
	Fn2673(m, b+5984, b+1824, 108792, 1360088)
	a = m.M
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	fU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = fV
	rw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = rw
	rx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = rx
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = fV
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = fU
	Fn855(m, b+5984, l1, b+1808, b+1792)
	a = m.M
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	uL = *(*float64)(unsafe.Add(a, uint32(b)+3776))
	*(*float64)(unsafe.Add(a, uint32(d)+3640)) = uL
	fW = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*uint8)(unsafe.Add(a, uint32(d)+3648)) = uint8(fW)
	dy = b + 3776
	if uint32(base.I32_wrap_i64(fW)) < 3 {
		au = dy
		goto o
	}
	jS = 0
	dz = *(*int32)(unsafe.Add(a, _consts[40]))
	if dz == jS {
		goto af
	}
	if uint32(l1) < uint32(dz) {
		goto cv
	}
	jT = *(*int32)(unsafe.Add(a, _consts[41]))
	dA = int32(uint32(l1) >> 5)
	dB = jT + dA&134217472 + dA&224
	ry = *(*int64)(unsafe.Add(a, uint32(dB)))
	rz = *(*int64)(unsafe.Add(a, uint32(dB)+16))
	if ry&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(rz^-1) == 0 {
		goto af
	}
cv:
	jU = *(*int32)(unsafe.Add(a, _consts[42]))
	jV = 1
	*(*uint8)(unsafe.Add(a, uint32(jU+int32(uint32(l1)>>9)))) = uint8(jV)
af:
	au = dy
	goto o
aJ:
	if fR == 0 {
		goto m
	}
	rs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = rs
	rt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = rt
	jO = Fn2548(m, b+1856)
	a = m.M
	if jO == 0 {
		goto m
	}
	goto R
aK:
	dC = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	dD = base.I32_wrap_i64(fZ)
	if dD&-129 != 67 {
		goto cw
	}
	if dC&-129 == 67 {
		rD = *(*int64)(unsafe.Add(a, uint32(as)+8))
		*(*int64)(unsafe.Add(a, uint32(v)+24)) = rD
		rE = *(*int64)(unsafe.Add(a, uint32(as)))
		*(*int64)(unsafe.Add(a, uint32(v)+16)) = rE
		rF = *(*int64)(unsafe.Add(a, uint32(Y)))
		*(*int64)(unsafe.Add(a, uint32(v))) = rF
		rG = *(*int64)(unsafe.Add(a, uint32(Y)+8))
		*(*int64)(unsafe.Add(a, uint32(v)+8)) = rG
		j0 = Fn2655(m, v+16, v)
		a = m.M
		at = j0
		goto n
	}
cw:
	if dD != dC {
		at = 0
		goto n
	}
	uO = *(*float64)(unsafe.Add(a, uint32(as)))
	uP = *(*float64)(unsafe.Add(a, uint32(Y)))
	at = base.B2i32(base.I32_trunc_sat_f64_u(uO) == base.I32_trunc_sat_f64_u(uP))
	goto n
aL:
	g8 = float64(0)
	goto aM
aN:
	rX = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = rX
	rY = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = rY
	Fn2673(m, b+5984, b+1728, 7544, 1481336)
	a = m.M
	j5 = m.ExcPending
	if j5 != 0 {
		goto a
	}
	uR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*float64)(unsafe.Add(a, uint32(b)+3616)) = uR
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	uS = *(*float64)(unsafe.Add(a, uint32(d)+3640))
	*(*float64)(unsafe.Add(a, uint32(b)+3584)) = uS
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = f5
	f6 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3648)))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = f6
	rZ = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = rZ
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = f5
	r0 = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = r0
	r1 = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = r1
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = f6
	r2 = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = r2
	r3 = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = r3
	r4 = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = r4
	Fn1735(m, b+5984, b+1712, b+1696, b+1680, b+1664)
	a = m.M
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
	goto U
S:
	rO = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = rO
	rP = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = rP
	Fn2673(m, b+3744, b+1616, 7544, 1360232)
	a = m.M
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = f3
	f4 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3648)))
	uQ = *(*float64)(unsafe.Add(a, uint32(d)+3640))
	*(*float64)(unsafe.Add(a, uint32(b)+3696)) = uQ
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = f4
	rQ = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = rQ
	rR = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = rR
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = f2
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = f3
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = f4
	rS = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = rS
	rT = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = rT
	rU = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = rU
	Fn1735(m, b+5984, b+1600, b+1584, b+1568, b+1552)
	a = m.M
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	rV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = rV
	rW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = rW
	goto U
aO:
	if f1 == 0 {
		goto T
	}
	rM = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = rM
	rN = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = rN
	j2 = Fn2548(m, b+1632)
	a = m.M
	if j2 == 0 {
		goto T
	}
	goto S
aQ:
	sm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = sm
	sn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = sn
	Fn2673(m, b+5984, b+1488, 32888, 1360304)
	a = m.M
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	so = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = so
	sp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = sp
	goto aR
aT:
	if 9218868437227405311 < base.I64_reinterpret_f64(ah)&9223372036854775807 {
		dJ = 0
		goto cx
	}
	hb = float64(4.294967296e+09)
	cB = base.F64_copysign(base.F64_sub(ah, base.F64_mul(base.F64_trunc(base.F64_mul(ah, float64(2.3283064365386963e-10))), hb)), ah)
	if base.F64_lt(cB, float64(0)) != 0 {
		goto cy
	}
	hc = cB
cz:
	dJ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(hc))
cx:
	dK = dJ
	goto aU
cy:
	hc = base.F64_add(cB, hb)
	goto cz
aV:
	if aR&127 != 67 {
		goto cA
	}
	w = base.I32_trunc_sat_f64_u(cx)
	kg = *(*int32)(unsafe.Add(a, _consts[54]))
	if kg != w {
		goto cB
	}
	kh = 0
	*(*int32)(unsafe.Add(a, _consts[55])) = kh
cB:
	ki = *(*int32)(unsafe.Add(a, _consts[56]))
	if ki != w {
		goto cC
	}
	kj = 0
	*(*int32)(unsafe.Add(a, _consts[57])) = kj
cC:
	kk = *(*int32)(unsafe.Add(a, _consts[58]))
	if kk != w {
		goto cD
	}
	kl = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = kl
cD:
	km = *(*int32)(unsafe.Add(a, _consts[60]))
	if km != w {
		goto cE
	}
	kn = 0
	*(*int32)(unsafe.Add(a, _consts[61])) = kn
cE:
	ko = *(*int32)(unsafe.Add(a, _consts[62]))
	if ko != w {
		goto cF
	}
	kp = 0
	*(*int32)(unsafe.Add(a, _consts[63])) = kp
cF:
	kq = *(*int32)(unsafe.Add(a, _consts[64]))
	if kq != w {
		goto cG
	}
	kr = 0
	*(*int32)(unsafe.Add(a, _consts[65])) = kr
cG:
	ks = *(*int32)(unsafe.Add(a, _consts[66]))
	if ks != w {
		goto cH
	}
	kt = 0
	*(*int32)(unsafe.Add(a, _consts[67])) = kt
cH:
	ku = *(*int32)(unsafe.Add(a, _consts[68]))
	if ku != w {
		goto cI
	}
	kv = 0
	*(*int32)(unsafe.Add(a, _consts[69])) = kv
cI:
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[53]))) = uint8(aR)
	*(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[52]))) = cx
	goto g
cA:
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[53]))) = uint8(aR)
	*(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[52]))) = cx
	if uint32(aR&255) < 3 {
		goto b
	}
	goto g
ay:
	dL = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	dM = base.I32_wrap_i64(gb)
	if dM&-129 != 67 {
		goto cJ
	}
	if dL&-129 == 67 {
		sy = *(*int64)(unsafe.Add(a, uint32(av)+8))
		*(*int64)(unsafe.Add(a, uint32(x)+24)) = sy
		sz = *(*int64)(unsafe.Add(a, uint32(av)))
		*(*int64)(unsafe.Add(a, uint32(x)+16)) = sz
		sA = *(*int64)(unsafe.Add(a, uint32(Z)))
		*(*int64)(unsafe.Add(a, uint32(x))) = sA
		sB = *(*int64)(unsafe.Add(a, uint32(Z)+8))
		*(*int64)(unsafe.Add(a, uint32(x)+8)) = sB
		ky = Fn2655(m, x+16, x)
		a = m.M
		aw = ky
		goto j
	}
cJ:
	if dM != dL {
		aw = 0
		goto j
	}
	uX = *(*float64)(unsafe.Add(a, uint32(av)))
	uY = *(*float64)(unsafe.Add(a, uint32(Z)))
	aw = base.B2i32(base.I32_trunc_sat_f64_u(uX) == base.I32_trunc_sat_f64_u(uY))
	goto j
aA:
	sN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = sN
	sO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = sO
	sP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = sP
	sQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = sQ
	Fn73(m, b+3824, l1, b+2752, b+2736)
	a = m.M
	kH = m.ExcPending
	if kH != 0 {
		goto a
	}
	goto b
az:
	dN = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	dO = base.I32_wrap_i64(gg)
	if dO&-129 != 67 {
		goto cK
	}
	if dN&-129 == 67 {
		sF = *(*int64)(unsafe.Add(a, uint32(ax)+8))
		*(*int64)(unsafe.Add(a, uint32(y)+24)) = sF
		sG = *(*int64)(unsafe.Add(a, uint32(ax)))
		*(*int64)(unsafe.Add(a, uint32(y)+16)) = sG
		sH = *(*int64)(unsafe.Add(a, uint32(aa)))
		*(*int64)(unsafe.Add(a, uint32(y))) = sH
		sI = *(*int64)(unsafe.Add(a, uint32(aa)+8))
		*(*int64)(unsafe.Add(a, uint32(y)+8)) = sI
		kB = Fn2655(m, y+16, y)
		a = m.M
		aU = kB
		goto k
	}
cK:
	if dO != dN {
		aU = 0
		goto k
	}
	u1 = *(*float64)(unsafe.Add(a, uint32(ax)))
	u2 = *(*float64)(unsafe.Add(a, uint32(aa)))
	aU = base.B2i32(base.I32_trunc_sat_f64_u(u1) == base.I32_trunc_sat_f64_u(u2))
	goto k
N:
	s6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = s6
	s7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = s7
	Fn2673(m, b+5984, b+496, 94696, 1358504)
	a = m.M
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	gj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = gk
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = gk
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = gj
	Fn2673(m, b+5984, b+480, 97048, 1358576)
	a = m.M
	kN = m.ExcPending
	if kN != 0 {
		goto a
	}
	s8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = s8
	s9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = s9
	bB = b + 3808
	goto as
at:
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = 2
	u4 = *(*float64)(unsafe.Add(a, uint32(l2)))
	dQ = base.I32_trunc_sat_f64_u(u4)
	if dQ != 0 {
		goto cL
	}
	hd = float64(0)
cM:
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = hd
	if dQ == 0 {
		goto av
	}
	goto au
cL:
	hd = float64(1)
	goto cM
O:
	tf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = tf
	tg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = tg
	Fn2673(m, b+5984, b+400, 71744, 1358792)
	a = m.M
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	gr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = gr
	th = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = th
	if base.I32_wrap_i64(gr) == 0 {
		goto ar
	}
	gs = 4681492912163258368
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = gs
	gt = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = gt
	ti = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ti
	tj = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = tj
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gs
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gt
	Fn1576(m, b+5984, b+384, 99456, b+368, 1358864, 1)
	a = m.M
	kT = m.ExcPending
	if kT != 0 {
		goto a
	}
	tk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = tk
	tl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = tl
	tm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = tm
	tn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = tn
	to = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = to
	tp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = tp
	Fn2673(m, b+5984, b+352, 102912, 1358936)
	a = m.M
	kU = m.ExcPending
	if kU != 0 {
		goto a
	}
	tq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = tq
	tr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = tr
	kV = 0
	kW = m.G0
	z = kW - 32
	m.G0 = z
	kX = *(*int32)(unsafe.Add(a, _consts[11]))
	ay = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[80])))
	bC = Fn2633(m, ay, ay)
	a = m.M
	dS = ay << 3
	if dS == kV {
		goto cN
	}
	bD = *(*int32)(unsafe.Add(a, _consts[11]))
	kY = *(*int32)(unsafe.Add(a, uint32(bD+bC)+4))
	base.MemoryCopy(m, bD+kY, bD+109032, dS)
cN:
	if ay < 1 {
		goto cO
	}
	kZ = 0
	k0 = *(*int32)(unsafe.Add(a, _consts[11]))
	bE = 109032
	bF = kZ
	bG = k0
cP:
	gu = *(*int64)(unsafe.Add(a, uint32(bG+bE)))
	if gu&-8796093022208 != -1618481116086272 {
		dT = bG
		goto cQ
	}
	k1 = Fn2642(m, base.I32_wrap_i64(gu))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(z)+16)) = base.F64_convert_i32_u(k1)
	gv = 72
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = gv
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = gv
	ts = *(*int64)(unsafe.Add(a, uint32(z)+16))
	*(*int64)(unsafe.Add(a, uint32(z))) = ts
	Fn2639(m, bC, bF, z)
	a = m.M
	k2 = *(*int32)(unsafe.Add(a, _consts[11]))
	dT = k2
cQ:
	dU = bF + 1
	if ay != dU {
		bE = bE + 8
		bF = dU
		bG = dT
		goto cP
	}
cO:
	m.G0 = z + 32
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = 72
	hg = base.F64_convert_i32_u(bC)
	*(*float64)(unsafe.Add(a, uint32(b)+3728)) = hg
	k3 = 0
	k4 = m.G0
	A = k4 - 32
	m.G0 = A
	k5 = *(*int32)(unsafe.Add(a, _consts[11]))
	az = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[81])))
	bH = Fn2633(m, az, az)
	a = m.M
	dV = az << 3
	if dV == k3 {
		goto cR
	}
	bI = *(*int32)(unsafe.Add(a, _consts[11]))
	k6 = *(*int32)(unsafe.Add(a, uint32(bI+bH)+4))
	base.MemoryCopy(m, bI+k6, bI+109064, dV)
cR:
	if az < 1 {
		goto cS
	}
	k7 = 0
	k8 = *(*int32)(unsafe.Add(a, _consts[11]))
	bJ = 109064
	bK = k7
	bL = k8
cT:
	gw = *(*int64)(unsafe.Add(a, uint32(bL+bJ)))
	if gw&-8796093022208 != -1618481116086272 {
		dW = bL
		goto cU
	}
	k9 = Fn2642(m, base.I32_wrap_i64(gw))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(A)+16)) = base.F64_convert_i32_u(k9)
	gx = 72
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = gx
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = gx
	tt = *(*int64)(unsafe.Add(a, uint32(A)+16))
	*(*int64)(unsafe.Add(a, uint32(A))) = tt
	Fn2639(m, bH, bK, A)
	a = m.M
	la = *(*int32)(unsafe.Add(a, _consts[11]))
	dW = la
cU:
	dX = bK + 1
	if az != dX {
		bJ = bJ + 8
		bK = dX
		bL = dW
		goto cT
	}
cS:
	m.G0 = A + 32
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = 72
	hh = base.F64_convert_i32_u(bH)
	*(*float64)(unsafe.Add(a, uint32(b)+3712)) = hh
	dY = b + 3696
	lb = 2
	dZ = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	d0 = int32(*(*uint16)(unsafe.Add(a, uint32(dZ<<1)+uint32(_consts[13]))))
	bM = dZ * 12
	aV = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[14])))
	lc = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[15])))
	if uint32(lc) <= uint32(aV) {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[14]))) = aV + d0
	ld = *(*int32)(unsafe.Add(a, _consts[16]))
	le = 7
	*(*uint8)(unsafe.Add(a, uint32(ld+int32(uint32(aV)>>4)))) = uint8(le)
	aW = aV
cW:
	*(*int64)(unsafe.Add(a, uint32(dY)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(dY))) = base.F64_convert_i32_u(aW)
	lg = 0
	lh = *(*int32)(unsafe.Add(a, _consts[11]))
	aX = lh + aW
	*(*uint16)(unsafe.Add(a, uint32(aX)+2)) = uint16(lb)
	*(*uint16)(unsafe.Add(a, uint32(aX))) = uint16(lg)
	*(*int64)(unsafe.Add(a, uint32(aX)+4)) = 65536
	d1 = aW + 16
	d2 = 2147483647
	if uint32(d1) < uint32(d2) {
		goto cX
	}
	d3 = d2
cY:
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = d3
	u5 = *(*float64)(unsafe.Add(a, uint32(b)+3696))
	aA = e + base.I32_trunc_sat_f64_u(u5)
	li = 18504
	*(*uint16)(unsafe.Add(a, uint32(aA)+16)) = uint16(li)
	*(*float64)(unsafe.Add(a, uint32(aA)+32)) = hh
	*(*float64)(unsafe.Add(a, uint32(aA)+24)) = hg
	lj = 2
	*(*uint16)(unsafe.Add(a, uint32(aA))) = uint16(lj)
	d4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[82])))
	if d4 != 0 {
		goto cZ
	}
	lk = 0
	ll = m.G0
	B = ll - 32
	m.G0 = B
	lm = *(*int32)(unsafe.Add(a, _consts[11]))
	aB = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[83])))
	bN = Fn2633(m, aB, aB)
	a = m.M
	d5 = aB << 3
	if d5 == lk {
		goto c0
	}
	bO = *(*int32)(unsafe.Add(a, _consts[11]))
	ln = *(*int32)(unsafe.Add(a, uint32(bO+bN)+4))
	base.MemoryCopy(m, bO+ln, bO+109096, d5)
c0:
	if aB < 1 {
		goto c1
	}
	lo = 0
	lp = *(*int32)(unsafe.Add(a, _consts[11]))
	bP = 109096
	bQ = lo
	bR = lp
c2:
	gy = *(*int64)(unsafe.Add(a, uint32(bR+bP)))
	if gy&-8796093022208 != -1618481116086272 {
		d6 = bR
		goto c3
	}
	lq = Fn2642(m, base.I32_wrap_i64(gy))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(B)+16)) = base.F64_convert_i32_u(lq)
	gz = 72
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = gz
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = gz
	tu = *(*int64)(unsafe.Add(a, uint32(B)+16))
	*(*int64)(unsafe.Add(a, uint32(B))) = tu
	Fn2639(m, bN, bQ, B)
	a = m.M
	lr = *(*int32)(unsafe.Add(a, _consts[11]))
	d6 = lr
c3:
	d7 = bQ + 1
	if aB != d7 {
		bP = bP + 8
		bQ = d7
		bR = d6
		goto c2
	}
c1:
	m.G0 = B + 32
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = base.F64_convert_i32_u(bN)
	gA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = gA
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gA
	tv = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = tv
	tw = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = tw
	tx = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = tx
	Fn1500(m, b+5984, b+336, 1070720, b+320)
	a = m.M
	ls = m.ExcPending
	if ls != 0 {
		goto a
	}
c4:
	ty = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = ty
	tz = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = tz
	lt = 3
	d8 = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	d9 = int32(*(*uint16)(unsafe.Add(a, uint32(d8<<1)+uint32(_consts[13]))))
	bS = d8 * 12
	aY = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[14])))
	lu = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[15])))
	if uint32(lu) <= uint32(aY) {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[14]))) = aY + d9
	lv = *(*int32)(unsafe.Add(a, _consts[16]))
	lw = 7
	*(*uint8)(unsafe.Add(a, uint32(lv+int32(uint32(aY)>>4)))) = uint8(lw)
	aZ = aY
c6:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = base.F64_convert_i32_u(aZ)
	ly = 0
	lz = *(*int32)(unsafe.Add(a, _consts[11]))
	a0 = lz + aZ
	*(*uint16)(unsafe.Add(a, uint32(a0)+2)) = uint16(lt)
	*(*uint16)(unsafe.Add(a, uint32(a0))) = uint16(ly)
	*(*int64)(unsafe.Add(a, uint32(a0)+4)) = 65536
	ea = aZ + 16
	eb = 2147483647
	if uint32(ea) < uint32(eb) {
		goto c7
	}
	ec = eb
c8:
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = ec
	tA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = tA
	tB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = tB
	u6 = *(*float64)(unsafe.Add(a, uint32(b)+3664))
	O = e + base.I32_trunc_sat_f64_u(u6)
	lA = 1
	*(*uint8)(unsafe.Add(a, uint32(O)+16)) = uint8(lA)
	lB = 50115
	*(*uint16)(unsafe.Add(a, uint32(O)+17)) = uint16(lB)
	*(*int64)(unsafe.Add(a, uint32(O)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(O)+32)) = 4682221338616659968
	*(*int64)(unsafe.Add(a, uint32(O)+40)) = 4682234532756193280
	lC = 3
	*(*uint16)(unsafe.Add(a, uint32(O))) = uint16(lC)
	ed = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[84])))
	if ed != 0 {
		goto c9
	}
	lD = 0
	lE = m.G0
	C = lE - 32
	m.G0 = C
	lF = *(*int32)(unsafe.Add(a, _consts[11]))
	aC = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[85])))
	bT = Fn2633(m, aC, aC)
	a = m.M
	ee = aC << 3
	if ee == lD {
		goto da
	}
	bU = *(*int32)(unsafe.Add(a, _consts[11]))
	lG = *(*int32)(unsafe.Add(a, uint32(bU+bT)+4))
	base.MemoryCopy(m, bU+lG, bU+109168, ee)
da:
	if aC < 1 {
		goto db
	}
	lH = 0
	lI = *(*int32)(unsafe.Add(a, _consts[11]))
	bV = 109168
	bW = lH
	bX = lI
dc:
	gB = *(*int64)(unsafe.Add(a, uint32(bX+bV)))
	if gB&-8796093022208 != -1618481116086272 {
		ef = bX
		goto dd
	}
	lJ = Fn2642(m, base.I32_wrap_i64(gB))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(C)+16)) = base.F64_convert_i32_u(lJ)
	gC = 72
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = gC
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = gC
	tC = *(*int64)(unsafe.Add(a, uint32(C)+16))
	*(*int64)(unsafe.Add(a, uint32(C))) = tC
	Fn2639(m, bT, bW, C)
	a = m.M
	lK = *(*int32)(unsafe.Add(a, _consts[11]))
	ef = lK
dd:
	eg = bW + 1
	if aC != eg {
		bV = bV + 8
		bW = eg
		bX = ef
		goto dc
	}
db:
	m.G0 = C + 32
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = base.F64_convert_i32_u(bT)
	gD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = gD
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gD
	tD = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = tD
	tE = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = tE
	tF = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = tF
	Fn1500(m, b+5984, b+304, 1070792, b+288)
	a = m.M
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
de:
	tG = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = tG
	tH = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = tH
	tI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	tJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	tK = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = tK
	tL = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = tL
	tM = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = tM
	tN = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = tN
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = tJ
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = tI
	Fn1735(m, b+5984, b+272, b+256, b+240, b+224)
	a = m.M
	lM = m.ExcPending
	if lM != 0 {
		goto a
	}
	tO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = tO
	tP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = tP
	tQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = tQ
	tR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = tR
	Fn2673(m, b+5984, b+208, 102912, 1359008)
	a = m.M
	lN = m.ExcPending
	if lN != 0 {
		goto a
	}
	tS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = tS
	u7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*float64)(unsafe.Add(a, uint32(b)+3632)) = u7
	lO = 0
	lP = m.G0
	D = lP - 32
	m.G0 = D
	lQ = *(*int32)(unsafe.Add(a, _consts[11]))
	aD = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[86])))
	bY = Fn2633(m, aD, aD)
	a = m.M
	eh = aD << 3
	if eh == lO {
		goto df
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[11]))
	lR = *(*int32)(unsafe.Add(a, uint32(bZ+bY)+4))
	base.MemoryCopy(m, bZ+lR, bZ+109208, eh)
df:
	if aD < 1 {
		goto dg
	}
	lS = 0
	lT = *(*int32)(unsafe.Add(a, _consts[11]))
	b0 = 109208
	b1 = lS
	b2 = lT
dh:
	gE = *(*int64)(unsafe.Add(a, uint32(b2+b0)))
	if gE&-8796093022208 != -1618481116086272 {
		ei = b2
		goto di
	}
	lU = Fn2642(m, base.I32_wrap_i64(gE))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(D)+16)) = base.F64_convert_i32_u(lU)
	gF = 72
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = gF
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = gF
	tT = *(*int64)(unsafe.Add(a, uint32(D)+16))
	*(*int64)(unsafe.Add(a, uint32(D))) = tT
	Fn2639(m, bY, b1, D)
	a = m.M
	lV = *(*int32)(unsafe.Add(a, _consts[11]))
	ei = lV
di:
	ej = b1 + 1
	if aD != ej {
		b0 = b0 + 8
		b1 = ej
		b2 = ei
		goto dh
	}
dg:
	m.G0 = D + 32
	lW = 0
	lX = m.G0
	E = lX - 32
	m.G0 = E
	lY = *(*int32)(unsafe.Add(a, _consts[11]))
	aE = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[87])))
	b3 = Fn2633(m, aE, aE)
	a = m.M
	ek = aE << 3
	if ek == lW {
		goto dj
	}
	b4 = *(*int32)(unsafe.Add(a, _consts[11]))
	lZ = *(*int32)(unsafe.Add(a, uint32(b4+b3)+4))
	base.MemoryCopy(m, b4+lZ, b4+109240, ek)
dj:
	if aE < 1 {
		goto dk
	}
	l4 = 0
	l5 = *(*int32)(unsafe.Add(a, _consts[11]))
	b5 = 109240
	b6 = l4
	b7 = l5
dl:
	gG = *(*int64)(unsafe.Add(a, uint32(b7+b5)))
	if gG&-8796093022208 != -1618481116086272 {
		el = b7
		goto dm
	}
	l6 = Fn2642(m, base.I32_wrap_i64(gG))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(E)+16)) = base.F64_convert_i32_u(l6)
	gH = 72
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = gH
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = gH
	tU = *(*int64)(unsafe.Add(a, uint32(E)+16))
	*(*int64)(unsafe.Add(a, uint32(E))) = tU
	Fn2639(m, b3, b6, E)
	a = m.M
	l7 = *(*int32)(unsafe.Add(a, _consts[11]))
	el = l7
dm:
	em = b6 + 1
	if aE != em {
		b5 = b5 + 8
		b6 = em
		b7 = el
		goto dl
	}
dk:
	m.G0 = E + 32
	en = b + 3600
	l8 = 2
	eo = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	ep = int32(*(*uint16)(unsafe.Add(a, uint32(eo<<1)+uint32(_consts[13]))))
	b8 = eo * 12
	a1 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[14])))
	l9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[15])))
	if uint32(l9) <= uint32(a1) {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[14]))) = a1 + ep
	ma = *(*int32)(unsafe.Add(a, _consts[16]))
	mb = 7
	*(*uint8)(unsafe.Add(a, uint32(ma+int32(uint32(a1)>>4)))) = uint8(mb)
	a2 = a1
do:
	*(*int64)(unsafe.Add(a, uint32(en)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(en))) = base.F64_convert_i32_u(a2)
	md = 0
	me = *(*int32)(unsafe.Add(a, _consts[11]))
	a3 = me + a2
	*(*uint16)(unsafe.Add(a, uint32(a3)+2)) = uint16(l8)
	*(*uint16)(unsafe.Add(a, uint32(a3))) = uint16(md)
	*(*int64)(unsafe.Add(a, uint32(a3)+4)) = 65536
	eq = a2 + 16
	er = 2147483647
	if uint32(eq) < uint32(er) {
		goto dp
	}
	es = er
dq:
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = es
	u8 = *(*float64)(unsafe.Add(a, uint32(b)+3600))
	aF = e + base.I32_trunc_sat_f64_u(u8)
	mf = 18504
	*(*uint16)(unsafe.Add(a, uint32(aF)+16)) = uint16(mf)
	*(*float64)(unsafe.Add(a, uint32(aF)+32)) = base.F64_convert_i32_u(b3)
	*(*float64)(unsafe.Add(a, uint32(aF)+24)) = base.F64_convert_i32_u(bY)
	mg = 2
	*(*uint16)(unsafe.Add(a, uint32(aF))) = uint16(mg)
	et = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[88])))
	if et != 0 {
		goto dr
	}
	mh = 0
	mi = m.G0
	F = mi - 32
	m.G0 = F
	mj = *(*int32)(unsafe.Add(a, _consts[11]))
	aG = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[89])))
	b9 = Fn2633(m, aG, aG)
	a = m.M
	eu = aG << 3
	if eu == mh {
		goto ds
	}
	ca = *(*int32)(unsafe.Add(a, _consts[11]))
	mk = *(*int32)(unsafe.Add(a, uint32(ca+b9)+4))
	base.MemoryCopy(m, ca+mk, ca+109272, eu)
ds:
	if aG < 1 {
		goto dt
	}
	ml = 0
	mm = *(*int32)(unsafe.Add(a, _consts[11]))
	cb = 109272
	cc = ml
	cd = mm
du:
	gI = *(*int64)(unsafe.Add(a, uint32(cd+cb)))
	if gI&-8796093022208 != -1618481116086272 {
		ev = cd
		goto dv
	}
	mn = Fn2642(m, base.I32_wrap_i64(gI))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(F)+16)) = base.F64_convert_i32_u(mn)
	gJ = 72
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = gJ
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = gJ
	tV = *(*int64)(unsafe.Add(a, uint32(F)+16))
	*(*int64)(unsafe.Add(a, uint32(F))) = tV
	Fn2639(m, b9, cc, F)
	a = m.M
	mo = *(*int32)(unsafe.Add(a, _consts[11]))
	ev = mo
dv:
	ew = cc + 1
	if aG != ew {
		cb = cb + 8
		cc = ew
		cd = ev
		goto du
	}
dt:
	m.G0 = F + 32
	*(*float64)(unsafe.Add(a, uint32(b)+3216)) = base.F64_convert_i32_u(b9)
	gK = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = gK
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gK
	tW = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = tW
	tX = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = tX
	tY = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = tY
	Fn1500(m, b+5984, b+192, 1070864, b+176)
	a = m.M
	mp = m.ExcPending
	if mp != 0 {
		goto a
	}
dw:
	ex = b + 3568
	mq = 3
	ey = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	ez = int32(*(*uint16)(unsafe.Add(a, uint32(ey<<1)+uint32(_consts[13]))))
	ce = ey * 12
	a4 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[14])))
	mr = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[15])))
	if uint32(mr) <= uint32(a4) {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[14]))) = a4 + ez
	ms = *(*int32)(unsafe.Add(a, _consts[16]))
	mt = 7
	*(*uint8)(unsafe.Add(a, uint32(ms+int32(uint32(a4)>>4)))) = uint8(mt)
	a5 = a4
dy:
	*(*int64)(unsafe.Add(a, uint32(ex)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ex))) = base.F64_convert_i32_u(a5)
	mv = 0
	mw = *(*int32)(unsafe.Add(a, _consts[11]))
	a6 = mw + a5
	*(*uint16)(unsafe.Add(a, uint32(a6)+2)) = uint16(mq)
	*(*uint16)(unsafe.Add(a, uint32(a6))) = uint16(mv)
	*(*int64)(unsafe.Add(a, uint32(a6)+4)) = 65536
	eA = a5 + 16
	eB = 2147483647
	if uint32(eA) < uint32(eB) {
		goto dz
	}
	eC = eB
dA:
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = eC
	u9 = *(*float64)(unsafe.Add(a, uint32(b)+3568))
	P = e + base.I32_trunc_sat_f64_u(u9)
	mx = 1
	*(*uint8)(unsafe.Add(a, uint32(P)+16)) = uint8(mx)
	my = 50115
	*(*uint16)(unsafe.Add(a, uint32(P)+17)) = uint16(my)
	*(*int64)(unsafe.Add(a, uint32(P)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(P)+32)) = 4682221338616659968
	*(*int64)(unsafe.Add(a, uint32(P)+40)) = 4682182855709687808
	mz = 3
	*(*uint16)(unsafe.Add(a, uint32(P))) = uint16(mz)
	eD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[90])))
	if eD != 0 {
		goto dB
	}
	mA = 0
	mB = m.G0
	G = mB - 32
	m.G0 = G
	mC = *(*int32)(unsafe.Add(a, _consts[11]))
	aH = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[91])))
	cf = Fn2633(m, aH, aH)
	a = m.M
	eE = aH << 3
	if eE == mA {
		goto dC
	}
	cg = *(*int32)(unsafe.Add(a, _consts[11]))
	mD = *(*int32)(unsafe.Add(a, uint32(cg+cf)+4))
	base.MemoryCopy(m, cg+mD, cg+109304, eE)
dC:
	if aH < 1 {
		goto dD
	}
	mE = 0
	mF = *(*int32)(unsafe.Add(a, _consts[11]))
	ch = 109304
	ci = mE
	cj = mF
dE:
	gL = *(*int64)(unsafe.Add(a, uint32(cj+ch)))
	if gL&-8796093022208 != -1618481116086272 {
		eF = cj
		goto dF
	}
	mG = Fn2642(m, base.I32_wrap_i64(gL))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(G)+16)) = base.F64_convert_i32_u(mG)
	gM = 72
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = gM
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = gM
	tZ = *(*int64)(unsafe.Add(a, uint32(G)+16))
	*(*int64)(unsafe.Add(a, uint32(G))) = tZ
	Fn2639(m, cf, ci, G)
	a = m.M
	mH = *(*int32)(unsafe.Add(a, _consts[11]))
	eF = mH
dF:
	eG = ci + 1
	if aH != eG {
		ch = ch + 8
		ci = eG
		cj = eF
		goto dE
	}
dD:
	m.G0 = G + 32
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = base.F64_convert_i32_u(cf)
	gN = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = gN
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gN
	t0 = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = t0
	t1 = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = t1
	t2 = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = t2
	Fn1500(m, b+5984, b+160, 1070936, b+144)
	a = m.M
	mI = m.ExcPending
	if mI != 0 {
		goto a
	}
dG:
	t3 = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = t3
	t4 = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = t4
	t5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	t6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	t7 = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t7
	t8 = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t8
	t9 = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = t9
	ua = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ua
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = t6
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = t5
	Fn1735(m, b+5984, b+128, b+112, b+96, b+80)
	a = m.M
	mJ = m.ExcPending
	if mJ != 0 {
		goto a
	}
	goto i
aw:
	if ct == 0 {
		goto i
	}
	td = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = td
	te = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = te
	kR = Fn2548(m, b+416)
	a = m.M
	if kR == 0 {
		goto i
	}
	goto O
cV:
	lf = Fn2564(m, d0, 7)
	a = m.M
	aW = lf
	goto cW
cX:
	d3 = d1
	goto cY
cZ:
	*(*uint16)(unsafe.Add(a, uint32(aA)+6)) = uint16(d4)
	goto c4
c5:
	lx = Fn2564(m, d9, 7)
	a = m.M
	aZ = lx
	goto c6
c7:
	ec = ea
	goto c8
c9:
	*(*uint16)(unsafe.Add(a, uint32(O)+6)) = uint16(ed)
	goto de
dn:
	mc = Fn2564(m, ep, 7)
	a = m.M
	a2 = mc
	goto do
dp:
	es = eq
	goto dq
dr:
	*(*uint16)(unsafe.Add(a, uint32(aF)+6)) = uint16(et)
	goto dw
dx:
	mu = Fn2564(m, ez, 7)
	a = m.M
	a5 = mu
	goto dy
dz:
	eC = eA
	goto dA
dB:
	*(*uint16)(unsafe.Add(a, uint32(P)+6)) = uint16(eD)
	goto dG
e:
	mR = 2
	*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[72]))) = uint8(mR)
	*(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[73]))) = 4607182418800017408
	goto f
ai:
	if cl&255 == 0 {
		goto f
	}
	uf = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = uf
	ug = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = ug
	mQ = Fn2548(m, b+1376)
	a = m.M
	if mQ == 0 {
		goto f
	}
	goto e
	goto e
}
func Fn297(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	cv = *(*int32)(unsafe.Add(a, _consts[8]))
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
	Fn946(m, b+1280)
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
	bt = *(*int32)(unsafe.Add(a, _consts[11]))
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
	t = bu + 1456
	u = bu + 1448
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
	Fn1739(m, b+960, b+696, b+680)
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
	Fn1735(m, b+928, b+664, b+648, b+632, b+616)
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
	cM = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int32)(unsafe.Add(a, _consts[92])) = cM + -1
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
	Fn2673(m, b+896, b+536, 87720, 1466720)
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
	Fn2673(m, b+880, b+520, 87888, 1466792)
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
	Fn1125(m, bI, b+504)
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
	Fn1576(m, b+848, b+488, 4488, b+472, 1466864, 1)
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
	dk = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int32)(unsafe.Add(a, _consts[92])) = dk + -1
	goto d
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	dh = 0
	di = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int32)(unsafe.Add(a, _consts[92])) = di + -1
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
	Fn1554(m, b+1168, b+40, am)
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
	Fn2673(m, b+992, b+24, 99920, 1466576)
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
	Fn2673(m, b+976, b+8, 4392, 1466648)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	da = 0
	bL = *(*int32)(unsafe.Add(a, _consts[92]))
	bM = bL + 1
	*(*int32)(unsafe.Add(a, _consts[92])) = bM
	cn = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cn
	db = *(*int32)(unsafe.Add(a, _consts[93]))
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
	bN = *(*int32)(unsafe.Add(a, _consts[92]))
	ba = *(*int32)(unsafe.Add(a, _consts[93]))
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
	*(*int32)(unsafe.Add(a, _consts[93])) = at
	bO = at
X:
	dd = 0
	de = *(*int32)(unsafe.Add(a, _consts[94]))
	bP = Fn942(m, de, bO*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[94])) = bP
	if bP != 0 {
		goto ab
	}
	Fn1494(m)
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
	Fn2673(m, b+1232, b+232, 87664, 1466288)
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
	Fn1082(m, b+1136, b+200)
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
	Fn1125(m, bC, b+184)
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
	Fn2673(m, b+1088, b+168, 87840, 1466432)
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
	Fn2673(m, b+1216, b+152, 88888, 1466504)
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
	Fn2673(m, b+1120, b+216, 32888, 1466360)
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
	cK = Fn2548(m, b+600)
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
	Fn1736(m, b+1072, b+584)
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
	cR = Fn2667(m, b+568, b+552)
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
	Fn1070(m, b+1024, b+104, b+88)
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
	Fn1729(m, b+1184, b+72, b+56)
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
	Fn1729(m, b+1008, b+136, b+120)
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
	dg = *(*int32)(unsafe.Add(a, _consts[94]))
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
	df = *(*int32)(unsafe.Add(a, _consts[92]))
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
	Fn2673(m, b+832, b+424, 87688, 1466936)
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
	Fn2673(m, b+816, b+408, 4488, 1467008)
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
	Fn2673(m, b+800, b+392, 4488, 1467080)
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
	Fn2562(m, 42, 67664)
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
	do = Fn2655(m, b+456, b+440)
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
	Fn2673(m, b+768, b+312, 87688, 1467224)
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
	Fn2673(m, b+752, b+296, 4488, 1467296)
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
	Fn2562(m, 42, 67664)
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
	Fn2673(m, b+784, b+344, 4488, 1467152)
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
	Fn2673(m, b+832, b+328, 87688, 1466936)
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
	du = Fn2655(m, b+376, b+360)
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
	Fn1576(m, b+736, b+280, 4488, b+264, 1467368, 1)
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
	Fn2673(m, b+720, b+248, 87688, 1467440)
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
func Fn442(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var A, dD, b, ac, ad, bl, B, y, C, D, E, F, K, ae, af, ag int32
	var as, at, au, av, ah, aT, dE, dF, dG, dH, L, z, dI, aU, Q, R int32
	var dJ, dK, aw, ai, aj, dL, dM, aV, dN, dO, bm, dP, bn, bo, dQ, dR int32
	var dS, bp, bq, dT, dU, br, aW, aX, ak, bs, dV, dW, bt, dX, bu, dY int32
	var bv, bw, S, N, T, U, V, W, v, X, aY, al, dZ, aZ, d0, d1 int32
	var d2, d3, d4, d5, bx, by, bz, bA, bB, bC, bD, d6, d7, bE, a0, a1 int32
	var am, bF, d8, d9, bG, ea, bH, eb, bI, bJ, g, h, i, j, k, l int32
	var e, n, o, q, r, c, f, ax, bK, s, ec, bL, ed, ee, ef, eg int32
	var bM, eh, ei, bN, ej, bO, bP, ek, el, bQ, a2, t, em, en, eo, ep int32
	var eq, er, bR, Y, es, et, w, bS, a3, eu, ev, ew, bT, ex, ey, ez int32
	var eA, eB, bU, eC, bV, bW, eD, eE, eF, eG, eH, bX, eI, eJ, eK, bY int32
	var Z, eL, eM, x, bZ, a4, eN, eO, eP, b0, eQ, eR, eS, eT, b1, eU int32
	var eV, eW, eX, b2, eY, b3, b4, b5, ay, an, eZ, az, e0, e1, J, b6 int32
	var e2, e3, e4, e5, b7, e6, e7, b8, e8, b9, ca, e9, fa, a5, fb, fc int32
	var fd, fe, ff, G, cb, cc, fg, fh, fi, fj, cd, fk, fl, fm, ce, fn int32
	var fo, a6, fp, fq, ao, fr, a7, fs, cf, ft, cg, ch, fu, fv, fw, ci int32
	var fx, cj, ck, fy, fz, fA, fB, fC, fD, fE, fF, aA, aB, aC, aD, aE int32
	var aF, aG, aH, aI, aJ, ap, aq, aa, aK, aL, fG, fH, fI, fJ, fK, cl int32
	var fL, fM, cm, cn, a8, co, cp, fN, a9, fO, fP, fQ, fR, fS, fT, fU int32
	var fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4 int32
	var cq, H, aM, ba, ab, cr, f5, f6, f7, I, f8, cs, ct, f9, ga, cu float64
	var p, d, cv, gb, cw, gc, cx, bb, gd, ge, gf, cy, cz, gg, gh, gi float64
	var cA, aN, gj, gk, gl, gm, gn, gp, gq, gr, gs, cB, bc, gt, gu, gv float64
	var cC, gw, cD, cE, cF, gx, gy, cG, gz, cH, gA, bd, gB, gC, cI, gD float64
	var cJ, gE, gF, gG, gH, gI, cK, cL, gJ, gK, aO, aP, be, cM, gL, gM float64
	var gN float64
	var u, gO, gP, cN, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, cO, g0 int64
	var g1, ar, bf, cP, cQ, g2, g3, g4, g5, cR, g6, g7, g8, cS, cT, g9 int64
	var ha, hb, bg, hc, hd, cU, he, hf, hg, hh, hi, hj, hk, aQ, cV, hl int64
	var cW, hm, hn, cX, ho, bh, cY, hp, hq, cZ, O, c0, c1, hr, hs, ht int64
	var hu, hv, c2, c3, c4, hw, hx, c5, c6, hy, c7, hz, hA, hB, hC, c8 int64
	var hD, c9, hE, hF, hG, hH, hI, hJ, da, aR, hK, hL, hM, db, hN, dc int64
	var dd, hO, hP, hQ, hR, hS, hT, de, P, df, dg, hU, hV, hW, hX, hY int64
	var dh, hZ, h0, h1, h2, h3, h4, h5, h6, di, dj, h7, dk, h8, h9, ia int64
	var dl, dm, ib, ic, dn, do, id, ie, ig, ih, dp, ii, ij, ik, dq, il int64
	var dr, im, in, io, ds, dt, ip, iq, ir, bi, is, it, iu, iv, iw, ix int64
	var du, dv, iy, iz, iA, dw, dx, iB, iC, iD, dy, iE, iF, iG, dz, iH int64
	var iI, iJ, iK, iL, iM, iN, iO, dA, iP, iQ, iR, iS, iT, iU, bj, bk int64
	var iV, iW, dB, aS, iX, iY, iZ, i0, i1, i2, dC int64
	_, _, _, _, _, _, _, _, _ = dS, dU, dV, d7, d8, fb, fd, fp, fE
	A = 0
	cq = float64(0)
	dD = m.G0
	b = dD - 12176
	m.G0 = b
	ac = 33030144
	ad = b + 1672
	bl = -1
	B = A
	y = A
	C = A
	H = cq
	D = A
	E = A
	F = A
	K = A
	ae = A
	af = A
	ag = A
	as = A
	at = A
	au = A
	av = A
	aM = cq
	ah = A
	aT = A
U:
	switch bl + -1 {
	case 0:
		S = K
		N = ae
		T = af
		U = ag
		V = as
		W = at
		v = au
		X = av
		I = aM
		aY = aT
		goto o
	case 1:
		g = B
		h = C
		p = H
		i = D
		j = E
		k = F
		l = K
		e = ae
		n = af
		o = ag
		q = as
		r = at
		c = au
		f = av
		d = aM
		ax = ah
		bK = aT
		goto p
	default:
	}
	if uint32(ac) <= uint32(b+1696) {
		goto q
	}
	dE = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(dE-(b+1696)) < 131073 {
		goto q
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = av
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = aM
	dF = ah & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = uint8(dF)
	Fn946(m, b+1696)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
q:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = u
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1548)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = u
	L = *(*int32)(unsafe.Add(a, _consts[11]))
	z = L + l1
	dI = 2
	*(*uint8)(unsafe.Add(a, uint32(z)+176)) = uint8(dI)
	*(*int64)(unsafe.Add(a, uint32(z)+168)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = u
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(z)+128)))
	ba = *(*float64)(unsafe.Add(a, uint32(z)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+3744)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = base.I64_extend_i32_u(aU) & 255
	Q = z + 128
	R = z + 120
	ab = base.F64_convert_i32_u(l1)
	if 1 < uint32((aU+-1)&255) {
		goto V
	}
	cr = float64(0)
	if base.F64_gt(ba, cr)|base.F64_lt(ba, cr) == 1 {
		goto r
	}
f:
	f4 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f4 == 0 {
		goto W
	}
	i1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = i2
X:
	m.G0 = b + 12176
	return
Y:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	goto Y
b:
	goto Z
a:
	fM = int32(m.ExcTag)
	i0 = int64(m.ExcVals[0])
	m.ExcPending = 0
	if fM == 0 {
		goto aa
	}
	m.ExcPending = 1
ab:
	return
s:
	be = *(*float64)(unsafe.Add(a, uint32(b)+1640))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = be
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = bk
	if 1 < uint64(bk+-1) {
		goto ac
	}
	cM = float64(0)
	if base.F64_gt(be, cM)|base.F64_lt(be, cM) == 1 {
		goto t
	}
u:
	*(*int64)(unsafe.Add(a, uint32(aq))) = 0
	fK = 2
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(fK)
ad:
	cl = aL & 1
	if cl != 0 {
		goto f
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = uint8(aA)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = aC
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = aK
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = aP
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = uint8(cl)
	iY = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = iZ
	Fn2560(m, b+16)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	goto b
v:
	fr = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+304)) = uint8(fr)
	*(*int64)(unsafe.Add(a, uint32(c)+296)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = ao
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = d
	a7 = ax & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = uint8(a7)
	fs = 0
	cf = *(*int32)(unsafe.Add(a, _consts[40]))
	if cf == fs {
		goto w
	}
	if uint32(l1) < uint32(cf) {
		goto ae
	}
	ft = *(*int32)(unsafe.Add(a, _consts[41]))
	cg = int32(uint32(l1) >> 5)
	ch = ft + cg&134217472 + cg&224
	iP = *(*int64)(unsafe.Add(a, uint32(ch)))
	iQ = *(*int64)(unsafe.Add(a, uint32(ch)+16))
	if iP&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(iQ^-1) == 0 {
		goto w
	}
ae:
	fu = *(*int32)(unsafe.Add(a, _consts[42]))
	fv = 1
	*(*uint8)(unsafe.Add(a, uint32(fu+int32(uint32(l1)>>9)))) = uint8(fv)
w:
	*(*float64)(unsafe.Add(a, uint32(i))) = p
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(g)
	if uint32(g&255) < 3 {
		goto g
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = uint8(a7)
	fw = 0
	ci = *(*int32)(unsafe.Add(a, _consts[40]))
	if ci == fw {
		goto g
	}
	if uint32(l1) < uint32(ci) {
		goto af
	}
	fx = *(*int32)(unsafe.Add(a, _consts[41]))
	cj = int32(uint32(l1) >> 5)
	ck = fx + cj&134217472 + cj&224
	iR = *(*int64)(unsafe.Add(a, uint32(ck)))
	iS = *(*int64)(unsafe.Add(a, uint32(ck)+16))
	if iR&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(iS^-1) == 0 {
		goto g
	}
af:
	fy = *(*int32)(unsafe.Add(a, _consts[42]))
	fz = 1
	*(*uint8)(unsafe.Add(a, uint32(fy+int32(uint32(l1)>>9)))) = uint8(fz)
g:
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = d
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = 37
	fA = 2
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(fA)
	fB = *(*int32)(unsafe.Add(a, uint32(b)+1548))
	if fB != 1 {
		goto ag
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = uint8(a7)
	iT = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b))) = iU
	Fn2560(m, b)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	goto b
h:
	fp = 0
	fq = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int32)(unsafe.Add(a, _consts[92])) = fq + -1
	*(*int32)(unsafe.Add(a, uint32(b)+1548)) = 3
	ao = a6
	goto v
ah:
	*(*int64)(unsafe.Add(a, uint32(e))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = d
	cI = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = cI
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = base.I64_extend_i32_u(cc) & 255
	if uint32(ac) <= uint32(b+10032) {
		goto x
	}
	fg = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(fg-(b+10032)) < 131073 {
		goto x
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = uint8(s)
	Fn946(m, b+10032)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
x:
	dv = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dv
	if cc&255 != 72 {
		goto ai
	}
	fi = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(cI))))
	cd = 0
	cJ = base.F64_convert_i32_u(fi)
aj:
	if cd != 0 {
		goto y
	}
	if base.F64_ne(cJ, float64(0)) != 0 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 0
ak:
	iD = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = iD
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = dy
	if base.I32_wrap_i64(dy) != 7 {
		goto al
	}
	gE = *(*float64)(unsafe.Add(a, uint32(b)+1464))
	if base.I32_trunc_sat_f64_u(gE) == 0 {
		goto am
	}
al:
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = d
	iE = int64(*(*uint8)(unsafe.Add(a, uint32(c)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = iE
	gF = *(*float64)(unsafe.Add(a, uint32(c)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = gF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = G
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = n
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = d
	iF = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = iG
	Fn2673(m, b+1080, b+128, 72680, 1099736)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = dz
	iH = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = iH
	if dz != 1 {
		goto an
	}
	ce = b + 1584
ao:
	gG = *(*float64)(unsafe.Add(a, uint32(ce)))
	iK = *(*int64)(unsafe.Add(a, uint32(l)))
	if iK != 1 {
		goto ap
	}
	gH = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	cK = gH
aq:
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = 1
	cL = base.F64_sub(gG, cK)
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = G
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = r
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = d
	iN = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = iO
	Fn441(m, b+1032, l1, b+80, cL)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
am:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = 0
	dA = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = dA
	gJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*float64)(unsafe.Add(a, uint32(b)+1640)) = gJ
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = dA
	a6 = G
	goto h
z:
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = 4607182418800017408
	du = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = du
	gC = *(*float64)(unsafe.Add(a, uint32(b)+3792))
	*(*float64)(unsafe.Add(a, uint32(b)+1640)) = gC
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = du
	a6 = cb
	goto h
i:
	gB = *(*float64)(unsafe.Add(a, uint32(c)+296))
	if base.I32_trunc_sat_f64_u(gB) == 0 {
		goto ah
	}
	cb = G
	goto z
A:
	*(*int64)(unsafe.Add(a, uint32(e))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = d
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(c)+304)))
	if ff != 7 {
		cb = t
		goto z
	}
	G = t
	goto i
ar:
	fd = 0
	fe = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int32)(unsafe.Add(a, _consts[92])) = fe + -1
	iw = *(*int64)(unsafe.Add(a, _consts[115]))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = iw
	ix = *(*int64)(unsafe.Add(a, _consts[116]))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = ix
	aA = B
	aB = y
	aC = C
	aO = H
	aD = D
	aE = E
	aF = F
	aG = S
	aH = N
	aI = T
	aJ = U
	ap = V
	aq = W
	aa = v
	aK = X
	aP = I
	aL = al
	goto s
p:
	if bK != 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = d
	s = ax & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = uint8(s)
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = g5
	Fn439(m, b+1400, l1, b+832)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = d
	cv = *(*float64)(unsafe.Add(a, uint32(c)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = cv
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = base.I64_extend_i32_u(bL) & 255
	if uint32(ac) <= uint32(b+3792) {
		goto B
	}
	ed = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(ed-(b+3792)) < 131073 {
		goto B
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = uint8(s)
	Fn946(m, b+3792)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
B:
	cR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = cR
	if bL&255 != 72 {
		goto at
	}
	ef = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(cv))))
	bM = 0
	cw = base.F64_convert_i32_u(ef)
au:
	if bM != 0 {
		goto C
	}
	if base.F64_ne(cw, float64(0)) != 0 {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = 0
av:
	hb = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = hb
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = bg
	gc = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	*(*float64)(unsafe.Add(a, uint32(c)+296)) = gc
	*(*uint8)(unsafe.Add(a, uint32(c)+304)) = uint8(bg)
	if uint32(base.I32_wrap_i64(bg)) < 3 {
		goto j
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = uint8(s)
	ei = 0
	bN = *(*int32)(unsafe.Add(a, _consts[40]))
	if bN == ei {
		goto j
	}
	if uint32(l1) < uint32(bN) {
		goto aw
	}
	ej = *(*int32)(unsafe.Add(a, _consts[41]))
	bO = int32(uint32(l1) >> 5)
	bP = ej + bO&134217472 + bO&224
	hc = *(*int64)(unsafe.Add(a, uint32(bP)))
	hd = *(*int64)(unsafe.Add(a, uint32(bP)+16))
	if hc&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(hd^-1) == 0 {
		goto j
	}
aw:
	ek = *(*int32)(unsafe.Add(a, _consts[42]))
	el = 1
	*(*uint8)(unsafe.Add(a, uint32(ek+int32(uint32(l1)>>9)))) = uint8(el)
j:
	cx = *(*float64)(unsafe.Add(a, uint32(c)+296))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+304)))
	if bQ != 7 {
		goto ax
	}
	if base.I32_trunc_sat_f64_u(cx) == 0 {
		G = y
		goto i
	}
ax:
	a2 = bQ
	t = y
	bb = cx
D:
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = uint8(s)
	cU = base.I64_extend_i32_u(a2) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cU
	he = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = he
	Fn2673(m, b+1600, b+768, 72696, 1099016)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	hf = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	if hf != 1 {
		goto E
	}
	hg = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	if hg != 1 {
		goto E
	}
	gd = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	ge = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	if base.F64_gt(gd, ge) != 0 {
		goto F
	}
c:
	cX = int64(*(*uint8)(unsafe.Add(a, uint32(c)+304)))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = cX
	gg = *(*float64)(unsafe.Add(a, uint32(c)+296))
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = gg
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cX
	ho = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ho
	Fn2673(m, b+1336, b+672, 72640, 1099160)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = bh
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = bh
	bR = base.I32_wrap_i64(bh)
	if bR != 33 {
		goto ay
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = uint8(s)
	hp = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = hq
	Y = b + 1320
	es = 0
	et = m.G0
	w = et - 48
	m.G0 = w
	bS = *(*int32)(unsafe.Add(a, _consts[11]))
	gh = *(*float64)(unsafe.Add(a, uint32(b+656)))
	a3 = bS + base.I32_trunc_sat_f64_u(gh)
	eu = *(*int32)(unsafe.Add(a, uint32(a3)))
	if eu == es {
		goto az
	}
	ev = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	if ev != 0 {
		goto aA
	}
az:
	cZ = 0
	*(*int64)(unsafe.Add(a, uint32(w)+40)) = cZ
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = cZ
d:
	c1 = *(*int64)(unsafe.Add(a, uint32(w)+40))
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = c1
	hr = *(*int64)(unsafe.Add(a, uint32(w)+32))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = hr
	bT = base.I32_wrap_i64(c1)
	if bT == 33 {
		goto aB
	}
	if bT != 6 {
		goto aC
	}
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(Y))) = 4665131079630323712
G:
	m.G0 = w + 48
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = uint8(s)
	hu = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = hv
	ex = Fn2654(m, b+640, 7648, 8)
	a = m.M
	aN = base.F64_convert_i32_s(ex)
aD:
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = d
	if base.F64_eq(aN, float64(0)) != 0 {
		goto aE
	}
	c2 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+304)))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = c2
	gj = *(*float64)(unsafe.Add(a, uint32(c)+296))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = gj
	if c2 != 0 {
		goto aF
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = p
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = uint8(s)
	Fn2562(m, 42, 67664)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	goto b
o:
	al = base.B2i32(aY == 0)
	if aY != 0 {
		goto ar
	}
	dZ = 2
	*(*uint8)(unsafe.Add(a, uint32(v)+112)) = uint8(dZ)
	*(*int64)(unsafe.Add(a, uint32(v)+104)) = 0
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(v)+96)))
	*(*int64)(unsafe.Add(a, uint32(N))) = base.I64_extend_i32_u(aZ) & 255
	f8 = *(*float64)(unsafe.Add(a, uint32(v)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = f8
	if 1 < uint32((aZ+-1)&255) {
		goto aG
	}
	cs = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	ct = float64(0)
	if base.F64_gt(cs, ct)|base.F64_lt(cs, ct) == 1 {
		goto H
	}
k:
	d4 = 2
	*(*uint8)(unsafe.Add(a, uint32(v)+272)) = uint8(d4)
	*(*int64)(unsafe.Add(a, uint32(v)+264)) = 4607182418800017408
	d5 = 0
	bx = *(*int32)(unsafe.Add(a, _consts[92]))
	by = bx + 1
	*(*int32)(unsafe.Add(a, _consts[92])) = by
	*(*int32)(unsafe.Add(a, uint32(b)+1548)) = d5
	bz = v + 288
	bA = v + 280
	bB = v + 272
	bC = v + 264
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(v)+288)))
	cu = *(*float64)(unsafe.Add(a, uint32(v)+280))
	d6 = *(*int32)(unsafe.Add(a, _consts[93]))
	if bx < d6 {
		bH = by
		goto I
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = uint8(bD)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = bz
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = bC
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = uint8(al)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = X
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = I
	d7 = 0
	bE = *(*int32)(unsafe.Add(a, _consts[92]))
	a0 = *(*int32)(unsafe.Add(a, _consts[93]))
	if bE <= a0 {
		bF = a0
		goto aH
	}
	a1 = a0
aI:
	if a1 != 0 {
		goto aJ
	}
	am = 8
aK:
	if am < bE {
		a1 = am
		goto aI
	}
	*(*int32)(unsafe.Add(a, _consts[93])) = am
	bF = am
aH:
	d8 = 0
	d9 = *(*int32)(unsafe.Add(a, _consts[94]))
	bG = Fn942(m, d9, bF*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[94])) = bG
	if bG != 0 {
		goto aL
	}
	Fn1494(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = R
	cN = int64(*(*uint8)(unsafe.Add(a, uint32(z)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = cN
	f5 = *(*float64)(unsafe.Add(a, uint32(z)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = f5
	aw = ah & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = uint8(aw)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = ad
	ai = z + 192
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = ai
	aj = z + 184
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = L
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cN
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = gQ
	Fn2673(m, b+1648, b+944, 72552, 1098296)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = L
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = ab
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = uint8(aw)
	gR = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = gU
	Fn1739(m, b+1448, b+928, b+912)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	gV = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = gW
	f6 = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	*(*float64)(unsafe.Add(a, uint32(z)+200)) = f6
	gX = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*uint8)(unsafe.Add(a, uint32(z)+208)) = uint8(gX)
	aV = b + 1688
	dN = *(*int32)(unsafe.Add(a, uint32(b)+1688))
	if uint32(dN) < 3 {
		goto l
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = L
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = ab
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = uint8(aw)
	dO = 0
	bm = *(*int32)(unsafe.Add(a, _consts[40]))
	if bm == dO {
		goto l
	}
	if uint32(l1) < uint32(bm) {
		goto aM
	}
	dP = *(*int32)(unsafe.Add(a, _consts[41]))
	bn = int32(uint32(l1) >> 5)
	bo = dP + bn&134217472 + bn&224
	gY = *(*int64)(unsafe.Add(a, uint32(bo)))
	gZ = *(*int64)(unsafe.Add(a, uint32(bo)+16))
	if gY&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(gZ^-1) == 0 {
		goto l
	}
aM:
	dQ = *(*int32)(unsafe.Add(a, _consts[42]))
	dR = 1
	*(*uint8)(unsafe.Add(a, uint32(dQ+int32(uint32(l1)>>9)))) = uint8(dR)
l:
	dS = 0
	bp = *(*int32)(unsafe.Add(a, _consts[92]))
	bq = bp + 1
	*(*int32)(unsafe.Add(a, _consts[92])) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = 4607182418800017408
	cO = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = cO
	f7 = *(*float64)(unsafe.Add(a, uint32(b)+3744))
	*(*float64)(unsafe.Add(a, uint32(b)+1640)) = f7
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = cO
	dT = *(*int32)(unsafe.Add(a, _consts[93]))
	if bp < dT {
		bu = bq
		goto J
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = L
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = ab
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = uint8(aw)
	dU = 0
	br = *(*int32)(unsafe.Add(a, _consts[92]))
	aW = *(*int32)(unsafe.Add(a, _consts[93]))
	if br <= aW {
		bs = aW
		goto aN
	}
	aX = aW
aO:
	if aX != 0 {
		goto aP
	}
	ak = 8
aQ:
	if ak < br {
		aX = ak
		goto aO
	}
	*(*int32)(unsafe.Add(a, _consts[93])) = ak
	bs = ak
aN:
	dV = 0
	dW = *(*int32)(unsafe.Add(a, _consts[94]))
	bt = Fn942(m, dW, bs*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[94])) = bt
	if bt != 0 {
		goto aR
	}
	Fn1494(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	if aU&255 == 0 {
		goto f
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = L
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = ab
	dJ = ah & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = uint8(dJ)
	gO = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = gP
	dK = Fn2548(m, b+960)
	a = m.M
	if dK == 0 {
		goto f
	}
	goto r
J:
	dY = *(*int32)(unsafe.Add(a, _consts[94]))
	bv = dY + bu*164 + -164
	bw = b + 980
	if bw == 0 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(bv))) = bw
	S = aV
	N = ad
	T = ai
	U = aj
	V = Q
	W = R
	v = z
	X = L
	I = ab
	aY = 0
	goto o
aR:
	dX = *(*int32)(unsafe.Add(a, _consts[92]))
	bu = dX
	goto J
aP:
	ak = aX << 1
	goto aQ
aS:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	d1 = 2
	*(*uint8)(unsafe.Add(a, uint32(v)+96)) = uint8(d1)
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(v)+88)) = ar
	bf = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = bf
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = bf
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = bf
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ar
	cP = int64(*(*uint8)(unsafe.Add(a, uint32(v)+240)))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = cP
	f9 = *(*float64)(unsafe.Add(a, uint32(v)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = f9
	cQ = int64(*(*uint8)(unsafe.Add(a, uint32(v)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = cQ
	ga = *(*float64)(unsafe.Add(a, uint32(v)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = ga
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = uint8(al)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = X
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cP
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = g2
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ar
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = g3
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cQ
	Fn1728(m, b+1416, b+880, b+864, b+848)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	d3 = 1
	*(*uint8)(unsafe.Add(a, uint32(v)+256)) = uint8(d3)
	*(*int64)(unsafe.Add(a, uint32(v)+248)) = -4616189618054758400
	goto k
aG:
	if aZ&255 == 0 {
		goto k
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = uint8(al)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = X
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = I
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = g1
	d0 = Fn2548(m, b+896)
	a = m.M
	if d0 == 0 {
		goto k
	}
	goto H
I:
	eb = *(*int32)(unsafe.Add(a, _consts[94]))
	bI = eb + bH*164 + -164
	bJ = b + 980
	if bJ == 0 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(bI))) = bJ
	g = bD
	h = bz
	p = cu
	i = bA
	j = bB
	k = bC
	l = S
	e = N
	n = T
	o = U
	q = V
	r = W
	c = v
	f = X
	d = I
	ax = al
	bK = 0
	goto p
aL:
	ea = *(*int32)(unsafe.Add(a, _consts[92]))
	bH = ea
	goto I
aJ:
	am = a1 << 1
	goto aK
aT:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	fb = 0
	fc = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int32)(unsafe.Add(a, _consts[92])) = fc + -1
	*(*int32)(unsafe.Add(a, uint32(b)+1548)) = 1
	iu = *(*int64)(unsafe.Add(a, _consts[115]))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = iu
	iv = *(*int64)(unsafe.Add(a, _consts[116]))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = iv
	ao = y
	goto v
at:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = uint8(s)
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = g7
	Fn1736(m, b+3776, b+816)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	gb = *(*float64)(unsafe.Add(a, uint32(b)+3776))
	bM = base.B2i32(g8 != 1)
	cw = gb
	goto au
C:
	cS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = cS
	cT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = cT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = uint8(s)
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ha
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cS
	Fn1729(m, b+1384, b+800, b+784)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	goto av
aU:
	*(*int64)(unsafe.Add(a, uint32(e))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = d
	G = J
	goto i
F:
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = d
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = e
	cV = int64(*(*uint8)(unsafe.Add(a, uint32(c)+320)))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = cV
	gf = *(*float64)(unsafe.Add(a, uint32(c)+312))
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = gf
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cV
	hl = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = hl
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aQ
	Fn1739(m, b+1368, b+720, b+704)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	if 1 < uint64(cW+-1) {
		goto aV
	}
	cy = *(*float64)(unsafe.Add(a, uint32(b)+1368))
	cz = float64(0)
	if base.F64_gt(cy, cz)|base.F64_lt(cy, cz) != 1 {
		goto c
	}
	goto A
E:
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = uint8(s)
	hh = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = hk
	en = Fn2667(m, b+752, b+736)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	if en != 1 {
		goto c
	}
	goto F
aV:
	if cW == 0 {
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = uint8(s)
	hm = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = hn
	eq = Fn2548(m, b+688)
	a = m.M
	if eq != 0 {
		goto A
	}
	goto c
ay:
	if bR == 6 {
		goto aW
	}
	cA = float64(0)
aX:
	aN = cA
	goto aD
aA:
	ew = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	O = *(*int64)(unsafe.Add(a, uint32(bS+ew)))
	if O == 0 {
		c0 = 0
		*(*int64)(unsafe.Add(a, uint32(w)+40)) = c0
		*(*int64)(unsafe.Add(a, uint32(w)+32)) = c0
		goto d
	}
	if !(18444492273895866367 < uint64(O)) {
		*(*int64)(unsafe.Add(a, uint32(w)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(w)+32)) = O
		goto d
	}
	if O&4398046511104 != 0 {
		Fn2543(m, w+32, O)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(w)+40)) = int64(uint64(O)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(w)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(O))
	goto d
aC:
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(Y))) = 4665148671816368128
	goto G
aB:
	hs = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(w))) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(w)+24))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = ht
	Fn1236(m, w+32, w)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = 195
	gi = *(*float64)(unsafe.Add(a, uint32(w)+32))
	*(*float64)(unsafe.Add(a, uint32(Y))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(gi))
	goto G
aW:
	cA = float64(1)
	goto aX
K:
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = d
	cG = *(*float64)(unsafe.Add(a, uint32(c)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = cG
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = base.I64_extend_i32_u(b6) & 255
	if uint32(ac) <= uint32(b+7952) {
		goto L
	}
	e2 = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(e2-(b+7952)) < 131073 {
		goto L
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = uint8(s)
	Fn946(m, b+7952)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
L:
	dr = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dr
	if b6&255 != 72 {
		goto aY
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(cG))))
	b7 = 0
	cH = base.F64_convert_i32_u(e4)
aZ:
	if b7 != 0 {
		goto M
	}
	if base.F64_ne(cH, float64(0)) != 0 {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 0
a0:
	ir = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = ir
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = bi
	gA = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	*(*float64)(unsafe.Add(a, uint32(c)+296)) = gA
	*(*uint8)(unsafe.Add(a, uint32(c)+304)) = uint8(bi)
	if uint32(base.I32_wrap_i64(bi)) < 3 {
		goto m
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = uint8(s)
	e7 = 0
	b8 = *(*int32)(unsafe.Add(a, _consts[40]))
	if b8 == e7 {
		goto m
	}
	if uint32(l1) < uint32(b8) {
		goto a1
	}
	e8 = *(*int32)(unsafe.Add(a, _consts[41]))
	b9 = int32(uint32(l1) >> 5)
	ca = e8 + b9&134217472 + b9&224
	is = *(*int64)(unsafe.Add(a, uint32(ca)))
	it = *(*int64)(unsafe.Add(a, uint32(ca)+16))
	if is&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(it^-1) == 0 {
		goto m
	}
a1:
	e9 = *(*int32)(unsafe.Add(a, _consts[42]))
	fa = 1
	*(*uint8)(unsafe.Add(a, uint32(e9+int32(uint32(l1)>>9)))) = uint8(fa)
m:
	bd = *(*float64)(unsafe.Add(a, uint32(c)+296))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+304)))
	if a5 != 7 {
		a2 = a5
		t = J
		bb = bd
		goto D
	}
	if base.I32_trunc_sat_f64_u(bd) != 0 {
		a2 = a5
		t = J
		bb = bd
		goto D
	}
	goto aU
aE:
	dq = int64(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = dq
	gy = *(*float64)(unsafe.Add(a, uint32(c)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = gy
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dq
	il = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = il
	Fn438(m, b+1128, b, b+624)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	J = t
	goto K
aF:
	c3 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = c3
	c4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = c4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = uint8(s)
	hw = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = hx
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c3
	Fn1576(m, b+1584, b+608, 72640, b+592, 1099232, 1)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	c5 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = c5
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = c5
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = e
	c6 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+304)))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = c6
	gk = *(*float64)(unsafe.Add(a, uint32(c)+296))
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = gk
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c6
	hy = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = hy
	Fn2673(m, b+1568, b+576, 72720, 1099304)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	gl = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	*(*float64)(unsafe.Add(a, uint32(i))) = gl
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(c7)
	if uint32(base.I32_wrap_i64(c7)) < 3 {
		goto n
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = uint8(s)
	eB = 0
	bU = *(*int32)(unsafe.Add(a, _consts[40]))
	if bU == eB {
		goto n
	}
	if uint32(l1) < uint32(bU) {
		goto a2
	}
	eC = *(*int32)(unsafe.Add(a, _consts[41]))
	bV = int32(uint32(l1) >> 5)
	bW = eC + bV&134217472 + bV&224
	hz = *(*int64)(unsafe.Add(a, uint32(bW)))
	hA = *(*int64)(unsafe.Add(a, uint32(bW)+16))
	if hz&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(hA^-1) == 0 {
		goto n
	}
a2:
	eD = *(*int32)(unsafe.Add(a, _consts[42]))
	eE = 1
	*(*uint8)(unsafe.Add(a, uint32(eD+int32(uint32(l1)>>9)))) = uint8(eE)
n:
	hB = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = hC
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = d
	c8 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+304)))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = c8
	gm = *(*float64)(unsafe.Add(a, uint32(c)+296))
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = gm
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = k
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c8
	hD = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = hD
	Fn2673(m, b+1288, b+560, 72696, 1099376)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = c9
	hE = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = hE
	if c9 != 1 {
		goto N
	}
	hF = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	if hF != 1 {
		goto N
	}
	gn = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	gp = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	bX = base.F64_le(gn, gp)
a3:
	da = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = da
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = r
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = base.F64_convert_i32_u(bX)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = d
	hK = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = hL
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aR
	hM = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = hM
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = da
	Fn1728(m, b+1496, b+512, b+496, b+480)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = d
	db = int64(*(*uint8)(unsafe.Add(a, uint32(n))))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = db
	gq = *(*float64)(unsafe.Add(a, uint32(o)))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = gq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = k
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = db
	hN = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = hN
	Fn2673(m, b+1256, b+464, 72552, 1099448)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = o
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dd
	hO = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = hP
	Fn1739(m, b+1240, b+448, b+432)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = hR
	bY = *(*int32)(unsafe.Add(a, uint32(b)+1504))
	if bY != 33 {
		goto a4
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = uint8(s)
	hS = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = hT
	Z = b + 1224
	eL = 0
	eM = m.G0
	x = eM - 48
	m.G0 = x
	bZ = *(*int32)(unsafe.Add(a, _consts[11]))
	gr = *(*float64)(unsafe.Add(a, uint32(b+416)))
	a4 = bZ + base.I32_trunc_sat_f64_u(gr)
	eN = *(*int32)(unsafe.Add(a, uint32(a4)))
	if eN == eL {
		goto a5
	}
	eO = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	if eO != 0 {
		goto a6
	}
a5:
	de = 0
	*(*int64)(unsafe.Add(a, uint32(x)+40)) = de
	*(*int64)(unsafe.Add(a, uint32(x)+32)) = de
e:
	dg = *(*int64)(unsafe.Add(a, uint32(x)+40))
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = dg
	hU = *(*int64)(unsafe.Add(a, uint32(x)+32))
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = hU
	b0 = base.I32_wrap_i64(dg)
	if b0 == 33 {
		goto a7
	}
	if b0 != 6 {
		goto a8
	}
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(Z))) = 4665131079630323712
O:
	m.G0 = x + 48
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = uint8(s)
	hX = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = hY
	eQ = Fn2654(m, b+400, 7648, 8)
	a = m.M
	bc = base.F64_convert_i32_s(eQ)
a9:
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = bc
	if base.F64_eq(bc, float64(0)) != 0 {
		goto ba
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = aN
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = 37
	gt = *(*float64)(unsafe.Add(a, uint32(c)+296))
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = gt
	dh = int64(*(*uint8)(unsafe.Add(a, uint32(c)+304)))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = dh
	if dh != 0 {
		goto bb
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = uint8(s)
	Fn2562(m, 42, 67664)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	goto b
N:
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = uint8(s)
	hG = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = hJ
	eG = Fn2667(m, b+544, b+528)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	bX = base.B2i32(eG < 1)
	goto a3
a4:
	if bY == 6 {
		goto bc
	}
	cB = float64(0)
bd:
	bc = cB
	goto a9
a6:
	eP = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	P = *(*int64)(unsafe.Add(a, uint32(bZ+eP)))
	if P == 0 {
		df = 0
		*(*int64)(unsafe.Add(a, uint32(x)+40)) = df
		*(*int64)(unsafe.Add(a, uint32(x)+32)) = df
		goto e
	}
	if !(18444492273895866367 < uint64(P)) {
		*(*int64)(unsafe.Add(a, uint32(x)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(x)+32)) = P
		goto e
	}
	if P&4398046511104 != 0 {
		Fn2543(m, x+32, P)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(x)+40)) = int64(uint64(P)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(x)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(P))
	goto e
a8:
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(Z))) = 4665148671816368128
	goto O
a7:
	hV = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(x))) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(x)+24))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = hW
	Fn1236(m, x+32, x)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = 195
	gs = *(*float64)(unsafe.Add(a, uint32(x)+32))
	*(*float64)(unsafe.Add(a, uint32(Z))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(gs))
	goto O
bc:
	cB = float64(1)
	goto bd
ba:
	dj = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = dj
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = dj
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = d
	h7 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+304)))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = h7
	gv = *(*float64)(unsafe.Add(a, uint32(c)+296))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = gv
	cC = *(*float64)(unsafe.Add(a, uint32(c)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = cC
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = base.I64_extend_i32_u(b1) & 255
	if uint32(ac) <= uint32(b+5872) {
		goto P
	}
	eU = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(eU-(b+5872)) < 131073 {
		goto P
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = uint8(s)
	Fn946(m, b+5872)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
P:
	dk = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dk
	if b1&255 != 72 {
		goto be
	}
	eW = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(cC))))
	b2 = 0
	cD = base.F64_convert_i32_u(eW)
bf:
	if b2 != 0 {
		goto Q
	}
	if base.F64_ne(cD, float64(0)) != 0 {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = 0
bg:
	cE = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	cF = *(*float64)(unsafe.Add(a, uint32(b)+1176))
	do = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	if do != 1 {
		goto bh
	}
	ay = base.B2i32(dn == 1) & base.F64_eq(cE, cF)
	an = t
R:
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = base.F64_convert_i32_s(ay)
	if ay == 0 {
		az = an
		goto S
	}
	dp = int64(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = dp
	gx = *(*float64)(unsafe.Add(a, uint32(c)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+1480)) = gx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = an
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dp
	ii = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ii
	Fn438(m, b+1160, b, b+304)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	az = an
S:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = az
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = uint8(s)
	ij = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ik
	Fn439(m, b+1144, l1, b+288)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	J = az
	goto K
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = uint8(s)
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h2
	Fn1576(m, b+1208, b+224, 72640, b+208, 1099520, 1)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = h4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = o
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = d
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h6
	Fn439(m, b+1192, l1, b+192)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = 4607182418800017408
	di = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = di
	gu = *(*float64)(unsafe.Add(a, uint32(b)+3792))
	*(*float64)(unsafe.Add(a, uint32(b)+1640)) = gu
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = di
	a6 = t
	goto h
be:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = uint8(s)
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = h9
	Fn1736(m, b+5856, b+384)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	ia = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	gw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	b2 = base.B2i32(ia != 1)
	cD = gw
	goto bf
Q:
	dl = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = dl
	dm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = dm
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = uint8(s)
	ib = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ic
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dl
	Fn1729(m, b+1176, b+368, b+352)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	goto bg
bh:
	b3 = base.I32_wrap_i64(dn)
	b4 = base.I32_wrap_i64(do)
	if b4&-129 != 67 {
		goto bi
	}
	if b3&-129 == 67 {
		*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = uint8(g)
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = t
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = h
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = p
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = i
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = j
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = k
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = l
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = e
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = n
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = o
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = q
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = r
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = c
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = f
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = d
		*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = uint8(s)
		id = *(*int64)(unsafe.Add(a, uint32(b)+1608))
		*(*int64)(unsafe.Add(a, uint32(b)+344)) = id
		ie = *(*int64)(unsafe.Add(a, uint32(b)+1600))
		*(*int64)(unsafe.Add(a, uint32(b)+336)) = ie
		ig = *(*int64)(unsafe.Add(a, uint32(b)+1176))
		*(*int64)(unsafe.Add(a, uint32(b)+320)) = ig
		ih = *(*int64)(unsafe.Add(a, uint32(b)+1184))
		*(*int64)(unsafe.Add(a, uint32(b)+328)) = ih
		b5 = Fn2655(m, b+336, b+320)
		a = m.M
		ay = b5
		an = b5
		goto R
	}
bi:
	if b4 != b3 {
		*(*int64)(unsafe.Add(a, uint32(b)+1560)) = 2
		*(*int64)(unsafe.Add(a, uint32(b)+1552)) = 0
		az = t
		goto S
	}
	ay = base.B2i32(base.I32_trunc_sat_f64_u(cE) == base.I32_trunc_sat_f64_u(cF))
	an = t
	goto R
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = J
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = uint8(s)
	im = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = in
	Fn1736(m, b+7936, b+272)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	io = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	gz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	b7 = base.B2i32(io != 1)
	cH = gz
	goto aZ
M:
	ds = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = ds
	dt = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = dt
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = J
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = uint8(s)
	ip = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = iq
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ds
	Fn1729(m, b+1112, b+256, b+240)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	goto a0
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = G
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = uint8(s)
	iy = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = iz
	Fn1736(m, b+10016, b+176)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	iA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	gD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	cd = base.B2i32(iA != 1)
	cJ = gD
	goto aj
y:
	dw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = dw
	dx = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = dx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = G
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = uint8(s)
	iB = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = iC
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dw
	Fn1729(m, b+1096, b+160, b+144)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	goto ak
an:
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = uint8(s)
	iI = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = iJ
	Fn1125(m, b+1064, b+112)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	ce = b + 1064
	goto ao
ap:
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = uint8(s)
	iL = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = iM
	Fn1125(m, b+1048, b+96)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	gI = *(*float64)(unsafe.Add(a, uint32(b)+1048))
	cK = gI
	goto aq
ag:
	fD = *(*int32)(unsafe.Add(a, uint32(b)+1548))
	if fD == 3 {
		goto bj
	}
	bj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bj
	gK = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	*(*float64)(unsafe.Add(a, uint32(b)+1640)) = gK
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = bj
bj:
	fE = 0
	fF = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int32)(unsafe.Add(a, _consts[92])) = fF + -1
	aA = g
	aB = ao
	aC = h
	aO = p
	aD = i
	aE = j
	aF = k
	aG = l
	aH = e
	aI = n
	aJ = o
	ap = q
	aq = r
	aa = c
	aK = f
	aP = d
	aL = ax
	goto s
t:
	dB = int64(*(*uint8)(unsafe.Add(a, uint32(aa)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = dB
	gL = *(*float64)(unsafe.Add(a, uint32(aa)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = gL
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = aB
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = uint8(aA)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = aC
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = aH
	fI = aL & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = uint8(fI)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = aK
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dB
	iX = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = iX
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aS
	Fn1739(m, b+1000, b+48, b+32)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	goto ad
ac:
	if bk == 0 {
		goto u
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = uint8(aA)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = aC
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = aK
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = aP
	fG = aL & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = uint8(fG)
	iV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = iW
	fH = Fn2548(m, b+64)
	a = m.M
	if fH == 0 {
		goto u
	}
	goto t
aa:
	cm = int32(i0)
	m.G0 = b
	cn = *(*int32)(unsafe.Add(a, uint32(cm+4)))
	a8 = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = b + 980
	cp = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	if cp == 0 {
		goto T
	}
	if co == 0 {
		goto T
	}
	fN = *(*int32)(unsafe.Add(a, uint32(a8)))
	if fN == co {
		goto bk
	}
	a9 = 0
bl:
	if a9 != 0 {
		gM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
		fO = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
		fP = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
		fQ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
		fR = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
		fS = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
		fT = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
		fU = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
		fV = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
		fW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))))
		fX = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
		fY = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
		fZ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
		gN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
		f0 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
		f1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))))
		f2 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
		bl = a9
		B = f1
		y = f2
		C = f0
		H = gN
		D = fZ
		E = fY
		F = fX
		K = fV
		ae = fU
		af = fT
		ag = fS
		as = fR
		at = fQ
		au = fP
		av = fO
		aM = gM
		ah = fW
		aT = cn
		goto U
	}
	Fn21(m, a8, cn)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	a9 = cp
	goto bl
W:
	dC = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dC
	*(*int64)(unsafe.Add(a, uint32(l0))) = dC
	goto X
}
func Fn1149(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ad, bj, b, ae, R, af, ag, S, A, bk, bl, bm, bn, n, bo, ah int32
	var B, ai, c, g, v, w, aj, d, ak, al, o, bp, bq, br, am, bs int32
	var an, C, bt, bu, ao, p, bv, bw, bx, ap, by, aq, ar, as, at, e int32
	var bz, x, au, q, bA, bB, bC, av, bD, aw, ax, bE, ay, az, T, bF int32
	var aA, aB, U, D, bG, bH, bI, bJ, y, bK, aC, E, aD, z, aE, r int32
	var bL, bM, bN, aF, bO, aG, F, bP, aH, s, bQ, bR, bS, aI, bT, aJ int32
	var aK, bU, aL, aM, bV, G, bW, V, bX, bY, bZ, H, I, b0, aN, aO int32
	var aP, aQ, b1, b2, W, b3, aR, aS, b4, b5, b6, aT, aU, aV, b7, aW int32
	var J, aX, aY, K, b8, b9, X, ca, L, N, cb, cc, O, cd, ce, aZ int32
	var Y, a0, Z, a1, P, cf, cg int32
	var t, h, a2, ch, ci, cj, a3, ck, cl, i, a4, cm, cn, co, cp, cq int64
	var a5, cr, cs, j, a6, ct, cu, cv, cw, cx, a7, cy, cz, a8, cA, cB int64
	var cC, a9, ba, cD, k, bb, cE, cF, cG, cH, cI, bc, cJ, cK, l, bd int64
	var cL, cM, cN, cO, cP, be, cQ, cR, bf, cS, cT, cU, bg, cV, cW, bh int64
	var cX int64
	var cY, f, aa, cZ, u, ab, Q, c0, bi, ac, c1, c2, c3, c4, c5, c6 float64
	var c7, c8, c9 float64
	_, _ = bu, bZ
	ad = 0
	t = 0
	bj = m.G0
	b = bj - 448
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = t
	ae = 8
	R = Fn1142(m, ae, ad)
	a = m.M
	af = int32(*(*uint8)(unsafe.Add(a, _consts[129])))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(af<<1)+uint32(_consts[13]))))
	S = af * 12
	A = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[14])))
	bk = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[15])))
	if uint32(bk) <= uint32(A) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[14]))) = A + ag
	bl = *(*int32)(unsafe.Add(a, _consts[16]))
	bm = 72
	*(*uint8)(unsafe.Add(a, uint32(bl+int32(uint32(A)>>4)))) = uint8(bm)
	n = A
y:
	bo = 0
	ah = *(*int32)(unsafe.Add(a, _consts[11]))
	B = ah + n
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = bo
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = ae
	ai = n + 16
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(B))) = ad
	base.MemoryFill(m, ah+ai, int32(0), int32(64))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(n)
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	cY = *(*float64)(unsafe.Add(a, uint32(l0)))
	g = c + base.I32_trunc_sat_f64_u(cY)
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if v < 1 {
		goto n
	}
	w = c + n
	f = base.F64_convert_i32_s(l1)
	aj = 0
	d = aj
	ak = aj
o:
	aa = base.F64_convert_i32_s(d)
	if -1 < d {
		o = d
		goto z
	}
	if base.F64_gt(aa, float64(0)) != 0 {
		goto A
	}
	al = 0
B:
	o = al
z:
	if 2147483646 < uint32(o) {
		goto p
	}
	if base.F64_ne(aa, base.F64_convert_i32_u(o)) != 0 {
		goto p
	}
	bp = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(bp) <= uint32(o) {
		goto c
	}
	bq = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(bq) <= uint32(o) {
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = *(*int64)(unsafe.Add(a, uint32(c+br+o<<3)))
	if h == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(h) {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = h
d:
	ck = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cl
D:
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 72
	cZ = *(*float64)(unsafe.Add(a, uint32(b)+368))
	an = base.I32_trunc_sat_f64_u(cZ)
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(an)
	C = c + an
	bt = *(*int32)(unsafe.Add(a, uint32(C)))
	if base.F64_eq(base.F64_convert_i32_u(bt), f) != 0 {
		goto E
	}
	bu = base.B2i32(-1 < l1)
	if -1 < l1 {
		p = l1
		goto F
	}
	if base.F64_gt(f, float64(0)) != 0 {
		goto G
	}
	ao = 0
H:
	p = ao
F:
	if 2147483646 < uint32(p) {
		goto q
	}
	if base.F64_ne(f, base.F64_convert_i32_u(p)) != 0 {
		goto q
	}
	bv = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(bv) <= uint32(p) {
		goto e
	}
	bw = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if uint32(bw) <= uint32(p) {
		goto e
	}
	bx = *(*int32)(unsafe.Add(a, uint32(C)+4))
	i = *(*int64)(unsafe.Add(a, uint32(c+bx+p<<3)))
	if i == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(i) {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = i
f:
	cr = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cs
J:
	u = *(*float64)(unsafe.Add(a, uint32(b)+368))
	if base.F64_gt(u, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(u, float64(2.147483648e+09)) == 0 {
		goto r
	}
	e = base.I32_trunc_sat_f64_s(u)
K:
	ab = base.F64_convert_i32_s(e)
	bz = *(*int32)(unsafe.Add(a, uint32(w)))
	if bz == 0 {
		goto L
	}
	Q = float64(0)
	x = 0
M:
	if -1 < x {
		q = x
		goto N
	}
	if base.F64_gt(Q, float64(0)) != 0 {
		goto O
	}
	au = 0
P:
	q = au
N:
	if 2147483646 < uint32(q) {
		goto s
	}
	if base.F64_ne(Q, base.F64_convert_i32_u(q)) != 0 {
		goto s
	}
	bA = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(bA) <= uint32(q) {
		goto g
	}
	bB = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if uint32(bB) <= uint32(q) {
		goto g
	}
	bC = *(*int32)(unsafe.Add(a, uint32(w)+4))
	j = *(*int64)(unsafe.Add(a, uint32(c+bC+q<<3)))
	if j == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(j) {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = j
h:
	cy = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cz
R:
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = ab
	a8 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a8
	cA = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a8
	cC = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cC
	c0 = *(*float64)(unsafe.Add(a, uint32(b)+368))
	a9 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+376)))
	aw = Fn2668(m, b+160, b+144)
	a = m.M
	if aw != 2 {
		ay = aw
		goto S
	}
	if a9 == 2 {
		goto i
	}
	if a9&4294967167 != 67 {
		goto i
	}
	if e != 0 {
		goto i
	}
	ax = base.I32_trunc_sat_f64_u(c0)
	if ax == 0 {
		goto t
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c+ax)))
	ay = base.B2i32(bE == 0)
S:
	if ay != 0 {
		goto t
	}
i:
	az = x + 1
	if az < x {
		goto T
	}
	T = az
U:
	bi = base.F64_convert_i32_s(T)
	bF = *(*int32)(unsafe.Add(a, uint32(w)))
	if base.F64_lt(bi, base.F64_convert_i32_u(bF)) != 0 {
		Q = bi
		x = T
		goto M
	}
L:
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = ab
	ba = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ba
	cD = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cD
	Fn2647(m, b+432, n, b+128)
	a = m.M
	aA = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(aA<<1)+uint32(_consts[13]))))
	U = aA * 12
	D = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[14])))
	bG = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[15])))
	if uint32(bG) <= uint32(D) {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[14]))) = D + aB
	bH = *(*int32)(unsafe.Add(a, _consts[16]))
	bI = 72
	*(*uint8)(unsafe.Add(a, uint32(bH+int32(uint32(D)>>4)))) = uint8(bI)
	y = D
W:
	bK = 0
	aC = *(*int32)(unsafe.Add(a, _consts[11]))
	E = aC + y
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = bK
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 4
	aD = y + 16
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	base.MemoryFill(m, aC+aD, int32(0), int32(32))
	if v <= d {
		goto X
	}
	z = d
Y:
	ac = base.F64_convert_i32_s(z)
	if -1 < z {
		r = z
		goto Z
	}
	if base.F64_gt(ac, float64(0)) != 0 {
		goto aa
	}
	aE = 0
ab:
	r = aE
Z:
	if 2147483646 < uint32(r) {
		goto u
	}
	if base.F64_ne(ac, base.F64_convert_i32_u(r)) != 0 {
		goto u
	}
	bL = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(bL) <= uint32(r) {
		goto j
	}
	bM = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(bM) <= uint32(r) {
		goto j
	}
	bN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	k = *(*int64)(unsafe.Add(a, uint32(c+bN+r<<3)))
	if k == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(k) {
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = k
k:
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cK
ad:
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 72
	c1 = *(*float64)(unsafe.Add(a, uint32(b)+368))
	aG = base.I32_trunc_sat_f64_u(c1)
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(aG)
	F = c + aG
	bP = *(*int32)(unsafe.Add(a, uint32(F)))
	if base.F64_gt(base.F64_convert_i32_u(bP), f) == 0 {
		goto b
	}
	if -1 < l1 {
		s = l1
		goto ae
	}
	if base.F64_gt(f, float64(0)) != 0 {
		goto af
	}
	aH = 0
ag:
	s = aH
ae:
	if 2147483646 < uint32(s) {
		goto v
	}
	if base.F64_ne(f, base.F64_convert_i32_u(s)) != 0 {
		goto v
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(bQ) <= uint32(s) {
		goto l
	}
	bR = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if uint32(bR) <= uint32(s) {
		goto l
	}
	bS = *(*int32)(unsafe.Add(a, uint32(F)+4))
	l = *(*int64)(unsafe.Add(a, uint32(c+bS+s<<3)))
	if l == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(l) {
		goto ah
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = l
m:
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cR
ai:
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = ab
	bf = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bf
	cS = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bf
	cU = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cU
	c2 = *(*float64)(unsafe.Add(a, uint32(b)+368))
	bg = int64(*(*uint32)(unsafe.Add(a, uint32(b)+376)))
	aJ = Fn2668(m, b+48, b+32)
	a = m.M
	if aJ != 2 {
		aL = aJ
		goto aj
	}
	if bg == 2 {
		goto b
	}
	if bg&4294967167 != 67 {
		goto b
	}
	if e != 0 {
		goto b
	}
	aK = base.I32_trunc_sat_f64_u(c2)
	if aK == 0 {
		goto ak
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c+aK)))
	aL = base.B2i32(bU == 0)
aj:
	if aL == 0 {
		goto b
	}
ak:
	cV = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cW
	Fn2647(m, b+432, y, b+16)
	a = m.M
b:
	aM = z + 1
	if v != aM {
		z = aM
		goto Y
	}
X:
	bV = 0
	G = Fn1142(m, 9, bV)
	a = m.M
	bW = m.G0
	V = bW - 16
	m.G0 = V
	bX = int32(*(*uint8)(unsafe.Add(a, _consts[130])))
	if bX&2 != 0 {
		goto al
	}
	bY = *(*int32)(unsafe.Add(a, _consts[11]))
	aV = bY
am:
	b7 = 0
	aW = Fn1142(m, 1, b7)
	a = m.M
	c6 = *(*float64)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, uint32(aV+aW*24+base.I32_trunc_sat_f64_u(c6))+4)) = e
	J = aW
an:
	m.G0 = V + 16
	aX = c + G*24
	c7 = *(*float64)(unsafe.Add(a, _consts[131]))
	aY = base.I32_trunc_sat_f64_u(c7)
	K = aX + aY
	b8 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if b8 != -1 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = J
ap:
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = J
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(y)
	bh = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bh
	cX = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b))) = cX
	X = Fn1149(m, b, l1+1)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	c8 = *(*float64)(unsafe.Add(a, _consts[131]))
	L = base.I32_trunc_sat_f64_u(c8)
	N = aX + L
	cb = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if cb != -1 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = X
ar:
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = X
	O = c + R*24 + L
	cd = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if cd != -1 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = G
at:
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = G
t:
	aZ = d + 1
	if aZ < d {
		goto au
	}
	Y = aZ
av:
	if Y < v {
		d = Y
		goto o
	}
	if ak&1 == 0 {
		goto n
	}
aw:
	a0 = 0
	Z = Fn1142(m, a0, a0)
	a = m.M
	c9 = *(*float64)(unsafe.Add(a, _consts[131]))
	a1 = base.I32_trunc_sat_f64_u(c9)
	P = c + R*24 + a1
	cf = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if cf != -1 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = Z
ay:
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = Z
n:
	m.G0 = b + 448
	return R
x:
	bn = Fn2564(m, ag, 72)
	a = m.M
	n = bn
	goto y
A:
	al = -1
	goto B
c:
	a3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a3
	goto d
p:
	a2 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a2
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = aa
	ch = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a2
	Fn1248(m, b+368, b+256, b+240)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto D
C:
	if h&4398046511104 != 0 {
		am = b + 432
		*(*int64)(unsafe.Add(a, uint32(am)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(am))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto d
a:
	return 0
e:
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a5
	goto f
E:
	aq = 1
	ar = d + aq
	if ar < v {
		d = ar
		ak = aq
		goto o
	}
	goto aw
G:
	ao = -1
	goto H
q:
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = f
	a4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a4
	cm = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a4
	co = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = co
	Fn1248(m, b+432, b+224, b+208)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cq
	goto J
I:
	if i&4398046511104 != 0 {
		ap = b + 432
		*(*int64)(unsafe.Add(a, uint32(ap)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ap))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto f
r:
	if base.F64_lt(u, float64(0)) != 0 {
		goto az
	}
	as = 2147483647
aA:
	if base.F64_ne(u, u) != 0 {
		goto aB
	}
	at = as
aC:
	e = at
	goto K
az:
	as = -2147483648
	goto aA
aB:
	at = 0
	goto aC
O:
	au = -1
	goto P
g:
	a7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a7
	goto h
s:
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = Q
	a6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a6
	ct = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a6
	cv = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cv
	Fn1248(m, b+432, b+192, b+176)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cx
	goto R
Q:
	if j&4398046511104 != 0 {
		av = b + 432
		*(*int64)(unsafe.Add(a, uint32(av)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(av))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto h
T:
	T = 2147483647
	goto U
V:
	bJ = Fn2564(m, aB, 72)
	a = m.M
	y = bJ
	goto W
aa:
	aE = -1
	goto ab
j:
	bc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bc
	goto k
u:
	bb = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bb
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = ac
	cE = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	cF = *(*int64)(unsafe.Add(a, uint32(l0)))
	cG = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cE
	Fn1248(m, b+432, b+112, b+96)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cI
	goto ad
ac:
	if k&4398046511104 != 0 {
		aF = b + 432
		*(*int64)(unsafe.Add(a, uint32(aF)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aF))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto k
af:
	aH = -1
	goto ag
l:
	be = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = be
	goto m
v:
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = f
	bd = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bd
	cL = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bd
	cN = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cN
	Fn1248(m, b+432, b+80, b+64)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cP
	goto ai
ah:
	if l&4398046511104 != 0 {
		aI = b + 432
		*(*int64)(unsafe.Add(a, uint32(aI)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aI))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto m
al:
	bZ = 0
	H = *(*int32)(unsafe.Add(a, _consts[132]))
	Fn1144(m, V, 1)
	a = m.M
	I = *(*int32)(unsafe.Add(a, _consts[11]))
	b0 = *(*int32)(unsafe.Add(a, _consts[132]))
	c3 = *(*float64)(unsafe.Add(a, _consts[133]))
	aN = b0<<3 + base.I32_trunc_sat_f64_u(c3)
	aO = 2147483647
	if uint32(aN) < uint32(aO) {
		goto aD
	}
	aP = aO
aE:
	aQ = I + aP
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(aQ))) = e
	b1 = 0
	b2 = *(*int32)(unsafe.Add(a, _consts[132]))
	W = 1
	*(*int32)(unsafe.Add(a, _consts[132])) = b2 + W
	b3 = *(*int32)(unsafe.Add(a, _consts[130]))
	aR = Fn1306(m, H, W, base.B2i32(b3&144 == b1))
	a = m.M
	if W < aR {
		goto w
	}
	c4 = *(*float64)(unsafe.Add(a, _consts[133]))
	aS = I + base.I32_trunc_sat_f64_u(c4) + H<<3
	b4 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if b4 != e {
		goto w
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if b5 == e {
		goto aF
	}
w:
	b6 = 0
	aT = Fn1142(m, 2, b6)
	a = m.M
	c5 = *(*float64)(unsafe.Add(a, _consts[131]))
	aU = I + aT*24 + base.I32_trunc_sat_f64_u(c5)
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = H
	J = aT
	goto an
aD:
	aP = aN
	goto aE
aF:
	*(*int32)(unsafe.Add(a, _consts[132])) = H
	aV = I
	goto am
ao:
	b9 = *(*int32)(unsafe.Add(a, uint32(K)+20))
	*(*int32)(unsafe.Add(a, uint32(c+b9*24+aY)+16)) = J
	goto ap
aq:
	cc = *(*int32)(unsafe.Add(a, uint32(N)+20))
	*(*int32)(unsafe.Add(a, uint32(c+cc*24+L)+16)) = X
	goto ar
as:
	ce = *(*int32)(unsafe.Add(a, uint32(O)+20))
	*(*int32)(unsafe.Add(a, uint32(c+ce*24+L)+16)) = G
	goto at
au:
	Y = 2147483647
	goto av
ax:
	cg = *(*int32)(unsafe.Add(a, uint32(P)+20))
	*(*int32)(unsafe.Add(a, uint32(c+cg*24+a1)+16)) = Z
	goto ay
}
func Fn1648(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4674778194652430336
	return
}
