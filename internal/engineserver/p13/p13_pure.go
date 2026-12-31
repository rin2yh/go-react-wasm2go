package p13

import (
	base "github.com/rin2yh/goreact/internal/engineserver/base"
	_ "github.com/rin2yh/goreact/internal/engineserver/p12"
	"unsafe"
)

func Fn125(m *base.Module, l0 int32) {
	a := m.M
	var j3, b, j4, j5, j6, h, b4, b5, a1, P, j7, j8, j9, ka, c, kb int32
	var Q, b6, b7, kc, b8, kd, b9, a2, ke, kf, ca, kg, d, kh, ki, cb int32
	var kj, cc, cd, kk, kl, km, kn, ce, ko, cf, cg, kp, kq, kr, ks, ch int32
	var kt, ci, cj, ku, kv, kw, kx, ck, ky, cl, cm, kz, kA, kB, kC, cn int32
	var kD, co, cp, kE, kF, kG, kH, kI, kJ, cq, kK, cr, cs, kL, kM, kN int32
	var e, ct, kO, cu, kP, kQ, cv, kR, cw, cx, kS, kT, cy, cz, kU, cA int32
	var cB, kV, cC, cD, a3, R, kW, kX, kY, kZ, S, k0, k1, T, cE, cF int32
	var cG, U, k2, k3, cH, k4, k5, s, k6, E, a4, cI, a5, k7, k8, k9 int32
	var a6, a7, a8, la, lb, cJ, cK, lc, ld, le, cL, cM, a9, V, lf, lg int32
	var lh, li, k, lj, W, cN, cO, lk, cP, ll, cQ, cR, lm, X, ln, cS int32
	var lo, cT, cU, lp, lq, cV, C, cW, lr, cX, ls, lt, cY, lu, cZ, c0 int32
	var lv, lw, lx, c1, ly, c2, lz, c3, c4, ba, Y, lA, lB, lC, lD, Z int32
	var lE, lF, aa, c5, c6, c7, ab, lG, lH, c8, lI, lJ, t, lK, F, bb int32
	var c9, bc, lL, lM, lN, bd, be, bf, lO, lP, da, db, lQ, lR, lS, dc int32
	var dd, bg, ac, lT, lU, lV, lW, l, lX, ad, de, df, lY, dg, lZ, dh int32
	var di, l1, ae, l2, dj, l3, dk, dl, l4, l5, dm, dn, l6, do, l7, l8 int32
	var dp, l9, dq, dr, ma, mb, mc, ds, md, dt, me, du, dv, bh, af, mf int32
	var mg, mh, mi, ag, mj, mk, ah, dw, dx, dy, ai, ml, mm, dz, mn, mo int32
	var u, mp, G, bi, dA, bj, mq, mr, ms, bk, bl, bm, mt, mu, dB, dC int32
	var mv, mw, mx, dD, dE, bn, aj, my, mz, mA, mB, n, mC, ak, dF, dG int32
	var mD, dH, mE, dI, dJ, mF, al, mG, dK, mH, dL, dM, mI, mJ, dN, dO int32
	var mK, dP, mL, mM, dQ, mN, dR, dS, mO, mP, mQ, dT, mR, dU, mS, dV int32
	var dW, bo, am, mT, mU, mV, mW, an, mX, mY, ao, dX, dY, dZ, ap, mZ int32
	var m0, d0, m1, m2, v, m3, H, bp, d1, bq, m4, m5, m6, br, bs, bt int32
	var m7, m8, d2, d3, m9, na, nb, d4, d5, bu, aq, nc, nd, ne, nf, o int32
	var ng, ar, d6, d7, nh, d8, ni, d9, ea, nj, as, nk, eb, nl, ec, ed int32
	var nm, nn, ee, ef, no, eg, np, nq, eh, nr, ei, ej, ns, nt, nu, ek int32
	var nv, el, nw, em, en, bv, at, nx, ny, nz, nA, au, nB, nC, av, eo int32
	var ep, eq, aw, nD, nE, er, nF, nG, w, nH, I, bw, es, bx, nI, nJ int32
	var nK, by, bz, bA, nL, nM, et, eu, nN, nO, nP, ev, ew, bB, ax, nQ int32
	var nR, nS, nT, p, nU, ay, ex, ey, nV, ez, nW, eA, eB, nX, az, nY int32
	var eC, nZ, eD, eE, n0, n1, eF, eG, n2, eH, eI, eJ, n3, eK, n4, eL int32
	var eM, bC, aA, n5, n6, n7, n8, aB, n9, oa, aC, eN, eO, eP, aD, ob int32
	var oc, eQ, od, oe, x, of, J, bD, eR, bE, og, oh, oi, bF, bG, bH int32
	var oj, ok, eS, eT, ol, om, on, eU, eV, bI, aE, oo, op, oq, or, q int32
	var os, aF, eW, eX, ot, eY, ou, eZ, e0, ov, aG, ow, e1, ox, e2, e3 int32
	var oy, oz, e4, e5, oA, e6, oB, oC, e7, oD, e8, e9, oE, oF, oG, fa int32
	var oH, fb, oI, fc, fd, bJ, aH, oJ, oK, oL, oM, aI, oN, oO, aJ, fe int32
	var ff, fg, aK, oP, oQ, fh, oR, oS, y, oT, K, bK, fi, bL, oU, oV int32
	var oW, bM, bN, bO, oX, oY, fj, fk, oZ, o0, o1, fl, fm, bP, aL, o2 int32
	var o3, o4, o5, r, o6, aM, fn, fo, o7, fp, o8, fq, fr, o9, aN, pa int32
	var fs, pb, ft, fu, pc, pd, fv, fw, pe, fx, fy, fz, bQ, aO, pf, pg int32
	var ph, pi, L, pj, fA, aP, fB, fC, pk, fD, pl, fE, fF, pm, pn, fG int32
	var fH, bR, aQ, po, pp, pq, pr, N, ps, fI, aR, fJ, fK, pt, fL, pu int32
	var fM, fN, pv, pw, px, py, fO, pz, fP, pA, pB, fQ, pC, fR, pD, fS int32
	var pE, pF, pG, fT, pH, fU, pI, fV, pJ, pK, pL, fW, fX, pM, pN, fY int32
	var fZ, f0, pO, f1, pP, pQ, f2, f3, pR, f4, pS, pT, f5, f6, pU, pV int32
	var f7, f8, f9, pW, ga, pX, pY, pZ, gb, gc, p0, p1, gd, ge, gf, p2 int32
	var gg, p3, p4, p5, p6, gh, p7, gi, p8, p9, gj, qa, gk, gl, qb, qc int32
	var qd, qe, qf, gm, qg, gn, gp, qh, qi, qj, qk, ql, gq, qm, gr, gs int32
	var qn, qo, qp, qq, qr, gt, qs, gu, gv, qt, qu, gw, gx, qv, gy, qw int32
	var qx, bS, qy, qz, qA, aS, qB, O, bT, qC, i, gz, qD, gA, bU, qE int32
	var qF, qG, qH, qI, qJ, bV, qK, qL, qM, aT, qN, gB, gC, bW, qO, qP int32
	var qQ, aU, qR, qS, qT, gD, gE, qU, gF, qV, gG, gH, qW, gI, qX, qY int32
	var qZ, gJ, q0, gK, gL, q1, q2, q3, gM, q4, gN, q5, q6, gO, q7, gP int32
	var gQ, q8, q9, ra, gR, rb, gS, rc, rd, re, gT, gU, bX, aV, rf, rg int32
	var rh, ri, g, gV, rj, aW, gW, gX, rk, gY, gZ, g0, rl, g1, rm, g2 int32
	var rn, g3, ro, g4, rp, g5, rq, rr, rs, rt, ru, rv, rw, g6, rx, g7 int32
	var g8, g9, ry, ha, hb, hc, rz, hd, he, hf, rA, hg, rB, hh, rC, hi int32
	var rD, hj, rE, hk, rF, hl, rG, hm, rH, rI, hn, ho, rJ, hp, rK, rL int32
	var hq, rM, hr, hs, rN, rO, rP, ht, rQ, hu, rR, hv, rS, hw, hx, hy int32
	var rT, hz, rU, rV, hA, rW, hB, hC, rX, rY, rZ, r0, r1, r2 int32
	var f, hD, r3, r4, r5, r6, r7, r8, r9, sa, sb, sc, hE, sd, hF, se int64
	var sf, sg, sh, hG, hH, si, hI, sj, sk, sl, hJ, hK, sm, sn, so, sp int64
	var sq, sr, hL, hM, ss, hN, st, su, sv, hO, hP, sw, sx, sy, sz, sA int64
	var sB, hQ, hR, sC, hS, sD, sE, sF, hT, hU, sG, sH, sI, sJ, sK, sL int64
	var hV, hW, sM, hX, sN, sO, sP, hY, hZ, sQ, sR, sS, sT, sU, sV, h0 int64
	var h1, sW, h2, sX, sY, sZ, h3, h4, s0, s1, s2, s3, h5, h6, s4, h7 int64
	var s5, s6, s7, h8, h9, s8, s9, ta, tb, tc, td, ia, ib, te, ic, tf int64
	var tg, th, id, ie, ti, tj, tk, tl, tm, tn, ig, ih, ii, to, ij, ik int64
	var il, tp, im, tq, in, io, tr, ts, tt, tu, ip, iq, tv, tw, ir, tx int64
	var is, it, iu, iv, ty, tz, iw, ix, iy, tA, tB, tC, iz, iA, tD, tE int64
	var iB, tF, iC, iD, iE, iF, tG, tH, iG, iH, tI, tJ, iI, tK, iJ, iK int64
	var iL, iM, tL, tM, iN, iO, tN, tO, tP, tQ, aX, tR, tS, iP, iQ, z int64
	var iR, tT, tU, aY, tV, tW, iS, iT, A, iU, tX, tY, aZ, tZ, t0, iV int64
	var iW, B, iX, t1, t2, iY, t3, t4, t5, t6, t7, iZ, t8, i0, t9, ua int64
	var bY, i1, i2, ub, uc, ud, ue, i3, D, i4, i5, i6, i7, uf, ug, bZ int64
	var uh, ui, uj, uk, i8, ul, um, b0, un, uo, up, uq, ur, us, ut, uu int64
	var i9, ja, uv, uw, ux, uy, jb, jc, jd, uz, uA, uB, je, jf, jg, uC int64
	var uD, uE, uF, uG, uH, uI, uJ, uK, uL, uM, uN, uO, uP, uQ, jh, uR int64
	var ji, uS, jj, uT, jk, uU, uV, uW, jl, jm, uX, uY, jn, jo, uZ, u0 int64
	var jp, jq, u1, u2, u3, u4, u5, u6, u7, u8, u9, va, vb, vc, jr, vd int64
	var a0, js, ve, jt, vf, ju, vg, jv, vh, jw, vi, jx, vj, j, vk, vl int64
	var vm, vn, vo, vp, vq, vr, vs, vt, jy, vu, vv, vw, vx, vy, jz, vz int64
	var vA, vB, vC, vD, jA int64
	var vE, jB, jC, jD, jE, jF, jG, jH, jI, jJ, jK, jL, jM, jN, jO, jP float64
	var vF, vG, vH, jQ, jR, jS, jT, jU, b1, vI, vJ, jV, jW, jX, jY, b2 float64
	var jZ, j0, j1, j2, b3, vK, vL float64
	j3 = m.G0
	b = j3 - 7040
	m.G0 = b
	if 33030144 <= uint32(b+2944) {
		goto s
	}
	j4 = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(j4-(b+2944)) < 131073 {
		goto s
	}
	Fn465(m, b+2944)
	a = m.M
	j5 = m.ExcPending
	if j5 != 0 {
		goto a
	}
s:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = f
	j6 = 0
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	b4 = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(b4<<1)+uint32(_consts[2]))))
	a1 = b4 * 12
	P = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[3])))
	j7 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[4])))
	if uint32(j7) <= uint32(P) {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[3]))) = P + b5
	j8 = *(*int32)(unsafe.Add(a, _consts[5]))
	j9 = 37
	*(*uint8)(unsafe.Add(a, uint32(j8+int32(uint32(P)>>4)))) = uint8(j9)
	c = P
Z:
	kb = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(kb+c))) = j6
	Q = c + 32
	b6 = 0
aa:
	b7 = 0
	kc = *(*int32)(unsafe.Add(a, _consts[0]))
	b8 = kc + Q
	*(*uint8)(unsafe.Add(a, uint32(b8+-16))) = uint8(b7)
	hD = 0
	*(*int64)(unsafe.Add(a, uint32(b8+-24))) = hD
	kd = *(*int32)(unsafe.Add(a, _consts[0]))
	b9 = kd + Q
	*(*uint8)(unsafe.Add(a, uint32(b9))) = uint8(b7)
	*(*int64)(unsafe.Add(a, uint32(b9+-8))) = hD
	a2 = b6 + 2
	if 22 != a2 {
		Q = Q + 32
		b6 = a2
		goto aa
	}
	ke = 0
	kf = *(*int32)(unsafe.Add(a, _consts[0]))
	ca = kf + c + a2<<4
	*(*int64)(unsafe.Add(a, uint32(ca)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(ca)+16)) = uint8(ke)
	kg = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(kg+c)+4)) = 23
	d = h + c
	kh = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+80)) = uint8(kh)
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = 4678972831512395776
	ki = 0
	cb = *(*int32)(unsafe.Add(a, _consts[6]))
	if cb == ki {
		goto t
	}
	if uint32(c) < uint32(cb) {
		goto ab
	}
	kj = *(*int32)(unsafe.Add(a, _consts[8]))
	cc = int32(uint32(c) >> 5)
	cd = kj + cc&134217472 + cc&224
	r3 = *(*int64)(unsafe.Add(a, uint32(cd)))
	r4 = *(*int64)(unsafe.Add(a, uint32(cd)+16))
	if r3&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(r4^-1) == 0 {
		goto t
	}
ab:
	kk = *(*int32)(unsafe.Add(a, _consts[7]))
	kl = 1
	*(*uint8)(unsafe.Add(a, uint32(kk+int32(uint32(c)>>9)))) = uint8(kl)
t:
	km = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(km)
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 4678975030535651328
	kn = 0
	ce = *(*int32)(unsafe.Add(a, _consts[6]))
	if ce == kn {
		goto u
	}
	if uint32(c) < uint32(ce) {
		goto ac
	}
	ko = *(*int32)(unsafe.Add(a, _consts[8]))
	cf = int32(uint32(c) >> 5)
	cg = ko + cf&134217472 + cf&224
	r5 = *(*int64)(unsafe.Add(a, uint32(cg)))
	r6 = *(*int64)(unsafe.Add(a, uint32(cg)+16))
	if r5&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(r6^-1) == 0 {
		goto u
	}
ac:
	kp = *(*int32)(unsafe.Add(a, _consts[7]))
	kq = 1
	*(*uint8)(unsafe.Add(a, uint32(kp+int32(uint32(c)>>9)))) = uint8(kq)
u:
	kr = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(kr)
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = 4678976130047279104
	ks = 0
	ch = *(*int32)(unsafe.Add(a, _consts[6]))
	if ch == ks {
		goto v
	}
	if uint32(c) < uint32(ch) {
		goto ad
	}
	kt = *(*int32)(unsafe.Add(a, _consts[8]))
	ci = int32(uint32(c) >> 5)
	cj = kt + ci&134217472 + ci&224
	r7 = *(*int64)(unsafe.Add(a, uint32(cj)))
	r8 = *(*int64)(unsafe.Add(a, uint32(cj)+16))
	if r7&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(r8^-1) == 0 {
		goto v
	}
ad:
	ku = *(*int32)(unsafe.Add(a, _consts[7]))
	kv = 1
	*(*uint8)(unsafe.Add(a, uint32(ku+int32(uint32(c)>>9)))) = uint8(kv)
v:
	kw = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(kw)
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 4678977229558906880
	kx = 0
	ck = *(*int32)(unsafe.Add(a, _consts[6]))
	if ck == kx {
		goto w
	}
	if uint32(c) < uint32(ck) {
		goto ae
	}
	ky = *(*int32)(unsafe.Add(a, _consts[8]))
	cl = int32(uint32(c) >> 5)
	cm = ky + cl&134217472 + cl&224
	r9 = *(*int64)(unsafe.Add(a, uint32(cm)))
	sa = *(*int64)(unsafe.Add(a, uint32(cm)+16))
	if r9&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(sa^-1) == 0 {
		goto w
	}
ae:
	kz = *(*int32)(unsafe.Add(a, _consts[7]))
	kA = 1
	*(*uint8)(unsafe.Add(a, uint32(kz+int32(uint32(c)>>9)))) = uint8(kA)
w:
	kB = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+96)) = uint8(kB)
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = 4678978329070534656
	kC = 0
	cn = *(*int32)(unsafe.Add(a, _consts[6]))
	if cn == kC {
		goto x
	}
	if uint32(c) < uint32(cn) {
		goto af
	}
	kD = *(*int32)(unsafe.Add(a, _consts[8]))
	co = int32(uint32(c) >> 5)
	cp = kD + co&134217472 + co&224
	sb = *(*int64)(unsafe.Add(a, uint32(cp)))
	sc = *(*int64)(unsafe.Add(a, uint32(cp)+16))
	if sb&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(sc^-1) == 0 {
		goto x
	}
af:
	kE = *(*int32)(unsafe.Add(a, _consts[7]))
	kF = 1
	*(*uint8)(unsafe.Add(a, uint32(kE+int32(uint32(c)>>9)))) = uint8(kF)
x:
	kG = Fn966(m)
	a = m.M
	kH = m.ExcPending
	if kH != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = base.F64_convert_i32_u(kG)
	hE = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = hE
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = hE
	sd = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = sd
	Fn2092(m, b+4992, b+1856, 72264, 1052064)
	a = m.M
	kI = m.ExcPending
	if kI != 0 {
		goto a
	}
	vE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	hF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(hF)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = vE
	if uint32(base.I32_wrap_i64(hF)) < 3 {
		goto c
	}
	kJ = 0
	cq = *(*int32)(unsafe.Add(a, _consts[6]))
	if cq == kJ {
		goto c
	}
	if uint32(c) < uint32(cq) {
		goto ag
	}
	kK = *(*int32)(unsafe.Add(a, _consts[8]))
	cr = int32(uint32(c) >> 5)
	cs = kK + cr&134217472 + cr&224
	se = *(*int64)(unsafe.Add(a, uint32(cs)))
	sf = *(*int64)(unsafe.Add(a, uint32(cs)+16))
	if se&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(sf^-1) == 0 {
		goto c
	}
ag:
	kL = *(*int32)(unsafe.Add(a, _consts[7]))
	kM = 1
	*(*uint8)(unsafe.Add(a, uint32(kL+int32(uint32(c)>>9)))) = uint8(kM)
c:
	kN = 0
	e = *(*int32)(unsafe.Add(a, _consts[12]))
	ct = Fn1963(m, kN, 6)
	a = m.M
	kO = *(*int32)(unsafe.Add(a, _consts[0]))
	cu = ct + kO
	*(*int32)(unsafe.Add(a, uint32(cu)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(cu))) = e + 4
	kP = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+112)) = uint8(kP)
	*(*float64)(unsafe.Add(a, uint32(d)+104)) = base.F64_convert_i32_u(ct)
	kQ = 0
	cv = *(*int32)(unsafe.Add(a, _consts[6]))
	if cv == kQ {
		goto y
	}
	if uint32(c) < uint32(cv) {
		goto ah
	}
	kR = *(*int32)(unsafe.Add(a, _consts[8]))
	cw = int32(uint32(c) >> 5)
	cx = kR + cw&134217472 + cw&224
	sg = *(*int64)(unsafe.Add(a, uint32(cx)))
	sh = *(*int64)(unsafe.Add(a, uint32(cx)+16))
	if sg&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(sh^-1) == 0 {
		goto y
	}
ah:
	kS = *(*int32)(unsafe.Add(a, _consts[7]))
	kT = 1
	*(*uint8)(unsafe.Add(a, uint32(kS+int32(uint32(c)>>9)))) = uint8(kT)
y:
	cy = 0
	cz = Fn1963(m, cy, 6)
	a = m.M
	kU = *(*int32)(unsafe.Add(a, _consts[0]))
	cA = cz + kU
	*(*int32)(unsafe.Add(a, uint32(cA)+4)) = cy
	*(*int32)(unsafe.Add(a, uint32(cA))) = e + 7
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = 6
	jB = base.F64_convert_i32_u(cz)
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = jB
	cB = b + 2912
	kV = 2
	cC = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(cC<<1)+uint32(_consts[2]))))
	a3 = cC * 12
	R = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[3])))
	kW = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[4])))
	if uint32(kW) <= uint32(R) {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[3]))) = R + cD
	kX = *(*int32)(unsafe.Add(a, _consts[5]))
	kY = 7
	*(*uint8)(unsafe.Add(a, uint32(kX+int32(uint32(R)>>4)))) = uint8(kY)
	S = R
aj:
	*(*int64)(unsafe.Add(a, uint32(cB)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(cB))) = base.F64_convert_i32_u(S)
	k0 = 0
	k1 = *(*int32)(unsafe.Add(a, _consts[0]))
	T = k1 + S
	*(*uint16)(unsafe.Add(a, uint32(T)+2)) = uint16(kV)
	*(*uint16)(unsafe.Add(a, uint32(T))) = uint16(k0)
	*(*int64)(unsafe.Add(a, uint32(T)+4)) = 65536
	cE = S + 16
	cF = 2147483647
	if uint32(cE) < uint32(cF) {
		goto ak
	}
	cG = cF
al:
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = cG
	jC = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	U = h + base.I32_trunc_sat_f64_u(jC)
	k2 = 6
	*(*uint8)(unsafe.Add(a, uint32(U)+16)) = uint8(k2)
	*(*float64)(unsafe.Add(a, uint32(U)+24)) = jB
	k3 = 1
	*(*uint16)(unsafe.Add(a, uint32(U))) = uint16(k3)
	cH = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[14])))
	if cH != 0 {
		goto am
	}
	k4 = 0
	k5 = m.G0
	s = k5 - 32
	m.G0 = s
	k6 = *(*int32)(unsafe.Add(a, _consts[0]))
	E = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[15])))
	a4 = Fn2053(m, E, E)
	a = m.M
	cI = E << 3
	if cI == k4 {
		goto an
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[0]))
	k7 = *(*int32)(unsafe.Add(a, uint32(a5+a4)+4))
	base.MemoryCopy(m, a5+k7, a5+75888, cI)
an:
	if E < 1 {
		goto ao
	}
	k8 = 0
	k9 = *(*int32)(unsafe.Add(a, _consts[0]))
	a6 = 75888
	a7 = k8
	a8 = k9
ap:
	hG = *(*int64)(unsafe.Add(a, uint32(a8+a6)))
	if hG&-8796093022208 != -1618481116086272 {
		cJ = a8
		goto aq
	}
	la = Fn2062(m, base.I32_wrap_i64(hG))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(s)+16)) = base.F64_convert_i32_u(la)
	hH = 72
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = hH
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = hH
	si = *(*int64)(unsafe.Add(a, uint32(s)+16))
	*(*int64)(unsafe.Add(a, uint32(s))) = si
	Fn2059(m, a4, a7, s)
	a = m.M
	lb = *(*int32)(unsafe.Add(a, _consts[0]))
	cJ = lb
aq:
	cK = a7 + 1
	if E != cK {
		a6 = a6 + 8
		a7 = cK
		a8 = cJ
		goto ap
	}
ao:
	m.G0 = s + 32
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = base.F64_convert_i32_u(a4)
	hI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = hI
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = hI
	sj = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = sj
	sk = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = sk
	sl = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = sl
	Fn994(m, b+4992, b+1840, 1053936, b+1824)
	a = m.M
	lc = m.ExcPending
	if lc != 0 {
		goto a
	}
ar:
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	if 33030144 <= uint32(b+4992) {
		goto z
	}
	ld = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(ld-(b+4992)) < 131073 {
		goto z
	}
	Fn465(m, b+4992)
	a = m.M
	le = m.ExcPending
	if le != 0 {
		goto a
	}
z:
	cL = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(cL<<1)+uint32(_consts[2]))))
	a9 = cL * 12
	V = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[3])))
	lf = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[4])))
	if uint32(lf) <= uint32(V) {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[3]))) = V + cM
	lg = *(*int32)(unsafe.Add(a, _consts[5]))
	lh = 37
	*(*uint8)(unsafe.Add(a, uint32(lg+int32(uint32(V)>>4)))) = uint8(lh)
	k = V
at:
	lj = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(lj+k))) = c
	W = k + 32
	cN = 0
au:
	cO = 0
	lk = *(*int32)(unsafe.Add(a, _consts[0]))
	cP = lk + W
	*(*uint8)(unsafe.Add(a, uint32(cP+-16))) = uint8(cO)
	hK = 0
	*(*int64)(unsafe.Add(a, uint32(cP+-24))) = hK
	ll = *(*int32)(unsafe.Add(a, _consts[0]))
	cQ = ll + W
	*(*uint8)(unsafe.Add(a, uint32(cQ))) = uint8(cO)
	*(*int64)(unsafe.Add(a, uint32(cQ+-8))) = hK
	cR = cN + 2
	if 2 != cR {
		W = W + 32
		cN = cR
		goto au
	}
	lm = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(lm+k)+4)) = 2
	X = h + k
	*(*uint8)(unsafe.Add(a, uint32(X)+32)) = uint8(hJ)
	*(*float64)(unsafe.Add(a, uint32(X)+24)) = jC
	if uint32(base.I32_wrap_i64(hJ)) < 3 {
		goto d
	}
	ln = 0
	cS = *(*int32)(unsafe.Add(a, _consts[6]))
	if cS == ln {
		goto d
	}
	if uint32(k) < uint32(cS) {
		goto av
	}
	lo = *(*int32)(unsafe.Add(a, _consts[8]))
	cT = int32(uint32(k) >> 5)
	cU = lo + cT&134217472 + cT&224
	sm = *(*int64)(unsafe.Add(a, uint32(cU)))
	sn = *(*int64)(unsafe.Add(a, uint32(cU)+16))
	if sm&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(k)>>4)))%64))&(sn^-1) == 0 {
		goto d
	}
av:
	lp = *(*int32)(unsafe.Add(a, _consts[7]))
	lq = 1
	*(*uint8)(unsafe.Add(a, uint32(lp+int32(uint32(k)>>9)))) = uint8(lq)
d:
	cV = 0
	*(*uint8)(unsafe.Add(a, uint32(X)+16)) = uint8(cV)
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = 0
	C = e + 3
	cW = Fn1963(m, cV, 6)
	a = m.M
	lr = *(*int32)(unsafe.Add(a, _consts[0]))
	cX = cW + lr
	*(*int32)(unsafe.Add(a, uint32(cX)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(cX))) = C
	ls = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+128)) = uint8(ls)
	*(*float64)(unsafe.Add(a, uint32(d)+120)) = base.F64_convert_i32_u(cW)
	lt = 0
	cY = *(*int32)(unsafe.Add(a, _consts[6]))
	if cY == lt {
		goto A
	}
	if uint32(c) < uint32(cY) {
		goto aw
	}
	lu = *(*int32)(unsafe.Add(a, _consts[8]))
	cZ = int32(uint32(c) >> 5)
	c0 = lu + cZ&134217472 + cZ&224
	so = *(*int64)(unsafe.Add(a, uint32(c0)))
	sp = *(*int64)(unsafe.Add(a, uint32(c0)+16))
	if so&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(sp^-1) == 0 {
		goto A
	}
aw:
	lv = *(*int32)(unsafe.Add(a, _consts[7]))
	lw = 1
	*(*uint8)(unsafe.Add(a, uint32(lv+int32(uint32(c)>>9)))) = uint8(lw)
A:
	lx = 0
	c1 = Fn1963(m, lx, 6)
	a = m.M
	ly = *(*int32)(unsafe.Add(a, _consts[0]))
	c2 = c1 + ly
	*(*int32)(unsafe.Add(a, uint32(c2)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(c2))) = e + 76
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = 6
	jD = base.F64_convert_i32_u(c1)
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = jD
	lz = 2
	c3 = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	c4 = int32(*(*uint16)(unsafe.Add(a, uint32(c3<<1)+uint32(_consts[2]))))
	ba = c3 * 12
	Y = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[3])))
	lA = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[4])))
	if uint32(lA) <= uint32(Y) {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[3]))) = Y + c4
	lB = *(*int32)(unsafe.Add(a, _consts[5]))
	lC = 7
	*(*uint8)(unsafe.Add(a, uint32(lB+int32(uint32(Y)>>4)))) = uint8(lC)
	Z = Y
ay:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = base.F64_convert_i32_u(Z)
	lE = 0
	lF = *(*int32)(unsafe.Add(a, _consts[0]))
	aa = lF + Z
	*(*uint16)(unsafe.Add(a, uint32(aa)+2)) = uint16(lz)
	*(*uint16)(unsafe.Add(a, uint32(aa))) = uint16(lE)
	*(*int64)(unsafe.Add(a, uint32(aa)+4)) = 65536
	c5 = Z + 16
	c6 = 2147483647
	if uint32(c5) < uint32(c6) {
		goto az
	}
	c7 = c6
aA:
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = c7
	sq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = sq
	sr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = sr
	jE = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	ab = h + base.I32_trunc_sat_f64_u(jE)
	lG = 6
	*(*uint8)(unsafe.Add(a, uint32(ab)+16)) = uint8(lG)
	*(*float64)(unsafe.Add(a, uint32(ab)+24)) = jD
	lH = 1
	*(*uint16)(unsafe.Add(a, uint32(ab))) = uint16(lH)
	c8 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[16])))
	if c8 != 0 {
		goto aB
	}
	lI = 0
	lJ = m.G0
	t = lJ - 32
	m.G0 = t
	lK = *(*int32)(unsafe.Add(a, _consts[0]))
	F = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[17])))
	bb = Fn2053(m, F, F)
	a = m.M
	c9 = F << 3
	if c9 == lI {
		goto aC
	}
	bc = *(*int32)(unsafe.Add(a, _consts[0]))
	lL = *(*int32)(unsafe.Add(a, uint32(bc+bb)+4))
	base.MemoryCopy(m, bc+lL, bc+75944, c9)
aC:
	if F < 1 {
		goto aD
	}
	lM = 0
	lN = *(*int32)(unsafe.Add(a, _consts[0]))
	bd = 75944
	be = lM
	bf = lN
aE:
	hL = *(*int64)(unsafe.Add(a, uint32(bf+bd)))
	if hL&-8796093022208 != -1618481116086272 {
		da = bf
		goto aF
	}
	lO = Fn2062(m, base.I32_wrap_i64(hL))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(t)+16)) = base.F64_convert_i32_u(lO)
	hM = 72
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = hM
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = hM
	ss = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(t))) = ss
	Fn2059(m, bb, be, t)
	a = m.M
	lP = *(*int32)(unsafe.Add(a, _consts[0]))
	da = lP
aF:
	db = be + 1
	if F != db {
		bd = bd + 8
		be = db
		bf = da
		goto aE
	}
aD:
	m.G0 = t + 32
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = base.F64_convert_i32_u(bb)
	hN = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = hN
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = hN
	st = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = st
	su = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = su
	sv = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = sv
	Fn994(m, b+4992, b+1808, 1054008, b+1792)
	a = m.M
	lQ = m.ExcPending
	if lQ != 0 {
		goto a
	}
aG:
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	if 33030144 <= uint32(b+4992) {
		goto B
	}
	lR = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(lR-(b+4992)) < 131073 {
		goto B
	}
	Fn465(m, b+4992)
	a = m.M
	lS = m.ExcPending
	if lS != 0 {
		goto a
	}
B:
	dc = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	dd = int32(*(*uint16)(unsafe.Add(a, uint32(dc<<1)+uint32(_consts[2]))))
	bg = dc * 12
	ac = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[3])))
	lT = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[4])))
	if uint32(lT) <= uint32(ac) {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[3]))) = ac + dd
	lU = *(*int32)(unsafe.Add(a, _consts[5]))
	lV = 37
	*(*uint8)(unsafe.Add(a, uint32(lU+int32(uint32(ac)>>4)))) = uint8(lV)
	l = ac
aI:
	lX = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(lX+l))) = c
	ad = l + 32
	de = 0
aJ:
	df = 0
	lY = *(*int32)(unsafe.Add(a, _consts[0]))
	dg = lY + ad
	*(*uint8)(unsafe.Add(a, uint32(dg+-16))) = uint8(df)
	hP = 0
	*(*int64)(unsafe.Add(a, uint32(dg+-24))) = hP
	lZ = *(*int32)(unsafe.Add(a, _consts[0]))
	dh = lZ + ad
	*(*uint8)(unsafe.Add(a, uint32(dh))) = uint8(df)
	*(*int64)(unsafe.Add(a, uint32(dh+-8))) = hP
	di = de + 2
	if 2 != di {
		ad = ad + 32
		de = di
		goto aJ
	}
	l1 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(l1+l)+4)) = 2
	ae = h + l
	*(*uint8)(unsafe.Add(a, uint32(ae)+32)) = uint8(hO)
	*(*float64)(unsafe.Add(a, uint32(ae)+24)) = jE
	if uint32(base.I32_wrap_i64(hO)) < 3 {
		goto e
	}
	l2 = 0
	dj = *(*int32)(unsafe.Add(a, _consts[6]))
	if dj == l2 {
		goto e
	}
	if uint32(l) < uint32(dj) {
		goto aK
	}
	l3 = *(*int32)(unsafe.Add(a, _consts[8]))
	dk = int32(uint32(l) >> 5)
	dl = l3 + dk&134217472 + dk&224
	sw = *(*int64)(unsafe.Add(a, uint32(dl)))
	sx = *(*int64)(unsafe.Add(a, uint32(dl)+16))
	if sw&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l)>>4)))%64))&(sx^-1) == 0 {
		goto e
	}
aK:
	l4 = *(*int32)(unsafe.Add(a, _consts[7]))
	l5 = 1
	*(*uint8)(unsafe.Add(a, uint32(l4+int32(uint32(l)>>9)))) = uint8(l5)
e:
	dm = 0
	*(*uint8)(unsafe.Add(a, uint32(ae)+16)) = uint8(dm)
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = 0
	dn = Fn1963(m, dm, 6)
	a = m.M
	l6 = *(*int32)(unsafe.Add(a, _consts[0]))
	do = dn + l6
	*(*int32)(unsafe.Add(a, uint32(do)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(do))) = C
	l7 = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+144)) = uint8(l7)
	jF = base.F64_convert_i32_u(dn)
	*(*float64)(unsafe.Add(a, uint32(d)+136)) = jF
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = jF
	l8 = 0
	dp = *(*int32)(unsafe.Add(a, _consts[6]))
	if dp == l8 {
		goto C
	}
	if uint32(c) < uint32(dp) {
		goto aL
	}
	l9 = *(*int32)(unsafe.Add(a, _consts[8]))
	dq = int32(uint32(c) >> 5)
	dr = l9 + dq&134217472 + dq&224
	sy = *(*int64)(unsafe.Add(a, uint32(dr)))
	sz = *(*int64)(unsafe.Add(a, uint32(dr)+16))
	if sy&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(sz^-1) == 0 {
		goto C
	}
aL:
	ma = *(*int32)(unsafe.Add(a, _consts[7]))
	mb = 1
	*(*uint8)(unsafe.Add(a, uint32(ma+int32(uint32(c)>>9)))) = uint8(mb)
C:
	mc = 0
	ds = Fn1963(m, mc, 6)
	a = m.M
	md = *(*int32)(unsafe.Add(a, _consts[0]))
	dt = ds + md
	*(*int32)(unsafe.Add(a, uint32(dt)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(dt))) = e + 77
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = 6
	jG = base.F64_convert_i32_u(ds)
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = jG
	me = 2
	du = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(du<<1)+uint32(_consts[2]))))
	bh = du * 12
	af = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[3])))
	mf = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[4])))
	if uint32(mf) <= uint32(af) {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[3]))) = af + dv
	mg = *(*int32)(unsafe.Add(a, _consts[5]))
	mh = 7
	*(*uint8)(unsafe.Add(a, uint32(mg+int32(uint32(af)>>4)))) = uint8(mh)
	ag = af
aN:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = base.F64_convert_i32_u(ag)
	mj = 0
	mk = *(*int32)(unsafe.Add(a, _consts[0]))
	ah = mk + ag
	*(*uint16)(unsafe.Add(a, uint32(ah)+2)) = uint16(me)
	*(*uint16)(unsafe.Add(a, uint32(ah))) = uint16(mj)
	*(*int64)(unsafe.Add(a, uint32(ah)+4)) = 65536
	dw = ag + 16
	dx = 2147483647
	if uint32(dw) < uint32(dx) {
		goto aO
	}
	dy = dx
aP:
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = dy
	sA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = sA
	sB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = sB
	jH = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	ai = h + base.I32_trunc_sat_f64_u(jH)
	ml = 6
	*(*uint8)(unsafe.Add(a, uint32(ai)+16)) = uint8(ml)
	*(*float64)(unsafe.Add(a, uint32(ai)+24)) = jG
	mm = 1
	*(*uint16)(unsafe.Add(a, uint32(ai))) = uint16(mm)
	dz = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[18])))
	if dz != 0 {
		goto aQ
	}
	mn = 0
	mo = m.G0
	u = mo - 32
	m.G0 = u
	mp = *(*int32)(unsafe.Add(a, _consts[0]))
	G = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[19])))
	bi = Fn2053(m, G, G)
	a = m.M
	dA = G << 3
	if dA == mn {
		goto aR
	}
	bj = *(*int32)(unsafe.Add(a, _consts[0]))
	mq = *(*int32)(unsafe.Add(a, uint32(bj+bi)+4))
	base.MemoryCopy(m, bj+mq, bj+77560, dA)
aR:
	if G < 1 {
		goto aS
	}
	mr = 0
	ms = *(*int32)(unsafe.Add(a, _consts[0]))
	bk = 77560
	bl = mr
	bm = ms
aT:
	hQ = *(*int64)(unsafe.Add(a, uint32(bm+bk)))
	if hQ&-8796093022208 != -1618481116086272 {
		dB = bm
		goto aU
	}
	mt = Fn2062(m, base.I32_wrap_i64(hQ))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(u)+16)) = base.F64_convert_i32_u(mt)
	hR = 72
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = hR
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = hR
	sC = *(*int64)(unsafe.Add(a, uint32(u)+16))
	*(*int64)(unsafe.Add(a, uint32(u))) = sC
	Fn2059(m, bi, bl, u)
	a = m.M
	mu = *(*int32)(unsafe.Add(a, _consts[0]))
	dB = mu
aU:
	dC = bl + 1
	if G != dC {
		bk = bk + 8
		bl = dC
		bm = dB
		goto aT
	}
aS:
	m.G0 = u + 32
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = base.F64_convert_i32_u(bi)
	hS = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = hS
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = hS
	sD = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = sD
	sE = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = sE
	sF = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = sF
	Fn994(m, b+4992, b+1776, 1054728, b+1760)
	a = m.M
	mv = m.ExcPending
	if mv != 0 {
		goto a
	}
aV:
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	if 33030144 <= uint32(b+4992) {
		goto D
	}
	mw = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(mw-(b+4992)) < 131073 {
		goto D
	}
	Fn465(m, b+4992)
	a = m.M
	mx = m.ExcPending
	if mx != 0 {
		goto a
	}
D:
	dD = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	dE = int32(*(*uint16)(unsafe.Add(a, uint32(dD<<1)+uint32(_consts[2]))))
	bn = dD * 12
	aj = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[3])))
	my = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[4])))
	if uint32(my) <= uint32(aj) {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[3]))) = aj + dE
	mz = *(*int32)(unsafe.Add(a, _consts[5]))
	mA = 37
	*(*uint8)(unsafe.Add(a, uint32(mz+int32(uint32(aj)>>4)))) = uint8(mA)
	n = aj
aX:
	mC = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(mC+n))) = c
	ak = n + 32
	dF = 0
aY:
	dG = 0
	mD = *(*int32)(unsafe.Add(a, _consts[0]))
	dH = mD + ak
	*(*uint8)(unsafe.Add(a, uint32(dH+-16))) = uint8(dG)
	hU = 0
	*(*int64)(unsafe.Add(a, uint32(dH+-24))) = hU
	mE = *(*int32)(unsafe.Add(a, _consts[0]))
	dI = mE + ak
	*(*uint8)(unsafe.Add(a, uint32(dI))) = uint8(dG)
	*(*int64)(unsafe.Add(a, uint32(dI+-8))) = hU
	dJ = dF + 2
	if 2 != dJ {
		ak = ak + 32
		dF = dJ
		goto aY
	}
	mF = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(mF+n)+4)) = 2
	al = h + n
	*(*uint8)(unsafe.Add(a, uint32(al)+32)) = uint8(hT)
	*(*float64)(unsafe.Add(a, uint32(al)+24)) = jH
	if uint32(base.I32_wrap_i64(hT)) < 3 {
		goto f
	}
	mG = 0
	dK = *(*int32)(unsafe.Add(a, _consts[6]))
	if dK == mG {
		goto f
	}
	if uint32(n) < uint32(dK) {
		goto aZ
	}
	mH = *(*int32)(unsafe.Add(a, _consts[8]))
	dL = int32(uint32(n) >> 5)
	dM = mH + dL&134217472 + dL&224
	sG = *(*int64)(unsafe.Add(a, uint32(dM)))
	sH = *(*int64)(unsafe.Add(a, uint32(dM)+16))
	if sG&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(n)>>4)))%64))&(sH^-1) == 0 {
		goto f
	}
aZ:
	mI = *(*int32)(unsafe.Add(a, _consts[7]))
	mJ = 1
	*(*uint8)(unsafe.Add(a, uint32(mI+int32(uint32(n)>>9)))) = uint8(mJ)
f:
	dN = 0
	*(*uint8)(unsafe.Add(a, uint32(al)+16)) = uint8(dN)
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = 0
	dO = Fn1963(m, dN, 6)
	a = m.M
	mK = *(*int32)(unsafe.Add(a, _consts[0]))
	dP = dO + mK
	*(*int32)(unsafe.Add(a, uint32(dP)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(dP))) = C
	mL = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+160)) = uint8(mL)
	*(*float64)(unsafe.Add(a, uint32(d)+152)) = base.F64_convert_i32_u(dO)
	mM = 0
	dQ = *(*int32)(unsafe.Add(a, _consts[6]))
	if dQ == mM {
		goto E
	}
	if uint32(c) < uint32(dQ) {
		goto a0
	}
	mN = *(*int32)(unsafe.Add(a, _consts[8]))
	dR = int32(uint32(c) >> 5)
	dS = mN + dR&134217472 + dR&224
	sI = *(*int64)(unsafe.Add(a, uint32(dS)))
	sJ = *(*int64)(unsafe.Add(a, uint32(dS)+16))
	if sI&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(sJ^-1) == 0 {
		goto E
	}
a0:
	mO = *(*int32)(unsafe.Add(a, _consts[7]))
	mP = 1
	*(*uint8)(unsafe.Add(a, uint32(mO+int32(uint32(c)>>9)))) = uint8(mP)
E:
	mQ = 0
	dT = Fn1963(m, mQ, 6)
	a = m.M
	mR = *(*int32)(unsafe.Add(a, _consts[0]))
	dU = dT + mR
	*(*int32)(unsafe.Add(a, uint32(dU)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(dU))) = e + 96
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = 6
	jI = base.F64_convert_i32_u(dT)
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = jI
	mS = 2
	dV = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	dW = int32(*(*uint16)(unsafe.Add(a, uint32(dV<<1)+uint32(_consts[2]))))
	bo = dV * 12
	am = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[3])))
	mT = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[4])))
	if uint32(mT) <= uint32(am) {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[3]))) = am + dW
	mU = *(*int32)(unsafe.Add(a, _consts[5]))
	mV = 7
	*(*uint8)(unsafe.Add(a, uint32(mU+int32(uint32(am)>>4)))) = uint8(mV)
	an = am
a2:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = base.F64_convert_i32_u(an)
	mX = 0
	mY = *(*int32)(unsafe.Add(a, _consts[0]))
	ao = mY + an
	*(*uint16)(unsafe.Add(a, uint32(ao)+2)) = uint16(mS)
	*(*uint16)(unsafe.Add(a, uint32(ao))) = uint16(mX)
	*(*int64)(unsafe.Add(a, uint32(ao)+4)) = 65536
	dX = an + 16
	dY = 2147483647
	if uint32(dX) < uint32(dY) {
		goto a3
	}
	dZ = dY
a4:
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = dZ
	sK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = sK
	sL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = sL
	jJ = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	ap = h + base.I32_trunc_sat_f64_u(jJ)
	mZ = 6
	*(*uint8)(unsafe.Add(a, uint32(ap)+16)) = uint8(mZ)
	*(*float64)(unsafe.Add(a, uint32(ap)+24)) = jI
	m0 = 1
	*(*uint16)(unsafe.Add(a, uint32(ap))) = uint16(m0)
	d0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[20])))
	if d0 != 0 {
		goto a5
	}
	m1 = 0
	m2 = m.G0
	v = m2 - 32
	m.G0 = v
	m3 = *(*int32)(unsafe.Add(a, _consts[0]))
	H = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[21])))
	bp = Fn2053(m, H, H)
	a = m.M
	d1 = H << 3
	if d1 == m1 {
		goto a6
	}
	bq = *(*int32)(unsafe.Add(a, _consts[0]))
	m4 = *(*int32)(unsafe.Add(a, uint32(bq+bp)+4))
	base.MemoryCopy(m, bq+m4, bq+77680, d1)
a6:
	if H < 1 {
		goto a7
	}
	m5 = 0
	m6 = *(*int32)(unsafe.Add(a, _consts[0]))
	br = 77680
	bs = m5
	bt = m6
a8:
	hV = *(*int64)(unsafe.Add(a, uint32(bt+br)))
	if hV&-8796093022208 != -1618481116086272 {
		d2 = bt
		goto a9
	}
	m7 = Fn2062(m, base.I32_wrap_i64(hV))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(v)+16)) = base.F64_convert_i32_u(m7)
	hW = 72
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = hW
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = hW
	sM = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(v))) = sM
	Fn2059(m, bp, bs, v)
	a = m.M
	m8 = *(*int32)(unsafe.Add(a, _consts[0]))
	d2 = m8
a9:
	d3 = bs + 1
	if H != d3 {
		br = br + 8
		bs = d3
		bt = d2
		goto a8
	}
a7:
	m.G0 = v + 32
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = base.F64_convert_i32_u(bp)
	hX = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = hX
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = hX
	sN = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = sN
	sO = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = sO
	sP = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = sP
	Fn994(m, b+4992, b+1744, 1054872, b+1728)
	a = m.M
	m9 = m.ExcPending
	if m9 != 0 {
		goto a
	}
ba:
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	if 33030144 <= uint32(b+4992) {
		goto F
	}
	na = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(na-(b+4992)) < 131073 {
		goto F
	}
	Fn465(m, b+4992)
	a = m.M
	nb = m.ExcPending
	if nb != 0 {
		goto a
	}
F:
	d4 = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	d5 = int32(*(*uint16)(unsafe.Add(a, uint32(d4<<1)+uint32(_consts[2]))))
	bu = d4 * 12
	aq = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[3])))
	nc = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[4])))
	if uint32(nc) <= uint32(aq) {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[3]))) = aq + d5
	nd = *(*int32)(unsafe.Add(a, _consts[5]))
	ne = 37
	*(*uint8)(unsafe.Add(a, uint32(nd+int32(uint32(aq)>>4)))) = uint8(ne)
	o = aq
bc:
	ng = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ng+o))) = c
	ar = o + 32
	d6 = 0
bd:
	d7 = 0
	nh = *(*int32)(unsafe.Add(a, _consts[0]))
	d8 = nh + ar
	*(*uint8)(unsafe.Add(a, uint32(d8+-16))) = uint8(d7)
	hZ = 0
	*(*int64)(unsafe.Add(a, uint32(d8+-24))) = hZ
	ni = *(*int32)(unsafe.Add(a, _consts[0]))
	d9 = ni + ar
	*(*uint8)(unsafe.Add(a, uint32(d9))) = uint8(d7)
	*(*int64)(unsafe.Add(a, uint32(d9+-8))) = hZ
	ea = d6 + 2
	if 2 != ea {
		ar = ar + 32
		d6 = ea
		goto bd
	}
	nj = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(nj+o)+4)) = 2
	as = h + o
	*(*uint8)(unsafe.Add(a, uint32(as)+32)) = uint8(hY)
	*(*float64)(unsafe.Add(a, uint32(as)+24)) = jJ
	if uint32(base.I32_wrap_i64(hY)) < 3 {
		goto g
	}
	nk = 0
	eb = *(*int32)(unsafe.Add(a, _consts[6]))
	if eb == nk {
		goto g
	}
	if uint32(o) < uint32(eb) {
		goto be
	}
	nl = *(*int32)(unsafe.Add(a, _consts[8]))
	ec = int32(uint32(o) >> 5)
	ed = nl + ec&134217472 + ec&224
	sQ = *(*int64)(unsafe.Add(a, uint32(ed)))
	sR = *(*int64)(unsafe.Add(a, uint32(ed)+16))
	if sQ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(o)>>4)))%64))&(sR^-1) == 0 {
		goto g
	}
be:
	nm = *(*int32)(unsafe.Add(a, _consts[7]))
	nn = 1
	*(*uint8)(unsafe.Add(a, uint32(nm+int32(uint32(o)>>9)))) = uint8(nn)
g:
	ee = 0
	*(*uint8)(unsafe.Add(a, uint32(as)+16)) = uint8(ee)
	*(*int64)(unsafe.Add(a, uint32(as)+8)) = 0
	ef = Fn1963(m, ee, 6)
	a = m.M
	no = *(*int32)(unsafe.Add(a, _consts[0]))
	eg = ef + no
	*(*int32)(unsafe.Add(a, uint32(eg)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(eg))) = C
	np = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+176)) = uint8(np)
	*(*float64)(unsafe.Add(a, uint32(d)+168)) = base.F64_convert_i32_u(ef)
	nq = 0
	eh = *(*int32)(unsafe.Add(a, _consts[6]))
	if eh == nq {
		goto G
	}
	if uint32(c) < uint32(eh) {
		goto bf
	}
	nr = *(*int32)(unsafe.Add(a, _consts[8]))
	ei = int32(uint32(c) >> 5)
	ej = nr + ei&134217472 + ei&224
	sS = *(*int64)(unsafe.Add(a, uint32(ej)))
	sT = *(*int64)(unsafe.Add(a, uint32(ej)+16))
	if sS&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(sT^-1) == 0 {
		goto G
	}
bf:
	ns = *(*int32)(unsafe.Add(a, _consts[7]))
	nt = 1
	*(*uint8)(unsafe.Add(a, uint32(ns+int32(uint32(c)>>9)))) = uint8(nt)
G:
	nu = 0
	ek = Fn1963(m, nu, 6)
	a = m.M
	nv = *(*int32)(unsafe.Add(a, _consts[0]))
	el = ek + nv
	*(*int32)(unsafe.Add(a, uint32(el)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(el))) = e + 98
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = 6
	jK = base.F64_convert_i32_u(ek)
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = jK
	nw = 2
	em = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	en = int32(*(*uint16)(unsafe.Add(a, uint32(em<<1)+uint32(_consts[2]))))
	bv = em * 12
	at = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[3])))
	nx = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[4])))
	if uint32(nx) <= uint32(at) {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[3]))) = at + en
	ny = *(*int32)(unsafe.Add(a, _consts[5]))
	nz = 7
	*(*uint8)(unsafe.Add(a, uint32(ny+int32(uint32(at)>>4)))) = uint8(nz)
	au = at
bh:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = base.F64_convert_i32_u(au)
	nB = 0
	nC = *(*int32)(unsafe.Add(a, _consts[0]))
	av = nC + au
	*(*uint16)(unsafe.Add(a, uint32(av)+2)) = uint16(nw)
	*(*uint16)(unsafe.Add(a, uint32(av))) = uint16(nB)
	*(*int64)(unsafe.Add(a, uint32(av)+4)) = 65536
	eo = au + 16
	ep = 2147483647
	if uint32(eo) < uint32(ep) {
		goto bi
	}
	eq = ep
bj:
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = eq
	sU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = sU
	sV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = sV
	jL = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	aw = h + base.I32_trunc_sat_f64_u(jL)
	nD = 6
	*(*uint8)(unsafe.Add(a, uint32(aw)+16)) = uint8(nD)
	*(*float64)(unsafe.Add(a, uint32(aw)+24)) = jK
	nE = 1
	*(*uint16)(unsafe.Add(a, uint32(aw))) = uint16(nE)
	er = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[22])))
	if er != 0 {
		goto bk
	}
	nF = 0
	nG = m.G0
	w = nG - 32
	m.G0 = w
	nH = *(*int32)(unsafe.Add(a, _consts[0]))
	I = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[23])))
	bw = Fn2053(m, I, I)
	a = m.M
	es = I << 3
	if es == nF {
		goto bl
	}
	bx = *(*int32)(unsafe.Add(a, _consts[0]))
	nI = *(*int32)(unsafe.Add(a, uint32(bx+bw)+4))
	base.MemoryCopy(m, bx+nI, bx+107096, es)
bl:
	if I < 1 {
		goto bm
	}
	nJ = 0
	nK = *(*int32)(unsafe.Add(a, _consts[0]))
	by = 107096
	bz = nJ
	bA = nK
bn:
	h0 = *(*int64)(unsafe.Add(a, uint32(bA+by)))
	if h0&-8796093022208 != -1618481116086272 {
		et = bA
		goto bo
	}
	nL = Fn2062(m, base.I32_wrap_i64(h0))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(w)+16)) = base.F64_convert_i32_u(nL)
	h1 = 72
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = h1
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = h1
	sW = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(w))) = sW
	Fn2059(m, bw, bz, w)
	a = m.M
	nM = *(*int32)(unsafe.Add(a, _consts[0]))
	et = nM
bo:
	eu = bz + 1
	if I != eu {
		by = by + 8
		bz = eu
		bA = et
		goto bn
	}
bm:
	m.G0 = w + 32
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = base.F64_convert_i32_u(bw)
	h2 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = h2
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = h2
	sX = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = sX
	sY = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = sY
	sZ = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = sZ
	Fn994(m, b+4992, b+1712, 1063800, b+1696)
	a = m.M
	nN = m.ExcPending
	if nN != 0 {
		goto a
	}
bp:
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	if 33030144 <= uint32(b+4992) {
		goto H
	}
	nO = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(nO-(b+4992)) < 131073 {
		goto H
	}
	Fn465(m, b+4992)
	a = m.M
	nP = m.ExcPending
	if nP != 0 {
		goto a
	}
H:
	ev = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	ew = int32(*(*uint16)(unsafe.Add(a, uint32(ev<<1)+uint32(_consts[2]))))
	bB = ev * 12
	ax = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[3])))
	nQ = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[4])))
	if uint32(nQ) <= uint32(ax) {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[3]))) = ax + ew
	nR = *(*int32)(unsafe.Add(a, _consts[5]))
	nS = 37
	*(*uint8)(unsafe.Add(a, uint32(nR+int32(uint32(ax)>>4)))) = uint8(nS)
	p = ax
br:
	nU = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(nU+p))) = c
	ay = p + 32
	ex = 0
bs:
	ey = 0
	nV = *(*int32)(unsafe.Add(a, _consts[0]))
	ez = nV + ay
	*(*uint8)(unsafe.Add(a, uint32(ez+-16))) = uint8(ey)
	h4 = 0
	*(*int64)(unsafe.Add(a, uint32(ez+-24))) = h4
	nW = *(*int32)(unsafe.Add(a, _consts[0]))
	eA = nW + ay
	*(*uint8)(unsafe.Add(a, uint32(eA))) = uint8(ey)
	*(*int64)(unsafe.Add(a, uint32(eA+-8))) = h4
	eB = ex + 2
	if 2 != eB {
		ay = ay + 32
		ex = eB
		goto bs
	}
	nX = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(nX+p)+4)) = 2
	az = h + p
	*(*uint8)(unsafe.Add(a, uint32(az)+32)) = uint8(h3)
	*(*float64)(unsafe.Add(a, uint32(az)+24)) = jL
	if uint32(base.I32_wrap_i64(h3)) < 3 {
		goto h
	}
	nY = 0
	eC = *(*int32)(unsafe.Add(a, _consts[6]))
	if eC == nY {
		goto h
	}
	if uint32(p) < uint32(eC) {
		goto bt
	}
	nZ = *(*int32)(unsafe.Add(a, _consts[8]))
	eD = int32(uint32(p) >> 5)
	eE = nZ + eD&134217472 + eD&224
	s0 = *(*int64)(unsafe.Add(a, uint32(eE)))
	s1 = *(*int64)(unsafe.Add(a, uint32(eE)+16))
	if s0&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(p)>>4)))%64))&(s1^-1) == 0 {
		goto h
	}
bt:
	n0 = *(*int32)(unsafe.Add(a, _consts[7]))
	n1 = 1
	*(*uint8)(unsafe.Add(a, uint32(n0+int32(uint32(p)>>9)))) = uint8(n1)
h:
	eF = 0
	*(*uint8)(unsafe.Add(a, uint32(az)+16)) = uint8(eF)
	*(*int64)(unsafe.Add(a, uint32(az)+8)) = 0
	eG = Fn1963(m, eF, 6)
	a = m.M
	n2 = *(*int32)(unsafe.Add(a, _consts[0]))
	eH = eG + n2
	*(*int32)(unsafe.Add(a, uint32(eH)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(eH))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = base.F64_convert_i32_u(eG)
	eI = 0
	eJ = Fn1963(m, eI, 6)
	a = m.M
	n3 = *(*int32)(unsafe.Add(a, _consts[0]))
	eK = eJ + n3
	*(*int32)(unsafe.Add(a, uint32(eK)+4)) = eI
	*(*int32)(unsafe.Add(a, uint32(eK))) = e + 366
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = 6
	jM = base.F64_convert_i32_u(eJ)
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = jM
	n4 = 2
	eL = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	eM = int32(*(*uint16)(unsafe.Add(a, uint32(eL<<1)+uint32(_consts[2]))))
	bC = eL * 12
	aA = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[3])))
	n5 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[4])))
	if uint32(n5) <= uint32(aA) {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[3]))) = aA + eM
	n6 = *(*int32)(unsafe.Add(a, _consts[5]))
	n7 = 7
	*(*uint8)(unsafe.Add(a, uint32(n6+int32(uint32(aA)>>4)))) = uint8(n7)
	aB = aA
bv:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = base.F64_convert_i32_u(aB)
	n9 = 0
	oa = *(*int32)(unsafe.Add(a, _consts[0]))
	aC = oa + aB
	*(*uint16)(unsafe.Add(a, uint32(aC)+2)) = uint16(n4)
	*(*uint16)(unsafe.Add(a, uint32(aC))) = uint16(n9)
	*(*int64)(unsafe.Add(a, uint32(aC)+4)) = 65536
	eN = aB + 16
	eO = 2147483647
	if uint32(eN) < uint32(eO) {
		goto bw
	}
	eP = eO
bx:
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = eP
	s2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = s2
	s3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = s3
	jN = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	aD = h + base.I32_trunc_sat_f64_u(jN)
	ob = 6
	*(*uint8)(unsafe.Add(a, uint32(aD)+16)) = uint8(ob)
	*(*float64)(unsafe.Add(a, uint32(aD)+24)) = jM
	oc = 1
	*(*uint16)(unsafe.Add(a, uint32(aD))) = uint16(oc)
	eQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[24])))
	if eQ != 0 {
		goto by
	}
	od = 0
	oe = m.G0
	x = oe - 32
	m.G0 = x
	of = *(*int32)(unsafe.Add(a, _consts[0]))
	J = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[25])))
	bD = Fn2053(m, J, J)
	a = m.M
	eR = J << 3
	if eR == od {
		goto bz
	}
	bE = *(*int32)(unsafe.Add(a, _consts[0]))
	og = *(*int32)(unsafe.Add(a, uint32(bE+bD)+4))
	base.MemoryCopy(m, bE+og, bE+107256, eR)
bz:
	if J < 1 {
		goto bA
	}
	oh = 0
	oi = *(*int32)(unsafe.Add(a, _consts[0]))
	bF = 107256
	bG = oh
	bH = oi
bB:
	h5 = *(*int64)(unsafe.Add(a, uint32(bH+bF)))
	if h5&-8796093022208 != -1618481116086272 {
		eS = bH
		goto bC
	}
	oj = Fn2062(m, base.I32_wrap_i64(h5))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(x)+16)) = base.F64_convert_i32_u(oj)
	h6 = 72
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = h6
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = h6
	s4 = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(x))) = s4
	Fn2059(m, bD, bG, x)
	a = m.M
	ok = *(*int32)(unsafe.Add(a, _consts[0]))
	eS = ok
bC:
	eT = bG + 1
	if J != eT {
		bF = bF + 8
		bG = eT
		bH = eS
		goto bB
	}
bA:
	m.G0 = x + 32
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = base.F64_convert_i32_u(bD)
	h7 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = h7
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = h7
	s5 = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = s5
	s6 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = s6
	s7 = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = s7
	Fn994(m, b+4992, b+1680, 1063944, b+1664)
	a = m.M
	ol = m.ExcPending
	if ol != 0 {
		goto a
	}
bD:
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	if 33030144 <= uint32(b+4992) {
		goto I
	}
	om = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(om-(b+4992)) < 131073 {
		goto I
	}
	Fn465(m, b+4992)
	a = m.M
	on = m.ExcPending
	if on != 0 {
		goto a
	}
I:
	eU = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	eV = int32(*(*uint16)(unsafe.Add(a, uint32(eU<<1)+uint32(_consts[2]))))
	bI = eU * 12
	aE = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[3])))
	oo = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[4])))
	if uint32(oo) <= uint32(aE) {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[3]))) = aE + eV
	op = *(*int32)(unsafe.Add(a, _consts[5]))
	oq = 37
	*(*uint8)(unsafe.Add(a, uint32(op+int32(uint32(aE)>>4)))) = uint8(oq)
	q = aE
bF:
	os = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(os+q))) = c
	aF = q + 32
	eW = 0
bG:
	eX = 0
	ot = *(*int32)(unsafe.Add(a, _consts[0]))
	eY = ot + aF
	*(*uint8)(unsafe.Add(a, uint32(eY+-16))) = uint8(eX)
	h9 = 0
	*(*int64)(unsafe.Add(a, uint32(eY+-24))) = h9
	ou = *(*int32)(unsafe.Add(a, _consts[0]))
	eZ = ou + aF
	*(*uint8)(unsafe.Add(a, uint32(eZ))) = uint8(eX)
	*(*int64)(unsafe.Add(a, uint32(eZ+-8))) = h9
	e0 = eW + 2
	if 2 != e0 {
		aF = aF + 32
		eW = e0
		goto bG
	}
	ov = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ov+q)+4)) = 2
	aG = h + q
	*(*uint8)(unsafe.Add(a, uint32(aG)+32)) = uint8(h8)
	*(*float64)(unsafe.Add(a, uint32(aG)+24)) = jN
	if uint32(base.I32_wrap_i64(h8)) < 3 {
		goto i
	}
	ow = 0
	e1 = *(*int32)(unsafe.Add(a, _consts[6]))
	if e1 == ow {
		goto i
	}
	if uint32(q) < uint32(e1) {
		goto bH
	}
	ox = *(*int32)(unsafe.Add(a, _consts[8]))
	e2 = int32(uint32(q) >> 5)
	e3 = ox + e2&134217472 + e2&224
	s8 = *(*int64)(unsafe.Add(a, uint32(e3)))
	s9 = *(*int64)(unsafe.Add(a, uint32(e3)+16))
	if s8&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(q)>>4)))%64))&(s9^-1) == 0 {
		goto i
	}
bH:
	oy = *(*int32)(unsafe.Add(a, _consts[7]))
	oz = 1
	*(*uint8)(unsafe.Add(a, uint32(oy+int32(uint32(q)>>9)))) = uint8(oz)
i:
	e4 = 0
	*(*uint8)(unsafe.Add(a, uint32(aG)+16)) = uint8(e4)
	*(*int64)(unsafe.Add(a, uint32(aG)+8)) = 0
	e5 = Fn1963(m, e4, 6)
	a = m.M
	oA = *(*int32)(unsafe.Add(a, _consts[0]))
	e6 = e5 + oA
	*(*int32)(unsafe.Add(a, uint32(e6)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(e6))) = C
	oB = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+192)) = uint8(oB)
	*(*float64)(unsafe.Add(a, uint32(d)+184)) = base.F64_convert_i32_u(e5)
	oC = 0
	e7 = *(*int32)(unsafe.Add(a, _consts[6]))
	if e7 == oC {
		goto J
	}
	if uint32(c) < uint32(e7) {
		goto bI
	}
	oD = *(*int32)(unsafe.Add(a, _consts[8]))
	e8 = int32(uint32(c) >> 5)
	e9 = oD + e8&134217472 + e8&224
	ta = *(*int64)(unsafe.Add(a, uint32(e9)))
	tb = *(*int64)(unsafe.Add(a, uint32(e9)+16))
	if ta&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(tb^-1) == 0 {
		goto J
	}
bI:
	oE = *(*int32)(unsafe.Add(a, _consts[7]))
	oF = 1
	*(*uint8)(unsafe.Add(a, uint32(oE+int32(uint32(c)>>9)))) = uint8(oF)
J:
	oG = 0
	fa = Fn1963(m, oG, 6)
	a = m.M
	oH = *(*int32)(unsafe.Add(a, _consts[0]))
	fb = fa + oH
	*(*int32)(unsafe.Add(a, uint32(fb)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(fb))) = e + 368
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = 6
	jO = base.F64_convert_i32_u(fa)
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = jO
	oI = 2
	fc = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	fd = int32(*(*uint16)(unsafe.Add(a, uint32(fc<<1)+uint32(_consts[2]))))
	bJ = fc * 12
	aH = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[3])))
	oJ = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[4])))
	if uint32(oJ) <= uint32(aH) {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[3]))) = aH + fd
	oK = *(*int32)(unsafe.Add(a, _consts[5]))
	oL = 7
	*(*uint8)(unsafe.Add(a, uint32(oK+int32(uint32(aH)>>4)))) = uint8(oL)
	aI = aH
bK:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = base.F64_convert_i32_u(aI)
	oN = 0
	oO = *(*int32)(unsafe.Add(a, _consts[0]))
	aJ = oO + aI
	*(*uint16)(unsafe.Add(a, uint32(aJ)+2)) = uint16(oI)
	*(*uint16)(unsafe.Add(a, uint32(aJ))) = uint16(oN)
	*(*int64)(unsafe.Add(a, uint32(aJ)+4)) = 65536
	fe = aI + 16
	ff = 2147483647
	if uint32(fe) < uint32(ff) {
		goto bL
	}
	fg = ff
bM:
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = fg
	tc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = tc
	td = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = td
	jP = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	aK = h + base.I32_trunc_sat_f64_u(jP)
	oP = 6
	*(*uint8)(unsafe.Add(a, uint32(aK)+16)) = uint8(oP)
	*(*float64)(unsafe.Add(a, uint32(aK)+24)) = jO
	oQ = 1
	*(*uint16)(unsafe.Add(a, uint32(aK))) = uint16(oQ)
	fh = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[26])))
	if fh != 0 {
		goto bN
	}
	oR = 0
	oS = m.G0
	y = oS - 32
	m.G0 = y
	oT = *(*int32)(unsafe.Add(a, _consts[0]))
	K = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[27])))
	bK = Fn2053(m, K, K)
	a = m.M
	fi = K << 3
	if fi == oR {
		goto bO
	}
	bL = *(*int32)(unsafe.Add(a, _consts[0]))
	oU = *(*int32)(unsafe.Add(a, uint32(bL+bK)+4))
	base.MemoryCopy(m, bL+oU, bL+107320, fi)
bO:
	if K < 1 {
		goto bP
	}
	oV = 0
	oW = *(*int32)(unsafe.Add(a, _consts[0]))
	bM = 107320
	bN = oV
	bO = oW
bQ:
	ia = *(*int64)(unsafe.Add(a, uint32(bO+bM)))
	if ia&-8796093022208 != -1618481116086272 {
		fj = bO
		goto bR
	}
	oX = Fn2062(m, base.I32_wrap_i64(ia))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(y)+16)) = base.F64_convert_i32_u(oX)
	ib = 72
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = ib
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = ib
	te = *(*int64)(unsafe.Add(a, uint32(y)+16))
	*(*int64)(unsafe.Add(a, uint32(y))) = te
	Fn2059(m, bK, bN, y)
	a = m.M
	oY = *(*int32)(unsafe.Add(a, _consts[0]))
	fj = oY
bR:
	fk = bN + 1
	if K != fk {
		bM = bM + 8
		bN = fk
		bO = fj
		goto bQ
	}
bP:
	m.G0 = y + 32
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = base.F64_convert_i32_u(bK)
	ic = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = ic
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = ic
	tf = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = tf
	tg = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = tg
	th = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = th
	Fn994(m, b+4992, b+1648, 1064016, b+1632)
	a = m.M
	oZ = m.ExcPending
	if oZ != 0 {
		goto a
	}
bS:
	id = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	if 33030144 <= uint32(b+4992) {
		goto K
	}
	o0 = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(o0-(b+4992)) < 131073 {
		goto K
	}
	Fn465(m, b+4992)
	a = m.M
	o1 = m.ExcPending
	if o1 != 0 {
		goto a
	}
K:
	fl = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	fm = int32(*(*uint16)(unsafe.Add(a, uint32(fl<<1)+uint32(_consts[2]))))
	bP = fl * 12
	aL = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[3])))
	o2 = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[4])))
	if uint32(o2) <= uint32(aL) {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[3]))) = aL + fm
	o3 = *(*int32)(unsafe.Add(a, _consts[5]))
	o4 = 37
	*(*uint8)(unsafe.Add(a, uint32(o3+int32(uint32(aL)>>4)))) = uint8(o4)
	r = aL
bU:
	o6 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(o6+r))) = c
	aM = r + 32
	fn = 0
bV:
	fo = 0
	o7 = *(*int32)(unsafe.Add(a, _consts[0]))
	fp = o7 + aM
	*(*uint8)(unsafe.Add(a, uint32(fp+-16))) = uint8(fo)
	ie = 0
	*(*int64)(unsafe.Add(a, uint32(fp+-24))) = ie
	o8 = *(*int32)(unsafe.Add(a, _consts[0]))
	fq = o8 + aM
	*(*uint8)(unsafe.Add(a, uint32(fq))) = uint8(fo)
	*(*int64)(unsafe.Add(a, uint32(fq+-8))) = ie
	fr = fn + 2
	if 2 != fr {
		aM = aM + 32
		fn = fr
		goto bV
	}
	o9 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(o9+r)+4)) = 2
	aN = h + r
	*(*uint8)(unsafe.Add(a, uint32(aN)+32)) = uint8(id)
	*(*float64)(unsafe.Add(a, uint32(aN)+24)) = jP
	if uint32(base.I32_wrap_i64(id)) < 3 {
		goto j
	}
	pa = 0
	fs = *(*int32)(unsafe.Add(a, _consts[6]))
	if fs == pa {
		goto j
	}
	if uint32(r) < uint32(fs) {
		goto bW
	}
	pb = *(*int32)(unsafe.Add(a, _consts[8]))
	ft = int32(uint32(r) >> 5)
	fu = pb + ft&134217472 + ft&224
	ti = *(*int64)(unsafe.Add(a, uint32(fu)))
	tj = *(*int64)(unsafe.Add(a, uint32(fu)+16))
	if ti&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(r)>>4)))%64))&(tj^-1) == 0 {
		goto j
	}
bW:
	pc = *(*int32)(unsafe.Add(a, _consts[7]))
	pd = 1
	*(*uint8)(unsafe.Add(a, uint32(pc+int32(uint32(r)>>9)))) = uint8(pd)
j:
	fv = 0
	*(*uint8)(unsafe.Add(a, uint32(aN)+16)) = uint8(fv)
	*(*int64)(unsafe.Add(a, uint32(aN)+8)) = 0
	fw = Fn1963(m, fv, 6)
	a = m.M
	pe = *(*int32)(unsafe.Add(a, _consts[0]))
	fx = fw + pe
	*(*int32)(unsafe.Add(a, uint32(fx)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(fx))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = base.F64_convert_i32_u(fw)
	fy = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	fz = int32(*(*uint16)(unsafe.Add(a, uint32(fy<<1)+uint32(_consts[2]))))
	bQ = fy * 12
	aO = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[3])))
	pf = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[4])))
	if uint32(pf) <= uint32(aO) {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[3]))) = aO + fz
	pg = *(*int32)(unsafe.Add(a, _consts[5]))
	ph = 72
	*(*uint8)(unsafe.Add(a, uint32(pg+int32(uint32(aO)>>4)))) = uint8(ph)
	L = aO
bY:
	pj = 0
	fA = *(*int32)(unsafe.Add(a, _consts[0]))
	aP = fA + L
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = pj
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = 4
	fB = L + 16
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = fB
	*(*int32)(unsafe.Add(a, uint32(aP))) = 0
	base.MemoryFill(m, fA+fB, int32(0), int32(32))
	fC = 0
	*(*int32)(unsafe.Add(a, uint32(h+L))) = fC
	*(*float64)(unsafe.Add(a, uint32(d)+200)) = base.F64_convert_i32_u(L)
	pk = 72
	*(*uint8)(unsafe.Add(a, uint32(d)+208)) = uint8(pk)
	fD = *(*int32)(unsafe.Add(a, _consts[6]))
	if fD == fC {
		goto L
	}
	if uint32(c) < uint32(fD) {
		goto bZ
	}
	pl = *(*int32)(unsafe.Add(a, _consts[8]))
	fE = int32(uint32(c) >> 5)
	fF = pl + fE&134217472 + fE&224
	tk = *(*int64)(unsafe.Add(a, uint32(fF)))
	tl = *(*int64)(unsafe.Add(a, uint32(fF)+16))
	if tk&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(tl^-1) == 0 {
		goto L
	}
bZ:
	pm = *(*int32)(unsafe.Add(a, _consts[7]))
	pn = 1
	*(*uint8)(unsafe.Add(a, uint32(pm+int32(uint32(c)>>9)))) = uint8(pn)
L:
	fG = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	fH = int32(*(*uint16)(unsafe.Add(a, uint32(fG<<1)+uint32(_consts[2]))))
	bR = fG * 12
	aQ = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[3])))
	po = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[4])))
	if uint32(po) <= uint32(aQ) {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[3]))) = aQ + fH
	pp = *(*int32)(unsafe.Add(a, _consts[5]))
	pq = 72
	*(*uint8)(unsafe.Add(a, uint32(pp+int32(uint32(aQ)>>4)))) = uint8(pq)
	N = aQ
b1:
	ps = 0
	fI = *(*int32)(unsafe.Add(a, _consts[0]))
	aR = fI + N
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = ps
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = 4
	fJ = N + 16
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = fJ
	*(*int32)(unsafe.Add(a, uint32(aR))) = 0
	base.MemoryFill(m, fI+fJ, int32(0), int32(32))
	fK = 0
	*(*int32)(unsafe.Add(a, uint32(h+N))) = fK
	*(*float64)(unsafe.Add(a, uint32(d)+232)) = base.F64_convert_i32_u(N)
	pt = 72
	*(*uint8)(unsafe.Add(a, uint32(d)+240)) = uint8(pt)
	fL = *(*int32)(unsafe.Add(a, _consts[6]))
	if fL == fK {
		goto M
	}
	if uint32(c) < uint32(fL) {
		goto b2
	}
	pu = *(*int32)(unsafe.Add(a, _consts[8]))
	fM = int32(uint32(c) >> 5)
	fN = pu + fM&134217472 + fM&224
	tm = *(*int64)(unsafe.Add(a, uint32(fN)))
	tn = *(*int64)(unsafe.Add(a, uint32(fN)+16))
	if tm&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(tn^-1) == 0 {
		goto M
	}
b2:
	pv = *(*int32)(unsafe.Add(a, _consts[7]))
	pw = 1
	*(*uint8)(unsafe.Add(a, uint32(pv+int32(uint32(c)>>9)))) = uint8(pw)
M:
	px = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+224)) = uint8(px)
	*(*int64)(unsafe.Add(a, uint32(d)+216)) = 0
	py = 0
	fO = Fn1963(m, py, 6)
	a = m.M
	pz = *(*int32)(unsafe.Add(a, _consts[0]))
	fP = fO + pz
	*(*int32)(unsafe.Add(a, uint32(fP)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(fP))) = e + 370
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = base.F64_convert_i32_u(fO)
	ig = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = ig
	ih = 4680089385570402304
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = ih
	ii = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = ii
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = ih
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = ii
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ig
	to = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = to
	Fn126(m, b+4992, b+1616, b+1600)
	a = m.M
	pA = m.ExcPending
	if pA != 0 {
		goto a
	}
	pB = 0
	fQ = Fn1963(m, pB, 6)
	a = m.M
	pC = *(*int32)(unsafe.Add(a, _consts[0]))
	fR = fQ + pC
	*(*int32)(unsafe.Add(a, uint32(fR)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(fR))) = e + 372
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = base.F64_convert_i32_u(fQ)
	ij = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = ij
	ik = 4682117434767835136
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = ik
	il = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = il
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = ik
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = il
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ij
	tp = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = tp
	Fn126(m, b+4992, b+1584, b+1568)
	a = m.M
	pD = m.ExcPending
	if pD != 0 {
		goto a
	}
	fS = e + 373
	pE = 0
	pF = Fn1963(m, pE, 6)
	a = m.M
	pG = *(*int32)(unsafe.Add(a, _consts[0]))
	fT = pF + pG
	*(*int32)(unsafe.Add(a, uint32(fT)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(fT))) = fS
	pH = 0
	fU = Fn1963(m, pH, 6)
	a = m.M
	pI = *(*int32)(unsafe.Add(a, _consts[0]))
	fV = fU + pI
	*(*int32)(unsafe.Add(a, uint32(fV)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(fV))) = fS
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = base.F64_convert_i32_u(fU)
	im = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = im
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = im
	tq = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = tq
	Fn2092(m, b+2928, b+1552, 328, 1244952)
	a = m.M
	pJ = m.ExcPending
	if pJ != 0 {
		goto a
	}
	in = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = in
	io = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = io
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = io
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = in
	tr = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = tr
	ts = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ts
	tt = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = tt
	tu = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = tu
	Fn715(m, b+4992, b+1536, b+1520, b+1504, 0)
	a = m.M
	pK = m.ExcPending
	if pK != 0 {
		goto a
	}
	ip = 4680081688989007872
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = ip
	iq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = iq
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = ip
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = iq
	tv = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = tv
	tw = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = tw
	Fn126(m, b+4992, b+1488, b+1472)
	a = m.M
	pL = m.ExcPending
	if pL != 0 {
		goto a
	}
	fW = e + 411
	fX = 0
	pM = Fn1963(m, fX, 6)
	a = m.M
	pN = *(*int32)(unsafe.Add(a, _consts[0]))
	fY = pM + pN
	*(*int32)(unsafe.Add(a, uint32(fY)+4)) = fX
	*(*int32)(unsafe.Add(a, uint32(fY))) = fW
	fZ = 0
	f0 = Fn1963(m, fZ, 6)
	a = m.M
	pO = *(*int32)(unsafe.Add(a, _consts[0]))
	f1 = f0 + pO
	*(*int32)(unsafe.Add(a, uint32(f1)+4)) = fZ
	*(*int32)(unsafe.Add(a, uint32(f1))) = fW
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = base.F64_convert_i32_u(f0)
	ir = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = ir
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ir
	tx = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = tx
	Fn2092(m, b+4992, b+1456, 328, 1245024)
	a = m.M
	pP = m.ExcPending
	if pP != 0 {
		goto a
	}
	is = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = it
	iu = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = iu
	iv = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = iv
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = iu
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = iv
	ty = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ty
	tz = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = tz
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = it
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = is
	Fn715(m, b+4992, b+1440, b+1424, b+1408, 0)
	a = m.M
	pQ = m.ExcPending
	if pQ != 0 {
		goto a
	}
	f2 = 0
	f3 = Fn1963(m, f2, 6)
	a = m.M
	pR = *(*int32)(unsafe.Add(a, _consts[0]))
	f4 = f3 + pR
	*(*int32)(unsafe.Add(a, uint32(f4)+4)) = f2
	*(*int32)(unsafe.Add(a, uint32(f4))) = e + 376
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = base.F64_convert_i32_u(f3)
	iw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = iw
	ix = 4680662780884287488
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = ix
	iy = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = iy
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = ix
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = iw
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = iy
	tA = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = tA
	tB = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = tB
	tC = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = tC
	Fn1026(m, b+4992, b+1392, b+1376, b+1360)
	a = m.M
	pS = m.ExcPending
	if pS != 0 {
		goto a
	}
	iz = 4680090485082030080
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = iz
	iA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = iA
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = iz
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = iA
	tD = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = tD
	tE = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = tE
	Fn126(m, b+4992, b+1344, b+1328)
	a = m.M
	pT = m.ExcPending
	if pT != 0 {
		goto a
	}
	f5 = e + 377
	f6 = 0
	pU = Fn1963(m, f6, 6)
	a = m.M
	pV = *(*int32)(unsafe.Add(a, _consts[0]))
	f7 = pU + pV
	*(*int32)(unsafe.Add(a, uint32(f7)+4)) = f6
	*(*int32)(unsafe.Add(a, uint32(f7))) = f5
	f8 = 0
	f9 = Fn1963(m, f8, 6)
	a = m.M
	pW = *(*int32)(unsafe.Add(a, _consts[0]))
	ga = f9 + pW
	*(*int32)(unsafe.Add(a, uint32(ga)+4)) = f8
	*(*int32)(unsafe.Add(a, uint32(ga))) = f5
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = base.F64_convert_i32_u(f9)
	iB = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = iB
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = iB
	tF = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = tF
	Fn2092(m, b+4992, b+1312, 328, 1245168)
	a = m.M
	pX = m.ExcPending
	if pX != 0 {
		goto a
	}
	iC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = iD
	iE = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = iE
	iF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = iF
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = iE
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = iF
	tG = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = tG
	tH = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = tH
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = iD
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = iC
	Fn715(m, b+4992, b+1296, b+1280, b+1264, 0)
	a = m.M
	pY = m.ExcPending
	if pY != 0 {
		goto a
	}
	iG = 4682033871884124160
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = iG
	iH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = iH
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = iG
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = iH
	tI = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = tI
	tJ = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = tJ
	Fn126(m, b+4992, b+1248, b+1232)
	a = m.M
	pZ = m.ExcPending
	if pZ != 0 {
		goto a
	}
	gb = e + 378
	gc = 0
	p0 = Fn1963(m, gc, 6)
	a = m.M
	p1 = *(*int32)(unsafe.Add(a, _consts[0]))
	gd = p0 + p1
	*(*int32)(unsafe.Add(a, uint32(gd)+4)) = gc
	*(*int32)(unsafe.Add(a, uint32(gd))) = gb
	ge = 0
	gf = Fn1963(m, ge, 6)
	a = m.M
	p2 = *(*int32)(unsafe.Add(a, _consts[0]))
	gg = gf + p2
	*(*int32)(unsafe.Add(a, uint32(gg)+4)) = ge
	*(*int32)(unsafe.Add(a, uint32(gg))) = gb
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = base.F64_convert_i32_u(gf)
	iI = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = iI
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = iI
	tK = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = tK
	Fn2092(m, b+4992, b+1216, 328, 1245816)
	a = m.M
	p3 = m.ExcPending
	if p3 != 0 {
		goto a
	}
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = iK
	iL = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = iL
	iM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = iM
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = iL
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = iM
	tL = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = tL
	tM = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = tM
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = iK
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = iJ
	Fn715(m, b+4992, b+1200, b+1184, b+1168, 0)
	a = m.M
	p4 = m.ExcPending
	if p4 != 0 {
		goto a
	}
	iN = 4682058061139935232
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = iN
	iO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = iO
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = iN
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = iO
	tN = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = tN
	tO = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = tO
	Fn126(m, b+4992, b+1152, b+1136)
	a = m.M
	p5 = m.ExcPending
	if p5 != 0 {
		goto a
	}
	p6 = 0
	gh = Fn1963(m, p6, 6)
	a = m.M
	p7 = *(*int32)(unsafe.Add(a, _consts[0]))
	gi = gh + p7
	*(*int32)(unsafe.Add(a, uint32(gi)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(gi))) = e + 382
	p8 = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+336)) = uint8(p8)
	*(*float64)(unsafe.Add(a, uint32(d)+328)) = base.F64_convert_i32_u(gh)
	p9 = 0
	gj = *(*int32)(unsafe.Add(a, _consts[6]))
	if gj == p9 {
		goto N
	}
	if uint32(c) < uint32(gj) {
		goto b3
	}
	qa = *(*int32)(unsafe.Add(a, _consts[8]))
	gk = int32(uint32(c) >> 5)
	gl = qa + gk&134217472 + gk&224
	tP = *(*int64)(unsafe.Add(a, uint32(gl)))
	tQ = *(*int64)(unsafe.Add(a, uint32(gl)+16))
	if tP&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(tQ^-1) == 0 {
		goto N
	}
b3:
	qb = *(*int32)(unsafe.Add(a, _consts[7]))
	qc = 1
	*(*uint8)(unsafe.Add(a, uint32(qb+int32(uint32(c)>>9)))) = uint8(qc)
N:
	aX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aX
	tR = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = tR
	tS = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = tS
	Fn1302(m, b+4992, b+1120, b+1104)
	a = m.M
	qd = m.ExcPending
	if qd != 0 {
		goto a
	}
	iP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = iQ
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = iQ
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = iP
	Fn127(m, b+4992, c, b+1088, b+1072, b+1056)
	a = m.M
	qe = m.ExcPending
	if qe != 0 {
		goto a
	}
	vF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	iR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*uint8)(unsafe.Add(a, uint32(d)+320)) = uint8(iR)
	*(*float64)(unsafe.Add(a, uint32(d)+312)) = vF
	if uint32(base.I32_wrap_i64(iR)) < 3 {
		goto k
	}
	qf = 0
	gm = *(*int32)(unsafe.Add(a, _consts[6]))
	if gm == qf {
		goto k
	}
	if uint32(c) < uint32(gm) {
		goto b4
	}
	qg = *(*int32)(unsafe.Add(a, _consts[8]))
	gn = int32(uint32(c) >> 5)
	gp = qg + gn&134217472 + gn&224
	tT = *(*int64)(unsafe.Add(a, uint32(gp)))
	tU = *(*int64)(unsafe.Add(a, uint32(gp)+16))
	if tT&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(tU^-1) == 0 {
		goto k
	}
b4:
	qh = *(*int32)(unsafe.Add(a, _consts[7]))
	qi = 1
	*(*uint8)(unsafe.Add(a, uint32(qh+int32(uint32(c)>>9)))) = uint8(qi)
k:
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = aY
	tV = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = tV
	tW = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = tW
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aY
	Fn1302(m, b+4992, b+1040, b+1024)
	a = m.M
	qj = m.ExcPending
	if qj != 0 {
		goto a
	}
	iS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = iT
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = iT
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = iS
	Fn127(m, b+2784, c, b+1008, b+992, b+976)
	a = m.M
	qk = m.ExcPending
	if qk != 0 {
		goto a
	}
	vG = *(*float64)(unsafe.Add(a, uint32(b)+2784))
	*(*float64)(unsafe.Add(a, uint32(d)+248)) = vG
	iU = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*uint8)(unsafe.Add(a, uint32(d)+256)) = uint8(iU)
	if uint32(base.I32_wrap_i64(iU)) < 3 {
		goto l
	}
	ql = 0
	gq = *(*int32)(unsafe.Add(a, _consts[6]))
	if gq == ql {
		goto l
	}
	if uint32(c) < uint32(gq) {
		goto b5
	}
	qm = *(*int32)(unsafe.Add(a, _consts[8]))
	gr = int32(uint32(c) >> 5)
	gs = qm + gr&134217472 + gr&224
	tX = *(*int64)(unsafe.Add(a, uint32(gs)))
	tY = *(*int64)(unsafe.Add(a, uint32(gs)+16))
	if tX&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(tY^-1) == 0 {
		goto l
	}
b5:
	qn = *(*int32)(unsafe.Add(a, _consts[7]))
	qo = 1
	*(*uint8)(unsafe.Add(a, uint32(qn+int32(uint32(c)>>9)))) = uint8(qo)
l:
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = aZ
	tZ = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = tZ
	t0 = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = t0
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aZ
	Fn1302(m, b+4992, b+960, b+944)
	a = m.M
	qp = m.ExcPending
	if qp != 0 {
		goto a
	}
	iV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = iW
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = iW
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = iV
	Fn127(m, b+4992, c, b+928, b+912, b+896)
	a = m.M
	qq = m.ExcPending
	if qq != 0 {
		goto a
	}
	vH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	iX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*uint8)(unsafe.Add(a, uint32(d)+272)) = uint8(iX)
	*(*float64)(unsafe.Add(a, uint32(d)+264)) = vH
	if uint32(base.I32_wrap_i64(iX)) < 3 {
		goto m
	}
	qr = 0
	gt = *(*int32)(unsafe.Add(a, _consts[6]))
	if gt == qr {
		goto m
	}
	if uint32(c) < uint32(gt) {
		goto b6
	}
	qs = *(*int32)(unsafe.Add(a, _consts[8]))
	gu = int32(uint32(c) >> 5)
	gv = qs + gu&134217472 + gu&224
	t1 = *(*int64)(unsafe.Add(a, uint32(gv)))
	t2 = *(*int64)(unsafe.Add(a, uint32(gv)+16))
	if t1&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(t2^-1) == 0 {
		goto m
	}
b6:
	qt = *(*int32)(unsafe.Add(a, _consts[7]))
	qu = 1
	*(*uint8)(unsafe.Add(a, uint32(qt+int32(uint32(c)>>9)))) = uint8(qu)
m:
	gw = 0
	gx = Fn1963(m, gw, 6)
	a = m.M
	qv = *(*int32)(unsafe.Add(a, _consts[0]))
	gy = gx + qv
	*(*int32)(unsafe.Add(a, uint32(gy)+4)) = gw
	*(*int32)(unsafe.Add(a, uint32(gy))) = e + 413
	jQ = base.F64_convert_i32_u(gx)
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = jQ
	iY = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = iY
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = iY
	t3 = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = t3
	Fn2092(m, b+4992, b+880, 328, 1246104)
	a = m.M
	qw = m.ExcPending
	if qw != 0 {
		goto a
	}
	t4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = t4
	t5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = t5
	t6 = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = t6
	t7 = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = t7
	Fn2092(m, b+4992, b+864, 74288, 1246176)
	a = m.M
	qx = m.ExcPending
	if qx != 0 {
		goto a
	}
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = iZ
	t8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = t8
	if base.I32_wrap_i64(iZ) != 7 {
		goto O
	}
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	if 1 < uint64(i0+-1) {
		goto b7
	}
	jR = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	jS = float64(0)
	if base.F64_gt(jR, jS)|base.F64_lt(jR, jS) != 1 {
		goto n
	}
O:
	ud = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ud
	ue = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ue
	O = b + 2208
	bT = b + 832
	qC = m.G0
	i = qC - 48
	m.G0 = i
	gz = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	if gz == 6 {
		goto b8
	}
	if gz != 33 {
		goto b9
	}
	qD = 0
	gA = *(*int32)(unsafe.Add(a, _consts[0]))
	vI = *(*float64)(unsafe.Add(a, uint32(bT)))
	bU = gA + base.I32_trunc_sat_f64_u(vI)
	qE = *(*int32)(unsafe.Add(a, uint32(bU)))
	if qE == qD {
		goto ca
	}
	qF = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	if qF != 0 {
		goto cb
	}
ca:
	i3 = 0
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = i3
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = i3
b:
	i5 = *(*int64)(unsafe.Add(a, uint32(i)+40))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = i6
	*(*int64)(unsafe.Add(a, uint32(i))) = i6
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = i5
	Fn1031(m, O, i)
	a = m.M
P:
	m.G0 = i + 48
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	if 1 < uint64(i7+-1) {
		goto cc
	}
	jV = *(*float64)(unsafe.Add(a, uint32(b)+2208))
	jW = float64(0)
	if base.F64_gt(jV, jW)|base.F64_lt(jV, jW) == 1 {
		goto Q
	}
R:
	Fn1983(m, 42, 107920)
	a = m.M
	r2 = m.ExcPending
	if r2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
Y:
	ka = Fn1985(m, b5, 37)
	a = m.M
	c = ka
	goto Z
ai:
	kZ = Fn1985(m, cD, 7)
	a = m.M
	S = kZ
	goto aj
ak:
	cG = cE
	goto al
am:
	*(*uint16)(unsafe.Add(a, uint32(U)+6)) = uint16(cH)
	goto ar
as:
	li = Fn1985(m, cM, 37)
	a = m.M
	k = li
	goto at
ax:
	lD = Fn1985(m, c4, 7)
	a = m.M
	Z = lD
	goto ay
az:
	c7 = c5
	goto aA
aB:
	*(*uint16)(unsafe.Add(a, uint32(ab)+6)) = uint16(c8)
	goto aG
aH:
	lW = Fn1985(m, dd, 37)
	a = m.M
	l = lW
	goto aI
aM:
	mi = Fn1985(m, dv, 7)
	a = m.M
	ag = mi
	goto aN
aO:
	dy = dw
	goto aP
aQ:
	*(*uint16)(unsafe.Add(a, uint32(ai)+6)) = uint16(dz)
	goto aV
aW:
	mB = Fn1985(m, dE, 37)
	a = m.M
	n = mB
	goto aX
a1:
	mW = Fn1985(m, dW, 7)
	a = m.M
	an = mW
	goto a2
a3:
	dZ = dX
	goto a4
a5:
	*(*uint16)(unsafe.Add(a, uint32(ap)+6)) = uint16(d0)
	goto ba
bb:
	nf = Fn1985(m, d5, 37)
	a = m.M
	o = nf
	goto bc
bg:
	nA = Fn1985(m, en, 7)
	a = m.M
	au = nA
	goto bh
bi:
	eq = eo
	goto bj
bk:
	*(*uint16)(unsafe.Add(a, uint32(aw)+6)) = uint16(er)
	goto bp
bq:
	nT = Fn1985(m, ew, 37)
	a = m.M
	p = nT
	goto br
bu:
	n8 = Fn1985(m, eM, 7)
	a = m.M
	aB = n8
	goto bv
bw:
	eP = eN
	goto bx
by:
	*(*uint16)(unsafe.Add(a, uint32(aD)+6)) = uint16(eQ)
	goto bD
bE:
	or = Fn1985(m, eV, 37)
	a = m.M
	q = or
	goto bF
bJ:
	oM = Fn1985(m, fd, 7)
	a = m.M
	aI = oM
	goto bK
bL:
	fg = fe
	goto bM
bN:
	*(*uint16)(unsafe.Add(a, uint32(aK)+6)) = uint16(fh)
	goto bS
bT:
	o5 = Fn1985(m, fm, 37)
	a = m.M
	r = o5
	goto bU
bX:
	pi = Fn1985(m, fz, 72)
	a = m.M
	L = pi
	goto bY
b0:
	pr = Fn1985(m, fH, 72)
	a = m.M
	N = pr
	goto b1
o:
	Fn1983(m, 42, 107976)
	a = m.M
	r1 = m.ExcPending
	if r1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	i9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = i9
	ja = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = ja
	uv = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = uv
	uw = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = uw
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ja
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = i9
	ux = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ux
	uy = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = uy
	Fn715(m, b+4992, b+656, b+640, b+624, 0)
	a = m.M
	qT = m.ExcPending
	if qT != 0 {
		goto a
	}
	gD = 0
	gE = Fn1963(m, gD, 6)
	a = m.M
	qU = *(*int32)(unsafe.Add(a, _consts[0]))
	gF = gE + qU
	*(*int32)(unsafe.Add(a, uint32(gF)+4)) = gD
	*(*int32)(unsafe.Add(a, uint32(gF))) = e + 383
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = base.F64_convert_i32_u(gE)
	jb = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = jb
	jc = 4682160315721318400
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = jc
	jd = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = jd
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = jc
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = jb
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = jd
	uz = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = uz
	uA = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = uA
	uB = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = uB
	Fn1026(m, b+4992, b+608, b+592, b+576)
	a = m.M
	qV = m.ExcPending
	if qV != 0 {
		goto a
	}
	gG = 0
	gH = Fn1963(m, gG, 6)
	a = m.M
	qW = *(*int32)(unsafe.Add(a, _consts[0]))
	gI = gH + qW
	*(*int32)(unsafe.Add(a, uint32(gI)+4)) = gG
	*(*int32)(unsafe.Add(a, uint32(gI))) = e + 384
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = base.F64_convert_i32_u(gH)
	je = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = je
	jf = 4679896421279727616
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = jf
	jg = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = jg
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = jf
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = je
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = jg
	uC = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = uC
	uD = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = uD
	uE = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = uE
	Fn1026(m, b+4992, b+560, b+544, b+528)
	a = m.M
	qX = m.ExcPending
	if qX != 0 {
		goto a
	}
	qY = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+304)) = uint8(qY)
	*(*float64)(unsafe.Add(a, uint32(d)+296)) = jQ
	qZ = 0
	gJ = *(*int32)(unsafe.Add(a, _consts[6]))
	if gJ == qZ {
		goto T
	}
	if uint32(c) < uint32(gJ) {
		goto cd
	}
	q0 = *(*int32)(unsafe.Add(a, _consts[8]))
	gK = int32(uint32(c) >> 5)
	gL = q0 + gK&134217472 + gK&224
	uF = *(*int64)(unsafe.Add(a, uint32(gL)))
	uG = *(*int64)(unsafe.Add(a, uint32(gL)+16))
	if uF&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(uG^-1) == 0 {
		goto T
	}
cd:
	q1 = *(*int32)(unsafe.Add(a, _consts[7]))
	q2 = 1
	*(*uint8)(unsafe.Add(a, uint32(q1+int32(uint32(c)>>9)))) = uint8(q2)
T:
	q3 = 0
	gM = Fn1963(m, q3, 6)
	a = m.M
	q4 = *(*int32)(unsafe.Add(a, _consts[0]))
	gN = gM + q4
	*(*int32)(unsafe.Add(a, uint32(gN)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(gN))) = e + 385
	q5 = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+288)) = uint8(q5)
	*(*float64)(unsafe.Add(a, uint32(d)+280)) = base.F64_convert_i32_u(gM)
	q6 = 0
	gO = *(*int32)(unsafe.Add(a, _consts[6]))
	if gO == q6 {
		goto U
	}
	if uint32(c) < uint32(gO) {
		goto ce
	}
	q7 = *(*int32)(unsafe.Add(a, _consts[8]))
	gP = int32(uint32(c) >> 5)
	gQ = q7 + gP&134217472 + gP&224
	uH = *(*int64)(unsafe.Add(a, uint32(gQ)))
	uI = *(*int64)(unsafe.Add(a, uint32(gQ)+16))
	if uH&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(uI^-1) == 0 {
		goto U
	}
ce:
	q8 = *(*int32)(unsafe.Add(a, _consts[7]))
	q9 = 1
	*(*uint8)(unsafe.Add(a, uint32(q8+int32(uint32(c)>>9)))) = uint8(q9)
U:
	uJ = *(*int64)(unsafe.Add(a, _consts[29]))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = uJ
	ra = 0
	uK = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = uK
	gR = Fn1963(m, ra, 6)
	a = m.M
	rb = *(*int32)(unsafe.Add(a, _consts[0]))
	gS = gR + rb
	*(*int32)(unsafe.Add(a, uint32(gS)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(gS))) = e + 386
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = base.F64_convert_i32_u(gR)
	rc = *(*int32)(unsafe.Add(a, uint32(b)+2936))
	if rc == 0 {
		goto cf
	}
	uL = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = uL
	uM = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = uM
	uN = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = uN
	uO = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = uO
	Fn718(m, b+4992, b+512, 108256, b+496, 1247184, 1)
	a = m.M
	rd = m.ExcPending
	if rd != 0 {
		goto a
	}
	uP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = uP
	uQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = uQ
	re = 21
	gT = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	gU = int32(*(*uint16)(unsafe.Add(a, uint32(gT<<1)+uint32(_consts[2]))))
	bX = gT * 12
	aV = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[3])))
	rf = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[4])))
	if uint32(rf) <= uint32(aV) {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[3]))) = aV + gU
	rg = *(*int32)(unsafe.Add(a, _consts[5]))
	rh = 72
	*(*uint8)(unsafe.Add(a, uint32(rg+int32(uint32(aV)>>4)))) = uint8(rh)
	g = aV
ch:
	gV = 0
	rj = *(*int32)(unsafe.Add(a, _consts[0]))
	aW = rj + g
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = gV
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = re
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = g + 16
	*(*int32)(unsafe.Add(a, uint32(aW))) = gV
	gW = 0
	gX = Fn1963(m, gW, 6)
	a = m.M
	rk = *(*int32)(unsafe.Add(a, _consts[0]))
	gY = gX + rk
	*(*int32)(unsafe.Add(a, uint32(gY)+4)) = gW
	*(*int32)(unsafe.Add(a, uint32(gY))) = e + 387
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = base.F64_convert_i32_u(gX)
	jh = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = jh
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = jh
	uR = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = uR
	gZ = 0
	Fn2059(m, g, gZ, b+480)
	a = m.M
	g0 = Fn1963(m, gZ, 6)
	a = m.M
	rl = *(*int32)(unsafe.Add(a, _consts[0]))
	g1 = g0 + rl
	*(*int32)(unsafe.Add(a, uint32(g1)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(g1))) = e + 388
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = base.F64_convert_i32_u(g0)
	ji = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = ji
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ji
	uS = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = uS
	Fn2059(m, g, 1, b+464)
	a = m.M
	rm = 0
	g2 = Fn1963(m, rm, 6)
	a = m.M
	rn = *(*int32)(unsafe.Add(a, _consts[0]))
	g3 = g2 + rn
	*(*int32)(unsafe.Add(a, uint32(g3)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(g3))) = e + 390
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = base.F64_convert_i32_u(g2)
	jj = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = jj
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = jj
	uT = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = uT
	Fn2059(m, g, 2, b+448)
	a = m.M
	ro = 0
	g4 = Fn1963(m, ro, 6)
	a = m.M
	rp = *(*int32)(unsafe.Add(a, _consts[0]))
	g5 = g4 + rp
	*(*int32)(unsafe.Add(a, uint32(g5)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(g5))) = e + 391
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = base.F64_convert_i32_u(g4)
	jk = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = jk
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = jk
	uU = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = uU
	Fn2059(m, g, 3, b+432)
	a = m.M
	uV = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = uV
	uW = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = uW
	Fn2092(m, b+4992, b+416, 75656, 1247688)
	a = m.M
	rq = m.ExcPending
	if rq != 0 {
		goto a
	}
	jl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = jm
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = jm
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = jl
	Fn2059(m, g, 4, b+400)
	a = m.M
	uX = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = uX
	uY = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = uY
	Fn2092(m, b+4992, b+384, 75528, 1247760)
	a = m.M
	rr = m.ExcPending
	if rr != 0 {
		goto a
	}
	jn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = jo
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = jo
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = jn
	Fn2059(m, g, 5, b+368)
	a = m.M
	uZ = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = uZ
	u0 = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = u0
	Fn2092(m, b+4992, b+352, 75632, 1247832)
	a = m.M
	rs = m.ExcPending
	if rs != 0 {
		goto a
	}
	jp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = jq
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = jq
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = jp
	Fn2059(m, g, 6, b+336)
	a = m.M
	u1 = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = u1
	u2 = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = u2
	Fn2092(m, b+2720, b+320, 75464, 1247904)
	a = m.M
	rt = m.ExcPending
	if rt != 0 {
		goto a
	}
	u3 = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = u3
	u4 = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = u4
	Fn2059(m, g, 7, b+304)
	a = m.M
	u5 = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = u5
	u6 = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = u6
	Fn2092(m, b+2704, b+288, 74744, 1247976)
	a = m.M
	ru = m.ExcPending
	if ru != 0 {
		goto a
	}
	u7 = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = u7
	u8 = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = u8
	Fn2059(m, g, 8, b+272)
	a = m.M
	u9 = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = u9
	va = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = va
	Fn2092(m, b+2688, b+256, 75568, 1248048)
	a = m.M
	rv = m.ExcPending
	if rv != 0 {
		goto a
	}
	vb = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = vb
	vc = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = vc
	Fn2059(m, g, 9, b+240)
	a = m.M
	rw = 0
	g6 = Fn1963(m, rw, 6)
	a = m.M
	rx = *(*int32)(unsafe.Add(a, _consts[0]))
	g7 = g6 + rx
	*(*int32)(unsafe.Add(a, uint32(g7)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(g7))) = e + 392
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = base.F64_convert_i32_u(g6)
	jr = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = jr
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = jr
	vd = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = vd
	Fn2059(m, g, 10, b+224)
	a = m.M
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a0
	Fn2059(m, g, 11, b+208)
	a = m.M
	g8 = 0
	g9 = Fn1963(m, g8, 6)
	a = m.M
	ry = *(*int32)(unsafe.Add(a, _consts[0]))
	ha = g9 + ry
	*(*int32)(unsafe.Add(a, uint32(ha)+4)) = g8
	*(*int32)(unsafe.Add(a, uint32(ha))) = e + 393
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = base.F64_convert_i32_u(g9)
	js = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = js
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = js
	ve = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ve
	Fn2059(m, g, 12, b+192)
	a = m.M
	hb = 0
	hc = Fn1963(m, hb, 6)
	a = m.M
	rz = *(*int32)(unsafe.Add(a, _consts[0]))
	hd = hc + rz
	*(*int32)(unsafe.Add(a, uint32(hd)+4)) = hb
	*(*int32)(unsafe.Add(a, uint32(hd))) = e + 395
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = base.F64_convert_i32_u(hc)
	jt = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = jt
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = jt
	vf = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = vf
	Fn2059(m, g, 13, b+176)
	a = m.M
	he = 0
	hf = Fn1963(m, he, 6)
	a = m.M
	rA = *(*int32)(unsafe.Add(a, _consts[0]))
	hg = hf + rA
	*(*int32)(unsafe.Add(a, uint32(hg)+4)) = he
	*(*int32)(unsafe.Add(a, uint32(hg))) = e + 396
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = base.F64_convert_i32_u(hf)
	ju = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = ju
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ju
	vg = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = vg
	Fn2059(m, g, 14, b+160)
	a = m.M
	rB = 0
	hh = Fn1963(m, rB, 6)
	a = m.M
	rC = *(*int32)(unsafe.Add(a, _consts[0]))
	hi = hh + rC
	*(*int32)(unsafe.Add(a, uint32(hi)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(hi))) = e + 397
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = base.F64_convert_i32_u(hh)
	jv = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = jv
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = jv
	vh = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = vh
	Fn2059(m, g, 15, b+144)
	a = m.M
	rD = 0
	hj = Fn1963(m, rD, 6)
	a = m.M
	rE = *(*int32)(unsafe.Add(a, _consts[0]))
	hk = hj + rE
	*(*int32)(unsafe.Add(a, uint32(hk)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(hk))) = e + 398
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = base.F64_convert_i32_u(hj)
	jw = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = jw
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = jw
	vi = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = vi
	Fn2059(m, g, 16, b+128)
	a = m.M
	rF = 0
	hl = Fn1963(m, rF, 6)
	a = m.M
	rG = *(*int32)(unsafe.Add(a, _consts[0]))
	hm = hl + rG
	*(*int32)(unsafe.Add(a, uint32(hm)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(hm))) = e + 399
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = base.F64_convert_i32_u(hl)
	jx = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = jx
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = jx
	vj = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = vj
	Fn2059(m, g, 17, b+112)
	a = m.M
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	Fn2059(m, g, 18, b+96)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	Fn2059(m, g, 19, b+80)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	Fn2059(m, g, 20, b+64)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2736)) = base.F64_convert_i32_u(g)
	rH = *(*int32)(unsafe.Add(a, _consts[29]))
	if rH == 0 {
		goto ci
	}
	vk = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = vk
	vl = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = vl
	vm = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = vm
	vn = *(*int64)(unsafe.Add(a, _consts[29]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = vn
	Fn718(m, b+4992, b+48, 108296, b+32, 1248480, 1)
	a = m.M
	rI = m.ExcPending
	if rI != 0 {
		goto a
	}
	vo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = vo
	vp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = vp
	hn = 0
	ho = Fn1963(m, hn, 6)
	a = m.M
	rJ = *(*int32)(unsafe.Add(a, _consts[0]))
	hp = ho + rJ
	*(*int32)(unsafe.Add(a, uint32(hp)+4)) = hn
	*(*int32)(unsafe.Add(a, uint32(hp))) = e + 400
	rK = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+352)) = uint8(rK)
	*(*float64)(unsafe.Add(a, uint32(d)+344)) = base.F64_convert_i32_u(ho)
	rL = 0
	hq = *(*int32)(unsafe.Add(a, _consts[6]))
	if hq == rL {
		goto V
	}
	if uint32(c) < uint32(hq) {
		goto cj
	}
	rM = *(*int32)(unsafe.Add(a, _consts[8]))
	hr = int32(uint32(c) >> 5)
	hs = rM + hr&134217472 + hr&224
	vq = *(*int64)(unsafe.Add(a, uint32(hs)))
	vr = *(*int64)(unsafe.Add(a, uint32(hs)+16))
	if vq&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(vr^-1) == 0 {
		goto V
	}
cj:
	rN = *(*int32)(unsafe.Add(a, _consts[7]))
	rO = 1
	*(*uint8)(unsafe.Add(a, uint32(rN+int32(uint32(c)>>9)))) = uint8(rO)
V:
	vs = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = vs
	vt = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = vt
	rP = 0
	ht = Fn1963(m, rP, 6)
	a = m.M
	rQ = *(*int32)(unsafe.Add(a, _consts[0]))
	hu = ht + rQ
	*(*int32)(unsafe.Add(a, uint32(hu)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(hu))) = e + 401
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = base.F64_convert_i32_u(ht)
	jy = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = jy
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = jy
	vu = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = vu
	vK = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	Fn2059(m, base.I32_trunc_sat_f64_u(vK), 19, b+16)
	a = m.M
	vv = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = vv
	vw = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = vw
	vx = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = vx
	vy = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = vy
	rR = 0
	hv = Fn1963(m, rR, 6)
	a = m.M
	rS = *(*int32)(unsafe.Add(a, _consts[0]))
	hw = hv + rS
	*(*int32)(unsafe.Add(a, uint32(hw)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(hw))) = e + 406
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = base.F64_convert_i32_u(hv)
	jz = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = jz
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = jz
	vz = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b))) = vz
	vL = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	Fn2059(m, base.I32_trunc_sat_f64_u(vL), 20, b)
	a = m.M
	vA = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = vA
	vB = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = vB
	hx = 0
	hy = Fn1963(m, hx, 6)
	a = m.M
	rT = *(*int32)(unsafe.Add(a, _consts[0]))
	hz = hy + rT
	*(*int32)(unsafe.Add(a, uint32(hz)+4)) = hx
	*(*int32)(unsafe.Add(a, uint32(hz))) = e + 409
	rU = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+368)) = uint8(rU)
	*(*float64)(unsafe.Add(a, uint32(d)+360)) = base.F64_convert_i32_u(hy)
	rV = 0
	hA = *(*int32)(unsafe.Add(a, _consts[6]))
	if hA == rV {
		goto W
	}
	if uint32(c) < uint32(hA) {
		goto ck
	}
	rW = *(*int32)(unsafe.Add(a, _consts[8]))
	hB = int32(uint32(c) >> 5)
	hC = rW + hB&134217472 + hB&224
	vC = *(*int64)(unsafe.Add(a, uint32(hC)))
	vD = *(*int64)(unsafe.Add(a, uint32(hC)+16))
	if vC&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(vD^-1) == 0 {
		goto W
	}
ck:
	rX = *(*int32)(unsafe.Add(a, _consts[7]))
	rY = 1
	*(*uint8)(unsafe.Add(a, uint32(rX+int32(uint32(c)>>9)))) = uint8(rY)
W:
	jA = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jA
	*(*int64)(unsafe.Add(a, uint32(l0))) = jA
	m.G0 = b + 7040
	return
n:
	i1 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = i1
	i2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = i2
	ub = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ub
	uc = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = uc
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = i2
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = i1
	Fn672(m, b+4992, b+688, b+672)
	a = m.M
	qB = m.ExcPending
	if qB != 0 {
		goto a
	}
	goto S
b7:
	if i0 == 0 {
		goto n
	}
	t9 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = t9
	ua = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ua
	bS = b + 848
	bY = *(*int64)(unsafe.Add(a, uint32(bS)+8))
	if bY != 1 {
		goto cl
	}
	jT = *(*float64)(unsafe.Add(a, uint32(bS)))
	jU = float64(0)
	aS = base.F64_gt(jT, jU) | base.F64_lt(jT, jU)
p:
	if aS != 0 {
		goto O
	}
	goto n
cl:
	b1 = *(*float64)(unsafe.Add(a, uint32(bS)))
	if bY&-129 == 67 {
		qy = 0
		qz = *(*int32)(unsafe.Add(a, _consts[0]))
		qA = *(*int32)(unsafe.Add(a, uint32(qz+base.I32_trunc_sat_f64_u(b1))))
		aS = base.B2i32(qA != qy)
		goto p
	}
	if bY == 4 {
		aS = base.F64_ne(b1, float64(0))
		goto p
	}
	aS = base.B2i32(base.I32_trunc_sat_f64_u(b1) != 0)
	goto p
b8:
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = 2
	qH = *(*int32)(unsafe.Add(a, _consts[0]))
	vJ = *(*float64)(unsafe.Add(a, uint32(bT)))
	qI = *(*int32)(unsafe.Add(a, uint32(qH+base.I32_trunc_sat_f64_u(vJ))))
	qJ = int32(*(*uint8)(unsafe.Add(a, uint32(qI)+uint32(_consts[32]))))
	*(*float64)(unsafe.Add(a, uint32(O))) = base.F64_convert_i32_u(int32(uint32(qJ)>>4) & 1)
	goto P
b9:
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(O))) = 0
	goto P
cb:
	qG = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	D = *(*int64)(unsafe.Add(a, uint32(gA+qG)))
	if D == 0 {
		i4 = 0
		*(*int64)(unsafe.Add(a, uint32(i)+40)) = i4
		*(*int64)(unsafe.Add(a, uint32(i)+32)) = i4
		goto b
	}
	if !(18444492273895866367 < uint64(D)) {
		*(*int64)(unsafe.Add(a, uint32(i)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(i)+32)) = D
		goto b
	}
	if D&4398046511104 != 0 {
		Fn1964(m, i+32, D)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = int64(uint64(D)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(D))
	goto b
Q:
	uh = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = uh
	ui = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ui
	Fn2092(m, b+2752, b+800, 328, 1246248)
	a = m.M
	qN = m.ExcPending
	if qN != 0 {
		goto a
	}
	uj = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = uj
	uk = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = uk
	gB = b + 2192
	*(*int64)(unsafe.Add(a, uint32(gB)+8)) = 2
	gC = *(*int32)(unsafe.Add(a, uint32(b+784)+8))
	*(*float64)(unsafe.Add(a, uint32(gB))) = base.F64_convert_i32_u(base.B2i32(5 < gC) & base.B2i32(gC&-129 != 67))
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	if 1 < uint64(i8+-1) {
		goto cm
	}
	jZ = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	j0 = float64(0)
	if base.F64_gt(jZ, j0)|base.F64_lt(jZ, j0) == 1 {
		goto X
	}
	goto o
cc:
	if i7 == 0 {
		goto R
	}
	uf = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = uf
	ug = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ug
	bV = b + 816
	bZ = *(*int64)(unsafe.Add(a, uint32(bV)+8))
	if bZ != 1 {
		goto cn
	}
	jX = *(*float64)(unsafe.Add(a, uint32(bV)))
	jY = float64(0)
	aT = base.F64_gt(jX, jY) | base.F64_lt(jX, jY)
q:
	if aT == 0 {
		goto R
	}
	goto Q
cn:
	b2 = *(*float64)(unsafe.Add(a, uint32(bV)))
	if bZ&-129 == 67 {
		qK = 0
		qL = *(*int32)(unsafe.Add(a, _consts[0]))
		qM = *(*int32)(unsafe.Add(a, uint32(qL+base.I32_trunc_sat_f64_u(b2))))
		aT = base.B2i32(qM != qK)
		goto q
	}
	if bZ == 4 {
		aT = base.F64_ne(b2, float64(0))
		goto q
	}
	aT = base.B2i32(base.I32_trunc_sat_f64_u(b2) != 0)
	goto q
X:
	un = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = un
	uo = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = uo
	up = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = up
	uq = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = uq
	Fn672(m, b+4992, b+752, b+736)
	a = m.M
	qR = m.ExcPending
	if qR != 0 {
		goto a
	}
	ur = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ur
	us = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = us
	ut = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ut
	uu = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = uu
	Fn672(m, b+4992, b+720, b+704)
	a = m.M
	qS = m.ExcPending
	if qS != 0 {
		goto a
	}
	goto S
cm:
	if i8 == 0 {
		goto o
	}
	ul = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ul
	um = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = um
	bW = b + 768
	b0 = *(*int64)(unsafe.Add(a, uint32(bW)+8))
	if b0 != 1 {
		goto co
	}
	j1 = *(*float64)(unsafe.Add(a, uint32(bW)))
	j2 = float64(0)
	aU = base.F64_gt(j1, j2) | base.F64_lt(j1, j2)
r:
	if aU == 0 {
		goto o
	}
	goto X
co:
	b3 = *(*float64)(unsafe.Add(a, uint32(bW)))
	if b0&-129 == 67 {
		qO = 0
		qP = *(*int32)(unsafe.Add(a, _consts[0]))
		qQ = *(*int32)(unsafe.Add(a, uint32(qP+base.I32_trunc_sat_f64_u(b3))))
		aU = base.B2i32(qQ != qO)
		goto r
	}
	if b0 == 4 {
		aU = base.F64_ne(b3, float64(0))
		goto r
	}
	aU = base.B2i32(base.I32_trunc_sat_f64_u(b3) != 0)
	goto r
ci:
	Fn1983(m, 42, 72808)
	a = m.M
	r0 = m.ExcPending
	if r0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cf:
	Fn1983(m, 42, 72808)
	a = m.M
	rZ = m.ExcPending
	if rZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cg:
	ri = Fn1985(m, gU, 72)
	a = m.M
	g = ri
	goto ch
}
func Fn201(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var ea, b, bw, bx, eb, ec, ae, ed, ee, af, ag, ah, q, ef, eg, d int32
	var by, ai, eh, ei, ej, bz, bA, bB, bC, aj, ek, ak, al, el, em, B int32
	var en, am, eo, ep, eq, N, er, es, an, et, eu, ev, O, ew, ao, r int32
	var ex, ey, e, bD, ap, ez, eA, eB, bE, bF, bG, bH, aq, eC, ar, as int32
	var eD, eE, eF, eG, eH, eI, C, eJ, eK, eL, s, P, bI, eM, Q, bJ int32
	var eN, D, t, eO, f, bK, bL, eP, R, eQ, eR, eS, bM, bN, eT, eU int32
	var bO, at, au, E, bP, eV, eW, bQ, eX, bR, eY, bS, bT, bU, eZ, e0 int32
	var e1, e2, av, aw, ax, e3, e4, e5, e6, e7, e8, bV, e9, fa, ay, az int32
	var aA, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp int32
	var fq, fr, fs, aB, ft, fu, fv, S, fw, fx, F, u, fy, g, bW, bX int32
	var fz, T, fA, fB, fC, G, v, fD, h, bY, bZ, fE, H, fF, I, w int32
	var fG, i, b0, b1, fH, U, fI, fJ, J, x, fK, j, b2, b3, fL, V int32
	var fM, fN, fO, K, y, fP, k, b4, b5, fQ, W, aC, fR, fS, aD, fT int32
	var fU, fV, X, aE, fW, fX, aF, fY, fZ, f0, z, Y, b6, f1, Z, b7 int32
	var f2, L, A, f3, l, b8, b9, f4, aa, f5, f6, aG, aH, aI, f7, aJ int32
	var aK, aL, f8, f9, aM, aN, aO, ga, gb, aP, aQ, aR, gc, gd, ge, aS int32
	var aT, aU, gf, gg, gh, aV, aW, aX, gi, gj, gk, aY, aZ, a0, gl, gm int32
	var a1, a2, a3, gn, ca, cb, a4, cc, cd, gp, a5, gq int32
	var c, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, ce, o, cf int64
	var cg, gD, gE, gF, gG, gH, ch, gI, gJ, gK, gL, gM, gN, a6, gO, gP int64
	var a7, gQ, gR, gS, gT, ci, gU, gV, a8, cj, ck, gW, gX, gY, gZ, g0 int64
	var g1, cl, p, cm, cn, g2, g3, g4, g5, g6, co, g7, g8, a9, g9, ha int64
	var hb, hc, cp, hd, he, hf, hg, cq, hh, hi, hj, cr, hk, hl, hm, hn int64
	var ho, cs, ct, hp, hq, hr, hs, cu, cv, cw, cx, ht, hu, hv, hw, hx int64
	var hy, hz, hA, hB, hC, cy, cz, ab, hD, hE, hF, hG, n, hH, hI, hJ int64
	var hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ int64
	var h0, h1, h2, h3, cA, cB, h4, h5, ac, cC, cD, cE, cF, h6, h7, h8 int64
	var cG, cH, cI, ad, h9, ia, ib, ic, id, cJ, cK, cL, ie, ig, ih, cM int64
	var cN, ii, ij, cO, ik, il, ba, cP, cQ, im, in, io, ip, cR, cS, iq int64
	var ir, is, it, bb, cT, iu, iv, cU, iw, ix, iy, iz, iA, iB, cV, cW int64
	var iC, iD, iE, iF, iG, iH, iI, iJ, iK, iL, cX, cY, iM, iN, iO, iP int64
	var bc, cZ, iQ, iR, c0, iS, iT, iU, iV, iW, c1, c2, iX, iY, iZ, i0 int64
	var i1, c3, i2, bd, c4, i3, i4, c5, i5, i6, i7, i8, i9, c6, c7, ja int64
	var jb, jc, jd, c8, je, be, c9, da, jf, jg, db, dc, bf, dd, de, jh int64
	var ji, jj, jk, jl, jm, jn, jo, df, dg, jp, jq, jr, js, jt, ju, jv int64
	var jw, jx, jy, jz, jA, jB, jC, jD, jE, jF, jG, dh, jH, jI, jJ, jK int64
	var jL, di, dj, jM, jN, jO, jP, jQ, jR, dk, dl, jS, jT, jU, jV, dm int64
	var jW, jX, bg, dn, do, jY, jZ, j0, j1, j2, j3, dp, dq, j4, j5, dr int64
	var ds, j6, j7, j8, j9, ka, kb, dt, du, kc, kd, ke, kf, bh, kg, kh int64
	var ki, kj, kk, dv, kl, km, kn, ko, dw, kp, kq, kr, dx, ks, kt, ku int64
	var kv, kw, dy, dz, kx, ky, kz, kA, kB, kC, kD, kE, dA, dB, kF, kG int64
	var kH, kI, dC, dD, kJ, kK, kL, kM, kN, kO, kP, kQ, dE, dF, kR, kS int64
	var kT, kU, kV, kW, kX, kY, kZ, k0, k1, k2, k3, k4, k5, k6, k7, k8 int64
	var k9, la, lb, lc, ld, le, lf, lg, dG, dH, lh, li, lj, lk, ll, lm int64
	var ln, lo, lp, lq, lr, ls, dI, dJ, lt, lu, lv, lw, lx, ly, lz, lA int64
	var lB, lC, dK, dL, lD, lE, lF, lG, lH, lI, lJ, lK, lL, lM, lN, lO int64
	var lP int64
	var lQ, lR, lS, lT, dM, bi, bj, dN, dO, dP, bk, dQ, dR, dS, dT, bl float64
	var lU, lV, lW, bm, lX, bn, bo, bp, bq, dU, lY, lZ, l6, l7, l8, l9 float64
	var ma, mb, dV, dW, dX, dY, dZ, d0, d1, br, mc, md, me, mf, mg, mh float64
	var mi, mj, mk, d2, ml, mm, mn, mo, mp, bs, mq, mr, ms, mt, mu, mv float64
	var mw, mx, my, mz, d3, d4, d5, d6, bt, mA, mB, mC, mD, d7, bu, d8 float64
	var bv, d9, mE, mF, mG, mH, mI, mJ, mK, mL, mM, mN, mO, mP, mQ float64
	_, _, _, _ = eS, eU, eV, eZ
	ea = m.G0
	b = ea - 5616
	m.G0 = b
	bw = -1
	bx = 0
af:
	if bw == 1 {
		bU = bx
		goto I
	}
	if 33030144 <= uint32(b+3488) {
		goto J
	}
	eb = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(eb-(b+3488)) < 131073 {
		goto J
	}
	Fn465(m, b+3488)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
J:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = c
	ae = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if ae&-129 != 67 {
		goto ag
	}
	gr = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = gs
	Fn199(m, b+3472, l2, b+232)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	ee = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ee == 0 {
		goto ah
	}
	gt = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gw
	af = b + 216
	ag = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if ag < 6 {
		goto K
	}
	if ag&2147483519 == 67 {
		goto K
	}
	lQ = *(*float64)(unsafe.Add(a, uint32(af)))
	if base.B2i32(ag != 7)|base.B2i32(base.I32_trunc_sat_f64_u(lQ) != 0) != 0 {
		ah = af
		goto ai
	}
K:
	ah = b + 200
ai:
	gx = *(*int64)(unsafe.Add(a, uint32(ah)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(ah)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gy
b:
	m.G0 = b + 5616
	return
aj:
	lO = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lO
	lP = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(l0))) = lP
	goto b
a:
	gn = int32(m.ExcTag)
	lN = int64(m.ExcVals[0])
	m.ExcPending = 0
	if gn == 0 {
		goto ak
	}
	m.ExcPending = 1
al:
	return
L:
	gm = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if gm == 0 {
		goto aj
	}
	lH = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = lH
	lI = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = lK
	a1 = b + 264
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	if a2 < 6 {
		goto M
	}
	if a2&2147483519 == 67 {
		goto M
	}
	mQ = *(*float64)(unsafe.Add(a, uint32(a1)))
	if base.B2i32(a2 != 7)|base.B2i32(base.I32_trunc_sat_f64_u(mQ) != 0) != 0 {
		a3 = a1
		goto am
	}
M:
	a3 = b + 248
am:
	lL = *(*int64)(unsafe.Add(a, uint32(a3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(a3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = lM
	goto b
c:
	dK = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = dK
	dL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = dL
	lD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = lE
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dK
	Fn200(m, b+3152, l2, b+296, b+280)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	lF = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = lG
	goto L
l:
	lr = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = lr
	ls = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = ls
	Fn2092(m, b+3456, b+2024, 75088, 1193760)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	dI = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = dI
	dJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = dJ
	lt = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = lt
	lu = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = lu
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = dI
	Fn200(m, b+3440, l2, b+2008, b+1992)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	gk = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if gk == 0 {
		goto an
	}
	lv = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = lv
	lw = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = lw
	lx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = ly
	aY = b + 1976
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	if aZ < 6 {
		goto N
	}
	if aZ&2147483519 == 67 {
		goto N
	}
	mP = *(*float64)(unsafe.Add(a, uint32(aY)))
	if base.B2i32(aZ != 7)|base.B2i32(base.I32_trunc_sat_f64_u(mP) != 0) != 0 {
		a0 = aY
		goto ao
	}
N:
	a0 = b + 1960
ao:
	lz = *(*int64)(unsafe.Add(a, uint32(a0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lz
	lA = *(*int64)(unsafe.Add(a, uint32(a0)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = lA
	goto b
m:
	lf = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = lf
	lg = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = lg
	Fn2092(m, b+3456, b+1912, 73696, 1193832)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	dG = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = dG
	dH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = dH
	lh = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = lh
	li = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = li
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = dG
	Fn200(m, b+3440, l2, b+1896, b+1880)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	gh = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if gh == 0 {
		goto ap
	}
	lj = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = lk
	ll = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ll
	lm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = lm
	aV = b + 1864
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	if aW < 6 {
		goto O
	}
	if aW&2147483519 == 67 {
		goto O
	}
	mO = *(*float64)(unsafe.Add(a, uint32(aV)))
	if base.B2i32(aW != 7)|base.B2i32(base.I32_trunc_sat_f64_u(mO) != 0) != 0 {
		aX = aV
		goto aq
	}
O:
	aX = b + 1848
aq:
	ln = *(*int64)(unsafe.Add(a, uint32(aX)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ln
	lo = *(*int64)(unsafe.Add(a, uint32(aX)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = lo
	goto b
P:
	ge = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ge == 0 {
		goto ar
	}
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = k7
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = k8
	k9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = k9
	la = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = la
	aS = b + 712
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	if aT < 6 {
		goto Q
	}
	if aT&2147483519 == 67 {
		goto Q
	}
	mN = *(*float64)(unsafe.Add(a, uint32(aS)))
	if base.B2i32(aT != 7)|base.B2i32(base.I32_trunc_sat_f64_u(mN) != 0) != 0 {
		aU = aS
		goto as
	}
Q:
	aU = b + 696
as:
	lb = *(*int64)(unsafe.Add(a, uint32(aU)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(aU)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = lc
	goto b
R:
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = k5
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = k6
	Fn199(m, b+3376, l2, b+728)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	goto P
n:
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = k2
	Fn602(m, b+2240, b+760, b+744)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = k3
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = k4
	goto R
o:
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = 0
	goto n
p:
	bh = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = bh
	kg = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = kg
	d7 = base.F64_convert_i32_u(l2)
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = 37
	f0 = *(*int32)(unsafe.Add(a, _consts[0]))
	z = f0 + l2
	bu = *(*float64)(unsafe.Add(a, uint32(z)+1992))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(z)+2000)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = base.I64_extend_i32_u(Y)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = bu
	d8 = *(*float64)(unsafe.Add(a, uint32(b)+3232))
	if bh != 1 {
		goto at
	}
	if Y != 1 {
		goto d
	}
	if base.F64_eq(d8, bu) != 0 {
		goto q
	}
d:
	bv = *(*float64)(unsafe.Add(a, uint32(z)+1976))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1984)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = base.I64_extend_i32_u(Z)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bv
	d9 = *(*float64)(unsafe.Add(a, uint32(b)+3232))
	dv = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	if dv != 1 {
		goto au
	}
	if Z != 1 {
		goto e
	}
	if base.F64_eq(d9, bv) != 0 {
		goto r
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = d7
	dw = int64(*(*uint8)(unsafe.Add(a, uint32(z)+2032)))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = dw
	mE = *(*float64)(unsafe.Add(a, uint32(z)+2024))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = mE
	kp = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = kr
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dw
	L = b + 520
	A = b + 504
	f3 = m.G0
	l = f3 - 32
	m.G0 = l
	dx = *(*int64)(unsafe.Add(a, uint32(L)+8))
	if dx != 1 {
		goto av
	}
	ks = *(*int64)(unsafe.Add(a, uint32(A)+8))
	mF = *(*float64)(unsafe.Add(a, uint32(L)))
	mG = *(*float64)(unsafe.Add(a, uint32(A)))
	aa = base.B2i32(ks == 1) & base.F64_eq(mF, mG)
s:
	m.G0 = l + 32
	if aa == 0 {
		goto aw
	}
	dy = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = dy
	dz = 4679848592523919360
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dz
	Fn199(m, b+3472, l2, b+488)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f6 == 0 {
		goto ax
	}
	kx = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = kA
	aG = b + 472
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	if aH < 6 {
		goto S
	}
	if aH&2147483519 == 67 {
		goto S
	}
	mJ = *(*float64)(unsafe.Add(a, uint32(aG)))
	if base.B2i32(aH != 7)|base.B2i32(base.I32_trunc_sat_f64_u(mJ) != 0) != 0 {
		aI = aG
		goto ay
	}
S:
	aI = b + 456
ay:
	kB = *(*int64)(unsafe.Add(a, uint32(aI)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(aI)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kC
	goto b
az:
	hV = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = hW
	Fn2092(m, b+2912, b+1768, 320, 1194048)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	if hX&4294967167 != 67 {
		goto p
	}
	hY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = hZ
	Fn2092(m, b+3456, b+1752, 320, 1194120)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = h3
	Fn2092(m, b+2896, b+1736, 104472, 1194192)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = cA
	h4 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = h5
	Fn2092(m, b+2880, b+1720, 104480, 1194264)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = ac
	cC = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = ac
	if ac == 0 {
		goto t
	}
	if ac != 7 {
		goto aA
	}
	mb = *(*float64)(unsafe.Add(a, uint32(b)+3344))
	if base.I32_trunc_sat_f64_u(mb) == 0 {
		goto t
	}
aA:
	ff = *(*int32)(unsafe.Add(a, _consts[37]))
	if ff != 0 {
		dV = float64(62328)
		goto aB
	}
	fg = Fn945(m)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	dV = base.F64_convert_i32_u(fg)
aB:
	cD = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = cD
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = dV
	cE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = cE
	cF = 4681898082198093824
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = cD
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = h6
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = cE
	Fn662(m, b+2864, b+1704, b+1688, 597382131)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(l5))) = h8
	fj = *(*int32)(unsafe.Add(a, _consts[37]))
	if fj != 0 {
		dW = float64(62328)
		goto aC
	}
	fk = Fn945(m)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	dW = base.F64_convert_i32_u(fk)
aC:
	cG = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = cG
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = dW
	cH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = cH
	cI = 4681898082198093824
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = cI
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = cG
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = h9
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = ad
	Fn665(m, b+2800, b+1672, b+1656, b+1640, 597382131)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	ia = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = ib
	Fn2092(m, b+3408, b+1624, 104120, 1194336)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	ic = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = id
	fo = *(*int32)(unsafe.Add(a, _consts[37]))
	if fo != 0 {
		dX = float64(62328)
		goto aD
	}
	fp = Fn945(m)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	dX = base.F64_convert_i32_u(fp)
aD:
	cJ = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = cJ
	*(*float64)(unsafe.Add(a, uint32(b)+3328)) = dX
	cK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = cK
	cL = 4681898082198093824
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = cJ
	ie = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ie
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = cK
	ig = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = ih
	Fn665(m, b+2768, b+1608, b+1592, b+1576, 597382131)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	cM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = cM
	cN = 4681917873407393792
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = cN
	ii = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = ij
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = cM
	Fn1293(m, b+3312, b+1560, b+1544)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	if 1 < uint64(cO+-1) {
		goto aE
	}
	dY = *(*float64)(unsafe.Add(a, uint32(b)+3312))
	dZ = float64(0)
	if base.F64_gt(dY, dZ)|base.F64_lt(dY, dZ) == 1 {
		goto T
	}
u:
	cR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = cR
	cS = 4680989885593550848
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = cS
	iq = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ir
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = cR
	Fn1305(m, b+2720, b+1480, b+1464)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	is = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(l5))) = it
	bb = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = bb
	cT = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = cT
	iu = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = iv
	F = b + 1448
	u = b + 1432
	fy = m.G0
	g = fy - 32
	m.G0 = g
	cU = *(*int64)(unsafe.Add(a, uint32(F)+8))
	if cU != bb {
		goto aF
	}
	iw = *(*int64)(unsafe.Add(a, uint32(u)+8))
	mc = *(*float64)(unsafe.Add(a, uint32(F)))
	md = *(*float64)(unsafe.Add(a, uint32(u)))
	T = base.B2i32(iw == 1) & base.F64_eq(mc, md)
v:
	m.G0 = g + 32
	if T != 0 {
		goto aG
	}
	iB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if iB != 1 {
		goto aH
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = 1
	mg = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = base.F64_add(mg, float64(1))
aI:
	iG = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = iJ
	Fn1320(m, b+2640, b+1384, b+1368)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	iK = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = iL
aG:
	cX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = cX
	cY = 4681920622186463232
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = cY
	iM = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = iN
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = cX
	Fn1305(m, b+2624, b+1352, b+1336)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	iO = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(l5))) = iP
	bc = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = bc
	cZ = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cZ
	iQ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = iR
	G = b + 1320
	v = b + 1304
	fD = m.G0
	h = fD - 32
	m.G0 = h
	c0 = *(*int64)(unsafe.Add(a, uint32(G)+8))
	if c0 != bc {
		goto aJ
	}
	iS = *(*int64)(unsafe.Add(a, uint32(v)+8))
	mh = *(*float64)(unsafe.Add(a, uint32(G)))
	mi = *(*float64)(unsafe.Add(a, uint32(v)))
	H = base.B2i32(iS == 1) & base.F64_eq(mh, mi)
w:
	m.G0 = h + 32
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = 2
	if H != 0 {
		goto aK
	}
	d2 = float64(1)
aL:
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = d2
	if H != 0 {
		goto aM
	}
	c1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = c1
	c2 = 4680989885593550848
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = c2
	iX = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = iY
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = c1
	iZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = i0
	Fn1321(m, b+2576, b+1288, b+1272, b+1256)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = i1
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(l5))) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = c3
	i2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = i2
aM:
	bd = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = bd
	c4 = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = c4
	i3 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = i4
	I = b + 1240
	w = b + 1224
	fG = m.G0
	i = fG - 32
	m.G0 = i
	c5 = *(*int64)(unsafe.Add(a, uint32(I)+8))
	if c5 != bd {
		goto aN
	}
	i5 = *(*int64)(unsafe.Add(a, uint32(w)+8))
	ml = *(*float64)(unsafe.Add(a, uint32(I)))
	mm = *(*float64)(unsafe.Add(a, uint32(w)))
	U = base.B2i32(i5 == 1) & base.F64_eq(ml, mm)
x:
	m.G0 = i + 32
	if U == 0 {
		goto aO
	}
	bs = float64(0)
	be = 195
aP:
	*(*float64)(unsafe.Add(a, uint32(b)+3288)) = bs
	*(*float64)(unsafe.Add(a, uint32(l5))) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = be
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = be
	c9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = c9
	da = 4680989885593550848
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = da
	jf = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = jg
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = c9
	Fn1322(m, b+2496, b+1160, b+1144)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = dc
	bf = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = bf
	dd = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = db
	J = b + 1128
	x = b + 1112
	fK = m.G0
	j = fK - 32
	m.G0 = j
	de = *(*int64)(unsafe.Add(a, uint32(J)+8))
	if de != bf {
		goto aQ
	}
	jh = *(*int64)(unsafe.Add(a, uint32(x)+8))
	mq = *(*float64)(unsafe.Add(a, uint32(J)))
	mr = *(*float64)(unsafe.Add(a, uint32(x)))
	V = base.B2i32(jh == 1) & base.F64_eq(mq, mr)
y:
	m.G0 = j + 32
	if V == 0 {
		goto aR
	}
	jm = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = jn
aS:
	jx = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(l5))) = jy
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = -4616189618054758400
	jz = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = jC
	Fn1305(m, b+2400, b+1032, b+1016)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	jD = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = jG
	K = b + 1000
	y = b + 984
	fP = m.G0
	k = fP - 32
	m.G0 = k
	dh = *(*int64)(unsafe.Add(a, uint32(K)+8))
	if dh != 1 {
		goto aT
	}
	jH = *(*int64)(unsafe.Add(a, uint32(y)+8))
	mv = *(*float64)(unsafe.Add(a, uint32(K)))
	mw = *(*float64)(unsafe.Add(a, uint32(y)))
	W = base.B2i32(jH == 1) & base.F64_eq(mv, mw)
z:
	m.G0 = k + 32
	if W != 0 {
		goto t
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if aC < 6 {
		goto A
	}
	mz = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.B2i32(aC == 7)&base.B2i32(base.I32_trunc_sat_f64_u(mz) == 0) != 0 {
		goto A
	}
	if aC|128 == 195 {
		goto A
	}
	di = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = di
	dj = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = dj
	jM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = jN
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = di
	Fn651(m, b+2384, b+968, b+952)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	jO = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = jP
aU:
	dk = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = dk
	dl = 4680989885593550848
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dl
	jS = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = jT
	Fn888(m, b+3376, b+936, b+920)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	goto P
I:
	if bU == 0 {
		goto aV
	}
	eZ = 0
	e0 = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, _consts[38])) = e0 + -1
	cw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = cw
	cx = 4681915124628324352
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cx
	Fn199(m, b+2992, l2, b+184)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	ht = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = hu
	e2 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if e2 == 0 {
		goto aW
	}
	hv = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = hy
	av = b + 168
	aw = *(*int32)(unsafe.Add(a, uint32(av)+8))
	if aw < 6 {
		goto U
	}
	if aw&2147483519 == 67 {
		goto U
	}
	l9 = *(*float64)(unsafe.Add(a, uint32(av)))
	if base.B2i32(aw != 7)|base.B2i32(base.I32_trunc_sat_f64_u(l9) != 0) != 0 {
		ax = av
		goto aX
	}
U:
	ax = b + 152
aX:
	hz = *(*int64)(unsafe.Add(a, uint32(ax)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(ax)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hA
	goto b
ag:
	if ae != 33 {
		goto aY
	}
	gB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = gC
	q = b + 3216
	ef = 0
	eg = m.G0
	d = eg - 48
	m.G0 = d
	by = *(*int32)(unsafe.Add(a, _consts[0]))
	lR = *(*float64)(unsafe.Add(a, uint32(b+2136)))
	ai = by + base.I32_trunc_sat_f64_u(lR)
	eh = *(*int32)(unsafe.Add(a, uint32(ai)))
	if eh == ef {
		goto aZ
	}
	ei = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if ei != 0 {
		goto a0
	}
aZ:
	ce = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = ce
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = ce
f:
	cg = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = cg
	gD = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = gD
	bz = base.I32_wrap_i64(cg)
	if bz == 33 {
		goto a1
	}
	if bz != 6 {
		goto a2
	}
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(q))) = 4665131079630323712
V:
	m.G0 = d + 48
	gG = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = gH
	bA = b + 2120
	bB = 7648
	bC = 8
	ch = *(*int64)(unsafe.Add(a, uint32(bA)+8))
	if ch&-129 == 67 {
		goto a3
	}
	B = 0
g:
	bi = base.F64_convert_i32_s(B)
a4:
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = bi
	if base.F64_eq(bi, float64(0)) != 0 {
		goto a5
	}
	gM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = gN
	Fn2092(m, b+3200, b+408, 328, 1192392)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	bj = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = a6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = bj
	if 1 < uint64(a6+-1) {
		goto a6
	}
	dN = float64(0)
	if base.F64_gt(bj, dN)|base.F64_lt(bj, dN) == 1 {
		goto W
	}
	goto c
ah:
	gz = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gA
	goto b
aY:
	if ae == 6 {
		goto a7
	}
	dM = float64(0)
a8:
	bi = dM
	goto a4
a0:
	ej = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	o = *(*int64)(unsafe.Add(a, uint32(by+ej)))
	if o == 0 {
		cf = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = cf
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = cf
		goto f
	}
	if !(18444492273895866367 < uint64(o)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = o
		goto f
	}
	if o&4398046511104 != 0 {
		Fn1964(m, d+32, o)
		a = m.M
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto f
a2:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(q))) = 4665148671816368128
	goto V
a1:
	gE = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = gF
	Fn1036(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 195
	lS = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(q))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(lS))
	goto V
a3:
	lT = *(*float64)(unsafe.Add(a, uint32(bA)))
	aj = base.I32_trunc_sat_f64_u(lT)
	if bB == aj {
		B = 1
		goto g
	}
	ek = 0
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	al = ak + aj
	el = *(*int32)(unsafe.Add(a, uint32(al)))
	if el != bC {
		goto a9
	}
	if ch == 195 {
		goto ba
	}
	em = Fn2073(m, bB, aj, bC)
	a = m.M
	B = em
	goto g
a9:
	B = ek
	goto g
ba:
	gI = *(*int64)(unsafe.Add(a, uint32(al+4)))
	gJ = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[41])))
	gK = *(*int64)(unsafe.Add(a, uint32(al+4)))
	gL = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[41])))
	B = base.B2i32(gI == gJ) & base.B2i32(gK == gL)
	goto g
a7:
	dM = float64(1)
	goto a8
a5:
	ao = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if ao != 33 {
		goto bb
	}
	g0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = g1
	r = b + 3120
	ex = 0
	ey = m.G0
	e = ey - 48
	m.G0 = e
	bD = *(*int32)(unsafe.Add(a, _consts[0]))
	lU = *(*float64)(unsafe.Add(a, uint32(b+2104)))
	ap = bD + base.I32_trunc_sat_f64_u(lU)
	ez = *(*int32)(unsafe.Add(a, uint32(ap)))
	if ez == ex {
		goto bc
	}
	eA = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if eA != 0 {
		goto bd
	}
bc:
	cl = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = cl
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = cl
h:
	cn = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = cn
	g2 = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = g2
	bE = base.I32_wrap_i64(cn)
	if bE == 33 {
		goto be
	}
	if bE != 6 {
		goto bf
	}
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(r))) = 4665131079630323712
X:
	m.G0 = e + 48
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = g6
	bF = b + 2088
	bG = 7664
	bH = 6
	co = *(*int64)(unsafe.Add(a, uint32(bF)+8))
	if co&-129 == 67 {
		goto bg
	}
	C = 0
i:
	bm = base.F64_convert_i32_s(C)
bh:
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = bm
	if base.F64_eq(bm, float64(0)) != 0 {
		goto p
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if eJ != 7 {
		goto bi
	}
	lX = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(lX) == 0 {
		goto p
	}
bi:
	g7 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = g8
	Fn2092(m, b+3104, b+2072, 73488, 1193688)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	bn = base.F64_convert_i32_u(l2)
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = 37
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = a9
	bo = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	*(*float64)(unsafe.Add(a, uint32(b)+3424)) = bo
	eL = *(*int32)(unsafe.Add(a, _consts[0]))
	s = eL + l2
	bp = *(*float64)(unsafe.Add(a, uint32(s)+2088))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2096)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = base.I64_extend_i32_u(P)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = bp
	if a9 != 1 {
		goto bj
	}
	if P != 1 {
		goto j
	}
	if base.F64_eq(bo, bp) != 0 {
		goto l
	}
j:
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = 37
	bq = *(*float64)(unsafe.Add(a, uint32(s)+2120))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2128)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = base.I64_extend_i32_u(Q)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = bq
	dU = *(*float64)(unsafe.Add(a, uint32(b)+3424))
	cp = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	if cp != 1 {
		goto bk
	}
	if Q != 1 {
		goto k
	}
	if base.F64_eq(dU, bq) != 0 {
		goto m
	}
k:
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3408)) = bn
	cq = int64(*(*uint8)(unsafe.Add(a, uint32(s)+2144)))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = cq
	lY = *(*float64)(unsafe.Add(a, uint32(s)+2136))
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = lY
	hh = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = hj
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = cq
	D = b + 1832
	t = b + 1816
	eO = m.G0
	f = eO - 32
	m.G0 = f
	cr = *(*int64)(unsafe.Add(a, uint32(D)+8))
	if cr != 1 {
		goto bl
	}
	hk = *(*int64)(unsafe.Add(a, uint32(t)+8))
	lZ = *(*float64)(unsafe.Add(a, uint32(D)))
	l6 = *(*float64)(unsafe.Add(a, uint32(t)))
	R = base.B2i32(hk == 1) & base.F64_eq(lZ, l6)
B:
	m.G0 = f + 32
	if R == 0 {
		goto az
	}
	cs = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = ct
	Fn2092(m, b+3456, b+1800, 73520, 1193904)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	hp = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = hs
	Fn2092(m, b+3040, b+1784, 73504, 1193976)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	eS = 0
	bM = *(*int32)(unsafe.Add(a, _consts[38]))
	bN = bM + 1
	*(*int32)(unsafe.Add(a, _consts[38])) = bN
	cu = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = cu
	eT = *(*int32)(unsafe.Add(a, _consts[46]))
	if bM < eT {
		bR = bN
		goto Y
	}
	eU = 0
	bO = *(*int32)(unsafe.Add(a, _consts[38]))
	at = *(*int32)(unsafe.Add(a, _consts[46]))
	if bO <= at {
		bP = at
		goto bm
	}
	au = at
bn:
	if au != 0 {
		goto bo
	}
	E = 8
bp:
	if E < bO {
		au = E
		goto bn
	}
	*(*int32)(unsafe.Add(a, _consts[46])) = E
	bP = E
bm:
	eV = 0
	eW = *(*int32)(unsafe.Add(a, _consts[47]))
	bQ = Fn461(m, eW, bP*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[47])) = bQ
	if bQ != 0 {
		goto bq
	}
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	gQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gR
	Fn2092(m, b+3456, b+376, 328, 1192464)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	gS = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gT
	Fn2092(m, b+3440, b+360, 72888, 1192536)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	if 1 < uint64(ci+-1) {
		goto br
	}
	dQ = *(*float64)(unsafe.Add(a, uint32(b)+3440))
	dR = float64(0)
	if base.F64_gt(dQ, dR)|base.F64_lt(dQ, dR) != 1 {
		goto c
	}
bs:
	cj = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = cj
	ck = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = ck
	gW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gX
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cj
	Fn200(m, b+3184, l2, b+328, b+312)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	gY = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = gZ
	goto L
a6:
	if a6 == 0 {
		goto c
	}
	gO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = gP
	am = b + 392
	a7 = *(*int64)(unsafe.Add(a, uint32(am)+8))
	if a7 != 1 {
		goto bt
	}
	dO = *(*float64)(unsafe.Add(a, uint32(am)))
	dP = float64(0)
	N = base.F64_gt(dO, dP) | base.F64_lt(dO, dP)
C:
	if N == 0 {
		goto c
	}
	goto W
bt:
	bk = *(*float64)(unsafe.Add(a, uint32(am)))
	if a7&-129 == 67 {
		eo = 0
		ep = *(*int32)(unsafe.Add(a, _consts[0]))
		eq = *(*int32)(unsafe.Add(a, uint32(ep+base.I32_trunc_sat_f64_u(bk))))
		N = base.B2i32(eq != eo)
		goto C
	}
	if a7 == 4 {
		N = base.F64_ne(bk, float64(0))
		goto C
	}
	N = base.B2i32(base.I32_trunc_sat_f64_u(bk) != 0)
	goto C
br:
	if ci == 0 {
		goto c
	}
	gU = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = gV
	an = b + 344
	a8 = *(*int64)(unsafe.Add(a, uint32(an)+8))
	if a8 != 1 {
		goto bu
	}
	dS = *(*float64)(unsafe.Add(a, uint32(an)))
	dT = float64(0)
	O = base.F64_gt(dS, dT) | base.F64_lt(dS, dT)
D:
	if O == 0 {
		goto c
	}
	goto bs
bu:
	bl = *(*float64)(unsafe.Add(a, uint32(an)))
	if a8&-129 == 67 {
		et = 0
		eu = *(*int32)(unsafe.Add(a, _consts[0]))
		ev = *(*int32)(unsafe.Add(a, uint32(eu+base.I32_trunc_sat_f64_u(bl))))
		O = base.B2i32(ev != et)
		goto D
	}
	if a8 == 4 {
		O = base.F64_ne(bl, float64(0))
		goto D
	}
	O = base.B2i32(base.I32_trunc_sat_f64_u(bl) != 0)
	goto D
bb:
	bm = base.F64_convert_i32_u(base.B2i32(2 < uint32(ao&-5)) & base.B2i32(ao&-129 != 67))
	goto bh
bd:
	eB = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	p = *(*int64)(unsafe.Add(a, uint32(bD+eB)))
	if p == 0 {
		cm = 0
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = cm
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = cm
		goto h
	}
	if !(18444492273895866367 < uint64(p)) {
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = p
		goto h
	}
	if p&4398046511104 != 0 {
		Fn1964(m, e+32, p)
		a = m.M
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto h
bf:
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(r))) = 4665148671816368128
	goto X
be:
	g3 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = g4
	Fn1036(m, e+32, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 195
	lV = *(*float64)(unsafe.Add(a, uint32(e)+32))
	*(*float64)(unsafe.Add(a, uint32(r))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(lV))
	goto X
bg:
	lW = *(*float64)(unsafe.Add(a, uint32(bF)))
	aq = base.I32_trunc_sat_f64_u(lW)
	if bG == aq {
		C = 1
		goto i
	}
	eC = 0
	ar = *(*int32)(unsafe.Add(a, _consts[0]))
	as = ar + aq
	eD = *(*int32)(unsafe.Add(a, uint32(as)))
	if eD != bH {
		goto bv
	}
	if co == 195 {
		goto bw
	}
	eE = Fn2073(m, bG, aq, bH)
	a = m.M
	C = eE
	goto i
bv:
	C = eC
	goto i
bw:
	eF = *(*int32)(unsafe.Add(a, uint32(as+4)))
	eG = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[48])))
	eH = *(*int32)(unsafe.Add(a, uint32(as+6)))
	eI = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[49])))
	C = base.B2i32(eF == eG) & base.B2i32(eH == eI)
	goto i
bj:
	bI = base.I32_wrap_i64(a9)
	if bI&-129 != 67 {
		goto bx
	}
	if P&127 == 67 {
		goto by
	}
bx:
	if bI != P {
		goto j
	}
	if base.I32_trunc_sat_f64_u(bo) != base.I32_trunc_sat_f64_u(bp) {
		goto j
	}
	goto l
by:
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = hc
	eM = Fn2075(m, b+2056, b+2040)
	a = m.M
	if eM != 0 {
		goto l
	}
	goto j
bk:
	bJ = base.I32_wrap_i64(cp)
	if bJ&-129 != 67 {
		goto bz
	}
	if Q&127 == 67 {
		goto bA
	}
bz:
	if bJ != Q {
		goto k
	}
	if base.I32_trunc_sat_f64_u(dU) != base.I32_trunc_sat_f64_u(bq) {
		goto k
	}
	goto m
bA:
	hd = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = hg
	eN = Fn2075(m, b+1944, b+1928)
	a = m.M
	if eN != 0 {
		goto m
	}
	goto k
bl:
	bK = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bL = base.I32_wrap_i64(cr)
	if bL&-129 != 67 {
		goto bB
	}
	if bK&-129 == 67 {
		hl = *(*int64)(unsafe.Add(a, uint32(D)+8))
		*(*int64)(unsafe.Add(a, uint32(f)+24)) = hl
		hm = *(*int64)(unsafe.Add(a, uint32(D)))
		*(*int64)(unsafe.Add(a, uint32(f)+16)) = hm
		hn = *(*int64)(unsafe.Add(a, uint32(t)))
		*(*int64)(unsafe.Add(a, uint32(f))) = hn
		ho = *(*int64)(unsafe.Add(a, uint32(t)+8))
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = ho
		eP = Fn2075(m, f+16, f)
		a = m.M
		R = eP
		goto B
	}
bB:
	if bL != bK {
		R = 0
		goto B
	}
	l7 = *(*float64)(unsafe.Add(a, uint32(D)))
	l8 = *(*float64)(unsafe.Add(a, uint32(t)))
	R = base.B2i32(base.I32_trunc_sat_f64_u(l7) == base.I32_trunc_sat_f64_u(l8))
	goto B
Y:
	eY = *(*int32)(unsafe.Add(a, _consts[47]))
	bS = eY + bR*164 + -164
	bT = b + 2156
	if bT == 0 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(bS))) = bT
	bU = 0
	goto I
bq:
	eX = *(*int32)(unsafe.Add(a, _consts[38]))
	bR = eX
	goto Y
bo:
	E = au << 1
	goto bp
bC:
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	cy = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = cz
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ab
	hD = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hE
	Fn1291(m, b+3024, b+136, b+120, b+104)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	hF = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(l5))) = hG
	e4 = 0
	e5 = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, _consts[38])) = e5 + -1
	e6 = *(*int32)(unsafe.Add(a, _consts[12]))
	e7 = Fn1963(m, e4, 6)
	a = m.M
	e8 = *(*int32)(unsafe.Add(a, _consts[0]))
	bV = e7 + e8
	*(*int32)(unsafe.Add(a, uint32(bV)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(bV))) = e6 + 254
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	hH = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hI
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	hJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = hK
	Fn201(m, b+2960, b+88, l2, b+72, b+56, b+40)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = hM
	fa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fa == 0 {
		goto bD
	}
	hN = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hQ
	ay = b + 24
	az = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	if az < 6 {
		goto Z
	}
	if az&2147483519 == 67 {
		goto Z
	}
	ma = *(*float64)(unsafe.Add(a, uint32(ay)))
	if base.B2i32(az != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ma) != 0) != 0 {
		aA = ay
		goto bE
	}
Z:
	aA = b + 8
bE:
	hR = *(*int64)(unsafe.Add(a, uint32(aA)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(aA)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hS
	goto b
aW:
	hB = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hC
	goto b
bD:
	hT = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hU
	goto b
t:
	jU = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = jV
	dm = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	if 1 < uint64(dm+-1) {
		goto bF
	}
	d3 = *(*float64)(unsafe.Add(a, uint32(b)+3392))
	d4 = float64(0)
	if base.F64_gt(d3, d4)|base.F64_lt(d3, d4) == 1 {
		goto aa
	}
	goto o
T:
	cP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = cP
	cQ = 4628855992006737920
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = cQ
	im = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = in
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = cP
	Fn1320(m, b+3344, b+1512, b+1496)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	io = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = ip
	goto u
aE:
	if cO == 0 {
		goto u
	}
	ik = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = il
	aB = b + 1528
	ba = *(*int64)(unsafe.Add(a, uint32(aB)+8))
	if ba != 1 {
		goto bG
	}
	d0 = *(*float64)(unsafe.Add(a, uint32(aB)))
	d1 = float64(0)
	S = base.F64_gt(d0, d1) | base.F64_lt(d0, d1)
E:
	if S == 0 {
		goto u
	}
	goto T
bG:
	br = *(*float64)(unsafe.Add(a, uint32(aB)))
	if ba&-129 == 67 {
		ft = 0
		fu = *(*int32)(unsafe.Add(a, _consts[0]))
		fv = *(*int32)(unsafe.Add(a, uint32(fu+base.I32_trunc_sat_f64_u(br))))
		S = base.B2i32(fv != ft)
		goto E
	}
	if ba == 4 {
		S = base.F64_ne(br, float64(0))
		goto E
	}
	S = base.B2i32(base.I32_trunc_sat_f64_u(br) != 0)
	goto E
aF:
	bW = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bX = base.I32_wrap_i64(cU)
	if bX&-129 != 67 {
		goto bH
	}
	if bW&-129 == 67 {
		ix = *(*int64)(unsafe.Add(a, uint32(F)+8))
		*(*int64)(unsafe.Add(a, uint32(g)+24)) = ix
		iy = *(*int64)(unsafe.Add(a, uint32(F)))
		*(*int64)(unsafe.Add(a, uint32(g)+16)) = iy
		iz = *(*int64)(unsafe.Add(a, uint32(u)))
		*(*int64)(unsafe.Add(a, uint32(g))) = iz
		iA = *(*int64)(unsafe.Add(a, uint32(u)+8))
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = iA
		fz = Fn2075(m, g+16, g)
		a = m.M
		T = fz
		goto v
	}
bH:
	if bX != bW {
		T = 0
		goto v
	}
	me = *(*float64)(unsafe.Add(a, uint32(F)))
	mf = *(*float64)(unsafe.Add(a, uint32(u)))
	T = base.B2i32(base.I32_trunc_sat_f64_u(me) == base.I32_trunc_sat_f64_u(mf))
	goto v
aH:
	cV = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = cV
	cW = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = cW
	iC = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = iD
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = cV
	Fn602(m, b+2672, b+1416, b+1400)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	iE = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = iF
	goto aI
aJ:
	bY = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bZ = base.I32_wrap_i64(c0)
	if bZ&-129 != 67 {
		goto bI
	}
	if bY&-129 == 67 {
		iT = *(*int64)(unsafe.Add(a, uint32(G)+8))
		*(*int64)(unsafe.Add(a, uint32(h)+24)) = iT
		iU = *(*int64)(unsafe.Add(a, uint32(G)))
		*(*int64)(unsafe.Add(a, uint32(h)+16)) = iU
		iV = *(*int64)(unsafe.Add(a, uint32(v)))
		*(*int64)(unsafe.Add(a, uint32(h))) = iV
		iW = *(*int64)(unsafe.Add(a, uint32(v)+8))
		*(*int64)(unsafe.Add(a, uint32(h)+8)) = iW
		fE = Fn2075(m, h+16, h)
		a = m.M
		H = fE
		goto w
	}
bI:
	if bZ != bY {
		H = 0
		goto w
	}
	mj = *(*float64)(unsafe.Add(a, uint32(G)))
	mk = *(*float64)(unsafe.Add(a, uint32(v)))
	H = base.B2i32(base.I32_trunc_sat_f64_u(mj) == base.I32_trunc_sat_f64_u(mk))
	goto w
aK:
	d2 = float64(0)
	goto aL
aN:
	b0 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	b1 = base.I32_wrap_i64(c5)
	if b1&-129 != 67 {
		goto bJ
	}
	if b0&-129 == 67 {
		i6 = *(*int64)(unsafe.Add(a, uint32(I)+8))
		*(*int64)(unsafe.Add(a, uint32(i)+24)) = i6
		i7 = *(*int64)(unsafe.Add(a, uint32(I)))
		*(*int64)(unsafe.Add(a, uint32(i)+16)) = i7
		i8 = *(*int64)(unsafe.Add(a, uint32(w)))
		*(*int64)(unsafe.Add(a, uint32(i))) = i8
		i9 = *(*int64)(unsafe.Add(a, uint32(w)+8))
		*(*int64)(unsafe.Add(a, uint32(i)+8)) = i9
		fH = Fn2075(m, i+16, i)
		a = m.M
		U = fH
		goto x
	}
bJ:
	if b1 != b0 {
		U = 0
		goto x
	}
	mn = *(*float64)(unsafe.Add(a, uint32(I)))
	mo = *(*float64)(unsafe.Add(a, uint32(w)))
	U = base.B2i32(base.I32_trunc_sat_f64_u(mn) == base.I32_trunc_sat_f64_u(mo))
	goto x
aO:
	c6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = c6
	c7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = c7
	ja = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = jb
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = c6
	jc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = jd
	Fn1308(m, b+2528, b+1208, b+1192, b+1176)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = c8
	je = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = je
	mp = *(*float64)(unsafe.Add(a, uint32(b)+3344))
	bs = mp
	be = c8
	goto aP
aQ:
	b2 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	b3 = base.I32_wrap_i64(de)
	if b3&-129 != 67 {
		goto bK
	}
	if b2&-129 == 67 {
		ji = *(*int64)(unsafe.Add(a, uint32(J)+8))
		*(*int64)(unsafe.Add(a, uint32(j)+24)) = ji
		jj = *(*int64)(unsafe.Add(a, uint32(J)))
		*(*int64)(unsafe.Add(a, uint32(j)+16)) = jj
		jk = *(*int64)(unsafe.Add(a, uint32(x)))
		*(*int64)(unsafe.Add(a, uint32(j))) = jk
		jl = *(*int64)(unsafe.Add(a, uint32(x)+8))
		*(*int64)(unsafe.Add(a, uint32(j)+8)) = jl
		fL = Fn2075(m, j+16, j)
		a = m.M
		V = fL
		goto y
	}
bK:
	if b3 != b2 {
		V = 0
		goto y
	}
	ms = *(*float64)(unsafe.Add(a, uint32(J)))
	mt = *(*float64)(unsafe.Add(a, uint32(x)))
	V = base.B2i32(base.I32_trunc_sat_f64_u(ms) == base.I32_trunc_sat_f64_u(mt))
	goto y
aR:
	jo = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	if jo != 1 {
		goto bL
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = 1
	mu = *(*float64)(unsafe.Add(a, uint32(b)+3344))
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = base.F64_add(mu, float64(1))
bM:
	jr = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ju
	Fn1320(m, b+2432, b+1064, b+1048)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	jv = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = jw
	goto aS
bL:
	df = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = df
	dg = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = dg
	jp = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = jq
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = df
	Fn602(m, b+3248, b+1096, b+1080)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	goto bM
aT:
	b4 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	b5 = base.I32_wrap_i64(dh)
	if b5&-129 != 67 {
		goto bN
	}
	if b4&-129 == 67 {
		jI = *(*int64)(unsafe.Add(a, uint32(K)+8))
		*(*int64)(unsafe.Add(a, uint32(k)+24)) = jI
		jJ = *(*int64)(unsafe.Add(a, uint32(K)))
		*(*int64)(unsafe.Add(a, uint32(k)+16)) = jJ
		jK = *(*int64)(unsafe.Add(a, uint32(y)))
		*(*int64)(unsafe.Add(a, uint32(k))) = jK
		jL = *(*int64)(unsafe.Add(a, uint32(y)+8))
		*(*int64)(unsafe.Add(a, uint32(k)+8)) = jL
		fQ = Fn2075(m, k+16, k)
		a = m.M
		W = fQ
		goto z
	}
bN:
	if b5 != b4 {
		W = 0
		goto z
	}
	mx = *(*float64)(unsafe.Add(a, uint32(K)))
	my = *(*float64)(unsafe.Add(a, uint32(y)))
	W = base.B2i32(base.I32_trunc_sat_f64_u(mx) == base.I32_trunc_sat_f64_u(my))
	goto z
A:
	jQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = jR
	goto aU
aa:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+3400))
	if aE < 6 {
		goto F
	}
	mA = *(*float64)(unsafe.Add(a, uint32(b)+3392))
	if base.B2i32(aE == 7)&base.B2i32(base.I32_trunc_sat_f64_u(mA) == 0) != 0 {
		goto F
	}
	if aE|128 == 195 {
		goto F
	}
	dn = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = dn
	do = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = do
	jY = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = jZ
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dn
	Fn651(m, b+2336, b+888, b+872)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = j1
bO:
	dp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = dp
	dq = 4681922821209718784
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dq
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = j5
	Fn888(m, b+3328, b+856, b+840)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+3336))
	if aF < 6 {
		goto G
	}
	mB = *(*float64)(unsafe.Add(a, uint32(b)+3328))
	if base.B2i32(aF == 7)&base.B2i32(base.I32_trunc_sat_f64_u(mB) == 0) != 0 {
		goto G
	}
	if aF|128 == 195 {
		goto G
	}
	dr = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = dr
	ds = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = ds
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = j7
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dr
	Fn651(m, b+2288, b+824, b+808)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = j9
bP:
	dt = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = dt
	du = 4664515353118769152
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = du
	kc = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = kd
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dt
	Fn888(m, b+3440, b+792, b+776)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	ke = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	if ke != 1 {
		goto n
	}
	kf = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	if kf != 1 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = 1
	mC = *(*float64)(unsafe.Add(a, uint32(b)+3456))
	mD = *(*float64)(unsafe.Add(a, uint32(b)+3440))
	*(*float64)(unsafe.Add(a, uint32(b)+3408)) = base.F64_add(mC, mD)
	goto R
bF:
	if dm == 0 {
		goto o
	}
	jW = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = jX
	aD = b + 904
	bg = *(*int64)(unsafe.Add(a, uint32(aD)+8))
	if bg != 1 {
		goto bQ
	}
	d5 = *(*float64)(unsafe.Add(a, uint32(aD)))
	d6 = float64(0)
	X = base.F64_gt(d5, d6) | base.F64_lt(d5, d6)
H:
	if X == 0 {
		goto o
	}
	goto aa
bQ:
	bt = *(*float64)(unsafe.Add(a, uint32(aD)))
	if bg&-129 == 67 {
		fT = 0
		fU = *(*int32)(unsafe.Add(a, _consts[0]))
		fV = *(*int32)(unsafe.Add(a, uint32(fU+base.I32_trunc_sat_f64_u(bt))))
		X = base.B2i32(fV != fT)
		goto H
	}
	if bg == 4 {
		X = base.F64_ne(bt, float64(0))
		goto H
	}
	X = base.B2i32(base.I32_trunc_sat_f64_u(bt) != 0)
	goto H
F:
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = j3
	goto bO
G:
	ka = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = kb
	goto bP
q:
	dE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = dE
	dF = 4681704568151605248
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dF
	Fn199(m, b+3472, l2, b+648)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	gb = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if gb == 0 {
		goto bR
	}
	kR = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = kU
	aP = b + 632
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	if aQ < 6 {
		goto ab
	}
	if aQ&2147483519 == 67 {
		goto ab
	}
	mM = *(*float64)(unsafe.Add(a, uint32(aP)))
	if base.B2i32(aQ != 7)|base.B2i32(base.I32_trunc_sat_f64_u(mM) != 0) != 0 {
		aR = aP
		goto bS
	}
ab:
	aR = b + 616
bS:
	kV = *(*int64)(unsafe.Add(a, uint32(aR)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(aR)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kW
	goto b
at:
	b6 = base.I32_wrap_i64(bh)
	if b6&-129 != 67 {
		goto bT
	}
	if Y&127 == 67 {
		goto bU
	}
bT:
	if b6 != Y {
		goto d
	}
	if base.I32_trunc_sat_f64_u(d8) != base.I32_trunc_sat_f64_u(bu) {
		goto d
	}
	goto q
bU:
	kh = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = kk
	f1 = Fn2075(m, b+680, b+664)
	a = m.M
	if f1 != 0 {
		goto q
	}
	goto d
r:
	dC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = dC
	dD = 4679847493012291584
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dD
	Fn199(m, b+3472, l2, b+568)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f9 == 0 {
		goto bV
	}
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = kM
	aM = b + 552
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	if aN < 6 {
		goto ac
	}
	if aN&2147483519 == 67 {
		goto ac
	}
	mL = *(*float64)(unsafe.Add(a, uint32(aM)))
	if base.B2i32(aN != 7)|base.B2i32(base.I32_trunc_sat_f64_u(mL) != 0) != 0 {
		aO = aM
		goto bW
	}
ac:
	aO = b + 536
bW:
	kN = *(*int64)(unsafe.Add(a, uint32(aO)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kN
	kO = *(*int64)(unsafe.Add(a, uint32(aO)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kO
	goto b
au:
	b7 = base.I32_wrap_i64(dv)
	if b7&-129 != 67 {
		goto bX
	}
	if Z&127 == 67 {
		goto bY
	}
bX:
	if b7 != Z {
		goto e
	}
	if base.I32_trunc_sat_f64_u(d9) != base.I32_trunc_sat_f64_u(bv) {
		goto e
	}
	goto r
bY:
	kl = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ko
	f2 = Fn2075(m, b+600, b+584)
	a = m.M
	if f2 != 0 {
		goto r
	}
	goto e
av:
	b8 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	b9 = base.I32_wrap_i64(dx)
	if b9&-129 != 67 {
		goto bZ
	}
	if b8&-129 == 67 {
		kt = *(*int64)(unsafe.Add(a, uint32(L)+8))
		*(*int64)(unsafe.Add(a, uint32(l)+24)) = kt
		ku = *(*int64)(unsafe.Add(a, uint32(L)))
		*(*int64)(unsafe.Add(a, uint32(l)+16)) = ku
		kv = *(*int64)(unsafe.Add(a, uint32(A)))
		*(*int64)(unsafe.Add(a, uint32(l))) = kv
		kw = *(*int64)(unsafe.Add(a, uint32(A)+8))
		*(*int64)(unsafe.Add(a, uint32(l)+8)) = kw
		f4 = Fn2075(m, l+16, l)
		a = m.M
		aa = f4
		goto s
	}
bZ:
	if b9 != b8 {
		aa = 0
		goto s
	}
	mH = *(*float64)(unsafe.Add(a, uint32(L)))
	mI = *(*float64)(unsafe.Add(a, uint32(A)))
	aa = base.B2i32(base.I32_trunc_sat_f64_u(mH) == base.I32_trunc_sat_f64_u(mI))
	goto s
aw:
	f7 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f7 == 0 {
		goto b0
	}
	dA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = dA
	dB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dB
	kF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = kG
	aJ = b + 440
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	if aK < 6 {
		goto ad
	}
	if aK&2147483519 == 67 {
		goto ad
	}
	mK = *(*float64)(unsafe.Add(a, uint32(aJ)))
	if base.B2i32(aK != 7)|base.B2i32(base.I32_trunc_sat_f64_u(mK) != 0) != 0 {
		aL = aJ
		goto b1
	}
ad:
	aL = b + 424
b1:
	kH = *(*int64)(unsafe.Add(a, uint32(aL)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(aL)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kI
	goto b
ax:
	kD = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kE
	goto b
b0:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
bV:
	kP = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kQ
	goto b
bR:
	kX = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kX
	kY = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kY
	goto b
ar:
	ld = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ld
	le = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(l0))) = le
	goto b
ap:
	lp = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lp
	lq = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(l0))) = lq
	goto b
an:
	lB = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lB
	lC = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(l0))) = lC
	goto b
ak:
	ca = int32(lN)
	m.G0 = b
	cb = *(*int32)(unsafe.Add(a, uint32(ca+4)))
	a4 = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = b + 2156
	cd = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	if cd == 0 {
		goto ae
	}
	if cc == 0 {
		goto ae
	}
	gp = *(*int32)(unsafe.Add(a, uint32(a4)))
	if gp == cc {
		goto b2
	}
	a5 = 0
b3:
	if a5 != 0 {
		goto b4
	}
	Fn23(m, a4, cb)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
b4:
	bw = a5
	bx = cb
	goto af
ae:
	base.Wasm_trap_unreachable()
	for {
	}
b2:
	a5 = cd
	goto b3
}
func Fn234(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var fj, b, fk, fl, G, H, fm, fn, e, bb, as, fo, fp, fq, bc, bd int32
	var be, bf, at, fr, au, av, fs, ft, fu, fv, fw, fx, I, bg, h, J int32
	var bh, Q, fy, fz, fA, fB, fC, fD, R, fE, bi, fF, fG, fH, fI, fJ int32
	var fK, bj, aw, bk, S, ax, fL, ay, d, bl, T, w, x, az, fM, fN int32
	var fO, fP, fQ, fR, fS, fT, aA, fU, fV, fW, U, aB, fX, fY, fZ, V int32
	var f0, f1, f2, f3, f4, aC, f5, f6, f7, W, f8, f9, ga, gb, gc, gd int32
	var i, bm, bn, ge, aD, gf, bo, bp, bq, B, br, aE, gg, gh, gi, gj int32
	var gk, gl, gm, aF, bs, X, aG, gn, gp, gq, gr, K, gs, gt, gu, gv int32
	var aH, gw, gx, gy, gz, gA, gB, gC, bt, gD, gE, gF, gG, gH, gI, gJ int32
	var Y, gK, aI, gL, gM, gN, Z, gO, gP, gQ, gR, gS, gT, gU, gV, gW int32
	var gX, gY, gZ, bu, bv, aJ, aa, g0, g1, g2, y, ab, bw, g3, bx, g4 int32
	var aK, by, bz, g5, g6, bA, bB, g7, bC, g8, aL, bD, bE, g9, bF, bG int32
	var ha, bH, hb, aM, bI, bJ, hc, bK, bL, hd, bM, he, aN, bN, bO, hf int32
	var bP, hg, hh, hi, bQ, bR, aO, ac, hj, hk, hl, z, ad, bS, hm, bT int32
	var hn, aP, bU, bV, ho, hp, bW, bX, hq, bY, hr, aQ, bZ, b0, hs, b1 int32
	var b2, ht, b3, hu, aR, b4, b5, hv, b6, b7, hw, b8, hx, aS, b9, ca int32
	var hy, cb, hz, hA, hB, cc, hC, cd, ce, cf, cg, aT, ae, hD, hE, hF int32
	var L, af, ch, hG, ci, hH, aU, cj, ck, hI, hJ, cl, hK, hL, cm, hM int32
	var hN, cn, co, cp, aV, ag, hO, hP, hQ, N, ah, cq, hR, cr, hS, aW int32
	var cs, ct, hT, hU, cu, hV, hW, hX int32
	var c, hY, hZ, cv, C, cw, cx, h0, h1, h2, h3, h4, cy, cz, h5, cA int64
	var h6, h7, h8, h9, D, cB, cC, ia, ib, ic, id, ie, ig, cD, ih, ii int64
	var aX, ij, ik, cE, il, im, cF, in, io, aY, cG, cH, ip, cI, cJ, iq int64
	var ir, is, it, iu, cK, cL, iv, cM, cN, iw, ix, iy, iz, iA, cO, cP int64
	var iB, iC, iD, iE, iF, iG, iH, iI, cQ, iJ, iK, aZ, iL, iM, O, cR int64
	var iN, iO, iP, iQ, iR, iS, E, iT, iU, iV, iW, iX, iY, iZ, i0, i1 int64
	var i2, i3, i4, i5, i6, i7, i8, i9, cS, cT, ja, cU, jb, jc, jd, je int64
	var jf, jg, jh, ji, F, jj, jk, cV, cW, jl, jm, cX, jn, jo, jp, jq int64
	var jr, cY, js, jt, ju, jv, jw, jx, jy, cZ, c0, jz, jA, jB, jC, jD int64
	var jE, c1, c2, jF, jG, c3, c4, c5, c6, c7, jH, jI, jJ, jK, jL, jM int64
	var jN, c8, jO, jP, jQ, c9, jR, da, db, dc, jS, jT, jU, jV, jW, dd int64
	var de, df, jX, jY, jZ, j0, j1, dg, j2, j3, j4, j5, j6, j7, j8, dh int64
	var di, dj, j9, ka, kb, kc, kd, dk, ke, kf, kg, dl, kh, ki, a0, dm int64
	var dn, do, dp, kj, kk, dq, kl, km, kn, ko, kp, kq, kr, ks, kt, dr int64
	var ds, ku, kv, kw, kx, ky, kz, dt, du, kA, kB, dv, dw, dx, dy, dz int64
	var kC, kD, kE, kF, kG, kH, kI, kJ, kK, dA, dB, dC, dD, kL, kM, dE int64
	var kN, kO, kP, kQ, kR, kS, kT, kU, kV, kW, kX, kY, kZ, dF, dG, k0 int64
	var k1, k2, k3, dH, dI, dJ, dK, dL, ai, dM, k4, k5, dN, dO, dP, dQ int64
	var dR, aj, dS, k6, k7, dT, dU, dV, dW, dX, ak, dY, k8, k9, dZ, d0 int64
	var d1, d2, d3, al, d4, d5, la, lb, lc, ld, le, lf, lg, lh, li, a1 int64
	var a2, d6, d7, d8, lj, lk, ll, lm, ln, lo, lp, lq, lr, ls, lt, lu int64
	var d9, lv, lw, lx, ly, ea, eb, ec, ed, ee, am, ef, lz, lA, eg, eh int64
	var ei, ej, ek, an, el, lB, lC, em, en, eo, ep, eq, ao, er, lD, lE int64
	var es, et, eu, ev, ew, ap, ex, ey, lF, lG, lH, lI, lJ, lK, lL, lM int64
	var lN, a3, a4, ez, eA, eB, lO, lP, lQ, lR, lS, lT, lU, lV, lW, lX int64
	var lY, lZ, l4, l5, l6, eC, eD, eE, eF, eG, aq, eH, eI, l7, l8, l9 int64
	var ma, mb, mc, md, a5, a6, eJ, me, mf, mg, eK, eL, eM, eN, eO, eP int64
	var eQ, eR, ar, eS, A, eT, eU, eV, mh, k, mi, mj, mk, ml int64
	var mm, mn, mo, mp, mq, j, f, eW, eX, eY, eZ, a7, mr, e0, e1, e2 float64
	var e3, a8, e4, e5, e6, e7, a9, ms, mt, mu, e8, mv, P, mw, e9, mx float64
	var my, mz, mA, mB, mC, fa, mD, mE, mF, mG, mH, fb, fc, fd, fe, ba float64
	var mI, mJ, mK, ff, mL, mM, l, n, o, p, mN, mO, mP, mQ, q, r float64
	var s, t, mR, mS, g, fg, fh, fi, mT, u, mU, v float64
	_, _ = fA, fH
	fj = m.G0
	b = fj - 5024
	m.G0 = b
	if 33030144 <= uint32(b+2944) {
		goto E
	}
	fk = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(fk-(b+2944)) < 131073 {
		goto E
	}
	Fn465(m, b+2944)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
E:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = c
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G != 33 {
		goto am
	}
	hY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = hZ
	H = b + 2592
	fm = 0
	fn = m.G0
	e = fn - 48
	m.G0 = e
	bb = *(*int32)(unsafe.Add(a, _consts[0]))
	mm = *(*float64)(unsafe.Add(a, uint32(b+2144)))
	as = bb + base.I32_trunc_sat_f64_u(mm)
	fo = *(*int32)(unsafe.Add(a, uint32(as)))
	if fo == fm {
		goto an
	}
	fp = *(*int32)(unsafe.Add(a, uint32(as)+8))
	if fp != 0 {
		goto ao
	}
an:
	cv = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = cv
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = cv
d:
	cx = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = cx
	h0 = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = h0
	bc = base.I32_wrap_i64(cx)
	if bc == 33 {
		goto ap
	}
	if bc != 6 {
		goto aq
	}
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(H))) = 4665131079630323712
F:
	m.G0 = e + 48
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = h4
	bd = b + 2128
	be = 7664
	bf = 6
	cy = *(*int64)(unsafe.Add(a, uint32(bd)+8))
	if cy&-129 == 67 {
		goto ar
	}
	I = 0
e:
	if I != 0 {
		goto G
	}
H:
	hN = *(*int32)(unsafe.Add(a, _consts[0]))
	cn = 72
	co = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(co<<1)+uint32(_consts[2]))))
	aV = co * 12
	ag = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[3])))
	hO = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[4])))
	if uint32(hO) <= uint32(ag) {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[3]))) = ag + cp
	hP = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(hP+int32(uint32(ag)>>4)))) = uint8(cn)
	N = ag
at:
	ah = hN + N
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = N + 16
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	eL = 4633922541587529728
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = eL
	eM = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eL
	cq = b + 144
	v = *(*float64)(unsafe.Add(a, uint32(cq)))
	eN = *(*int64)(unsafe.Add(a, uint32(cq)+8))
	eO = eN + -1
	if 3 < uint64(eO) {
		goto j
	}
	switch base.I32_wrap_i64(eO) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto au
	}
	eP = base.I64_reinterpret_f64(v)
	if 18444492273895866367 < uint64(eP) {
		goto av
	}
	eQ = eP
aw:
	ar = eQ
I:
	hT = 0
	hU = *(*int32)(unsafe.Add(a, _consts[0]))
	cu = hU + N
	*(*int32)(unsafe.Add(a, uint32(cu))) = 1
	if ar == 0 {
		goto ax
	}
	eS = ar
ay:
	*(*int64)(unsafe.Add(a, uint32(cu+hT)+16)) = eS
	*(*int32)(unsafe.Add(a, uint32(ah))) = 1
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = A
	eT = 4633922541587529728
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = A
	eU = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = eU
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = base.F64_convert_i32_u(N)
	eV = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = eV
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eU
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eV
	mh = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = mh
	Fn232(m, b+2912, b+128, b+112, b+96, b+80)
	a = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	mi = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = mj
	Fn742(m, b+2496, b+64, b+48, b+32, b+16)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	mk = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = mk
	ml = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b))) = ml
	Fn1981(m, b)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
G:
	cz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = cz
	h5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = h5
	bg = 0
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	cA = cz & 4294967295
	if cA != 7 {
		R = bg
		goto k
	}
	mp = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	J = base.I32_trunc_sat_f64_u(mp)
	bh = h + J
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(bh)+6)))
	if Q == 0 {
		R = J
		goto k
	}
	h6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = h7
	fy = Fn706(m, b+2112)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	if fy != 0 {
		R = J
		goto k
	}
	fA = 0
	fB = *(*int32)(unsafe.Add(a, _consts[0]))
	fC = *(*int32)(unsafe.Add(a, _consts[51]))
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(fB+fC+Q*24)+22)))
	if fD == 0 {
		goto az
	}
	R = J
k:
	h8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = h9
	Fn848(m, b+2912, b+2096)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	mq = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	bi = base.I32_trunc_sat_f64_u(mq)
	fF = *(*int32)(unsafe.Add(a, uint32(h+bi)))
	bj = bg
	aw = R
	bk = bi
	S = 65536
	ax = fF
aA:
	fL = *(*int32)(unsafe.Add(a, _consts[52]))
	if ax != 0 {
		goto aB
	}
	fg = float64(1)
aC:
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = fg
	fh = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	fi = float64(0)
	if base.F64_gt(fh, fi)|base.F64_lt(fh, fi) != 1 {
		goto aD
	}
J:
	eK = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eK
	*(*int64)(unsafe.Add(a, uint32(l0))) = eK
	m.G0 = b + 5024
	return
am:
	if uint32(G&-5) < 3 {
		goto H
	}
	if G&-129 == 67 {
		goto H
	}
	goto G
ao:
	fq = *(*int32)(unsafe.Add(a, uint32(as)+4))
	C = *(*int64)(unsafe.Add(a, uint32(bb+fq)))
	if C == 0 {
		cw = 0
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = cw
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = cw
		goto d
	}
	if !(18444492273895866367 < uint64(C)) {
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = C
		goto d
	}
	if C&4398046511104 != 0 {
		Fn1964(m, e+32, C)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = int64(uint64(C)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(C))
	goto d
aq:
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(H))) = 4665148671816368128
	goto F
ap:
	h1 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = h2
	Fn1036(m, e+32, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 195
	mn = *(*float64)(unsafe.Add(a, uint32(e)+32))
	*(*float64)(unsafe.Add(a, uint32(H))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(mn))
	goto F
ar:
	mo = *(*float64)(unsafe.Add(a, uint32(bd)))
	at = base.I32_trunc_sat_f64_u(mo)
	if be == at {
		I = 1
		goto e
	}
	fr = 0
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	av = au + at
	fs = *(*int32)(unsafe.Add(a, uint32(av)))
	if fs != bf {
		goto aE
	}
	if cy == 195 {
		goto aF
	}
	ft = Fn2073(m, be, at, bf)
	a = m.M
	I = ft
	goto e
aE:
	I = fr
	goto e
aF:
	fu = *(*int32)(unsafe.Add(a, uint32(av+4)))
	fv = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[48])))
	fw = *(*int32)(unsafe.Add(a, uint32(av+6)))
	fx = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[49])))
	I = base.B2i32(fu == fv) & base.B2i32(fw == fx)
	goto e
az:
	fG = int32(*(*uint16)(unsafe.Add(a, uint32(bh))))
	fH = 0
	fI = *(*int32)(unsafe.Add(a, _consts[0]))
	fJ = *(*int32)(unsafe.Add(a, _consts[51]))
	fK = *(*int32)(unsafe.Add(a, uint32(fI+fJ+Q*24)+8))
	bj = fK + 8
	aw = J
	bk = 0
	S = Q
	ax = fG
	goto aA
aB:
	ay = h + bk
	d = h + l1
	bl = h + aw
	T = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	j = base.F64_convert_i32_u(l1)
	w = bj + h + 9
	x = 0
	f = float64(1)
	az = h
aG:
	if S != 65536 {
		goto aH
	}
	fM = *(*int32)(unsafe.Add(a, uint32(ay)))
	if uint32(fM) <= uint32(x) {
		goto l
	}
	fN = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	if uint32(fN) <= uint32(x) {
		goto l
	}
	fO = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	D = *(*int64)(unsafe.Add(a, uint32(az+fO)))
	if D == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(D) {
		goto aI
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = D
m:
	ia = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = ib
aJ:
	fR = int32(*(*uint16)(unsafe.Add(a, uint32(bl)+6)))
	if S == fR {
		goto f
	}
	if cA != 7 {
		goto aK
	}
	fS = *(*int32)(unsafe.Add(a, _consts[52]))
	if fS == fL {
		goto f
	}
aK:
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = ig
	Fn623(m, b+2432, b+2080, b+2064)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	if 1 < uint64(cD+-1) {
		goto aL
	}
	eW = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	eX = float64(0)
	if base.F64_gt(eW, eX)|base.F64_lt(eW, eX) == 1 {
		goto f
	}
	g = f
b:
	cc = x + 1
	if ax != cc {
		w = w + 12
		x = cc
		f = g
		az = az + 8
		goto aG
	}
	fg = g
	goto aC
l:
	cC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = cC
	goto m
aH:
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(w+-1))))
	if fP&4 == 0 {
		g = f
		goto b
	}
	cB = int64(*(*uint8)(unsafe.Add(a, uint32(w))))
	if cB == 5 {
		g = f
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = cB
	fQ = *(*int32)(unsafe.Add(a, uint32(w+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = base.F64_convert_i32_u(fQ)
	goto aJ
aI:
	if D&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(D)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = int64(uint64(D)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = base.F64_convert_i32_u(base.I32_wrap_i64(D))
	goto m
f:
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = ik
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = j
	cE = int64(*(*uint8)(unsafe.Add(a, uint32(d)+176)))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = cE
	mr = *(*float64)(unsafe.Add(a, uint32(d)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = mr
	if cE != 6 {
		goto aM
	}
	il = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = im
	Fn572(m, b+2416, b+1952)
	a = m.M
	cF = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	if 1 < uint64(cF+-1) {
		goto aN
	}
	e0 = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	e1 = float64(0)
	if base.F64_gt(e0, e1)|base.F64_lt(e0, e1) == 1 {
		goto K
	}
L:
	cO = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = cO
	iB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	iC = *(*int64)(unsafe.Add(a, uint32(l3)))
	iD = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = iE
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = iC
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = iB
	Fn1291(m, b+5008, b+1840, b+1824, b+1808)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	iF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = iG
aO:
	iH = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = iI
aP:
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	if 1 < uint64(cQ+-1) {
		goto aQ
	}
	e4 = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	e5 = float64(0)
	if base.F64_gt(e4, e5)|base.F64_lt(e4, e5) == 1 {
		goto M
	}
	g = f
	goto b
aL:
	if cD == 0 {
		g = f
		goto b
	}
	ih = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = ii
	aA = b + 2048
	aX = *(*int64)(unsafe.Add(a, uint32(aA)+8))
	if aX != 1 {
		goto aR
	}
	eY = *(*float64)(unsafe.Add(a, uint32(aA)))
	eZ = float64(0)
	U = base.F64_gt(eY, eZ) | base.F64_lt(eY, eZ)
n:
	if U == 0 {
		g = f
		goto b
	}
	goto f
aR:
	a7 = *(*float64)(unsafe.Add(a, uint32(aA)))
	if aX&-129 == 67 {
		fU = 0
		fV = *(*int32)(unsafe.Add(a, _consts[0]))
		fW = *(*int32)(unsafe.Add(a, uint32(fV+base.I32_trunc_sat_f64_u(a7))))
		U = base.B2i32(fW != fU)
		goto n
	}
	if aX == 4 {
		U = base.F64_ne(a7, float64(0))
		goto n
	}
	U = base.B2i32(base.I32_trunc_sat_f64_u(a7) != 0)
	goto n
aM:
	cK = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = cK
	Fn2092(m, b+2720, b+2032, 72288, 1251936)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	iv = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = iv
	cM = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = cN
	iw = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = iA
	Fn1298(m, b+2832, b+2016, b+2000, b+1984, b+1968)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	goto aP
K:
	cG = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = cG
	Fn2092(m, b+2784, b+1920, 72288, 1089792)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	ip = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = ip
	cI = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = cJ
	iq = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = iu
	Fn1298(m, b+2816, b+1904, b+1888, b+1872, b+1856)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	goto aO
aN:
	if cF == 0 {
		goto L
	}
	in = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = io
	aB = b + 1936
	aY = *(*int64)(unsafe.Add(a, uint32(aB)+8))
	if aY != 1 {
		goto aS
	}
	e2 = *(*float64)(unsafe.Add(a, uint32(aB)))
	e3 = float64(0)
	V = base.F64_gt(e2, e3) | base.F64_lt(e2, e3)
o:
	if V == 0 {
		goto L
	}
	goto K
aS:
	a8 = *(*float64)(unsafe.Add(a, uint32(aB)))
	if aY&-129 == 67 {
		fX = 0
		fY = *(*int32)(unsafe.Add(a, _consts[0]))
		fZ = *(*int32)(unsafe.Add(a, uint32(fY+base.I32_trunc_sat_f64_u(a8))))
		V = base.B2i32(fZ != fX)
		goto o
	}
	if aY == 4 {
		V = base.F64_ne(a8, float64(0))
		goto o
	}
	V = base.B2i32(base.I32_trunc_sat_f64_u(a8) != 0)
	goto o
M:
	if G == 72 {
		goto aT
	}
	if G != 7 {
		goto aU
	}
	ms = *(*float64)(unsafe.Add(a, uint32(l3)))
	if aw != base.I32_trunc_sat_f64_u(ms) {
		goto c
	}
	f8 = int32(*(*uint16)(unsafe.Add(a, uint32(bl)+6)))
	if S != f8 {
		goto c
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(w+-5)))
	mt = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	if f9 != base.I32_trunc_sat_f64_u(mt) {
		goto c
	}
	ga = *(*int32)(unsafe.Add(a, uint32(b)+2904))
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if ga != gb {
		goto c
	}
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(w+-1))))
	if gc&1 != 0 {
		goto c
	}
	iL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = iM
	gd = m.G0
	i = gd - 48
	m.G0 = i
	bm = *(*int32)(unsafe.Add(a, _consts[0]))
	mu = *(*float64)(unsafe.Add(a, uint32(b+1728)))
	bn = bm + base.I32_trunc_sat_f64_u(mu)
	ge = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	aD = bm + ge
	gf = int32(*(*uint16)(unsafe.Add(a, uint32(bn)+6)))
	if gf != 0 {
		goto aV
	}
	bo = aD + x*20
	e8 = *(*float64)(unsafe.Add(a, uint32(bo)+8))
	O = int64(*(*uint8)(unsafe.Add(a, uint32(bo)+17)))
	if O != 58 {
		goto aW
	}
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = O
	*(*float64)(unsafe.Add(a, uint32(i)+16)) = e8
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = O
	cR = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = cR
	*(*int64)(unsafe.Add(a, uint32(i))) = cR
	Fn2072(m, i+32, i)
	a = m.M
	iN = *(*int64)(unsafe.Add(a, uint32(i)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = iO
N:
	m.G0 = i + 48
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = iR
aX:
	ji = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = ji
	F = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = F
	if F == 0 {
		g = f
		goto b
	}
	e9 = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	aF = base.I32_trunc_sat_f64_u(e9)
	if base.B2i32(F != 7)|base.B2i32(aF != 0) != 1 {
		g = f
		goto b
	}
	if F&4294967295 == 2 {
		g = f
		goto b
	}
	jj = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = jk
	bs = b + 1648
	X = 0
	cV = *(*int64)(unsafe.Add(a, uint32(bs)+8))
	if cV&-129 == 67 {
		goto aY
	}
	K = 0
g:
	if K != 0 {
		g = f
		goto b
	}
	cW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = cW
	jl = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = jm
	cX = 4680749642302881792
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = cW
	Fn1305(m, b+2384, b+1632, b+1616)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	jn = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	if jn != 1 {
		goto O
	}
	my = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	if base.F64_ne(my, float64(0)) != 0 {
		goto O
	}
	jo = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = jp
	Fn361(m, b+5008, l1, b+1600)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	jq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = jr
	mz = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = mz
	cY = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = cY
	js = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = js
	Fn2092(m, b+4992, b+1584, 86240, 1089648)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	jt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = jy
	Fn1291(m, b+2736, b+1568, b+1552, b+1536)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	aH = base.I32_wrap_i64(F)
	if aH < 6 {
		goto p
	}
	if base.B2i32(aF == 0)&base.B2i32(aH == 7) != 0 {
		goto p
	}
	if aH|128 == 195 {
		goto p
	}
	cZ = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = cZ
	c0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = c0
	jz = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = jA
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = c0
	Fn651(m, b+5008, b+1520, b+1504)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	jB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = jC
aZ:
	c1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = c1
	c2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = c2
	jF = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = jG
	Fn888(m, b+5008, b+1488, b+1472)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = c3
	Fn1309(m, b+5008, b+1456)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = c5
	Fn361(m, b+2768, l1, b+1440)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	mA = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = mA
	c7 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = c7
	jH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = jH
	Fn2092(m, b+4992, b+1424, 86240, 1089648)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	jI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = jN
	Fn1291(m, b+2752, b+1408, b+1392, b+1376)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
a0:
	dF = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	ff = float64(0)
	if base.F64_gt(f, ff)|base.F64_lt(f, ff) != 1 {
		goto a1
	}
	if dF != 72 {
		goto a2
	}
	dG = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = dG
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = j
	k0 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+592)))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = k0
	mL = *(*float64)(unsafe.Add(a, uint32(d)+584))
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = mL
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = j
	k1 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+608)))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = k1
	mM = *(*float64)(unsafe.Add(a, uint32(d)+600))
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = mM
	bu = 72
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(T<<1)+uint32(_consts[2]))))
	aJ = T * 12
	aa = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[3])))
	g0 = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[4])))
	if uint32(g0) <= uint32(aa) {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[3]))) = aa + bv
	g1 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(g1+int32(uint32(aa)>>4)))) = uint8(bu)
	y = aa
a4:
	ab = h + y
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = y + 16
	*(*int32)(unsafe.Add(a, uint32(ab))) = 0
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = k3
	bw = b + 576
	l = *(*float64)(unsafe.Add(a, uint32(bw)))
	dH = *(*int64)(unsafe.Add(a, uint32(bw)+8))
	dI = dH + -1
	if 3 < uint64(dI) {
		goto q
	}
	switch base.I32_wrap_i64(dI) {
	default:
	case 1, 2:
		goto q
	case 3:
		goto a5
	}
	dJ = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(dJ) {
		goto a6
	}
	dK = dJ
a7:
	ai = dK
P:
	g5 = 0
	g6 = *(*int32)(unsafe.Add(a, _consts[0]))
	bA = g6 + y
	*(*int32)(unsafe.Add(a, uint32(bA))) = 1
	if ai == 0 {
		goto a8
	}
	dM = ai
a9:
	*(*int64)(unsafe.Add(a, uint32(bA+g5)+16)) = dM
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = k4
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = k5
	bB = b + 560
	n = *(*float64)(unsafe.Add(a, uint32(bB)))
	dN = *(*int64)(unsafe.Add(a, uint32(bB)+8))
	dO = dN + -1
	if 3 < uint64(dO) {
		goto r
	}
	switch base.I32_wrap_i64(dO) {
	default:
	case 1, 2:
		goto r
	case 3:
		goto ba
	}
	dP = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(dP) {
		goto bb
	}
	dQ = dP
bc:
	aj = dQ
Q:
	g9 = *(*int32)(unsafe.Add(a, _consts[0]))
	bF = g9 + y
	*(*int32)(unsafe.Add(a, uint32(bF))) = 2
	if aj == 0 {
		goto bd
	}
	dS = aj
be:
	*(*int64)(unsafe.Add(a, uint32(bF+8)+16)) = dS
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = k6
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = k7
	bG = b + 544
	o = *(*float64)(unsafe.Add(a, uint32(bG)))
	dT = *(*int64)(unsafe.Add(a, uint32(bG)+8))
	dU = dT + -1
	if 3 < uint64(dU) {
		goto s
	}
	switch base.I32_wrap_i64(dU) {
	default:
	case 1, 2:
		goto s
	case 3:
		goto bf
	}
	dV = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(dV) {
		goto bg
	}
	dW = dV
bh:
	ak = dW
R:
	hc = *(*int32)(unsafe.Add(a, _consts[0]))
	bK = hc + y
	*(*int32)(unsafe.Add(a, uint32(bK))) = 3
	if ak == 0 {
		goto bi
	}
	dY = ak
bj:
	*(*int64)(unsafe.Add(a, uint32(bK+16)+16)) = dY
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = k8
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = k9
	bL = b + 528
	p = *(*float64)(unsafe.Add(a, uint32(bL)))
	dZ = *(*int64)(unsafe.Add(a, uint32(bL)+8))
	d0 = dZ + -1
	if 3 < uint64(d0) {
		goto t
	}
	switch base.I32_wrap_i64(d0) {
	default:
	case 1, 2:
		goto t
	case 3:
		goto bk
	}
	d1 = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(d1) {
		goto bl
	}
	d2 = d1
bm:
	al = d2
S:
	hf = *(*int32)(unsafe.Add(a, _consts[0]))
	bP = hf + y
	*(*int32)(unsafe.Add(a, uint32(bP))) = 4
	if al == 0 {
		goto bn
	}
	d4 = al
bo:
	*(*int64)(unsafe.Add(a, uint32(bP+24)+16)) = d4
	*(*int32)(unsafe.Add(a, uint32(ab))) = 4
	d5 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = d5
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = base.F64_convert_i32_u(y)
	la = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	lb = *(*int64)(unsafe.Add(a, uint32(l2)))
	lc = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = lc
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = lb
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = la
	Fn660(m, b+5008, b+512, b+496)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	ld = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = ld
	le = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = le
bp:
	lt = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = lt
	lu = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = lu
	g = float64(0)
	goto b
aQ:
	if cQ == 0 {
		g = f
		goto b
	}
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = iK
	aC = b + 1792
	aZ = *(*int64)(unsafe.Add(a, uint32(aC)+8))
	if aZ != 1 {
		goto bq
	}
	e6 = *(*float64)(unsafe.Add(a, uint32(aC)))
	e7 = float64(0)
	W = base.F64_gt(e6, e7) | base.F64_lt(e6, e7)
u:
	if W == 0 {
		g = f
		goto b
	}
	goto M
bq:
	a9 = *(*float64)(unsafe.Add(a, uint32(aC)))
	if aZ&-129 == 67 {
		f5 = 0
		f6 = *(*int32)(unsafe.Add(a, _consts[0]))
		f7 = *(*int32)(unsafe.Add(a, uint32(f6+base.I32_trunc_sat_f64_u(a9))))
		W = base.B2i32(f7 != f5)
		goto u
	}
	if aZ == 4 {
		W = base.F64_ne(a9, float64(0))
		goto u
	}
	W = base.B2i32(base.I32_trunc_sat_f64_u(a9) != 0)
	goto u
h:
	jg = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = jh
	goto aX
i:
	cT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = cT
	ja = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = ja
	if base.I32_wrap_i64(cT) != 0 {
		goto br
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = base.F64_convert_i32_u(br)
	cU = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = cU
	jb = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = jb
	Fn1086(m, b+5008, b+1744, B)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	jc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = jd
br:
	je = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = jf
	goto h
v:
	cS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = cS
	goto i
c:
	i4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = i7
	Fn1292(m, b+5008, b+1712, b+1696)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = i9
	goto h
aU:
	if G&-129 != 67 {
		goto c
	}
	iX = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	if iX != 1 {
		goto c
	}
	iY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = i1
	Fn688(m, b+5008, b+1680, b+1664)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = i3
	goto h
aT:
	iS = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	if iS != 1 {
		goto c
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	if base.F64_gt(P, float64(-1)) == 0 {
		goto T
	}
	if base.F64_lt(P, float64(4.294967296e+09)) == 0 {
		goto T
	}
	B = base.I32_trunc_sat_f64_u(P)
bs:
	if 2147483646 < uint32(B) {
		goto U
	}
	if base.F64_ne(P, base.F64_convert_i32_u(B)) != 0 {
		goto U
	}
	mw = *(*float64)(unsafe.Add(a, uint32(l3)))
	br = base.I32_trunc_sat_f64_u(mw)
	aE = h + br
	gg = *(*int32)(unsafe.Add(a, uint32(aE)))
	if uint32(gg) <= uint32(B) {
		goto v
	}
	gh = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	if uint32(gh) <= uint32(B) {
		goto v
	}
	gi = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	E = *(*int64)(unsafe.Add(a, uint32(h+gi+B<<3)))
	if E == 0 {
		goto v
	}
	if 18444492273895866367 < uint64(E) {
		goto bt
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = E
	goto i
aV:
	bp = x << 3
	iP = int64(*(*uint8)(unsafe.Add(a, uint32(aD+x+bp&-64))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = iP
	mv = *(*float64)(unsafe.Add(a, uint32(aD+bp+x&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = mv
	goto N
aW:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = O
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = e8
	goto N
T:
	if base.F64_gt(P, float64(0)) != 0 {
		goto bu
	}
	bq = 0
bv:
	B = bq
	goto bs
bu:
	bq = -1
	goto bv
U:
	iT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = iW
	Fn1292(m, b+2800, b+1776, b+1760)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	goto h
bt:
	if E&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(E)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = int64(uint64(E)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = base.F64_convert_i32_u(base.I32_wrap_i64(E))
	goto i
aY:
	mx = *(*float64)(unsafe.Add(a, uint32(bs)))
	aG = base.I32_trunc_sat_f64_u(mx)
	if X == aG {
		K = 1
		goto g
	}
	gn = 0
	gp = *(*int32)(unsafe.Add(a, _consts[0]))
	gq = *(*int32)(unsafe.Add(a, uint32(gp+aG)))
	if gq != X {
		goto bw
	}
	if cV == 195 {
		goto bx
	}
	gr = Fn2073(m, X, aG, X)
	a = m.M
	K = gr
	goto g
bw:
	K = gn
	goto g
bx:
	K = 1
	goto g
O:
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = j
	c8 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+528)))
	mB = *(*float64)(unsafe.Add(a, uint32(d)+520))
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = mB
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = c8
	jO = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = jQ
	Fn1289(m, b+5008, b+1360, b+1344)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = c9
	jR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = jR
	if base.I32_wrap_i64(c9) == 0 {
		goto by
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = 0
V:
	Y = base.I32_wrap_i64(F)
	if Y != 1 {
		goto bz
	}
	if F != 1 {
		goto bA
	}
	if base.F64_eq(e9, float64(0)) != 0 {
		goto w
	}
bA:
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = j
	dk = int64(*(*uint8)(unsafe.Add(a, uint32(d)+576)))
	mH = *(*float64)(unsafe.Add(a, uint32(d)+568))
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = mH
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dk
	ke = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = kg
	Fn1295(m, b+2272, b+928, b+912)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	if 1 < uint64(dl+-1) {
		goto bB
	}
	fb = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	fc = float64(0)
	if base.F64_gt(fb, fc)|base.F64_lt(fb, fc) == 1 {
		goto w
	}
W:
	dA = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = dB
	dC = 4680751291570323456
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = dC
	dD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dD
	Fn888(m, b+5008, b+784, b+768)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	kL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = kM
	mK = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = mK
	dE = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dE
	kN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = kN
	Fn2092(m, b+4992, b+752, 86240, 1089648)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	kO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = kT
	Fn1291(m, b+2288, b+736, b+720, b+704)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	kU = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = kV
bC:
	kW = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = kX
bD:
	kY = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = kZ
	goto a0
p:
	jD = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = jE
	goto aZ
by:
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = 2
	mC = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	bt = base.I32_trunc_sat_f64_u(mC)
	if bt != 0 {
		goto bE
	}
	fa = float64(1)
bF:
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = fa
	if bt != 0 {
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = j
	da = int64(*(*uint8)(unsafe.Add(a, uint32(d)+544)))
	mD = *(*float64)(unsafe.Add(a, uint32(d)+536))
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = mD
	db = 4680750192058695680
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = db
	dc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = da
	jS = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = jT
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = dc
	jU = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = jU
	Fn1303(m, b+2704, b+1328, b+1312, b+1296)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	jV = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = jW
	Fn1310(m, b+2688, b+1280)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = 37
	mE = *(*float64)(unsafe.Add(a, uint32(d)+552))
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = mE
	dd = 4680750741814509568
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = dd
	de = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = de
	df = int64(*(*uint8)(unsafe.Add(a, uint32(d)+560)))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = df
	jX = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = jY
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = de
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = jZ
	Fn1303(m, b+2640, b+1264, b+1248, b+1232)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = j1
	Fn361(m, b+2624, l1, b+1216)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	mF = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = mF
	dg = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dg
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = j2
	Fn2092(m, b+4992, b+1200, 86240, 1089504)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = j8
	Fn1291(m, b+2288, b+1184, b+1168, b+1152)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = di
	mG = *(*float64)(unsafe.Add(a, uint32(d)+520))
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = mG
	dj = int64(*(*uint8)(unsafe.Add(a, uint32(d)+528)))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = dj
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = kb
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = di
	Fn1296(m, b+5008, b+1136, b+1120, b+1104)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	kc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = kd
	goto V
bE:
	fa = float64(0)
	goto bF
bz:
	if Y < 6 {
		goto x
	}
	if base.B2i32(Y == 7)&base.B2i32(aF == 0) != 0 {
		goto x
	}
	if Y|128 == 195 {
		goto x
	}
	dr = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = dr
	ds = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = ds
	ku = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = kv
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ds
	Fn651(m, b+5008, b+1088, b+1072)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	kw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = kx
bG:
	dt = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = dt
	du = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = du
	kA = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = kB
	Fn888(m, b+5008, b+1056, b+1040)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dv
	Fn1309(m, b+5008, b+1024)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dx
	Fn361(m, b+2672, l1, b+1008)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	mJ = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = mJ
	dz = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dz
	kC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = kC
	Fn2092(m, b+4992, b+992, 86240, 1089648)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	kD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = kI
	Fn1291(m, b+2288, b+976, b+960, b+944)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = kK
	goto bD
w:
	dm = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = dn
	do = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = do
	dp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dm
	Fn888(m, b+5008, b+880, b+864)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	kj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = kk
	mI = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = mI
	dq = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dq
	kl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = kl
	Fn2092(m, b+4992, b+848, 86240, 1089648)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	km = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = kr
	Fn1291(m, b+2288, b+832, b+816, b+800)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	ks = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = kt
	goto bC
bB:
	if dl == 0 {
		goto W
	}
	kh = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ki
	aI = b + 896
	a0 = *(*int64)(unsafe.Add(a, uint32(aI)+8))
	if a0 != 1 {
		goto bH
	}
	fd = *(*float64)(unsafe.Add(a, uint32(aI)))
	fe = float64(0)
	Z = base.F64_gt(fd, fe) | base.F64_lt(fd, fe)
y:
	if Z == 0 {
		goto W
	}
	goto w
bH:
	ba = *(*float64)(unsafe.Add(a, uint32(aI)))
	if a0&-129 == 67 {
		gL = 0
		gM = *(*int32)(unsafe.Add(a, _consts[0]))
		gN = *(*int32)(unsafe.Add(a, uint32(gM+base.I32_trunc_sat_f64_u(ba))))
		Z = base.B2i32(gN != gL)
		goto y
	}
	if a0 == 4 {
		Z = base.F64_ne(ba, float64(0))
		goto y
	}
	Z = base.B2i32(base.I32_trunc_sat_f64_u(ba) != 0)
	goto y
x:
	ky = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = kz
	goto bG
a1:
	if dF != 72 {
		goto bI
	}
	d9 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = d9
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = j
	lv = int64(*(*uint8)(unsafe.Add(a, uint32(d)+624)))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = lv
	mP = *(*float64)(unsafe.Add(a, uint32(d)+616))
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = mP
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = j
	lw = int64(*(*uint8)(unsafe.Add(a, uint32(d)+608)))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = lw
	mQ = *(*float64)(unsafe.Add(a, uint32(d)+600))
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = mQ
	bQ = 72
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(T<<1)+uint32(_consts[2]))))
	aO = T * 12
	ac = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[3])))
	hj = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[4])))
	if uint32(hj) <= uint32(ac) {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[3]))) = ac + bR
	hk = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(hk+int32(uint32(ac)>>4)))) = uint8(bQ)
	z = ac
bK:
	ad = h + z
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = z + 16
	*(*int32)(unsafe.Add(a, uint32(ad))) = 0
	lx = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ly
	bS = b + 368
	q = *(*float64)(unsafe.Add(a, uint32(bS)))
	ea = *(*int64)(unsafe.Add(a, uint32(bS)+8))
	eb = ea + -1
	if 3 < uint64(eb) {
		goto z
	}
	switch base.I32_wrap_i64(eb) {
	default:
	case 1, 2:
		goto z
	case 3:
		goto bL
	}
	ec = base.I64_reinterpret_f64(q)
	if 18444492273895866367 < uint64(ec) {
		goto bM
	}
	ed = ec
bN:
	am = ed
X:
	ho = 0
	hp = *(*int32)(unsafe.Add(a, _consts[0]))
	bW = hp + z
	*(*int32)(unsafe.Add(a, uint32(bW))) = 1
	if am == 0 {
		goto bO
	}
	ef = am
bP:
	*(*int64)(unsafe.Add(a, uint32(bW+ho)+16)) = ef
	lz = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = lz
	lA = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = lA
	bX = b + 352
	r = *(*float64)(unsafe.Add(a, uint32(bX)))
	eg = *(*int64)(unsafe.Add(a, uint32(bX)+8))
	eh = eg + -1
	if 3 < uint64(eh) {
		goto A
	}
	switch base.I32_wrap_i64(eh) {
	default:
	case 1, 2:
		goto A
	case 3:
		goto bQ
	}
	ei = base.I64_reinterpret_f64(r)
	if 18444492273895866367 < uint64(ei) {
		goto bR
	}
	ej = ei
bS:
	an = ej
Y:
	hs = *(*int32)(unsafe.Add(a, _consts[0]))
	b1 = hs + z
	*(*int32)(unsafe.Add(a, uint32(b1))) = 2
	if an == 0 {
		goto bT
	}
	el = an
bU:
	*(*int64)(unsafe.Add(a, uint32(b1+8)+16)) = el
	lB = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = lB
	lC = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = lC
	b2 = b + 336
	s = *(*float64)(unsafe.Add(a, uint32(b2)))
	em = *(*int64)(unsafe.Add(a, uint32(b2)+8))
	en = em + -1
	if 3 < uint64(en) {
		goto B
	}
	switch base.I32_wrap_i64(en) {
	default:
	case 1, 2:
		goto B
	case 3:
		goto bV
	}
	eo = base.I64_reinterpret_f64(s)
	if 18444492273895866367 < uint64(eo) {
		goto bW
	}
	ep = eo
bX:
	ao = ep
Z:
	hv = *(*int32)(unsafe.Add(a, _consts[0]))
	b6 = hv + z
	*(*int32)(unsafe.Add(a, uint32(b6))) = 3
	if ao == 0 {
		goto bY
	}
	er = ao
bZ:
	*(*int64)(unsafe.Add(a, uint32(b6+16)+16)) = er
	lD = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = lE
	b7 = b + 320
	t = *(*float64)(unsafe.Add(a, uint32(b7)))
	es = *(*int64)(unsafe.Add(a, uint32(b7)+8))
	et = es + -1
	if 3 < uint64(et) {
		goto C
	}
	switch base.I32_wrap_i64(et) {
	default:
	case 1, 2:
		goto C
	case 3:
		goto b0
	}
	eu = base.I64_reinterpret_f64(t)
	if 18444492273895866367 < uint64(eu) {
		goto b1
	}
	ev = eu
b2:
	ap = ev
aa:
	hy = *(*int32)(unsafe.Add(a, _consts[0]))
	cb = hy + z
	*(*int32)(unsafe.Add(a, uint32(cb))) = 4
	if ap == 0 {
		goto b3
	}
	ex = ap
b4:
	*(*int64)(unsafe.Add(a, uint32(cb+24)+16)) = ex
	*(*int32)(unsafe.Add(a, uint32(ad))) = 4
	ey = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = ey
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = base.F64_convert_i32_u(z)
	lF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	lG = *(*int64)(unsafe.Add(a, uint32(l2)))
	lH = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = lH
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = lG
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = lF
	Fn660(m, b+5008, b+304, b+288)
	a = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	lI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = lJ
b5:
	lY = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = lY
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = lZ
	g = f
	goto b
a2:
	lf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = lf
	lg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = lh
	li = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = li
	Fn2092(m, b+5008, b+688, 108488, 1252008)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = a2
	d6 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = d6
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = a2
	d7 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+592)))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = d7
	mN = *(*float64)(unsafe.Add(a, uint32(d)+584))
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = mN
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = d6
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = j
	d8 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+608)))
	mO = *(*float64)(unsafe.Add(a, uint32(d)+600))
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = mO
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = a2
	lj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = lk
	ll = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ll
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d7
	lm = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = lm
	ln = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ln
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d8
	lo = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = lo
	lp = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = lp
	lq = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = lq
	Fn1922(m, b+5008, b+672, b+656, b+640, b+624, b+608, b+592)
	a = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	lr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = lr
	ls = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = ls
	goto bp
a3:
	g2 = Fn1985(m, bv, bu)
	a = m.M
	y = g2
	goto a4
q:
	ai = dH<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto P
a5:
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
	bz = base.I32_trunc_sat_f64_u(base.F64_add(l, float64(-2.251799813685248e+15)))
b7:
	ai = base.I64_extend_i32_u(bz) | -2212217395085312
	goto P
a6:
	dK = 9221120237041090560
	goto a7
ab:
	g3 = 0
	bx = Fn1963(m, g3, 4)
	a = m.M
	g4 = *(*int32)(unsafe.Add(a, _consts[0]))
	aK = bx + g4
	dL = base.I64_trunc_sat_f64_u(base.F64_abs(l))
	*(*int64)(unsafe.Add(a, uint32(aK)+8)) = dL
	*(*int32)(unsafe.Add(a, uint32(aK))) = base.F64_lt(l, float64(0))
	if uint64(dL) < 4294967296 {
		goto b8
	}
	by = 2
b9:
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = by
	bz = bx
	goto b7
b8:
	by = 1
	goto b9
a8:
	dM = -2243003720663040
	goto a9
r:
	aj = dN<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto Q
ba:
	if base.F64_ge(n, float64(0)) == 0 {
		goto ca
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto r
	}
ca:
	if base.F64_ge(n, float64(2.251799813685248e+15)) == 0 {
		goto ac
	}
	if base.F64_lt(n, float64(2.251804108652544e+15)) == 0 {
		goto ac
	}
	bE = base.I32_trunc_sat_f64_u(base.F64_add(n, float64(-2.251799813685248e+15)))
cb:
	aj = base.I64_extend_i32_u(bE) | -2212217395085312
	goto Q
bb:
	dQ = 9221120237041090560
	goto bc
ac:
	g7 = 0
	bC = Fn1963(m, g7, 4)
	a = m.M
	g8 = *(*int32)(unsafe.Add(a, _consts[0]))
	aL = bC + g8
	dR = base.I64_trunc_sat_f64_u(base.F64_abs(n))
	*(*int64)(unsafe.Add(a, uint32(aL)+8)) = dR
	*(*int32)(unsafe.Add(a, uint32(aL))) = base.F64_lt(n, float64(0))
	if uint64(dR) < 4294967296 {
		goto cc
	}
	bD = 2
cd:
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = bD
	bE = bC
	goto cb
cc:
	bD = 1
	goto cd
bd:
	dS = -2243003720663040
	goto be
s:
	ak = dT<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
	goto R
bf:
	if base.F64_ge(o, float64(0)) == 0 {
		goto ce
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto s
	}
ce:
	if base.F64_ge(o, float64(2.251799813685248e+15)) == 0 {
		goto ad
	}
	if base.F64_lt(o, float64(2.251804108652544e+15)) == 0 {
		goto ad
	}
	bJ = base.I32_trunc_sat_f64_u(base.F64_add(o, float64(-2.251799813685248e+15)))
cf:
	ak = base.I64_extend_i32_u(bJ) | -2212217395085312
	goto R
bg:
	dW = 9221120237041090560
	goto bh
ad:
	ha = 0
	bH = Fn1963(m, ha, 4)
	a = m.M
	hb = *(*int32)(unsafe.Add(a, _consts[0]))
	aM = bH + hb
	dX = base.I64_trunc_sat_f64_u(base.F64_abs(o))
	*(*int64)(unsafe.Add(a, uint32(aM)+8)) = dX
	*(*int32)(unsafe.Add(a, uint32(aM))) = base.F64_lt(o, float64(0))
	if uint64(dX) < 4294967296 {
		goto cg
	}
	bI = 2
ch:
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = bI
	bJ = bH
	goto cf
cg:
	bI = 1
	goto ch
bi:
	dY = -2243003720663040
	goto bj
t:
	al = dZ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
	goto S
bk:
	if base.F64_ge(p, float64(0)) == 0 {
		goto ci
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto t
	}
ci:
	if base.F64_ge(p, float64(2.251799813685248e+15)) == 0 {
		goto ae
	}
	if base.F64_lt(p, float64(2.251804108652544e+15)) == 0 {
		goto ae
	}
	bO = base.I32_trunc_sat_f64_u(base.F64_add(p, float64(-2.251799813685248e+15)))
cj:
	al = base.I64_extend_i32_u(bO) | -2212217395085312
	goto S
bl:
	d2 = 9221120237041090560
	goto bm
ae:
	hd = 0
	bM = Fn1963(m, hd, 4)
	a = m.M
	he = *(*int32)(unsafe.Add(a, _consts[0]))
	aN = bM + he
	d3 = base.I64_trunc_sat_f64_u(base.F64_abs(p))
	*(*int64)(unsafe.Add(a, uint32(aN)+8)) = d3
	*(*int32)(unsafe.Add(a, uint32(aN))) = base.F64_lt(p, float64(0))
	if uint64(d3) < 4294967296 {
		goto ck
	}
	bN = 2
cl:
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = bN
	bO = bM
	goto cj
ck:
	bN = 1
	goto cl
bn:
	d4 = -2243003720663040
	goto bo
bI:
	lK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = lK
	lL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = lN
	Fn2092(m, b+5008, b+480, 108488, 1252080)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = a4
	ez = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = ez
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = a4
	eA = int64(*(*uint8)(unsafe.Add(a, uint32(d)+624)))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = eA
	mR = *(*float64)(unsafe.Add(a, uint32(d)+616))
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = mR
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = ez
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = j
	eB = int64(*(*uint8)(unsafe.Add(a, uint32(d)+608)))
	mS = *(*float64)(unsafe.Add(a, uint32(d)+600))
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = mS
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a4
	lO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = lO
	lP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = lP
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = lQ
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = eA
	lR = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = lR
	lS = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = lS
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eB
	lT = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = lT
	lU = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = lU
	lV = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = lV
	Fn1922(m, b+5008, b+464, b+448, b+432, b+416, b+400, b+384)
	a = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	lW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = lW
	lX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = lX
	goto b5
bJ:
	hl = Fn1985(m, bR, bQ)
	a = m.M
	z = hl
	goto bK
z:
	am = ea<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(q)) | -2251799813685248
	goto X
bL:
	if base.F64_ge(q, float64(0)) == 0 {
		goto cm
	}
	if base.F64_lt(q, float64(4.294967296e+09)) != 0 {
		goto z
	}
cm:
	if base.F64_ge(q, float64(2.251799813685248e+15)) == 0 {
		goto af
	}
	if base.F64_lt(q, float64(2.251804108652544e+15)) == 0 {
		goto af
	}
	bV = base.I32_trunc_sat_f64_u(base.F64_add(q, float64(-2.251799813685248e+15)))
cn:
	am = base.I64_extend_i32_u(bV) | -2212217395085312
	goto X
bM:
	ed = 9221120237041090560
	goto bN
af:
	hm = 0
	bT = Fn1963(m, hm, 4)
	a = m.M
	hn = *(*int32)(unsafe.Add(a, _consts[0]))
	aP = bT + hn
	ee = base.I64_trunc_sat_f64_u(base.F64_abs(q))
	*(*int64)(unsafe.Add(a, uint32(aP)+8)) = ee
	*(*int32)(unsafe.Add(a, uint32(aP))) = base.F64_lt(q, float64(0))
	if uint64(ee) < 4294967296 {
		goto co
	}
	bU = 2
cp:
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = bU
	bV = bT
	goto cn
co:
	bU = 1
	goto cp
bO:
	ef = -2243003720663040
	goto bP
A:
	an = eg<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(r)) | -2251799813685248
	goto Y
bQ:
	if base.F64_ge(r, float64(0)) == 0 {
		goto cq
	}
	if base.F64_lt(r, float64(4.294967296e+09)) != 0 {
		goto A
	}
cq:
	if base.F64_ge(r, float64(2.251799813685248e+15)) == 0 {
		goto ag
	}
	if base.F64_lt(r, float64(2.251804108652544e+15)) == 0 {
		goto ag
	}
	b0 = base.I32_trunc_sat_f64_u(base.F64_add(r, float64(-2.251799813685248e+15)))
cr:
	an = base.I64_extend_i32_u(b0) | -2212217395085312
	goto Y
bR:
	ej = 9221120237041090560
	goto bS
ag:
	hq = 0
	bY = Fn1963(m, hq, 4)
	a = m.M
	hr = *(*int32)(unsafe.Add(a, _consts[0]))
	aQ = bY + hr
	ek = base.I64_trunc_sat_f64_u(base.F64_abs(r))
	*(*int64)(unsafe.Add(a, uint32(aQ)+8)) = ek
	*(*int32)(unsafe.Add(a, uint32(aQ))) = base.F64_lt(r, float64(0))
	if uint64(ek) < 4294967296 {
		goto cs
	}
	bZ = 2
ct:
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = bZ
	b0 = bY
	goto cr
cs:
	bZ = 1
	goto ct
bT:
	el = -2243003720663040
	goto bU
B:
	ao = em<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(s)) | -2251799813685248
	goto Z
bV:
	if base.F64_ge(s, float64(0)) == 0 {
		goto cu
	}
	if base.F64_lt(s, float64(4.294967296e+09)) != 0 {
		goto B
	}
cu:
	if base.F64_ge(s, float64(2.251799813685248e+15)) == 0 {
		goto ah
	}
	if base.F64_lt(s, float64(2.251804108652544e+15)) == 0 {
		goto ah
	}
	b5 = base.I32_trunc_sat_f64_u(base.F64_add(s, float64(-2.251799813685248e+15)))
cv:
	ao = base.I64_extend_i32_u(b5) | -2212217395085312
	goto Z
bW:
	ep = 9221120237041090560
	goto bX
ah:
	ht = 0
	b3 = Fn1963(m, ht, 4)
	a = m.M
	hu = *(*int32)(unsafe.Add(a, _consts[0]))
	aR = b3 + hu
	eq = base.I64_trunc_sat_f64_u(base.F64_abs(s))
	*(*int64)(unsafe.Add(a, uint32(aR)+8)) = eq
	*(*int32)(unsafe.Add(a, uint32(aR))) = base.F64_lt(s, float64(0))
	if uint64(eq) < 4294967296 {
		goto cw
	}
	b4 = 2
cx:
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = b4
	b5 = b3
	goto cv
cw:
	b4 = 1
	goto cx
bY:
	er = -2243003720663040
	goto bZ
C:
	ap = es<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(t)) | -2251799813685248
	goto aa
b0:
	if base.F64_ge(t, float64(0)) == 0 {
		goto cy
	}
	if base.F64_lt(t, float64(4.294967296e+09)) != 0 {
		goto C
	}
cy:
	if base.F64_ge(t, float64(2.251799813685248e+15)) == 0 {
		goto ai
	}
	if base.F64_lt(t, float64(2.251804108652544e+15)) == 0 {
		goto ai
	}
	ca = base.I32_trunc_sat_f64_u(base.F64_add(t, float64(-2.251799813685248e+15)))
cz:
	ap = base.I64_extend_i32_u(ca) | -2212217395085312
	goto aa
b1:
	ev = 9221120237041090560
	goto b2
ai:
	hw = 0
	b8 = Fn1963(m, hw, 4)
	a = m.M
	hx = *(*int32)(unsafe.Add(a, _consts[0]))
	aS = b8 + hx
	ew = base.I64_trunc_sat_f64_u(base.F64_abs(t))
	*(*int64)(unsafe.Add(a, uint32(aS)+8)) = ew
	*(*int32)(unsafe.Add(a, uint32(aS))) = base.F64_lt(t, float64(0))
	if uint64(ew) < 4294967296 {
		goto cA
	}
	b9 = 2
cB:
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = b9
	ca = b8
	goto cz
cA:
	b9 = 1
	goto cB
b3:
	ex = -2243003720663040
	goto b4
aD:
	hC = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if hC != 72 {
		goto cC
	}
	cd = h + l1
	l4 = int64(*(*uint8)(unsafe.Add(a, uint32(cd)+416)))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = l4
	mT = *(*float64)(unsafe.Add(a, uint32(cd)+408))
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = mT
	ce = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	cf = 72
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(ce<<1)+uint32(_consts[2]))))
	aT = ce * 12
	ae = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[3])))
	hD = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[4])))
	if uint32(hD) <= uint32(ae) {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[3]))) = ae + cg
	hE = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(hE+int32(uint32(ae)>>4)))) = uint8(cf)
	L = ae
cE:
	af = h + L
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = L + 16
	*(*int32)(unsafe.Add(a, uint32(af))) = 0
	l5 = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = l5
	l6 = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = l6
	ch = b + 192
	u = *(*float64)(unsafe.Add(a, uint32(ch)))
	eC = *(*int64)(unsafe.Add(a, uint32(ch)+8))
	eD = eC + -1
	if 3 < uint64(eD) {
		goto D
	}
	switch base.I32_wrap_i64(eD) {
	default:
	case 1, 2:
		goto D
	case 3:
		goto cF
	}
	eE = base.I64_reinterpret_f64(u)
	if 18444492273895866367 < uint64(eE) {
		goto cG
	}
	eF = eE
cH:
	aq = eF
aj:
	hI = 0
	hJ = *(*int32)(unsafe.Add(a, _consts[0]))
	cl = hJ + L
	*(*int32)(unsafe.Add(a, uint32(cl))) = 1
	if aq == 0 {
		goto cI
	}
	eH = aq
cJ:
	*(*int64)(unsafe.Add(a, uint32(cl+hI)+16)) = eH
	*(*int32)(unsafe.Add(a, uint32(af))) = 1
	eI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = eI
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = base.F64_convert_i32_u(L)
	l7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	l8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l9
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = l8
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = l7
	Fn660(m, b+5008, b+176, b+160)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	goto J
cC:
	ma = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = ma
	mb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = mb
	mc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = mc
	md = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = md
	Fn2092(m, b+5008, b+256, 108488, 1252152)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = a6
	cm = h + l1
	eJ = int64(*(*uint8)(unsafe.Add(a, uint32(cm)+416)))
	mU = *(*float64)(unsafe.Add(a, uint32(cm)+408))
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = mU
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a5
	me = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = me
	mf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = mf
	mg = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = mg
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eJ
	Fn1291(m, b+5008, b+240, b+224, b+208)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	goto J
cD:
	hF = Fn1985(m, cg, cf)
	a = m.M
	L = hF
	goto cE
D:
	aq = eC<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(u)) | -2251799813685248
	goto aj
cF:
	if base.F64_ge(u, float64(0)) == 0 {
		goto cK
	}
	if base.F64_lt(u, float64(4.294967296e+09)) != 0 {
		goto D
	}
cK:
	if base.F64_ge(u, float64(2.251799813685248e+15)) == 0 {
		goto ak
	}
	if base.F64_lt(u, float64(2.251804108652544e+15)) == 0 {
		goto ak
	}
	ck = base.I32_trunc_sat_f64_u(base.F64_add(u, float64(-2.251799813685248e+15)))
cL:
	aq = base.I64_extend_i32_u(ck) | -2212217395085312
	goto aj
cG:
	eF = 9221120237041090560
	goto cH
ak:
	hG = 0
	ci = Fn1963(m, hG, 4)
	a = m.M
	hH = *(*int32)(unsafe.Add(a, _consts[0]))
	aU = ci + hH
	eG = base.I64_trunc_sat_f64_u(base.F64_abs(u))
	*(*int64)(unsafe.Add(a, uint32(aU)+8)) = eG
	*(*int32)(unsafe.Add(a, uint32(aU))) = base.F64_lt(u, float64(0))
	if uint64(eG) < 4294967296 {
		goto cM
	}
	cj = 2
cN:
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = cj
	ck = ci
	goto cL
cM:
	cj = 1
	goto cN
cI:
	eH = -2243003720663040
	goto cJ
as:
	hQ = Fn1985(m, cp, cn)
	a = m.M
	N = hQ
	goto at
j:
	ar = eN<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(v)) | -2251799813685248
	goto I
au:
	if base.F64_ge(v, float64(0)) == 0 {
		goto cO
	}
	if base.F64_lt(v, float64(4.294967296e+09)) != 0 {
		goto j
	}
cO:
	if base.F64_ge(v, float64(2.251799813685248e+15)) == 0 {
		goto al
	}
	if base.F64_lt(v, float64(2.251804108652544e+15)) == 0 {
		goto al
	}
	ct = base.I32_trunc_sat_f64_u(base.F64_add(v, float64(-2.251799813685248e+15)))
cP:
	ar = base.I64_extend_i32_u(ct) | -2212217395085312
	goto I
av:
	eQ = 9221120237041090560
	goto aw
al:
	hR = 0
	cr = Fn1963(m, hR, 4)
	a = m.M
	hS = *(*int32)(unsafe.Add(a, _consts[0]))
	aW = cr + hS
	eR = base.I64_trunc_sat_f64_u(base.F64_abs(v))
	*(*int64)(unsafe.Add(a, uint32(aW)+8)) = eR
	*(*int32)(unsafe.Add(a, uint32(aW))) = base.F64_lt(v, float64(0))
	if uint64(eR) < 4294967296 {
		goto cQ
	}
	cs = 2
cR:
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = cs
	ct = cr
	goto cP
cQ:
	cs = 1
	goto cR
ax:
	eS = -2243003720663040
	goto ay
}
func Fn302(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var eu, b, ev, ew, e, bM, bN, ab, w, ex, ey, ez, eA, f, eB, x int32
	var bO, bP, eC, bQ, eD, bR, ac, eE, eF, bS, eG, c, eH, bT, eI, bU int32
	var bV, eJ, eK, eL, bW, ad, ae, eM, eN, eO, y, eP, bX, bY, eQ, eR int32
	var bZ, eS, b0, b1, eT, eU, af, eV, eW, eX, z, eY, eZ, b2, e0, b3 int32
	var A, b4, ag, ah, e1, e2, e3, B, b5, b6, b7, e4, e5, b8, i, b9 int32
	var ai, aj, e6, e7, e8, C, ca, cb, cc, e9, fa, cd, D, ce, ak, al int32
	var fb, fc, fd, E, cf, cg, fe, ch, ci, am, an, ff, fg, fh, F, cj int32
	var ck, fi, cl, cm, ao, ap, fj, fk, fl, G, fm, cn, fn, fo, co, l int32
	var aq, ar, fp, fq, fr, H, cp, cq, fs, cr, cs, as, at, ft, fu, fv int32
	var I, ct, cu, fw, cv, cw, au, av, fx, fy, fz, J, cx, cy, fA, fB int32
	var fC, cz, cA, aw, ax, fD, fE, fF, K, fG, cB, fH, fI, r, cC, ay int32
	var az, fJ, fK, fL, L, cD, cE, cF, fM, fN, cG, j, cH, aA, aB, fO int32
	var fP, fQ, N, cI, cJ, cK, fR, fS, cL, O, cM, aC, aD, fT, fU, fV int32
	var P, fW, cN, fX, fY, fZ, cO, f0, cP, f1, f2, f3, cQ, cR, aE, Q int32
	var f4, f5, f6, f7, s, f8, cS, R, cT, cU, f9, cV, cW, aF, S, ga int32
	var gb, gc, gd, T, ge, gf, U, cX, cY, cZ, k, gg, gh, c0, gi, gj int32
	var h, gk, t, aG, c1, aH, gl, gm, gn, aI, aJ, aK, gp, gq, c2, c3 int32
	var gr, gs, gt, c4, gu, c5, c6, gv, gw, gx, c7, aL, aM, gy, gz, gA int32
	var V, gB, c8, gC, aN, gD, gE, gF, W, gG, aO, gH, gI, gJ, gK, gL int32
	var gM, gN, gO int32
	var d, c9, da, gP, gQ, gR, gS, aP, db, gT, n, gU, gV, gW, gX, aQ int64
	var gY, gZ, aR, dc, g0, g1, aS, g2, g3, aT, dd, g4, g5, aU, g6, g7 int64
	var aV, de, g8, g9, ha, df, hb, hc, hd, he, aW, dg, hf, hg, hh, dh int64
	var hi, hj, hk, hl, aX, di, hm, hn, dj, ho, hp, hq, hr, hs, ht, hu int64
	var hv, hw, hx, hy, hz, hA, aY, dk, hB, hC, hD, dl, hE, hF, hG, hH int64
	var aZ, dm, hI, hJ, hK, dn, hL, hM, hN, hO, a0, do, hP, hQ, dp, X int64
	var hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0, h1, h2, a1, dq, h3, h4 int64
	var dr, h5, h6, a2, h7, h8, a3, ds, h9, ia, u, ib, ic, a4, dt, id int64
	var ie, Y, ig, ih, a5, du, ii, ij, Z, dv, g, dw, dx, dy, dz, dA int64
	var dB, ik, il, im, in, io, ip, iq, dC, dD, o, dE, ir, is, dF, dG int64
	var it, dH, iu, iv, iw, ix, iy, iz, iA, iB, iC, dI, iD, iE, a6, iF int64
	var iG, a7, dJ, iH, iI, p, iJ, iK, a8, dK, iL, iM, iN, iO, iP, iQ int64
	var iR, iS, iT, dL int64
	var iU, a9, dM, dN, dO, ba, iV, v, dP, dQ, dR, bb, bc, bd, dS, dT float64
	var be, iW, iX, bf, bg, bh, dU, dV, bi, iY, iZ, bj, bk, dW, dX, dY float64
	var bl, i0, bm, dZ, d0, d1, bn, i1, bo, d2, d3, d4, bp, i2, i3, i4 float64
	var bq, d5, d6, d7, br, i5, bs, d8, d9, ea, bt, i6, bu, eb, ec, ed float64
	var bv, i7, i8, bw, ee, ef, eg, bx, i9, ja, jb, by, bz, eh, ei, bA float64
	var jc, jd, bB, bC, bD, ej, ek, bE, je, jf, bF, bG, bH, el, em, bI float64
	var jg, jh, bJ, ji, jj, jk, q, en, eo, ep, bK, jl, jm, aa, eq, er float64
	var es, et, bL, jn float64
	eu = m.G0
	b = eu - 3664
	m.G0 = b
	if 33030144 <= uint32(b+1360) {
		goto x
	}
	ev = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(ev-(b+1360)) < 131073 {
		goto x
	}
	Fn465(m, b+1360)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
x:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = d
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	bM = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(bM<<1)+uint32(_consts[2]))))
	ab = bM * 12
	w = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[3])))
	ex = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[4])))
	if uint32(ex) <= uint32(w) {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[3]))) = w + bN
	ey = *(*int32)(unsafe.Add(a, _consts[5]))
	ez = 37
	*(*uint8)(unsafe.Add(a, uint32(ey+int32(uint32(w)>>4)))) = uint8(ez)
	f = w
af:
	eB = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(eB+f))) = l1
	x = f + 32
	bO = 0
ag:
	bP = 0
	eC = *(*int32)(unsafe.Add(a, _consts[0]))
	bQ = eC + x
	*(*uint8)(unsafe.Add(a, uint32(bQ+-16))) = uint8(bP)
	c9 = 0
	*(*int64)(unsafe.Add(a, uint32(bQ+-24))) = c9
	eD = *(*int32)(unsafe.Add(a, _consts[0]))
	bR = eD + x
	*(*uint8)(unsafe.Add(a, uint32(bR))) = uint8(bP)
	*(*int64)(unsafe.Add(a, uint32(bR+-8))) = c9
	ac = bO + 2
	if 2 != ac {
		x = x + 32
		bO = ac
		goto ag
	}
	eE = 0
	eF = *(*int32)(unsafe.Add(a, _consts[0]))
	bS = eF + f + ac<<4
	*(*int64)(unsafe.Add(a, uint32(bS)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(bS)+16)) = uint8(eE)
	eG = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(eG+f)+4)) = 3
	c = e + f
	iU = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = iU
	da = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(da)
	if uint32(base.I32_wrap_i64(da)) < 3 {
		goto c
	}
	eH = 0
	bT = *(*int32)(unsafe.Add(a, _consts[6]))
	if bT == eH {
		goto c
	}
	if uint32(f) < uint32(bT) {
		goto ah
	}
	eI = *(*int32)(unsafe.Add(a, _consts[8]))
	bU = int32(uint32(f) >> 5)
	bV = eI + bU&134217472 + bU&224
	gP = *(*int64)(unsafe.Add(a, uint32(bV)))
	gQ = *(*int64)(unsafe.Add(a, uint32(bV)+16))
	if gP&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(f)>>4)))%64))&(gQ^-1) == 0 {
		goto c
	}
ah:
	eJ = *(*int32)(unsafe.Add(a, _consts[7]))
	eK = 1
	*(*uint8)(unsafe.Add(a, uint32(eJ+int32(uint32(f)>>9)))) = uint8(eK)
c:
	eL = *(*int32)(unsafe.Add(a, uint32(c)))
	bW = e + eL
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(bW)+16)))
	a9 = *(*float64)(unsafe.Add(a, uint32(bW)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = base.I64_extend_i32_u(ad) & 255
	if 1 < uint32((ad+-1)&255) {
		goto ai
	}
	dM = float64(0)
	if base.F64_gt(a9, dM)|base.F64_lt(a9, dM) != 1 {
		goto d
	}
aj:
	bX = *(*int32)(unsafe.Add(a, uint32(c)))
	bY = e + bX
	iV = *(*float64)(unsafe.Add(a, uint32(bY)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = iV
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = base.F64_convert_i32_u(bX)
	db = int64(*(*uint8)(unsafe.Add(a, uint32(bY)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = db
	gT = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = gT
	Fn2092(m, b+3648, b+1008, 88880, 1139688)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+3648))
	n = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(n)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = v
	if uint32(base.I32_wrap_i64(n)) < 3 {
		goto ak
	}
	eR = 0
	bZ = *(*int32)(unsafe.Add(a, _consts[6]))
	if bZ == eR {
		goto y
	}
	if uint32(f) < uint32(bZ) {
		goto al
	}
	eS = *(*int32)(unsafe.Add(a, _consts[8]))
	b0 = int32(uint32(f) >> 5)
	b1 = eS + b0&134217472 + b0&224
	gU = *(*int64)(unsafe.Add(a, uint32(b1)))
	gV = *(*int64)(unsafe.Add(a, uint32(b1)+16))
	if gU&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(f)>>4)))%64))&(gV^-1) == 0 {
		goto y
	}
al:
	eT = *(*int32)(unsafe.Add(a, _consts[7]))
	eU = 1
	*(*uint8)(unsafe.Add(a, uint32(eT+int32(uint32(f)>>9)))) = uint8(eU)
y:
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = v
am:
	gW = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = gX
	af = b + 992
	aQ = *(*int64)(unsafe.Add(a, uint32(af)+8))
	if aQ != 1 {
		goto an
	}
	dQ = *(*float64)(unsafe.Add(a, uint32(af)))
	dR = float64(0)
	z = base.F64_gt(dQ, dR) | base.F64_lt(dQ, dR)
e:
	if z == 0 {
		goto b
	}
ao:
	eY = 0
	eZ = *(*int32)(unsafe.Add(a, _consts[12]))
	b2 = Fn1963(m, eY, 6)
	a = m.M
	e0 = *(*int32)(unsafe.Add(a, _consts[0]))
	b3 = b2 + e0
	*(*int32)(unsafe.Add(a, uint32(b3)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b3))) = eZ + 340
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = base.F64_convert_i32_u(b2)
b:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	b4 = e + A
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b4)+16)))
	bc = *(*float64)(unsafe.Add(a, uint32(b4)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = base.I64_extend_i32_u(ag) & 255
	if 1 < uint32((ag+-1)&255) {
		goto ap
	}
	bd = float64(0)
	if base.F64_gt(bc, bd)|base.F64_lt(bc, bd) == 1 {
		b6 = A
		goto z
	}
	i = A
	aS = 0
	bf = bd
A:
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aS
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = base.F64_convert_i32_u(i)
	b9 = e + i
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+16)))
	bg = *(*float64)(unsafe.Add(a, uint32(b9)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = base.I64_extend_i32_u(ai) & 255
	if 1 < uint32((ai+-1)&255) {
		goto aq
	}
	bh = float64(0)
	if base.F64_gt(bg, bh)|base.F64_lt(bg, bh) == 1 {
		cb = i
		goto B
	}
	D = i
	aU = 0
	bj = bh
C:
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_u(D)
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aU
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = bj
	ce = e + D
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(ce)+16)))
	bk = *(*float64)(unsafe.Add(a, uint32(ce)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = base.I64_extend_i32_u(ak) & 255
	if 1 < uint32((ak+-1)&255) {
		goto ar
	}
	dW = float64(0)
	if base.F64_gt(bk, dW)|base.F64_lt(bk, dW) == 1 {
		goto D
	}
E:
	df = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = df
as:
	hb = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = hc
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = 37
	ch = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = base.F64_convert_i32_u(ch)
	ci = e + ch
	am = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+16)))
	bm = *(*float64)(unsafe.Add(a, uint32(ci)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = base.I64_extend_i32_u(am) & 255
	if 1 < uint32((am+-1)&255) {
		goto at
	}
	dZ = float64(0)
	if base.F64_gt(bm, dZ)|base.F64_lt(bm, dZ) == 1 {
		goto F
	}
G:
	dh = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = dh
au:
	hi = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = hj
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = 37
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = base.F64_convert_i32_u(cl)
	cm = e + cl
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(cm)+16)))
	bo = *(*float64)(unsafe.Add(a, uint32(cm)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = base.I64_extend_i32_u(ao) & 255
	if 1 < uint32((ao+-1)&255) {
		goto av
	}
	d2 = float64(0)
	if base.F64_gt(bo, d2)|base.F64_lt(bo, d2) == 1 {
		goto H
	}
I:
	dj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = dj
aw:
	ho = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = hx
	Fn194(m, b+1296, b+816, b+800, b+784, b+768, b+752)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = 37
	co = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = base.F64_convert_i32_u(co)
	l = e + co
	hy = int64(*(*uint8)(unsafe.Add(a, uint32(l)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = hy
	i4 = *(*float64)(unsafe.Add(a, uint32(l)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = i4
	bq = *(*float64)(unsafe.Add(a, uint32(l)+8))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = base.I64_extend_i32_u(aq) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = bq
	if 1 < uint32((aq+-1)&255) {
		goto ax
	}
	d5 = float64(0)
	if base.F64_gt(bq, d5)|base.F64_lt(bq, d5) == 1 {
		goto J
	}
K:
	dl = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = dl
ay:
	hE = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = hF
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 37
	cr = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_u(cr)
	cs = e + cr
	as = int32(*(*uint8)(unsafe.Add(a, uint32(cs)+16)))
	bs = *(*float64)(unsafe.Add(a, uint32(cs)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = base.I64_extend_i32_u(as) & 255
	if 1 < uint32((as+-1)&255) {
		goto az
	}
	d8 = float64(0)
	if base.F64_gt(bs, d8)|base.F64_lt(bs, d8) == 1 {
		goto L
	}
M:
	dn = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dn
aA:
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = 37
	cv = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = base.F64_convert_i32_u(cv)
	hL = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = hM
	cw = e + cv
	au = int32(*(*uint8)(unsafe.Add(a, uint32(cw)+16)))
	bu = *(*float64)(unsafe.Add(a, uint32(cw)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = base.I64_extend_i32_u(au) & 255
	if 1 < uint32((au+-1)&255) {
		goto aB
	}
	eb = float64(0)
	if base.F64_gt(bu, eb)|base.F64_lt(bu, eb) == 1 {
		goto N
	}
O:
	dp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = dp
aC:
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = X
	fB = *(*int32)(unsafe.Add(a, uint32(l)))
	hR = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = hS
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = X
	hT = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = h0
	Fn217(m, b+1168, fB, b+640, b+624, b+608, b+592, b+576, b+560)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 37
	cz = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = base.F64_convert_i32_u(cz)
	cA = e + cz
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(cA)+16)))
	bw = *(*float64)(unsafe.Add(a, uint32(cA)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = base.I64_extend_i32_u(aw) & 255
	if 1 < uint32((aw+-1)&255) {
		goto aD
	}
	ee = float64(0)
	if base.F64_gt(bw, ee)|base.F64_lt(bw, ee) == 1 {
		goto P
	}
Q:
	dr = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = dr
aE:
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = h6
	Fn287(m, b+3648, b, b+512)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 37
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	jb = *(*float64)(unsafe.Add(a, uint32(b)+3648))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_u(r)
	cC = e + r
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(cC)+16)))
	by = *(*float64)(unsafe.Add(a, uint32(cC)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = base.I64_extend_i32_u(ay) & 255
	if 1 < uint32((ay+-1)&255) {
		goto aF
	}
	bz = float64(0)
	if base.F64_gt(by, bz)|base.F64_lt(by, bz) == 1 {
		cE = r
		goto R
	}
	j = r
	bB = bz
	u = 0
S:
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(j)
	cH = e + j
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(cH)+16)))
	bC = *(*float64)(unsafe.Add(a, uint32(cH)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = base.I64_extend_i32_u(aA) & 255
	if 1 < uint32((aA+-1)&255) {
		goto aG
	}
	bD = float64(0)
	if base.F64_gt(bC, bD)|base.F64_lt(bC, bD) == 1 {
		cJ = j
		goto T
	}
	O = j
	bF = bD
	Y = 0
U:
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_convert_i32_u(O)
	cM = e + O
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(cM)+16)))
	bG = *(*float64)(unsafe.Add(a, uint32(cM)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = base.I64_extend_i32_u(aC) & 255
	if 1 < uint32((aC+-1)&255) {
		goto aH
	}
	bH = float64(0)
	if base.F64_gt(bG, bH)|base.F64_lt(bG, bH) == 1 {
		goto V
	}
	bJ = bH
	Z = 0
W:
	fY = 0
	fZ = *(*int32)(unsafe.Add(a, _consts[12]))
	cO = Fn1963(m, fY, 6)
	a = m.M
	f0 = *(*int32)(unsafe.Add(a, _consts[0]))
	cP = cO + f0
	*(*int32)(unsafe.Add(a, uint32(cP)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(cP))) = fZ + 341
	dv = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dv
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(cO)
	f1 = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = Y
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = bJ
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+3424)) = jb
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = a2
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = a2
	dz = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = u
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dA
	ik = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = il
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = Y
	im = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = im
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = Z
	in = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = in
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dv
	io = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = io
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = g
	ip = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = iq
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = g
	Fn46(m, b+3408, f1, b+400, b+384, b+368, b+352, b+336, b+320, b+304, b+288, b+272, b+256, b+240, b+224)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	dC = 4678802407210090496
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = dC
	dD = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = dD
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = o
	dE = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	ir = int64(*(*uint32)(unsafe.Add(a, uint32(b)+3416)))
	Fn744(m, b+3648, b+208, b+192, b+176)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(cQ<<1)+uint32(_consts[2]))))
	aE = cQ * 12
	Q = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[3])))
	f4 = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[4])))
	if uint32(f4) <= uint32(Q) {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[3]))) = Q + cR
	f5 = *(*int32)(unsafe.Add(a, _consts[5]))
	f6 = 72
	*(*uint8)(unsafe.Add(a, uint32(f5+int32(uint32(Q)>>4)))) = uint8(f6)
	s = Q
aJ:
	f8 = 0
	cS = *(*int32)(unsafe.Add(a, _consts[0]))
	R = cS + s
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = f8
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = 4
	cT = s + 16
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = cT
	*(*int32)(unsafe.Add(a, uint32(R))) = 0
	base.MemoryFill(m, cS+cT, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(e+s))) = 0
	cU = b + 3632
	f9 = 3
	cV = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(cV<<1)+uint32(_consts[2]))))
	aF = cV * 12
	S = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[3])))
	ga = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[4])))
	if uint32(ga) <= uint32(S) {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[3]))) = S + cW
	gb = *(*int32)(unsafe.Add(a, _consts[5]))
	gc = 7
	*(*uint8)(unsafe.Add(a, uint32(gb+int32(uint32(S)>>4)))) = uint8(gc)
	T = S
aL:
	*(*int64)(unsafe.Add(a, uint32(cU)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(cU))) = base.F64_convert_i32_u(T)
	ge = 0
	gf = *(*int32)(unsafe.Add(a, _consts[0]))
	U = gf + T
	*(*uint16)(unsafe.Add(a, uint32(U)+2)) = uint16(f9)
	*(*uint16)(unsafe.Add(a, uint32(U))) = uint16(ge)
	*(*int64)(unsafe.Add(a, uint32(U)+4)) = 65536
	cX = T + 16
	cY = 2147483647
	if uint32(cX) < uint32(cY) {
		goto aM
	}
	cZ = cY
aN:
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = cZ
	ji = *(*float64)(unsafe.Add(a, uint32(b)+3632))
	k = e + base.I32_trunc_sat_f64_u(ji)
	jj = *(*float64)(unsafe.Add(a, uint32(b)+3648))
	*(*float64)(unsafe.Add(a, uint32(k)+24)) = jj
	is = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(is)
	gg = 1864
	*(*uint16)(unsafe.Add(a, uint32(k)+17)) = uint16(gg)
	*(*float64)(unsafe.Add(a, uint32(k)+32)) = base.F64_convert_i32_u(s)
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = 0
	gh = 3
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(gh)
	c0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[56])))
	if c0 != 0 {
		goto aO
	}
	gi = 0
	gj = m.G0
	h = gj - 32
	m.G0 = h
	gk = *(*int32)(unsafe.Add(a, _consts[0]))
	t = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[57])))
	aG = Fn2053(m, t, t)
	a = m.M
	c1 = t << 3
	if c1 == gi {
		goto aP
	}
	aH = *(*int32)(unsafe.Add(a, _consts[0]))
	gl = *(*int32)(unsafe.Add(a, uint32(aH+aG)+4))
	base.MemoryCopy(m, aH+gl, aH+105360, c1)
aP:
	if t < 1 {
		goto aQ
	}
	gm = 0
	gn = *(*int32)(unsafe.Add(a, _consts[0]))
	aI = 105360
	aJ = gm
	aK = gn
aR:
	dF = *(*int64)(unsafe.Add(a, uint32(aK+aI)))
	if dF&-8796093022208 != -1618481116086272 {
		c2 = aK
		goto aS
	}
	gp = Fn2062(m, base.I32_wrap_i64(dF))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(h)+16)) = base.F64_convert_i32_u(gp)
	dG = 72
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = dG
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = dG
	it = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(h))) = it
	Fn2059(m, aG, aJ, h)
	a = m.M
	gq = *(*int32)(unsafe.Add(a, _consts[0]))
	c2 = gq
aS:
	c3 = aJ + 1
	if t != c3 {
		aI = aI + 8
		aJ = c3
		aK = c2
		goto aR
	}
aQ:
	m.G0 = h + 32
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = base.F64_convert_i32_u(aG)
	dH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dH
	iu = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = iw
	Fn994(m, b+3520, b+160, 1061496, b+144)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
aT:
	if ir == 0 {
		goto aU
	}
	ix = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = iA
	Fn718(m, b+3616, b+128, 88856, b+112, 1231560, 1)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	iB = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = iC
	jk = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = jk
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(dI)
	if uint32(base.I32_wrap_i64(dI)) < 3 {
		goto f
	}
	gt = 0
	c4 = *(*int32)(unsafe.Add(a, _consts[6]))
	if c4 == gt {
		goto f
	}
	if uint32(f) < uint32(c4) {
		goto aV
	}
	gu = *(*int32)(unsafe.Add(a, _consts[8]))
	c5 = int32(uint32(f) >> 5)
	c6 = gu + c5&134217472 + c5&224
	iD = *(*int64)(unsafe.Add(a, uint32(c6)))
	iE = *(*int64)(unsafe.Add(a, uint32(c6)+16))
	if iD&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(f)>>4)))%64))&(iE^-1) == 0 {
		goto f
	}
aV:
	gv = *(*int32)(unsafe.Add(a, _consts[7]))
	gw = 1
	*(*uint8)(unsafe.Add(a, uint32(gv+int32(uint32(f)>>9)))) = uint8(gw)
f:
	gx = *(*int32)(unsafe.Add(a, uint32(c)))
	c7 = e + gx
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c7)+16)))
	q = *(*float64)(unsafe.Add(a, uint32(c7)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = q
	a6 = base.I64_extend_i32_u(aL) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = a6
	if 1 < uint32((aL+-1)&255) {
		goto aW
	}
	en = float64(0)
	if base.F64_gt(q, en)|base.F64_lt(q, en) == 1 {
		goto X
	}
	p = a6
	aa = q
g:
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = p
	if 1 < uint64(p+-1) {
		goto aX
	}
	eq = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	er = float64(0)
	if base.F64_gt(eq, er)|base.F64_lt(eq, er) == 1 {
		goto Y
	}
h:
	gK = *(*int32)(unsafe.Add(a, uint32(c)))
	gL = *(*int32)(unsafe.Add(a, uint32(e+gK)))
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b))) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = iR
	Fn299(m, b+3648, gL, b)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	gN = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if gN == 0 {
		goto aY
	}
	iS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iT
aZ:
	m.G0 = b + 3664
	return
a:
	return
ae:
	eA = Fn1985(m, bN, 37)
	a = m.M
	f = eA
	goto af
d:
	eP = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(eP)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	goto b
ai:
	if ad&255 == 0 {
		goto d
	}
	gR = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = gS
	ae = b + 1024
	aP = *(*int64)(unsafe.Add(a, uint32(ae)+8))
	if aP != 1 {
		goto a0
	}
	dN = *(*float64)(unsafe.Add(a, uint32(ae)))
	dO = float64(0)
	y = base.F64_gt(dN, dO) | base.F64_lt(dN, dO)
i:
	if y != 0 {
		goto aj
	}
	goto d
a0:
	ba = *(*float64)(unsafe.Add(a, uint32(ae)))
	if aP&-129 == 67 {
		eM = 0
		eN = *(*int32)(unsafe.Add(a, _consts[0]))
		eO = *(*int32)(unsafe.Add(a, uint32(eN+base.I32_trunc_sat_f64_u(ba))))
		y = base.B2i32(eO != eM)
		goto i
	}
	if aP == 4 {
		y = base.F64_ne(ba, float64(0))
		goto i
	}
	y = base.B2i32(base.I32_trunc_sat_f64_u(ba) != 0)
	goto i
ak:
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = n
	if 1 < uint64(n+-1) {
		goto a1
	}
	dP = float64(0)
	if base.F64_gt(v, dP)|base.F64_lt(v, dP) == 1 {
		goto ao
	}
	goto b
a1:
	if n == 0 {
		goto b
	}
	goto am
an:
	bb = *(*float64)(unsafe.Add(a, uint32(af)))
	if aQ&-129 == 67 {
		eV = 0
		eW = *(*int32)(unsafe.Add(a, _consts[0]))
		eX = *(*int32)(unsafe.Add(a, uint32(eW+base.I32_trunc_sat_f64_u(bb))))
		z = base.B2i32(eX != eV)
		goto e
	}
	if aQ == 4 {
		z = base.F64_ne(bb, float64(0))
		goto e
	}
	z = base.B2i32(base.I32_trunc_sat_f64_u(bb) != 0)
	goto e
Z:
	i = b8
	aS = 0
	bf = float64(0)
	goto A
z:
	b7 = e + b6
	iW = *(*float64)(unsafe.Add(a, uint32(b7)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = iW
	dc = int64(*(*uint8)(unsafe.Add(a, uint32(b7)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dc
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = g0
	Fn2092(m, b+3648, b+960, 100680, 1139904)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	iX = *(*float64)(unsafe.Add(a, uint32(b)+3648))
	e5 = *(*int32)(unsafe.Add(a, uint32(c)))
	i = e5
	aS = g1
	bf = iX
	goto A
ap:
	if ag&255 == 0 {
		b8 = A
		goto Z
	}
	gY = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = gZ
	ah = b + 976
	aR = *(*int64)(unsafe.Add(a, uint32(ah)+8))
	if aR != 1 {
		goto a2
	}
	dS = *(*float64)(unsafe.Add(a, uint32(ah)))
	dT = float64(0)
	B = base.F64_gt(dS, dT) | base.F64_lt(dS, dT)
j:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if B == 0 {
		b8 = b5
		goto Z
	}
	b6 = b5
	goto z
a2:
	be = *(*float64)(unsafe.Add(a, uint32(ah)))
	if aR&-129 == 67 {
		e1 = 0
		e2 = *(*int32)(unsafe.Add(a, _consts[0]))
		e3 = *(*int32)(unsafe.Add(a, uint32(e2+base.I32_trunc_sat_f64_u(be))))
		B = base.B2i32(e3 != e1)
		goto j
	}
	if aR == 4 {
		B = base.F64_ne(be, float64(0))
		goto j
	}
	B = base.B2i32(base.I32_trunc_sat_f64_u(be) != 0)
	goto j
aa:
	D = cd
	aU = 0
	bj = float64(0)
	goto C
B:
	cc = e + cb
	dd = int64(*(*uint8)(unsafe.Add(a, uint32(cc)+16)))
	iY = *(*float64)(unsafe.Add(a, uint32(cc)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = iY
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dd
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = g4
	Fn2092(m, b+1248, b+928, 100704, 1139976)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	fa = *(*int32)(unsafe.Add(a, uint32(c)))
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	iZ = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	D = fa
	aU = g5
	bj = iZ
	goto C
aq:
	if ai&255 == 0 {
		cd = i
		goto aa
	}
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = g3
	aj = b + 944
	aT = *(*int64)(unsafe.Add(a, uint32(aj)+8))
	if aT != 1 {
		goto a3
	}
	dU = *(*float64)(unsafe.Add(a, uint32(aj)))
	dV = float64(0)
	C = base.F64_gt(dU, dV) | base.F64_lt(dU, dV)
k:
	ca = *(*int32)(unsafe.Add(a, uint32(c)))
	if C == 0 {
		cd = ca
		goto aa
	}
	cb = ca
	goto B
a3:
	bi = *(*float64)(unsafe.Add(a, uint32(aj)))
	if aT&-129 == 67 {
		e6 = 0
		e7 = *(*int32)(unsafe.Add(a, _consts[0]))
		e8 = *(*int32)(unsafe.Add(a, uint32(e7+base.I32_trunc_sat_f64_u(bi))))
		C = base.B2i32(e8 != e6)
		goto k
	}
	if aT == 4 {
		C = base.F64_ne(bi, float64(0))
		goto k
	}
	C = base.B2i32(base.I32_trunc_sat_f64_u(bi) != 0)
	goto k
D:
	cf = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = base.F64_convert_i32_u(cf)
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = 37
	cg = e + cf
	i0 = *(*float64)(unsafe.Add(a, uint32(cg)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = i0
	de = int64(*(*uint8)(unsafe.Add(a, uint32(cg)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = de
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = g8
	Fn2092(m, b+1200, b+896, 100472, 1140048)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ha
	goto as
ar:
	if ak&255 == 0 {
		goto E
	}
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = g7
	al = b + 912
	aV = *(*int64)(unsafe.Add(a, uint32(al)+8))
	if aV != 1 {
		goto a4
	}
	dX = *(*float64)(unsafe.Add(a, uint32(al)))
	dY = float64(0)
	E = base.F64_gt(dX, dY) | base.F64_lt(dX, dY)
l:
	if E == 0 {
		goto E
	}
	goto D
a4:
	bl = *(*float64)(unsafe.Add(a, uint32(al)))
	if aV&-129 == 67 {
		fb = 0
		fc = *(*int32)(unsafe.Add(a, _consts[0]))
		fd = *(*int32)(unsafe.Add(a, uint32(fc+base.I32_trunc_sat_f64_u(bl))))
		E = base.B2i32(fd != fb)
		goto l
	}
	if aV == 4 {
		E = base.F64_ne(bl, float64(0))
		goto l
	}
	E = base.B2i32(base.I32_trunc_sat_f64_u(bl) != 0)
	goto l
F:
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = 37
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = base.F64_convert_i32_u(cj)
	ck = e + cj
	dg = int64(*(*uint8)(unsafe.Add(a, uint32(ck)+16)))
	i1 = *(*float64)(unsafe.Add(a, uint32(ck)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = i1
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dg
	hf = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = hf
	Fn2092(m, b+1152, b+864, 88432, 1140120)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	hg = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = hh
	goto au
at:
	if am&255 == 0 {
		goto G
	}
	hd = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = he
	an = b + 880
	aW = *(*int64)(unsafe.Add(a, uint32(an)+8))
	if aW != 1 {
		goto a5
	}
	d0 = *(*float64)(unsafe.Add(a, uint32(an)))
	d1 = float64(0)
	F = base.F64_gt(d0, d1) | base.F64_lt(d0, d1)
m:
	if F == 0 {
		goto G
	}
	goto F
a5:
	bn = *(*float64)(unsafe.Add(a, uint32(an)))
	if aW&-129 == 67 {
		ff = 0
		fg = *(*int32)(unsafe.Add(a, _consts[0]))
		fh = *(*int32)(unsafe.Add(a, uint32(fg+base.I32_trunc_sat_f64_u(bn))))
		F = base.B2i32(fh != ff)
		goto m
	}
	if aW == 4 {
		F = base.F64_ne(bn, float64(0))
		goto m
	}
	F = base.B2i32(base.I32_trunc_sat_f64_u(bn) != 0)
	goto m
H:
	fm = *(*int32)(unsafe.Add(a, uint32(c)))
	cn = e + fm
	i2 = *(*float64)(unsafe.Add(a, uint32(cn)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = i2
	di = int64(*(*uint8)(unsafe.Add(a, uint32(cn)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = di
	hm = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = hm
	Fn2092(m, b+3648, b+832, 100504, 1140192)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	hn = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = hn
	i3 = *(*float64)(unsafe.Add(a, uint32(b)+3648))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = i3
	goto aw
av:
	if ao&255 == 0 {
		goto I
	}
	hk = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = hl
	ap = b + 848
	aX = *(*int64)(unsafe.Add(a, uint32(ap)+8))
	if aX != 1 {
		goto a6
	}
	d3 = *(*float64)(unsafe.Add(a, uint32(ap)))
	d4 = float64(0)
	G = base.F64_gt(d3, d4) | base.F64_lt(d3, d4)
n:
	if G == 0 {
		goto I
	}
	goto H
a6:
	bp = *(*float64)(unsafe.Add(a, uint32(ap)))
	if aX&-129 == 67 {
		fj = 0
		fk = *(*int32)(unsafe.Add(a, _consts[0]))
		fl = *(*int32)(unsafe.Add(a, uint32(fk+base.I32_trunc_sat_f64_u(bp))))
		G = base.B2i32(fl != fj)
		goto n
	}
	if aX == 4 {
		G = base.F64_ne(bp, float64(0))
		goto n
	}
	G = base.B2i32(base.I32_trunc_sat_f64_u(bp) != 0)
	goto n
J:
	cp = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_u(cp)
	cq = e + cp
	dk = int64(*(*uint8)(unsafe.Add(a, uint32(cq)+16)))
	i5 = *(*float64)(unsafe.Add(a, uint32(cq)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = i5
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dk
	hB = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = hB
	Fn2092(m, b+1232, b+720, 100704, 1233216)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	hC = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = hD
	goto ay
ax:
	if aq&255 == 0 {
		goto K
	}
	hz = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = hA
	ar = b + 736
	aY = *(*int64)(unsafe.Add(a, uint32(ar)+8))
	if aY != 1 {
		goto a7
	}
	d6 = *(*float64)(unsafe.Add(a, uint32(ar)))
	d7 = float64(0)
	H = base.F64_gt(d6, d7) | base.F64_lt(d6, d7)
o:
	if H == 0 {
		goto K
	}
	goto J
a7:
	br = *(*float64)(unsafe.Add(a, uint32(ar)))
	if aY&-129 == 67 {
		fp = 0
		fq = *(*int32)(unsafe.Add(a, _consts[0]))
		fr = *(*int32)(unsafe.Add(a, uint32(fq+base.I32_trunc_sat_f64_u(br))))
		H = base.B2i32(fr != fp)
		goto o
	}
	if aY == 4 {
		H = base.F64_ne(br, float64(0))
		goto o
	}
	H = base.B2i32(base.I32_trunc_sat_f64_u(br) != 0)
	goto o
L:
	ct = *(*int32)(unsafe.Add(a, uint32(c)))
	cu = e + ct
	dm = int64(*(*uint8)(unsafe.Add(a, uint32(cu)+16)))
	i6 = *(*float64)(unsafe.Add(a, uint32(cu)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = i6
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = base.F64_convert_i32_u(ct)
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dm
	hI = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = hI
	Fn2092(m, b+1184, b+688, 106064, 1233288)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = hK
	goto aA
az:
	if as&255 == 0 {
		goto M
	}
	hG = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = hH
	at = b + 704
	aZ = *(*int64)(unsafe.Add(a, uint32(at)+8))
	if aZ != 1 {
		goto a8
	}
	d9 = *(*float64)(unsafe.Add(a, uint32(at)))
	ea = float64(0)
	I = base.F64_gt(d9, ea) | base.F64_lt(d9, ea)
p:
	if I == 0 {
		goto M
	}
	goto L
a8:
	bt = *(*float64)(unsafe.Add(a, uint32(at)))
	if aZ&-129 == 67 {
		ft = 0
		fu = *(*int32)(unsafe.Add(a, _consts[0]))
		fv = *(*int32)(unsafe.Add(a, uint32(fu+base.I32_trunc_sat_f64_u(bt))))
		I = base.B2i32(fv != ft)
		goto p
	}
	if aZ == 4 {
		I = base.F64_ne(bt, float64(0))
		goto p
	}
	I = base.B2i32(base.I32_trunc_sat_f64_u(bt) != 0)
	goto p
N:
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = 37
	cx = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = base.F64_convert_i32_u(cx)
	cy = e + cx
	do = int64(*(*uint8)(unsafe.Add(a, uint32(cy)+16)))
	i7 = *(*float64)(unsafe.Add(a, uint32(cy)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = i7
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = do
	hP = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = hP
	Fn2092(m, b+3648, b+656, 106080, 1233360)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = hQ
	i8 = *(*float64)(unsafe.Add(a, uint32(b)+3648))
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = i8
	goto aC
aB:
	if au&255 == 0 {
		goto O
	}
	hN = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = hO
	av = b + 672
	a0 = *(*int64)(unsafe.Add(a, uint32(av)+8))
	if a0 != 1 {
		goto a9
	}
	ec = *(*float64)(unsafe.Add(a, uint32(av)))
	ed = float64(0)
	J = base.F64_gt(ec, ed) | base.F64_lt(ec, ed)
q:
	if J == 0 {
		goto O
	}
	goto N
a9:
	bv = *(*float64)(unsafe.Add(a, uint32(av)))
	if a0&-129 == 67 {
		fx = 0
		fy = *(*int32)(unsafe.Add(a, _consts[0]))
		fz = *(*int32)(unsafe.Add(a, uint32(fy+base.I32_trunc_sat_f64_u(bv))))
		J = base.B2i32(fz != fx)
		goto q
	}
	if a0 == 4 {
		J = base.F64_ne(bv, float64(0))
		goto q
	}
	J = base.B2i32(base.I32_trunc_sat_f64_u(bv) != 0)
	goto q
P:
	fG = *(*int32)(unsafe.Add(a, uint32(c)))
	cB = e + fG
	i9 = *(*float64)(unsafe.Add(a, uint32(cB)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = i9
	dq = int64(*(*uint8)(unsafe.Add(a, uint32(cB)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dq
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = h3
	Fn2092(m, b+3648, b+528, 106176, 1233432)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = h4
	ja = *(*float64)(unsafe.Add(a, uint32(b)+3648))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = ja
	goto aE
aD:
	if aw&255 == 0 {
		goto Q
	}
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = h2
	ax = b + 544
	a1 = *(*int64)(unsafe.Add(a, uint32(ax)+8))
	if a1 != 1 {
		goto ba
	}
	ef = *(*float64)(unsafe.Add(a, uint32(ax)))
	eg = float64(0)
	K = base.F64_gt(ef, eg) | base.F64_lt(ef, eg)
r:
	if K == 0 {
		goto Q
	}
	goto P
ba:
	bx = *(*float64)(unsafe.Add(a, uint32(ax)))
	if a1&-129 == 67 {
		fD = 0
		fE = *(*int32)(unsafe.Add(a, _consts[0]))
		fF = *(*int32)(unsafe.Add(a, uint32(fE+base.I32_trunc_sat_f64_u(bx))))
		K = base.B2i32(fF != fD)
		goto r
	}
	if a1 == 4 {
		K = base.F64_ne(bx, float64(0))
		goto r
	}
	K = base.B2i32(base.I32_trunc_sat_f64_u(bx) != 0)
	goto r
ab:
	j = cG
	bB = float64(0)
	u = 0
	goto S
R:
	cF = e + cE
	jc = *(*float64)(unsafe.Add(a, uint32(cF)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = jc
	ds = int64(*(*uint8)(unsafe.Add(a, uint32(cF)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ds
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = h9
	Fn2092(m, b+3648, b+480, 89776, 1233504)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	ia = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	jd = *(*float64)(unsafe.Add(a, uint32(b)+3648))
	fN = *(*int32)(unsafe.Add(a, uint32(c)))
	j = fN
	bB = jd
	u = ia
	goto S
aF:
	if ay&255 == 0 {
		cG = r
		goto ab
	}
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = h8
	az = b + 496
	a3 = *(*int64)(unsafe.Add(a, uint32(az)+8))
	if a3 != 1 {
		goto bb
	}
	eh = *(*float64)(unsafe.Add(a, uint32(az)))
	ei = float64(0)
	L = base.F64_gt(eh, ei) | base.F64_lt(eh, ei)
s:
	cD = *(*int32)(unsafe.Add(a, uint32(c)))
	if L == 0 {
		cG = cD
		goto ab
	}
	cE = cD
	goto R
bb:
	bA = *(*float64)(unsafe.Add(a, uint32(az)))
	if a3&-129 == 67 {
		fJ = 0
		fK = *(*int32)(unsafe.Add(a, _consts[0]))
		fL = *(*int32)(unsafe.Add(a, uint32(fK+base.I32_trunc_sat_f64_u(bA))))
		L = base.B2i32(fL != fJ)
		goto s
	}
	if a3 == 4 {
		L = base.F64_ne(bA, float64(0))
		goto s
	}
	L = base.B2i32(base.I32_trunc_sat_f64_u(bA) != 0)
	goto s
ac:
	O = cL
	bF = float64(0)
	Y = 0
	goto U
T:
	cK = e + cJ
	je = *(*float64)(unsafe.Add(a, uint32(cK)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = je
	dt = int64(*(*uint8)(unsafe.Add(a, uint32(cK)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dt
	id = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = id
	Fn2092(m, b+3648, b+448, 89328, 1233576)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	ie = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	jf = *(*float64)(unsafe.Add(a, uint32(b)+3648))
	fS = *(*int32)(unsafe.Add(a, uint32(c)))
	O = fS
	bF = jf
	Y = ie
	goto U
aG:
	if aA&255 == 0 {
		cL = j
		goto ac
	}
	ib = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ic
	aB = b + 464
	a4 = *(*int64)(unsafe.Add(a, uint32(aB)+8))
	if a4 != 1 {
		goto bc
	}
	ej = *(*float64)(unsafe.Add(a, uint32(aB)))
	ek = float64(0)
	N = base.F64_gt(ej, ek) | base.F64_lt(ej, ek)
t:
	cI = *(*int32)(unsafe.Add(a, uint32(c)))
	if N == 0 {
		cL = cI
		goto ac
	}
	cJ = cI
	goto T
bc:
	bE = *(*float64)(unsafe.Add(a, uint32(aB)))
	if a4&-129 == 67 {
		fO = 0
		fP = *(*int32)(unsafe.Add(a, _consts[0]))
		fQ = *(*int32)(unsafe.Add(a, uint32(fP+base.I32_trunc_sat_f64_u(bE))))
		N = base.B2i32(fQ != fO)
		goto t
	}
	if a4 == 4 {
		N = base.F64_ne(bE, float64(0))
		goto t
	}
	N = base.B2i32(base.I32_trunc_sat_f64_u(bE) != 0)
	goto t
ad:
	bJ = float64(0)
	Z = 0
	goto W
V:
	fW = *(*int32)(unsafe.Add(a, uint32(c)))
	cN = e + fW
	jg = *(*float64)(unsafe.Add(a, uint32(cN)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = jg
	du = int64(*(*uint8)(unsafe.Add(a, uint32(cN)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = du
	ii = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ii
	Fn2092(m, b+3648, b+416, 89304, 1233648)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	ij = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	jh = *(*float64)(unsafe.Add(a, uint32(b)+3648))
	bJ = jh
	Z = ij
	goto W
aH:
	if aC&255 == 0 {
		goto ad
	}
	ig = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ih
	aD = b + 432
	a5 = *(*int64)(unsafe.Add(a, uint32(aD)+8))
	if a5 != 1 {
		goto bd
	}
	el = *(*float64)(unsafe.Add(a, uint32(aD)))
	em = float64(0)
	P = base.F64_gt(el, em) | base.F64_lt(el, em)
u:
	if P == 0 {
		goto ad
	}
	goto V
bd:
	bI = *(*float64)(unsafe.Add(a, uint32(aD)))
	if a5&-129 == 67 {
		fT = 0
		fU = *(*int32)(unsafe.Add(a, _consts[0]))
		fV = *(*int32)(unsafe.Add(a, uint32(fU+base.I32_trunc_sat_f64_u(bI))))
		P = base.B2i32(fV != fT)
		goto u
	}
	if a5 == 4 {
		P = base.F64_ne(bI, float64(0))
		goto u
	}
	P = base.B2i32(base.I32_trunc_sat_f64_u(bI) != 0)
	goto u
aI:
	f7 = Fn1985(m, cR, 72)
	a = m.M
	s = f7
	goto aJ
aK:
	gd = Fn1985(m, cW, 7)
	a = m.M
	T = gd
	goto aL
aM:
	cZ = cX
	goto aN
aO:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(c0)
	goto aT
aU:
	Fn1983(m, 42, 72808)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	gB = *(*int32)(unsafe.Add(a, uint32(c)))
	c8 = e + gB
	jl = *(*float64)(unsafe.Add(a, uint32(c8)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = jl
	dJ = int64(*(*uint8)(unsafe.Add(a, uint32(c8)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dJ
	iH = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = iH
	Fn2092(m, b+3648, b+80, 106528, 1238328)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	iI = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	jm = *(*float64)(unsafe.Add(a, uint32(b)+3648))
	p = iI
	aa = jm
	goto g
aW:
	if aL&255 == 0 {
		p = 0
		aa = q
		goto g
	}
	iF = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = iG
	aM = b + 96
	a7 = *(*int64)(unsafe.Add(a, uint32(aM)+8))
	if a7 != 1 {
		goto be
	}
	eo = *(*float64)(unsafe.Add(a, uint32(aM)))
	ep = float64(0)
	V = base.F64_gt(eo, ep) | base.F64_lt(eo, ep)
v:
	if V == 0 {
		p = a6
		aa = q
		goto g
	}
	goto X
be:
	bK = *(*float64)(unsafe.Add(a, uint32(aM)))
	if a7&-129 == 67 {
		gy = 0
		gz = *(*int32)(unsafe.Add(a, _consts[0]))
		gA = *(*int32)(unsafe.Add(a, uint32(gz+base.I32_trunc_sat_f64_u(bK))))
		V = base.B2i32(gA != gy)
		goto v
	}
	if a7 == 4 {
		V = base.F64_ne(bK, float64(0))
		goto v
	}
	V = base.B2i32(base.I32_trunc_sat_f64_u(bK) != 0)
	goto v
Y:
	gG = *(*int32)(unsafe.Add(a, uint32(c)))
	aO = e + gG
	jn = *(*float64)(unsafe.Add(a, uint32(aO)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = jn
	dK = int64(*(*uint8)(unsafe.Add(a, uint32(aO)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = iL
	Fn2092(m, b+1264, b+48, 106528, 1238976)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	gI = *(*int32)(unsafe.Add(a, uint32(aO)))
	iM = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = iP
	Fn160(m, b+3648, gI, b+32, b+16)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	goto h
aX:
	if p == 0 {
		goto h
	}
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = iK
	aN = b + 64
	a8 = *(*int64)(unsafe.Add(a, uint32(aN)+8))
	if a8 != 1 {
		goto bf
	}
	es = *(*float64)(unsafe.Add(a, uint32(aN)))
	et = float64(0)
	W = base.F64_gt(es, et) | base.F64_lt(es, et)
w:
	if W == 0 {
		goto h
	}
	goto Y
bf:
	bL = *(*float64)(unsafe.Add(a, uint32(aN)))
	if a8&-129 == 67 {
		gD = 0
		gE = *(*int32)(unsafe.Add(a, _consts[0]))
		gF = *(*int32)(unsafe.Add(a, uint32(gE+base.I32_trunc_sat_f64_u(bL))))
		W = base.B2i32(gF != gD)
		goto w
	}
	if a8 == 4 {
		W = base.F64_ne(bL, float64(0))
		goto w
	}
	W = base.B2i32(base.I32_trunc_sat_f64_u(bL) != 0)
	goto w
aY:
	dL = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dL
	*(*int64)(unsafe.Add(a, uint32(l0))) = dL
	goto aZ
}
func Fn907(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, wR, wS, b, c, aB, fr, d, wT, bI, jf, wU, wV, jg, fs, wW int32
	var jh, t, wX, ji, dB, ft, aC, wY, wZ, w0, w1, w2, w3, w4, bJ, jj int32
	var fu, w5, jk, jl, w6, w7, w8, jm, jn, jo, jp, fv, w9, jq, u, xa int32
	var jr, dC, fw, aD, xb, xc, xd, xe, xf, xg, xh, bK, js, fx, xi, jt int32
	var ju, xj, xk, xl, xm, jv, xn, xo, jw, fy, xp, jx, v, xq, jy, dD int32
	var fz, aE, xr, xs, xt, xu, xv, xw, xx, bL, jz, fA, xy, jA, jB, xz int32
	var xA, xB, xC, jC, jD, jE, fB, xD, jF, w, xE, jG, dE, fC, aF, xF int32
	var xG, xH, xI, xJ, xK, xL, bM, jH, fD, xM, jI, jJ, xN, xO, jK, jL int32
	var xP, xQ, jM, fE, xR, jN, x, xS, jO, dF, fF, aG, xT, xU, xV, xW int32
	var xX, xY, xZ, bN, jP, fG, x0, jQ, jR, x1, x2, x3, x4, jS, jT, jU int32
	var fH, x5, jV, y, x6, jW, dG, fI, aH, x7, x8, x9, ya, yb, yc, yd int32
	var bO, jX, fJ, ye, jY, jZ, yf, yg, yh, yi, fK, dH, dI, j0, yj, yk int32
	var j1, fL, yl, j2, z, ym, j3, dJ, fM, aI, yn, yo, yp, yq, yr, ys int32
	var yt, bP, j4, fN, yu, j5, j6, yv, yw, yx, yy, yz, dK, j7, fO, j8 int32
	var yA, yB, j9, ka, yC, kb, kc, yD, yE, yF, kd, fP, ke, yG, yH, yI int32
	var kf, yJ, yK, yL, kg, fQ, kh, ki, yM, kj, yN, yO, yP, kk, fR, kl int32
	var km, yQ, dL, kn, yR, ko, yS, yT, kp, fS, yU, kq, A, yV, kr, dM int32
	var fT, aJ, yW, yX, yY, yZ, y0, y1, y2, bQ, ks, fU, y3, kt, ku, y4 int32
	var y5, y6, y7, kv, fV, kw, kx, fW, y8, ky, B, y9, kz, dN, fX, aK int32
	var za, zb, zc, zd, ze, zf, zg, bR, kA, fY, zh, kB, kC, zi, zj, dO int32
	var zk, dP, kD, kE, kF, kG, zl, bS, kH, kI, kJ, kK, zm, kL, zn, kM int32
	var fZ, zo, kN, f0, kO, zp, zq, kP, f1, zr, kQ, C, zs, kR, dQ, f2 int32
	var aL, zt, zu, zv, zw, zx, zy, zz, bT, kS, f3, zA, kT, kU, zB, zC int32
	var zD, zE, zF, kV, zG, zH, kW, f4, zI, kX, D, zJ, kY, dR, f5, aM int32
	var zK, zL, zM, zN, zO, zP, zQ, bU, kZ, f6, zR, k0, k1, zS, zT, zU int32
	var zV, zW, k2, k3, k4, k5, k6, zX, zY, k7, f7, zZ, k8, E, z0, k9 int32
	var dS, f8, aN, z1, z2, z3, z4, z5, z6, z7, bV, la, f9, z8, lb, lc int32
	var z9, Aa, Ab, Ac, dT, Ad, ld, le, aO, ga, Ae, Af, Ag, lf, Ah, lg int32
	var Ai, Aj, lh, Ak, li, gb, Al, lj, F, Am, lk, dU, gc, aP, An, Ao int32
	var Ap, Aq, Ar, As, At, bW, ll, gd, Au, lm, ln, Av, Aw, Ax, lo, Ay int32
	var Az, aQ, ge, lp, lq, lr, ls, AA, AB, lt, gf, AC, lu, G, AD, lv int32
	var dV, gg, aR, AE, AF, AG, AH, AI, AJ, AK, bX, lw, gh, AL, lx, ly int32
	var AM, AN, lz, AO, bY, lA, aS, AP, AQ, AR, lB, AS, lC, lD, lE, lF int32
	var AT, AU, lG, gi, AV, lH, H, AW, lI, dW, gj, aT, AX, AY, AZ, A0 int32
	var A1, A2, A3, bZ, lJ, gk, A4, lK, lL, A5, A6, lM, lN, A7, lO, gl int32
	var A8, A9, lP, Ba, Bb, lQ, gm, Bc, lR, I, Bd, lS, dX, gn, aU, Be int32
	var Bf, Bg, Bh, Bi, Bj, Bk, b0, lT, gp, Bl, lU, lV, Bm, Bn, Bo, lW int32
	var Bp, lX, lY, lZ, gq, Bq, l3, J, Br, l4, dY, gr, aV, Bs, Bt, Bu int32
	var Bv, Bw, Bx, By, b1, l5, gs, Bz, l6, l7, BA, BB, l8, l9, ma, BC int32
	var BD, mb, gt, BE, mc, K, BF, md, dZ, gu, aW, BG, BH, BI, BJ, BK int32
	var BL, BM, b2, me, gv, BN, mf, mg, BO, BP, BQ, BR, mh, mi, mj, gw int32
	var BS, mk, L, BT, ml, d0, gx, aX, BU, BV, BW, BX, BY, BZ, B0, b3 int32
	var mm, gy, B1, mn, mo, B2, B3, mp, mq, B4, mr, gz, B5, ms, N, B6 int32
	var mt, d1, gA, aY, B7, B8, B9, Ca, Cb, Cc, Cd, b4, mu, gB, Ce, mv int32
	var mw, Cf, Cg, Ch, Ci, mx, Cj, my, Ck, Cl, mz, gC, Cm, mA, O, Cn int32
	var mB, d2, gD, aZ, Co, Cp, Cq, Cr, Cs, Ct, Cu, b5, mC, gE, Cv, mD int32
	var mE, Cw, Cx, Cy, Cz, mF, mG, mH, gF, CA, mI, P, CB, mJ, d3, gG int32
	var a0, CC, CD, CE, CF, CG, CH, CI, b6, mK, gH, CJ, mL, mM, CK, CL int32
	var mN, mO, CM, mP, gI, CN, mQ, Q, CO, mR, d4, gJ, a1, CP, CQ, CR int32
	var CS, CT, CU, CV, b7, mS, gK, CW, mT, mU, CX, CY, CZ, mV, C0, C1 int32
	var mW, C2, mX, C3, mY, mZ, d5, m0, C4, C5, m1, gL, C6, m2, R, C7 int32
	var m3, d6, gM, a2, C8, C9, Da, Db, Dc, Dd, De, b8, m4, gN, Df, m5 int32
	var m6, Dg, Dh, Di, Dj, m7, m8, m9, gO, Dk, na, S, Dl, nb, d7, gP int32
	var a3, Dm, Dn, Do, Dp, Dq, Dr, Ds, b9, nc, gQ, Dt, nd, ne, Du, Dv int32
	var Dw, nf, Dx, ng, nh, ni, gR, Dy, nj, T, Dz, nk, d8, gS, a4, DA int32
	var DB, DC, DD, DE, DF, DG, ca, nl, gT, DH, nm, nn, DI, DJ, DK, gU int32
	var no, DL, np, d9, nq, DM, nr, gV, DN, ns, U, DO, nt, ea, gW, a5 int32
	var DP, DQ, DR, DS, DT, DU, DV, cb, nu, gX, DW, nv, nw, DX, DY, DZ int32
	var D0, nx, D1, ny, D2, D3, nz, gY, D4, nA, V, D5, nB, eb, gZ, a6 int32
	var D6, D7, D8, D9, Ea, Eb, Ec, cc, nC, g0, Ed, nD, nE, Ee, Ef, Eg int32
	var Eh, Ei, nF, nG, ec, Ej, Ek, El, Em, nH, En, nI, nJ, cd, ed, nK int32
	var ee, g1, nL, g2, Eo, nM, Ep, nN, nO, ef, nP, Eq, Er, nQ, g3, Es int32
	var nR, W, Et, nS, eg, g4, a7, Eu, Ev, Ew, Ex, Ey, Ez, EA, ce, nT int32
	var g5, EB, nU, nV, EC, ED, EE, EF, g6, nW, nX, g7, EG, nY, X, EH int32
	var nZ, eh, g8, a8, EI, EJ, EK, EL, EM, EN, EO, cf, n0, g9, EP, n1 int32
	var n2, EQ, ER, ES, ET, n3, n4, ei, n5, EU, n6, ha, EV, n7, Y, EW int32
	var n8, ej, hb, a9, EX, EY, EZ, E0, E1, E2, E3, cg, n9, hc, E4, oa int32
	var ob, E5, E6, E7, E8, E9, oc, Fa, Fb, od, hd, Fc, oe, Z, Fd, of int32
	var ek, he, ba, Fe, Ff, Fg, Fh, Fi, Fj, Fk, ch, og, hf, Fl, oh, oi int32
	var Fm, Fn, Fo, Fp, Fq, oj, el, ok, Fr, ol, hg, Fs, om, aa, Ft, on int32
	var em, hh, bb, Fu, Fv, Fw, Fx, Fy, Fz, FA, ci, oo, hi, FB, op, oq int32
	var FC, FD, FE, FF, or, os, en, FG, FH, FI, ot, ou, FJ, ov, ow, eo int32
	var FK, FL, FM, ox, hj, FN, oy, oz, oA, hk, cj, oB, oC, ep, eq, hl int32
	var hm, oD, hn, ck, oE, oF, er, FO, FP, FQ, ho, oG, oH, oI, oJ, oK int32
	var oL, oM, FR, oN, oO, FS, es, hp, bc, oP, FT, FU, oQ, ab, et, k int32
	var o, hq, oR, eu, FV, FW, oS, FX, oT, oU, FY, FZ, oV, ev, oW, F0 int32
	var F1, F2, oX, hr, oY, F3, F4, F5, oZ, F6, F7, o0, hs, o1, F8, F9 int32
	var Ga, o2, Gb, Gc, o3, ht, o4, o5, Gd, o6, o7, o8, o9, Ge, Gf, pa int32
	var hu, pb, pc, Gg, pd, Gh, Gi, pe, hv, pf, pg, Gj, ph, pi, Gk, Gl int32
	var Gm, pj, hw, pk, Gn, Go, Gp, pl, Gq, pm, Gr, Gs, Gt, pn, hx, po int32
	var Gu, Gv, Gw, pp, Gx, Gy, Gz, pq, hy, pr, GA, GB, GC, ps, GD, GE int32
	var GF, pt, hz, pu, GG, GH, GI, ew, pv, GJ, GK, pw, hA, GL, px, ac int32
	var GM, py, ex, hB, bd, GN, GO, GP, GQ, GR, GS, GT, cl, pz, hC, GU int32
	var pA, pB, GV, GW, GX, pC, pD, pE, hD, GY, pF, ad, GZ, pG, ey, hE int32
	var be, G1, G2, G3, G4, G5, G6, G7, cm, pH, hF, G8, pI, pJ, G9, Ha int32
	var pK, pL, pM, pN, pO, Hb, Hc, pP, hG, Hd, pQ, ae, He, pR, ez, hH int32
	var bf, Hf, Hg, Hh, Hi, Hj, Hk, Hl, cn, pS, hI, Hm, pT, pU, Hn, Ho int32
	var pV, hJ, pW, Hp, Hq, Hr, pX, hK, pY, pZ, Hs, Ht, p0, hL, hM, p1 int32
	var Hu, p2, Hv, Hw, p3, hN, Hx, p4, af, Hy, p5, eA, hO, bg, Hz, HA int32
	var HB, HC, HD, HE, HF, co, p6, hP, HG, p7, p8, HH, HI, eB, HJ, eC int32
	var p9, qa, qb, qc, HK, cp, qd, qe, qf, qg, HL, qh, HM, qi, hQ, HN int32
	var qj, hR, HO, eD, qk, HP, ql, qm, l, eE, HQ, eF, q, eG, HR, qn int32
	var HS, HT, HU, qo, qp, hS, hT, qq, eH, qr, HV, qs, hU, qt, HW, qu int32
	var qv, hV, qw, qx, qy, HX, HY, qz, qA, qB, bh, r, qC, HZ, H0, H1 int32
	var qD, hW, qE, H2, H3, H4, qF, H5, H6, H7, qG, hX, qH, H8, H9, Ia int32
	var qI, Ib, Ic, qJ, e, Id, hY, qK, qL, Ie, If, Ig, qM, Ih, Ii, qN int32
	var f, Ij, hZ, qO, qP, Ik, Il, Im, qQ, In, Io, h0, Ip, qR, h1, Iq int32
	var Ir, Is, qS, It, Iu, Iv, qT, h2, qU, Iw, Ix, Iy, qV, qW, Iz, IA int32
	var qX, h3, qY, qZ, IB, q0, IC, ID, IE, q1, h4, q2, q3, IF, IG, IH int32
	var II, h5, IJ, eI, p, IK, q4, IL, q5, q6, ag, q7, IM, IN, q8, h6 int32
	var IO, q9, ah, IP, ra, eJ, h7, bi, IQ, IR, IS, IT, IU, IV, IW, cq int32
	var rb, h8, IX, rc, rd, IY, IZ, I0, I1, re, rf, rg, h9, I2, rh, ai int32
	var I3, ri, eK, ia, bj, I4, I5, I6, I7, I8, I9, Ja, cr, rj, ib, Jb int32
	var rk, rl, Jc, Jd, rm, rn, ro, eL, Je, Jf, Jg, rp, Jh, Ji, rq, ic int32
	var Jj, rr, aj, Jk, rs, eM, id, bk, Jl, Jm, Jn, Jo, Jp, Jq, Jr, cs int32
	var rt, ie, Js, ru, rv, Jt, Ju, Jv, Jw, rw, rx, ry, ig, Jx, rz, ak int32
	var Jy, rA, eN, ih, bl, Jz, JA, JB, JC, JD, JE, JF, ct, rB, ii, JG int32
	var rC, rD, JH, JI, rE, rF, JJ, rG, ij, JK, rH, al, JL, rI, eO, ik int32
	var bm, JM, JN, JO, JP, JQ, JR, JS, cu, rJ, il, JT, rK, rL, JU, JV int32
	var JW, rM, JX, rN, rO, rP, im, JY, rQ, am, JZ, rR, eP, in, bn, J0 int32
	var J1, J2, J3, J4, J5, J6, cv, rS, io, J7, rT, rU, J8, J9, rV, rW int32
	var rX, rY, rZ, r0, r1, Ka, Kb, r2, ip, Kc, r3, an, Kd, r4, eQ, iq int32
	var bo, Ke, Kf, Kg, Kh, Ki, Kj, Kk, cw, r5, ir, Kl, r6, r7, Km, Kn int32
	var r8, r9, eR, sa, Ko, sb, is, Kp, sc, ao, Kq, sd, eS, it, bp, Kr int32
	var Ks, Kt, Ku, Kv, Kw, Kx, cx, se, iu, Ky, sf, sg, Kz, KA, KB, KC int32
	var KD, sh, KE, KF, KG, si, iv, sj, KH, KI, KJ, sk, KK, KL, sl, iw int32
	var sm, sn, KM, so, KN, KO, KP, sp, ix, sq, KQ, KR, KS, sr, KT, KU int32
	var ss, g, KV, iy, st, su, KW, KX, KY, sv, KZ, K0, K1, sw, iz, sx int32
	var K2, K3, K4, sy, K5, K6, sz, iA, sA, sB, K7, sC, K8, K9, sD, h int32
	var La, iB, sE, sF, Lb, Lc, Ld, sG, Le, Lf, sH, iC, Lg, sI, ap, Lh int32
	var sJ, eT, iD, bq, Li, Lj, Lk, Ll, Lm, Ln, Lo, cy, sK, iE, Lp, sL int32
	var sM, Lq, Lr, Ls, Lt, sN, sO, sP, iF, Lu, sQ, aq, Lv, sR, eU, iG int32
	var br, Lw, Lx, Ly, Lz, LA, LB, LC, cz, sS, iH, LD, sT, sU, LE, LF int32
	var sV, sW, sX, LG, sY, iI, LH, sZ, ar, LI, s0, eV, iJ, bs, LJ, LK int32
	var LL, LM, LN, LO, LP, cA, s1, iK, LQ, s2, s3, LR, LS, s4, LT, LU int32
	var s5, LV, LW, s6, iL, LX, s7, as, LY, s8, eW, iM, bt, LZ, L0, L4 int32
	var Ma, Mb, Mc, Md, cB, s9, iN, Me, ta, tb, Mf, Mg, Mh, Mi, tc, td int32
	var te, iO, Mj, tf, at, Mk, tg, eX, iP, bu, Ml, Mm, Mn, Mo, Mp, Mq int32
	var Mr, cC, th, iQ, Ms, ti, tj, Mt, Mu, tk, tl, Mv, tm, iR, Mw, tn int32
	var au, Mx, to, eY, iS, bv, My, Mz, MA, MB, MC, MD, ME, cD, tp, iT int32
	var MF, tq, tr, MG, MH, MI, MJ, ts, tt, tu, iU, MK, tv, av, ML, tw int32
	var eZ, iV, bw, MM, MN, MO, MP, MQ, MR, MS, cE, tx, iW, MT, ty, tz int32
	var MU, MV, tA, tB, tC, MW, tD, iX, MX, tE, aw, MY, tF, e0, iY, bx int32
	var MZ, M0, M1, M2, M3, M4, M5, cF, tG, iZ, M6, tH, tI, M7, M8, tJ int32
	var tK, tL, M9, tM, e1, tN, Na, tO, i0, Nb, tP, ax, Nc, tQ, e2, i1 int32
	var by, Nd, Ne, Nf, Ng, Nh, Ni, Nj, cG, tR, i2, Nk, tS, tT, Nl, Nm int32
	var Nn, No, tU, Np, Nq, Nr, tV, i3, tW, Ns, Nt, Nu, tX, Nv, Nw, tY int32
	var i4, tZ, t0, Nx, t1, t2, Ny, Nz, t3, i, NA, i5, t4, t5, NB, NC int32
	var ND, t6, t7, e3, NE, NF, NG, NH, NI int32
	var s, t8, t9, ua, ub, uc, ud, ue, uf, ug, uh, ui, uj, e4, uk, ul int64
	var e5, NJ, NK, um, bz, un, NL, NM, NN, uo, up, bA, uq, NO, NP, NQ int64
	var ur, us, ut, uu, uv, uw, ux, uy, uz, uA, uB, uC, uD, uE, e6, NR int64
	var NS, uF, uG, uH, NT, e7, NU, NV, NW, NX, uI, uJ, uK, uL, uM, uN int64
	var e8, NY, NZ, uO, uP, e9, N0, N1, uQ, uR, N2, fa, N3, N4, N5, N6 int64
	var uS, N7, fb, N8, N9, Oa, Ob, uT, uU, uV, uW, uX, uY, uZ, u0, u1 int64
	var u2, u3, u4, u5, u6, fc, u7, u8, u9, va, fd, Oc, Od, vb, fe, Oe int64
	var Of, vc, vd, ve, vf, vg, vh, vi, vj, vk, vl, Og, ff, Oh, Oi, Oj int64
	var Ok, vm, vn, vo, vp, vq, fg, Ol, Om, vr, vs, vt, vu, fh, On, Oo int64
	var vv, vw, vx, fi, Op, Oq, vy, vz, vA, vB, vC, vD, vE, vF, vG, fj int64
	var Or, Os, vH, vI, vJ, fk, Ot, Ou, vK, vL, Ov, fl, Ow, Ox, Oy, Oz int64
	var vM, vN, vO int64
	var OA, cH, vP, OB, cI, vQ, OC, cJ, vR, OD, cK, vS, OE, cL, vT, OF float64
	var cM, vU, OG, cN, vV, OH, OI, OJ, OK, OL, OM, ON, OO, cO, vW, OP float64
	var cP, vX, OQ, OR, i6, OS, vY, vZ, cQ, v0, OT, cR, v1, OU, v2, bB float64
	var cS, v3, OV, OW, i7, i8, OX, bC, OY, cT, v4, OZ, i9, cU, v5, O0 float64
	var fm, ja, O1, n, cV, v6, O2, v7, cW, v8, O3, cX, v9, O4, cY, wa float64
	var O5, cZ, wb, O6, c0, wc, O7, O8, c1, wd, O9, c2, we, Pa, c3, wf float64
	var Pb, Pc, bD, c4, wg, Pd, c5, wh, Pe, c6, wi, Pf, Pg, fn, c7, wj float64
	var Ph, Pi, c8, wk, Pj, Pk, Pl, bE, Pm, wl, Pn, Po, bF, c9, wm, Pp float64
	var da, wn, Pq, Pr, fo, db, wo, Ps, dc, wp, Pt, Pu, dd, wq, Pv, Pw float64
	var Px, fp, Py, Pz, PA, PB, PC, PD, PE, PF, ay, PG, PH, PI, PJ, PK float64
	var PL, PM, de, wr, PN, df, ws, PO, az, dg, wt, PP, PQ, PR, PS, PT float64
	var dh, wu, PU, PV, jb, PW, wv, ww, PX, bG, PY, PZ, P0, di, P1, P2 float64
	var P3, P4, P5, P6, P7, P8, P9, Qa, Qb, dj, wx, jc, fq, Qc, bH, dk float64
	var wy, Qd, dl, wz, Qe, Qf, jd, dm, wA, Qg, dn, wB, Qh, do, wC, Qi float64
	var dp, wD, Qj, wE, wF, aA, dq, wG, Qk, Ql, dr, wH, Qm, Qn, Qo, Qp float64
	var Qq, Qr, Qs, Qt, Qu, Qv, ds, wI, Qw, dt, wJ, Qx, du, wK, Qy, dv float64
	var wL, Qz, dw, wM, QA, dx, wN, QB, dy, wO, QC, dz, wP, QD, QE, dA float64
	var wQ, QF, QG, QH, QI, QJ, QK, je float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = wR, wU, w6, w7, xj, xk, xn, xz, xA, xN, xO, xP, x1, x2, yf, yg
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = yj, yv, yw, yE, yJ, yN, yS, y4, y5, zi, zj, zp, zB, zC, zG, zS
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = zT, zX, z9, Aa, Ai, Av, Aw, Ay, AA, AM, AT, A5, A6, Ba, Bm, Bn
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Bp, BA, BB, BC, BO, BP, B2, B3, Cf, Cg, Ck, Cw, Cx, CK, CL, CX
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = CY, C4, Dg, Dh, Du, Dv, DI, DJ, DX, D2, Ee, Ef, Eq, EC, ED, EQ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ER, E5, Fa, Fm, Fn, FC, F1, F6, Gb, Ge, Gh, Gl, Gs, Gy, GE, GJ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = GV, GW, G9, Ha, Hb, Hn, Hp, Ht, Hv, HH, HI, HQ, H0, H5, In, Iu
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Iz, ID, II, IJ, IM, IY, IZ, Jc, Jd, Jh, Jt, Ju, JH, JI, JU, JV
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = J8, J9, Ka, Km, Kn, Kz, KF, KK, KN, K0, K5, Le, Lq, Lr, LE, LF
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = LR, LS, LV, Mf, Mg, Mt, Mu, MG, MH, MU, MV, M7, M8, M9, Nl, Nq
	_ = Nv
	j = l2
	wR = 0
	s = 0
	wS = m.G0
	b = wS - 864
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = s
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aB = c + l1*24
	OA = *(*float64)(unsafe.Add(a, _consts[58]))
	fr = base.I32_trunc_sat_f64_u(OA)
	d = aB + fr
	wT = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch wT {
	case 0:
		goto a
	case 1:
		goto cy
	case 2:
		goto cz
	case 3:
		goto cA
	case 4:
		goto cB
	case 5:
		goto cC
	case 6:
		goto cD
	case 7:
		goto cE
	case 8:
		goto cF
	case 9:
		goto cG
	default:
	}
	FS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	es = *(*int32)(unsafe.Add(a, uint32(d)+12))
	hp = c + es*24
	bc = hp + fr
	oP = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	switch oP + -1 {
	case 0:
		goto cH
	case 1:
		goto cI
	case 2:
		ab = oP
		goto i
	default:
	}
	ab = 0
i:
	et = FS & 1
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ab == 0 {
		goto h
	}
	if et == 0 {
		goto h
	}
	if 65534 < k {
		goto h
	}
	if 65534 < o {
		goto h
	}
	if ab != 2 {
		goto cJ
	}
	hq = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	oR = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	switch oR + -1 {
	case 0:
		goto cK
	case 1:
		goto cL
	default:
	}
e:
	pl = 0
	PJ = *(*float64)(unsafe.Add(a, _consts[59]))
	Gq = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(PJ)+(oR+hq)<<3+-4)))
	if 255 < Gq {
		goto cM
	}
	pm = b + 848
	Gr = 8
	Gs = 0
	Gt = m.G0
	pn = 16
	hx = Gt - pn
	m.G0 = hx
	po = 1
	Fn852(m, hx, po)
	a = m.M
	Gu = *(*int32)(unsafe.Add(a, _consts[0]))
	PK = *(*float64)(unsafe.Add(a, _consts[60]))
	Gv = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*uint8)(unsafe.Add(a, uint32(Gu+base.I32_trunc_sat_f64_u(PK)+Gv))) = uint8(Gr)
	uZ = 0
	*(*int64)(unsafe.Add(a, uint32(pm))) = uZ
	*(*int64)(unsafe.Add(a, uint32(pm)+8)) = uZ
	Gw = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[61])) = Gw + po
	m.G0 = hx + pn
	ew = pl
j:
	pv = b + 848
	GJ = 0
	GK = *(*int32)(unsafe.Add(a, _consts[61]))
	pw = GK + 1
	hA = *(*int32)(unsafe.Add(a, _consts[62]))
	if pw <= hA {
		goto cN
	}
	if hA != 0 {
		goto cO
	}
	de = float64(4096)
cP:
	if base.F64_gt(de, float64(-2.147483649e+09)) == 0 {
		goto ao
	}
	if base.F64_lt(de, float64(2.147483648e+09)) == 0 {
		goto ao
	}
	px = base.I32_trunc_sat_f64_s(de)
cQ:
	ac = px
cR:
	if ac < pw {
		ac = ac << 1
		goto cR
	}
	if uint32(ac) < 8193 {
		goto cS
	}
	GM = Fn1985(m, ac, 0)
	a = m.M
	cl = GM
k:
	pz = 2147483647
	if uint32(cl) < uint32(pz) {
		goto cT
	}
	hC = pz
cU:
	wr = *(*float64)(unsafe.Add(a, _consts[60]))
	if base.F64_eq(wr, float64(0)) != 0 {
		goto ap
	}
	GU = 0
	pA = *(*int32)(unsafe.Add(a, _consts[61]))
	if pA == GU {
		goto ap
	}
	pB = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, pB+hC, pB+base.I32_trunc_sat_f64_u(wr), pA)
ap:
	*(*int64)(unsafe.Add(a, _consts[63])) = 195
	GV = 0
	*(*float64)(unsafe.Add(a, _consts[60])) = base.F64_convert_i32_u(hC)
	*(*int32)(unsafe.Add(a, _consts[62])) = ac
cN:
	u2 = 0
	*(*int64)(unsafe.Add(a, uint32(pv)+8)) = u2
	*(*int64)(unsafe.Add(a, uint32(pv))) = u2
	GW = 0
	PN = *(*float64)(unsafe.Add(a, _consts[60]))
	GX = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(PN)+GX))) = uint8(j)
	pC = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[61])) = pC + 1
	pD = b + 848
	pE = pC + 3
	hD = *(*int32)(unsafe.Add(a, _consts[62]))
	if pE <= hD {
		goto cV
	}
	if hD != 0 {
		goto cW
	}
	df = float64(4096)
cX:
	if base.F64_gt(df, float64(-2.147483649e+09)) == 0 {
		goto aq
	}
	if base.F64_lt(df, float64(2.147483648e+09)) == 0 {
		goto aq
	}
	pF = base.I32_trunc_sat_f64_s(df)
cY:
	ad = pF
cZ:
	if ad < pE {
		ad = ad << 1
		goto cZ
	}
	if uint32(ad) < 8193 {
		goto c0
	}
	GZ = Fn1985(m, ad, 0)
	a = m.M
	cm = GZ
l:
	pH = 2147483647
	if uint32(cm) < uint32(pH) {
		goto c1
	}
	hF = pH
c2:
	ws = *(*float64)(unsafe.Add(a, _consts[60]))
	if base.F64_eq(ws, float64(0)) != 0 {
		goto ar
	}
	G8 = 0
	pI = *(*int32)(unsafe.Add(a, _consts[61]))
	if pI == G8 {
		goto ar
	}
	pJ = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, pJ+hF, pJ+base.I32_trunc_sat_f64_u(ws), pI)
ar:
	*(*int64)(unsafe.Add(a, _consts[63])) = 195
	G9 = 0
	*(*float64)(unsafe.Add(a, _consts[60])) = base.F64_convert_i32_u(hF)
	*(*int32)(unsafe.Add(a, _consts[62])) = ad
cV:
	u3 = 0
	*(*int64)(unsafe.Add(a, uint32(pD)+8)) = u3
	*(*int64)(unsafe.Add(a, uint32(pD))) = u3
	Ha = 0
	pK = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[61])) = pK + 2
	PO = *(*float64)(unsafe.Add(a, _consts[60]))
	*(*uint16)(unsafe.Add(a, uint32(pK+(c+base.I32_trunc_sat_f64_u(PO))))) = uint16(o)
	if k == -1 {
		goto c3
	}
	az = base.F64_convert_i32_s(k)
c4:
	if base.F64_gt(az, float64(-2.147483649e+09)) == 0 {
		goto as
	}
	if base.F64_lt(az, float64(2.147483648e+09)) == 0 {
		goto as
	}
	pN = base.I32_trunc_sat_f64_s(az)
c5:
	pO = b + 848
	Hb = 0
	Hc = *(*int32)(unsafe.Add(a, _consts[61]))
	pP = Hc + 2
	hG = *(*int32)(unsafe.Add(a, _consts[62]))
	if pP <= hG {
		goto c6
	}
	if hG != 0 {
		goto c7
	}
	dg = float64(4096)
c8:
	if base.F64_gt(dg, float64(-2.147483649e+09)) == 0 {
		goto at
	}
	if base.F64_lt(dg, float64(2.147483648e+09)) == 0 {
		goto at
	}
	pQ = base.I32_trunc_sat_f64_s(dg)
c9:
	ae = pQ
da:
	if ae < pP {
		ae = ae << 1
		goto da
	}
	if uint32(ae) < 8193 {
		goto db
	}
	He = Fn1985(m, ae, 0)
	a = m.M
	cn = He
m:
	pS = 2147483647
	if uint32(cn) < uint32(pS) {
		goto dc
	}
	hI = pS
dd:
	wt = *(*float64)(unsafe.Add(a, _consts[60]))
	if base.F64_eq(wt, float64(0)) != 0 {
		goto au
	}
	Hm = 0
	pT = *(*int32)(unsafe.Add(a, _consts[61]))
	if pT == Hm {
		goto au
	}
	pU = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, pU+hI, pU+base.I32_trunc_sat_f64_u(wt), pT)
au:
	*(*int64)(unsafe.Add(a, _consts[63])) = 195
	Hn = 0
	*(*float64)(unsafe.Add(a, _consts[60])) = base.F64_convert_i32_u(hI)
	*(*int32)(unsafe.Add(a, _consts[62])) = ae
c6:
	u4 = 0
	*(*int64)(unsafe.Add(a, uint32(pO)+8)) = u4
	*(*int64)(unsafe.Add(a, uint32(pO))) = u4
	Ho = 0
	pV = *(*int32)(unsafe.Add(a, _consts[61]))
	hJ = pV + 2
	*(*int32)(unsafe.Add(a, _consts[61])) = hJ
	PP = *(*float64)(unsafe.Add(a, _consts[60]))
	*(*uint16)(unsafe.Add(a, uint32(pV+(c+base.I32_trunc_sat_f64_u(PP))))) = uint16(pN)
	if ew == Ho {
		goto de
	}
	pW = b + 848
	Hp = 0
	PQ = *(*float64)(unsafe.Add(a, _consts[58]))
	Hq = *(*int32)(unsafe.Add(a, uint32(hp+base.I32_trunc_sat_f64_u(PQ))+4))
	Hr = m.G0
	pX = 16
	hK = Hr - pX
	m.G0 = hK
	pY = 2
	Fn852(m, hK, pY)
	a = m.M
	u5 = 0
	*(*int64)(unsafe.Add(a, uint32(pW))) = u5
	*(*int64)(unsafe.Add(a, uint32(pW)+8)) = u5
	pZ = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[61])) = pZ + pY
	Hs = *(*int32)(unsafe.Add(a, _consts[0]))
	PR = *(*float64)(unsafe.Add(a, _consts[60]))
	*(*uint16)(unsafe.Add(a, uint32(pZ+(Hs+base.I32_trunc_sat_f64_u(PR))))) = uint16(Hq)
	m.G0 = hK + pX
a:
	vM = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = vM
	*(*int64)(unsafe.Add(a, uint32(l0))) = vM
	m.G0 = b + 864
	return
av:
	vN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = vN
	vO = 4673918376559509504
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = vO
	*(*int64)(unsafe.Add(a, uint32(b))) = vO
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = vN
	Fn893(m, b, b)
	a = m.M
	NI = m.ExcPending
	if NI != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
df:
	Fn907(m, b+848, hn, j)
	a = m.M
	NH = m.ExcPending
	if NH != 0 {
		goto b
	}
	goto a
cG:
	if j != 0 {
		goto dg
	}
	ox = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ox == -1 {
		goto a
	}
	hj = ox
dh:
	Fn907(m, b+848, hj, 0)
	a = m.M
	FN = m.ExcPending
	if FN != 0 {
		goto b
	}
	Pz = *(*float64)(unsafe.Add(a, _consts[58]))
	oy = *(*int32)(unsafe.Add(a, uint32(c+hj*24+base.I32_trunc_sat_f64_u(Pz))+16))
	if oy != -1 {
		hj = oy
		goto dh
	}
	goto a
cF:
	Em = 0
	Pl = *(*float64)(unsafe.Add(a, _consts[64]))
	uI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = uI
	uJ = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = uJ
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = uJ
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = uI
	nH = base.I32_trunc_sat_f64_u(Pl)
	Fn2067(m, b+848, nH, b+656)
	a = m.M
	En = *(*int32)(unsafe.Add(a, uint32(c+nH)))
	bE = base.F64_add(base.F64_convert_i32_u(En), float64(-1))
	if base.F64_gt(bE, float64(-2.147483649e+09)) == Em {
		goto aw
	}
	if base.F64_lt(bE, float64(2.147483648e+09)) == 0 {
		goto aw
	}
	cd = base.I32_trunc_sat_f64_s(bE)
di:
	Pm = *(*float64)(unsafe.Add(a, _consts[58]))
	ed = *(*int32)(unsafe.Add(a, uint32(aB+base.I32_trunc_sat_f64_u(Pm))+12))
	if ed != -1 {
		goto dj
	}
	fp = base.F64_convert_i32_s(cd)
dk:
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 72
	Py = *(*float64)(unsafe.Add(a, _consts[64]))
	ov = base.I32_trunc_sat_f64_u(Py)
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(ov)
	if -1 < cd {
		eo = cd
		goto dl
	}
	if base.F64_gt(fp, float64(0)) != 0 {
		goto dm
	}
	ow = 0
dn:
	eo = ow
dl:
	if 2147483646 < uint32(eo) {
		goto ax
	}
	if base.F64_ne(fp, base.F64_convert_i32_u(eo)) != 0 {
		goto ax
	}
	FK = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(FK)
	uS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = uS
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = uS
	N7 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = N7
	Fn2059(m, ov, eo, b+448)
	a = m.M
	goto a
cE:
	mW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	C2 = 0
	Pc = *(*float64)(unsafe.Add(a, _consts[64]))
	uA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = uA
	uB = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = uB
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = uB
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = uA
	mX = base.I32_trunc_sat_f64_u(Pc)
	Fn2067(m, b+848, mX, b+432)
	a = m.M
	C3 = *(*int32)(unsafe.Add(a, uint32(c+mX)))
	bD = base.F64_add(base.F64_convert_i32_u(C3), float64(-1))
	if base.F64_gt(bD, float64(-2.147483649e+09)) == C2 {
		goto ay
	}
	if base.F64_lt(bD, float64(2.147483648e+09)) == 0 {
		goto ay
	}
	d5 = base.I32_trunc_sat_f64_s(bD)
do:
	m0 = b + 848
	C4 = 0
	C5 = *(*int32)(unsafe.Add(a, _consts[61]))
	m1 = C5 + 1
	gL = *(*int32)(unsafe.Add(a, _consts[62]))
	if m1 <= gL {
		goto dp
	}
	if gL != 0 {
		goto dq
	}
	c4 = float64(4096)
dr:
	if base.F64_gt(c4, float64(-2.147483649e+09)) == 0 {
		goto az
	}
	if base.F64_lt(c4, float64(2.147483648e+09)) == 0 {
		goto az
	}
	m2 = base.I32_trunc_sat_f64_s(c4)
ds:
	R = m2
dt:
	if R < m1 {
		R = R << 1
		goto dt
	}
	if uint32(R) < 8193 {
		goto du
	}
	C7 = Fn1985(m, R, 0)
	a = m.M
	b8 = C7
n:
	m4 = 2147483647
	if uint32(b8) < uint32(m4) {
		goto dv
	}
	gN = m4
dw:
	wg = *(*float64)(unsafe.Add(a, _consts[60]))
	if base.F64_eq(wg, float64(0)) != 0 {
		goto aA
	}
	Df = 0
	m5 = *(*int32)(unsafe.Add(a, _consts[61]))
	if m5 == Df {
		goto aA
	}
	m6 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, m6+gN, m6+base.I32_trunc_sat_f64_u(wg), m5)
aA:
	*(*int64)(unsafe.Add(a, _consts[63])) = 195
	Dg = 0
	*(*float64)(unsafe.Add(a, _consts[60])) = base.F64_convert_i32_u(gN)
	*(*int32)(unsafe.Add(a, _consts[62])) = R
dp:
	uC = 0
	*(*int64)(unsafe.Add(a, uint32(m0)+8)) = uC
	*(*int64)(unsafe.Add(a, uint32(m0))) = uC
	Dh = 0
	Pd = *(*float64)(unsafe.Add(a, _consts[60]))
	Di = *(*int32)(unsafe.Add(a, _consts[61]))
	Dj = 26
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Pd)+Di))) = uint8(Dj)
	m7 = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[61])) = m7 + 1
	m8 = b + 848
	m9 = m7 + 2
	gO = *(*int32)(unsafe.Add(a, _consts[62]))
	if m9 <= gO {
		goto dx
	}
	if gO != 0 {
		goto dy
	}
	c5 = float64(4096)
dz:
	if base.F64_gt(c5, float64(-2.147483649e+09)) == 0 {
		goto aB
	}
	if base.F64_lt(c5, float64(2.147483648e+09)) == 0 {
		goto aB
	}
	na = base.I32_trunc_sat_f64_s(c5)
dA:
	S = na
dB:
	if S < m9 {
		S = S << 1
		goto dB
	}
	if uint32(S) < 8193 {
		goto dC
	}
	Dl = Fn1985(m, S, 0)
	a = m.M
	b9 = Dl
o:
	nc = 2147483647
	if uint32(b9) < uint32(nc) {
		goto dD
	}
	gQ = nc
dE:
	wh = *(*float64)(unsafe.Add(a, _consts[60]))
	if base.F64_eq(wh, float64(0)) != 0 {
		goto aC
	}
	Dt = 0
	nd = *(*int32)(unsafe.Add(a, _consts[61]))
	if nd == Dt {
		goto aC
	}
	ne = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, ne+gQ, ne+base.I32_trunc_sat_f64_u(wh), nd)
aC:
	*(*int64)(unsafe.Add(a, _consts[63])) = 195
	Du = 0
	*(*float64)(unsafe.Add(a, _consts[60])) = base.F64_convert_i32_u(gQ)
	*(*int32)(unsafe.Add(a, _consts[62])) = S
dx:
	uD = 0
	*(*int64)(unsafe.Add(a, uint32(m8)+8)) = uD
	*(*int64)(unsafe.Add(a, uint32(m8))) = uD
	Dv = 0
	Pe = *(*float64)(unsafe.Add(a, _consts[60]))
	Dw = *(*int32)(unsafe.Add(a, _consts[61]))
	nf = 1
	Dx = mW & nf
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Pe)+Dw))) = uint8(Dx)
	ng = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[61])) = ng + nf
	nh = b + 848
	ni = ng + 2
	gR = *(*int32)(unsafe.Add(a, _consts[62]))
	if ni <= gR {
		goto dF
	}
	if gR != 0 {
		goto dG
	}
	c6 = float64(4096)
dH:
	if base.F64_gt(c6, float64(-2.147483649e+09)) == 0 {
		goto aD
	}
	if base.F64_lt(c6, float64(2.147483648e+09)) == 0 {
		goto aD
	}
	nj = base.I32_trunc_sat_f64_s(c6)
dI:
	T = nj
dJ:
	if T < ni {
		T = T << 1
		goto dJ
	}
	if uint32(T) < 8193 {
		goto dK
	}
	Dz = Fn1985(m, T, 0)
	a = m.M
	ca = Dz
p:
	nl = 2147483647
	if uint32(ca) < uint32(nl) {
		goto dL
	}
	gT = nl
dM:
	wi = *(*float64)(unsafe.Add(a, _consts[60]))
	if base.F64_eq(wi, float64(0)) != 0 {
		goto aE
	}
	DH = 0
	nm = *(*int32)(unsafe.Add(a, _consts[61]))
	if nm == DH {
		goto aE
	}
	nn = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, nn+gT, nn+base.I32_trunc_sat_f64_u(wi), nm)
aE:
	*(*int64)(unsafe.Add(a, _consts[63])) = 195
	DI = 0
	*(*float64)(unsafe.Add(a, _consts[60])) = base.F64_convert_i32_u(gT)
	*(*int32)(unsafe.Add(a, _consts[62])) = T
dF:
	uE = 0
	*(*int64)(unsafe.Add(a, uint32(nh)+8)) = uE
	*(*int64)(unsafe.Add(a, uint32(nh))) = uE
	DJ = 0
	Pf = *(*float64)(unsafe.Add(a, _consts[60]))
	DK = *(*int32)(unsafe.Add(a, _consts[61]))
	gU = 1
	no = int32(uint32(mW)>>(uint(gU)%32)) & gU
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Pf)+DK))) = uint8(no)
	DL = *(*int32)(unsafe.Add(a, _consts[61]))
	np = DL + gU
	*(*int32)(unsafe.Add(a, _consts[61])) = np
	Pg = *(*float64)(unsafe.Add(a, _consts[65]))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(np)
	e6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = e6
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e6
	NR = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = NR
	d9 = b + 848
	nq = base.I32_trunc_sat_f64_u(Pg)
	Fn2067(m, d9, nq, b+416)
	a = m.M
	fn = base.F64_convert_i32_s(d5)
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = fn
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = e6
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = e6
	NS = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = NS
	Fn2067(m, d9, nq, b+400)
	a = m.M
	DM = *(*int32)(unsafe.Add(a, _consts[61]))
	nr = DM + 4
	gV = *(*int32)(unsafe.Add(a, _consts[62]))
	if nr <= gV {
		goto dN
	}
	if gV != 0 {
		goto dO
	}
	c7 = float64(4096)
dP:
	if base.F64_gt(c7, float64(-2.147483649e+09)) == 0 {
		goto aF
	}
	if base.F64_lt(c7, float64(2.147483648e+09)) == 0 {
		goto aF
	}
	ns = base.I32_trunc_sat_f64_s(c7)
dQ:
	U = ns
dR:
	if U < nr {
		U = U << 1
		goto dR
	}
	if uint32(U) < 8193 {
		goto dS
	}
	DO = Fn1985(m, U, 0)
	a = m.M
	cb = DO
q:
	nu = 2147483647
	if uint32(cb) < uint32(nu) {
		goto dT
	}
	gX = nu
dU:
	wj = *(*float64)(unsafe.Add(a, _consts[60]))
	if base.F64_eq(wj, float64(0)) != 0 {
		goto aG
	}
	DW = 0
	nv = *(*int32)(unsafe.Add(a, _consts[61]))
	if nv == DW {
		goto aG
	}
	nw = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, nw+gX, nw+base.I32_trunc_sat_f64_u(wj), nv)
aG:
	*(*int64)(unsafe.Add(a, _consts[63])) = 195
	DX = 0
	*(*float64)(unsafe.Add(a, _consts[60])) = base.F64_convert_i32_u(gX)
	*(*int32)(unsafe.Add(a, _consts[62])) = U
dN:
	uF = 0
	*(*int64)(unsafe.Add(a, uint32(d9)+8)) = uF
	*(*int64)(unsafe.Add(a, uint32(d9))) = uF
	DY = 0
	Ph = *(*float64)(unsafe.Add(a, _consts[60]))
	DZ = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Ph)+DZ))) = DY
	D0 = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[61])) = D0 + 4
	Pi = *(*float64)(unsafe.Add(a, _consts[58]))
	nx = *(*int32)(unsafe.Add(a, uint32(aB+base.I32_trunc_sat_f64_u(Pi))+12))
	if nx == -1 {
		goto dV
	}
	Fn907(m, b+848, nx, no)
	a = m.M
	D1 = m.ExcPending
	if D1 != 0 {
		goto b
	}
dV:
	ny = b + 848
	D2 = 0
	D3 = *(*int32)(unsafe.Add(a, _consts[61]))
	nz = D3 + 1
	gY = *(*int32)(unsafe.Add(a, _consts[62]))
	if nz <= gY {
		goto dW
	}
	if gY != 0 {
		goto dX
	}
	c8 = float64(4096)
dY:
	if base.F64_gt(c8, float64(-2.147483649e+09)) == 0 {
		goto aH
	}
	if base.F64_lt(c8, float64(2.147483648e+09)) == 0 {
		goto aH
	}
	nA = base.I32_trunc_sat_f64_s(c8)
dZ:
	V = nA
d0:
	if V < nz {
		V = V << 1
		goto d0
	}
	if uint32(V) < 8193 {
		goto d1
	}
	D5 = Fn1985(m, V, 0)
	a = m.M
	cc = D5
r:
	nC = 2147483647
	if uint32(cc) < uint32(nC) {
		goto d2
	}
	g0 = nC
d3:
	wk = *(*float64)(unsafe.Add(a, _consts[60]))
	if base.F64_eq(wk, float64(0)) != 0 {
		goto aI
	}
	Ed = 0
	nD = *(*int32)(unsafe.Add(a, _consts[61]))
	if nD == Ed {
		goto aI
	}
	nE = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, nE+g0, nE+base.I32_trunc_sat_f64_u(wk), nD)
aI:
	*(*int64)(unsafe.Add(a, _consts[63])) = 195
	Ee = 0
	*(*float64)(unsafe.Add(a, _consts[60])) = base.F64_convert_i32_u(g0)
	*(*int32)(unsafe.Add(a, _consts[62])) = V
dW:
	uG = 0
	*(*int64)(unsafe.Add(a, uint32(ny)+8)) = uG
	*(*int64)(unsafe.Add(a, uint32(ny))) = uG
	Ef = 0
	Pj = *(*float64)(unsafe.Add(a, _consts[60]))
	Eg = *(*int32)(unsafe.Add(a, _consts[61]))
	Eh = 27
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Pj)+Eg))) = uint8(Eh)
	Ei = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[61])) = Ei + 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 72
	Pk = *(*float64)(unsafe.Add(a, _consts[64]))
	nF = base.I32_trunc_sat_f64_u(Pk)
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(nF)
	if -1 < d5 {
		ec = d5
		goto d4
	}
	if base.F64_gt(fn, float64(0)) != 0 {
		goto d5
	}
	nG = 0
d6:
	ec = nG
d4:
	if 2147483646 < uint32(ec) {
		goto aJ
	}
	if base.F64_ne(fn, base.F64_convert_i32_u(ec)) != 0 {
		goto aJ
	}
	Ej = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(Ej)
	uH = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = uH
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = uH
	NT = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = NT
	Fn2059(m, nF, ec, b+336)
	a = m.M
	goto a
cD:
	l9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ma = b + 848
	BC = 0
	BD = *(*int32)(unsafe.Add(a, _consts[61]))
	mb = BD + 1
	gt = *(*int32)(unsafe.Add(a, _consts[62]))
	if mb <= gt {
		goto d7
	}
	if gt != 0 {
		goto d8
	}
	cY = float64(4096)
d9:
	if base.F64_gt(cY, float64(-2.147483649e+09)) == 0 {
		goto aK
	}
	if base.F64_lt(cY, float64(2.147483648e+09)) == 0 {
		goto aK
	}
	mc = base.I32_trunc_sat_f64_s(cY)
ea:
	K = mc
eb:
	if K < mb {
		K = K << 1
		goto eb
	}
	if uint32(K) < 8193 {
		goto ec
	}
	BF = Fn1985(m, K, 0)
	a = m.M
	b2 = BF
s:
	me = 2147483647
	if uint32(b2) < uint32(me) {
		goto ed
	}
	gv = me
ee:
	wa = *(*float64)(unsafe.Add(a, _consts[60]))
	if base.F64_eq(wa, float64(0)) != 0 {
		goto aL
	}
	BN = 0
	mf = *(*int32)(unsafe.Add(a, _consts[61]))
	if mf == BN {
		goto aL
	}
	mg = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, mg+gv, mg+base.I32_trunc_sat_f64_u(wa), mf)
aL:
	*(*int64)(unsafe.Add(a, _consts[63])) = 195
	BO = 0
	*(*float64)(unsafe.Add(a, _consts[60])) = base.F64_convert_i32_u(gv)
	*(*int32)(unsafe.Add(a, _consts[62])) = K
d7:
	uu = 0
	*(*int64)(unsafe.Add(a, uint32(ma)+8)) = uu
	*(*int64)(unsafe.Add(a, uint32(ma))) = uu
	BP = 0
	O5 = *(*float64)(unsafe.Add(a, _consts[60]))
	BQ = *(*int32)(unsafe.Add(a, _consts[61]))
	BR = 18
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(O5)+BQ))) = uint8(BR)
	mh = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[61])) = mh + 1
	mi = b + 848
	mj = mh + 3
	gw = *(*int32)(unsafe.Add(a, _consts[62]))
	if mj <= gw {
		goto ef
	}
	if gw != 0 {
		goto eg
	}
	cZ = float64(4096)
eh:
	if base.F64_gt(cZ, float64(-2.147483649e+09)) == 0 {
		goto aM
	}
	if base.F64_lt(cZ, float64(2.147483648e+09)) == 0 {
		goto aM
	}
	mk = base.I32_trunc_sat_f64_s(cZ)
ei:
	L = mk
ej:
	if L < mj {
		L = L << 1
		goto ej
	}
	if uint32(L) < 8193 {
		goto ek
	}
	BT = Fn1985(m, L, 0)
	a = m.M
	b3 = BT
t:
	mm = 2147483647
	if uint32(b3) < uint32(mm) {
		goto el
	}
	gy = mm
em:
	wb = *(*float64)(unsafe.Add(a, _consts[60]))
	if base.F64_eq(wb, float64(0)) != 0 {
		goto aN
	}
	B1 = 0
	mn = *(*int32)(unsafe.Add(a, _consts[61]))
	if mn == B1 {
		goto aN
	}
	mo = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, mo+gy, mo+base.I32_trunc_sat_f64_u(wb), mn)
aN:
	*(*int64)(unsafe.Add(a, _consts[63])) = 195
	B2 = 0
	*(*float64)(unsafe.Add(a, _consts[60])) = base.F64_convert_i32_u(gy)
	*(*int32)(unsafe.Add(a, _consts[62])) = L
ef:
	uv = 0
	*(*int64)(unsafe.Add(a, uint32(mi)+8)) = uv
	*(*int64)(unsafe.Add(a, uint32(mi))) = uv
	B3 = 0
	mp = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[61])) = mp + 2
	O6 = *(*float64)(unsafe.Add(a, _consts[60]))
	*(*uint16)(unsafe.Add(a, uint32(mp+(c+base.I32_trunc_sat_f64_u(O6))))) = uint16(l9)
	mq = b + 848
	B4 = *(*int32)(unsafe.Add(a, _consts[61]))
	mr = B4 + 1
	gz = *(*int32)(unsafe.Add(a, _consts[62]))
	if mr <= gz {
		goto en
	}
	if gz != 0 {
		goto eo
	}
	c0 = float64(4096)
ep:
	if base.F64_gt(c0, float64(-2.147483649e+09)) == 0 {
		goto aO
	}
	if base.F64_lt(c0, float64(2.147483648e+09)) == 0 {
		goto aO
	}
	ms = base.I32_trunc_sat_f64_s(c0)
eq:
	N = ms
er:
	if N < mr {
		N = N << 1
		goto er
	}
	if uint32(N) < 8193 {
		goto es
	}
	B6 = Fn1985(m, N, 0)
	a = m.M
	b4 = B6
u:
	mu = 2147483647
	if uint32(b4) < uint32(mu) {
		goto et
	}
	gB = mu
eu:
	wc = *(*float64)(unsafe.Add(a, _consts[60]))
	if base.F64_eq(wc, float64(0)) != 0 {
		goto aP
	}
	Ce = 0
	mv = *(*int32)(unsafe.Add(a, _consts[61]))
	if mv == Ce {
		goto aP
	}
	mw = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, mw+gB, mw+base.I32_trunc_sat_f64_u(wc), mv)
aP:
	*(*int64)(unsafe.Add(a, _consts[63])) = 195
	Cf = 0
	*(*float64)(unsafe.Add(a, _consts[60])) = base.F64_convert_i32_u(gB)
	*(*int32)(unsafe.Add(a, _consts[62])) = N
en:
	uw = 0
	*(*int64)(unsafe.Add(a, uint32(mq)+8)) = uw
	*(*int64)(unsafe.Add(a, uint32(mq))) = uw
	Cg = 0
	O7 = *(*float64)(unsafe.Add(a, _consts[60]))
	Ch = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(O7)+Ch))) = uint8(j)
	Ci = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[61])) = Ci + 1
	O8 = *(*float64)(unsafe.Add(a, _consts[58]))
	mx = *(*int32)(unsafe.Add(a, uint32(aB+base.I32_trunc_sat_f64_u(O8))+12))
	if mx == -1 {
		goto ev
	}
	Fn907(m, b+848, mx, j)
	a = m.M
	Cj = m.ExcPending
	if Cj != 0 {
		goto b
	}
ev:
	my = b + 848
	Ck = 0
	Cl = *(*int32)(unsafe.Add(a, _consts[61]))
	mz = Cl + 1
	gC = *(*int32)(unsafe.Add(a, _consts[62]))
	if mz <= gC {
		goto ew
	}
	if gC != 0 {
		goto ex
	}
	c1 = float64(4096)
ey:
	if base.F64_gt(c1, float64(-2.147483649e+09)) == 0 {
		goto aQ
	}
	if base.F64_lt(c1, float64(2.147483648e+09)) == 0 {
		goto aQ
	}
	mA = base.I32_trunc_sat_f64_s(c1)
ez:
	O = mA
eA:
	if O < mz {
		O = O << 1
		goto eA
	}
	if uint32(O) < 8193 {
		goto eB
	}
	Cn = Fn1985(m, O, 0)
	a = m.M
	b5 = Cn
v:
	mC = 2147483647
	if uint32(b5) < uint32(mC) {
		goto eC
	}
	gE = mC
eD:
	wd = *(*float64)(unsafe.Add(a, _consts[60]))
	if base.F64_eq(wd, float64(0)) != 0 {
		goto aR
	}
	Cv = 0
	mD = *(*int32)(unsafe.Add(a, _consts[61]))
	if mD == Cv {
		goto aR
	}
	mE = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, mE+gE, mE+base.I32_trunc_sat_f64_u(wd), mD)
aR:
	*(*int64)(unsafe.Add(a, _consts[63])) = 195
	Cw = 0
	*(*float64)(unsafe.Add(a, _consts[60])) = base.F64_convert_i32_u(gE)
	*(*int32)(unsafe.Add(a, _consts[62])) = O
ew:
	ux = 0
	*(*int64)(unsafe.Add(a, uint32(my)+8)) = ux
	*(*int64)(unsafe.Add(a, uint32(my))) = ux
	Cx = 0
	O9 = *(*float64)(unsafe.Add(a, _consts[60]))
	Cy = *(*int32)(unsafe.Add(a, _consts[61]))
	Cz = 18
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(O9)+Cy))) = uint8(Cz)
	mF = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[61])) = mF + 1
	mG = b + 848
	mH = mF + 3
	gF = *(*int32)(unsafe.Add(a, _consts[62]))
	if mH <= gF {
		goto eE
	}
	if gF != 0 {
		goto eF
	}
	c2 = float64(4096)
eG:
	if base.F64_gt(c2, float64(-2.147483649e+09)) == 0 {
		goto aS
	}
	if base.F64_lt(c2, float64(2.147483648e+09)) == 0 {
		goto aS
	}
	mI = base.I32_trunc_sat_f64_s(c2)
eH:
	P = mI
eI:
	if P < mH {
		P = P << 1
		goto eI
	}
	if uint32(P) < 8193 {
		goto eJ
	}
	CB = Fn1985(m, P, 0)
	a = m.M
	b6 = CB
w:
	mK = 2147483647
	if uint32(b6) < uint32(mK) {
		goto eK
	}
	gH = mK
eL:
	we = *(*float64)(unsafe.Add(a, _consts[60]))
	if base.F64_eq(we, float64(0)) != 0 {
		goto aT
	}
	CJ = 0
	mL = *(*int32)(unsafe.Add(a, _consts[61]))
	if mL == CJ {
		goto aT
	}
	mM = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, mM+gH, mM+base.I32_trunc_sat_f64_u(we), mL)
aT:
	*(*int64)(unsafe.Add(a, _consts[63])) = 195
	CK = 0
	*(*float64)(unsafe.Add(a, _consts[60])) = base.F64_convert_i32_u(gH)
	*(*int32)(unsafe.Add(a, _consts[62])) = P
eE:
	uy = 0
	*(*int64)(unsafe.Add(a, uint32(mG)+8)) = uy
	*(*int64)(unsafe.Add(a, uint32(mG))) = uy
	CL = 0
	mN = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[61])) = mN + 2
	Pa = *(*float64)(unsafe.Add(a, _consts[60]))
	*(*uint16)(unsafe.Add(a, uint32(mN+(c+base.I32_trunc_sat_f64_u(Pa))))) = uint16(l9)
	mO = b + 848
	CM = *(*int32)(unsafe.Add(a, _consts[61]))
	mP = CM + 1
	gI = *(*int32)(unsafe.Add(a, _consts[62]))
	if mP <= gI {
		goto eM
	}
	if gI != 0 {
		goto eN
	}
	c3 = float64(4096)
eO:
	if base.F64_gt(c3, float64(-2.147483649e+09)) == 0 {
		goto aU
	}
	if base.F64_lt(c3, float64(2.147483648e+09)) == 0 {
		goto aU
	}
	mQ = base.I32_trunc_sat_f64_s(c3)
eP:
	Q = mQ
eQ:
	if Q < mP {
		Q = Q << 1
		goto eQ
	}
	if uint32(Q) < 8193 {
		goto eR
	}
	CO = Fn1985(m, Q, 0)
	a = m.M
	b7 = CO
x:
	mS = 2147483647
	if uint32(b7) < uint32(mS) {
		goto eS
	}
	gK = mS
eT:
	wf = *(*float64)(unsafe.Add(a, _consts[60]))
	if base.F64_eq(wf, float64(0)) != 0 {
		goto aV
	}
	CW = 0
	mT = *(*int32)(unsafe.Add(a, _consts[61]))
	if mT == CW {
		goto aV
	}
	mU = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, mU+gK, mU+base.I32_trunc_sat_f64_u(wf), mT)
aV:
	*(*int64)(unsafe.Add(a, _consts[63])) = 195
	CX = 0
	*(*float64)(unsafe.Add(a, _consts[60])) = base.F64_convert_i32_u(gK)
	*(*int32)(unsafe.Add(a, _consts[62])) = Q
eM:
	uz = 0
	*(*int64)(unsafe.Add(a, uint32(mO)+8)) = uz
	*(*int64)(unsafe.Add(a, uint32(mO))) = uz
	CY = 0
	Pb = *(*float64)(unsafe.Add(a, _consts[60]))
	CZ = *(*int32)(unsafe.Add(a, _consts[61]))
	mV = 1
	C0 = mV - j
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Pb)+CZ))) = uint8(C0)
	C1 = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[61])) = C1 + mV
	goto a
cC:
	dT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Ad = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if Ad != 1 {
		goto eU
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 72
	OW = *(*float64)(unsafe.Add(a, _consts[66]))
	ld = base.I32_trunc_sat_f64_u(OW)
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(ld)
	i7 = base.F64_convert_i32_s(dT)
	if -1 < dT {
		aO = dT
		goto eV
	}
	if base.F64_gt(i7, float64(0)) != 0 {
		goto eW
	}
	le = 0
eX:
	aO = le
eV:
	if 2147483646 < uint32(aO) {
		goto aW
	}
	if base.F64_ne(i7, base.F64_convert_i32_u(aO)) != 0 {
		goto aW
	}
	i8 = float64(0)
	ga = c + ld
	Ae = *(*int32)(unsafe.Add(a, uint32(ga)))
	if uint32(Ae) <= uint32(aO) {
		bC = i8
		goto f
	}
	Af = *(*int32)(unsafe.Add(a, uint32(ga)+8))
	if uint32(Af) <= uint32(aO) {
		bC = i8
		goto f
	}
	Ag = *(*int32)(unsafe.Add(a, uint32(ga)+4))
	bz = *(*int64)(unsafe.Add(a, uint32(c+Ag+aO<<3)))
	if bz == 0 {
		bC = i8
		goto f
	}
	if 18444492273895866367 < uint64(bz) {
		goto eY
	}
	bC = base.F64_reinterpret_i64(bz)
f:
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 72
	lg = base.I32_trunc_sat_f64_u(bC)
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(lg)
	Ai = 0
	OY = *(*float64)(unsafe.Add(a, _consts[58]))
	Aj = *(*int32)(unsafe.Add(a, uint32(aB+base.I32_trunc_sat_f64_u(OY))+8))
	lh = b + 848
	Ak = *(*int32)(unsafe.Add(a, _consts[61]))
	li = Ak + 1
	gb = *(*int32)(unsafe.Add(a, _consts[62]))
	if li <= gb {
		goto eZ
	}
	if gb != 0 {
		goto e0
	}
	cT = float64(4096)
e1:
	if base.F64_gt(cT, float64(-2.147483649e+09)) == 0 {
		goto aX
	}
	if base.F64_lt(cT, float64(2.147483648e+09)) == 0 {
		goto aX
	}
	lj = base.I32_trunc_sat_f64_s(cT)
e2:
	F = lj
e3:
	if F < li {
		F = F << 1
		goto e3
	}
	if uint32(F) < 8193 {
		goto e4
	}
	Am = Fn1985(m, F, 0)
	a = m.M
	bW = Am
y:
	ll = 2147483647
	if uint32(bW) < uint32(ll) {
		goto e5
	}
	gd = ll
e6:
	v4 = *(*float64)(unsafe.Add(a, _consts[60]))
	if base.F64_eq(v4, float64(0)) != 0 {
		goto aY
	}
	Au = 0
	lm = *(*int32)(unsafe.Add(a, _consts[61]))
	if lm == Au {
		goto aY
	}
	ln = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, ln+gd, ln+base.I32_trunc_sat_f64_u(v4), lm)
aY:
	*(*int64)(unsafe.Add(a, _consts[63])) = 195
	Av = 0
	*(*float64)(unsafe.Add(a, _consts[60])) = base.F64_convert_i32_u(gd)
	*(*int32)(unsafe.Add(a, _consts[62])) = F
eZ:
	uo = 0
	*(*int64)(unsafe.Add(a, uint32(lh)+8)) = uo
	*(*int64)(unsafe.Add(a, uint32(lh))) = uo
	Aw = 0
	OZ = *(*float64)(unsafe.Add(a, _consts[60]))
	Ax = *(*int32)(unsafe.Add(a, _consts[61]))
	if Aj != 0 {
		goto e7
	}
	lo = 21
e8:
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(OZ)+Ax))) = uint8(lo)
	Ay = 0
	Az = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[61])) = Az + 1
	aQ = c + lg
	ge = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if -1 < ge {
		lr = ge
		goto e9
	}
	i9 = base.F64_convert_i32_u(ge)
	if base.F64_lt(i9, float64(0)) != 0 {
		goto fa
	}
	lp = 2147483647
fb:
	if base.F64_ne(i9, i9) != 0 {
		goto fc
	}
	lq = lp
fd:
	lr = lq
e9:
	ls = b + 848
	AA = 0
	AB = *(*int32)(unsafe.Add(a, _consts[61]))
	lt = AB + 2
	gf = *(*int32)(unsafe.Add(a, _consts[62]))
	if lt <= gf {
		goto fe
	}
	if gf != 0 {
		goto ff
	}
	cU = float64(4096)
fg:
	if base.F64_gt(cU, float64(-2.147483649e+09)) == 0 {
		goto aZ
	}
	if base.F64_lt(cU, float64(2.147483648e+09)) == 0 {
		goto aZ
	}
	lu = base.I32_trunc_sat_f64_s(cU)
fh:
	G = lu
fi:
	if G < lt {
		G = G << 1
		goto fi
	}
	if uint32(G) < 8193 {
		goto fj
	}
	AD = Fn1985(m, G, 0)
	a = m.M
	bX = AD
z:
	lw = 2147483647
	if uint32(bX) < uint32(lw) {
		goto fk
	}
	gh = lw
fl:
	v5 = *(*float64)(unsafe.Add(a, _consts[60]))
	if base.F64_eq(v5, float64(0)) != 0 {
		goto a0
	}
	AL = 0
	lx = *(*int32)(unsafe.Add(a, _consts[61]))
	if lx == AL {
		goto a0
	}
	ly = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, ly+gh, ly+base.I32_trunc_sat_f64_u(v5), lx)
a0:
	*(*int64)(unsafe.Add(a, _consts[63])) = 195
	AM = 0
	*(*float64)(unsafe.Add(a, _consts[60])) = base.F64_convert_i32_u(gh)
	*(*int32)(unsafe.Add(a, _consts[62])) = G
fe:
	up = 0
	*(*int64)(unsafe.Add(a, uint32(ls)+8)) = up
	*(*int64)(unsafe.Add(a, uint32(ls))) = up
	AN = 0
	lz = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[61])) = lz + 2
	O0 = *(*float64)(unsafe.Add(a, _consts[60]))
	*(*uint16)(unsafe.Add(a, uint32(lz+(c+base.I32_trunc_sat_f64_u(O0))))) = uint16(lr)
	AO = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if AO == AN {
		goto a
	}
	bY = 0
	fm = float64(0)
fm:
	if -1 < bY {
		aS = bY
		goto fn
	}
	if base.F64_gt(fm, float64(0)) != 0 {
		goto fo
	}
	lA = 0
fp:
	aS = lA
fn:
	if 2147483646 < uint32(aS) {
		goto a1
	}
	if base.F64_ne(fm, base.F64_convert_i32_u(aS)) != 0 {
		goto a1
	}
	ja = float64(0)
	AP = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if uint32(AP) <= uint32(aS) {
		n = ja
		goto g
	}
	AQ = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	if uint32(AQ) <= uint32(aS) {
		n = ja
		goto g
	}
	AR = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	bA = *(*int64)(unsafe.Add(a, uint32(c+AR+aS<<3)))
	if bA == 0 {
		n = ja
		goto g
	}
	if 18444492273895866367 < uint64(bA) {
		goto fq
	}
	n = base.F64_reinterpret_i64(bA)
g:
	if base.F64_gt(n, float64(-2.147483649e+09)) == 0 {
		goto a2
	}
	if base.F64_lt(n, float64(2.147483648e+09)) == 0 {
		goto a2
	}
	lE = base.I32_trunc_sat_f64_s(n)
fr:
	lF = b + 848
	AT = 0
	AU = *(*int32)(unsafe.Add(a, _consts[61]))
	lG = AU + 2
	gi = *(*int32)(unsafe.Add(a, _consts[62]))
	if lG <= gi {
		goto fs
	}
	if gi != 0 {
		goto ft
	}
	cV = float64(4096)
fu:
	if base.F64_gt(cV, float64(-2.147483649e+09)) == 0 {
		goto a3
	}
	if base.F64_lt(cV, float64(2.147483648e+09)) == 0 {
		goto a3
	}
	lH = base.I32_trunc_sat_f64_s(cV)
fv:
	H = lH
fw:
	if H < lG {
		H = H << 1
		goto fw
	}
	if uint32(H) < 8193 {
		goto fx
	}
	AW = Fn1985(m, H, 0)
	a = m.M
	bZ = AW
A:
	lJ = 2147483647
	if uint32(bZ) < uint32(lJ) {
		goto fy
	}
	gk = lJ
fz:
	v6 = *(*float64)(unsafe.Add(a, _consts[60]))
	if base.F64_eq(v6, float64(0)) != 0 {
		goto a4
	}
	A4 = 0
	lK = *(*int32)(unsafe.Add(a, _consts[61]))
	if lK == A4 {
		goto a4
	}
	lL = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, lL+gk, lL+base.I32_trunc_sat_f64_u(v6), lK)
a4:
	*(*int64)(unsafe.Add(a, _consts[63])) = 195
	A5 = 0
	*(*float64)(unsafe.Add(a, _consts[60])) = base.F64_convert_i32_u(gk)
	*(*int32)(unsafe.Add(a, _consts[62])) = H
fs:
	ur = 0
	*(*int64)(unsafe.Add(a, uint32(lF)+8)) = ur
	*(*int64)(unsafe.Add(a, uint32(lF))) = ur
	A6 = 0
	lM = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[61])) = lM + 2
	O2 = *(*float64)(unsafe.Add(a, _consts[60]))
	lN = 1
	A7 = lE + lN
	*(*uint16)(unsafe.Add(a, uint32(lM+(c+base.I32_trunc_sat_f64_u(O2))))) = uint16(A7)
	lO = bY + lN
	if lO < bY {
		goto fA
	}
	gl = lO
fB:
	v7 = base.F64_convert_i32_s(gl)
	A8 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if base.F64_lt(v7, base.F64_convert_i32_u(A8)) != 0 {
		bY = gl
		fm = v7
		goto fm
	}
	goto a
cB:
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if k2&16 != 0 {
		goto fC
	}
	v2 = float64(22)
fD:
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = v2
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(k2 & 3)
	e5 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = e5
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = e5
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e5
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e5
	NJ = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = NJ
	NK = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = NK
	Fn2085(m, b+848, b+256, b+240)
	a = m.M
	bB = *(*float64)(unsafe.Add(a, uint32(b)+848))
	if base.F64_gt(bB, float64(-2.147483649e+09)) == 0 {
		goto a5
	}
	if base.F64_lt(bB, float64(2.147483648e+09)) == 0 {
		goto a5
	}
	k5 = base.I32_trunc_sat_f64_s(bB)
fE:
	k6 = b + 848
	zX = 0
	zY = *(*int32)(unsafe.Add(a, _consts[61]))
	k7 = zY + 1
	f7 = *(*int32)(unsafe.Add(a, _consts[62]))
	if k7 <= f7 {
		goto fF
	}
	if f7 != 0 {
		goto fG
	}
	cS = float64(4096)
fH:
	if base.F64_gt(cS, float64(-2.147483649e+09)) == 0 {
		goto a6
	}
	if base.F64_lt(cS, float64(2.147483648e+09)) == 0 {
		goto a6
	}
	k8 = base.I32_trunc_sat_f64_s(cS)
fI:
	E = k8
fJ:
	if E < k7 {
		E = E << 1
		goto fJ
	}
	if uint32(E) < 8193 {
		goto fK
	}
	z0 = Fn1985(m, E, 0)
	a = m.M
	bV = z0
B:
	la = 2147483647
	if uint32(bV) < uint32(la) {
		goto fL
	}
	f9 = la
fM:
	v3 = *(*float64)(unsafe.Add(a, _consts[60]))
	if base.F64_eq(v3, float64(0)) != 0 {
		goto a7
	}
	z8 = 0
	lb = *(*int32)(unsafe.Add(a, _consts[61]))
	if lb == z8 {
		goto a7
	}
	lc = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, lc+f9, lc+base.I32_trunc_sat_f64_u(v3), lb)
a7:
	*(*int64)(unsafe.Add(a, _consts[63])) = 195
	z9 = 0
	*(*float64)(unsafe.Add(a, _consts[60])) = base.F64_convert_i32_u(f9)
	*(*int32)(unsafe.Add(a, _consts[62])) = E
fF:
	um = 0
	*(*int64)(unsafe.Add(a, uint32(k6)+8)) = um
	*(*int64)(unsafe.Add(a, uint32(k6))) = um
	Aa = 0
	OV = *(*float64)(unsafe.Add(a, _consts[60]))
	Ab = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(OV)+Ab))) = uint8(k5)
	Ac = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[61])) = Ac + 1
	goto a
cA:
	kV = b + 848
	zG = 0
	zH = *(*int32)(unsafe.Add(a, _consts[61]))
	kW = zH + 1
	f4 = *(*int32)(unsafe.Add(a, _consts[62]))
	if kW <= f4 {
		goto fN
	}
	if f4 != 0 {
		goto fO
	}
	cR = float64(4096)
fP:
	if base.F64_gt(cR, float64(-2.147483649e+09)) == 0 {
		goto a8
	}
	if base.F64_lt(cR, float64(2.147483648e+09)) == 0 {
		goto a8
	}
	kX = base.I32_trunc_sat_f64_s(cR)
fQ:
	D = kX
fR:
	if D < kW {
		D = D << 1
		goto fR
	}
	if uint32(D) < 8193 {
		goto fS
	}
	zJ = Fn1985(m, D, 0)
	a = m.M
	bU = zJ
C:
	kZ = 2147483647
	if uint32(bU) < uint32(kZ) {
		goto fT
	}
	f6 = kZ
fU:
	v1 = *(*float64)(unsafe.Add(a, _consts[60]))
	if base.F64_eq(v1, float64(0)) != 0 {
		goto a9
	}
	zR = 0
	k0 = *(*int32)(unsafe.Add(a, _consts[61]))
	if k0 == zR {
		goto a9
	}
	k1 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, k1+f6, k1+base.I32_trunc_sat_f64_u(v1), k0)
a9:
	*(*int64)(unsafe.Add(a, _consts[63])) = 195
	zS = 0
	*(*float64)(unsafe.Add(a, _consts[60])) = base.F64_convert_i32_u(f6)
	*(*int32)(unsafe.Add(a, _consts[62])) = D
fN:
	ul = 0
	*(*int64)(unsafe.Add(a, uint32(kV)+8)) = ul
	*(*int64)(unsafe.Add(a, uint32(kV))) = ul
	zT = 0
	OU = *(*float64)(unsafe.Add(a, _consts[60]))
	zU = *(*int32)(unsafe.Add(a, _consts[61]))
	zV = 6
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(OU)+zU))) = uint8(zV)
	zW = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[61])) = zW + 1
	goto a
cz:
	dH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch dI {
	case 0:
		goto fV
	default:
	case 2:
		goto fW
	}
	OO = *(*float64)(unsafe.Add(a, _consts[59]))
	dL = base.I32_trunc_sat_f64_u(OO)
D:
	kn = dI + dH
	yR = *(*int32)(unsafe.Add(a, uint32(c+dL+kn<<3+-4)))
	if 255 < yR {
		goto fX
	}
	ko = b + 848
	yS = 0
	yT = *(*int32)(unsafe.Add(a, _consts[61]))
	kp = yT + 1
	fS = *(*int32)(unsafe.Add(a, _consts[62]))
	if kp <= fS {
		goto fY
	}
	if fS != 0 {
		goto fZ
	}
	cO = float64(4096)
f0:
	if base.F64_gt(cO, float64(-2.147483649e+09)) == 0 {
		goto ba
	}
	if base.F64_lt(cO, float64(2.147483648e+09)) == 0 {
		goto ba
	}
	kq = base.I32_trunc_sat_f64_s(cO)
f1:
	A = kq
f2:
	if A < kp {
		A = A << 1
		goto f2
	}
	if uint32(A) < 8193 {
		goto f3
	}
	yV = Fn1985(m, A, 0)
	a = m.M
	bQ = yV
E:
	ks = 2147483647
	if uint32(bQ) < uint32(ks) {
		goto f4
	}
	fU = ks
f5:
	vW = *(*float64)(unsafe.Add(a, _consts[60]))
	if base.F64_eq(vW, float64(0)) != 0 {
		goto bb
	}
	y3 = 0
	kt = *(*int32)(unsafe.Add(a, _consts[61]))
	if kt == y3 {
		goto bb
	}
	ku = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, ku+fU, ku+base.I32_trunc_sat_f64_u(vW), kt)
bb:
	*(*int64)(unsafe.Add(a, _consts[63])) = 195
	y4 = 0
	*(*float64)(unsafe.Add(a, _consts[60])) = base.F64_convert_i32_u(fU)
	*(*int32)(unsafe.Add(a, _consts[62])) = A
fY:
	ui = 0
	*(*int64)(unsafe.Add(a, uint32(ko)+8)) = ui
	*(*int64)(unsafe.Add(a, uint32(ko))) = ui
	y5 = 0
	OP = *(*float64)(unsafe.Add(a, _consts[60]))
	y6 = *(*int32)(unsafe.Add(a, _consts[61]))
	y7 = 4
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(OP)+y6))) = uint8(y7)
	kv = *(*int32)(unsafe.Add(a, _consts[61]))
	fV = kv + 1
	*(*int32)(unsafe.Add(a, _consts[61])) = fV
	kw = b + 848
	kx = kv + 33
	fW = *(*int32)(unsafe.Add(a, _consts[62]))
	if kx <= fW {
		goto f6
	}
	if fW != 0 {
		goto f7
	}
	cP = float64(4096)
f8:
	if base.F64_gt(cP, float64(-2.147483649e+09)) == 0 {
		goto bc
	}
	if base.F64_lt(cP, float64(2.147483648e+09)) == 0 {
		goto bc
	}
	ky = base.I32_trunc_sat_f64_s(cP)
f9:
	B = ky
ga:
	if B < kx {
		B = B << 1
		goto ga
	}
	if uint32(B) < 8193 {
		goto gb
	}
	y9 = Fn1985(m, B, 0)
	a = m.M
	bR = y9
F:
	kA = 2147483647
	if uint32(bR) < uint32(kA) {
		goto gc
	}
	fY = kA
gd:
	vX = *(*float64)(unsafe.Add(a, _consts[60]))
	if base.F64_eq(vX, float64(0)) != 0 {
		goto bd
	}
	zh = 0
	kB = *(*int32)(unsafe.Add(a, _consts[61]))
	if kB == zh {
		goto bd
	}
	kC = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, kC+fY, kC+base.I32_trunc_sat_f64_u(vX), kB)
bd:
	*(*int64)(unsafe.Add(a, _consts[63])) = 195
	zi = 0
	*(*float64)(unsafe.Add(a, _consts[60])) = base.F64_convert_i32_u(fY)
	*(*int32)(unsafe.Add(a, _consts[62])) = B
f6:
	uj = 0
	*(*int64)(unsafe.Add(a, uint32(kw)+8)) = uj
	*(*int64)(unsafe.Add(a, uint32(kw))) = uj
	zj = 0
	OQ = *(*float64)(unsafe.Add(a, _consts[60]))
	dO = c + base.I32_trunc_sat_f64_u(OQ) + fV
	e4 = 0
	*(*int64)(unsafe.Add(a, uint32(dO)+24)) = e4
	*(*int64)(unsafe.Add(a, uint32(dO)+16)) = e4
	*(*int64)(unsafe.Add(a, uint32(dO)+8)) = e4
	*(*int64)(unsafe.Add(a, uint32(dO))) = e4
	zk = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[61])) = zk + 32
	if dI < 1 {
		goto a
	}
	OR = *(*float64)(unsafe.Add(a, _consts[59]))
	dP = dH
	i6 = OR
ge:
	kD = base.I32_trunc_sat_f64_u(i6)
	kE = dP << 3
	kF = *(*int32)(unsafe.Add(a, uint32(c+kD+kE)))
	kG = c + kE
	zl = *(*int32)(unsafe.Add(a, uint32(kG+kD)+4))
	if zl < kF {
		vZ = i6
		goto gf
	}
	bS = kF
gg:
	OS = *(*float64)(unsafe.Add(a, _consts[60]))
	kH = bS>>3 + fV + base.I32_trunc_sat_f64_u(OS)
	kI = 2147483647
	if uint32(kH) < uint32(kI) {
		goto gh
	}
	kJ = kI
gi:
	kK = c + kJ
	zm = int32(*(*uint8)(unsafe.Add(a, uint32(kK))))
	kL = 1
	zn = int32(int64(zm) | int64(kL<<(uint(bS&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(kK))) = uint8(zn)
	kM = bS + kL
	if kM < bS {
		goto gj
	}
	fZ = kM
gk:
	vY = *(*float64)(unsafe.Add(a, _consts[59]))
	zo = *(*int32)(unsafe.Add(a, uint32(kG+base.I32_trunc_sat_f64_u(vY))+4))
	if fZ <= zo {
		bS = fZ
		goto gg
	}
	vZ = vY
gf:
	kN = dP + 1
	if kN < dP {
		goto gl
	}
	f0 = kN
gm:
	if f0 < kn {
		dP = f0
		i6 = vZ
		goto ge
	}
	goto a
cy:
	bI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if 255 < bI {
		goto gn
	}
	jf = b + 848
	wU = 0
	wV = *(*int32)(unsafe.Add(a, _consts[61]))
	jg = wV + 1
	fs = *(*int32)(unsafe.Add(a, _consts[62]))
	if jg <= fs {
		goto gp
	}
	if fs != 0 {
		goto gq
	}
	cH = float64(4096)
gr:
	if base.F64_gt(cH, float64(-2.147483649e+09)) == 0 {
		goto be
	}
	if base.F64_lt(cH, float64(2.147483648e+09)) == 0 {
		goto be
	}
	jh = base.I32_trunc_sat_f64_s(cH)
gs:
	t = jh
gt:
	if t < jg {
		t = t << 1
		goto gt
	}
	if uint32(t) < 8193 {
		goto gu
	}
	wX = Fn1985(m, t, 0)
	a = m.M
	bJ = wX
G:
	jj = 2147483647
	if uint32(bJ) < uint32(jj) {
		goto gv
	}
	fu = jj
gw:
	vP = *(*float64)(unsafe.Add(a, _consts[60]))
	if base.F64_eq(vP, float64(0)) != 0 {
		goto bf
	}
	w5 = 0
	jk = *(*int32)(unsafe.Add(a, _consts[61]))
	if jk == w5 {
		goto bf
	}
	jl = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, jl+fu, jl+base.I32_trunc_sat_f64_u(vP), jk)
bf:
	*(*int64)(unsafe.Add(a, _consts[63])) = 195
	w6 = 0
	*(*float64)(unsafe.Add(a, _consts[60])) = base.F64_convert_i32_u(fu)
	*(*int32)(unsafe.Add(a, _consts[62])) = t
gp:
	t8 = 0
	*(*int64)(unsafe.Add(a, uint32(jf)+8)) = t8
	*(*int64)(unsafe.Add(a, uint32(jf))) = t8
	w7 = 0
	OB = *(*float64)(unsafe.Add(a, _consts[60]))
	w8 = *(*int32)(unsafe.Add(a, _consts[61]))
	jm = 1
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(OB)+w8))) = uint8(jm)
	jn = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[61])) = jn + jm
	jo = b + 848
	jp = jn + 2
	fv = *(*int32)(unsafe.Add(a, _consts[62]))
	if jp <= fv {
		goto gx
	}
	if fv != 0 {
		goto gy
	}
	cI = float64(4096)
gz:
	if base.F64_gt(cI, float64(-2.147483649e+09)) == 0 {
		goto bg
	}
	if base.F64_lt(cI, float64(2.147483648e+09)) == 0 {
		goto bg
	}
	jq = base.I32_trunc_sat_f64_s(cI)
gA:
	u = jq
gB:
	if u < jp {
		u = u << 1
		goto gB
	}
	if uint32(u) < 8193 {
		goto gC
	}
	xa = Fn1985(m, u, 0)
	a = m.M
	bK = xa
H:
	js = 2147483647
	if uint32(bK) < uint32(js) {
		goto gD
	}
	fx = js
gE:
	vQ = *(*float64)(unsafe.Add(a, _consts[60]))
	if base.F64_eq(vQ, float64(0)) != 0 {
		goto bh
	}
	xi = 0
	jt = *(*int32)(unsafe.Add(a, _consts[61]))
	if jt == xi {
		goto bh
	}
	ju = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, ju+fx, ju+base.I32_trunc_sat_f64_u(vQ), jt)
bh:
	*(*int64)(unsafe.Add(a, _consts[63])) = 195
	xj = 0
	*(*float64)(unsafe.Add(a, _consts[60])) = base.F64_convert_i32_u(fx)
	*(*int32)(unsafe.Add(a, _consts[62])) = u
gx:
	t9 = 0
	*(*int64)(unsafe.Add(a, uint32(jo)+8)) = t9
	*(*int64)(unsafe.Add(a, uint32(jo))) = t9
	xk = 0
	OC = *(*float64)(unsafe.Add(a, _consts[60]))
	xl = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(OC)+xl))) = uint8(bI)
	xm = *(*int32)(unsafe.Add(a, _consts[61]))
	fK = xm + 1
bi:
	*(*int32)(unsafe.Add(a, _consts[61])) = fK
	goto a
gn:
	if 65535 < uint32(bI) {
		goto gF
	}
	jv = b + 848
	xn = 0
	xo = *(*int32)(unsafe.Add(a, _consts[61]))
	jw = xo + 1
	fy = *(*int32)(unsafe.Add(a, _consts[62]))
	if jw <= fy {
		goto gG
	}
	if fy != 0 {
		goto gH
	}
	cJ = float64(4096)
gI:
	if base.F64_gt(cJ, float64(-2.147483649e+09)) == 0 {
		goto bj
	}
	if base.F64_lt(cJ, float64(2.147483648e+09)) == 0 {
		goto bj
	}
	jx = base.I32_trunc_sat_f64_s(cJ)
gJ:
	v = jx
gK:
	if v < jw {
		v = v << 1
		goto gK
	}
	if uint32(v) < 8193 {
		goto gL
	}
	xq = Fn1985(m, v, 0)
	a = m.M
	bL = xq
I:
	jz = 2147483647
	if uint32(bL) < uint32(jz) {
		goto gM
	}
	fA = jz
gN:
	vR = *(*float64)(unsafe.Add(a, _consts[60]))
	if base.F64_eq(vR, float64(0)) != 0 {
		goto bk
	}
	xy = 0
	jA = *(*int32)(unsafe.Add(a, _consts[61]))
	if jA == xy {
		goto bk
	}
	jB = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, jB+fA, jB+base.I32_trunc_sat_f64_u(vR), jA)
bk:
	*(*int64)(unsafe.Add(a, _consts[63])) = 195
	xz = 0
	*(*float64)(unsafe.Add(a, _consts[60])) = base.F64_convert_i32_u(fA)
	*(*int32)(unsafe.Add(a, _consts[62])) = v
gG:
	ua = 0
	*(*int64)(unsafe.Add(a, uint32(jv)+8)) = ua
	*(*int64)(unsafe.Add(a, uint32(jv))) = ua
	xA = 0
	OD = *(*float64)(unsafe.Add(a, _consts[60]))
	xB = *(*int32)(unsafe.Add(a, _consts[61]))
	xC = 2
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(OD)+xB))) = uint8(xC)
	jC = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[61])) = jC + 1
	jD = b + 848
	jE = jC + 3
	fB = *(*int32)(unsafe.Add(a, _consts[62]))
	if jE <= fB {
		goto gO
	}
	if fB != 0 {
		goto gP
	}
	cK = float64(4096)
gQ:
	if base.F64_gt(cK, float64(-2.147483649e+09)) == 0 {
		goto bl
	}
	if base.F64_lt(cK, float64(2.147483648e+09)) == 0 {
		goto bl
	}
	jF = base.I32_trunc_sat_f64_s(cK)
gR:
	w = jF
gS:
	if w < jE {
		w = w << 1
		goto gS
	}
	if uint32(w) < 8193 {
		goto gT
	}
	xE = Fn1985(m, w, 0)
	a = m.M
	bM = xE
J:
	jH = 2147483647
	if uint32(bM) < uint32(jH) {
		goto gU
	}
	fD = jH
gV:
	vS = *(*float64)(unsafe.Add(a, _consts[60]))
	if base.F64_eq(vS, float64(0)) != 0 {
		goto bm
	}
	xM = 0
	jI = *(*int32)(unsafe.Add(a, _consts[61]))
	if jI == xM {
		goto bm
	}
	jJ = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, jJ+fD, jJ+base.I32_trunc_sat_f64_u(vS), jI)
bm:
	*(*int64)(unsafe.Add(a, _consts[63])) = 195
	xN = 0
	*(*float64)(unsafe.Add(a, _consts[60])) = base.F64_convert_i32_u(fD)
	*(*int32)(unsafe.Add(a, _consts[62])) = w
gO:
	ub = 0
	*(*int64)(unsafe.Add(a, uint32(jD)+8)) = ub
	*(*int64)(unsafe.Add(a, uint32(jD))) = ub
	xO = 0
	OE = *(*float64)(unsafe.Add(a, _consts[60]))
	jK = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*uint16)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(OE)+jK))) = uint16(bI)
	fK = jK + 2
	goto bi
be:
	wW = Fn1972(m, cH)
	a = m.M
	jh = wW
	goto gs
gq:
	cH = base.F64_convert_i32_s(fs)
	goto gr
gu:
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(t+7)>>3))+uint32(_consts[67]))))
	dB = int32(*(*uint16)(unsafe.Add(a, uint32(ji<<1)+uint32(_consts[2]))))
	ft = ji * 12
	aC = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[3])))
	wY = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[4])))
	if uint32(wY) <= uint32(aC) {
		goto gW
	}
	*(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[3]))) = aC + dB
	wZ = 0
	w0 = *(*int32)(unsafe.Add(a, _consts[5]))
	w1 = 254
	*(*uint8)(unsafe.Add(a, uint32(w0+int32(uint32(aC)>>4)))) = uint8(w1)
	if dB == wZ {
		bJ = aC
		goto G
	}
	w2 = 0
	w3 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, w3+aC, w2, dB)
	bJ = aC
	goto G
gW:
	w4 = Fn1985(m, dB, 0)
	a = m.M
	bJ = w4
	goto G
gv:
	fu = bJ
	goto gw
bg:
	w9 = Fn1972(m, cI)
	a = m.M
	jq = w9
	goto gA
gy:
	cI = base.F64_convert_i32_s(fv)
	goto gz
gC:
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(u+7)>>3))+uint32(_consts[67]))))
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(jr<<1)+uint32(_consts[2]))))
	fw = jr * 12
	aD = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[3])))
	xb = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[4])))
	if uint32(xb) <= uint32(aD) {
		goto gX
	}
	*(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[3]))) = aD + dC
	xc = 0
	xd = *(*int32)(unsafe.Add(a, _consts[5]))
	xe = 254
	*(*uint8)(unsafe.Add(a, uint32(xd+int32(uint32(aD)>>4)))) = uint8(xe)
	if dC == xc {
		bK = aD
		goto H
	}
	xf = 0
	xg = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, xg+aD, xf, dC)
	bK = aD
	goto H
gX:
	xh = Fn1985(m, dC, 0)
	a = m.M
	bK = xh
	goto H
gD:
	fx = bK
	goto gE
gF:
	jL = b + 848
	xP = 0
	xQ = *(*int32)(unsafe.Add(a, _consts[61]))
	jM = xQ + 1
	fE = *(*int32)(unsafe.Add(a, _consts[62]))
	if jM <= fE {
		goto gY
	}
	if fE != 0 {
		goto gZ
	}
	cL = float64(4096)
g0:
	if base.F64_gt(cL, float64(-2.147483649e+09)) == 0 {
		goto bn
	}
	if base.F64_lt(cL, float64(2.147483648e+09)) == 0 {
		goto bn
	}
	jN = base.I32_trunc_sat_f64_s(cL)
g1:
	x = jN
g2:
	if x < jM {
		x = x << 1
		goto g2
	}
	if uint32(x) < 8193 {
		goto g3
	}
	xS = Fn1985(m, x, 0)
	a = m.M
	bN = xS
K:
	jP = 2147483647
	if uint32(bN) < uint32(jP) {
		goto g4
	}
	fG = jP
g5:
	vT = *(*float64)(unsafe.Add(a, _consts[60]))
	if base.F64_eq(vT, float64(0)) != 0 {
		goto bo
	}
	x0 = 0
	jQ = *(*int32)(unsafe.Add(a, _consts[61]))
	if jQ == x0 {
		goto bo
	}
	jR = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, jR+fG, jR+base.I32_trunc_sat_f64_u(vT), jQ)
bo:
	*(*int64)(unsafe.Add(a, _consts[63])) = 195
	x1 = 0
	*(*float64)(unsafe.Add(a, _consts[60])) = base.F64_convert_i32_u(fG)
	*(*int32)(unsafe.Add(a, _consts[62])) = x
gY:
	uc = 0
	*(*int64)(unsafe.Add(a, uint32(jL)+8)) = uc
	*(*int64)(unsafe.Add(a, uint32(jL))) = uc
	x2 = 0
	OF = *(*float64)(unsafe.Add(a, _consts[60]))
	x3 = *(*int32)(unsafe.Add(a, _consts[61]))
	x4 = 29
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(OF)+x3))) = uint8(x4)
	jS = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[61])) = jS + 1
	jT = b + 848
	jU = jS + 5
	fH = *(*int32)(unsafe.Add(a, _consts[62]))
	if jU <= fH {
		goto g6
	}
	if fH != 0 {
		goto g7
	}
	cM = float64(4096)
g8:
	if base.F64_gt(cM, float64(-2.147483649e+09)) == 0 {
		goto bp
	}
	if base.F64_lt(cM, float64(2.147483648e+09)) == 0 {
		goto bp
	}
	jV = base.I32_trunc_sat_f64_s(cM)
g9:
	y = jV
ha:
	if y < jU {
		y = y << 1
		goto ha
	}
	if uint32(y) < 8193 {
		goto hb
	}
	x6 = Fn1985(m, y, 0)
	a = m.M
	bO = x6
L:
	jX = 2147483647
	if uint32(bO) < uint32(jX) {
		goto hc
	}
	fJ = jX
hd:
	vU = *(*float64)(unsafe.Add(a, _consts[60]))
	if base.F64_eq(vU, float64(0)) != 0 {
		goto bq
	}
	ye = 0
	jY = *(*int32)(unsafe.Add(a, _consts[61]))
	if jY == ye {
		goto bq
	}
	jZ = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, jZ+fJ, jZ+base.I32_trunc_sat_f64_u(vU), jY)
bq:
	*(*int64)(unsafe.Add(a, _consts[63])) = 195
	yf = 0
	*(*float64)(unsafe.Add(a, _consts[60])) = base.F64_convert_i32_u(fJ)
	*(*int32)(unsafe.Add(a, _consts[62])) = y
g6:
	ud = 0
	*(*int64)(unsafe.Add(a, uint32(jT)+8)) = ud
	*(*int64)(unsafe.Add(a, uint32(jT))) = ud
	yg = 0
	OG = *(*float64)(unsafe.Add(a, _consts[60]))
	yh = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(OG)+yh))) = bI
	yi = *(*int32)(unsafe.Add(a, _consts[61]))
	fK = yi + 4
	goto bi
bj:
	xp = Fn1972(m, cJ)
	a = m.M
	jx = xp
	goto gJ
gH:
	cJ = base.F64_convert_i32_s(fy)
	goto gI
gL:
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(v+7)>>3))+uint32(_consts[67]))))
	dD = int32(*(*uint16)(unsafe.Add(a, uint32(jy<<1)+uint32(_consts[2]))))
	fz = jy * 12
	aE = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[3])))
	xr = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[4])))
	if uint32(xr) <= uint32(aE) {
		goto he
	}
	*(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[3]))) = aE + dD
	xs = 0
	xt = *(*int32)(unsafe.Add(a, _consts[5]))
	xu = 254
	*(*uint8)(unsafe.Add(a, uint32(xt+int32(uint32(aE)>>4)))) = uint8(xu)
	if dD == xs {
		bL = aE
		goto I
	}
	xv = 0
	xw = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, xw+aE, xv, dD)
	bL = aE
	goto I
he:
	xx = Fn1985(m, dD, 0)
	a = m.M
	bL = xx
	goto I
gM:
	fA = bL
	goto gN
bl:
	xD = Fn1972(m, cK)
	a = m.M
	jF = xD
	goto gR
gP:
	cK = base.F64_convert_i32_s(fB)
	goto gQ
gT:
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(w+7)>>3))+uint32(_consts[67]))))
	dE = int32(*(*uint16)(unsafe.Add(a, uint32(jG<<1)+uint32(_consts[2]))))
	fC = jG * 12
	aF = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[3])))
	xF = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[4])))
	if uint32(xF) <= uint32(aF) {
		goto hf
	}
	*(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[3]))) = aF + dE
	xG = 0
	xH = *(*int32)(unsafe.Add(a, _consts[5]))
	xI = 254
	*(*uint8)(unsafe.Add(a, uint32(xH+int32(uint32(aF)>>4)))) = uint8(xI)
	if dE == xG {
		bM = aF
		goto J
	}
	xJ = 0
	xK = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, xK+aF, xJ, dE)
	bM = aF
	goto J
hf:
	xL = Fn1985(m, dE, 0)
	a = m.M
	bM = xL
	goto J
gU:
	fD = bM
	goto gV
bn:
	xR = Fn1972(m, cL)
	a = m.M
	jN = xR
	goto g1
gZ:
	cL = base.F64_convert_i32_s(fE)
	goto g0
g3:
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(x+7)>>3))+uint32(_consts[67]))))
	dF = int32(*(*uint16)(unsafe.Add(a, uint32(jO<<1)+uint32(_consts[2]))))
	fF = jO * 12
	aG = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[3])))
	xT = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[4])))
	if uint32(xT) <= uint32(aG) {
		goto hg
	}
	*(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[3]))) = aG + dF
	xU = 0
	xV = *(*int32)(unsafe.Add(a, _consts[5]))
	xW = 254
	*(*uint8)(unsafe.Add(a, uint32(xV+int32(uint32(aG)>>4)))) = uint8(xW)
	if dF == xU {
		bN = aG
		goto K
	}
	xX = 0
	xY = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, xY+aG, xX, dF)
	bN = aG
	goto K
hg:
	xZ = Fn1985(m, dF, 0)
	a = m.M
	bN = xZ
	goto K
g4:
	fG = bN
	goto g5
bp:
	x5 = Fn1972(m, cM)
	a = m.M
	jV = x5
	goto g9
g7:
	cM = base.F64_convert_i32_s(fH)
	goto g8
hb:
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(y+7)>>3))+uint32(_consts[67]))))
	dG = int32(*(*uint16)(unsafe.Add(a, uint32(jW<<1)+uint32(_consts[2]))))
	fI = jW * 12
	aH = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[3])))
	x7 = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[4])))
	if uint32(x7) <= uint32(aH) {
		goto hh
	}
	*(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[3]))) = aH + dG
	x8 = 0
	x9 = *(*int32)(unsafe.Add(a, _consts[5]))
	ya = 254
	*(*uint8)(unsafe.Add(a, uint32(x9+int32(uint32(aH)>>4)))) = uint8(ya)
	if dG == x8 {
		bO = aH
		goto L
	}
	yb = 0
	yc = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, yc+aH, yb, dG)
	bO = aH
	goto L
hh:
	yd = Fn1985(m, dG, 0)
	a = m.M
	bO = yd
	goto L
hc:
	fJ = bO
	goto hd
fW:
	OI = *(*float64)(unsafe.Add(a, _consts[59]))
	dK = base.I32_trunc_sat_f64_u(OI)
	j7 = c + dK
	fO = dH << 3
	j8 = j7 + fO
	yA = *(*int32)(unsafe.Add(a, uint32(j8)))
	yB = *(*int32)(unsafe.Add(a, uint32(j8)+4))
	if yA != yB {
		dL = dK
		goto D
	}
	j9 = fO + 8
	ka = j7 + j9
	yC = *(*int32)(unsafe.Add(a, uint32(ka)))
	kb = *(*int32)(unsafe.Add(a, uint32(ka)+4))
	if yC != kb {
		dL = dK
		goto D
	}
	if 55295 < kb {
		dL = dK
		goto D
	}
	kc = b + 848
	yD = 3
	yE = 0
	yF = m.G0
	kd = 16
	fP = yF - kd
	m.G0 = fP
	ke = 1
	Fn852(m, fP, ke)
	a = m.M
	yG = *(*int32)(unsafe.Add(a, _consts[0]))
	OJ = *(*float64)(unsafe.Add(a, _consts[60]))
	yH = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*uint8)(unsafe.Add(a, uint32(yG+base.I32_trunc_sat_f64_u(OJ)+yH))) = uint8(yD)
	uf = 0
	*(*int64)(unsafe.Add(a, uint32(kc))) = uf
	*(*int64)(unsafe.Add(a, uint32(kc)+8)) = uf
	yI = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[61])) = yI + ke
	m.G0 = fP + kd
	kf = b + 848
	yJ = 0
	OK = *(*float64)(unsafe.Add(a, _consts[59]))
	yK = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(OK)+fO)))
	yL = m.G0
	kg = 16
	fQ = yL - kg
	m.G0 = fQ
	kh = 2
	Fn852(m, fQ, kh)
	a = m.M
	ug = 0
	*(*int64)(unsafe.Add(a, uint32(kf))) = ug
	*(*int64)(unsafe.Add(a, uint32(kf)+8)) = ug
	ki = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[61])) = ki + kh
	yM = *(*int32)(unsafe.Add(a, _consts[0]))
	OL = *(*float64)(unsafe.Add(a, _consts[60]))
	*(*uint16)(unsafe.Add(a, uint32(ki+(yM+base.I32_trunc_sat_f64_u(OL))))) = uint16(yK)
	m.G0 = fQ + kg
	kj = b + 848
	yN = 0
	OM = *(*float64)(unsafe.Add(a, _consts[59]))
	yO = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(OM)+j9)))
	yP = m.G0
	kk = 16
	fR = yP - kk
	m.G0 = fR
	kl = 2
	Fn852(m, fR, kl)
	a = m.M
	uh = 0
	*(*int64)(unsafe.Add(a, uint32(kj))) = uh
	*(*int64)(unsafe.Add(a, uint32(kj)+8)) = uh
	km = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[61])) = km + kl
	yQ = *(*int32)(unsafe.Add(a, _consts[0]))
	ON = *(*float64)(unsafe.Add(a, _consts[60]))
	*(*uint16)(unsafe.Add(a, uint32(km+(yQ+base.I32_trunc_sat_f64_u(ON))))) = uint16(yO)
	m.G0 = fR + kk
	goto a
fV:
	j0 = b + 848
	yj = 0
	yk = *(*int32)(unsafe.Add(a, _consts[61]))
	j1 = yk + 1
	fL = *(*int32)(unsafe.Add(a, _consts[62]))
	if j1 <= fL {
		goto hi
	}
	if fL != 0 {
		goto hj
	}
	cN = float64(4096)
hk:
	if base.F64_gt(cN, float64(-2.147483649e+09)) == 0 {
		goto br
	}
	if base.F64_lt(cN, float64(2.147483648e+09)) == 0 {
		goto br
	}
	j2 = base.I32_trunc_sat_f64_s(cN)
hl:
	z = j2
hm:
	if z < j1 {
		z = z << 1
		goto hm
	}
	if uint32(z) < 8193 {
		goto hn
	}
	ym = Fn1985(m, z, 0)
	a = m.M
	bP = ym
M:
	j4 = 2147483647
	if uint32(bP) < uint32(j4) {
		goto ho
	}
	fN = j4
hp:
	vV = *(*float64)(unsafe.Add(a, _consts[60]))
	if base.F64_eq(vV, float64(0)) != 0 {
		goto bs
	}
	yu = 0
	j5 = *(*int32)(unsafe.Add(a, _consts[61]))
	if j5 == yu {
		goto bs
	}
	j6 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, j6+fN, j6+base.I32_trunc_sat_f64_u(vV), j5)
bs:
	*(*int64)(unsafe.Add(a, _consts[63])) = 195
	yv = 0
	*(*float64)(unsafe.Add(a, _consts[60])) = base.F64_convert_i32_u(fN)
	*(*int32)(unsafe.Add(a, _consts[62])) = z
hi:
	ue = 0
	*(*int64)(unsafe.Add(a, uint32(j0)+8)) = ue
	*(*int64)(unsafe.Add(a, uint32(j0))) = ue
	yw = 0
	OH = *(*float64)(unsafe.Add(a, _consts[60]))
	yx = *(*int32)(unsafe.Add(a, _consts[61]))
	yy = 28
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(OH)+yx))) = uint8(yy)
	yz = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[61])) = yz + 1
	goto a
br:
	yl = Fn1972(m, cN)
	a = m.M
	j2 = yl
	goto hl
hj:
	cN = base.F64_convert_i32_s(fL)
	goto hk
hn:
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(z+7)>>3))+uint32(_consts[67]))))
	dJ = int32(*(*uint16)(unsafe.Add(a, uint32(j3<<1)+uint32(_consts[2]))))
	fM = j3 * 12
	aI = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[3])))
	yn = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[4])))
	if uint32(yn) <= uint32(aI) {
		goto hq
	}
	*(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[3]))) = aI + dJ
	yo = 0
	yp = *(*int32)(unsafe.Add(a, _consts[5]))
	yq = 254
	*(*uint8)(unsafe.Add(a, uint32(yp+int32(uint32(aI)>>4)))) = uint8(yq)
	if dJ == yo {
		bP = aI
		goto M
	}
	yr = 0
	ys = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, ys+aI, yr, dJ)
	bP = aI
	goto M
hq:
	yt = Fn1985(m, dJ, 0)
	a = m.M
	bP = yt
	goto M
ho:
	fN = bP
	goto hp
fX:
	kO = b + 848
	zp = 0
	zq = *(*int32)(unsafe.Add(a, _consts[61]))
	kP = zq + 1
	f1 = *(*int32)(unsafe.Add(a, _consts[62]))
	if kP <= f1 {
		goto hr
	}
	if f1 != 0 {
		goto hs
	}
	cQ = float64(4096)
ht:
	if base.F64_gt(cQ, float64(-2.147483649e+09)) == 0 {
		goto bt
	}
	if base.F64_lt(cQ, float64(2.147483648e+09)) == 0 {
		goto bt
	}
	kQ = base.I32_trunc_sat_f64_s(cQ)
hu:
	C = kQ
hv:
	if C < kP {
		C = C << 1
		goto hv
	}
	if uint32(C) < 8193 {
		goto hw
	}
	zs = Fn1985(m, C, 0)
	a = m.M
	bT = zs
N:
	kS = 2147483647
	if uint32(bT) < uint32(kS) {
		goto hx
	}
	f3 = kS
hy:
	v0 = *(*float64)(unsafe.Add(a, _consts[60]))
	if base.F64_eq(v0, float64(0)) != 0 {
		goto bu
	}
	zA = 0
	kT = *(*int32)(unsafe.Add(a, _consts[61]))
	if kT == zA {
		goto bu
	}
	kU = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, kU+f3, kU+base.I32_trunc_sat_f64_u(v0), kT)
bu:
	*(*int64)(unsafe.Add(a, _consts[63])) = 195
	zB = 0
	*(*float64)(unsafe.Add(a, _consts[60])) = base.F64_convert_i32_u(f3)
	*(*int32)(unsafe.Add(a, _consts[62])) = C
hr:
	uk = 0
	*(*int64)(unsafe.Add(a, uint32(kO)+8)) = uk
	*(*int64)(unsafe.Add(a, uint32(kO))) = uk
	zC = 0
	OT = *(*float64)(unsafe.Add(a, _consts[60]))
	zD = *(*int32)(unsafe.Add(a, _consts[61]))
	zE = 5
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(OT)+zD))) = uint8(zE)
	zF = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[61])) = zF + 1
	Fn906(m, b+848, dH, dI)
	a = m.M
	goto a
ba:
	yU = Fn1972(m, cO)
	a = m.M
	kq = yU
	goto f1
fZ:
	cO = base.F64_convert_i32_s(fS)
	goto f0
f3:
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(A+7)>>3))+uint32(_consts[67]))))
	dM = int32(*(*uint16)(unsafe.Add(a, uint32(kr<<1)+uint32(_consts[2]))))
	fT = kr * 12
	aJ = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[3])))
	yW = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[4])))
	if uint32(yW) <= uint32(aJ) {
		goto hz
	}
	*(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[3]))) = aJ + dM
	yX = 0
	yY = *(*int32)(unsafe.Add(a, _consts[5]))
	yZ = 254
	*(*uint8)(unsafe.Add(a, uint32(yY+int32(uint32(aJ)>>4)))) = uint8(yZ)
	if dM == yX {
		bQ = aJ
		goto E
	}
	y0 = 0
	y1 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, y1+aJ, y0, dM)
	bQ = aJ
	goto E
hz:
	y2 = Fn1985(m, dM, 0)
	a = m.M
	bQ = y2
	goto E
f4:
	fU = bQ
	goto f5
bc:
	y8 = Fn1972(m, cP)
	a = m.M
	ky = y8
	goto f9
f7:
	cP = base.F64_convert_i32_s(fW)
	goto f8
gb:
	kz = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(B+7)>>3))+uint32(_consts[67]))))
	dN = int32(*(*uint16)(unsafe.Add(a, uint32(kz<<1)+uint32(_consts[2]))))
	fX = kz * 12
	aK = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[3])))
	za = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[4])))
	if uint32(za) <= uint32(aK) {
		goto hA
	}
	*(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[3]))) = aK + dN
	zb = 0
	zc = *(*int32)(unsafe.Add(a, _consts[5]))
	zd = 254
	*(*uint8)(unsafe.Add(a, uint32(zc+int32(uint32(aK)>>4)))) = uint8(zd)
	if dN == zb {
		bR = aK
		goto F
	}
	ze = 0
	zf = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, zf+aK, ze, dN)
	bR = aK
	goto F
hA:
	zg = Fn1985(m, dN, 0)
	a = m.M
	bR = zg
	goto F
gc:
	fY = bR
	goto gd
gh:
	kJ = kH
	goto gi
gj:
	fZ = 2147483647
	goto gk
gl:
	f0 = 2147483647
	goto gm
bt:
	zr = Fn1972(m, cQ)
	a = m.M
	kQ = zr
	goto hu
hs:
	cQ = base.F64_convert_i32_s(f1)
	goto ht
hw:
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(C+7)>>3))+uint32(_consts[67]))))
	dQ = int32(*(*uint16)(unsafe.Add(a, uint32(kR<<1)+uint32(_consts[2]))))
	f2 = kR * 12
	aL = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[3])))
	zt = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[4])))
	if uint32(zt) <= uint32(aL) {
		goto hB
	}
	*(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[3]))) = aL + dQ
	zu = 0
	zv = *(*int32)(unsafe.Add(a, _consts[5]))
	zw = 254
	*(*uint8)(unsafe.Add(a, uint32(zv+int32(uint32(aL)>>4)))) = uint8(zw)
	if dQ == zu {
		bT = aL
		goto N
	}
	zx = 0
	zy = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, zy+aL, zx, dQ)
	bT = aL
	goto N
hB:
	zz = Fn1985(m, dQ, 0)
	a = m.M
	bT = zz
	goto N
hx:
	f3 = bT
	goto hy
a8:
	zI = Fn1972(m, cR)
	a = m.M
	kX = zI
	goto fQ
fO:
	cR = base.F64_convert_i32_s(f4)
	goto fP
fS:
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(D+7)>>3))+uint32(_consts[67]))))
	dR = int32(*(*uint16)(unsafe.Add(a, uint32(kY<<1)+uint32(_consts[2]))))
	f5 = kY * 12
	aM = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[3])))
	zK = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[4])))
	if uint32(zK) <= uint32(aM) {
		goto hC
	}
	*(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[3]))) = aM + dR
	zL = 0
	zM = *(*int32)(unsafe.Add(a, _consts[5]))
	zN = 254
	*(*uint8)(unsafe.Add(a, uint32(zM+int32(uint32(aM)>>4)))) = uint8(zN)
	if dR == zL {
		bU = aM
		goto C
	}
	zO = 0
	zP = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, zP+aM, zO, dR)
	bU = aM
	goto C
hC:
	zQ = Fn1985(m, dR, 0)
	a = m.M
	bU = zQ
	goto C
fT:
	f6 = bU
	goto fU
fC:
	v2 = float64(34)
	goto fD
a5:
	if base.F64_lt(bB, float64(0)) != 0 {
		goto hD
	}
	k3 = 2147483647
hE:
	if base.F64_ne(bB, bB) != 0 {
		goto hF
	}
	k4 = k3
hG:
	k5 = k4
	goto fE
hD:
	k3 = -2147483648
	goto hE
hF:
	k4 = 0
	goto hG
a6:
	zZ = Fn1972(m, cS)
	a = m.M
	k8 = zZ
	goto fI
fG:
	cS = base.F64_convert_i32_s(f7)
	goto fH
fK:
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(E+7)>>3))+uint32(_consts[67]))))
	dS = int32(*(*uint16)(unsafe.Add(a, uint32(k9<<1)+uint32(_consts[2]))))
	f8 = k9 * 12
	aN = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[3])))
	z1 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[4])))
	if uint32(z1) <= uint32(aN) {
		goto hH
	}
	*(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[3]))) = aN + dS
	z2 = 0
	z3 = *(*int32)(unsafe.Add(a, _consts[5]))
	z4 = 254
	*(*uint8)(unsafe.Add(a, uint32(z3+int32(uint32(aN)>>4)))) = uint8(z4)
	if dS == z2 {
		bV = aN
		goto B
	}
	z5 = 0
	z6 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, z6+aN, z5, dS)
	bV = aN
	goto B
hH:
	z7 = Fn1985(m, dS, 0)
	a = m.M
	bV = z7
	goto B
fL:
	f9 = bV
	goto fM
eU:
	A9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	lP = b + 848
	Ba = 0
	Bb = *(*int32)(unsafe.Add(a, _consts[61]))
	lQ = Bb + 1
	gm = *(*int32)(unsafe.Add(a, _consts[62]))
	if lQ <= gm {
		goto hI
	}
	if gm != 0 {
		goto hJ
	}
	cW = float64(4096)
hK:
	if base.F64_gt(cW, float64(-2.147483649e+09)) == 0 {
		goto bv
	}
	if base.F64_lt(cW, float64(2.147483648e+09)) == 0 {
		goto bv
	}
	lR = base.I32_trunc_sat_f64_s(cW)
hL:
	I = lR
hM:
	if I < lQ {
		I = I << 1
		goto hM
	}
	if uint32(I) < 8193 {
		goto hN
	}
	Bd = Fn1985(m, I, 0)
	a = m.M
	b0 = Bd
O:
	lT = 2147483647
	if uint32(b0) < uint32(lT) {
		goto hO
	}
	gp = lT
hP:
	v8 = *(*float64)(unsafe.Add(a, _consts[60]))
	if base.F64_eq(v8, float64(0)) != 0 {
		goto bw
	}
	Bl = 0
	lU = *(*int32)(unsafe.Add(a, _consts[61]))
	if lU == Bl {
		goto bw
	}
	lV = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, lV+gp, lV+base.I32_trunc_sat_f64_u(v8), lU)
bw:
	*(*int64)(unsafe.Add(a, _consts[63])) = 195
	Bm = 0
	*(*float64)(unsafe.Add(a, _consts[60])) = base.F64_convert_i32_u(gp)
	*(*int32)(unsafe.Add(a, _consts[62])) = I
hI:
	us = 0
	*(*int64)(unsafe.Add(a, uint32(lP)+8)) = us
	*(*int64)(unsafe.Add(a, uint32(lP))) = us
	Bn = 0
	O3 = *(*float64)(unsafe.Add(a, _consts[60]))
	Bo = *(*int32)(unsafe.Add(a, _consts[61]))
	if A9 != 0 {
		goto hQ
	}
	lW = 20
hR:
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(O3)+Bo))) = uint8(lW)
	Bp = 0
	lX = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[61])) = lX + 1
	lY = b + 848
	lZ = lX + 3
	gq = *(*int32)(unsafe.Add(a, _consts[62]))
	if lZ <= gq {
		goto hS
	}
	if gq != 0 {
		goto hT
	}
	cX = float64(4096)
hU:
	if base.F64_gt(cX, float64(-2.147483649e+09)) == 0 {
		goto bx
	}
	if base.F64_lt(cX, float64(2.147483648e+09)) == 0 {
		goto bx
	}
	l3 = base.I32_trunc_sat_f64_s(cX)
hV:
	J = l3
hW:
	if J < lZ {
		J = J << 1
		goto hW
	}
	if uint32(J) < 8193 {
		goto hX
	}
	Br = Fn1985(m, J, 0)
	a = m.M
	b1 = Br
P:
	l5 = 2147483647
	if uint32(b1) < uint32(l5) {
		goto hY
	}
	gs = l5
hZ:
	v9 = *(*float64)(unsafe.Add(a, _consts[60]))
	if base.F64_eq(v9, float64(0)) != 0 {
		goto by
	}
	Bz = 0
	l6 = *(*int32)(unsafe.Add(a, _consts[61]))
	if l6 == Bz {
		goto by
	}
	l7 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, l7+gs, l7+base.I32_trunc_sat_f64_u(v9), l6)
by:
	*(*int64)(unsafe.Add(a, _consts[63])) = 195
	BA = 0
	*(*float64)(unsafe.Add(a, _consts[60])) = base.F64_convert_i32_u(gs)
	*(*int32)(unsafe.Add(a, _consts[62])) = J
hS:
	ut = 0
	*(*int64)(unsafe.Add(a, uint32(lY)+8)) = ut
	*(*int64)(unsafe.Add(a, uint32(lY))) = ut
	BB = 0
	l8 = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[61])) = l8 + 2
	O4 = *(*float64)(unsafe.Add(a, _consts[60]))
	*(*uint16)(unsafe.Add(a, uint32(l8+(c+base.I32_trunc_sat_f64_u(O4))))) = uint16(dT)
	goto a
eW:
	le = -1
	goto eX
bz:
	OX = *(*float64)(unsafe.Add(a, uint32(b)+848))
	bC = OX
	goto f
aW:
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = i7
	un = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = un
	NL = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = NL
	NM = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = NM
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = un
	NN = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = NN
	Fn647(m, b+848, b+320, b+304)
	a = m.M
	Ah = m.ExcPending
	if Ah != 0 {
		goto b
	}
	goto bz
eY:
	if bz&4398046511104 != 0 {
		lf = b + 848
		*(*int64)(unsafe.Add(a, uint32(lf)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(lf))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bz)), float64(2.251799813685248e+15))
		goto bz
	}
	bC = base.F64_convert_i32_u(base.I32_wrap_i64(bz))
	goto f
b:
	return
aX:
	Al = Fn1972(m, cT)
	a = m.M
	lj = Al
	goto e2
e0:
	cT = base.F64_convert_i32_s(gb)
	goto e1
e4:
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(F+7)>>3))+uint32(_consts[67]))))
	dU = int32(*(*uint16)(unsafe.Add(a, uint32(lk<<1)+uint32(_consts[2]))))
	gc = lk * 12
	aP = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[3])))
	An = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[4])))
	if uint32(An) <= uint32(aP) {
		goto h0
	}
	*(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[3]))) = aP + dU
	Ao = 0
	Ap = *(*int32)(unsafe.Add(a, _consts[5]))
	Aq = 254
	*(*uint8)(unsafe.Add(a, uint32(Ap+int32(uint32(aP)>>4)))) = uint8(Aq)
	if dU == Ao {
		bW = aP
		goto y
	}
	Ar = 0
	As = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, As+aP, Ar, dU)
	bW = aP
	goto y
h0:
	At = Fn1985(m, dU, 0)
	a = m.M
	bW = At
	goto y
e5:
	gd = bW
	goto e6
e7:
	lo = 39
	goto e8
fa:
	lp = -2147483648
	goto fb
fc:
	lq = 0
	goto fd
aZ:
	AC = Fn1972(m, cU)
	a = m.M
	lu = AC
	goto fh
ff:
	cU = base.F64_convert_i32_s(gf)
	goto fg
fj:
	lv = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(G+7)>>3))+uint32(_consts[67]))))
	dV = int32(*(*uint16)(unsafe.Add(a, uint32(lv<<1)+uint32(_consts[2]))))
	gg = lv * 12
	aR = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[3])))
	AE = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[4])))
	if uint32(AE) <= uint32(aR) {
		goto h1
	}
	*(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[3]))) = aR + dV
	AF = 0
	AG = *(*int32)(unsafe.Add(a, _consts[5]))
	AH = 254
	*(*uint8)(unsafe.Add(a, uint32(AG+int32(uint32(aR)>>4)))) = uint8(AH)
	if dV == AF {
		bX = aR
		goto z
	}
	AI = 0
	AJ = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, AJ+aR, AI, dV)
	bX = aR
	goto z
h1:
	AK = Fn1985(m, dV, 0)
	a = m.M
	bX = AK
	goto z
fk:
	gh = bX
	goto fl
fo:
	lA = -1
	goto fp
bA:
	O1 = *(*float64)(unsafe.Add(a, uint32(b)+848))
	n = O1
	goto g
a1:
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = fm
	uq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = uq
	NO = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = NO
	NP = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = NP
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = uq
	NQ = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = NQ
	Fn647(m, b+848, b+288, b+272)
	a = m.M
	AS = m.ExcPending
	if AS != 0 {
		goto b
	}
	goto bA
fq:
	if bA&4398046511104 != 0 {
		lB = b + 848
		*(*int64)(unsafe.Add(a, uint32(lB)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(lB))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bA)), float64(2.251799813685248e+15))
		goto bA
	}
	n = base.F64_convert_i32_u(base.I32_wrap_i64(bA))
	goto g
a2:
	if base.F64_lt(n, float64(0)) != 0 {
		goto h2
	}
	lC = 2147483647
h3:
	if base.F64_ne(n, n) != 0 {
		goto h4
	}
	lD = lC
h5:
	lE = lD
	goto fr
h2:
	lC = -2147483648
	goto h3
h4:
	lD = 0
	goto h5
a3:
	AV = Fn1972(m, cV)
	a = m.M
	lH = AV
	goto fv
ft:
	cV = base.F64_convert_i32_s(gi)
	goto fu
fx:
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(H+7)>>3))+uint32(_consts[67]))))
	dW = int32(*(*uint16)(unsafe.Add(a, uint32(lI<<1)+uint32(_consts[2]))))
	gj = lI * 12
	aT = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[3])))
	AX = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[4])))
	if uint32(AX) <= uint32(aT) {
		goto h6
	}
	*(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[3]))) = aT + dW
	AY = 0
	AZ = *(*int32)(unsafe.Add(a, _consts[5]))
	A0 = 254
	*(*uint8)(unsafe.Add(a, uint32(AZ+int32(uint32(aT)>>4)))) = uint8(A0)
	if dW == AY {
		bZ = aT
		goto A
	}
	A1 = 0
	A2 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, A2+aT, A1, dW)
	bZ = aT
	goto A
h6:
	A3 = Fn1985(m, dW, 0)
	a = m.M
	bZ = A3
	goto A
fy:
	gk = bZ
	goto fz
fA:
	gl = 2147483647
	goto fB
bv:
	Bc = Fn1972(m, cW)
	a = m.M
	lR = Bc
	goto hL
hJ:
	cW = base.F64_convert_i32_s(gm)
	goto hK
hN:
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(I+7)>>3))+uint32(_consts[67]))))
	dX = int32(*(*uint16)(unsafe.Add(a, uint32(lS<<1)+uint32(_consts[2]))))
	gn = lS * 12
	aU = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[3])))
	Be = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[4])))
	if uint32(Be) <= uint32(aU) {
		goto h7
	}
	*(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[3]))) = aU + dX
	Bf = 0
	Bg = *(*int32)(unsafe.Add(a, _consts[5]))
	Bh = 254
	*(*uint8)(unsafe.Add(a, uint32(Bg+int32(uint32(aU)>>4)))) = uint8(Bh)
	if dX == Bf {
		b0 = aU
		goto O
	}
	Bi = 0
	Bj = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, Bj+aU, Bi, dX)
	b0 = aU
	goto O
h7:
	Bk = Fn1985(m, dX, 0)
	a = m.M
	b0 = Bk
	goto O
hO:
	gp = b0
	goto hP
hQ:
	lW = 38
	goto hR
bx:
	Bq = Fn1972(m, cX)
	a = m.M
	l3 = Bq
	goto hV
hT:
	cX = base.F64_convert_i32_s(gq)
	goto hU
hX:
	l4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(J+7)>>3))+uint32(_consts[67]))))
	dY = int32(*(*uint16)(unsafe.Add(a, uint32(l4<<1)+uint32(_consts[2]))))
	gr = l4 * 12
	aV = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[3])))
	Bs = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[4])))
	if uint32(Bs) <= uint32(aV) {
		goto h8
	}
	*(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[3]))) = aV + dY
	Bt = 0
	Bu = *(*int32)(unsafe.Add(a, _consts[5]))
	Bv = 254
	*(*uint8)(unsafe.Add(a, uint32(Bu+int32(uint32(aV)>>4)))) = uint8(Bv)
	if dY == Bt {
		b1 = aV
		goto P
	}
	Bw = 0
	Bx = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, Bx+aV, Bw, dY)
	b1 = aV
	goto P
h8:
	By = Fn1985(m, dY, 0)
	a = m.M
	b1 = By
	goto P
hY:
	gs = b1
	goto hZ
aK:
	BE = Fn1972(m, cY)
	a = m.M
	mc = BE
	goto ea
d8:
	cY = base.F64_convert_i32_s(gt)
	goto d9
ec:
	md = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(K+7)>>3))+uint32(_consts[67]))))
	dZ = int32(*(*uint16)(unsafe.Add(a, uint32(md<<1)+uint32(_consts[2]))))
	gu = md * 12
	aW = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[3])))
	BG = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[4])))
	if uint32(BG) <= uint32(aW) {
		goto h9
	}
	*(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[3]))) = aW + dZ
	BH = 0
	BI = *(*int32)(unsafe.Add(a, _consts[5]))
	BJ = 254
	*(*uint8)(unsafe.Add(a, uint32(BI+int32(uint32(aW)>>4)))) = uint8(BJ)
	if dZ == BH {
		b2 = aW
		goto s
	}
	BK = 0
	BL = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, BL+aW, BK, dZ)
	b2 = aW
	goto s
h9:
	BM = Fn1985(m, dZ, 0)
	a = m.M
	b2 = BM
	goto s
ed:
	gv = b2
	goto ee
aM:
	BS = Fn1972(m, cZ)
	a = m.M
	mk = BS
	goto ei
eg:
	cZ = base.F64_convert_i32_s(gw)
	goto eh
ek:
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(L+7)>>3))+uint32(_consts[67]))))
	d0 = int32(*(*uint16)(unsafe.Add(a, uint32(ml<<1)+uint32(_consts[2]))))
	gx = ml * 12
	aX = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[3])))
	BU = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[4])))
	if uint32(BU) <= uint32(aX) {
		goto ia
	}
	*(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[3]))) = aX + d0
	BV = 0
	BW = *(*int32)(unsafe.Add(a, _consts[5]))
	BX = 254
	*(*uint8)(unsafe.Add(a, uint32(BW+int32(uint32(aX)>>4)))) = uint8(BX)
	if d0 == BV {
		b3 = aX
		goto t
	}
	BY = 0
	BZ = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, BZ+aX, BY, d0)
	b3 = aX
	goto t
ia:
	B0 = Fn1985(m, d0, 0)
	a = m.M
	b3 = B0
	goto t
el:
	gy = b3
	goto em
aO:
	B5 = Fn1972(m, c0)
	a = m.M
	ms = B5
	goto eq
eo:
	c0 = base.F64_convert_i32_s(gz)
	goto ep
es:
	mt = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(N+7)>>3))+uint32(_consts[67]))))
	d1 = int32(*(*uint16)(unsafe.Add(a, uint32(mt<<1)+uint32(_consts[2]))))
	gA = mt * 12
	aY = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[3])))
	B7 = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[4])))
	if uint32(B7) <= uint32(aY) {
		goto ib
	}
	*(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[3]))) = aY + d1
	B8 = 0
	B9 = *(*int32)(unsafe.Add(a, _consts[5]))
	Ca = 254
	*(*uint8)(unsafe.Add(a, uint32(B9+int32(uint32(aY)>>4)))) = uint8(Ca)
	if d1 == B8 {
		b4 = aY
		goto u
	}
	Cb = 0
	Cc = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, Cc+aY, Cb, d1)
	b4 = aY
	goto u
ib:
	Cd = Fn1985(m, d1, 0)
	a = m.M
	b4 = Cd
	goto u
et:
	gB = b4
	goto eu
aQ:
	Cm = Fn1972(m, c1)
	a = m.M
	mA = Cm
	goto ez
ex:
	c1 = base.F64_convert_i32_s(gC)
	goto ey
eB:
	mB = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(O+7)>>3))+uint32(_consts[67]))))
	d2 = int32(*(*uint16)(unsafe.Add(a, uint32(mB<<1)+uint32(_consts[2]))))
	gD = mB * 12
	aZ = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[3])))
	Co = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[4])))
	if uint32(Co) <= uint32(aZ) {
		goto ic
	}
	*(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[3]))) = aZ + d2
	Cp = 0
	Cq = *(*int32)(unsafe.Add(a, _consts[5]))
	Cr = 254
	*(*uint8)(unsafe.Add(a, uint32(Cq+int32(uint32(aZ)>>4)))) = uint8(Cr)
	if d2 == Cp {
		b5 = aZ
		goto v
	}
	Cs = 0
	Ct = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, Ct+aZ, Cs, d2)
	b5 = aZ
	goto v
ic:
	Cu = Fn1985(m, d2, 0)
	a = m.M
	b5 = Cu
	goto v
eC:
	gE = b5
	goto eD
aS:
	CA = Fn1972(m, c2)
	a = m.M
	mI = CA
	goto eH
eF:
	c2 = base.F64_convert_i32_s(gF)
	goto eG
eJ:
	mJ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(P+7)>>3))+uint32(_consts[67]))))
	d3 = int32(*(*uint16)(unsafe.Add(a, uint32(mJ<<1)+uint32(_consts[2]))))
	gG = mJ * 12
	a0 = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[3])))
	CC = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[4])))
	if uint32(CC) <= uint32(a0) {
		goto id
	}
	*(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[3]))) = a0 + d3
	CD = 0
	CE = *(*int32)(unsafe.Add(a, _consts[5]))
	CF = 254
	*(*uint8)(unsafe.Add(a, uint32(CE+int32(uint32(a0)>>4)))) = uint8(CF)
	if d3 == CD {
		b6 = a0
		goto w
	}
	CG = 0
	CH = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, CH+a0, CG, d3)
	b6 = a0
	goto w
id:
	CI = Fn1985(m, d3, 0)
	a = m.M
	b6 = CI
	goto w
eK:
	gH = b6
	goto eL
aU:
	CN = Fn1972(m, c3)
	a = m.M
	mQ = CN
	goto eP
eN:
	c3 = base.F64_convert_i32_s(gI)
	goto eO
eR:
	mR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Q+7)>>3))+uint32(_consts[67]))))
	d4 = int32(*(*uint16)(unsafe.Add(a, uint32(mR<<1)+uint32(_consts[2]))))
	gJ = mR * 12
	a1 = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[3])))
	CP = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[4])))
	if uint32(CP) <= uint32(a1) {
		goto ie
	}
	*(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[3]))) = a1 + d4
	CQ = 0
	CR = *(*int32)(unsafe.Add(a, _consts[5]))
	CS = 254
	*(*uint8)(unsafe.Add(a, uint32(CR+int32(uint32(a1)>>4)))) = uint8(CS)
	if d4 == CQ {
		b7 = a1
		goto x
	}
	CT = 0
	CU = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, CU+a1, CT, d4)
	b7 = a1
	goto x
ie:
	CV = Fn1985(m, d4, 0)
	a = m.M
	b7 = CV
	goto x
eS:
	gK = b7
	goto eT
ay:
	if base.F64_lt(bD, float64(0)) != 0 {
		goto ig
	}
	mY = 2147483647
ih:
	if base.F64_ne(bD, bD) != 0 {
		goto ii
	}
	mZ = mY
ij:
	d5 = mZ
	goto do
ig:
	mY = -2147483648
	goto ih
ii:
	mZ = 0
	goto ij
az:
	C6 = Fn1972(m, c4)
	a = m.M
	m2 = C6
	goto ds
dq:
	c4 = base.F64_convert_i32_s(gL)
	goto dr
du:
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(R+7)>>3))+uint32(_consts[67]))))
	d6 = int32(*(*uint16)(unsafe.Add(a, uint32(m3<<1)+uint32(_consts[2]))))
	gM = m3 * 12
	a2 = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[3])))
	C8 = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[4])))
	if uint32(C8) <= uint32(a2) {
		goto ik
	}
	*(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[3]))) = a2 + d6
	C9 = 0
	Da = *(*int32)(unsafe.Add(a, _consts[5]))
	Db = 254
	*(*uint8)(unsafe.Add(a, uint32(Da+int32(uint32(a2)>>4)))) = uint8(Db)
	if d6 == C9 {
		b8 = a2
		goto n
	}
	Dc = 0
	Dd = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, Dd+a2, Dc, d6)
	b8 = a2
	goto n
ik:
	De = Fn1985(m, d6, 0)
	a = m.M
	b8 = De
	goto n
dv:
	gN = b8
	goto dw
aB:
	Dk = Fn1972(m, c5)
	a = m.M
	na = Dk
	goto dA
dy:
	c5 = base.F64_convert_i32_s(gO)
	goto dz
dC:
	nb = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(S+7)>>3))+uint32(_consts[67]))))
	d7 = int32(*(*uint16)(unsafe.Add(a, uint32(nb<<1)+uint32(_consts[2]))))
	gP = nb * 12
	a3 = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[3])))
	Dm = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[4])))
	if uint32(Dm) <= uint32(a3) {
		goto il
	}
	*(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[3]))) = a3 + d7
	Dn = 0
	Do = *(*int32)(unsafe.Add(a, _consts[5]))
	Dp = 254
	*(*uint8)(unsafe.Add(a, uint32(Do+int32(uint32(a3)>>4)))) = uint8(Dp)
	if d7 == Dn {
		b9 = a3
		goto o
	}
	Dq = 0
	Dr = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, Dr+a3, Dq, d7)
	b9 = a3
	goto o
il:
	Ds = Fn1985(m, d7, 0)
	a = m.M
	b9 = Ds
	goto o
dD:
	gQ = b9
	goto dE
aD:
	Dy = Fn1972(m, c6)
	a = m.M
	nj = Dy
	goto dI
dG:
	c6 = base.F64_convert_i32_s(gR)
	goto dH
dK:
	nk = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(T+7)>>3))+uint32(_consts[67]))))
	d8 = int32(*(*uint16)(unsafe.Add(a, uint32(nk<<1)+uint32(_consts[2]))))
	gS = nk * 12
	a4 = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[3])))
	DA = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[4])))
	if uint32(DA) <= uint32(a4) {
		goto im
	}
	*(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[3]))) = a4 + d8
	DB = 0
	DC = *(*int32)(unsafe.Add(a, _consts[5]))
	DD = 254
	*(*uint8)(unsafe.Add(a, uint32(DC+int32(uint32(a4)>>4)))) = uint8(DD)
	if d8 == DB {
		ca = a4
		goto p
	}
	DE = 0
	DF = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, DF+a4, DE, d8)
	ca = a4
	goto p
im:
	DG = Fn1985(m, d8, 0)
	a = m.M
	ca = DG
	goto p
dL:
	gT = ca
	goto dM
aF:
	DN = Fn1972(m, c7)
	a = m.M
	ns = DN
	goto dQ
dO:
	c7 = base.F64_convert_i32_s(gV)
	goto dP
dS:
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(U+7)>>3))+uint32(_consts[67]))))
	ea = int32(*(*uint16)(unsafe.Add(a, uint32(nt<<1)+uint32(_consts[2]))))
	gW = nt * 12
	a5 = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[3])))
	DP = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[4])))
	if uint32(DP) <= uint32(a5) {
		goto in
	}
	*(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[3]))) = a5 + ea
	DQ = 0
	DR = *(*int32)(unsafe.Add(a, _consts[5]))
	DS = 254
	*(*uint8)(unsafe.Add(a, uint32(DR+int32(uint32(a5)>>4)))) = uint8(DS)
	if ea == DQ {
		cb = a5
		goto q
	}
	DT = 0
	DU = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, DU+a5, DT, ea)
	cb = a5
	goto q
in:
	DV = Fn1985(m, ea, 0)
	a = m.M
	cb = DV
	goto q
dT:
	gX = cb
	goto dU
aH:
	D4 = Fn1972(m, c8)
	a = m.M
	nA = D4
	goto dZ
dX:
	c8 = base.F64_convert_i32_s(gY)
	goto dY
d1:
	nB = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(V+7)>>3))+uint32(_consts[67]))))
	eb = int32(*(*uint16)(unsafe.Add(a, uint32(nB<<1)+uint32(_consts[2]))))
	gZ = nB * 12
	a6 = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[3])))
	D6 = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[4])))
	if uint32(D6) <= uint32(a6) {
		goto io
	}
	*(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[3]))) = a6 + eb
	D7 = 0
	D8 = *(*int32)(unsafe.Add(a, _consts[5]))
	D9 = 254
	*(*uint8)(unsafe.Add(a, uint32(D8+int32(uint32(a6)>>4)))) = uint8(D9)
	if eb == D7 {
		cc = a6
		goto r
	}
	Ea = 0
	Eb = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, Eb+a6, Ea, eb)
	cc = a6
	goto r
io:
	Ec = Fn1985(m, eb, 0)
	a = m.M
	cc = Ec
	goto r
d2:
	g0 = cc
	goto d3
d5:
	nG = -1
	goto d6
aJ:
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = fn
	Ek = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_s(Ek)
	e7 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = e7
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = e7
	NU = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = NU
	NV = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = NV
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = e7
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e7
	NW = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = NW
	NX = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = NX
	Fn650(m, b+816, b+384, b+368, b+352)
	a = m.M
	El = m.ExcPending
	if El != 0 {
		goto b
	}
	goto a
aw:
	if base.F64_lt(bE, float64(0)) != 0 {
		goto ip
	}
	nI = 2147483647
iq:
	if base.F64_ne(bE, bE) != 0 {
		goto ir
	}
	nJ = nI
is:
	cd = nJ
	goto di
ip:
	nI = -2147483648
	goto iq
ir:
	nJ = 0
	goto is
dj:
	wl = base.F64_convert_i32_s(cd)
	Pn = *(*float64)(unsafe.Add(a, _consts[58]))
	nK = *(*int32)(unsafe.Add(a, uint32(c+ed*24+base.I32_trunc_sat_f64_u(Pn))+16))
	if nK != -1 {
		goto it
	}
	ou = ed
iu:
	Fn907(m, b+848, ou, j)
	a = m.M
	FJ = m.ExcPending
	if FJ != 0 {
		goto b
	}
	fp = wl
	goto dk
it:
	g1 = nK
	g2 = ed
	ee = g1
	nL = g2
iv:
	Eo = 0
	Po = *(*float64)(unsafe.Add(a, _consts[64]))
	uK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = uK
	uL = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = uL
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = uL
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = uK
	nM = base.I32_trunc_sat_f64_u(Po)
	Fn2067(m, b+848, nM, b+640)
	a = m.M
	Ep = *(*int32)(unsafe.Add(a, uint32(c+nM)))
	bF = base.F64_add(base.F64_convert_i32_u(Ep), float64(-1))
	if base.F64_gt(bF, float64(-2.147483649e+09)) == Eo {
		goto bB
	}
	if base.F64_lt(bF, float64(2.147483648e+09)) == 0 {
		goto bB
	}
	ef = base.I32_trunc_sat_f64_s(bF)
iw:
	nP = b + 848
	Eq = 0
	Er = *(*int32)(unsafe.Add(a, _consts[61]))
	nQ = Er + 1
	g3 = *(*int32)(unsafe.Add(a, _consts[62]))
	if nQ <= g3 {
		goto ix
	}
	if g3 != 0 {
		goto iy
	}
	c9 = float64(4096)
iz:
	if base.F64_gt(c9, float64(-2.147483649e+09)) == 0 {
		goto bC
	}
	if base.F64_lt(c9, float64(2.147483648e+09)) == 0 {
		goto bC
	}
	nR = base.I32_trunc_sat_f64_s(c9)
iA:
	W = nR
iB:
	if W < nQ {
		W = W << 1
		goto iB
	}
	if uint32(W) < 8193 {
		goto iC
	}
	Et = Fn1985(m, W, 0)
	a = m.M
	ce = Et
Q:
	nT = 2147483647
	if uint32(ce) < uint32(nT) {
		goto iD
	}
	g5 = nT
iE:
	wm = *(*float64)(unsafe.Add(a, _consts[60]))
	if base.F64_eq(wm, float64(0)) != 0 {
		goto bD
	}
	EB = 0
	nU = *(*int32)(unsafe.Add(a, _consts[61]))
	if nU == EB {
		goto bD
	}
	nV = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, nV+g5, nV+base.I32_trunc_sat_f64_u(wm), nU)
bD:
	*(*int64)(unsafe.Add(a, _consts[63])) = 195
	EC = 0
	*(*float64)(unsafe.Add(a, _consts[60])) = base.F64_convert_i32_u(g5)
	*(*int32)(unsafe.Add(a, _consts[62])) = W
ix:
	uM = 0
	*(*int64)(unsafe.Add(a, uint32(nP)+8)) = uM
	*(*int64)(unsafe.Add(a, uint32(nP))) = uM
	ED = 0
	Pp = *(*float64)(unsafe.Add(a, _consts[60]))
	EE = *(*int32)(unsafe.Add(a, _consts[61]))
	EF = 11
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Pp)+EE))) = uint8(EF)
	g6 = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[61])) = g6 + 1
	nW = b + 848
	nX = g6 + 5
	g7 = *(*int32)(unsafe.Add(a, _consts[62]))
	if nX <= g7 {
		goto iF
	}
	if g7 != 0 {
		goto iG
	}
	da = float64(4096)
iH:
	if base.F64_gt(da, float64(-2.147483649e+09)) == 0 {
		goto bE
	}
	if base.F64_lt(da, float64(2.147483648e+09)) == 0 {
		goto bE
	}
	nY = base.I32_trunc_sat_f64_s(da)
iI:
	X = nY
iJ:
	if X < nX {
		X = X << 1
		goto iJ
	}
	if uint32(X) < 8193 {
		goto iK
	}
	EH = Fn1985(m, X, 0)
	a = m.M
	cf = EH
R:
	n0 = 2147483647
	if uint32(cf) < uint32(n0) {
		goto iL
	}
	g9 = n0
iM:
	wn = *(*float64)(unsafe.Add(a, _consts[60]))
	if base.F64_eq(wn, float64(0)) != 0 {
		goto bF
	}
	EP = 0
	n1 = *(*int32)(unsafe.Add(a, _consts[61]))
	if n1 == EP {
		goto bF
	}
	n2 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, n2+g9, n2+base.I32_trunc_sat_f64_u(wn), n1)
bF:
	*(*int64)(unsafe.Add(a, _consts[63])) = 195
	EQ = 0
	*(*float64)(unsafe.Add(a, _consts[60])) = base.F64_convert_i32_u(g9)
	*(*int32)(unsafe.Add(a, _consts[62])) = X
iF:
	uN = 0
	*(*int64)(unsafe.Add(a, uint32(nW)+8)) = uN
	*(*int64)(unsafe.Add(a, uint32(nW))) = uN
	ER = 0
	Pq = *(*float64)(unsafe.Add(a, _consts[60]))
	ES = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Pq)+ES))) = g6 + 9
	ET = *(*int32)(unsafe.Add(a, _consts[61]))
	n3 = 4
	n4 = ET + n3
	*(*int32)(unsafe.Add(a, _consts[61])) = n4
	Pr = *(*float64)(unsafe.Add(a, _consts[65]))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(n4)
	e8 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = e8
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = e8
	NY = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = NY
	ei = b + 848
	n5 = base.I32_trunc_sat_f64_u(Pr)
	Fn2067(m, ei, n5, b+624)
	a = m.M
	fo = base.F64_convert_i32_s(ef)
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = fo
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = e8
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = e8
	NZ = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = NZ
	Fn2067(m, ei, n5, b+608)
	a = m.M
	EU = *(*int32)(unsafe.Add(a, _consts[61]))
	n6 = EU + n3
	ha = *(*int32)(unsafe.Add(a, _consts[62]))
	if n6 <= ha {
		goto iN
	}
	if ha != 0 {
		goto iO
	}
	db = float64(4096)
iP:
	if base.F64_gt(db, float64(-2.147483649e+09)) == 0 {
		goto bG
	}
	if base.F64_lt(db, float64(2.147483648e+09)) == 0 {
		goto bG
	}
	n7 = base.I32_trunc_sat_f64_s(db)
iQ:
	Y = n7
iR:
	if Y < n6 {
		Y = Y << 1
		goto iR
	}
	if uint32(Y) < 8193 {
		goto iS
	}
	EW = Fn1985(m, Y, 0)
	a = m.M
	cg = EW
S:
	n9 = 2147483647
	if uint32(cg) < uint32(n9) {
		goto iT
	}
	hc = n9
iU:
	wo = *(*float64)(unsafe.Add(a, _consts[60]))
	if base.F64_eq(wo, float64(0)) != 0 {
		goto bH
	}
	E4 = 0
	oa = *(*int32)(unsafe.Add(a, _consts[61]))
	if oa == E4 {
		goto bH
	}
	ob = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, ob+hc, ob+base.I32_trunc_sat_f64_u(wo), oa)
bH:
	*(*int64)(unsafe.Add(a, _consts[63])) = 195
	E5 = 0
	*(*float64)(unsafe.Add(a, _consts[60])) = base.F64_convert_i32_u(hc)
	*(*int32)(unsafe.Add(a, _consts[62])) = Y
iN:
	uO = 0
	*(*int64)(unsafe.Add(a, uint32(ei)+8)) = uO
	*(*int64)(unsafe.Add(a, uint32(ei))) = uO
	E6 = 0
	Ps = *(*float64)(unsafe.Add(a, _consts[60]))
	E7 = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Ps)+E7))) = E6
	E8 = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[61])) = E8 + 4
	Fn907(m, b+848, nL, j)
	a = m.M
	E9 = m.ExcPending
	if E9 != 0 {
		goto b
	}
	oc = b + 848
	Fa = 0
	Fb = *(*int32)(unsafe.Add(a, _consts[61]))
	od = Fb + 1
	hd = *(*int32)(unsafe.Add(a, _consts[62]))
	if od <= hd {
		goto iV
	}
	if hd != 0 {
		goto iW
	}
	dc = float64(4096)
iX:
	if base.F64_gt(dc, float64(-2.147483649e+09)) == 0 {
		goto bI
	}
	if base.F64_lt(dc, float64(2.147483648e+09)) == 0 {
		goto bI
	}
	oe = base.I32_trunc_sat_f64_s(dc)
iY:
	Z = oe
iZ:
	if Z < od {
		Z = Z << 1
		goto iZ
	}
	if uint32(Z) < 8193 {
		goto i0
	}
	Fd = Fn1985(m, Z, 0)
	a = m.M
	ch = Fd
T:
	og = 2147483647
	if uint32(ch) < uint32(og) {
		goto i1
	}
	hf = og
i2:
	wp = *(*float64)(unsafe.Add(a, _consts[60]))
	if base.F64_eq(wp, float64(0)) != 0 {
		goto bJ
	}
	Fl = 0
	oh = *(*int32)(unsafe.Add(a, _consts[61]))
	if oh == Fl {
		goto bJ
	}
	oi = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, oi+hf, oi+base.I32_trunc_sat_f64_u(wp), oh)
bJ:
	*(*int64)(unsafe.Add(a, _consts[63])) = 195
	Fm = 0
	*(*float64)(unsafe.Add(a, _consts[60])) = base.F64_convert_i32_u(hf)
	*(*int32)(unsafe.Add(a, _consts[62])) = Z
iV:
	uP = 0
	*(*int64)(unsafe.Add(a, uint32(oc)+8)) = uP
	*(*int64)(unsafe.Add(a, uint32(oc))) = uP
	Fn = 0
	Pt = *(*float64)(unsafe.Add(a, _consts[60]))
	Fo = *(*int32)(unsafe.Add(a, _consts[61]))
	Fp = 12
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Pt)+Fo))) = uint8(Fp)
	Fq = *(*int32)(unsafe.Add(a, _consts[61]))
	oj = Fq + 1
	*(*int32)(unsafe.Add(a, _consts[61])) = oj
	Pu = *(*float64)(unsafe.Add(a, _consts[65]))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(oj)
	e9 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = e9
	N0 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = N0
	el = b + 848
	ok = base.I32_trunc_sat_f64_u(Pu)
	Fn2067(m, el, ok, b+592)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = wl
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = e9
	N1 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = N1
	Fn2067(m, el, ok, b+576)
	a = m.M
	Fr = *(*int32)(unsafe.Add(a, _consts[61]))
	ol = Fr + 4
	hg = *(*int32)(unsafe.Add(a, _consts[62]))
	if ol <= hg {
		goto i3
	}
	if hg != 0 {
		goto i4
	}
	dd = float64(4096)
i5:
	if base.F64_gt(dd, float64(-2.147483649e+09)) == 0 {
		goto bK
	}
	if base.F64_lt(dd, float64(2.147483648e+09)) == 0 {
		goto bK
	}
	om = base.I32_trunc_sat_f64_s(dd)
i6:
	aa = om
i7:
	if aa < ol {
		aa = aa << 1
		goto i7
	}
	if uint32(aa) < 8193 {
		goto i8
	}
	Ft = Fn1985(m, aa, 0)
	a = m.M
	ci = Ft
U:
	oo = 2147483647
	if uint32(ci) < uint32(oo) {
		goto i9
	}
	hi = oo
ja:
	wq = *(*float64)(unsafe.Add(a, _consts[60]))
	if base.F64_eq(wq, float64(0)) != 0 {
		goto bL
	}
	FB = 0
	op = *(*int32)(unsafe.Add(a, _consts[61]))
	if op == FB {
		goto bL
	}
	oq = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, oq+hi, oq+base.I32_trunc_sat_f64_u(wq), op)
bL:
	*(*int64)(unsafe.Add(a, _consts[63])) = 195
	FC = 0
	*(*float64)(unsafe.Add(a, _consts[60])) = base.F64_convert_i32_u(hi)
	*(*int32)(unsafe.Add(a, _consts[62])) = aa
i3:
	uQ = 0
	*(*int64)(unsafe.Add(a, uint32(el)+8)) = uQ
	*(*int64)(unsafe.Add(a, uint32(el))) = uQ
	FD = 0
	Pv = *(*float64)(unsafe.Add(a, _consts[60]))
	FE = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Pv)+FE))) = FD
	FF = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[61])) = FF + 4
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 72
	Pw = *(*float64)(unsafe.Add(a, _consts[64]))
	or = base.I32_trunc_sat_f64_u(Pw)
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(or)
	if -1 < ef {
		en = ef
		goto jb
	}
	if base.F64_gt(fo, float64(0)) != 0 {
		goto jc
	}
	os = 0
jd:
	en = os
jb:
	if 2147483646 < uint32(en) {
		goto bM
	}
	if base.F64_ne(fo, base.F64_convert_i32_u(en)) != 0 {
		goto bM
	}
	FG = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(FG)
	uR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = uR
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = uR
	N2 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = N2
	Fn2059(m, or, en, b+512)
	a = m.M
je:
	Px = *(*float64)(unsafe.Add(a, _consts[58]))
	ot = *(*int32)(unsafe.Add(a, uint32(c+ee*24+base.I32_trunc_sat_f64_u(Px))+16))
	if ot != -1 {
		g1 = ot
		g2 = ee
		ee = g1
		nL = g2
		goto iv
	}
	ou = ee
	goto iu
bB:
	if base.F64_lt(bF, float64(0)) != 0 {
		goto jf
	}
	nN = 2147483647
jg:
	if base.F64_ne(bF, bF) != 0 {
		goto jh
	}
	nO = nN
ji:
	ef = nO
	goto iw
jf:
	nN = -2147483648
	goto jg
jh:
	nO = 0
	goto ji
bC:
	Es = Fn1972(m, c9)
	a = m.M
	nR = Es
	goto iA
iy:
	c9 = base.F64_convert_i32_s(g3)
	goto iz
iC:
	nS = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(W+7)>>3))+uint32(_consts[67]))))
	eg = int32(*(*uint16)(unsafe.Add(a, uint32(nS<<1)+uint32(_consts[2]))))
	g4 = nS * 12
	a7 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[3])))
	Eu = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[4])))
	if uint32(Eu) <= uint32(a7) {
		goto jj
	}
	*(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[3]))) = a7 + eg
	Ev = 0
	Ew = *(*int32)(unsafe.Add(a, _consts[5]))
	Ex = 254
	*(*uint8)(unsafe.Add(a, uint32(Ew+int32(uint32(a7)>>4)))) = uint8(Ex)
	if eg == Ev {
		ce = a7
		goto Q
	}
	Ey = 0
	Ez = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, Ez+a7, Ey, eg)
	ce = a7
	goto Q
jj:
	EA = Fn1985(m, eg, 0)
	a = m.M
	ce = EA
	goto Q
iD:
	g5 = ce
	goto iE
bE:
	EG = Fn1972(m, da)
	a = m.M
	nY = EG
	goto iI
iG:
	da = base.F64_convert_i32_s(g7)
	goto iH
iK:
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(X+7)>>3))+uint32(_consts[67]))))
	eh = int32(*(*uint16)(unsafe.Add(a, uint32(nZ<<1)+uint32(_consts[2]))))
	g8 = nZ * 12
	a8 = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[3])))
	EI = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[4])))
	if uint32(EI) <= uint32(a8) {
		goto jk
	}
	*(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[3]))) = a8 + eh
	EJ = 0
	EK = *(*int32)(unsafe.Add(a, _consts[5]))
	EL = 254
	*(*uint8)(unsafe.Add(a, uint32(EK+int32(uint32(a8)>>4)))) = uint8(EL)
	if eh == EJ {
		cf = a8
		goto R
	}
	EM = 0
	EN = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, EN+a8, EM, eh)
	cf = a8
	goto R
jk:
	EO = Fn1985(m, eh, 0)
	a = m.M
	cf = EO
	goto R
iL:
	g9 = cf
	goto iM
bG:
	EV = Fn1972(m, db)
	a = m.M
	n7 = EV
	goto iQ
iO:
	db = base.F64_convert_i32_s(ha)
	goto iP
iS:
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Y+7)>>3))+uint32(_consts[67]))))
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(n8<<1)+uint32(_consts[2]))))
	hb = n8 * 12
	a9 = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[3])))
	EX = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[4])))
	if uint32(EX) <= uint32(a9) {
		goto jl
	}
	*(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[3]))) = a9 + ej
	EY = 0
	EZ = *(*int32)(unsafe.Add(a, _consts[5]))
	E0 = 254
	*(*uint8)(unsafe.Add(a, uint32(EZ+int32(uint32(a9)>>4)))) = uint8(E0)
	if ej == EY {
		cg = a9
		goto S
	}
	E1 = 0
	E2 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, E2+a9, E1, ej)
	cg = a9
	goto S
jl:
	E3 = Fn1985(m, ej, 0)
	a = m.M
	cg = E3
	goto S
iT:
	hc = cg
	goto iU
bI:
	Fc = Fn1972(m, dc)
	a = m.M
	oe = Fc
	goto iY
iW:
	dc = base.F64_convert_i32_s(hd)
	goto iX
i0:
	of = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Z+7)>>3))+uint32(_consts[67]))))
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(of<<1)+uint32(_consts[2]))))
	he = of * 12
	ba = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[3])))
	Fe = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[4])))
	if uint32(Fe) <= uint32(ba) {
		goto jm
	}
	*(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[3]))) = ba + ek
	Ff = 0
	Fg = *(*int32)(unsafe.Add(a, _consts[5]))
	Fh = 254
	*(*uint8)(unsafe.Add(a, uint32(Fg+int32(uint32(ba)>>4)))) = uint8(Fh)
	if ek == Ff {
		ch = ba
		goto T
	}
	Fi = 0
	Fj = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, Fj+ba, Fi, ek)
	ch = ba
	goto T
jm:
	Fk = Fn1985(m, ek, 0)
	a = m.M
	ch = Fk
	goto T
i1:
	hf = ch
	goto i2
bK:
	Fs = Fn1972(m, dd)
	a = m.M
	om = Fs
	goto i6
i4:
	dd = base.F64_convert_i32_s(hg)
	goto i5
i8:
	on = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aa+7)>>3))+uint32(_consts[67]))))
	em = int32(*(*uint16)(unsafe.Add(a, uint32(on<<1)+uint32(_consts[2]))))
	hh = on * 12
	bb = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[3])))
	Fu = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[4])))
	if uint32(Fu) <= uint32(bb) {
		goto jn
	}
	*(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[3]))) = bb + em
	Fv = 0
	Fw = *(*int32)(unsafe.Add(a, _consts[5]))
	Fx = 254
	*(*uint8)(unsafe.Add(a, uint32(Fw+int32(uint32(bb)>>4)))) = uint8(Fx)
	if em == Fv {
		ci = bb
		goto U
	}
	Fy = 0
	Fz = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, Fz+bb, Fy, em)
	ci = bb
	goto U
jn:
	FA = Fn1985(m, em, 0)
	a = m.M
	ci = FA
	goto U
i9:
	hi = ci
	goto ja
jc:
	os = -1
	goto jd
bM:
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = fo
	FH = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_s(FH)
	fa = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fa
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = fa
	N3 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = N3
	N4 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = N4
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fa
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fa
	N5 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = N5
	N6 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = N6
	Fn650(m, b+832, b+560, b+544, b+528)
	a = m.M
	FI = m.ExcPending
	if FI != 0 {
		goto b
	}
	goto je
dm:
	ow = -1
	goto dn
ax:
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = fp
	FL = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_s(FL)
	fb = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = fb
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = fb
	N8 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = N8
	N9 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = N9
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fb
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = fb
	Oa = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = Oa
	Ob = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = Ob
	Fn650(m, b+816, b+496, b+480, b+464)
	a = m.M
	FM = m.ExcPending
	if FM != 0 {
		goto b
	}
	goto a
dg:
	oz = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if oz == -1 {
		goto a
	}
	oA = oz
	hk = -1
jo:
	cj = hk + 1
	oB = *(*int32)(unsafe.Add(a, uint32(c+fr+oA*24)+16))
	if oB != -1 {
		oA = oB
		hk = cj
		goto jo
	}
	oC = 0
	ep = hk + 2
	eq = oC
	hl = cj
	hm = cj
jp:
	PA = *(*float64)(unsafe.Add(a, _consts[58]))
	oD = base.I32_trunc_sat_f64_u(PA)
	hn = *(*int32)(unsafe.Add(a, uint32(aB+oD)+12))
	if uint32(ep) < 2 {
		goto df
	}
	ck = c + oD
	if 4294967292 < uint32(oC-cj+eq) {
		oH = hn
		goto jq
	}
	oE = hn
	oF = hm & -4
jr:
	er = 24
	FO = *(*int32)(unsafe.Add(a, uint32(ck+oE*er)+16))
	FP = *(*int32)(unsafe.Add(a, uint32(ck+FO*er)+16))
	FQ = *(*int32)(unsafe.Add(a, uint32(ck+FP*er)+16))
	ho = *(*int32)(unsafe.Add(a, uint32(ck+FQ*er)+16))
	oG = oF + -4
	if oG != 0 {
		oE = ho
		oF = oG
		goto jr
	}
	if (cj-eq)&3 == 0 {
		oM = ho
		goto js
	}
	oH = ho
jq:
	oI = oH
	oJ = hl & 3
jt:
	oK = *(*int32)(unsafe.Add(a, uint32(ck+oI*24)+16))
	oL = oJ + -1
	if oL != 0 {
		oI = oK
		oJ = oL
		goto jt
	}
	oM = oK
js:
	Fn907(m, b+848, oM, j)
	a = m.M
	FR = m.ExcPending
	if FR != 0 {
		goto b
	}
	oN = -1
	oO = 1
	if oO < ep {
		ep = ep + oN
		eq = eq + oO
		hl = hl + 3
		hm = hm + oN
		goto jp
	}
	goto a
cI:
	FU = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	if FU != 0 {
		goto ju
	}
	oQ = 0
jv:
	ab = oQ
	goto i
cH:
	FT = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	ab = base.B2i32(FT < 65536)
	goto i
ju:
	oQ = 2
	goto jv
h:
	HO = 0
	PX = *(*float64)(unsafe.Add(a, _consts[64]))
	eD = *(*int32)(unsafe.Add(a, uint32(bc)+20))
	u7 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = u7
	u8 = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = u8
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = u8
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = u7
	qk = base.I32_trunc_sat_f64_u(PX)
	Fn2067(m, b+848, qk, b+224)
	a = m.M
	HP = *(*int32)(unsafe.Add(a, uint32(c+qk)))
	bG = base.F64_add(base.F64_convert_i32_u(HP), float64(-1))
	if base.F64_gt(bG, float64(-2.147483649e+09)) == HO {
		goto bN
	}
	if base.F64_lt(bG, float64(2.147483648e+09)) == 0 {
		goto bN
	}
	l = base.I32_trunc_sat_f64_s(bG)
jw:
	eE = int32(uint32(eD) >> 16)
	if k != 1 {
		goto jx
	}
	if o != 0 {
		goto bO
	}
	HQ = 0
	eF = *(*int32)(unsafe.Add(a, _consts[0]))
	PY = *(*float64)(unsafe.Add(a, _consts[58]))
	q = eF + es*24 + base.I32_trunc_sat_f64_u(PY)
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	switch eG + -1 {
	case 0:
		goto jy
	case 1:
		goto jz
	case 2:
		bh = 1
		goto d
	default:
	}
	if eG&251 != 0 {
		goto jA
	}
	r = 0
c:
	if r == 0 {
		goto jB
	}
	qC = b + 848
	HZ = 11
	H0 = 0
	H1 = m.G0
	qD = 16
	hW = H1 - qD
	m.G0 = hW
	qE = 1
	Fn852(m, hW, qE)
	a = m.M
	H2 = *(*int32)(unsafe.Add(a, _consts[0]))
	P2 = *(*float64)(unsafe.Add(a, _consts[60]))
	H3 = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*uint8)(unsafe.Add(a, uint32(H2+base.I32_trunc_sat_f64_u(P2)+H3))) = uint8(HZ)
	u9 = 0
	*(*int64)(unsafe.Add(a, uint32(qC))) = u9
	*(*int64)(unsafe.Add(a, uint32(qC)+8)) = u9
	H4 = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[61])) = H4 + qE
	m.G0 = hW + qD
	if et == 0 {
		goto jC
	}
	qF = b + 848
	H5 = 0
	H6 = *(*int32)(unsafe.Add(a, _consts[61]))
	H7 = m.G0
	qG = 16
	hX = H7 - qG
	m.G0 = hX
	qH = 4
	Fn852(m, hX, qH)
	a = m.M
	H8 = *(*int32)(unsafe.Add(a, _consts[0]))
	P3 = *(*float64)(unsafe.Add(a, _consts[60]))
	H9 = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(H8+base.I32_trunc_sat_f64_u(P3)+H9))) = H6 + 8
	va = 0
	*(*int64)(unsafe.Add(a, uint32(qF))) = va
	*(*int64)(unsafe.Add(a, uint32(qF)+8)) = va
	Ia = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[61])) = Ia + qH
	m.G0 = hX + qG
	qI = b + 848
	Ib = 0
	Ic = m.G0
	qJ = 64
	e = Ic - qJ
	m.G0 = e
	P4 = *(*float64)(unsafe.Add(a, _consts[65]))
	Id = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_s(Id)
	fd = 1
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = fd
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = fd
	Oc = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = Oc
	hY = e + 48
	qK = base.I32_trunc_sat_f64_u(P4)
	Fn2067(m, hY, qK, e+16)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_s(l)
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = fd
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = fd
	Od = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e))) = Od
	Fn2067(m, hY, qK, e)
	a = m.M
	qL = 4
	Fn852(m, hY, qL)
	a = m.M
	Ie = *(*int32)(unsafe.Add(a, _consts[0]))
	P5 = *(*float64)(unsafe.Add(a, _consts[60]))
	If = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(Ie+base.I32_trunc_sat_f64_u(P5)+If))) = Ib
	vb = 0
	*(*int64)(unsafe.Add(a, uint32(qI))) = vb
	*(*int64)(unsafe.Add(a, uint32(qI)+8)) = vb
	Ig = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[61])) = Ig + qL
	m.G0 = e + qJ
bO:
	if eE != 0 {
		qS = b + 848
		It = 19
		Iu = 0
		Iv = m.G0
		qT = 16
		h2 = Iv - qT
		m.G0 = h2
		qU = 1
		Fn852(m, h2, qU)
		a = m.M
		Iw = *(*int32)(unsafe.Add(a, _consts[0]))
		P9 = *(*float64)(unsafe.Add(a, _consts[60]))
		Ix = *(*int32)(unsafe.Add(a, _consts[61]))
		*(*uint8)(unsafe.Add(a, uint32(Iw+base.I32_trunc_sat_f64_u(P9)+Ix))) = uint8(It)
		ve = 0
		*(*int64)(unsafe.Add(a, uint32(qS))) = ve
		*(*int64)(unsafe.Add(a, uint32(qS)+8)) = ve
		Iy = *(*int32)(unsafe.Add(a, _consts[61]))
		*(*int32)(unsafe.Add(a, _consts[61])) = Iy + qU
		m.G0 = h2 + qT
		qV = b + 848
		qW = eD & 65535
		Iz = 0
		IA = m.G0
		qX = 16
		h3 = IA - qX
		m.G0 = h3
		qY = 2
		Fn852(m, h3, qY)
		a = m.M
		vf = 0
		*(*int64)(unsafe.Add(a, uint32(qV))) = vf
		*(*int64)(unsafe.Add(a, uint32(qV)+8)) = vf
		qZ = *(*int32)(unsafe.Add(a, _consts[61]))
		*(*int32)(unsafe.Add(a, _consts[61])) = qZ + qY
		IB = *(*int32)(unsafe.Add(a, _consts[0]))
		Qa = *(*float64)(unsafe.Add(a, _consts[60]))
		*(*uint16)(unsafe.Add(a, uint32(qZ+(IB+base.I32_trunc_sat_f64_u(Qa))))) = uint16(qW)
		m.G0 = h3 + qX
		q0 = b + 848
		IC = qW + eE
		ID = 0
		IE = m.G0
		q1 = 16
		h4 = IE - q1
		m.G0 = h4
		q2 = 2
		Fn852(m, h4, q2)
		a = m.M
		vg = 0
		*(*int64)(unsafe.Add(a, uint32(q0))) = vg
		*(*int64)(unsafe.Add(a, uint32(q0)+8)) = vg
		q3 = *(*int32)(unsafe.Add(a, _consts[61]))
		*(*int32)(unsafe.Add(a, _consts[61])) = q3 + q2
		IF = *(*int32)(unsafe.Add(a, _consts[0]))
		Qb = *(*float64)(unsafe.Add(a, _consts[60]))
		*(*uint16)(unsafe.Add(a, uint32(q3+(IF+base.I32_trunc_sat_f64_u(Qb))))) = uint16(IC)
		m.G0 = h4 + q1
	}
	Fn907(m, b+848, es, j)
	a = m.M
	IG = m.ExcPending
	if IG != 0 {
		goto b
	}
	Fn1184(m, b+848, l)
	a = m.M
	IH = m.ExcPending
	if IH != 0 {
		goto b
	}
	goto a
jD:
	ps = b + 848
	GD = 10
	GE = 0
	GF = m.G0
	pt = 16
	hz = GF - pt
	m.G0 = hz
	pu = 1
	Fn852(m, hz, pu)
	a = m.M
	GG = *(*int32)(unsafe.Add(a, _consts[0]))
	PM = *(*float64)(unsafe.Add(a, _consts[60]))
	GH = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*uint8)(unsafe.Add(a, uint32(GG+base.I32_trunc_sat_f64_u(PM)+GH))) = uint8(GD)
	u1 = 0
	*(*int64)(unsafe.Add(a, uint32(ps))) = u1
	*(*int64)(unsafe.Add(a, uint32(ps)+8)) = u1
	GI = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[61])) = GI + pu
	m.G0 = hz + pt
	ew = 0
	goto j
cJ:
	ph = 1
	if ab != ph {
		goto jD
	}
	pi = b + 848
	Gk = 7
	Gl = 0
	Gm = m.G0
	pj = 16
	hw = Gm - pj
	m.G0 = hw
	pk = 1
	Fn852(m, hw, pk)
	a = m.M
	Gn = *(*int32)(unsafe.Add(a, _consts[0]))
	PI = *(*float64)(unsafe.Add(a, _consts[60]))
	Go = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*uint8)(unsafe.Add(a, uint32(Gn+base.I32_trunc_sat_f64_u(PI)+Go))) = uint8(Gk)
	uY = 0
	*(*int64)(unsafe.Add(a, uint32(pi))) = uY
	*(*int64)(unsafe.Add(a, uint32(pi)+8)) = uY
	Gp = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[61])) = Gp + pk
	m.G0 = hw + pj
	ew = ph
	goto j
bP:
	if ev == -1 {
		goto e
	}
	if 65535 < ev {
		goto e
	}
	oW = b + 848
	F0 = 32
	F1 = 0
	F2 = m.G0
	oX = 16
	hr = F2 - oX
	m.G0 = hr
	oY = 1
	Fn852(m, hr, oY)
	a = m.M
	F3 = *(*int32)(unsafe.Add(a, _consts[0]))
	PD = *(*float64)(unsafe.Add(a, _consts[60]))
	F4 = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*uint8)(unsafe.Add(a, uint32(F3+base.I32_trunc_sat_f64_u(PD)+F4))) = uint8(F0)
	uT = 0
	*(*int64)(unsafe.Add(a, uint32(oW))) = uT
	*(*int64)(unsafe.Add(a, uint32(oW)+8)) = uT
	F5 = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[61])) = F5 + oY
	m.G0 = hr + oX
	oZ = b + 848
	F6 = 0
	F7 = m.G0
	o0 = 16
	hs = F7 - o0
	m.G0 = hs
	o1 = 1
	Fn852(m, hs, o1)
	a = m.M
	F8 = *(*int32)(unsafe.Add(a, _consts[0]))
	PE = *(*float64)(unsafe.Add(a, _consts[60]))
	F9 = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*uint8)(unsafe.Add(a, uint32(F8+base.I32_trunc_sat_f64_u(PE)+F9))) = uint8(j)
	uU = 0
	*(*int64)(unsafe.Add(a, uint32(oZ))) = uU
	*(*int64)(unsafe.Add(a, uint32(oZ)+8)) = uU
	Ga = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[61])) = Ga + o1
	m.G0 = hs + o0
	o2 = b + 848
	Gb = 0
	Gc = m.G0
	o3 = 16
	ht = Gc - o3
	m.G0 = ht
	o4 = 2
	Fn852(m, ht, o4)
	a = m.M
	uV = 0
	*(*int64)(unsafe.Add(a, uint32(o2))) = uV
	*(*int64)(unsafe.Add(a, uint32(o2)+8)) = uV
	o5 = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[61])) = o5 + o4
	Gd = *(*int32)(unsafe.Add(a, _consts[0]))
	PF = *(*float64)(unsafe.Add(a, _consts[60]))
	*(*uint16)(unsafe.Add(a, uint32(o5+(Gd+base.I32_trunc_sat_f64_u(PF))))) = uint16(o)
	m.G0 = ht + o3
	if k == -1 {
		goto jE
	}
	ay = base.F64_convert_i32_s(k)
jF:
	if base.F64_gt(ay, float64(-2.147483649e+09)) == 0 {
		goto bQ
	}
	if base.F64_lt(ay, float64(2.147483648e+09)) == 0 {
		goto bQ
	}
	o8 = base.I32_trunc_sat_f64_s(ay)
jG:
	o9 = b + 848
	Ge = 0
	Gf = m.G0
	pa = 16
	hu = Gf - pa
	m.G0 = hu
	pb = 2
	Fn852(m, hu, pb)
	a = m.M
	uW = 0
	*(*int64)(unsafe.Add(a, uint32(o9))) = uW
	*(*int64)(unsafe.Add(a, uint32(o9)+8)) = uW
	pc = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[61])) = pc + pb
	Gg = *(*int32)(unsafe.Add(a, _consts[0]))
	PG = *(*float64)(unsafe.Add(a, _consts[60]))
	*(*uint16)(unsafe.Add(a, uint32(pc+(Gg+base.I32_trunc_sat_f64_u(PG))))) = uint16(o8)
	m.G0 = hu + pa
	pd = b + 848
	Gh = 0
	Gi = m.G0
	pe = 16
	hv = Gi - pe
	m.G0 = hv
	pf = 2
	Fn852(m, hv, pf)
	a = m.M
	uX = 0
	*(*int64)(unsafe.Add(a, uint32(pd))) = uX
	*(*int64)(unsafe.Add(a, uint32(pd)+8)) = uX
	pg = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[61])) = pg + pf
	Gj = *(*int32)(unsafe.Add(a, _consts[0]))
	PH = *(*float64)(unsafe.Add(a, _consts[60]))
	*(*uint16)(unsafe.Add(a, uint32(pg+(Gj+base.I32_trunc_sat_f64_u(PH))))) = uint16(ev)
	m.G0 = hv + pe
	goto a
cK:
	PC = *(*float64)(unsafe.Add(a, _consts[59]))
	oU = c + base.I32_trunc_sat_f64_u(PC) + hq<<3
	FY = *(*int32)(unsafe.Add(a, uint32(oU)))
	if FY != 1 {
		goto e
	}
	FZ = *(*int32)(unsafe.Add(a, uint32(oU)+4))
	if FZ < 1114111 {
		goto jH
	}
	oV = 0
jI:
	ev = oV
	goto bP
cL:
	PB = *(*float64)(unsafe.Add(a, _consts[59]))
	eu = c + base.I32_trunc_sat_f64_u(PB) + hq<<3
	FV = *(*int32)(unsafe.Add(a, uint32(eu)))
	if FV != 0 {
		goto e
	}
	FW = *(*int32)(unsafe.Add(a, uint32(eu+12)))
	if FW < 1114111 {
		goto e
	}
	oS = *(*int32)(unsafe.Add(a, uint32(eu)+4))
	FX = *(*int32)(unsafe.Add(a, uint32(eu+8)))
	if FX-oS == 2 {
		goto jJ
	}
	oT = -1
jK:
	ev = oT
	goto bP
jJ:
	oT = oS + 1
	goto jK
jH:
	oV = -1
	goto jI
bQ:
	if base.F64_lt(ay, float64(0)) != 0 {
		goto jL
	}
	o6 = 2147483647
jM:
	if base.F64_ne(ay, ay) != 0 {
		goto jN
	}
	o7 = o6
jO:
	o8 = o7
	goto jG
jE:
	ay = float64(65535)
	goto jF
jL:
	o6 = -2147483648
	goto jM
jN:
	o7 = 0
	goto jO
cM:
	pp = b + 848
	Gx = 9
	Gy = 0
	Gz = m.G0
	pq = 16
	hy = Gz - pq
	m.G0 = hy
	pr = 1
	Fn852(m, hy, pr)
	a = m.M
	GA = *(*int32)(unsafe.Add(a, _consts[0]))
	PL = *(*float64)(unsafe.Add(a, _consts[60]))
	GB = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*uint8)(unsafe.Add(a, uint32(GA+base.I32_trunc_sat_f64_u(PL)+GB))) = uint8(Gx)
	u0 = 0
	*(*int64)(unsafe.Add(a, uint32(pp))) = u0
	*(*int64)(unsafe.Add(a, uint32(pp)+8)) = u0
	GC = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[61])) = GC + pr
	m.G0 = hy + pq
	ew = pl
	goto j
ao:
	GL = Fn1972(m, de)
	a = m.M
	px = GL
	goto cQ
cO:
	de = base.F64_convert_i32_s(hA)
	goto cP
cS:
	py = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ac+7)>>3))+uint32(_consts[67]))))
	ex = int32(*(*uint16)(unsafe.Add(a, uint32(py<<1)+uint32(_consts[2]))))
	hB = py * 12
	bd = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[3])))
	GN = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[4])))
	if uint32(GN) <= uint32(bd) {
		goto jP
	}
	*(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[3]))) = bd + ex
	GO = 0
	GP = *(*int32)(unsafe.Add(a, _consts[5]))
	GQ = 254
	*(*uint8)(unsafe.Add(a, uint32(GP+int32(uint32(bd)>>4)))) = uint8(GQ)
	if ex == GO {
		cl = bd
		goto k
	}
	GR = 0
	GS = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, GS+bd, GR, ex)
	cl = bd
	goto k
jP:
	GT = Fn1985(m, ex, 0)
	a = m.M
	cl = GT
	goto k
cT:
	hC = cl
	goto cU
aq:
	GY = Fn1972(m, df)
	a = m.M
	pF = GY
	goto cY
cW:
	df = base.F64_convert_i32_s(hD)
	goto cX
c0:
	pG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ad+7)>>3))+uint32(_consts[67]))))
	ey = int32(*(*uint16)(unsafe.Add(a, uint32(pG<<1)+uint32(_consts[2]))))
	hE = pG * 12
	be = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[3])))
	G1 = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[4])))
	if uint32(G1) <= uint32(be) {
		goto jQ
	}
	*(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[3]))) = be + ey
	G2 = 0
	G3 = *(*int32)(unsafe.Add(a, _consts[5]))
	G4 = 254
	*(*uint8)(unsafe.Add(a, uint32(G3+int32(uint32(be)>>4)))) = uint8(G4)
	if ey == G2 {
		cm = be
		goto l
	}
	G5 = 0
	G6 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, G6+be, G5, ey)
	cm = be
	goto l
jQ:
	G7 = Fn1985(m, ey, 0)
	a = m.M
	cm = G7
	goto l
c1:
	hF = cm
	goto c2
as:
	if base.F64_lt(az, float64(0)) != 0 {
		goto jR
	}
	pL = 2147483647
jS:
	if base.F64_ne(az, az) != 0 {
		goto jT
	}
	pM = pL
jU:
	pN = pM
	goto c5
c3:
	az = float64(65535)
	goto c4
jR:
	pL = -2147483648
	goto jS
jT:
	pM = 0
	goto jU
at:
	Hd = Fn1972(m, dg)
	a = m.M
	pQ = Hd
	goto c9
c7:
	dg = base.F64_convert_i32_s(hG)
	goto c8
db:
	pR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ae+7)>>3))+uint32(_consts[67]))))
	ez = int32(*(*uint16)(unsafe.Add(a, uint32(pR<<1)+uint32(_consts[2]))))
	hH = pR * 12
	bf = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[3])))
	Hf = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[4])))
	if uint32(Hf) <= uint32(bf) {
		goto jV
	}
	*(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[3]))) = bf + ez
	Hg = 0
	Hh = *(*int32)(unsafe.Add(a, _consts[5]))
	Hi = 254
	*(*uint8)(unsafe.Add(a, uint32(Hh+int32(uint32(bf)>>4)))) = uint8(Hi)
	if ez == Hg {
		cn = bf
		goto m
	}
	Hj = 0
	Hk = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, Hk+bf, Hj, ez)
	cn = bf
	goto m
jV:
	Hl = Fn1985(m, ez, 0)
	a = m.M
	cn = Hl
	goto m
dc:
	hI = cn
	goto dd
de:
	if ab != 2 {
		goto a
	}
	Ht = 0
	PS = *(*float64)(unsafe.Add(a, _consts[59]))
	PT = *(*float64)(unsafe.Add(a, _consts[58]))
	p0 = hp + base.I32_trunc_sat_f64_u(PT)
	hL = *(*int32)(unsafe.Add(a, uint32(p0)+8))
	hM = *(*int32)(unsafe.Add(a, uint32(p0)+4))
	p1 = hL + hM
	Hu = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(PS)+p1<<3+-4)))
	if 255 < Hu {
		goto jW
	}
	p2 = b + 848
	Hv = 0
	Hw = *(*int32)(unsafe.Add(a, _consts[61]))
	p3 = Hw + 32
	hN = *(*int32)(unsafe.Add(a, _consts[62]))
	if p3 <= hN {
		goto jX
	}
	if hN != 0 {
		goto jY
	}
	dh = float64(4096)
jZ:
	if base.F64_gt(dh, float64(-2.147483649e+09)) == 0 {
		goto bR
	}
	if base.F64_lt(dh, float64(2.147483648e+09)) == 0 {
		goto bR
	}
	p4 = base.I32_trunc_sat_f64_s(dh)
j0:
	af = p4
j1:
	if af < p3 {
		af = af << 1
		goto j1
	}
	if uint32(af) < 8193 {
		goto j2
	}
	Hy = Fn1985(m, af, 0)
	a = m.M
	co = Hy
V:
	p6 = 2147483647
	if uint32(co) < uint32(p6) {
		goto j3
	}
	hP = p6
j4:
	wu = *(*float64)(unsafe.Add(a, _consts[60]))
	if base.F64_eq(wu, float64(0)) != 0 {
		goto bS
	}
	HG = 0
	p7 = *(*int32)(unsafe.Add(a, _consts[61]))
	if p7 == HG {
		goto bS
	}
	p8 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, p8+hP, p8+base.I32_trunc_sat_f64_u(wu), p7)
bS:
	*(*int64)(unsafe.Add(a, _consts[63])) = 195
	HH = 0
	*(*float64)(unsafe.Add(a, _consts[60])) = base.F64_convert_i32_u(hP)
	*(*int32)(unsafe.Add(a, _consts[62])) = af
jX:
	u6 = 0
	*(*int64)(unsafe.Add(a, uint32(p2)+8)) = u6
	*(*int64)(unsafe.Add(a, uint32(p2))) = u6
	HI = 0
	PU = *(*float64)(unsafe.Add(a, _consts[60]))
	eB = c + base.I32_trunc_sat_f64_u(PU) + hJ
	fc = 0
	*(*int64)(unsafe.Add(a, uint32(eB)+24)) = fc
	*(*int64)(unsafe.Add(a, uint32(eB)+16)) = fc
	*(*int64)(unsafe.Add(a, uint32(eB)+8)) = fc
	*(*int64)(unsafe.Add(a, uint32(eB))) = fc
	HJ = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[61])) = HJ + 32
	if hL < 1 {
		goto a
	}
	PV = *(*float64)(unsafe.Add(a, _consts[59]))
	eC = hM
	jb = PV
j5:
	p9 = base.I32_trunc_sat_f64_u(jb)
	qa = eC << 3
	qb = *(*int32)(unsafe.Add(a, uint32(c+p9+qa)))
	qc = c + qa
	HK = *(*int32)(unsafe.Add(a, uint32(qc+p9)+4))
	if HK < qb {
		ww = jb
		goto j6
	}
	cp = qb
j7:
	PW = *(*float64)(unsafe.Add(a, _consts[60]))
	qd = cp>>3 + hJ + base.I32_trunc_sat_f64_u(PW)
	qe = 2147483647
	if uint32(qd) < uint32(qe) {
		goto j8
	}
	qf = qe
j9:
	qg = c + qf
	HL = int32(*(*uint8)(unsafe.Add(a, uint32(qg))))
	qh = 1
	HM = int32(int64(HL) | int64(qh<<(uint(cp&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(qg))) = uint8(HM)
	qi = cp + qh
	if qi < cp {
		goto ka
	}
	hQ = qi
kb:
	wv = *(*float64)(unsafe.Add(a, _consts[59]))
	HN = *(*int32)(unsafe.Add(a, uint32(qc+base.I32_trunc_sat_f64_u(wv))+4))
	if hQ <= HN {
		cp = hQ
		goto j7
	}
	ww = wv
j6:
	qj = eC + 1
	if qj < eC {
		goto kc
	}
	hR = qj
kd:
	if hR < p1 {
		eC = hR
		jb = ww
		goto j5
	}
	goto a
jW:
	Fn906(m, b+848, hM, hL)
	a = m.M
	goto a
bR:
	Hx = Fn1972(m, dh)
	a = m.M
	p4 = Hx
	goto j0
jY:
	dh = base.F64_convert_i32_s(hN)
	goto jZ
j2:
	p5 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(af+7)>>3))+uint32(_consts[67]))))
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(p5<<1)+uint32(_consts[2]))))
	hO = p5 * 12
	bg = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[3])))
	Hz = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[4])))
	if uint32(Hz) <= uint32(bg) {
		goto ke
	}
	*(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[3]))) = bg + eA
	HA = 0
	HB = *(*int32)(unsafe.Add(a, _consts[5]))
	HC = 254
	*(*uint8)(unsafe.Add(a, uint32(HB+int32(uint32(bg)>>4)))) = uint8(HC)
	if eA == HA {
		co = bg
		goto V
	}
	HD = 0
	HE = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, HE+bg, HD, eA)
	co = bg
	goto V
ke:
	HF = Fn1985(m, eA, 0)
	a = m.M
	co = HF
	goto V
j3:
	hP = co
	goto j4
j8:
	qf = qd
	goto j9
ka:
	hQ = 2147483647
	goto kb
kc:
	hR = 2147483647
	goto kd
bN:
	if base.F64_lt(bG, float64(0)) != 0 {
		goto kf
	}
	ql = 2147483647
kg:
	if base.F64_ne(bG, bG) != 0 {
		goto kh
	}
	qm = ql
ki:
	l = qm
	goto jw
kf:
	ql = -2147483648
	goto kg
kh:
	qm = 0
	goto ki
W:
	IK = 0
	Qc = *(*float64)(unsafe.Add(a, _consts[64]))
	vh = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = vh
	vi = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = vi
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = vi
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = vh
	q4 = base.I32_trunc_sat_f64_u(Qc)
	Fn2067(m, b+848, q4, b+208)
	a = m.M
	IL = *(*int32)(unsafe.Add(a, uint32(c+q4)))
	bH = base.F64_add(base.F64_convert_i32_u(IL), float64(-1))
	if base.F64_gt(bH, float64(-2.147483649e+09)) == IK {
		goto bT
	}
	if base.F64_lt(bH, float64(2.147483648e+09)) == 0 {
		goto bT
	}
	ag = base.I32_trunc_sat_f64_s(bH)
kj:
	if base.F64_eq(fq, float64(0)) != 0 {
		goto kk
	}
	q7 = b + 848
	IM = 0
	IN = *(*int32)(unsafe.Add(a, _consts[61]))
	q8 = IN + 1
	h6 = *(*int32)(unsafe.Add(a, _consts[62]))
	if q8 <= h6 {
		goto kl
	}
	if h6 != 0 {
		goto km
	}
	dk = float64(4096)
kn:
	if base.F64_gt(dk, float64(-2.147483649e+09)) == 0 {
		goto bU
	}
	if base.F64_lt(dk, float64(2.147483648e+09)) == 0 {
		goto bU
	}
	q9 = base.I32_trunc_sat_f64_s(dk)
ko:
	ah = q9
kp:
	if ah < q8 {
		ah = ah << 1
		goto kp
	}
	if uint32(ah) < 8193 {
		goto kq
	}
	IP = Fn1985(m, ah, 0)
	a = m.M
	cq = IP
X:
	rb = 2147483647
	if uint32(cq) < uint32(rb) {
		goto kr
	}
	h8 = rb
ks:
	wy = *(*float64)(unsafe.Add(a, _consts[60]))
	if base.F64_eq(wy, float64(0)) != 0 {
		goto bV
	}
	IX = 0
	rc = *(*int32)(unsafe.Add(a, _consts[61]))
	if rc == IX {
		goto bV
	}
	rd = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, rd+h8, rd+base.I32_trunc_sat_f64_u(wy), rc)
bV:
	*(*int64)(unsafe.Add(a, _consts[63])) = 195
	IY = 0
	*(*float64)(unsafe.Add(a, _consts[60])) = base.F64_convert_i32_u(h8)
	*(*int32)(unsafe.Add(a, _consts[62])) = ah
kl:
	vj = 0
	*(*int64)(unsafe.Add(a, uint32(q7)+8)) = vj
	*(*int64)(unsafe.Add(a, uint32(q7))) = vj
	IZ = 0
	Qd = *(*float64)(unsafe.Add(a, _consts[60]))
	I0 = *(*int32)(unsafe.Add(a, _consts[61]))
	I1 = 15
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Qd)+I0))) = uint8(I1)
	re = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[61])) = re + 1
	rf = b + 848
	rg = re + 3
	h9 = *(*int32)(unsafe.Add(a, _consts[62]))
	if rg <= h9 {
		goto kt
	}
	if h9 != 0 {
		goto ku
	}
	dl = float64(4096)
kv:
	if base.F64_gt(dl, float64(-2.147483649e+09)) == 0 {
		goto bW
	}
	if base.F64_lt(dl, float64(2.147483648e+09)) == 0 {
		goto bW
	}
	rh = base.I32_trunc_sat_f64_s(dl)
kw:
	ai = rh
kx:
	if ai < rg {
		ai = ai << 1
		goto kx
	}
	if uint32(ai) < 8193 {
		goto ky
	}
	I3 = Fn1985(m, ai, 0)
	a = m.M
	cr = I3
Y:
	rj = 2147483647
	if uint32(cr) < uint32(rj) {
		goto kz
	}
	ib = rj
kA:
	wz = *(*float64)(unsafe.Add(a, _consts[60]))
	if base.F64_eq(wz, float64(0)) != 0 {
		goto bX
	}
	Jb = 0
	rk = *(*int32)(unsafe.Add(a, _consts[61]))
	if rk == Jb {
		goto bX
	}
	rl = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, rl+ib, rl+base.I32_trunc_sat_f64_u(wz), rk)
bX:
	*(*int64)(unsafe.Add(a, _consts[63])) = 195
	Jc = 0
	*(*float64)(unsafe.Add(a, _consts[60])) = base.F64_convert_i32_u(ib)
	*(*int32)(unsafe.Add(a, _consts[62])) = ai
kt:
	vk = 0
	*(*int64)(unsafe.Add(a, uint32(rf)+8)) = vk
	*(*int64)(unsafe.Add(a, uint32(rf))) = vk
	Jd = 0
	rm = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[61])) = rm + 2
	Qe = *(*float64)(unsafe.Add(a, _consts[60]))
	*(*uint16)(unsafe.Add(a, uint32(rm+(c+base.I32_trunc_sat_f64_u(Qe))))) = uint16(p)
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 72
	Qf = *(*float64)(unsafe.Add(a, _consts[64]))
	rn = base.I32_trunc_sat_f64_u(Qf)
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(rn)
	jd = base.F64_convert_i32_s(ag)
	if -1 < ag {
		eL = ag
		goto kB
	}
	if base.F64_gt(jd, float64(0)) != 0 {
		goto kC
	}
	ro = 0
kD:
	eL = ro
kB:
	if 2147483646 < uint32(eL) {
		goto bY
	}
	if base.F64_ne(jd, base.F64_convert_i32_u(eL)) != 0 {
		goto bY
	}
	Je = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(Je)
	vl = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = vl
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = vl
	Og = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Og
	Fn2059(m, rn, eL, b+144)
	a = m.M
kE:
	rp = b + 848
	Jh = 0
	Ji = *(*int32)(unsafe.Add(a, _consts[61]))
	rq = Ji + 1
	ic = *(*int32)(unsafe.Add(a, _consts[62]))
	if rq <= ic {
		goto kF
	}
	if ic != 0 {
		goto kG
	}
	dm = float64(4096)
kH:
	if base.F64_gt(dm, float64(-2.147483649e+09)) == 0 {
		goto bZ
	}
	if base.F64_lt(dm, float64(2.147483648e+09)) == 0 {
		goto bZ
	}
	rr = base.I32_trunc_sat_f64_s(dm)
kI:
	aj = rr
kJ:
	if aj < rq {
		aj = aj << 1
		goto kJ
	}
	if uint32(aj) < 8193 {
		goto kK
	}
	Jk = Fn1985(m, aj, 0)
	a = m.M
	cs = Jk
Z:
	rt = 2147483647
	if uint32(cs) < uint32(rt) {
		goto kL
	}
	ie = rt
kM:
	wA = *(*float64)(unsafe.Add(a, _consts[60]))
	if base.F64_eq(wA, float64(0)) != 0 {
		goto b0
	}
	Js = 0
	ru = *(*int32)(unsafe.Add(a, _consts[61]))
	if ru == Js {
		goto b0
	}
	rv = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, rv+ie, rv+base.I32_trunc_sat_f64_u(wA), ru)
b0:
	*(*int64)(unsafe.Add(a, _consts[63])) = 195
	Jt = 0
	*(*float64)(unsafe.Add(a, _consts[60])) = base.F64_convert_i32_u(ie)
	*(*int32)(unsafe.Add(a, _consts[62])) = aj
kF:
	vm = 0
	*(*int64)(unsafe.Add(a, uint32(rp)+8)) = vm
	*(*int64)(unsafe.Add(a, uint32(rp))) = vm
	Ju = 0
	Qg = *(*float64)(unsafe.Add(a, _consts[60]))
	Jv = *(*int32)(unsafe.Add(a, _consts[61]))
	Jw = 16
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Qg)+Jv))) = uint8(Jw)
	rw = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[61])) = rw + 1
	rx = b + 848
	ry = rw + 3
	ig = *(*int32)(unsafe.Add(a, _consts[62]))
	if ry <= ig {
		goto kN
	}
	if ig != 0 {
		goto kO
	}
	dn = float64(4096)
kP:
	if base.F64_gt(dn, float64(-2.147483649e+09)) == 0 {
		goto b1
	}
	if base.F64_lt(dn, float64(2.147483648e+09)) == 0 {
		goto b1
	}
	rz = base.I32_trunc_sat_f64_s(dn)
kQ:
	ak = rz
kR:
	if ak < ry {
		ak = ak << 1
		goto kR
	}
	if uint32(ak) < 8193 {
		goto kS
	}
	Jy = Fn1985(m, ak, 0)
	a = m.M
	ct = Jy
aa:
	rB = 2147483647
	if uint32(ct) < uint32(rB) {
		goto kT
	}
	ii = rB
kU:
	wB = *(*float64)(unsafe.Add(a, _consts[60]))
	if base.F64_eq(wB, float64(0)) != 0 {
		goto b2
	}
	JG = 0
	rC = *(*int32)(unsafe.Add(a, _consts[61]))
	if rC == JG {
		goto b2
	}
	rD = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, rD+ii, rD+base.I32_trunc_sat_f64_u(wB), rC)
b2:
	*(*int64)(unsafe.Add(a, _consts[63])) = 195
	JH = 0
	*(*float64)(unsafe.Add(a, _consts[60])) = base.F64_convert_i32_u(ii)
	*(*int32)(unsafe.Add(a, _consts[62])) = ak
kN:
	vn = 0
	*(*int64)(unsafe.Add(a, uint32(rx)+8)) = vn
	*(*int64)(unsafe.Add(a, uint32(rx))) = vn
	JI = 0
	rE = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[61])) = rE + 2
	Qh = *(*float64)(unsafe.Add(a, _consts[60]))
	*(*uint16)(unsafe.Add(a, uint32(rE+(c+base.I32_trunc_sat_f64_u(Qh))))) = uint16(p)
	rF = b + 848
	JJ = *(*int32)(unsafe.Add(a, _consts[61]))
	rG = JJ + 1
	ij = *(*int32)(unsafe.Add(a, _consts[62]))
	if rG <= ij {
		goto kV
	}
	if ij != 0 {
		goto kW
	}
	do = float64(4096)
kX:
	if base.F64_gt(do, float64(-2.147483649e+09)) == 0 {
		goto b3
	}
	if base.F64_lt(do, float64(2.147483648e+09)) == 0 {
		goto b3
	}
	rH = base.I32_trunc_sat_f64_s(do)
kY:
	al = rH
kZ:
	if al < rG {
		al = al << 1
		goto kZ
	}
	if uint32(al) < 8193 {
		goto k0
	}
	JL = Fn1985(m, al, 0)
	a = m.M
	cu = JL
ab:
	rJ = 2147483647
	if uint32(cu) < uint32(rJ) {
		goto k1
	}
	il = rJ
k2:
	wC = *(*float64)(unsafe.Add(a, _consts[60]))
	if base.F64_eq(wC, float64(0)) != 0 {
		goto b4
	}
	JT = 0
	rK = *(*int32)(unsafe.Add(a, _consts[61]))
	if rK == JT {
		goto b4
	}
	rL = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, rL+il, rL+base.I32_trunc_sat_f64_u(wC), rK)
b4:
	*(*int64)(unsafe.Add(a, _consts[63])) = 195
	JU = 0
	*(*float64)(unsafe.Add(a, _consts[60])) = base.F64_convert_i32_u(il)
	*(*int32)(unsafe.Add(a, _consts[62])) = al
kV:
	vo = 0
	*(*int64)(unsafe.Add(a, uint32(rF)+8)) = vo
	*(*int64)(unsafe.Add(a, uint32(rF))) = vo
	JV = 0
	Qi = *(*float64)(unsafe.Add(a, _consts[60]))
	JW = *(*int32)(unsafe.Add(a, _consts[61]))
	rM = 1
	JX = et ^ rM
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Qi)+JW))) = uint8(JX)
	rN = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[61])) = rN + rM
	rO = b + 848
	rP = rN + 3
	im = *(*int32)(unsafe.Add(a, _consts[62]))
	if rP <= im {
		goto k3
	}
	if im != 0 {
		goto k4
	}
	dp = float64(4096)
k5:
	if base.F64_gt(dp, float64(-2.147483649e+09)) == 0 {
		goto b5
	}
	if base.F64_lt(dp, float64(2.147483648e+09)) == 0 {
		goto b5
	}
	rQ = base.I32_trunc_sat_f64_s(dp)
k6:
	am = rQ
k7:
	if am < rP {
		am = am << 1
		goto k7
	}
	if uint32(am) < 8193 {
		goto k8
	}
	JZ = Fn1985(m, am, 0)
	a = m.M
	cv = JZ
ac:
	rS = 2147483647
	if uint32(cv) < uint32(rS) {
		goto k9
	}
	io = rS
la:
	wD = *(*float64)(unsafe.Add(a, _consts[60]))
	if base.F64_eq(wD, float64(0)) != 0 {
		goto b6
	}
	J7 = 0
	rT = *(*int32)(unsafe.Add(a, _consts[61]))
	if rT == J7 {
		goto b6
	}
	rU = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, rU+io, rU+base.I32_trunc_sat_f64_u(wD), rT)
b6:
	*(*int64)(unsafe.Add(a, _consts[63])) = 195
	J8 = 0
	*(*float64)(unsafe.Add(a, _consts[60])) = base.F64_convert_i32_u(io)
	*(*int32)(unsafe.Add(a, _consts[62])) = am
k3:
	vp = 0
	*(*int64)(unsafe.Add(a, uint32(rO)+8)) = vp
	*(*int64)(unsafe.Add(a, uint32(rO))) = vp
	J9 = 0
	rV = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[61])) = rV + 2
	Qj = *(*float64)(unsafe.Add(a, _consts[60]))
	rW = 65534
	if o < rW {
		goto lb
	}
	rX = rW
lc:
	*(*uint16)(unsafe.Add(a, uint32(rV+(c+base.I32_trunc_sat_f64_u(Qj))))) = uint16(rX)
	wE = float64(65535)
	if 65534 < k {
		goto ld
	}
	wF = base.F64_convert_i32_s(k)
le:
	if k == -1 {
		goto lf
	}
	aA = wF
lg:
	if base.F64_gt(aA, float64(-2.147483649e+09)) == 0 {
		goto b7
	}
	if base.F64_lt(aA, float64(2.147483648e+09)) == 0 {
		goto b7
	}
	r0 = base.I32_trunc_sat_f64_s(aA)
lh:
	r1 = b + 848
	Ka = 0
	Kb = *(*int32)(unsafe.Add(a, _consts[61]))
	r2 = Kb + 2
	ip = *(*int32)(unsafe.Add(a, _consts[62]))
	if r2 <= ip {
		goto li
	}
	if ip != 0 {
		goto lj
	}
	dq = float64(4096)
lk:
	if base.F64_gt(dq, float64(-2.147483649e+09)) == 0 {
		goto b8
	}
	if base.F64_lt(dq, float64(2.147483648e+09)) == 0 {
		goto b8
	}
	r3 = base.I32_trunc_sat_f64_s(dq)
ll:
	an = r3
lm:
	if an < r2 {
		an = an << 1
		goto lm
	}
	if uint32(an) < 8193 {
		goto ln
	}
	Kd = Fn1985(m, an, 0)
	a = m.M
	cw = Kd
ad:
	r5 = 2147483647
	if uint32(cw) < uint32(r5) {
		goto lo
	}
	ir = r5
lp:
	wG = *(*float64)(unsafe.Add(a, _consts[60]))
	if base.F64_eq(wG, float64(0)) != 0 {
		goto b9
	}
	Kl = 0
	r6 = *(*int32)(unsafe.Add(a, _consts[61]))
	if r6 == Kl {
		goto b9
	}
	r7 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, r7+ir, r7+base.I32_trunc_sat_f64_u(wG), r6)
b9:
	*(*int64)(unsafe.Add(a, _consts[63])) = 195
	Km = 0
	*(*float64)(unsafe.Add(a, _consts[60])) = base.F64_convert_i32_u(ir)
	*(*int32)(unsafe.Add(a, _consts[62])) = an
li:
	vq = 0
	*(*int64)(unsafe.Add(a, uint32(r1)+8)) = vq
	*(*int64)(unsafe.Add(a, uint32(r1))) = vq
	Kn = 0
	Qk = *(*float64)(unsafe.Add(a, _consts[60]))
	r8 = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*uint16)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Qk)+r8))) = uint16(r0)
	r9 = r8 + 2
	*(*int32)(unsafe.Add(a, _consts[61])) = r9
	Ql = *(*float64)(unsafe.Add(a, _consts[65]))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(r9)
	fg = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = fg
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fg
	Ol = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Ol
	eR = b + 848
	sa = base.I32_trunc_sat_f64_u(Ql)
	Fn2067(m, eR, sa, b+128)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(l)
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = fg
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fg
	Om = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Om
	Fn2067(m, eR, sa, b+112)
	a = m.M
	Ko = *(*int32)(unsafe.Add(a, _consts[61]))
	sb = Ko + 4
	is = *(*int32)(unsafe.Add(a, _consts[62]))
	if sb <= is {
		goto lq
	}
	if is != 0 {
		goto lr
	}
	dr = float64(4096)
ls:
	if base.F64_gt(dr, float64(-2.147483649e+09)) == 0 {
		goto ca
	}
	if base.F64_lt(dr, float64(2.147483648e+09)) == 0 {
		goto ca
	}
	sc = base.I32_trunc_sat_f64_s(dr)
lt:
	ao = sc
lu:
	if ao < sb {
		ao = ao << 1
		goto lu
	}
	if uint32(ao) < 8193 {
		goto lv
	}
	Kq = Fn1985(m, ao, 0)
	a = m.M
	cx = Kq
ae:
	se = 2147483647
	if uint32(cx) < uint32(se) {
		goto lw
	}
	iu = se
lx:
	wH = *(*float64)(unsafe.Add(a, _consts[60]))
	if base.F64_eq(wH, float64(0)) != 0 {
		goto cb
	}
	Ky = 0
	sf = *(*int32)(unsafe.Add(a, _consts[61]))
	if sf == Ky {
		goto cb
	}
	sg = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, sg+iu, sg+base.I32_trunc_sat_f64_u(wH), sf)
cb:
	*(*int64)(unsafe.Add(a, _consts[63])) = 195
	Kz = 0
	*(*float64)(unsafe.Add(a, _consts[60])) = base.F64_convert_i32_u(iu)
	*(*int32)(unsafe.Add(a, _consts[62])) = ao
lq:
	vr = 0
	*(*int64)(unsafe.Add(a, uint32(eR)+8)) = vr
	*(*int64)(unsafe.Add(a, uint32(eR))) = vr
	KA = 0
	Qm = *(*float64)(unsafe.Add(a, _consts[60]))
	KB = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Qm)+KB))) = KA
	KC = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[61])) = KC + 4
cc:
	if eE == 0 {
		goto ly
	}
	sG = b + 848
	Le = 0
	Lf = *(*int32)(unsafe.Add(a, _consts[61]))
	sH = Lf + 1
	iC = *(*int32)(unsafe.Add(a, _consts[62]))
	if sH <= iC {
		goto lz
	}
	if iC != 0 {
		goto lA
	}
	ds = float64(4096)
lB:
	if base.F64_gt(ds, float64(-2.147483649e+09)) == 0 {
		goto cd
	}
	if base.F64_lt(ds, float64(2.147483648e+09)) == 0 {
		goto cd
	}
	sI = base.I32_trunc_sat_f64_s(ds)
lC:
	ap = sI
lD:
	if ap < sH {
		ap = ap << 1
		goto lD
	}
	if uint32(ap) < 8193 {
		goto lE
	}
	Lh = Fn1985(m, ap, 0)
	a = m.M
	cy = Lh
af:
	sK = 2147483647
	if uint32(cy) < uint32(sK) {
		goto lF
	}
	iE = sK
lG:
	wI = *(*float64)(unsafe.Add(a, _consts[60]))
	if base.F64_eq(wI, float64(0)) != 0 {
		goto ce
	}
	Lp = 0
	sL = *(*int32)(unsafe.Add(a, _consts[61]))
	if sL == Lp {
		goto ce
	}
	sM = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, sM+iE, sM+base.I32_trunc_sat_f64_u(wI), sL)
ce:
	*(*int64)(unsafe.Add(a, _consts[63])) = 195
	Lq = 0
	*(*float64)(unsafe.Add(a, _consts[60])) = base.F64_convert_i32_u(iE)
	*(*int32)(unsafe.Add(a, _consts[62])) = ap
lz:
	vz = 0
	*(*int64)(unsafe.Add(a, uint32(sG)+8)) = vz
	*(*int64)(unsafe.Add(a, uint32(sG))) = vz
	Lr = 0
	Qw = *(*float64)(unsafe.Add(a, _consts[60]))
	Ls = *(*int32)(unsafe.Add(a, _consts[61]))
	Lt = 19
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Qw)+Ls))) = uint8(Lt)
	sN = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[61])) = sN + 1
	sO = b + 848
	sP = sN + 3
	iF = *(*int32)(unsafe.Add(a, _consts[62]))
	if sP <= iF {
		goto lH
	}
	if iF != 0 {
		goto lI
	}
	dt = float64(4096)
lJ:
	if base.F64_gt(dt, float64(-2.147483649e+09)) == 0 {
		goto cf
	}
	if base.F64_lt(dt, float64(2.147483648e+09)) == 0 {
		goto cf
	}
	sQ = base.I32_trunc_sat_f64_s(dt)
lK:
	aq = sQ
lL:
	if aq < sP {
		aq = aq << 1
		goto lL
	}
	if uint32(aq) < 8193 {
		goto lM
	}
	Lv = Fn1985(m, aq, 0)
	a = m.M
	cz = Lv
ag:
	sS = 2147483647
	if uint32(cz) < uint32(sS) {
		goto lN
	}
	iH = sS
lO:
	wJ = *(*float64)(unsafe.Add(a, _consts[60]))
	if base.F64_eq(wJ, float64(0)) != 0 {
		goto cg
	}
	LD = 0
	sT = *(*int32)(unsafe.Add(a, _consts[61]))
	if sT == LD {
		goto cg
	}
	sU = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, sU+iH, sU+base.I32_trunc_sat_f64_u(wJ), sT)
cg:
	*(*int64)(unsafe.Add(a, _consts[63])) = 195
	LE = 0
	*(*float64)(unsafe.Add(a, _consts[60])) = base.F64_convert_i32_u(iH)
	*(*int32)(unsafe.Add(a, _consts[62])) = aq
lH:
	vA = 0
	*(*int64)(unsafe.Add(a, uint32(sO)+8)) = vA
	*(*int64)(unsafe.Add(a, uint32(sO))) = vA
	LF = 0
	sV = *(*int32)(unsafe.Add(a, _consts[61]))
	sW = 2
	*(*int32)(unsafe.Add(a, _consts[61])) = sV + sW
	Qx = *(*float64)(unsafe.Add(a, _consts[60]))
	*(*uint16)(unsafe.Add(a, uint32(sV+(c+base.I32_trunc_sat_f64_u(Qx))))) = uint16(eD)
	sX = b + 848
	LG = *(*int32)(unsafe.Add(a, _consts[61]))
	sY = LG + sW
	iI = *(*int32)(unsafe.Add(a, _consts[62]))
	if sY <= iI {
		goto lP
	}
	if iI != 0 {
		goto lQ
	}
	du = float64(4096)
lR:
	if base.F64_gt(du, float64(-2.147483649e+09)) == 0 {
		goto ch
	}
	if base.F64_lt(du, float64(2.147483648e+09)) == 0 {
		goto ch
	}
	sZ = base.I32_trunc_sat_f64_s(du)
lS:
	ar = sZ
lT:
	if ar < sY {
		ar = ar << 1
		goto lT
	}
	if uint32(ar) < 8193 {
		goto lU
	}
	LI = Fn1985(m, ar, 0)
	a = m.M
	cA = LI
ah:
	s1 = 2147483647
	if uint32(cA) < uint32(s1) {
		goto lV
	}
	iK = s1
lW:
	wK = *(*float64)(unsafe.Add(a, _consts[60]))
	if base.F64_eq(wK, float64(0)) != 0 {
		goto ci
	}
	LQ = 0
	s2 = *(*int32)(unsafe.Add(a, _consts[61]))
	if s2 == LQ {
		goto ci
	}
	s3 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, s3+iK, s3+base.I32_trunc_sat_f64_u(wK), s2)
ci:
	*(*int64)(unsafe.Add(a, _consts[63])) = 195
	LR = 0
	*(*float64)(unsafe.Add(a, _consts[60])) = base.F64_convert_i32_u(iK)
	*(*int32)(unsafe.Add(a, _consts[62])) = ar
lP:
	vB = 0
	*(*int64)(unsafe.Add(a, uint32(sX)+8)) = vB
	*(*int64)(unsafe.Add(a, uint32(sX))) = vB
	LS = 0
	s4 = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[61])) = s4 + 2
	Qy = *(*float64)(unsafe.Add(a, _consts[60]))
	LT = eE + eD
	*(*uint16)(unsafe.Add(a, uint32(s4+(c+base.I32_trunc_sat_f64_u(Qy))))) = uint16(LT)
ly:
	Fn907(m, b+848, es, j)
	a = m.M
	LU = m.ExcPending
	if LU != 0 {
		goto b
	}
	if base.F64_eq(fq, float64(0)) != 0 {
		goto lX
	}
	s5 = b + 848
	LV = 0
	LW = *(*int32)(unsafe.Add(a, _consts[61]))
	s6 = LW + 1
	iL = *(*int32)(unsafe.Add(a, _consts[62]))
	if s6 <= iL {
		goto lY
	}
	if iL != 0 {
		goto lZ
	}
	dv = float64(4096)
l0:
	if base.F64_gt(dv, float64(-2.147483649e+09)) == 0 {
		goto cj
	}
	if base.F64_lt(dv, float64(2.147483648e+09)) == 0 {
		goto cj
	}
	s7 = base.I32_trunc_sat_f64_s(dv)
l1:
	as = s7
l2:
	if as < s6 {
		as = as << 1
		goto l2
	}
	if uint32(as) < 8193 {
		goto l3
	}
	LY = Fn1985(m, as, 0)
	a = m.M
	cB = LY
ai:
	s9 = 2147483647
	if uint32(cB) < uint32(s9) {
		goto l4
	}
	iN = s9
l5:
	wL = *(*float64)(unsafe.Add(a, _consts[60]))
	if base.F64_eq(wL, float64(0)) != 0 {
		goto ck
	}
	Me = 0
	ta = *(*int32)(unsafe.Add(a, _consts[61]))
	if ta == Me {
		goto ck
	}
	tb = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, tb+iN, tb+base.I32_trunc_sat_f64_u(wL), ta)
ck:
	*(*int64)(unsafe.Add(a, _consts[63])) = 195
	Mf = 0
	*(*float64)(unsafe.Add(a, _consts[60])) = base.F64_convert_i32_u(iN)
	*(*int32)(unsafe.Add(a, _consts[62])) = as
lY:
	vC = 0
	*(*int64)(unsafe.Add(a, uint32(s5)+8)) = vC
	*(*int64)(unsafe.Add(a, uint32(s5))) = vC
	Mg = 0
	Qz = *(*float64)(unsafe.Add(a, _consts[60]))
	Mh = *(*int32)(unsafe.Add(a, _consts[61]))
	Mi = 17
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Qz)+Mh))) = uint8(Mi)
	tc = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[61])) = tc + 1
	td = b + 848
	te = tc + 3
	iO = *(*int32)(unsafe.Add(a, _consts[62]))
	if te <= iO {
		goto l6
	}
	if iO != 0 {
		goto l7
	}
	dw = float64(4096)
l8:
	if base.F64_gt(dw, float64(-2.147483649e+09)) == 0 {
		goto cl
	}
	if base.F64_lt(dw, float64(2.147483648e+09)) == 0 {
		goto cl
	}
	tf = base.I32_trunc_sat_f64_s(dw)
l9:
	at = tf
ma:
	if at < te {
		at = at << 1
		goto ma
	}
	if uint32(at) < 8193 {
		goto mb
	}
	Mk = Fn1985(m, at, 0)
	a = m.M
	cC = Mk
aj:
	th = 2147483647
	if uint32(cC) < uint32(th) {
		goto mc
	}
	iQ = th
md:
	wM = *(*float64)(unsafe.Add(a, _consts[60]))
	if base.F64_eq(wM, float64(0)) != 0 {
		goto cm
	}
	Ms = 0
	ti = *(*int32)(unsafe.Add(a, _consts[61]))
	if ti == Ms {
		goto cm
	}
	tj = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, tj+iQ, tj+base.I32_trunc_sat_f64_u(wM), ti)
cm:
	*(*int64)(unsafe.Add(a, _consts[63])) = 195
	Mt = 0
	*(*float64)(unsafe.Add(a, _consts[60])) = base.F64_convert_i32_u(iQ)
	*(*int32)(unsafe.Add(a, _consts[62])) = at
l6:
	vD = 0
	*(*int64)(unsafe.Add(a, uint32(td)+8)) = vD
	*(*int64)(unsafe.Add(a, uint32(td))) = vD
	Mu = 0
	tk = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[61])) = tk + 2
	QA = *(*float64)(unsafe.Add(a, _consts[60]))
	*(*uint16)(unsafe.Add(a, uint32(tk+(c+base.I32_trunc_sat_f64_u(QA))))) = uint16(p)
	tl = b + 848
	Mv = *(*int32)(unsafe.Add(a, _consts[61]))
	tm = Mv + 1
	iR = *(*int32)(unsafe.Add(a, _consts[62]))
	if tm <= iR {
		goto me
	}
	if iR != 0 {
		goto mf
	}
	dx = float64(4096)
mg:
	if base.F64_gt(dx, float64(-2.147483649e+09)) == 0 {
		goto cn
	}
	if base.F64_lt(dx, float64(2.147483648e+09)) == 0 {
		goto cn
	}
	tn = base.I32_trunc_sat_f64_s(dx)
mh:
	au = tn
mi:
	if au < tm {
		au = au << 1
		goto mi
	}
	if uint32(au) < 8193 {
		goto mj
	}
	Mx = Fn1985(m, au, 0)
	a = m.M
	cD = Mx
ak:
	tp = 2147483647
	if uint32(cD) < uint32(tp) {
		goto mk
	}
	iT = tp
ml:
	wN = *(*float64)(unsafe.Add(a, _consts[60]))
	if base.F64_eq(wN, float64(0)) != 0 {
		goto co
	}
	MF = 0
	tq = *(*int32)(unsafe.Add(a, _consts[61]))
	if tq == MF {
		goto co
	}
	tr = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, tr+iT, tr+base.I32_trunc_sat_f64_u(wN), tq)
co:
	*(*int64)(unsafe.Add(a, _consts[63])) = 195
	MG = 0
	*(*float64)(unsafe.Add(a, _consts[60])) = base.F64_convert_i32_u(iT)
	*(*int32)(unsafe.Add(a, _consts[62])) = au
me:
	vE = 0
	*(*int64)(unsafe.Add(a, uint32(tl)+8)) = vE
	*(*int64)(unsafe.Add(a, uint32(tl))) = vE
	MH = 0
	QB = *(*float64)(unsafe.Add(a, _consts[60]))
	MI = *(*int32)(unsafe.Add(a, _consts[61]))
	MJ = 30
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(QB)+MI))) = uint8(MJ)
	ts = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[61])) = ts + 1
	tt = b + 848
	tu = ts + 3
	iU = *(*int32)(unsafe.Add(a, _consts[62]))
	if tu <= iU {
		goto mm
	}
	if iU != 0 {
		goto mn
	}
	dy = float64(4096)
mo:
	if base.F64_gt(dy, float64(-2.147483649e+09)) == 0 {
		goto cp
	}
	if base.F64_lt(dy, float64(2.147483648e+09)) == 0 {
		goto cp
	}
	tv = base.I32_trunc_sat_f64_s(dy)
mp:
	av = tv
mq:
	if av < tu {
		av = av << 1
		goto mq
	}
	if uint32(av) < 8193 {
		goto mr
	}
	ML = Fn1985(m, av, 0)
	a = m.M
	cE = ML
al:
	tx = 2147483647
	if uint32(cE) < uint32(tx) {
		goto ms
	}
	iW = tx
mt:
	wO = *(*float64)(unsafe.Add(a, _consts[60]))
	if base.F64_eq(wO, float64(0)) != 0 {
		goto cq
	}
	MT = 0
	ty = *(*int32)(unsafe.Add(a, _consts[61]))
	if ty == MT {
		goto cq
	}
	tz = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, tz+iW, tz+base.I32_trunc_sat_f64_u(wO), ty)
cq:
	*(*int64)(unsafe.Add(a, _consts[63])) = 195
	MU = 0
	*(*float64)(unsafe.Add(a, _consts[60])) = base.F64_convert_i32_u(iW)
	*(*int32)(unsafe.Add(a, _consts[62])) = av
mm:
	vF = 0
	*(*int64)(unsafe.Add(a, uint32(tt)+8)) = vF
	*(*int64)(unsafe.Add(a, uint32(tt))) = vF
	MV = 0
	tA = *(*int32)(unsafe.Add(a, _consts[61]))
	tB = 2
	*(*int32)(unsafe.Add(a, _consts[61])) = tA + tB
	QC = *(*float64)(unsafe.Add(a, _consts[60]))
	*(*uint16)(unsafe.Add(a, uint32(tA+(c+base.I32_trunc_sat_f64_u(QC))))) = uint16(p)
	tC = b + 848
	MW = *(*int32)(unsafe.Add(a, _consts[61]))
	tD = MW + tB
	iX = *(*int32)(unsafe.Add(a, _consts[62]))
	if tD <= iX {
		goto mu
	}
	if iX != 0 {
		goto mv
	}
	dz = float64(4096)
mw:
	if base.F64_gt(dz, float64(-2.147483649e+09)) == 0 {
		goto cr
	}
	if base.F64_lt(dz, float64(2.147483648e+09)) == 0 {
		goto cr
	}
	tE = base.I32_trunc_sat_f64_s(dz)
mx:
	aw = tE
my:
	if aw < tD {
		aw = aw << 1
		goto my
	}
	if uint32(aw) < 8193 {
		goto mz
	}
	MY = Fn1985(m, aw, 0)
	a = m.M
	cF = MY
am:
	tG = 2147483647
	if uint32(cF) < uint32(tG) {
		goto mA
	}
	iZ = tG
mB:
	wP = *(*float64)(unsafe.Add(a, _consts[60]))
	if base.F64_eq(wP, float64(0)) != 0 {
		goto cs
	}
	M6 = 0
	tH = *(*int32)(unsafe.Add(a, _consts[61]))
	if tH == M6 {
		goto cs
	}
	tI = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, tI+iZ, tI+base.I32_trunc_sat_f64_u(wP), tH)
cs:
	*(*int64)(unsafe.Add(a, _consts[63])) = 195
	M7 = 0
	*(*float64)(unsafe.Add(a, _consts[60])) = base.F64_convert_i32_u(iZ)
	*(*int32)(unsafe.Add(a, _consts[62])) = aw
mu:
	vG = 0
	*(*int64)(unsafe.Add(a, uint32(tC)+8)) = vG
	*(*int64)(unsafe.Add(a, uint32(tC))) = vG
	M8 = 0
	QD = *(*float64)(unsafe.Add(a, _consts[60]))
	tJ = *(*int32)(unsafe.Add(a, _consts[61]))
	tK = 65534
	if o < tK {
		goto mC
	}
	tL = tK
mD:
	*(*uint16)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(QD)+tJ))) = uint16(tL)
	M9 = 0
	tM = tJ + 2
	*(*int32)(unsafe.Add(a, _consts[61])) = tM
	QE = *(*float64)(unsafe.Add(a, _consts[65]))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(tM)
	fj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fj
	Or = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Or
	e1 = b + 848
	tN = base.I32_trunc_sat_f64_u(QE)
	Fn2067(m, e1, tN, b+96)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(ag)
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fj
	Os = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Os
	Fn2067(m, e1, tN, b+80)
	a = m.M
	Na = *(*int32)(unsafe.Add(a, _consts[61]))
	tO = Na + 4
	i0 = *(*int32)(unsafe.Add(a, _consts[62]))
	if tO <= i0 {
		goto mE
	}
	if i0 != 0 {
		goto mF
	}
	dA = float64(4096)
mG:
	if base.F64_gt(dA, float64(-2.147483649e+09)) == 0 {
		goto ct
	}
	if base.F64_lt(dA, float64(2.147483648e+09)) == 0 {
		goto ct
	}
	tP = base.I32_trunc_sat_f64_s(dA)
mH:
	ax = tP
mI:
	if ax < tO {
		ax = ax << 1
		goto mI
	}
	if uint32(ax) < 8193 {
		goto mJ
	}
	Nc = Fn1985(m, ax, 0)
	a = m.M
	cG = Nc
an:
	tR = 2147483647
	if uint32(cG) < uint32(tR) {
		goto mK
	}
	i2 = tR
mL:
	wQ = *(*float64)(unsafe.Add(a, _consts[60]))
	if base.F64_eq(wQ, float64(0)) != 0 {
		goto cu
	}
	Nk = 0
	tS = *(*int32)(unsafe.Add(a, _consts[61]))
	if tS == Nk {
		goto cu
	}
	tT = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, tT+i2, tT+base.I32_trunc_sat_f64_u(wQ), tS)
cu:
	*(*int64)(unsafe.Add(a, _consts[63])) = 195
	Nl = 0
	*(*float64)(unsafe.Add(a, _consts[60])) = base.F64_convert_i32_u(i2)
	*(*int32)(unsafe.Add(a, _consts[62])) = ax
mE:
	vH = 0
	*(*int64)(unsafe.Add(a, uint32(e1)+8)) = vH
	*(*int64)(unsafe.Add(a, uint32(e1))) = vH
	Nm = 0
	QF = *(*float64)(unsafe.Add(a, _consts[60]))
	Nn = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(QF)+Nn))) = Nm
	No = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[61])) = No + 4
mM:
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 72
	QK = *(*float64)(unsafe.Add(a, _consts[64]))
	t6 = base.I32_trunc_sat_f64_u(QK)
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(t6)
	je = base.F64_convert_i32_s(l)
	if -1 < l {
		e3 = l
		goto mN
	}
	if base.F64_gt(je, float64(0)) != 0 {
		goto mO
	}
	t7 = 0
mP:
	e3 = t7
mN:
	if 2147483646 < uint32(e3) {
		goto cv
	}
	if base.F64_ne(je, base.F64_convert_i32_u(e3)) != 0 {
		goto cv
	}
	NE = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(NE)
	vL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = vL
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = vL
	Ov = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Ov
	Fn2059(m, t6, e3, b+16)
	a = m.M
	goto a
jx:
	IJ = 0
	eI = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = eI + 1
	if 65535 < eI {
		goto av
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 2
	if 0 < o {
		goto mQ
	}
	dj = float64(0)
mR:
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = dj
	wx = float64(0)
	if base.F64_gt(dj, wx)|base.F64_lt(dj, wx) != 0 {
		p = eI
		fq = dj
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 2
	if k != -1 {
		goto mS
	}
	jc = float64(0)
mT:
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = jc
	p = eI
	fq = jc
	goto W
jB:
	II = 0
	h5 = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = h5 + 1
	if h5 < 65536 {
		p = h5
		fq = float64(0)
		goto W
	}
	goto av
d:
	r = bh
	goto c
jz:
	HS = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if HS != 0 {
		goto mU
	}
	r = 65535
	goto c
jy:
	HR = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if 65535 < HR {
		goto mV
	}
	qn = 1
mW:
	r = qn
	goto c
mV:
	qn = 2
	goto mW
mU:
	PZ = *(*float64)(unsafe.Add(a, _consts[59]))
	HT = *(*int32)(unsafe.Add(a, uint32(q)+4))
	HU = *(*int32)(unsafe.Add(a, uint32(eF+base.I32_trunc_sat_f64_u(PZ)+HT<<3)))
	if 65535 < HU {
		goto mX
	}
	qo = 1
mY:
	r = qo
	goto c
mX:
	qo = 2
	goto mY
jA:
	if eG&253 == 5 {
		r = 0
		goto c
	}
	switch eG + -6 {
	case 0, 3:
		goto mZ
	default:
		bh = 0
		goto d
	case 2:
		goto m0
	case 4:
	}
	qx = 0
	qy = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if qy == qx {
		bh = qx
		goto d
	}
	HX = *(*int32)(unsafe.Add(a, uint32(q)+12))
	HY = Fn908(m, HX)
	a = m.M
	qz = HY * qy
	qA = 65535
	if qz < qA {
		goto m1
	}
	qB = qA
m2:
	bh = qB
	goto d
mZ:
	qs = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if qs == -1 {
		bh = 0
		goto d
	}
	hU = qs
	qt = 0
m3:
	HW = Fn908(m, hU)
	a = m.M
	qu = HW + qt
	qv = 65535
	if qu < qv {
		goto m4
	}
	hV = qv
m5:
	P1 = *(*float64)(unsafe.Add(a, _consts[58]))
	qw = *(*int32)(unsafe.Add(a, uint32(eF+hU*24+base.I32_trunc_sat_f64_u(P1))+16))
	if qw != -1 {
		hU = qw
		qt = hV
		goto m3
	}
	bh = hV
	goto d
m0:
	qp = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if qp == -1 {
		goto cw
	}
	hS = qp
	hT = 65535
m6:
	qq = Fn908(m, hS)
	a = m.M
	if qq < hT {
		goto m7
	}
	eH = hT
m8:
	P0 = *(*float64)(unsafe.Add(a, _consts[58]))
	qr = *(*int32)(unsafe.Add(a, uint32(eF+hS*24+base.I32_trunc_sat_f64_u(P0))+16))
	if qr != -1 {
		hS = qr
		hT = eH
		goto m6
	}
	if eH == 65535 {
		goto cw
	}
	di = base.F64_convert_i32_s(eH)
m9:
	if base.F64_gt(di, float64(-2.147483649e+09)) == 0 {
		goto cx
	}
	if base.F64_lt(di, float64(2.147483648e+09)) == 0 {
		goto cx
	}
	r = base.I32_trunc_sat_f64_s(di)
	goto c
cw:
	di = float64(0)
	goto m9
m7:
	eH = qq
	goto m8
cx:
	HV = Fn1972(m, di)
	a = m.M
	r = HV
	goto c
m4:
	hV = qu
	goto m5
m1:
	qB = qz
	goto m2
jC:
	qM = b + 848
	Ih = 0
	Ii = m.G0
	qN = 64
	f = Ii - qN
	m.G0 = f
	P6 = *(*float64)(unsafe.Add(a, _consts[65]))
	Ij = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = base.F64_convert_i32_s(Ij)
	fe = 1
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = fe
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = fe
	Oe = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = Oe
	hZ = f + 48
	qO = base.I32_trunc_sat_f64_u(P6)
	Fn2067(m, hZ, qO, f+16)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = base.F64_convert_i32_s(l)
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = fe
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = fe
	Of = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f))) = Of
	Fn2067(m, hZ, qO, f)
	a = m.M
	qP = 4
	Fn852(m, hZ, qP)
	a = m.M
	Ik = *(*int32)(unsafe.Add(a, _consts[0]))
	P7 = *(*float64)(unsafe.Add(a, _consts[60]))
	Il = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(Ik+base.I32_trunc_sat_f64_u(P7)+Il))) = Ih
	vc = 0
	*(*int64)(unsafe.Add(a, uint32(qM))) = vc
	*(*int64)(unsafe.Add(a, uint32(qM)+8)) = vc
	Im = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[61])) = Im + qP
	m.G0 = f + qN
	qQ = b + 848
	In = 0
	Io = *(*int32)(unsafe.Add(a, _consts[61]))
	h0 = 4
	Ip = m.G0
	qR = 16
	h1 = Ip - qR
	m.G0 = h1
	Fn852(m, h1, h0)
	a = m.M
	Iq = *(*int32)(unsafe.Add(a, _consts[0]))
	P8 = *(*float64)(unsafe.Add(a, _consts[60]))
	Ir = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(Iq+base.I32_trunc_sat_f64_u(P8)+Ir))) = Io + h0
	vd = 0
	*(*int64)(unsafe.Add(a, uint32(qQ))) = vd
	*(*int64)(unsafe.Add(a, uint32(qQ)+8)) = vd
	Is = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[61])) = Is + h0
	m.G0 = h1 + qR
	goto bO
mQ:
	dj = float64(1)
	goto mR
mS:
	jc = float64(1)
	goto mT
bT:
	if base.F64_lt(bH, float64(0)) != 0 {
		goto na
	}
	q5 = 2147483647
nb:
	if base.F64_ne(bH, bH) != 0 {
		goto nc
	}
	q6 = q5
nd:
	ag = q6
	goto kj
na:
	q5 = -2147483648
	goto nb
nc:
	q6 = 0
	goto nd
kk:
	Fn1184(m, b+784, ag)
	a = m.M
	KD = m.ExcPending
	if KD != 0 {
		goto b
	}
	if et == 0 {
		goto ne
	}
	sh = b + 848
	KE = 13
	KF = 0
	KG = m.G0
	si = 16
	iv = KG - si
	m.G0 = iv
	sj = 1
	Fn852(m, iv, sj)
	a = m.M
	KH = *(*int32)(unsafe.Add(a, _consts[0]))
	Qn = *(*float64)(unsafe.Add(a, _consts[60]))
	KI = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*uint8)(unsafe.Add(a, uint32(KH+base.I32_trunc_sat_f64_u(Qn)+KI))) = uint8(KE)
	vs = 0
	*(*int64)(unsafe.Add(a, uint32(sh))) = vs
	*(*int64)(unsafe.Add(a, uint32(sh)+8)) = vs
	KJ = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[61])) = KJ + sj
	m.G0 = iv + si
	sk = b + 848
	KK = 0
	KL = m.G0
	sl = 16
	iw = KL - sl
	m.G0 = iw
	sm = 2
	Fn852(m, iw, sm)
	a = m.M
	vt = 0
	*(*int64)(unsafe.Add(a, uint32(sk))) = vt
	*(*int64)(unsafe.Add(a, uint32(sk)+8)) = vt
	sn = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[61])) = sn + sm
	KM = *(*int32)(unsafe.Add(a, _consts[0]))
	Qo = *(*float64)(unsafe.Add(a, _consts[60]))
	*(*uint16)(unsafe.Add(a, uint32(sn+(KM+base.I32_trunc_sat_f64_u(Qo))))) = uint16(p)
	m.G0 = iw + sl
	so = b + 848
	KN = 0
	KO = *(*int32)(unsafe.Add(a, _consts[61]))
	KP = m.G0
	sp = 16
	ix = KP - sp
	m.G0 = ix
	sq = 4
	Fn852(m, ix, sq)
	a = m.M
	KQ = *(*int32)(unsafe.Add(a, _consts[0]))
	Qp = *(*float64)(unsafe.Add(a, _consts[60]))
	KR = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(KQ+base.I32_trunc_sat_f64_u(Qp)+KR))) = KO + 8
	vu = 0
	*(*int64)(unsafe.Add(a, uint32(so))) = vu
	*(*int64)(unsafe.Add(a, uint32(so)+8)) = vu
	KS = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[61])) = KS + sq
	m.G0 = ix + sp
	sr = b + 848
	KT = 0
	KU = m.G0
	ss = 64
	g = KU - ss
	m.G0 = g
	Qq = *(*float64)(unsafe.Add(a, _consts[65]))
	KV = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = base.F64_convert_i32_s(KV)
	fh = 1
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = fh
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = fh
	On = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = On
	iy = g + 48
	st = base.I32_trunc_sat_f64_u(Qq)
	Fn2067(m, iy, st, g+16)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = base.F64_convert_i32_s(l)
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = fh
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = fh
	Oo = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g))) = Oo
	Fn2067(m, iy, st, g)
	a = m.M
	su = 4
	Fn852(m, iy, su)
	a = m.M
	KW = *(*int32)(unsafe.Add(a, _consts[0]))
	Qr = *(*float64)(unsafe.Add(a, _consts[60]))
	KX = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(KW+base.I32_trunc_sat_f64_u(Qr)+KX))) = KT
	vv = 0
	*(*int64)(unsafe.Add(a, uint32(sr))) = vv
	*(*int64)(unsafe.Add(a, uint32(sr)+8)) = vv
	KY = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[61])) = KY + su
	m.G0 = g + ss
	goto cc
bU:
	IO = Fn1972(m, dk)
	a = m.M
	q9 = IO
	goto ko
km:
	dk = base.F64_convert_i32_s(h6)
	goto kn
kq:
	ra = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ah+7)>>3))+uint32(_consts[67]))))
	eJ = int32(*(*uint16)(unsafe.Add(a, uint32(ra<<1)+uint32(_consts[2]))))
	h7 = ra * 12
	bi = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[3])))
	IQ = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[4])))
	if uint32(IQ) <= uint32(bi) {
		goto nf
	}
	*(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[3]))) = bi + eJ
	IR = 0
	IS = *(*int32)(unsafe.Add(a, _consts[5]))
	IT = 254
	*(*uint8)(unsafe.Add(a, uint32(IS+int32(uint32(bi)>>4)))) = uint8(IT)
	if eJ == IR {
		cq = bi
		goto X
	}
	IU = 0
	IV = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, IV+bi, IU, eJ)
	cq = bi
	goto X
nf:
	IW = Fn1985(m, eJ, 0)
	a = m.M
	cq = IW
	goto X
kr:
	h8 = cq
	goto ks
bW:
	I2 = Fn1972(m, dl)
	a = m.M
	rh = I2
	goto kw
ku:
	dl = base.F64_convert_i32_s(h9)
	goto kv
ky:
	ri = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ai+7)>>3))+uint32(_consts[67]))))
	eK = int32(*(*uint16)(unsafe.Add(a, uint32(ri<<1)+uint32(_consts[2]))))
	ia = ri * 12
	bj = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[3])))
	I4 = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[4])))
	if uint32(I4) <= uint32(bj) {
		goto ng
	}
	*(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[3]))) = bj + eK
	I5 = 0
	I6 = *(*int32)(unsafe.Add(a, _consts[5]))
	I7 = 254
	*(*uint8)(unsafe.Add(a, uint32(I6+int32(uint32(bj)>>4)))) = uint8(I7)
	if eK == I5 {
		cr = bj
		goto Y
	}
	I8 = 0
	I9 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, I9+bj, I8, eK)
	cr = bj
	goto Y
ng:
	Ja = Fn1985(m, eK, 0)
	a = m.M
	cr = Ja
	goto Y
kz:
	ib = cr
	goto kA
kC:
	ro = -1
	goto kD
bY:
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = jd
	Jf = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_s(Jf)
	ff = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ff
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ff
	Oh = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Oh
	Oi = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Oi
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ff
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ff
	Oj = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Oj
	Ok = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Ok
	Fn650(m, b+832, b+192, b+176, b+160)
	a = m.M
	Jg = m.ExcPending
	if Jg != 0 {
		goto b
	}
	goto kE
bZ:
	Jj = Fn1972(m, dm)
	a = m.M
	rr = Jj
	goto kI
kG:
	dm = base.F64_convert_i32_s(ic)
	goto kH
kK:
	rs = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aj+7)>>3))+uint32(_consts[67]))))
	eM = int32(*(*uint16)(unsafe.Add(a, uint32(rs<<1)+uint32(_consts[2]))))
	id = rs * 12
	bk = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[3])))
	Jl = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[4])))
	if uint32(Jl) <= uint32(bk) {
		goto nh
	}
	*(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[3]))) = bk + eM
	Jm = 0
	Jn = *(*int32)(unsafe.Add(a, _consts[5]))
	Jo = 254
	*(*uint8)(unsafe.Add(a, uint32(Jn+int32(uint32(bk)>>4)))) = uint8(Jo)
	if eM == Jm {
		cs = bk
		goto Z
	}
	Jp = 0
	Jq = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, Jq+bk, Jp, eM)
	cs = bk
	goto Z
nh:
	Jr = Fn1985(m, eM, 0)
	a = m.M
	cs = Jr
	goto Z
kL:
	ie = cs
	goto kM
b1:
	Jx = Fn1972(m, dn)
	a = m.M
	rz = Jx
	goto kQ
kO:
	dn = base.F64_convert_i32_s(ig)
	goto kP
kS:
	rA = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ak+7)>>3))+uint32(_consts[67]))))
	eN = int32(*(*uint16)(unsafe.Add(a, uint32(rA<<1)+uint32(_consts[2]))))
	ih = rA * 12
	bl = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[3])))
	Jz = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[4])))
	if uint32(Jz) <= uint32(bl) {
		goto ni
	}
	*(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[3]))) = bl + eN
	JA = 0
	JB = *(*int32)(unsafe.Add(a, _consts[5]))
	JC = 254
	*(*uint8)(unsafe.Add(a, uint32(JB+int32(uint32(bl)>>4)))) = uint8(JC)
	if eN == JA {
		ct = bl
		goto aa
	}
	JD = 0
	JE = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, JE+bl, JD, eN)
	ct = bl
	goto aa
ni:
	JF = Fn1985(m, eN, 0)
	a = m.M
	ct = JF
	goto aa
kT:
	ii = ct
	goto kU
b3:
	JK = Fn1972(m, do)
	a = m.M
	rH = JK
	goto kY
kW:
	do = base.F64_convert_i32_s(ij)
	goto kX
k0:
	rI = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(al+7)>>3))+uint32(_consts[67]))))
	eO = int32(*(*uint16)(unsafe.Add(a, uint32(rI<<1)+uint32(_consts[2]))))
	ik = rI * 12
	bm = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[3])))
	JM = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[4])))
	if uint32(JM) <= uint32(bm) {
		goto nj
	}
	*(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[3]))) = bm + eO
	JN = 0
	JO = *(*int32)(unsafe.Add(a, _consts[5]))
	JP = 254
	*(*uint8)(unsafe.Add(a, uint32(JO+int32(uint32(bm)>>4)))) = uint8(JP)
	if eO == JN {
		cu = bm
		goto ab
	}
	JQ = 0
	JR = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, JR+bm, JQ, eO)
	cu = bm
	goto ab
nj:
	JS = Fn1985(m, eO, 0)
	a = m.M
	cu = JS
	goto ab
k1:
	il = cu
	goto k2
b5:
	JY = Fn1972(m, dp)
	a = m.M
	rQ = JY
	goto k6
k4:
	dp = base.F64_convert_i32_s(im)
	goto k5
k8:
	rR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(am+7)>>3))+uint32(_consts[67]))))
	eP = int32(*(*uint16)(unsafe.Add(a, uint32(rR<<1)+uint32(_consts[2]))))
	in = rR * 12
	bn = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[3])))
	J0 = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[4])))
	if uint32(J0) <= uint32(bn) {
		goto nk
	}
	*(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[3]))) = bn + eP
	J1 = 0
	J2 = *(*int32)(unsafe.Add(a, _consts[5]))
	J3 = 254
	*(*uint8)(unsafe.Add(a, uint32(J2+int32(uint32(bn)>>4)))) = uint8(J3)
	if eP == J1 {
		cv = bn
		goto ac
	}
	J4 = 0
	J5 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, J5+bn, J4, eP)
	cv = bn
	goto ac
nk:
	J6 = Fn1985(m, eP, 0)
	a = m.M
	cv = J6
	goto ac
k9:
	io = cv
	goto la
lb:
	rX = o
	goto lc
b7:
	if base.F64_lt(aA, float64(0)) != 0 {
		goto nl
	}
	rY = 2147483647
nm:
	if base.F64_ne(aA, aA) != 0 {
		goto nn
	}
	rZ = rY
no:
	r0 = rZ
	goto lh
ld:
	wF = wE
	goto le
lf:
	aA = wE
	goto lg
nl:
	rY = -2147483648
	goto nm
nn:
	rZ = 0
	goto no
b8:
	Kc = Fn1972(m, dq)
	a = m.M
	r3 = Kc
	goto ll
lj:
	dq = base.F64_convert_i32_s(ip)
	goto lk
ln:
	r4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(an+7)>>3))+uint32(_consts[67]))))
	eQ = int32(*(*uint16)(unsafe.Add(a, uint32(r4<<1)+uint32(_consts[2]))))
	iq = r4 * 12
	bo = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[3])))
	Ke = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[4])))
	if uint32(Ke) <= uint32(bo) {
		goto np
	}
	*(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[3]))) = bo + eQ
	Kf = 0
	Kg = *(*int32)(unsafe.Add(a, _consts[5]))
	Kh = 254
	*(*uint8)(unsafe.Add(a, uint32(Kg+int32(uint32(bo)>>4)))) = uint8(Kh)
	if eQ == Kf {
		cw = bo
		goto ad
	}
	Ki = 0
	Kj = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, Kj+bo, Ki, eQ)
	cw = bo
	goto ad
np:
	Kk = Fn1985(m, eQ, 0)
	a = m.M
	cw = Kk
	goto ad
lo:
	ir = cw
	goto lp
ca:
	Kp = Fn1972(m, dr)
	a = m.M
	sc = Kp
	goto lt
lr:
	dr = base.F64_convert_i32_s(is)
	goto ls
lv:
	sd = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ao+7)>>3))+uint32(_consts[67]))))
	eS = int32(*(*uint16)(unsafe.Add(a, uint32(sd<<1)+uint32(_consts[2]))))
	it = sd * 12
	bp = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[3])))
	Kr = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[4])))
	if uint32(Kr) <= uint32(bp) {
		goto nq
	}
	*(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[3]))) = bp + eS
	Ks = 0
	Kt = *(*int32)(unsafe.Add(a, _consts[5]))
	Ku = 254
	*(*uint8)(unsafe.Add(a, uint32(Kt+int32(uint32(bp)>>4)))) = uint8(Ku)
	if eS == Ks {
		cx = bp
		goto ae
	}
	Kv = 0
	Kw = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, Kw+bp, Kv, eS)
	cx = bp
	goto ae
nq:
	Kx = Fn1985(m, eS, 0)
	a = m.M
	cx = Kx
	goto ae
lw:
	iu = cx
	goto lx
ne:
	sv = b + 848
	KZ = 31
	K0 = 0
	K1 = m.G0
	sw = 16
	iz = K1 - sw
	m.G0 = iz
	sx = 1
	Fn852(m, iz, sx)
	a = m.M
	K2 = *(*int32)(unsafe.Add(a, _consts[0]))
	Qs = *(*float64)(unsafe.Add(a, _consts[60]))
	K3 = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*uint8)(unsafe.Add(a, uint32(K2+base.I32_trunc_sat_f64_u(Qs)+K3))) = uint8(KZ)
	vw = 0
	*(*int64)(unsafe.Add(a, uint32(sv))) = vw
	*(*int64)(unsafe.Add(a, uint32(sv)+8)) = vw
	K4 = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[61])) = K4 + sx
	m.G0 = iz + sw
	sy = b + 848
	K5 = 0
	K6 = m.G0
	sz = 16
	iA = K6 - sz
	m.G0 = iA
	sA = 2
	Fn852(m, iA, sA)
	a = m.M
	vx = 0
	*(*int64)(unsafe.Add(a, uint32(sy))) = vx
	*(*int64)(unsafe.Add(a, uint32(sy)+8)) = vx
	sB = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[61])) = sB + sA
	K7 = *(*int32)(unsafe.Add(a, _consts[0]))
	Qt = *(*float64)(unsafe.Add(a, _consts[60]))
	*(*uint16)(unsafe.Add(a, uint32(sB+(K7+base.I32_trunc_sat_f64_u(Qt))))) = uint16(p)
	m.G0 = iA + sz
	sC = b + 848
	K8 = 0
	K9 = m.G0
	sD = 64
	h = K9 - sD
	m.G0 = h
	Qu = *(*float64)(unsafe.Add(a, _consts[65]))
	La = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = base.F64_convert_i32_s(La)
	fi = 1
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = fi
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = fi
	Op = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = Op
	iB = h + 48
	sE = base.I32_trunc_sat_f64_u(Qu)
	Fn2067(m, iB, sE, h+16)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = base.F64_convert_i32_s(l)
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = fi
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = fi
	Oq = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(h))) = Oq
	Fn2067(m, iB, sE, h)
	a = m.M
	sF = 4
	Fn852(m, iB, sF)
	a = m.M
	Lb = *(*int32)(unsafe.Add(a, _consts[0]))
	Qv = *(*float64)(unsafe.Add(a, _consts[60]))
	Lc = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(Lb+base.I32_trunc_sat_f64_u(Qv)+Lc))) = K8
	vy = 0
	*(*int64)(unsafe.Add(a, uint32(sC))) = vy
	*(*int64)(unsafe.Add(a, uint32(sC)+8)) = vy
	Ld = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[61])) = Ld + sF
	m.G0 = h + sD
	goto cc
cd:
	Lg = Fn1972(m, ds)
	a = m.M
	sI = Lg
	goto lC
lA:
	ds = base.F64_convert_i32_s(iC)
	goto lB
lE:
	sJ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ap+7)>>3))+uint32(_consts[67]))))
	eT = int32(*(*uint16)(unsafe.Add(a, uint32(sJ<<1)+uint32(_consts[2]))))
	iD = sJ * 12
	bq = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[3])))
	Li = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[4])))
	if uint32(Li) <= uint32(bq) {
		goto nr
	}
	*(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[3]))) = bq + eT
	Lj = 0
	Lk = *(*int32)(unsafe.Add(a, _consts[5]))
	Ll = 254
	*(*uint8)(unsafe.Add(a, uint32(Lk+int32(uint32(bq)>>4)))) = uint8(Ll)
	if eT == Lj {
		cy = bq
		goto af
	}
	Lm = 0
	Ln = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, Ln+bq, Lm, eT)
	cy = bq
	goto af
nr:
	Lo = Fn1985(m, eT, 0)
	a = m.M
	cy = Lo
	goto af
lF:
	iE = cy
	goto lG
cf:
	Lu = Fn1972(m, dt)
	a = m.M
	sQ = Lu
	goto lK
lI:
	dt = base.F64_convert_i32_s(iF)
	goto lJ
lM:
	sR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aq+7)>>3))+uint32(_consts[67]))))
	eU = int32(*(*uint16)(unsafe.Add(a, uint32(sR<<1)+uint32(_consts[2]))))
	iG = sR * 12
	br = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[3])))
	Lw = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[4])))
	if uint32(Lw) <= uint32(br) {
		goto ns
	}
	*(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[3]))) = br + eU
	Lx = 0
	Ly = *(*int32)(unsafe.Add(a, _consts[5]))
	Lz = 254
	*(*uint8)(unsafe.Add(a, uint32(Ly+int32(uint32(br)>>4)))) = uint8(Lz)
	if eU == Lx {
		cz = br
		goto ag
	}
	LA = 0
	LB = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, LB+br, LA, eU)
	cz = br
	goto ag
ns:
	LC = Fn1985(m, eU, 0)
	a = m.M
	cz = LC
	goto ag
lN:
	iH = cz
	goto lO
ch:
	LH = Fn1972(m, du)
	a = m.M
	sZ = LH
	goto lS
lQ:
	du = base.F64_convert_i32_s(iI)
	goto lR
lU:
	s0 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ar+7)>>3))+uint32(_consts[67]))))
	eV = int32(*(*uint16)(unsafe.Add(a, uint32(s0<<1)+uint32(_consts[2]))))
	iJ = s0 * 12
	bs = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[3])))
	LJ = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[4])))
	if uint32(LJ) <= uint32(bs) {
		goto nt
	}
	*(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[3]))) = bs + eV
	LK = 0
	LL = *(*int32)(unsafe.Add(a, _consts[5]))
	LM = 254
	*(*uint8)(unsafe.Add(a, uint32(LL+int32(uint32(bs)>>4)))) = uint8(LM)
	if eV == LK {
		cA = bs
		goto ah
	}
	LN = 0
	LO = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, LO+bs, LN, eV)
	cA = bs
	goto ah
nt:
	LP = Fn1985(m, eV, 0)
	a = m.M
	cA = LP
	goto ah
lV:
	iK = cA
	goto lW
lX:
	tU = b + 848
	Np = 14
	Nq = 0
	Nr = m.G0
	tV = 16
	i3 = Nr - tV
	m.G0 = i3
	tW = 1
	Fn852(m, i3, tW)
	a = m.M
	Ns = *(*int32)(unsafe.Add(a, _consts[0]))
	QG = *(*float64)(unsafe.Add(a, _consts[60]))
	Nt = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*uint8)(unsafe.Add(a, uint32(Ns+base.I32_trunc_sat_f64_u(QG)+Nt))) = uint8(Np)
	vI = 0
	*(*int64)(unsafe.Add(a, uint32(tU))) = vI
	*(*int64)(unsafe.Add(a, uint32(tU)+8)) = vI
	Nu = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[61])) = Nu + tW
	m.G0 = i3 + tV
	tX = b + 848
	Nv = 0
	Nw = m.G0
	tY = 16
	i4 = Nw - tY
	m.G0 = i4
	tZ = 2
	Fn852(m, i4, tZ)
	a = m.M
	vJ = 0
	*(*int64)(unsafe.Add(a, uint32(tX))) = vJ
	*(*int64)(unsafe.Add(a, uint32(tX)+8)) = vJ
	t0 = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[61])) = t0 + tZ
	Nx = *(*int32)(unsafe.Add(a, _consts[0]))
	QH = *(*float64)(unsafe.Add(a, _consts[60]))
	*(*uint16)(unsafe.Add(a, uint32(t0+(Nx+base.I32_trunc_sat_f64_u(QH))))) = uint16(p)
	m.G0 = i4 + tY
	t1 = b + 848
	if k == 1 {
		goto nu
	}
	t2 = ag
nv:
	Ny = 0
	Nz = m.G0
	t3 = 64
	i = Nz - t3
	m.G0 = i
	QI = *(*float64)(unsafe.Add(a, _consts[65]))
	NA = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = base.F64_convert_i32_s(NA)
	fk = 1
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = fk
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = fk
	Ot = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = Ot
	i5 = i + 48
	t4 = base.I32_trunc_sat_f64_u(QI)
	Fn2067(m, i5, t4, i+16)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = base.F64_convert_i32_s(t2)
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = fk
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = fk
	Ou = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(i))) = Ou
	Fn2067(m, i5, t4, i)
	a = m.M
	t5 = 4
	Fn852(m, i5, t5)
	a = m.M
	NB = *(*int32)(unsafe.Add(a, _consts[0]))
	QJ = *(*float64)(unsafe.Add(a, _consts[60]))
	NC = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(NB+base.I32_trunc_sat_f64_u(QJ)+NC))) = Ny
	vK = 0
	*(*int64)(unsafe.Add(a, uint32(t1))) = vK
	*(*int64)(unsafe.Add(a, uint32(t1)+8)) = vK
	ND = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[61])) = ND + t5
	m.G0 = i + t3
	goto mM
cj:
	LX = Fn1972(m, dv)
	a = m.M
	s7 = LX
	goto l1
lZ:
	dv = base.F64_convert_i32_s(iL)
	goto l0
l3:
	s8 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(as+7)>>3))+uint32(_consts[67]))))
	eW = int32(*(*uint16)(unsafe.Add(a, uint32(s8<<1)+uint32(_consts[2]))))
	iM = s8 * 12
	bt = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[3])))
	LZ = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[4])))
	if uint32(LZ) <= uint32(bt) {
		goto nw
	}
	*(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[3]))) = bt + eW
	L0 = 0
	L4 = *(*int32)(unsafe.Add(a, _consts[5]))
	Ma = 254
	*(*uint8)(unsafe.Add(a, uint32(L4+int32(uint32(bt)>>4)))) = uint8(Ma)
	if eW == L0 {
		cB = bt
		goto ai
	}
	Mb = 0
	Mc = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, Mc+bt, Mb, eW)
	cB = bt
	goto ai
nw:
	Md = Fn1985(m, eW, 0)
	a = m.M
	cB = Md
	goto ai
l4:
	iN = cB
	goto l5
cl:
	Mj = Fn1972(m, dw)
	a = m.M
	tf = Mj
	goto l9
l7:
	dw = base.F64_convert_i32_s(iO)
	goto l8
mb:
	tg = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(at+7)>>3))+uint32(_consts[67]))))
	eX = int32(*(*uint16)(unsafe.Add(a, uint32(tg<<1)+uint32(_consts[2]))))
	iP = tg * 12
	bu = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[3])))
	Ml = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[4])))
	if uint32(Ml) <= uint32(bu) {
		goto nx
	}
	*(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[3]))) = bu + eX
	Mm = 0
	Mn = *(*int32)(unsafe.Add(a, _consts[5]))
	Mo = 254
	*(*uint8)(unsafe.Add(a, uint32(Mn+int32(uint32(bu)>>4)))) = uint8(Mo)
	if eX == Mm {
		cC = bu
		goto aj
	}
	Mp = 0
	Mq = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, Mq+bu, Mp, eX)
	cC = bu
	goto aj
nx:
	Mr = Fn1985(m, eX, 0)
	a = m.M
	cC = Mr
	goto aj
mc:
	iQ = cC
	goto md
cn:
	Mw = Fn1972(m, dx)
	a = m.M
	tn = Mw
	goto mh
mf:
	dx = base.F64_convert_i32_s(iR)
	goto mg
mj:
	to = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(au+7)>>3))+uint32(_consts[67]))))
	eY = int32(*(*uint16)(unsafe.Add(a, uint32(to<<1)+uint32(_consts[2]))))
	iS = to * 12
	bv = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[3])))
	My = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[4])))
	if uint32(My) <= uint32(bv) {
		goto ny
	}
	*(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[3]))) = bv + eY
	Mz = 0
	MA = *(*int32)(unsafe.Add(a, _consts[5]))
	MB = 254
	*(*uint8)(unsafe.Add(a, uint32(MA+int32(uint32(bv)>>4)))) = uint8(MB)
	if eY == Mz {
		cD = bv
		goto ak
	}
	MC = 0
	MD = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, MD+bv, MC, eY)
	cD = bv
	goto ak
ny:
	ME = Fn1985(m, eY, 0)
	a = m.M
	cD = ME
	goto ak
mk:
	iT = cD
	goto ml
cp:
	MK = Fn1972(m, dy)
	a = m.M
	tv = MK
	goto mp
mn:
	dy = base.F64_convert_i32_s(iU)
	goto mo
mr:
	tw = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(av+7)>>3))+uint32(_consts[67]))))
	eZ = int32(*(*uint16)(unsafe.Add(a, uint32(tw<<1)+uint32(_consts[2]))))
	iV = tw * 12
	bw = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[3])))
	MM = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[4])))
	if uint32(MM) <= uint32(bw) {
		goto nz
	}
	*(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[3]))) = bw + eZ
	MN = 0
	MO = *(*int32)(unsafe.Add(a, _consts[5]))
	MP = 254
	*(*uint8)(unsafe.Add(a, uint32(MO+int32(uint32(bw)>>4)))) = uint8(MP)
	if eZ == MN {
		cE = bw
		goto al
	}
	MQ = 0
	MR = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, MR+bw, MQ, eZ)
	cE = bw
	goto al
nz:
	MS = Fn1985(m, eZ, 0)
	a = m.M
	cE = MS
	goto al
ms:
	iW = cE
	goto mt
cr:
	MX = Fn1972(m, dz)
	a = m.M
	tE = MX
	goto mx
mv:
	dz = base.F64_convert_i32_s(iX)
	goto mw
mz:
	tF = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aw+7)>>3))+uint32(_consts[67]))))
	e0 = int32(*(*uint16)(unsafe.Add(a, uint32(tF<<1)+uint32(_consts[2]))))
	iY = tF * 12
	bx = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[3])))
	MZ = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[4])))
	if uint32(MZ) <= uint32(bx) {
		goto nA
	}
	*(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[3]))) = bx + e0
	M0 = 0
	M1 = *(*int32)(unsafe.Add(a, _consts[5]))
	M2 = 254
	*(*uint8)(unsafe.Add(a, uint32(M1+int32(uint32(bx)>>4)))) = uint8(M2)
	if e0 == M0 {
		cF = bx
		goto am
	}
	M3 = 0
	M4 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, M4+bx, M3, e0)
	cF = bx
	goto am
nA:
	M5 = Fn1985(m, e0, 0)
	a = m.M
	cF = M5
	goto am
mA:
	iZ = cF
	goto mB
mC:
	tL = o
	goto mD
ct:
	Nb = Fn1972(m, dA)
	a = m.M
	tP = Nb
	goto mH
mF:
	dA = base.F64_convert_i32_s(i0)
	goto mG
mJ:
	tQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ax+7)>>3))+uint32(_consts[67]))))
	e2 = int32(*(*uint16)(unsafe.Add(a, uint32(tQ<<1)+uint32(_consts[2]))))
	i1 = tQ * 12
	by = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[3])))
	Nd = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[4])))
	if uint32(Nd) <= uint32(by) {
		goto nB
	}
	*(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[3]))) = by + e2
	Ne = 0
	Nf = *(*int32)(unsafe.Add(a, _consts[5]))
	Ng = 254
	*(*uint8)(unsafe.Add(a, uint32(Nf+int32(uint32(by)>>4)))) = uint8(Ng)
	if e2 == Ne {
		cG = by
		goto an
	}
	Nh = 0
	Ni = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, Ni+by, Nh, e2)
	cG = by
	goto an
nB:
	Nj = Fn1985(m, e2, 0)
	a = m.M
	cG = Nj
	goto an
mK:
	i2 = cG
	goto mL
nu:
	t2 = l
	goto nv
mO:
	t7 = -1
	goto mP
cv:
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = je
	NF = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_s(NF)
	fl = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fl
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = fl
	Ow = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Ow
	Ox = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Ox
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fl
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fl
	Oy = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Oy
	Oz = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Oz
	Fn650(m, b+832, b+64, b+48, b+32)
	a = m.M
	NG = m.ExcPending
	if NG != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn1000(m *base.Module) int32 {
	b := m.M
	var cz, cA, a, cB, cC, v, cD, j, w, x, cE, y, cF, k, z, A int32
	var cG, cH, cI, cJ, B, C, D, l, h, cK, cL, cM, g, n, E, F int32
	var G, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1 int32
	var c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh int32
	var di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx int32
	var dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN int32
	var dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3 int32
	var d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej int32
	var ek, el, em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez int32
	var eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP int32
	var eQ, eR, eS, eT, eU, H, eV, o, I, J, eW, K, eX, p, L, N int32
	var eY, eZ, e0, e1, e2, e3 int32
	var c, d, e, f float64
	var O, P, Q, R, S, q, T, U, V, W, X, r, Y, Z, aa, e4 int64
	var e5, e6, ab, s, ac, ad, ae, af, ag, ah, e7, e8, ai, aj, ak, al int64
	var e9, fa, am, an, i, fb, fc, ao, ap, fd, fe, ff, fg, aq, ar, fh int64
	var fi, fj, fk, as, at, au, av, fl, fm, fn, fo, fp, aw, ax, fq, fr int64
	var fs, ft, ay, az, fu, fv, fw, fx, aA, aB, fy, fz, fA, fB, aC, aD int64
	var fC, fD, fE, fF, aE, aF, fG, fH, fI, fJ, aG, aH, fK, fL, fM, fN int64
	var aI, aJ, fO, fP, fQ, fR, aK, aL, fS, fT, fU, fV, aM, aN, fW, fX int64
	var fY, fZ, aO, aP, aQ, aR, f0, f1, f2, f3, f4, aS, aT, f5, f6, f7 int64
	var f8, aU, aV, aW, aX, f9, ga, aY, aZ, a0, a1, gb, gc, a2, a3, a4 int64
	var a5, gd, ge, gf, gg, gh, a6, a7, gi, gj, gk, gl, a8, a9, gm, gn int64
	var gp, gq, ba, bb, gr, gs, gt, gu, bc, bd, be, bf, gv, gw, bg, bh int64
	var gx, gy, gz, gA, bi, bj, bk, bl, gB, gC, bm, bn, bo, bp, gD, gE int64
	var bq, br, gF, gG, gH, gI, bs, bt, bu, bv, gJ, gK, bw, bx, by, bz int64
	var gL, gM, bA, bB, bC, bD, gN, gO, bE, bF, bG, bH, gP, gQ, bI, bJ int64
	var bK, bL, gR, gS, bM, bN, bO, bP, gT, gU, gV, gW, bQ, bR, gX, gY int64
	var gZ, g0, bS, bT, g1, g2, g3, g4, bU, bV, g5, g6, g7, g8, bW, bX int64
	var g9, ha, hb, hc, bY, bZ, hd, he, hf, hg, b0, b1, b2, b3, hh, hi int64
	var b4, b5, b6, b7, hj, hk, b8, b9, ca, cb, hl, hm, hn, ho, hp, cc int64
	var cd, hq, hr, hs, ht, ce, cf, cg, ch, hu, hv, hw, hx, hy, ci, cj int64
	var hz, hA, hB, hC, ck, hD, hE, hF, hG, hH, cl, hI, hJ, hK, hL, hM int64
	var cm, cn, co, cp, cq, t, cr, cs, ct, cu, cv, u, cw, cx, cy, hN int64
	var hO, hP, hQ, hR int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cG, cS, cW, c6, da, de, di, dm, dq, du, dy, dQ, dU, dZ, d5, eh
	_, _, _, _, _, _, _ = el, ep, et, ex, eY, e1, e2
	cz = 0
	cA = m.G0
	a = cA - 4016
	m.G0 = a
	cB = *(*int32)(unsafe.Add(b, _consts[69]))
	if cB == cz {
		goto o
	}
	c = *(*float64)(unsafe.Add(b, _consts[30]))
	O = *(*int64)(unsafe.Add(b, _consts[29]))
	P = O + -1
	if 3 < uint64(P) {
		goto b
	}
	switch base.I32_wrap_i64(P) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto p
	}
	Q = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(Q) {
		goto q
	}
	R = Q
r:
	q = R
f:
	d = *(*float64)(unsafe.Add(b, _consts[71]))
	T = *(*int64)(unsafe.Add(b, _consts[72]))
	U = T + -1
	if 3 < uint64(U) {
		goto c
	}
	switch base.I32_wrap_i64(U) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto s
	}
	V = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(V) {
		goto t
	}
	W = V
u:
	r = W
g:
	if q == r {
		goto h
	}
	cG = 0
	cH = *(*int32)(unsafe.Add(b, _consts[69]))
	*(*float64)(unsafe.Add(b, uint32(a)+3904)) = base.F64_convert_i32_u(cH)
	Y = 7
	*(*int64)(unsafe.Add(b, uint32(a)+3912)) = Y
	Z = 4676473641582460928
	*(*int64)(unsafe.Add(b, uint32(a)+3888)) = Z
	aa = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3896)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = aa
	e4 = *(*int64)(unsafe.Add(b, _consts[30]))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = e4
	e5 = *(*int64)(unsafe.Add(b, _consts[29]))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = e5
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+3904))
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = e6
	Fn683(m, a+4000, a+2480, a+2464, a+2448)
	b = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
v:
	e1 = 8
	hQ = *(*int64)(unsafe.Add(b, _consts[29]))
	*(*int64)(unsafe.Add(b, _consts[72])) = hQ
	e2 = 0
	hR = *(*int64)(unsafe.Add(b, _consts[30]))
	*(*int64)(unsafe.Add(b, _consts[71])) = hR
h:
	e3 = *(*int32)(unsafe.Add(b, _consts[69]))
	m.G0 = a + 4016
	return e3
o:
	cJ = *(*int32)(unsafe.Add(b, _consts[0]))
	B = int32(*(*uint8)(unsafe.Add(b, _consts[70])))
	C = 7
	D = int32(*(*uint16)(unsafe.Add(b, uint32(B<<1)+uint32(_consts[2]))))
	l = B * 12
	h = *(*int32)(unsafe.Add(b, uint32(l)+uint32(_consts[3])))
	cK = *(*int32)(unsafe.Add(b, uint32(l)+uint32(_consts[4])))
	if uint32(cK) <= uint32(h) {
		goto w
	}
	*(*int32)(unsafe.Add(b, uint32(l)+uint32(_consts[3]))) = h + D
	cL = *(*int32)(unsafe.Add(b, _consts[5]))
	*(*uint8)(unsafe.Add(b, uint32(cL+int32(uint32(h)>>4)))) = uint8(C)
	g = h
x:
	n = cJ + g
	*(*int32)(unsafe.Add(b, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(n))) = 281474984050688
	E = g + 16
	F = 2147483647
	if uint32(E) < uint32(F) {
		goto y
	}
	G = F
z:
	*(*int32)(unsafe.Add(b, uint32(n)+12)) = G
	*(*int32)(unsafe.Add(b, _consts[69])) = g
	*(*float64)(unsafe.Add(b, uint32(a)+3920)) = base.F64_convert_i32_u(g)
	ab = 4676474741094088704
	*(*int64)(unsafe.Add(b, uint32(a)+3872)) = ab
	s = 7
	*(*int64)(unsafe.Add(b, uint32(a)+3928)) = s
	ac = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3880)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = s
	ad = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = ad
	Fn946(m, a+4000, a+2432, a+2416, a+2400, 10)
	b = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	ae = 4676476940117344256
	*(*int64)(unsafe.Add(b, uint32(a)+3856)) = ae
	af = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3864)) = af
	ag = 9218868437227405312
	*(*int64)(unsafe.Add(b, uint32(a)+3840)) = ag
	ah = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3848)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = ah
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = e7
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = e8
	Fn946(m, a+4000, a+2384, a+2368, a+2352, 0)
	b = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	ai = 4676479139140599808
	*(*int64)(unsafe.Add(b, uint32(a)+3824)) = ai
	aj = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = aj
	ak = 9221120237041090560
	*(*int64)(unsafe.Add(b, uint32(a)+3808)) = ak
	al = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = al
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = e9
	fa = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = fa
	Fn946(m, a+4000, a+2336, a+2320, a+2304, 0)
	b = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	am = 4657900691166068736
	*(*int64)(unsafe.Add(b, uint32(a)+3792)) = am
	an = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = an
	i = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3784)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+3776)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = i
	fb = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = fb
	fc = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = fc
	Fn946(m, a+4000, a+2288, a+2272, a+2256, 0)
	b = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3768)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3760)) = 4674593476698963968
	cR = *(*int32)(unsafe.Add(b, _consts[73]))
	if cR != 0 {
		goto A
	}
	cS = Fn948(m)
	b = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
A:
	ao = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3752)) = ao
	ap = 4678794710628696064
	*(*int64)(unsafe.Add(b, uint32(a)+3744)) = ap
	fd = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = fd
	fe = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = fe
	ff = *(*int64)(unsafe.Add(b, uint32(a)+3760))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = ff
	fg = *(*int64)(unsafe.Add(b, uint32(a)+3768))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = fg
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = ao
	Fn946(m, a+4000, a+2240, a+2224, a+2208, 10)
	b = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3728)) = 4674663845443141632
	cV = *(*int32)(unsafe.Add(b, _consts[74]))
	if cV != 0 {
		goto B
	}
	cW = Fn953(m)
	b = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
B:
	aq = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = aq
	ar = 4678795810140323840
	*(*int64)(unsafe.Add(b, uint32(a)+3712)) = ar
	fh = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = fh
	fi = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = fi
	fj = *(*int64)(unsafe.Add(b, uint32(a)+3728))
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = fj
	fk = *(*int64)(unsafe.Add(b, uint32(a)+3736))
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = fk
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = aq
	Fn946(m, a+4000, a+2192, a+2176, a+2160, 10)
	b = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3696)) = 4674613267908263936
	cZ = *(*int32)(unsafe.Add(b, _consts[75]))
	if cZ != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(b, _consts[75])) = 1
	as = 4678796909651951616
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = as
	at = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = at
	au = 0
	*(*int64)(unsafe.Add(b, uint32(a)+4008)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+4000)) = au
	Fn653(m, a+4000, a+2144)
	b = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3976)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3968)) = 4644477853214179328
	c1 = Fn955(m)
	b = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3952)) = base.F64_convert_i32_u(c1)
	av = 7
	*(*int64)(unsafe.Add(b, uint32(a)+3960)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = av
	fl = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = fl
	fm = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = fm
	fn = *(*int64)(unsafe.Add(b, uint32(a)+3968))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = fn
	fo = *(*int64)(unsafe.Add(b, uint32(a)+3976))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = fo
	fp = *(*int64)(unsafe.Add(b, uint32(a)+3952))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = fp
	Fn715(m, a+3936, a+2128, a+2112, a+2096, 0)
	b = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
C:
	aw = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = aw
	ax = 4678796909651951616
	*(*int64)(unsafe.Add(b, uint32(a)+3680)) = ax
	fq = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = fq
	fr = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = fr
	fs = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = fs
	ft = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = ft
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = aw
	Fn946(m, a+4000, a+2080, a+2064, a+2048, 10)
	b = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3664)) = 4674626462047797248
	c5 = *(*int32)(unsafe.Add(b, _consts[76]))
	if c5 != 0 {
		goto D
	}
	c6 = Fn956(m)
	b = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
D:
	ay = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = ay
	az = 4678798009163579392
	*(*int64)(unsafe.Add(b, uint32(a)+3648)) = az
	fu = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = fu
	fv = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = fv
	fw = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = fw
	fx = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = fx
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = ay
	Fn946(m, a+4000, a+2032, a+2016, a+2000, 10)
	b = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3640)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3632)) = 4674608869861752832
	c9 = *(*int32)(unsafe.Add(b, _consts[37]))
	if c9 != 0 {
		goto E
	}
	da = Fn945(m)
	b = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
E:
	aA = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3624)) = aA
	aB = 4678799108675207168
	*(*int64)(unsafe.Add(b, uint32(a)+3616)) = aB
	fy = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = fy
	fz = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = fz
	fA = *(*int64)(unsafe.Add(b, uint32(a)+3632))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = fA
	fB = *(*int64)(unsafe.Add(b, uint32(a)+3640))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = fB
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = aA
	Fn946(m, a+4000, a+1984, a+1968, a+1952, 10)
	b = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3600)) = 4676235047559233536
	dd = *(*int32)(unsafe.Add(b, _consts[77]))
	if dd != 0 {
		goto F
	}
	de = Fn943(m)
	b = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
F:
	aC = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = aC
	aD = 4678793611117068288
	*(*int64)(unsafe.Add(b, uint32(a)+3584)) = aD
	fC = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = fC
	fD = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = fD
	fE = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = fE
	fF = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = fF
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = aC
	Fn946(m, a+4000, a+1936, a+1920, a+1904, 10)
	b = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = 4676238346094116864
	dh = *(*int32)(unsafe.Add(b, _consts[78]))
	if dh != 0 {
		goto G
	}
	di = Fn984(m)
	b = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
G:
	aE = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = aE
	aF = 4678815601349623808
	*(*int64)(unsafe.Add(b, uint32(a)+3552)) = aF
	fG = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = fG
	fH = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = fH
	fI = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = fI
	fJ = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = fJ
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = aE
	Fn946(m, a+4000, a+1888, a+1872, a+1856, 10)
	b = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3544)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3536)) = 4676240545117372416
	dl = *(*int32)(unsafe.Add(b, _consts[79]))
	if dl != 0 {
		goto H
	}
	dm = Fn971(m)
	b = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
H:
	aG = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3528)) = aG
	aH = 4678809004279857152
	*(*int64)(unsafe.Add(b, uint32(a)+3520)) = aH
	fK = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = fK
	fL = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = fL
	fM = *(*int64)(unsafe.Add(b, uint32(a)+3536))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = fM
	fN = *(*int64)(unsafe.Add(b, uint32(a)+3544))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = fN
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = aG
	Fn946(m, a+4000, a+1840, a+1824, a+1808, 10)
	b = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = 4676243843652255744
	dp = *(*int32)(unsafe.Add(b, _consts[80]))
	if dp != 0 {
		goto I
	}
	dq = Fn982(m)
	b = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
I:
	aI = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = aI
	aJ = 4678814501837996032
	*(*int64)(unsafe.Add(b, uint32(a)+3488)) = aJ
	fO = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = fO
	fP = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = fP
	fQ = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = fQ
	fR = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = fR
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = aI
	Fn946(m, a+4000, a+1792, a+1776, a+1760, 10)
	b = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3480)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3472)) = 4676246042675511296
	dt = *(*int32)(unsafe.Add(b, _consts[81]))
	if dt != 0 {
		goto J
	}
	du = Fn969(m)
	b = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
J:
	aK = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = aK
	aL = 4678807904768229376
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = aL
	fS = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = fS
	fT = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = fT
	fU = *(*int64)(unsafe.Add(b, uint32(a)+3472))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = fU
	fV = *(*int64)(unsafe.Add(b, uint32(a)+3480))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = fV
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = aK
	Fn946(m, a+4000, a+1744, a+1728, a+1712, 10)
	b = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = 4676250440722022400
	dx = *(*int32)(unsafe.Add(b, _consts[82]))
	if dx != 0 {
		goto K
	}
	dy = Fn988(m)
	b = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
K:
	aM = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = aM
	aN = 4678817800372879360
	*(*int64)(unsafe.Add(b, uint32(a)+3424)) = aN
	fW = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = fW
	fX = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = fX
	fY = *(*int64)(unsafe.Add(b, uint32(a)+3440))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = fY
	fZ = *(*int64)(unsafe.Add(b, uint32(a)+3448))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = fZ
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = aM
	Fn946(m, a+4000, a+1696, a+1680, a+1664, 10)
	b = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = 4674604471815241728
	dB = *(*int32)(unsafe.Add(b, _consts[83]))
	if dB != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(b, _consts[83])) = 1
	aO = 4678800208186834944
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = aO
	aP = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = aP
	aQ = 0
	*(*int64)(unsafe.Add(b, uint32(a)+4008)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+4000)) = aQ
	Fn653(m, a+4000, a+1648)
	b = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3976)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3968)) = 4644477853214179328
	dD = Fn958(m)
	b = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3952)) = base.F64_convert_i32_u(dD)
	aR = 7
	*(*int64)(unsafe.Add(b, uint32(a)+3960)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = aR
	f0 = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = f0
	f1 = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = f1
	f2 = *(*int64)(unsafe.Add(b, uint32(a)+3968))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = f2
	f3 = *(*int64)(unsafe.Add(b, uint32(a)+3976))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = f3
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+3952))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = f4
	Fn715(m, a+3936, a+1632, a+1616, a+1600, 0)
	b = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
L:
	aS = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = aS
	aT = 4678800208186834944
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = aT
	f5 = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = f5
	f6 = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = f6
	f7 = *(*int64)(unsafe.Add(b, uint32(a)+3408))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = f7
	f8 = *(*int64)(unsafe.Add(b, uint32(a)+3416))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = f8
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = aS
	Fn946(m, a+4000, a+1584, a+1568, a+1552, 10)
	b = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	aU = 4676480238652227584
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = aU
	aV = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = aV
	aW = 4678716645303123968
	*(*int64)(unsafe.Add(b, uint32(a)+3360)) = aW
	aX = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = aX
	f9 = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = f9
	ga = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = ga
	Fn946(m, a+4000, a+1536, a+1520, a+1504, 10)
	b = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	aY = 4676483537187110912
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = aY
	aZ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = aZ
	a0 = 4678717744814751744
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = a0
	a1 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = a1
	gb = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = gb
	gc = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = gc
	Fn946(m, a+4000, a+1488, a+1472, a+1456, 10)
	b = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3320)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3312)) = 4676211957815050240
	dJ = *(*int32)(unsafe.Add(b, _consts[84]))
	if dJ != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(b, _consts[84])) = 1
	a2 = 4678801307698462720
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = a2
	a3 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = a3
	a4 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+4008)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+4000)) = a4
	Fn653(m, a+4000, a+1440)
	b = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3976)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3968)) = 4644477853214179328
	dL = Fn959(m)
	b = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3952)) = base.F64_convert_i32_u(dL)
	a5 = 7
	*(*int64)(unsafe.Add(b, uint32(a)+3960)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = a5
	gd = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = gd
	ge = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = ge
	gf = *(*int64)(unsafe.Add(b, uint32(a)+3968))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = gf
	gg = *(*int64)(unsafe.Add(b, uint32(a)+3976))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = gg
	gh = *(*int64)(unsafe.Add(b, uint32(a)+3952))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = gh
	Fn715(m, a+3936, a+1424, a+1408, a+1392, 0)
	b = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
M:
	a6 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3304)) = a6
	a7 = 4678801307698462720
	*(*int64)(unsafe.Add(b, uint32(a)+3296)) = a7
	gi = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = gi
	gj = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = gj
	gk = *(*int64)(unsafe.Add(b, uint32(a)+3312))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = gk
	gl = *(*int64)(unsafe.Add(b, uint32(a)+3320))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = gl
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = a6
	Fn946(m, a+4000, a+1376, a+1360, a+1344, 10)
	b = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = 4674633059117563904
	dP = *(*int32)(unsafe.Add(b, _consts[85]))
	if dP != 0 {
		goto N
	}
	dQ = Fn960(m)
	b = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
N:
	a8 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = a8
	a9 = 4678802407210090496
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = a9
	gm = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = gm
	gn = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = gn
	gp = *(*int64)(unsafe.Add(b, uint32(a)+3280))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = gp
	gq = *(*int64)(unsafe.Add(b, uint32(a)+3288))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = gq
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = a8
	Fn946(m, a+4000, a+1328, a+1312, a+1296, 10)
	b = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = 4674617665954775040
	dT = *(*int32)(unsafe.Add(b, _consts[86]))
	if dT != 0 {
		goto O
	}
	dU = Fn963(m)
	b = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
O:
	ba = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = ba
	bb = 4678803506721718272
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = bb
	gr = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = gr
	gs = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = gs
	gt = *(*int64)(unsafe.Add(b, uint32(a)+3248))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = gt
	gu = *(*int64)(unsafe.Add(b, uint32(a)+3256))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = gu
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = ba
	Fn946(m, a+4000, a+1280, a+1264, a+1248, 10)
	b = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	bc = 4676486835721994240
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = bc
	bd = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = bd
	be = 4679478057105358848
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = be
	bf = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = bf
	gv = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = gv
	gw = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = gw
	Fn946(m, a+4000, a+1232, a+1216, a+1200, 10)
	b = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = 4674589078652452864
	dY = *(*int32)(unsafe.Add(b, _consts[87]))
	if dY != 0 {
		goto P
	}
	dZ = Fn965(m)
	b = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
P:
	bg = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = bg
	bh = 4678804606233346048
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = bh
	gx = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = gx
	gy = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = gy
	gz = *(*int64)(unsafe.Add(b, uint32(a)+3184))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = gz
	gA = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = gA
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = bg
	Fn946(m, a+4000, a+1184, a+1168, a+1152, 10)
	b = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	bi = 4676489034745249792
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = bi
	bj = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = bj
	bk = 4678718844326379520
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = bk
	bl = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = bk
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = bl
	gB = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = gB
	gC = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = gC
	Fn946(m, a+4000, a+1136, a+1120, a+1104, 10)
	b = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	bm = 4676492333280133120
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = bm
	bn = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = bn
	bo = 4678719943838007296
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = bo
	bp = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = bp
	gD = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = gD
	gE = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = gE
	Fn946(m, a+4000, a+1088, a+1072, a+1056, 10)
	b = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = 4674650651303608320
	d4 = *(*int32)(unsafe.Add(b, _consts[88]))
	if d4 != 0 {
		goto Q
	}
	d5 = Fn967(m)
	b = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
Q:
	bq = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = bq
	br = 4678805705744973824
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = br
	gF = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = gF
	gG = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = gG
	gH = *(*int64)(unsafe.Add(b, uint32(a)+3088))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = gH
	gI = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = gI
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = br
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = bq
	Fn946(m, a+4000, a+1040, a+1024, a+1008, 10)
	b = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	bs = 4676495631815016448
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = bs
	bt = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = bt
	bu = 4678721043349635072
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = bu
	bv = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = bv
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = bt
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = bu
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = bv
	gJ = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = gJ
	gK = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = gK
	Fn946(m, a+4000, a+992, a+976, a+960, 10)
	b = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	bw = 4676498930349899776
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = bw
	bx = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = bx
	by = 4678722142861262848
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = by
	bz = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = bz
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = bw
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = bx
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = by
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = bz
	gL = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = gL
	gM = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = gM
	Fn946(m, a+4000, a+944, a+928, a+912, 10)
	b = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	bA = 4676502228884783104
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = bA
	bB = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = bB
	bC = 4678723242372890624
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = bC
	bD = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = bD
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = bA
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = bB
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = bC
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = bD
	gN = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = gN
	gO = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = gO
	Fn946(m, a+4000, a+896, a+880, a+864, 10)
	b = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	bE = 4676505527419666432
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = bE
	bF = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = bF
	bG = 4678724341884518400
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = bG
	bH = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = bH
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = bE
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = bF
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = bG
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = bH
	gP = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = gP
	gQ = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = gQ
	Fn946(m, a+4000, a+848, a+832, a+816, 10)
	b = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	bI = 4676508825954549760
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = bI
	bJ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = bJ
	bK = 4678725441396146176
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = bK
	bL = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = bL
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = bI
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = bJ
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = bK
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = bL
	gR = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = gR
	gS = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = gS
	Fn946(m, a+4000, a+800, a+784, a+768, 10)
	b = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = 4676214156838305792
	ed = *(*int32)(unsafe.Add(b, _consts[89]))
	if ed != 0 {
		goto R
	}
	*(*int32)(unsafe.Add(b, _consts[89])) = 1
	bM = 4678806805256601600
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = bM
	bN = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = bN
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = bM
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = bN
	Fn653(m, a+4000, a+752)
	b = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
R:
	bO = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = bO
	bP = 4678806805256601600
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = bP
	gT = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = gT
	gU = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = gU
	gV = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = gV
	gW = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = gW
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = bP
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = bO
	Fn946(m, a+4000, a+736, a+720, a+704, 10)
	b = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = 4674628661071052800
	eg = *(*int32)(unsafe.Add(b, _consts[90]))
	if eg != 0 {
		goto S
	}
	eh = Fn974(m)
	b = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
S:
	bQ = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = bQ
	bR = 4678810103791484928
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = bR
	gX = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = gX
	gY = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = gY
	gZ = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = gZ
	g0 = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = g0
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = bR
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = bQ
	Fn946(m, a+4000, a+688, a+672, a+656, 10)
	b = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = 4674635258140819456
	ek = *(*int32)(unsafe.Add(b, _consts[91]))
	if ek != 0 {
		goto T
	}
	el = Fn976(m)
	b = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
T:
	bS = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = bS
	bT = 4678811203303112704
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = bT
	g1 = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = g1
	g2 = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = g2
	g3 = *(*int64)(unsafe.Add(b, uint32(a)+2832))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = g3
	g4 = *(*int64)(unsafe.Add(b, uint32(a)+2840))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = g4
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = bT
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = bS
	Fn946(m, a+4000, a+640, a+624, a+608, 10)
	b = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = 4674622064001286144
	eo = *(*int32)(unsafe.Add(b, _consts[92]))
	if eo != 0 {
		goto U
	}
	ep = Fn978(m)
	b = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
U:
	bU = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = bU
	bV = 4678812302814740480
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = bV
	g5 = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = g5
	g6 = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = g6
	g7 = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = g7
	g8 = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = g8
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = bV
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = bU
	Fn946(m, a+4000, a+592, a+576, a+560, 10)
	b = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = 4674655049350119424
	es = *(*int32)(unsafe.Add(b, _consts[93]))
	if es != 0 {
		goto V
	}
	et = Fn980(m)
	b = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
V:
	bW = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = bW
	bX = 4678813402326368256
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = bX
	g9 = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = g9
	ha = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = ha
	hb = *(*int64)(unsafe.Add(b, uint32(a)+2768))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = hb
	hc = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = hc
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = bX
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = bW
	Fn946(m, a+4000, a+544, a+528, a+512, 10)
	b = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = 4676295520698761216
	ew = *(*int32)(unsafe.Add(b, _consts[94]))
	if ew != 0 {
		goto W
	}
	ex = Fn990(m)
	b = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
W:
	bY = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = bY
	bZ = 4678818899884507136
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = bZ
	hd = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = hd
	he = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = he
	hf = *(*int64)(unsafe.Add(b, uint32(a)+2736))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = hf
	hg = *(*int64)(unsafe.Add(b, uint32(a)+2744))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = hg
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = bZ
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = bY
	Fn946(m, a+4000, a+496, a+480, a+464, 10)
	b = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	b0 = 4676512124489433088
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = b0
	b1 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = b1
	b2 = 4679477507349544960
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = b2
	b3 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = b3
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = b0
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = b1
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = b2
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = b3
	hh = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = hh
	hi = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = hi
	Fn946(m, a+4000, a+448, a+432, a+416, 10)
	b = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	b4 = 4676514323512688640
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = b4
	b5 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = b5
	b6 = 4679476957593731072
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = b6
	b7 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = b7
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = b4
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = b5
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = b6
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = b7
	hj = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = hj
	hk = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = hk
	Fn946(m, a+4000, a+400, a+384, a+368, 10)
	b = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = 4674637457164075008
	eC = *(*int32)(unsafe.Add(b, _consts[95]))
	if eC != 0 {
		goto X
	}
	*(*int32)(unsafe.Add(b, _consts[95])) = 1
	b8 = 4678819999396134912
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = b8
	b9 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = b9
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = b8
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = b9
	ca = 0
	*(*int64)(unsafe.Add(b, uint32(a)+4008)) = ca
	*(*int64)(unsafe.Add(b, uint32(a)+4000)) = ca
	Fn653(m, a+4000, a+352)
	b = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3976)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3968)) = 4644477853214179328
	eE = Fn992(m)
	b = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3952)) = base.F64_convert_i32_u(eE)
	cb = 7
	*(*int64)(unsafe.Add(b, uint32(a)+3960)) = cb
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = cb
	hl = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = hl
	hm = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = hm
	hn = *(*int64)(unsafe.Add(b, uint32(a)+3968))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = hn
	ho = *(*int64)(unsafe.Add(b, uint32(a)+3976))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = ho
	hp = *(*int64)(unsafe.Add(b, uint32(a)+3952))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = hp
	Fn715(m, a+3936, a+336, a+320, a+304, 0)
	b = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
X:
	cc = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = cc
	cd = 4678819999396134912
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = cd
	hq = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = hq
	hr = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = hr
	hs = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = hs
	ht = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = ht
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = cd
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = cc
	Fn946(m, a+4000, a+288, a+272, a+256, 10)
	b = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = 4674646253257097216
	eI = *(*int32)(unsafe.Add(b, _consts[96]))
	if eI != 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(b, _consts[96])) = 1
	ce = 4678821098907762688
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = ce
	cf = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = cf
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = ce
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = cf
	cg = 0
	*(*int64)(unsafe.Add(b, uint32(a)+4008)) = cg
	*(*int64)(unsafe.Add(b, uint32(a)+4000)) = cg
	Fn653(m, a+4000, a+240)
	b = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3976)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3968)) = 4644477853214179328
	eK = Fn993(m)
	b = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3952)) = base.F64_convert_i32_u(eK)
	ch = 7
	*(*int64)(unsafe.Add(b, uint32(a)+3960)) = ch
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = ch
	hu = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = hu
	hv = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = hv
	hw = *(*int64)(unsafe.Add(b, uint32(a)+3968))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = hw
	hx = *(*int64)(unsafe.Add(b, uint32(a)+3976))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = hx
	hy = *(*int64)(unsafe.Add(b, uint32(a)+3952))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = hy
	Fn715(m, a+3936, a+224, a+208, a+192, 0)
	b = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
Y:
	ci = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = ci
	cj = 4678821098907762688
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = cj
	hz = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = hz
	hA = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = hA
	hB = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = hB
	hC = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = hC
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = cj
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = ci
	Fn946(m, a+4000, a+176, a+160, a+144, 10)
	b = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = 4674085502326931456
	eO = Fn962(m)
	b = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2560)) = base.F64_convert_i32_u(eO)
	ck = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = ck
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = ck
	hD = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = hD
	hE = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = hE
	hF = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = hF
	hG = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = hG
	hH = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = hH
	Fn946(m, a+4000, a+128, a+112, a+96, 10)
	b = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = 4675821631187189760
	eR = Fn973(m)
	b = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2528)) = base.F64_convert_i32_u(eR)
	cl = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = cl
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = cl
	hI = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = hI
	hJ = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = hJ
	hK = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = hK
	hL = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = hL
	hM = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = hM
	Fn946(m, a+4000, a+80, a+64, a+48, 10)
	b = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	e = *(*float64)(unsafe.Add(b, _consts[30]))
	cm = *(*int64)(unsafe.Add(b, _consts[29]))
	cn = cm + -1
	if 3 < uint64(cn) {
		goto d
	}
	switch base.I32_wrap_i64(cn) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto Z
	}
	co = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(co) {
		goto aa
	}
	cp = co
ab:
	t = cp
i:
	f = *(*float64)(unsafe.Add(b, _consts[71]))
	cr = *(*int64)(unsafe.Add(b, _consts[72]))
	cs = cr + -1
	if 3 < uint64(cs) {
		goto e
	}
	switch base.I32_wrap_i64(cs) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto ac
	}
	ct = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(ct) {
		goto ad
	}
	cu = ct
ae:
	u = cu
j:
	if t == u {
		goto h
	}
	eY = 0
	eZ = *(*int32)(unsafe.Add(b, _consts[69]))
	*(*float64)(unsafe.Add(b, uint32(a)+2512)) = base.F64_convert_i32_u(eZ)
	cw = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = cw
	cx = 4676473641582460928
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = cx
	cy = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = cy
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = cw
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = cx
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = cy
	hN = *(*int64)(unsafe.Add(b, _consts[30]))
	*(*int64)(unsafe.Add(b, uint32(a))) = hN
	hO = *(*int64)(unsafe.Add(b, _consts[29]))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = hO
	hP = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = hP
	Fn683(m, a+4000, a+32, a+16, a)
	b = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	goto v
b:
	q = O<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto f
p:
	if base.F64_ge(c, float64(0)) == 0 {
		goto af
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto b
	}
af:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto k
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto k
	}
	x = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
ag:
	q = base.I64_extend_i32_u(x) | -2212217395085312
	goto f
q:
	R = 9221120237041090560
	goto r
k:
	cC = 0
	v = Fn1963(m, cC, 4)
	b = m.M
	cD = *(*int32)(unsafe.Add(b, _consts[0]))
	j = v + cD
	S = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(b, uint32(j)+8)) = S
	*(*int32)(unsafe.Add(b, uint32(j))) = base.F64_lt(c, float64(0))
	if uint64(S) < 4294967296 {
		goto ah
	}
	w = 2
ai:
	*(*int32)(unsafe.Add(b, uint32(j)+4)) = w
	x = v
	goto ag
ah:
	w = 1
	goto ai
c:
	r = T<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto g
s:
	if base.F64_ge(d, float64(0)) == 0 {
		goto aj
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto c
	}
aj:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto l
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto l
	}
	A = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
ak:
	r = base.I64_extend_i32_u(A) | -2212217395085312
	goto g
t:
	W = 9221120237041090560
	goto u
l:
	cE = 0
	y = Fn1963(m, cE, 4)
	b = m.M
	cF = *(*int32)(unsafe.Add(b, _consts[0]))
	k = y + cF
	X = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(b, uint32(k)+8)) = X
	*(*int32)(unsafe.Add(b, uint32(k))) = base.F64_lt(d, float64(0))
	if uint64(X) < 4294967296 {
		goto al
	}
	z = 2
am:
	*(*int32)(unsafe.Add(b, uint32(k)+4)) = z
	A = y
	goto ak
al:
	z = 1
	goto am
a:
	return 0
w:
	cM = Fn1985(m, D, C)
	b = m.M
	g = cM
	goto x
y:
	G = E
	goto z
d:
	t = cm<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto i
Z:
	if base.F64_ge(e, float64(0)) == 0 {
		goto an
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto d
	}
an:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto m
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto m
	}
	J = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
ao:
	t = base.I64_extend_i32_u(J) | -2212217395085312
	goto i
aa:
	cp = 9221120237041090560
	goto ab
m:
	eU = 0
	H = Fn1963(m, eU, 4)
	b = m.M
	eV = *(*int32)(unsafe.Add(b, _consts[0]))
	o = H + eV
	cq = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(b, uint32(o)+8)) = cq
	*(*int32)(unsafe.Add(b, uint32(o))) = base.F64_lt(e, float64(0))
	if uint64(cq) < 4294967296 {
		goto ap
	}
	I = 2
aq:
	*(*int32)(unsafe.Add(b, uint32(o)+4)) = I
	J = H
	goto ao
ap:
	I = 1
	goto aq
e:
	u = cr<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto j
ac:
	if base.F64_ge(f, float64(0)) == 0 {
		goto ar
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto e
	}
ar:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto n
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto n
	}
	N = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
as:
	u = base.I64_extend_i32_u(N) | -2212217395085312
	goto j
ad:
	cu = 9221120237041090560
	goto ae
n:
	eW = 0
	K = Fn1963(m, eW, 4)
	b = m.M
	eX = *(*int32)(unsafe.Add(b, _consts[0]))
	p = K + eX
	cv = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(b, uint32(p)+8)) = cv
	*(*int32)(unsafe.Add(b, uint32(p))) = base.F64_lt(f, float64(0))
	if uint64(cv) < 4294967296 {
		goto at
	}
	L = 2
au:
	*(*int32)(unsafe.Add(b, uint32(p)+4)) = L
	N = K
	goto as
at:
	L = 1
	goto au
}
func Fn1943(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var fJ, mx, b, A, fK, fL, al, y, fM, fN, fO, g, j, k, l, e int32
	var fP, aA, fQ, fR, b8, de, my, fS, df, mz, T, dg, b9, fT, mA, mB int32
	var fU, fV, dh, fW, mC, mD, bi, bj, aB, bk, fX, fY, fZ, f0, bl, f1 int32
	var di, dj, f2, f3, f4, L, bm, U, mE, dk, mF, mG, f5, f6, f7, f8 int32
	var mH, dl, dm, ca, f9, ga, aC, aD, cb, cc, mI, dn, mJ, gb, gc, mK int32
	var gd, ge, mL, gf, gg, gh, gi, gj, gk, gl, gm, gn, N, do, mM, gp int32
	var s, h, am, c, mN, gq, mO, dp, mP, gr, gs, gt, gu, gv, gw, gx int32
	var gy, dq, dr, gz, gA, ds, gB, dt, mQ, gC, an, d, O, cd, ce, gD int32
	var n, aE, gE, gF, cf, cg, i, gG, du, gH, B, V, mR, mS, mT, mU int32
	var mV, mW, mX, gI, gJ, ch, bn, dv, dw, gK, gL, ci, mY, mZ, gM, dx int32
	var m0, cj, dy, gN, gO, gP, gQ, gR, bo, bp, gS, dz, m1, dA, ck, gT int32
	var dB, gU, gV, m2, W, X, G, Y, Z, dC, gW, gX, m3, m4, gY, gZ int32
	var g0, g1, g2, m5, m6, m7, g3, g4, bq, g5, cl, dD, cm, m8, g6, br int32
	var dE, g7, g8, m9, na, dF, nb, bs, aF, cn, nc, dG, g9, nd, ne, dH int32
	var ha, nf, ng, hb, dI, dJ, bt, dK, hc, hd, nh, co, dL, C, ni, bu int32
	var aG, cp, nj, dM, he, nk, nl, dN, hf, nm, nn, hg, dO, hh, hi, no int32
	var dP, dQ, np, nq, aa, nr, bv, aH, cq, ns, dR, hj, nt, nu, dS, hk int32
	var nv, nw, hl, nx, dT, hm, ab, cr, aI, hn, ho, hp, hq, hr, aJ, hs int32
	var ht, hu, hv, hw, aK, aL, cs, ny, dU, hx, nz, nA, dV, nB, hy, dW int32
	var nC, nD, bw, nE, nF, hz, hA, hB, hC, hD, nG, aM, ct, nH, dX, hE int32
	var nI, nJ, dY, hF, nK, nL, hG, hH, nM, bx, nN, hI, hJ, hK, hL, by int32
	var cu, nO, bz, hM, nP, hN, bA, hO, hP, hQ, hR, hS, aN, hT, hU, hV int32
	var hW, hX, nQ, hY, hZ, ao, ap, bB, cv, nR, h0, D, dZ, h1, nS, cw int32
	var h2, h3, nT, aq, h4, nU, bC, h5, h6, nV, h7, bD, d0, h8, h9, ia int32
	var ib, ic, aO, id, d1, aP, d2, ie, d3, ig, cx, ih, ii, bE, bF, ij int32
	var nW, nX, cy, d4, d5, d6, nY, ik, ar, aQ, il, im, in, bG, nZ, io int32
	var ip, cz, iq, ir, d7, is, n0, d8, cA, d9, n1, ea, eb, ec, it, ed int32
	var ac, H, iu, iv, iw, ix, iy, iz, aR, iA, n2, iB, ee, iC, iD, iE int32
	var iF, P, ef, iG, iH, iI, iJ, iK, eg, iL, iM, iN, iO, iP, iQ, as int32
	var iR, eh, iS, cB, n3, iT, n4, iU, iV, n5, iW, bH, iX, iY, iZ, i0 int32
	var i1, i2, i3, at, i4, i5, au, cC, i6, ei, n6, i7, bI, ej, i8, i9 int32
	var ja, jb, jc, jd, cD, cE, cF, je, jf, ek, I, z, J, el, n7, jg int32
	var jh, n8, ji, em, jj, jk, bJ, jl, cG, jm, jn, en, n9, jo, jp, jq int32
	var jr, oa, bK, js, eo, jt, ep, ju, eq, jv, er, jw, t, av, bL, es int32
	var jx, et, ob, jy, jz, jA, cH, jB, jC, jD, eu, jE, jF, oc, jG, ev int32
	var cI, ew, jH, cJ, ex, jI, jJ, jK, ey, jL, ad, ez, aS, cK, od, eA int32
	var jM, oe, of, eB, jN, og, oh, oi, oj, aT, cL, ok, eC, jO, ol, om int32
	var eD, jP, on, oo, cM, bM, jQ, cN, bN, jR, jS, op, jT, jU, jV, oq int32
	var eE, eF, jW, bO, jX, aU, or, os, cO, ot, ou, bP, eG, jY, cP, jZ int32
	var j0, j1, bQ, j2, j3, ov, j4, j5, eH, j6, eI, j7, eJ, ow, j8, j9 int32
	var ox, eK, ka, cQ, eL, kb, oy, bR, aV, cR, oz, eM, kc, oA, oB, eN int32
	var kd, oC, oD, ke, bS, cS, kf, cT, kg, eO, eP, kh, oE, oF, aW, ki int32
	var oG, oH, eQ, oI, oJ, aX, eR, oK, kj, oL, cU, kk, eS, eT, kl, oM int32
	var bT, aY, cV, oN, eU, km, oO, oP, eV, kn, oQ, oR, oS, oT, aZ, cW int32
	var oU, eW, ko, oV, oW, eX, kp, oX, oY, kq, kr, ks, kt, ku, kv, kw int32
	var kx, ky, kz, kA, kB, oZ, kC, o0, kD, bU, kE, o1, kF, bV, kG, o2 int32
	var kH, bW, kI, o3, kJ, bX, cX, kK, cY, kL, eY, eZ, kM, o4, o5, e0 int32
	var kN, e1, o6, kO, bY, o7, cZ, kP, kQ, kR, kS, aw, o8, o9, kT, pa int32
	var bZ, kU, kV, kW, kX, e2, kY, pb, b0, kZ, k0, k1, k2, k3, a0, k4 int32
	var k5, e3, pc, c0, k6, k7, k8, k9, la, a1, lb, lc, ld, b1, le, e4 int32
	var ae, e5, a2, c1, pd, e6, lf, pe, pf, e7, lg, pg, ph, pi, pj, a3 int32
	var c2, pk, e8, lh, pl, pm, e9, li, pn, po, pp, pq, ax, c3, pr, fa int32
	var lj, ps, pt, fb, lk, pu, pv, pw, px, a4, c4, py, fc, ll, pz, pA int32
	var fd, lm, pB, pC, ln, lo, a5, ay, af, ag, a6, a7, b2, c5, ah, Q int32
	var fe, a8, c6, pD, ff, lp, pE, pF, fg, lq, pG, pH, pI, pJ, a9, c7 int32
	var pK, fh, lr, pL, pM, fi, ls, pN, pO, ba, c8, pP, fj, lt, pQ, pR int32
	var fk, lu, pS, pT, pU, pV, bb, c9, pW, fl, lv, pX, pY, fm, lw, pZ int32
	var p0, bc int32
	var p1, p2, p3, lx, fn, ly, lz, fo, lA, da, lB, bd, db, lC, fp, fq int64
	var lD, lE, o, dc, f, be, R, fr, lF, lG, lH, lI, lJ, lK, lL, lM int64
	var lN, lO, p4, lP, p5, lQ, b3, b4, lR, lS, p6, p7, E, u, v, fs int64
	var lT, lU, p8, p9, lV, lW, b5, ft, lX, qa, qb, lY, lZ, qc, qd, qe int64
	var qf, qg, qh, q, az, S, fu, l5, l6, l7, qi, fv, l8, fw, qj, fx int64
	var fy, K, bf, l9, ma, dd, mb, F, fz, qk, ql, bg, ai, fA, mc, fB int64
	var md, me, mf, mg, mh, mi, fC, fD, mj, mk, aj, ak, qm, qn, qo, qp int64
	var qq, qr, qs, qt, qu, qv, qw, qx, qy, qz, ml, mm, b6, b7, mn, qA int64
	var qB, qC, qD, qE, qF, qG, qH, qI, qJ, qK, qL, qM, qN, qO, qP, fE int64
	var fF, bh, fG, mo, mp, qQ, mq, qR, mr, ms, qS, qT, qU, qV, qW, qX int64
	var r, w, p, fH, mt, mu, x, fI, mv, mw int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = mB, mI, m4, nc, ne, ng, nj, nl, nn, nq, ns, nu, nw, ny, nA, nC
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = nE, nG, nH, nJ, nL, nO, nR, n7, ob, od, of, oh, oj, ok, om, oo
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = os, ou, ox, oz, oB, oD, oH, oJ, oL, oN, oP, oR, oT, oU, oW, oY
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = pd, pf, ph, pj, pk, pm, po, pq, pr, pt, pv, px, py, pA, pC, pD
	_, _, _, _, _, _, _, _, _, _, _, _, _ = pF, pH, pJ, pK, pM, pO, pP, pR, pT, pV, pW, pY, p0
	fJ = 0
	mx = m.G0
	b = mx - 8128
	m.G0 = b
	A = b + 448
	fK = b + 447
	fL = A | 8
	al = A | 9
	y = b + 408
	fM = l1
	fN = fJ
	fO = fJ
ay:
	g = fM
	j = fN
	k = fO
	l = 0
a:
	if k^2147483647 < l {
		goto b
	}
	e = l + k
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if fP == 0 {
		goto az
	}
	aA = g
	fQ = fP
aA:
	fR = fQ & 255
	if fR == 0 {
		goto aB
	}
	if fR != 37 {
		goto aC
	}
	b8 = aA
	de = aA
aD:
	my = int32(*(*uint8)(unsafe.Add(a, uint32(b8+1))))
	if my != 37 {
		T = b8
		dg = de
		goto R
	}
	fS = de + 1
	df = b8 + 2
	mz = int32(*(*uint8)(unsafe.Add(a, uint32(df))))
	if mz == 37 {
		b8 = df
		de = fS
		goto aD
	}
	T = df
	dg = fS
R:
	b9 = dg - g
	fT = e ^ 2147483647
	if fT < b9 {
		goto b
	}
	if l0 == 0 {
		goto S
	}
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if mA&32 != 0 {
		goto S
	}
	mB = Fn1935(m, g, b9, l0)
	a = m.M
S:
	if b9 != 0 {
		g = T
		k = e
		l = b9
		goto a
	}
	fU = T + 1
	fV = -1
	dh = int32(*(*int8)(unsafe.Add(a, uint32(T)+1)))
	fW = dh + -48
	if 9 < uint32(fW) {
		bi = j
		bj = fU
		aB = fV
		bk = dh
		goto T
	}
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(T)+2)))
	if mC != 36 {
		bi = j
		bj = fU
		aB = fV
		bk = dh
		goto T
	}
	mD = int32(*(*int8)(unsafe.Add(a, uint32(T)+3)))
	bi = 1
	bj = T + 3
	aB = fW
	bk = mD
T:
	fX = 0
	fY = bk + -32
	if uint32(fY) <= 31 {
		goto aE
	}
	L = bj
	bm = bk
	U = fX
v:
	if bm != 42 {
		goto aF
	}
	mE = int32(*(*int8)(unsafe.Add(a, uint32(L)+1)))
	dk = mE + -48
	if 9 < uint32(dk) {
		goto U
	}
	mF = int32(*(*uint8)(unsafe.Add(a, uint32(L)+2)))
	if mF != 36 {
		goto U
	}
	if l0 != 0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(l4+dk<<2))) = 10
	f5 = 0
aH:
	dl = L + 3
	dm = 1
	ca = f5
aI:
	if -1 < ca {
		s = dl
		h = dm
		am = U
		c = ca
		goto p
	}
	s = dl
	h = dm
	am = U | 8192
	c = 0 - ca
p:
	mN = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if mN == 46 {
		goto aJ
	}
	an = s
	d = -1
	O = 0
e:
	cd = an
	ce = 0
aK:
	gD = int32(*(*int8)(unsafe.Add(a, uint32(cd))))
	if uint32(gD+-123) < 4294967238 {
		goto f
	}
	n = cd + 1
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(ce*58+gD)+uint32(_consts[97]))))
	if uint32((aE+-1)&255) < 8 {
		cd = n
		ce = aE
		goto aK
	}
	if aE == 27 {
		goto aL
	}
	if aE == 0 {
		goto f
	}
	if aB < 0 {
		goto aM
	}
	if l0 != 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(l4+aB<<2))) = aE
	fM = n
	fN = h
	fO = e
	goto ay
g:
	m.G0 = b + 8128
	return bc
q:
	bc = -1
	goto g
aO:
	*(*int32)(unsafe.Add(a, _consts[98])) = 61
	goto q
b:
	goto aO
h:
	b2 = a5 - ay
	if b2 < ag {
		goto aP
	}
	c5 = b2
aQ:
	if af^2147483647 < c5 {
		goto b
	}
	ah = af + c5
	if ah < c {
		goto aR
	}
	Q = ah
aS:
	if uint32(fT) < uint32(Q) {
		goto b
	}
	fe = a6 & 73728
	if fe != 0 {
		goto w
	}
	if c <= ah {
		goto w
	}
	a8 = Q - ah
	c6 = 256
	pD = base.B2i32(uint32(a8) < uint32(c6))
	if uint32(a8) < uint32(c6) {
		goto aT
	}
	ff = c6
aU:
	if ff == 0 {
		goto aV
	}
	base.MemoryFill(m, b+496, int32(32), ff)
aV:
	if uint32(a8) < uint32(c6) {
		lq = a8
		goto aW
	}
	lp = a8
aX:
	pE = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pE&32 != 0 {
		goto aY
	}
	pF = Fn1935(m, b+496, 256, l0)
	a = m.M
aY:
	fg = lp + -256
	if 255 < uint32(fg) {
		lp = fg
		goto aX
	}
	lq = fg
aW:
	pG = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pG&32 != 0 {
		goto w
	}
	pH = Fn1935(m, b+496, lq, l0)
	a = m.M
w:
	pI = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pI&32 != 0 {
		goto aZ
	}
	pJ = Fn1935(m, a7, af, l0)
	a = m.M
aZ:
	if fe != 65536 {
		goto x
	}
	if c <= ah {
		goto x
	}
	a9 = Q - ah
	c7 = 256
	pK = base.B2i32(uint32(a9) < uint32(c7))
	if uint32(a9) < uint32(c7) {
		goto a0
	}
	fh = c7
a1:
	if fh == 0 {
		goto a2
	}
	base.MemoryFill(m, b+496, int32(48), fh)
a2:
	if uint32(a9) < uint32(c7) {
		ls = a9
		goto a3
	}
	lr = a9
a4:
	pL = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pL&32 != 0 {
		goto a5
	}
	pM = Fn1935(m, b+496, 256, l0)
	a = m.M
a5:
	fi = lr + -256
	if 255 < uint32(fi) {
		lr = fi
		goto a4
	}
	ls = fi
a3:
	pN = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pN&32 != 0 {
		goto x
	}
	pO = Fn1935(m, b+496, ls, l0)
	a = m.M
x:
	if ag <= b2 {
		goto V
	}
	ba = c5 - b2
	c8 = 256
	pP = base.B2i32(uint32(ba) < uint32(c8))
	if uint32(ba) < uint32(c8) {
		goto a6
	}
	fj = c8
a7:
	if fj == 0 {
		goto a8
	}
	base.MemoryFill(m, b+496, int32(48), fj)
a8:
	if uint32(ba) < uint32(c8) {
		lu = ba
		goto a9
	}
	lt = ba
ba:
	pQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pQ&32 != 0 {
		goto bb
	}
	pR = Fn1935(m, b+496, 256, l0)
	a = m.M
bb:
	fk = lt + -256
	if 255 < uint32(fk) {
		lt = fk
		goto ba
	}
	lu = fk
a9:
	pS = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pS&32 != 0 {
		goto V
	}
	pT = Fn1935(m, b+496, lu, l0)
	a = m.M
V:
	pU = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pU&32 != 0 {
		goto bc
	}
	pV = Fn1935(m, ay, b2, l0)
	a = m.M
bc:
	if fe != 8192 {
		g = n
		j = h
		k = e
		l = Q
		goto a
	}
	if c <= ah {
		g = n
		j = h
		k = e
		l = Q
		goto a
	}
	bb = Q - ah
	c9 = 256
	pW = base.B2i32(uint32(bb) < uint32(c9))
	if uint32(bb) < uint32(c9) {
		goto bd
	}
	fl = c9
be:
	if fl == 0 {
		goto bf
	}
	base.MemoryFill(m, b+496, int32(32), fl)
bf:
	if uint32(bb) < uint32(c9) {
		lw = bb
		goto bg
	}
	lv = bb
bh:
	pX = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pX&32 != 0 {
		goto bi
	}
	pY = Fn1935(m, b+496, 256, l0)
	a = m.M
bi:
	fm = lv + -256
	if 255 < uint32(fm) {
		lv = fm
		goto bh
	}
	lw = fm
bg:
	pZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pZ&32 != 0 {
		g = n
		j = h
		k = e
		l = Q
		goto a
	}
	p0 = Fn1935(m, b+496, lw, l0)
	a = m.M
	g = n
	j = h
	k = e
	l = Q
	goto a
W:
	*(*uint8)(unsafe.Add(a, uint32(b)+407)) = uint8(lo)
	a5 = y
	ay = b + 407
	af = 0
	ag = 1
	a6 = cg
	a7 = 33561427
	goto h
X:
	kr = 26
	ks = aI + B<<(uint(kr)%32)>>31&9
	if uint32(kr) < uint32(d) {
		fE = u
		fF = E
		goto Y
	}
	kt = 27 - d
	ku = kt & 7
	if ku != 0 {
		goto bj
	}
	kz = kt
	fC = 4612530443357519872
	fD = 0
bk:
	if 19 < uint32(d) {
		b6 = fC
		b7 = fD
		goto bl
	}
	kA = kz
	mj = fC
	mk = fD
bm:
	aj = 0
	ak = 4612530443357519872
	Fn2133(m, b+224, mk, mj, aj, ak)
	a = m.M
	qm = *(*int64)(unsafe.Add(a, uint32(b)+224))
	qn = *(*int64)(unsafe.Add(a, uint32(b)+232))
	Fn2133(m, b+208, qm, qn, aj, ak)
	a = m.M
	qo = *(*int64)(unsafe.Add(a, uint32(b)+208))
	qp = *(*int64)(unsafe.Add(a, uint32(b)+216))
	Fn2133(m, b+192, qo, qp, aj, ak)
	a = m.M
	qq = *(*int64)(unsafe.Add(a, uint32(b)+192))
	qr = *(*int64)(unsafe.Add(a, uint32(b)+200))
	Fn2133(m, b+176, qq, qr, aj, ak)
	a = m.M
	qs = *(*int64)(unsafe.Add(a, uint32(b)+176))
	qt = *(*int64)(unsafe.Add(a, uint32(b)+184))
	Fn2133(m, b+160, qs, qt, aj, ak)
	a = m.M
	qu = *(*int64)(unsafe.Add(a, uint32(b)+160))
	qv = *(*int64)(unsafe.Add(a, uint32(b)+168))
	Fn2133(m, b+144, qu, qv, aj, ak)
	a = m.M
	qw = *(*int64)(unsafe.Add(a, uint32(b)+144))
	qx = *(*int64)(unsafe.Add(a, uint32(b)+152))
	Fn2133(m, b+128, qw, qx, aj, ak)
	a = m.M
	qy = *(*int64)(unsafe.Add(a, uint32(b)+128))
	qz = *(*int64)(unsafe.Add(a, uint32(b)+136))
	Fn2133(m, b+112, qy, qz, aj, ak)
	a = m.M
	ml = *(*int64)(unsafe.Add(a, uint32(b)+120))
	mm = *(*int64)(unsafe.Add(a, uint32(b)+112))
	kB = kA + -8
	if kB != 0 {
		kA = kB
		mj = ml
		mk = mm
		goto bm
	}
	b6 = ml
	b7 = mm
bl:
	oZ = int32(*(*uint8)(unsafe.Add(a, uint32(ks))))
	if oZ != 45 {
		goto bn
	}
	kC = b + 64
	mn = int64(-9223372036854775807 - 1)
	o0 = m.G0
	kD = 16
	bU = o0 - kD
	m.G0 = bU
	Fn2135(m, bU, E, u^mn, b7, b6^mn)
	a = m.M
	qA = *(*int64)(unsafe.Add(a, uint32(bU)+8))
	qB = *(*int64)(unsafe.Add(a, uint32(bU)))
	*(*int64)(unsafe.Add(a, uint32(kC))) = qB
	*(*int64)(unsafe.Add(a, uint32(kC)+8)) = qA
	m.G0 = bU + kD
	kE = b + 48
	qC = *(*int64)(unsafe.Add(a, uint32(b)+64))
	qD = *(*int64)(unsafe.Add(a, uint32(b)+72))
	o1 = m.G0
	kF = 16
	bV = o1 - kF
	m.G0 = bV
	Fn2135(m, bV, b7, b6, qC, qD)
	a = m.M
	qE = *(*int64)(unsafe.Add(a, uint32(bV)+8))
	qF = *(*int64)(unsafe.Add(a, uint32(bV)))
	*(*int64)(unsafe.Add(a, uint32(kE))) = qF
	*(*int64)(unsafe.Add(a, uint32(kE)+8)) = qE
	m.G0 = bV + kF
	qG = *(*int64)(unsafe.Add(a, uint32(b)+56))
	qH = *(*int64)(unsafe.Add(a, uint32(b)+48))
	fE = qG ^ int64(-9223372036854775807-1)
	fF = qH
Y:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+492))
	if cX == 0 {
		goto bo
	}
	kK = cX >> 31
	cY = cX ^ kK - kK
	kL = A
bp:
	eY = kL + -1
	eZ = 10
	kM = base.I32_div_u_s(cY, eZ)
	o4 = cY - kM*eZ | 48
	*(*uint8)(unsafe.Add(a, uint32(eY))) = uint8(o4)
	if base.B2i32(uint32(cY) < uint32(eZ)) == 0 {
		cY = kM
		kL = eY
		goto bp
	}
	e0 = eY
bq:
	kN = ab | 2
	e1 = e0 + -2
	o6 = B + 15
	*(*uint8)(unsafe.Add(a, uint32(e1))) = uint8(o6)
	if cX < 0 {
		goto br
	}
	kO = 43
bs:
	*(*uint8)(unsafe.Add(a, uint32(e0+-1))) = uint8(kO)
	bY = b + 448
	bh = fE
	fG = fF
bt:
	o7 = m.G0
	cZ = o7 - 16
	m.G0 = cZ
	kP = base.I32_wrap_i64(int64(uint64(bh) >> 48))
	kQ = kP & 32767
	if uint32(kQ) < 16383 {
		aw = 0
		goto Z
	}
	if 4294967264 < uint32(kQ+-16414) {
		goto bu
	}
	aw = base.I32_wrap_i64(bh>>63) ^ 2147483647
Z:
	m.G0 = cZ + 16
	o8 = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+uint32(_consts[99]))))
	o9 = o8 | B&32
	*(*uint8)(unsafe.Add(a, uint32(bY))) = uint8(o9)
	kT = b + 32
	pa = m.G0
	bZ = pa - 16
	m.G0 = bZ
	if aw != 0 {
		goto bv
	}
	mo = 0
	mr = mo
	ms = mo
bw:
	*(*int64)(unsafe.Add(a, uint32(kT))) = mr
	*(*int64)(unsafe.Add(a, uint32(kT)+8)) = ms
	m.G0 = bZ + 16
	e2 = 16
	kY = b + e2
	qS = *(*int64)(unsafe.Add(a, uint32(b)+32))
	qT = *(*int64)(unsafe.Add(a, uint32(b)+40))
	pb = m.G0
	b0 = pb - e2
	m.G0 = b0
	Fn2135(m, b0, fG, bh, qS, qT^int64(-9223372036854775807-1))
	a = m.M
	qU = *(*int64)(unsafe.Add(a, uint32(b0)+8))
	qV = *(*int64)(unsafe.Add(a, uint32(b0)))
	*(*int64)(unsafe.Add(a, uint32(kY))) = qV
	*(*int64)(unsafe.Add(a, uint32(kY)+8)) = qU
	m.G0 = b0 + e2
	qW = *(*int64)(unsafe.Add(a, uint32(b)+16))
	qX = *(*int64)(unsafe.Add(a, uint32(b)+24))
	r = 0
	Fn2133(m, b, qW, qX, r, 4612530443357519872)
	a = m.M
	w = *(*int64)(unsafe.Add(a, uint32(b)))
	p = *(*int64)(unsafe.Add(a, uint32(b)+8))
	fH = p & 9223372036854775807
	mt = 9223090561878065152
	if fH == mt {
		goto bx
	}
	kZ = base.B2i32(uint64(mt) < uint64(fH))
by:
	if kZ != 0 {
		a0 = 33739536
		goto j
	}
	if base.B2i32(r|w|(0|fH) == 0) == 0 {
		goto bz
	}
	a0 = 33739544
j:
	mu = *(*int64)(unsafe.Add(a, uint32(a0)))
	if mu&4294967296 == 0 {
		goto bA
	}
	k4 = base.I32_wrap_i64(mu)
bB:
	k5 = 1
	e3 = bY + k5
	if e3-(b+448) != k5 {
		c0 = e3
		goto aa
	}
	if base.B2i32(i&8 == 0)&base.B2i32(d < 1)&base.B2i32(k4 == 0) != 0 {
		c0 = e3
		goto aa
	}
	pc = 46
	*(*uint8)(unsafe.Add(a, uint32(bY)+1)) = uint8(pc)
	c0 = bY + 2
aa:
	x = 0
	fI = p & 9223372036854775807
	mv = 9223090561878065152
	if fI == mv {
		goto bC
	}
	k6 = base.B2i32(uint64(mv) < uint64(fI))
bD:
	if k6 != 0 {
		a1 = 33739536
		goto k
	}
	if base.B2i32(x|w|(0|fI) == 0) == 0 {
		goto bE
	}
	a1 = 33739544
k:
	mw = *(*int64)(unsafe.Add(a, uint32(a1)))
	if mw&4294967296 == 0 {
		goto bF
	}
	lb = base.I32_wrap_i64(mw)
bG:
	if lb != 0 {
		bY = c0
		bh = p
		fG = w
		goto bt
	}
	lc = A - e1
	ld = lc + kN
	if 2147483645-ld < d {
		goto b
	}
	b1 = c0 - (b + 448)
	if b1+-2 < d {
		goto bH
	}
	le = b1
bI:
	if d != 0 {
		goto bJ
	}
	e4 = b1
bK:
	ae = e4 + ld
	e5 = i & 73728
	if e5 != 0 {
		goto y
	}
	if c <= ae {
		goto y
	}
	a2 = c - ae
	c1 = 256
	pd = base.B2i32(uint32(a2) < uint32(c1))
	if uint32(a2) < uint32(c1) {
		goto bL
	}
	e6 = c1
bM:
	if e6 == 0 {
		goto bN
	}
	base.MemoryFill(m, b+7872, int32(32), e6)
bN:
	if uint32(a2) < uint32(c1) {
		lg = a2
		goto bO
	}
	lf = a2
bP:
	pe = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pe&32 != 0 {
		goto bQ
	}
	pf = Fn1935(m, b+7872, 256, l0)
	a = m.M
bQ:
	e7 = lf + -256
	if 255 < uint32(e7) {
		lf = e7
		goto bP
	}
	lg = e7
bO:
	pg = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pg&32 != 0 {
		goto y
	}
	ph = Fn1935(m, b+7872, lg, l0)
	a = m.M
y:
	pi = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pi&32 != 0 {
		goto bR
	}
	pj = Fn1935(m, ks, kN, l0)
	a = m.M
bR:
	if e5 != 65536 {
		goto z
	}
	if c <= ae {
		goto z
	}
	a3 = c - ae
	c2 = 256
	pk = base.B2i32(uint32(a3) < uint32(c2))
	if uint32(a3) < uint32(c2) {
		goto bS
	}
	e8 = c2
bT:
	if e8 == 0 {
		goto bU
	}
	base.MemoryFill(m, b+7872, int32(48), e8)
bU:
	if uint32(a3) < uint32(c2) {
		li = a3
		goto bV
	}
	lh = a3
bW:
	pl = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pl&32 != 0 {
		goto bX
	}
	pm = Fn1935(m, b+7872, 256, l0)
	a = m.M
bX:
	e9 = lh + -256
	if 255 < uint32(e9) {
		lh = e9
		goto bW
	}
	li = e9
bV:
	pn = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pn&32 != 0 {
		goto z
	}
	po = Fn1935(m, b+7872, li, l0)
	a = m.M
z:
	pp = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pp&32 != 0 {
		goto bY
	}
	pq = Fn1935(m, b+448, b1, l0)
	a = m.M
bY:
	ax = e4 - b1
	if ax < 1 {
		goto ab
	}
	c3 = 256
	pr = base.B2i32(uint32(ax) < uint32(c3))
	if uint32(ax) < uint32(c3) {
		goto bZ
	}
	fa = c3
b0:
	if fa == 0 {
		goto b1
	}
	base.MemoryFill(m, b+7872, int32(48), fa)
b1:
	if uint32(ax) < uint32(c3) {
		lk = ax
		goto b2
	}
	lj = ax
b3:
	ps = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ps&32 != 0 {
		goto b4
	}
	pt = Fn1935(m, b+7872, 256, l0)
	a = m.M
b4:
	fb = lj + -256
	if 255 < uint32(fb) {
		lj = fb
		goto b3
	}
	lk = fb
b2:
	pu = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pu&32 != 0 {
		goto ab
	}
	pv = Fn1935(m, b+7872, lk, l0)
	a = m.M
ab:
	pw = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pw&32 != 0 {
		goto b5
	}
	px = Fn1935(m, e1, lc, l0)
	a = m.M
b5:
	if e5 != 8192 {
		goto A
	}
	if c <= ae {
		goto A
	}
	a4 = c - ae
	c4 = 256
	py = base.B2i32(uint32(a4) < uint32(c4))
	if uint32(a4) < uint32(c4) {
		goto b6
	}
	fc = c4
b7:
	if fc == 0 {
		goto b8
	}
	base.MemoryFill(m, b+7872, int32(32), fc)
b8:
	if uint32(a4) < uint32(c4) {
		lm = a4
		goto b9
	}
	ll = a4
ca:
	pz = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pz&32 != 0 {
		goto cb
	}
	pA = Fn1935(m, b+7872, 256, l0)
	a = m.M
cb:
	fd = ll + -256
	if 255 < uint32(fd) {
		ll = fd
		goto ca
	}
	lm = fd
b9:
	pB = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pB&32 != 0 {
		goto A
	}
	pC = Fn1935(m, b+7872, lm, l0)
	a = m.M
A:
	if ae < c {
		goto cc
	}
	ln = ae
cd:
	g = n
	j = h
	k = e
	l = ln
	goto a
B:
	if ez != 8192 {
		goto C
	}
	if c <= ad {
		goto C
	}
	aZ = c - ad
	cW = 256
	oU = base.B2i32(uint32(aZ) < uint32(cW))
	if uint32(aZ) < uint32(cW) {
		goto ce
	}
	eW = cW
cf:
	if eW == 0 {
		goto cg
	}
	base.MemoryFill(m, b+7872, int32(32), eW)
cg:
	if uint32(aZ) < uint32(cW) {
		kp = aZ
		goto ch
	}
	ko = aZ
ci:
	oV = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if oV&32 != 0 {
		goto cj
	}
	oW = Fn1935(m, b+7872, 256, l0)
	a = m.M
cj:
	eX = ko + -256
	if 255 < uint32(eX) {
		ko = eX
		goto ci
	}
	kp = eX
ch:
	oX = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if oX&32 != 0 {
		goto C
	}
	oY = Fn1935(m, b+7872, kp, l0)
	a = m.M
C:
	if ad < c {
		goto ck
	}
	kq = ad
cl:
	g = n
	j = h
	k = e
	l = kq
	goto a
cm:
	if t < 0 {
		eS = t
		goto ac
	}
	if uint32(I) < uint32(J) {
		goto cn
	}
	ke = I + 4
co:
	bS = t
	cS = I
cp:
	kf = *(*int32)(unsafe.Add(a, uint32(cS)))
	if kf == 0 {
		goto cq
	}
	cT = kf
	kg = al
cr:
	eO = kg + -1
	eP = 10
	kh = base.I32_div_u_s(cT, eP)
	oE = cT - kh*eP | 48
	*(*uint8)(unsafe.Add(a, uint32(eO))) = uint8(oE)
	if base.B2i32(uint32(cT) < uint32(eP)) == 0 {
		cT = kh
		kg = eO
		goto cr
	}
	aW = eO
cs:
	if cS == I {
		goto ct
	}
	if uint32(aW) <= uint32(b+448) {
		aX = aW
		goto r
	}
	ki = aW - (b + 448)
	if ki == 0 {
		goto cu
	}
	base.MemoryFill(m, b+448, int32(48), ki)
cu:
	aX = b + 448
r:
	eR = al - aX
	oK = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if oK&32 != 0 {
		goto cv
	}
	if eR < bS {
		goto cw
	}
	kj = bS
cx:
	oL = Fn1935(m, aX, kj, l0)
	a = m.M
cv:
	cU = bS - eR
	kk = cS + 4
	if uint32(ke) <= uint32(kk) {
		eS = cU
		goto ac
	}
	if -1 < cU {
		bS = cU
		cS = kk
		goto cp
	}
	eS = cU
ac:
	eT = 18
	kl = eS + eT
	oM = m.G0
	bT = oM - 256
	m.G0 = bT
	if kl <= eT {
		goto ad
	}
	aY = kl - eT
	cV = 256
	oN = base.B2i32(uint32(aY) < uint32(cV))
	if uint32(aY) < uint32(cV) {
		goto cy
	}
	eU = cV
cz:
	if eU == 0 {
		goto cA
	}
	base.MemoryFill(m, bT, int32(48), eU)
cA:
	if uint32(aY) < uint32(cV) {
		kn = aY
		goto cB
	}
	km = aY
cC:
	oO = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if oO&32 != 0 {
		goto cD
	}
	oP = Fn1935(m, bT, 256, l0)
	a = m.M
cD:
	eV = km + -256
	if 255 < uint32(eV) {
		km = eV
		goto cC
	}
	kn = eV
cB:
	oQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if oQ&32 != 0 {
		goto ad
	}
	oR = Fn1935(m, bT, kn, l0)
	a = m.M
ad:
	m.G0 = bT + 256
	oS = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if oS&32 != 0 {
		goto B
	}
	oT = Fn1935(m, ey, A-ey, l0)
	a = m.M
	goto B
cE:
	a5 = y
	ay = g
	af = 0
	ag = d
	a6 = i
	a7 = 33561427
	goto h
f:
	*(*int32)(unsafe.Add(a, _consts[98])) = 28
	goto q
az:
	if l0 != 0 {
		bc = e
		goto g
	}
	if j != 0 {
		goto cF
	}
	bc = 0
	goto g
aC:
	ge = aA + 1
	mL = int32(*(*uint8)(unsafe.Add(a, uint32(ge))))
	aA = ge
	fQ = mL
	goto aA
aB:
	T = aA
	dg = aA
	goto R
aE:
	fZ = int32(1) << (uint(fY) % 32)
	if fZ&75913 == 0 {
		L = bj
		bm = bk
		U = fX
		goto v
	}
	f0 = fZ
	bl = bj + 1
	f1 = 0
cG:
	di = f0 | f1
	dj = int32(*(*int8)(unsafe.Add(a, uint32(bl))))
	f2 = dj + -32
	if 32 <= uint32(f2) {
		L = bl
		bm = dj
		U = di
		goto v
	}
	f3 = 1
	f4 = f3 << (uint(f2) % 32)
	if f4&75913 != 0 {
		f0 = f4
		bl = bl + f3
		f1 = di
		goto cG
	}
	L = bl
	bm = dj
	U = di
	goto v
aF:
	f9 = 0
	ga = bm + -48
	if 9 < uint32(ga) {
		s = L
		h = bi
		am = U
		c = f9
		goto p
	}
	aC = L
	aD = ga
	cb = f9
ae:
	if 214748364 < uint32(cb) {
		goto cH
	}
	cc = cb * 10
	mI = base.B2i32(uint32(cc^2147483647) < uint32(aD))
	if uint32(cc^2147483647) < uint32(aD) {
		goto cI
	}
	dn = cc + aD
cJ:
	mJ = int32(*(*int8)(unsafe.Add(a, uint32(aC)+1)))
	gb = aC + 1
	gc = mJ + -48
	if uint32(gc) < 10 {
		aC = gb
		aD = gc
		cb = dn
		goto ae
	}
	if uint32(cc^2147483647) < uint32(aD) {
		goto b
	}
	s = gb
	h = bi
	am = U
	c = dn
	goto p
U:
	if bi != 0 {
		goto f
	}
	f6 = L + 1
	if l0 != 0 {
		goto cK
	}
	f7 = 0
	s = f6
	h = f7
	am = U
	c = f7
	goto p
aG:
	mG = *(*int32)(unsafe.Add(a, uint32(l3+dk<<4)))
	f5 = mG
	goto aH
cK:
	f8 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = f8 + 4
	mH = *(*int32)(unsafe.Add(a, uint32(f8)))
	dl = f6
	dm = 0
	ca = mH
	goto aI
cH:
	mK = int32(*(*int8)(unsafe.Add(a, uint32(aC)+1)))
	gd = mK + -48
	if uint32(gd) < 10 {
		aC = aC + 1
		aD = gd
		cb = -1
		goto ae
	}
	goto b
cI:
	dn = -1
	goto cJ
cF:
	gf = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if gf != 0 {
		goto cL
	}
	N = 1
c:
	do = N << 2
cM:
	mM = *(*int32)(unsafe.Add(a, uint32(l4+do)))
	if mM != 0 {
		goto f
	}
	gp = do + 4
	if gp != 40 {
		do = gp
		goto cM
	}
	bc = 1
	goto g
cL:
	Fn1944(m, l3+16, gf, l2)
	a = m.M
	gg = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if gg == 0 {
		N = 2
		goto c
	}
	Fn1944(m, l3+32, gg, l2)
	a = m.M
	gh = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if gh == 0 {
		N = 3
		goto c
	}
	Fn1944(m, l3+48, gh, l2)
	a = m.M
	gi = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	if gi == 0 {
		N = 4
		goto c
	}
	Fn1944(m, l3+64, gi, l2)
	a = m.M
	gj = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	if gj == 0 {
		N = 5
		goto c
	}
	Fn1944(m, l3+80, gj, l2)
	a = m.M
	gk = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	if gk == 0 {
		N = 6
		goto c
	}
	Fn1944(m, l3+96, gk, l2)
	a = m.M
	gl = *(*int32)(unsafe.Add(a, uint32(l4)+28))
	if gl == 0 {
		N = 7
		goto c
	}
	Fn1944(m, l3+112, gl, l2)
	a = m.M
	gm = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	if gm == 0 {
		N = 8
		goto c
	}
	Fn1944(m, l3+128, gm, l2)
	a = m.M
	gn = *(*int32)(unsafe.Add(a, uint32(l4)+36))
	if gn == 0 {
		N = 9
		goto c
	}
	Fn1944(m, l3+144, gn, l2)
	a = m.M
	bc = 1
	goto g
aJ:
	gq = int32(*(*int8)(unsafe.Add(a, uint32(s)+1)))
	if gq != 42 {
		goto cN
	}
	mO = int32(*(*int8)(unsafe.Add(a, uint32(s)+2)))
	dp = mO + -48
	if 9 < uint32(dp) {
		goto af
	}
	mP = int32(*(*uint8)(unsafe.Add(a, uint32(s)+3)))
	if mP != 36 {
		goto af
	}
	if l0 != 0 {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(l4+dp<<2))) = 10
	an = s + 4
	d = 0
	O = 1
	goto e
cN:
	gw = s + 1
	gx = gq + -48
	if uint32(gx) <= 9 {
		goto cP
	}
	an = gw
	d = 0
	O = 1
	goto e
af:
	if h != 0 {
		goto f
	}
	gt = s + 2
	if l0 != 0 {
		goto cQ
	}
	an = gt
	d = 0
	O = 1
	goto e
cO:
	gr = 4
	gs = *(*int32)(unsafe.Add(a, uint32(l3+dp<<(uint(gr)%32))))
	an = s + gr
	d = gs
	O = base.B2i32(-1 < gs)
	goto e
cQ:
	gu = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = gu + 4
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	an = gt
	d = gv
	O = base.B2i32(-1 < gv)
	goto e
cP:
	gy = gw
	dq = 0
	dr = gx
cR:
	if 214748364 < uint32(dq) {
		ds = -1
		goto cS
	}
	gz = dq * 10
	if uint32(gz^2147483647) < uint32(dr) {
		goto cT
	}
	gA = gz + dr
cU:
	ds = gA
cS:
	gB = 1
	dt = gy + gB
	mQ = int32(*(*int8)(unsafe.Add(a, uint32(dt))))
	gC = mQ + -48
	if uint32(gC) < 10 {
		gy = dt
		dq = ds
		dr = gC
		goto cR
	}
	an = dt
	d = ds
	O = gB
	goto e
cT:
	gA = -1
	goto cU
D:
	cf = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cf&32 != 0 {
		goto q
	}
	cg = am & -65537
	if am&8192 != 0 {
		goto cV
	}
	i = am
cW:
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(cd+0))))
	du = base.I32_extend8_s(gG)
	if gG&15 == 3 {
		goto cX
	}
	gH = du
cY:
	if ce != 0 {
		goto cZ
	}
	B = du
c0:
	switch B + -65 {
	case 0, 4, 5, 6, 32, 36, 37, 38:
		goto c1
	default:
		goto cE
	case 2:
		goto c2
	case 18:
		goto c3
	case 23, 55:
		ch = d
		bn = i
		dv = B
		goto ag
	case 34:
		goto c4
	case 35, 40:
		goto c5
	case 44:
		goto c6
	case 45:
		goto c7
	case 46:
		goto c8
	case 47:
		goto c9
	case 50:
		goto da
	case 52:
		goto db
	}
aL:
	if -1 < aB {
		goto f
	}
	gF = 0
	if l0 == gF {
		g = n
		j = h
		k = e
		l = gF
		goto a
	}
	goto D
aM:
	if l0 != 0 {
		goto dc
	}
	bc = 0
	goto g
aN:
	gE = l3 + aB<<4
	p1 = *(*int64)(unsafe.Add(a, uint32(gE)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = p1
	p2 = *(*int64)(unsafe.Add(a, uint32(gE)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = p2
	goto D
dc:
	Fn1944(m, b+416, aE, l2)
	a = m.M
	goto D
cV:
	i = cg
	goto cW
c1:
	nx = base.B2i32(d < 0)
	if O&nx != 0 {
		goto b
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+416))
	dc = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = 0
	if -1 < dc {
		goto dd
	}
	f = dc ^ int64(-9223372036854775807-1)
	ab = 1
	cr = 0
	aI = 33561437
ah:
	be = 0
	R = 9223090561878065152
	fr = f & 9223372036854775807
	if fr == R {
		goto de
	}
	hn = base.B2i32(uint64(R) < uint64(fr))
df:
	if hn != 0 {
		aJ = 33739536
		goto l
	}
	if base.B2i32(be|o|(9223090561878065152|fr) == 0) == 0 {
		goto dg
	}
	aJ = 33739544
l:
	lF = *(*int64)(unsafe.Add(a, uint32(aJ)))
	if lF&4294967296 == 0 {
		goto dh
	}
	hs = base.I32_wrap_i64(lF)
di:
	lG = 9223090561878065152
	lH = f & 9223372036854775807
	if lH == lG {
		goto dj
	}
	ht = base.B2i32(uint64(lG) < uint64(lH))
dk:
	hu = 0
	if base.B2i32(ht|0 == hu)&base.B2i32(hs != hu) != 0 {
		goto dl
	}
	lI = f & 9223372036854775807
	lJ = 9223090561878065152
	if lI == lJ {
		goto dm
	}
	hv = base.B2i32(uint64(lJ) < uint64(lI))
dn:
	lK = f & 9223372036854775807
	lL = 9223090561878065152
	if lK == lL {
		goto do
	}
	hw = base.B2i32(uint64(lL) < uint64(lK))
dp:
	aK = ab + 3
	if i&8192 != 0 {
		bw = cf
		goto E
	}
	if uint32(c) <= uint32(aK) {
		bw = cf
		goto E
	}
	aL = c - aK
	cs = 256
	ny = base.B2i32(uint32(aL) < uint32(cs))
	if uint32(aL) < uint32(cs) {
		goto dq
	}
	dU = cs
dr:
	if dU == 0 {
		goto ds
	}
	base.MemoryFill(m, b+7872, int32(32), dU)
ds:
	if uint32(aL) < uint32(cs) {
		hy = aL
		dW = cf
		goto dt
	}
	hx = aL
du:
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if nz&32 != 0 {
		goto dv
	}
	nA = Fn1935(m, b+7872, 256, l0)
	a = m.M
dv:
	dV = hx + -256
	if 255 < uint32(dV) {
		hx = dV
		goto du
	}
	nB = *(*int32)(unsafe.Add(a, uint32(l0)))
	hy = dV
	dW = nB
dt:
	if dW&32 != 0 {
		bw = dW
		goto E
	}
	nC = Fn1935(m, b+7872, hy, l0)
	a = m.M
	nD = *(*int32)(unsafe.Add(a, uint32(l0)))
	bw = nD
E:
	if bw&32 != 0 {
		hz = bw
		goto dw
	}
	nE = Fn1935(m, aI, ab, l0)
	a = m.M
	nF = *(*int32)(unsafe.Add(a, uint32(l0)))
	hz = nF
dw:
	if hz&32 != 0 {
		goto dx
	}
	hA = B & 32
	if hA != 0 {
		goto dy
	}
	hB = 33561739
dz:
	if hA != 0 {
		goto dA
	}
	hC = 33561743
dB:
	if hv|hw != 0 {
		goto dC
	}
	hD = hC
dD:
	nG = Fn1935(m, hD, 3, l0)
	a = m.M
dx:
	if i&73728 != 8192 {
		goto F
	}
	if uint32(c) <= uint32(aK) {
		goto F
	}
	aM = c - aK
	ct = 256
	nH = base.B2i32(uint32(aM) < uint32(ct))
	if uint32(aM) < uint32(ct) {
		goto dE
	}
	dX = ct
dF:
	if dX == 0 {
		goto dG
	}
	base.MemoryFill(m, b+7872, int32(32), dX)
dG:
	if uint32(aM) < uint32(ct) {
		hF = aM
		goto dH
	}
	hE = aM
dI:
	nI = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if nI&32 != 0 {
		goto dJ
	}
	nJ = Fn1935(m, b+7872, 256, l0)
	a = m.M
dJ:
	dY = hE + -256
	if 255 < uint32(dY) {
		hE = dY
		goto dI
	}
	hF = dY
dH:
	nK = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if nK&32 != 0 {
		goto F
	}
	nL = Fn1935(m, b+7872, hF, l0)
	a = m.M
F:
	if uint32(aK) < uint32(c) {
		goto dK
	}
	hG = aK
dL:
	g = n
	j = h
	k = e
	l = hG
	goto a
m:
	nr = m.G0
	bv = nr - 256
	m.G0 = bv
	if c <= aa {
		goto G
	}
	if (i^8192)&73728 != 0 {
		goto G
	}
	aH = c - aa
	cq = 256
	ns = base.B2i32(uint32(aH) < uint32(cq))
	if uint32(aH) < uint32(cq) {
		goto dM
	}
	dR = cq
dN:
	if dR == 0 {
		goto dO
	}
	base.MemoryFill(m, bv, int32(32), dR)
dO:
	if uint32(aH) < uint32(cq) {
		hk = aH
		goto dP
	}
	hj = aH
dQ:
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if nt&32 != 0 {
		goto dR
	}
	nu = Fn1935(m, bv, 256, l0)
	a = m.M
dR:
	dS = hj + -256
	if 255 < uint32(dS) {
		hj = dS
		goto dQ
	}
	hk = dS
dP:
	nv = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if nv&32 != 0 {
		goto G
	}
	nw = Fn1935(m, bv, hk, l0)
	a = m.M
G:
	m.G0 = bv + 256
	if aa < c {
		goto dS
	}
	hl = aa
dT:
	g = n
	j = h
	k = e
	l = hl
	goto a
ai:
	bt = 0
	dK = dI
dU:
	hc = *(*int32)(unsafe.Add(a, uint32(dK)))
	if hc == 0 {
		C = bt
		goto aj
	}
	hd = b + 372
	if hd != 0 {
		goto dV
	}
	co = 0
dW:
	if co < 0 {
		goto q
	}
	if uint32(dJ-bt) < uint32(co) {
		C = bt
		goto aj
	}
	dL = co + bt
	if uint32(dL) < uint32(dJ) {
		bt = dL
		dK = dK + 4
		goto dU
	}
	C = dL
aj:
	if C < 0 {
		goto b
	}
	ni = m.G0
	bu = ni - 256
	m.G0 = bu
	if c <= C {
		goto H
	}
	if i&73728 != 0 {
		goto H
	}
	aG = c - C
	cp = 256
	nj = base.B2i32(uint32(aG) < uint32(cp))
	if uint32(aG) < uint32(cp) {
		goto dX
	}
	dM = cp
dY:
	if dM == 0 {
		goto dZ
	}
	base.MemoryFill(m, bu, int32(32), dM)
dZ:
	if uint32(aG) < uint32(cp) {
		hf = aG
		goto d0
	}
	he = aG
d1:
	nk = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if nk&32 != 0 {
		goto d2
	}
	nl = Fn1935(m, bu, 256, l0)
	a = m.M
d2:
	dN = he + -256
	if 255 < uint32(dN) {
		he = dN
		goto d1
	}
	hf = dN
d0:
	nm = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if nm&32 != 0 {
		goto H
	}
	nn = Fn1935(m, bu, hf, l0)
	a = m.M
H:
	m.G0 = bu + 256
	if C != 0 {
		goto d3
	}
	aa = 0
	goto m
d4:
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = 0
	*(*uint32)(unsafe.Add(a, uint32(b)+376)) = uint32(lE)
	hb = b + 376
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = hb
	dI = hb
	dJ = -1
	goto ai
c3:
	if d == 0 {
		goto d5
	}
	na = *(*int32)(unsafe.Add(a, uint32(b)+416))
	dI = na
	dJ = d
	goto ai
c2:
	lE = *(*int64)(unsafe.Add(a, uint32(b)+416))
	if base.B2i32(lE == 0) == 0 {
		goto d4
	}
	lo = 0
	goto W
ak:
	g5 = 2147483647
	if uint32(d) < uint32(g5) {
		goto d6
	}
	cl = g5
d7:
	dD = 0
	if cl == dD {
		br = dD
		goto al
	}
	cm = dD
d8:
	m8 = int32(*(*uint8)(unsafe.Add(a, uint32(bq+cm))))
	if m8 == 0 {
		br = cm
		goto al
	}
	g6 = cm + 1
	if cl != g6 {
		cm = g6
		goto d8
	}
	br = cl
al:
	dE = bq + br
	g7 = 0
	g8 = 33561427
	if -1 < d {
		a5 = dE
		ay = bq
		af = g7
		ag = br
		a6 = cg
		a7 = g8
		goto h
	}
	m9 = int32(*(*uint8)(unsafe.Add(a, uint32(dE))))
	if m9 == 0 {
		a5 = dE
		ay = bq
		af = g7
		ag = br
		a6 = cg
		a7 = g8
		goto h
	}
	goto b
da:
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if g3 != 0 {
		goto d9
	}
	g4 = 33561753
ea:
	bq = g4
	goto ak
c6:
	m4 = 0
	gY = *(*int32)(unsafe.Add(a, _consts[98]))
	gZ = *(*int32)(unsafe.Add(a, _consts[100]))
	if gZ != 0 {
		g1 = gZ
		goto eb
	}
	g0 = 33740036
	*(*int32)(unsafe.Add(a, _consts[100])) = g0
	g1 = g0
eb:
	if 76 < uint32(gY) {
		goto ec
	}
	g2 = gY
ed:
	m5 = int32(*(*uint16)(unsafe.Add(a, uint32(g2<<1)+uint32(_consts[101]))))
	m6 = *(*int32)(unsafe.Add(a, uint32(g1)+20))
	m7 = Fn1938(m, m5+33722624, m6)
	a = m.M
	bq = m7
	goto ak
c4:
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+416)))
	lo = m3
	goto W
d:
	if O&base.B2i32(G < 0) != 0 {
		goto b
	}
	if O != 0 {
		goto ee
	}
	dC = Y
ef:
	lD = *(*int64)(unsafe.Add(a, uint32(b)+416))
	if lD != 0 {
		goto am
	}
	if G != 0 {
		goto am
	}
	a5 = y
	ay = y
	af = X
	ag = 0
	a6 = dC
	a7 = Z
	goto h
s:
	if 4294967296 <= uint64(bd) {
		goto eg
	}
	dA = y
	fq = bd
eh:
	if fq == 0 {
		W = dA
		X = bo
		G = d
		Y = i
		Z = bp
		goto d
	}
	ck = base.I32_wrap_i64(fq)
	gT = dA
ei:
	dB = gT + -1
	gU = 10
	gV = base.I32_div_u_s(ck, gU)
	m2 = ck - gV*gU | 48
	*(*uint8)(unsafe.Add(a, uint32(dB))) = uint8(m2)
	if 9 < uint32(ck) {
		ck = gV
		gT = dB
		goto ei
	}
	W = dB
	X = bo
	G = d
	Y = i
	Z = bp
	goto d
c5:
	da = *(*int64)(unsafe.Add(a, uint32(b)+416))
	if -1 < da {
		goto ej
	}
	lB = 0 - da
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = lB
	bo = 1
	bp = 33561427
	bd = lB
	goto s
c8:
	lz = *(*int64)(unsafe.Add(a, uint32(b)+416))
	if lz == 0 {
		cj = y
		goto ek
	}
	gM = y
	fo = lz
el:
	dx = gM + -1
	m0 = base.I32_wrap_i64(fo)&7 | 48
	*(*uint8)(unsafe.Add(a, uint32(dx))) = uint8(m0)
	lA = int64(uint64(fo) >> 3)
	if lA != 0 {
		gM = dx
		fo = lA
		goto el
	}
	cj = dx
ek:
	dy = 0
	gN = 33561427
	if i&8 == dy {
		W = cj
		X = dy
		G = d
		Y = i
		Z = gN
		goto d
	}
	gO = b + 409 - cj
	if gO < d {
		goto em
	}
	gP = gO
en:
	W = cj
	X = dy
	G = gP
	Y = i
	Z = gN
	goto d
ag:
	dw = 0
	gK = 33561427
	lx = *(*int64)(unsafe.Add(a, uint32(b)+416))
	if base.B2i32(lx == 0) == dw {
		goto eo
	}
	W = y
	X = dw
	G = ch
	Y = bn
	Z = gK
	goto d
c9:
	gI = 8
	if uint32(gI) < uint32(d) {
		goto ep
	}
	gJ = gI
eq:
	ch = gJ
	bn = i | 8
	dv = 120
	goto ag
c7:
	V = 0
	switch ce {
	case 0:
		goto er
	case 1:
		goto es
	case 2:
		goto et
	case 3:
		goto eu
	case 4:
		goto ev
	default:
		g = n
		j = h
		k = e
		l = V
		goto a
	case 6:
		goto ew
	case 7:
		goto ex
	}
db:
	p3 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	bo = 0
	bp = 33561427
	bd = p3
	goto s
cX:
	gH = du & -45
	goto cY
cZ:
	B = gH
	goto c0
ex:
	mX = *(*int32)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(mX))) = base.I64_extend_i32_s(e)
	g = n
	j = h
	k = e
	l = V
	goto a
ew:
	mW = *(*int32)(unsafe.Add(a, uint32(b)+416))
	*(*int32)(unsafe.Add(a, uint32(mW))) = e
	g = n
	j = h
	k = e
	l = V
	goto a
ev:
	mV = *(*int32)(unsafe.Add(a, uint32(b)+416))
	*(*uint8)(unsafe.Add(a, uint32(mV))) = uint8(e)
	g = n
	j = h
	k = e
	l = V
	goto a
eu:
	mU = *(*int32)(unsafe.Add(a, uint32(b)+416))
	*(*uint16)(unsafe.Add(a, uint32(mU))) = uint16(e)
	g = n
	j = h
	k = e
	l = V
	goto a
et:
	mT = *(*int32)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(mT))) = base.I64_extend_i32_s(e)
	g = n
	j = h
	k = e
	l = V
	goto a
es:
	mS = *(*int32)(unsafe.Add(a, uint32(b)+416))
	*(*int32)(unsafe.Add(a, uint32(mS))) = e
	g = n
	j = h
	k = e
	l = V
	goto a
er:
	mR = *(*int32)(unsafe.Add(a, uint32(b)+416))
	*(*int32)(unsafe.Add(a, uint32(mR))) = e
	g = n
	j = h
	k = e
	l = V
	goto a
ep:
	gJ = d
	goto eq
eo:
	gL = y
	fn = lx
ey:
	ci = gL + -1
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(fn)&15)+uint32(_consts[99]))))
	mZ = mY | dv&32
	*(*uint8)(unsafe.Add(a, uint32(ci))) = uint8(mZ)
	ly = int64(uint64(fn) >> 4)
	if ly != 0 {
		gL = ci
		fn = ly
		goto ey
	}
	if bn&8 == 0 {
		W = ci
		X = dw
		G = ch
		Y = bn
		Z = gK
		goto d
	}
	W = ci
	X = 2
	G = ch
	Y = bn
	Z = int32(uint32(dv)>>4) + 33561427
	goto d
em:
	gP = d
	goto en
ej:
	if i&2048 != 0 {
		bo = 1
		bp = 33561428
		bd = da
		goto s
	}
	gQ = i & 1
	if gQ != 0 {
		goto ez
	}
	gR = 33561427
eA:
	bo = gQ
	bp = gR
	bd = da
	goto s
ez:
	gR = 33561429
	goto eA
eg:
	gS = y
	db = bd
eB:
	dz = gS + -1
	lC = 10
	fp = base.I64_div_u_s(db, lC)
	m1 = base.I32_wrap_i64(db-fp*lC) | 48
	*(*uint8)(unsafe.Add(a, uint32(dz))) = uint8(m1)
	if 42949672959 < uint64(db) {
		gS = dz
		db = fp
		goto eB
	}
	dA = dz
	fq = fp
	goto eh
ee:
	dC = Y & -65537
	goto ef
am:
	gW = y - W + base.B2i32(lD == 0)
	if gW < G {
		goto eC
	}
	gX = gW
eD:
	a5 = y
	ay = W
	af = X
	ag = gX
	a6 = dC
	a7 = Z
	goto h
eC:
	gX = G
	goto eD
ec:
	g2 = 0
	goto ed
d9:
	g4 = g3
	goto ea
d6:
	cl = d
	goto d7
d5:
	dF = 0
	nb = m.G0
	bs = nb - 256
	m.G0 = bs
	if c <= dF {
		goto I
	}
	if i&73728 != 0 {
		goto I
	}
	aF = c - dF
	cn = 256
	nc = base.B2i32(uint32(aF) < uint32(cn))
	if uint32(aF) < uint32(cn) {
		goto eE
	}
	dG = cn
eF:
	if dG == 0 {
		goto eG
	}
	base.MemoryFill(m, bs, int32(32), dG)
eG:
	if uint32(aF) < uint32(cn) {
		ha = aF
		goto eH
	}
	g9 = aF
eI:
	nd = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if nd&32 != 0 {
		goto eJ
	}
	ne = Fn1935(m, bs, 256, l0)
	a = m.M
eJ:
	dH = g9 + -256
	if 255 < uint32(dH) {
		g9 = dH
		goto eI
	}
	ha = dH
eH:
	nf = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if nf&32 != 0 {
		goto I
	}
	ng = Fn1935(m, bs, ha, l0)
	a = m.M
I:
	m.G0 = bs + 256
	aa = dF
	goto m
eE:
	dG = aF
	goto eF
dV:
	nh = Fn1940(m, hd, hc, 0)
	a = m.M
	co = nh
	goto dW
dX:
	dM = aG
	goto dY
d3:
	hg = 0
	dO = dI
eK:
	hh = *(*int32)(unsafe.Add(a, uint32(dO)))
	if hh == 0 {
		aa = C
		goto m
	}
	hi = b + 372
	if hi != 0 {
		goto eL
	}
	dP = 0
eM:
	dQ = dP + hg
	if uint32(C) < uint32(dQ) {
		aa = C
		goto m
	}
	np = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if np&32 != 0 {
		goto eN
	}
	nq = Fn1935(m, b+372, dP, l0)
	a = m.M
eN:
	if uint32(dQ) < uint32(C) {
		hg = dQ
		dO = dO + 4
		goto eK
	}
	aa = C
	goto m
eL:
	no = Fn1940(m, hi, hh, 0)
	a = m.M
	dP = no
	goto eM
dM:
	dR = aH
	goto dN
dS:
	hl = c
	goto dT
dd:
	if i&2048 != 0 {
		f = dc
		ab = 1
		cr = 0
		aI = 33561440
		goto ah
	}
	dT = i & 1
	if dT != 0 {
		goto eO
	}
	hm = 33561438
eP:
	f = dc
	ab = dT
	cr = base.B2i32(dT == 0)
	aI = hm
	goto ah
eO:
	hm = 33561443
	goto eP
de:
	hn = base.B2i32(o != be)
	goto df
dg:
	if R&f < 0 {
		goto eQ
	}
	if f == R {
		goto eR
	}
	ho = base.B2i32(f < R)
eS:
	if ho == 0 {
		goto eT
	}
	aJ = 33739552
	goto l
eU:
	if o^be|(f^R) == 0 {
		goto eV
	}
	hr = 33739560
eW:
	aJ = hr
	goto l
eT:
	if o^be|(f^R) == 0 {
		goto eX
	}
	hq = 33739560
eY:
	aJ = hq
	goto l
eQ:
	if f == R {
		goto eZ
	}
	hp = base.B2i32(R < f)
e0:
	if hp == 0 {
		goto eU
	}
	aJ = 33739552
	goto l
eR:
	ho = base.B2i32(uint64(o) < uint64(be))
	goto eS
eZ:
	hp = base.B2i32(uint64(be) < uint64(o))
	goto e0
eX:
	hq = 33739544
	goto eY
eV:
	hr = 33739544
	goto eW
dh:
	hs = 1
	goto di
dl:
	hH = b + 352
	nM = m.G0
	bx = nM - 16
	m.G0 = bx
	nN = Fn2137(m, o, f, o, f)
	a = m.M
	if nN == 0 {
		goto e1
	}
	b3 = o
	b4 = f
	bz = 0
t:
	*(*int32)(unsafe.Add(a, uint32(b+492))) = bz
	*(*int64)(unsafe.Add(a, uint32(hH)+8)) = b4
	*(*int64)(unsafe.Add(a, uint32(hH))) = b3
	m.G0 = bx + 16
	hM = b + 336
	lR = *(*int64)(unsafe.Add(a, uint32(b)+352))
	lS = *(*int64)(unsafe.Add(a, uint32(b)+360))
	nP = m.G0
	hN = 16
	bA = nP - hN
	m.G0 = bA
	Fn2135(m, bA, lR, lS, lR, lS)
	a = m.M
	p6 = *(*int64)(unsafe.Add(a, uint32(bA)+8))
	p7 = *(*int64)(unsafe.Add(a, uint32(bA)))
	*(*int64)(unsafe.Add(a, uint32(hM))) = p7
	*(*int64)(unsafe.Add(a, uint32(hM)+8)) = p6
	m.G0 = bA + hN
	E = *(*int64)(unsafe.Add(a, uint32(b)+336))
	u = *(*int64)(unsafe.Add(a, uint32(b)+344))
	v = 0
	fs = u & 9223372036854775807
	lT = 9223090561878065152
	if fs == lT {
		goto e2
	}
	hO = base.B2i32(uint64(lT) < uint64(fs))
e3:
	if hO != 0 {
		aN = 33739536
		goto n
	}
	if base.B2i32(v|E|(0|fs) == 0) == 0 {
		goto e4
	}
	aN = 33739544
n:
	lU = *(*int64)(unsafe.Add(a, uint32(aN)))
	if lU&4294967296 == 0 {
		goto e5
	}
	hT = base.I32_wrap_i64(lU)
e6:
	if hT == 0 {
		goto e7
	}
	hU = *(*int32)(unsafe.Add(a, uint32(b)+492))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = hU + -1
	hV = B | 32
	if hV != 97 {
		goto e8
	}
	goto X
dj:
	ht = base.B2i32(o != 0)
	goto dk
dm:
	hv = base.B2i32(o != 0)
	goto dn
do:
	hw = base.B2i32(o != 0)
	goto dp
dq:
	dU = aL
	goto dr
dy:
	hB = 33561541
	goto dz
dA:
	hC = 33561577
	goto dB
dC:
	hD = hB
	goto dD
dE:
	dX = aM
	goto dF
dK:
	hG = c
	goto dL
e1:
	hI = 0
	hJ = base.I32_wrap_i64(int64(uint64(f) >> 48))
	hK = 32767
	hL = hJ & hK
	if hL == hK {
		b3 = o
		b4 = f
		bz = hI
		goto t
	}
	if hL != 0 {
		goto e9
	}
	if o|f&281474976710655 == 0 {
		b3 = o
		b4 = f
		bz = hI
		goto t
	}
	lM = 16
	lN = f<<(uint(lM)%64) | int64(uint64(o)>>48)
	if lN != 0 {
		goto fa
	}
	lO = base.I64_clz(o<<(uint(lM)%64)) + 64
fb:
	by = base.I32_wrap_i64(lO)
	cu = 127
	Fn2150(m, bx, o, f, (by+1)&cu)
	a = m.M
	p4 = *(*int64)(unsafe.Add(a, uint32(bx)))
	nO = base.B2i32(uint32(by&cu) < 111)
	if uint32(by&cu) < 111 {
		goto fc
	}
	lP = 0
fd:
	p5 = *(*int64)(unsafe.Add(a, uint32(bx)+8))
	if uint32(by&cu) < 111 {
		goto fe
	}
	lQ = 0
ff:
	b3 = lP
	b4 = f&int64(-9223372036854775807-1) | lQ | 4611123068473966592
	bz = -16382 - by
	goto t
e9:
	b3 = o
	b4 = f&-9223090561878065153 | 4611123068473966592
	bz = hJ&32767 + -16382
	goto t
fa:
	lO = base.I64_clz(lN)
	goto fb
fc:
	lP = p4
	goto fd
fe:
	lQ = p5 & 281474976710655
	goto ff
an:
	cv = 0
	nR = base.B2i32(ao < cv)
	if ao < cv {
		goto fg
	}
	h0 = 6912
fh:
	D = b + 496 + h0
	dZ = D
	b5 = lV
	ft = lW
fi:
	h1 = 0
	nS = m.G0
	cw = nS - 16
	m.G0 = cw
	if b5 < 0 {
		aq = h1
		goto J
	}
	h2 = base.I32_wrap_i64(int64(uint64(b5) >> 48))
	h3 = h2 & 32767
	if uint32(h3) < 16383 {
		aq = h1
		goto J
	}
	if uint32(h3+-16415) < 4294967264 {
		aq = -1
		goto J
	}
	Fn2149(m, cw, ft, b5&281474976710655|281474976710656, (111-h2)&127)
	a = m.M
	nT = *(*int32)(unsafe.Add(a, uint32(cw)))
	aq = nT
J:
	m.G0 = cw + 16
	*(*int32)(unsafe.Add(a, uint32(dZ))) = aq
	h4 = b + 304
	nU = m.G0
	bC = nU - 16
	m.G0 = bC
	if aq != 0 {
		goto fj
	}
	lX = 0
	lY = lX
	lZ = lX
fk:
	*(*int64)(unsafe.Add(a, uint32(h4))) = lY
	*(*int64)(unsafe.Add(a, uint32(h4)+8)) = lZ
	m.G0 = bC + 16
	h6 = b + 288
	qc = *(*int64)(unsafe.Add(a, uint32(b)+304))
	qd = *(*int64)(unsafe.Add(a, uint32(b)+312))
	nV = m.G0
	h7 = 16
	bD = nV - h7
	m.G0 = bD
	Fn2135(m, bD, ft, b5, qc, qd^int64(-9223372036854775807-1))
	a = m.M
	qe = *(*int64)(unsafe.Add(a, uint32(bD)+8))
	qf = *(*int64)(unsafe.Add(a, uint32(bD)))
	*(*int64)(unsafe.Add(a, uint32(h6))) = qf
	*(*int64)(unsafe.Add(a, uint32(h6)+8)) = qe
	m.G0 = bD + h7
	qg = *(*int64)(unsafe.Add(a, uint32(b)+288))
	qh = *(*int64)(unsafe.Add(a, uint32(b)+296))
	q = 0
	Fn2133(m, b+272, qg, qh, q, 4619810130798575616)
	a = m.M
	d0 = dZ + 4
	az = *(*int64)(unsafe.Add(a, uint32(b)+272))
	S = *(*int64)(unsafe.Add(a, uint32(b)+280))
	fu = S & 9223372036854775807
	l5 = 9223090561878065152
	if fu == l5 {
		goto fl
	}
	h8 = base.B2i32(uint64(l5) < uint64(fu))
fm:
	if h8 != 0 {
		aO = 33739536
		goto o
	}
	if base.B2i32(q|az|(0|fu) == 0) == 0 {
		goto fn
	}
	aO = 33739544
o:
	l6 = *(*int64)(unsafe.Add(a, uint32(aO)))
	if l6&4294967296 == 0 {
		goto fo
	}
	id = base.I32_wrap_i64(l6)
fp:
	if id != 0 {
		dZ = d0
		b5 = S
		ft = az
		goto fi
	}
	if 1 <= ao {
		goto fq
	}
	d4 = d0
	d5 = D
	d6 = ao
fr:
	if -1 < d6 {
		ac = d4
		H = d5
		goto fs
	}
	nY = base.I32_div_u_s(ap+45, int32(9))
	ik = nY + 1
	ar = d4
	aQ = d5
	il = d6
ft:
	im = 0 - il
	in = 9
	if uint32(im) < uint32(in) {
		goto fu
	}
	bG = in
fv:
	if uint32(aQ) < uint32(ar) {
		goto fw
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if nZ != 0 {
		goto fx
	}
	io = 4
fy:
	cA = ar
	d9 = io
ao:
	n1 = *(*int32)(unsafe.Add(a, uint32(b)+492))
	ea = n1 + bG
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = ea
	eb = aQ + d9
	if bB == 102 {
		goto fz
	}
	ec = eb
fA:
	it = 2
	if ik < (cA-ec)>>(uint(it)%32) {
		goto fB
	}
	ed = cA
fC:
	if ea < 0 {
		ar = ed
		aQ = eb
		il = ea
		goto ft
	}
	ac = ed
	H = eb
fs:
	if uint32(ac) <= uint32(H) {
		aR = 0
		goto ap
	}
	iu = (D - H) >> 2 * 9
	iv = *(*int32)(unsafe.Add(a, uint32(H)))
	if uint32(iv) < 10 {
		aR = iu
		goto ap
	}
	iw = 10
	ix = iu
fD:
	iy = ix + 1
	iz = iw * 10
	if uint32(iz) <= uint32(iv) {
		iw = iz
		ix = iy
		goto fD
	}
	aR = iy
ap:
	if bB == 102 {
		goto fE
	}
	iA = aR
fF:
	n2 = base.B2i32(bB == 103)
	iB = ap - iA - base.B2i32(ap != 0)&n2
	if (ac-D)>>2*9+-9 <= iB {
		ek = ac
		I = H
		z = aR
		goto fG
	}
	if ao < cv {
		goto fH
	}
	ee = -58620
fI:
	iC = iB + 147456
	iD = 9
	iE = base.I32_div_s(iC, iD)
	iF = iE << 2
	P = b + 496 + ee + iF
	ef = iC - iE*iD
	if 7 < ef {
		as = 10
		goto aq
	}
	iG = 8 - ef
	iH = 7
	iI = iG & iH
	if uint32(ef+-1) < uint32(iH) {
		iM = 10
		goto fJ
	}
	iJ = 10
	iK = iG & -8
fK:
	eg = iJ * 100000000
	iL = iK + -8
	if iL != 0 {
		iJ = eg
		iK = iL
		goto fK
	}
	if iI == 0 {
		as = eg
		goto aq
	}
	iM = eg
fJ:
	iN = iM
	iO = iI
fL:
	iP = iN * 10
	iQ = iO + -1
	if iQ != 0 {
		iN = iP
		iO = iQ
		goto fL
	}
	as = iP
aq:
	iR = P + 4
	eh = *(*int32)(unsafe.Add(a, uint32(P)))
	iS = base.I32_div_u_s(eh, as)
	cB = eh - iS*as
	if cB != 0 {
		goto fM
	}
	if iR == ac {
		cD = H
		cE = aR
		cF = P
		goto K
	}
fM:
	if iS&1 != 0 {
		goto fN
	}
	fx = 4643211215818981376
	fy = 0
	if as != 1000000000 {
		K = fy
		bf = fx
		goto L
	}
	if uint32(P) <= uint32(H) {
		K = fy
		bf = fx
		goto L
	}
	n3 = int32(*(*uint8)(unsafe.Add(a, uint32(P+-4))))
	if n3&1 == 0 {
		K = fy
		bf = fx
		goto L
	}
fN:
	K = 1
	bf = 4643211215818981376
L:
	if iR == ac {
		goto fO
	}
	l9 = 4611545280939032576
fP:
	iT = int32(uint32(as) >> 1)
	if cB == iT {
		goto fQ
	}
	ma = 4611545280939032576
fR:
	if uint32(cB) < uint32(iT) {
		goto fS
	}
	dd = ma
fT:
	if cr != 0 {
		F = bf
		fz = dd
		goto ar
	}
	n4 = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if n4 != 45 {
		F = bf
		fz = dd
		goto ar
	}
	mb = int64(-9223372036854775807 - 1)
	F = bf ^ mb
	fz = dd | mb
ar:
	iU = eh - cB
	*(*int32)(unsafe.Add(a, uint32(P))) = iU
	iV = b + 256
	n5 = m.G0
	iW = 16
	bH = n5 - iW
	m.G0 = bH
	Fn2135(m, bH, K, F, 0, fz)
	a = m.M
	qk = *(*int64)(unsafe.Add(a, uint32(bH)+8))
	ql = *(*int64)(unsafe.Add(a, uint32(bH)))
	*(*int64)(unsafe.Add(a, uint32(iV))) = ql
	*(*int64)(unsafe.Add(a, uint32(iV)+8)) = qk
	m.G0 = bH + iW
	bg = *(*int64)(unsafe.Add(a, uint32(b)+256))
	ai = *(*int64)(unsafe.Add(a, uint32(b)+264))
	iX = 33739536
	fA = ai & 9223372036854775807
	mc = 9223090561878065152
	if fA == mc {
		goto fU
	}
	iY = base.B2i32(uint64(mc) < uint64(fA))
fV:
	if iY != 0 {
		at = iX
		goto i
	}
	fB = F & 9223372036854775807
	md = 9223090561878065152
	if fB == md {
		goto fW
	}
	iZ = base.B2i32(uint64(md) < uint64(fB))
fX:
	if iZ != 0 {
		at = iX
		goto i
	}
	if base.B2i32(K|bg|(fB|fA) == 0) == 0 {
		goto fY
	}
	at = 33739544
i:
	me = *(*int64)(unsafe.Add(a, uint32(at)))
	if me&4294967296 == 0 {
		goto fZ
	}
	i4 = base.I32_wrap_i64(me)
f0:
	if i4 == 0 {
		cD = H
		cE = aR
		cF = P
		goto K
	}
	i5 = iU + as
	*(*int32)(unsafe.Add(a, uint32(P))) = i5
	if uint32(i5) < 1000000000 {
		bI = H
		ej = P
		goto f1
	}
	au = b + 492 + (ee + iF)
	cC = H
f2:
	*(*int32)(unsafe.Add(a, uint32(au+4))) = 0
	if uint32(cC) <= uint32(au) {
		ei = cC
		goto f3
	}
	i6 = cC + -4
	*(*int32)(unsafe.Add(a, uint32(i6))) = 0
	ei = i6
f3:
	n6 = *(*int32)(unsafe.Add(a, uint32(au)))
	i7 = n6 + 1
	*(*int32)(unsafe.Add(a, uint32(au))) = i7
	if 999999999 < uint32(i7) {
		au = au + -4
		cC = ei
		goto f2
	}
	bI = ei
	ej = au + 0
f1:
	i8 = (D - bI) >> 2 * 9
	i9 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if uint32(i9) < 10 {
		cD = bI
		cE = i8
		cF = ej
		goto K
	}
	ja = 10
	jb = i8
f4:
	jc = jb + 1
	jd = ja * 10
	if uint32(jd) <= uint32(i9) {
		ja = jd
		jb = jc
		goto f4
	}
	cD = bI
	cE = jc
	cF = ej
K:
	je = cF + 4
	if uint32(je) < uint32(ac) {
		goto f5
	}
	jf = ac
f6:
	ek = jf
	I = cD
	z = cE
fG:
	J = ek
	el = ek - D
f7:
	n7 = base.B2i32(uint32(J) <= uint32(I))
	if uint32(J) <= uint32(I) {
		goto f8
	}
	jg = -4
	jh = J + jg
	n8 = *(*int32)(unsafe.Add(a, uint32(jh)))
	if n8 == 0 {
		J = jh
		el = el + jg
		goto f7
	}
f8:
	if bB == 103 {
		goto f9
	}
	t = ap
	av = B
	bL = i & 8
M:
	es = t | bL
	if es != 0 {
		goto ga
	}
	jx = 2147483646
gb:
	if jx < t {
		goto b
	}
	et = t + base.B2i32(es != 0) + 1
	ob = base.B2i32(av&-33 != 70)
	if av&-33 != 70 {
		goto gc
	}
	if et^2147483647 < z {
		goto b
	}
	jy = 0
	if jy < z {
		goto gd
	}
	jz = jy
ge:
	jK = jz
	ey = cr
gf:
	jL = jK + et
	if ab^2147483647 < jL {
		goto b
	}
	ad = jL + ab
	ez = i & 73728
	if ez != 0 {
		goto N
	}
	if c <= ad {
		goto N
	}
	aS = c - ad
	cK = 256
	od = base.B2i32(uint32(aS) < uint32(cK))
	if uint32(aS) < uint32(cK) {
		goto gg
	}
	eA = cK
gh:
	if eA == 0 {
		goto gi
	}
	base.MemoryFill(m, b+7872, int32(32), eA)
gi:
	if uint32(aS) < uint32(cK) {
		jN = aS
		goto gj
	}
	jM = aS
gk:
	oe = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if oe&32 != 0 {
		goto gl
	}
	of = Fn1935(m, b+7872, 256, l0)
	a = m.M
gl:
	eB = jM + -256
	if 255 < uint32(eB) {
		jM = eB
		goto gk
	}
	jN = eB
gj:
	og = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if og&32 != 0 {
		goto N
	}
	oh = Fn1935(m, b+7872, jN, l0)
	a = m.M
N:
	oi = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if oi&32 != 0 {
		goto gm
	}
	oj = Fn1935(m, aI, ab, l0)
	a = m.M
gm:
	if ez != 65536 {
		goto O
	}
	if c <= ad {
		goto O
	}
	aT = c - ad
	cL = 256
	ok = base.B2i32(uint32(aT) < uint32(cL))
	if uint32(aT) < uint32(cL) {
		goto gn
	}
	eC = cL
gp:
	if eC == 0 {
		goto gq
	}
	base.MemoryFill(m, b+7872, int32(48), eC)
gq:
	if uint32(aT) < uint32(cL) {
		jP = aT
		goto gr
	}
	jO = aT
gs:
	ol = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ol&32 != 0 {
		goto gt
	}
	om = Fn1935(m, b+7872, 256, l0)
	a = m.M
gt:
	eD = jO + -256
	if 255 < uint32(eD) {
		jO = eD
		goto gs
	}
	jP = eD
gr:
	on = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if on&32 != 0 {
		goto O
	}
	oo = Fn1935(m, b+7872, jP, l0)
	a = m.M
O:
	if av&-33 != 70 {
		goto cm
	}
	if uint32(D) < uint32(I) {
		goto gu
	}
	cM = I
gv:
	bM = cM
gw:
	jQ = *(*int32)(unsafe.Add(a, uint32(bM)))
	if jQ == 0 {
		goto gx
	}
	cN = jQ
	bN = 8
gy:
	jR = 10
	jS = base.I32_div_u_s(cN, jR)
	op = cN - jS*jR | 48
	*(*uint8)(unsafe.Add(a, uint32(b+448+bN))) = uint8(op)
	jT = bN + -1
	if 9 < uint32(cN) {
		cN = jS
		bN = jT
		goto gy
	}
	jU = bN + 0
	jV = jU + (b + 448)
	if bM == cM {
		goto gz
	}
	if bN+1 < 2 {
		aU = jV
		goto u
	}
	eE = jU
gA:
	eF = b + 448
	jW = fK + eE
	if uint32(eF) < uint32(jW) {
		goto gB
	}
	bO = jW
gC:
	jX = eE + eF - bO
	if jX == 0 {
		aU = bO
		goto u
	}
	base.MemoryFill(m, bO, int32(48), jX)
	aU = bO
u:
	or = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if or&32 != 0 {
		goto gD
	}
	os = Fn1935(m, aU, al-aU, l0)
	a = m.M
gD:
	cO = bM + 4
	if uint32(cO) <= uint32(D) {
		bM = cO
		goto gw
	}
	if es == 0 {
		goto as
	}
	ot = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ot&32 != 0 {
		goto as
	}
	ou = Fn1935(m, 33561751, 1, l0)
	a = m.M
as:
	if 1 <= t {
		goto gE
	}
	cQ = t
P:
	eL = 9
	kb = cQ + eL
	oy = m.G0
	bR = oy - 256
	m.G0 = bR
	if kb <= eL {
		goto at
	}
	aV = kb - eL
	cR = 256
	oz = base.B2i32(uint32(aV) < uint32(cR))
	if uint32(aV) < uint32(cR) {
		goto gF
	}
	eM = cR
gG:
	if eM == 0 {
		goto gH
	}
	base.MemoryFill(m, bR, int32(48), eM)
gH:
	if uint32(aV) < uint32(cR) {
		kd = aV
		goto gI
	}
	kc = aV
gJ:
	oA = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if oA&32 != 0 {
		goto gK
	}
	oB = Fn1935(m, bR, 256, l0)
	a = m.M
gK:
	eN = kc + -256
	if 255 < uint32(eN) {
		kc = eN
		goto gJ
	}
	kd = eN
gI:
	oC = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if oC&32 != 0 {
		goto at
	}
	oD = Fn1935(m, bR, kd, l0)
	a = m.M
at:
	m.G0 = bR + 256
	goto B
e8:
	Fn2133(m, b+320, E, u, 0, 4619285842798575616)
	a = m.M
	hY = hU + -29
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = hY
	if d < 0 {
		goto gL
	}
	hZ = d
gM:
	p8 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	p9 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	ao = hY
	ap = hZ
	lV = p8
	lW = p9
	bB = hV
	goto an
e7:
	hW = B | 32
	if hW == 97 {
		goto X
	}
	if d < 0 {
		goto gN
	}
	hX = d
gO:
	nQ = *(*int32)(unsafe.Add(a, uint32(b)+492))
	ao = nQ
	ap = hX
	lV = u
	lW = E
	bB = hW
	goto an
e2:
	hO = base.B2i32(E != v)
	goto e3
e4:
	if v&u < 0 {
		goto gP
	}
	if u == v {
		goto gQ
	}
	hP = base.B2i32(u < v)
gR:
	if hP == 0 {
		goto gS
	}
	aN = 33739552
	goto n
gT:
	if E^v|(u^v) == 0 {
		goto gU
	}
	hS = 33739560
gV:
	aN = hS
	goto n
gS:
	if E^v|(u^v) == 0 {
		goto gW
	}
	hR = 33739560
gX:
	aN = hR
	goto n
gP:
	if u == v {
		goto gY
	}
	hQ = base.B2i32(v < u)
gZ:
	if hQ == 0 {
		goto gT
	}
	aN = 33739552
	goto n
gQ:
	hP = base.B2i32(uint64(E) < uint64(v))
	goto gR
gY:
	hQ = base.B2i32(uint64(v) < uint64(E))
	goto gZ
gW:
	hR = 33739544
	goto gX
gU:
	hS = 33739544
	goto gV
e5:
	hT = 1
	goto e6
gN:
	hX = 6
	goto gO
gL:
	hZ = 6
	goto gM
fg:
	h0 = cv
	goto fh
fj:
	h5 = base.I32_clz(aq) ^ 31
	Fn2150(m, bC, base.I64_extend_i32_u(aq), 0, 112-h5)
	a = m.M
	qa = *(*int64)(unsafe.Add(a, uint32(bC)+8))
	qb = *(*int64)(unsafe.Add(a, uint32(bC)))
	lY = qb
	lZ = base.I64_extend_i32_u(h5)<<48 + (qa ^ 281474976710656) + 4611404543450677248
	goto fk
fl:
	h8 = base.B2i32(az != q)
	goto fm
fn:
	if q&S < 0 {
		goto g0
	}
	if S == q {
		goto g1
	}
	h9 = base.B2i32(S < q)
g2:
	if h9 == 0 {
		goto g3
	}
	aO = 33739552
	goto o
g4:
	if az^q|(S^q) == 0 {
		goto g5
	}
	ic = 33739560
g6:
	aO = ic
	goto o
g3:
	if az^q|(S^q) == 0 {
		goto g7
	}
	ib = 33739560
g8:
	aO = ib
	goto o
g0:
	if S == q {
		goto g9
	}
	ia = base.B2i32(q < S)
ha:
	if ia == 0 {
		goto g4
	}
	aO = 33739552
	goto o
g1:
	h9 = base.B2i32(uint64(az) < uint64(q))
	goto g2
g9:
	ia = base.B2i32(uint64(q) < uint64(az))
	goto ha
g7:
	ib = 33739544
	goto g8
g5:
	ic = 33739544
	goto g6
fo:
	id = 1
	goto fp
fq:
	d1 = d0
	aP = D
	d2 = ao
hb:
	ie = 29
	if uint32(d2) < uint32(ie) {
		goto hc
	}
	d3 = ie
hd:
	ig = d1 + -4
	if uint32(ig) < uint32(aP) {
		bE = aP
		goto au
	}
	cx = ig
	l7 = 0
he:
	qi = int64(*(*uint32)(unsafe.Add(a, uint32(cx))))
	fv = qi<<(uint(base.I64_extend_i32_u(d3))%64) + l7
	l8 = 1000000000
	fw = base.I64_div_u_s(fv, l8)
	qj = fv - fw*l8
	*(*uint32)(unsafe.Add(a, uint32(cx))) = uint32(qj)
	ih = cx + -4
	if uint32(aP) <= uint32(ih) {
		cx = ih
		l7 = fw
		goto he
	}
	if uint64(fv) < 1000000000 {
		bE = aP
		goto au
	}
	ii = aP + -4
	*(*uint32)(unsafe.Add(a, uint32(ii))) = uint32(fw)
	bE = ii
au:
	bF = d1
hf:
	if uint32(bF) <= uint32(bE) {
		goto hg
	}
	ij = bF + -4
	nW = *(*int32)(unsafe.Add(a, uint32(ij)))
	if nW == 0 {
		bF = ij
		goto hf
	}
hg:
	nX = *(*int32)(unsafe.Add(a, uint32(b)+492))
	cy = nX - d3
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = cy
	if 0 < cy {
		d1 = bF
		aP = bE
		d2 = cy
		goto hb
	}
	d4 = bF
	d5 = bE
	d6 = cy
	goto fr
hc:
	d3 = d2
	goto hd
fu:
	bG = im
	goto fv
fw:
	ip = -1
	cz = aQ
	iq = 0
hh:
	ir = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = int32(uint32(ir)>>(uint(bG)%32)) + iq
	d7 = ir & int32(int64(ip<<(uint(bG)%32))^int64(ip)) * int32(base.Ui32(int32(1000000000))>>(uint(bG)%32))
	is = cz + 4
	if uint32(is) < uint32(ar) {
		cz = is
		iq = d7
		goto hh
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if n0 != 0 {
		goto hi
	}
	d8 = 4
hj:
	if d7 == 0 {
		cA = ar
		d9 = d8
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = d7
	cA = ar + 4
	d9 = d8
	goto ao
fx:
	io = 0
	goto fy
hi:
	d8 = 0
	goto hj
fz:
	ec = D
	goto fA
fB:
	ed = ec + ik<<(uint(it)%32)
	goto fC
fE:
	iA = 0
	goto fF
fH:
	ee = -65532
	goto fI
fO:
	l9 = 4611404543450677248
	goto fP
fQ:
	ma = l9
	goto fR
fS:
	dd = 4611123068473966592
	goto fT
fU:
	iY = base.B2i32(bg != 0)
	goto fV
fW:
	iZ = base.B2i32(K != 0)
	goto fX
fY:
	if F&ai < 0 {
		goto hk
	}
	if ai == F {
		goto hl
	}
	i0 = base.B2i32(ai < F)
hm:
	if i0 == 0 {
		goto hn
	}
	at = 33739552
	goto i
ho:
	if bg^K|(ai^F) == 0 {
		goto hp
	}
	i3 = 33739560
hq:
	at = i3
	goto i
hn:
	if bg^K|(ai^F) == 0 {
		goto hr
	}
	i2 = 33739560
hs:
	at = i2
	goto i
hk:
	if ai == F {
		goto ht
	}
	i1 = base.B2i32(F < ai)
hu:
	if i1 == 0 {
		goto ho
	}
	at = 33739552
	goto i
hl:
	i0 = base.B2i32(uint64(bg) < uint64(K))
	goto hm
ht:
	i1 = base.B2i32(uint64(K) < uint64(bg))
	goto hu
hr:
	i2 = 33739544
	goto hs
hp:
	i3 = 33739544
	goto hq
fZ:
	i4 = 1
	goto f0
f5:
	jf = je
	goto f6
f9:
	ji = -1
	if ap != 0 {
		goto hv
	}
	em = 1
hw:
	jj = base.B2i32(z < em) & base.B2i32(-5 < z)
	if jj != 0 {
		goto hx
	}
	jk = ji
hy:
	bJ = jk + em
	if jj != 0 {
		goto hz
	}
	jl = -2
hA:
	cG = jl + B
	jm = i & 8
	if jm != 0 {
		t = bJ
		av = cG
		bL = jm
		goto M
	}
	jn = -9
	if uint32(J) <= uint32(I) {
		bK = jn
		goto Q
	}
	en = *(*int32)(unsafe.Add(a, uint32(J+-4)))
	if en == 0 {
		bK = jn
		goto Q
	}
	n9 = base.I32_rem_u_s(en, int32(10))
	if n9 != 0 {
		bK = 0
		goto Q
	}
	jo = 0
	jp = 10
hB:
	jq = jo + -1
	jr = jp * 10
	oa = base.I32_rem_u_s(en, jr)
	if oa == 0 {
		jo = jq
		jp = jr
		goto hB
	}
	bK = jq
Q:
	js = el >> 2 * 9
	if cG&-33 != 70 {
		goto hC
	}
	eo = 0
	jt = js + bK + -9
	if eo < jt {
		goto hD
	}
	ep = eo
hE:
	if bJ < ep {
		goto hF
	}
	ju = ep
hG:
	t = ju
	av = cG
	bL = eo
	goto M
hv:
	em = ap
	goto hw
hx:
	jk = z ^ ji
	goto hy
hz:
	jl = -1
	goto hA
hC:
	eq = 0
	jv = z + js + bK + -9
	if eq < jv {
		goto hH
	}
	er = eq
hI:
	if bJ < er {
		goto hJ
	}
	jw = er
hK:
	t = jw
	av = cG
	bL = eq
	goto M
hD:
	ep = jt
	goto hE
hF:
	ju = bJ
	goto hG
hH:
	er = jv
	goto hI
hJ:
	jw = bJ
	goto hK
ga:
	jx = 2147483645
	goto gb
gc:
	if z != 0 {
		goto hL
	}
	ev = A
	cI = A
hM:
	if 1 < A-cI {
		cJ = ev
		goto av
	}
	ew = ev + (b + 446 - cI)
	jH = cI - (b + 436) + -10
	if jH == 0 {
		cJ = ew
		goto av
	}
	base.MemoryFill(m, ew, int32(48), jH)
	cJ = ew
av:
	ex = cJ + -2
	*(*uint8)(unsafe.Add(a, uint32(ex))) = uint8(av)
	if z < 0 {
		goto hN
	}
	jI = 43
hO:
	*(*uint8)(unsafe.Add(a, uint32(cJ+-1))) = uint8(jI)
	jJ = A - ex
	if et^2147483647 < jJ {
		goto b
	}
	jK = jJ
	ey = ex
	goto gf
gd:
	jz = z
	goto ge
hL:
	jA = z >> 31
	cH = z ^ jA - jA
	jB = A
	jC = A
hP:
	jD = -1
	eu = jB + jD
	jE = 10
	jF = base.I32_div_u_s(cH, jE)
	oc = cH - jF*jE | 48
	*(*uint8)(unsafe.Add(a, uint32(eu))) = uint8(oc)
	jG = jC + jD
	if 9 < uint32(cH) {
		cH = jF
		jB = eu
		jC = jG
		goto hP
	}
	ev = eu
	cI = jG
	goto hM
hN:
	jI = 45
	goto hO
gg:
	eA = aS
	goto gh
gn:
	eC = aT
	goto gp
gu:
	cM = D
	goto gv
aw:
	oq = 48
	*(*uint8)(unsafe.Add(a, uint32(b)+456)) = uint8(oq)
	aU = fL
	goto u
gx:
	if bM != cM {
		eE = 9
		goto gA
	}
	goto aw
gz:
	if jT != 8 {
		aU = jV
		goto u
	}
	goto aw
gB:
	bO = eF
	goto gC
gE:
	if !(uint32(cO) < uint32(J)) {
		cQ = t
		goto P
	}
	bP = t
	eG = cO
hQ:
	jY = *(*int32)(unsafe.Add(a, uint32(eG)))
	if jY != 0 {
		goto hR
	}
	j5 = al
	eH = al
hS:
	j6 = b + 448
	eI = j5 + j6 - eH
	j7 = eH - j6
	if j7 == 0 {
		eJ = eI
		goto ax
	}
	base.MemoryFill(m, eI, int32(48), j7)
	eJ = eI
ax:
	ow = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ow&32 != 0 {
		goto hT
	}
	j8 = 9
	if uint32(bP) < uint32(j8) {
		goto hU
	}
	j9 = j8
hV:
	ox = Fn1935(m, eJ, j9, l0)
	a = m.M
hT:
	eK = bP + -9
	ka = eG + 4
	if uint32(J) <= uint32(ka) {
		cQ = eK
		goto P
	}
	if 9 < bP {
		bP = eK
		eG = ka
		goto hQ
	}
	cQ = eK
	goto P
hR:
	cP = jY
	jZ = al
	j0 = al
hW:
	j1 = -1
	bQ = jZ + j1
	j2 = 10
	j3 = base.I32_div_u_s(cP, j2)
	ov = cP - j3*j2 | 48
	*(*uint8)(unsafe.Add(a, uint32(bQ))) = uint8(ov)
	j4 = j0 + j1
	if 9 < uint32(cP) {
		cP = j3
		jZ = bQ
		j0 = j4
		goto hW
	}
	if uint32(bQ) <= uint32(b+448) {
		eJ = bQ
		goto ax
	}
	j5 = bQ
	eH = j4
	goto hS
hU:
	j9 = bP
	goto hV
gF:
	eM = aV
	goto gG
cn:
	ke = J
	goto co
cq:
	oF = 48
	*(*uint8)(unsafe.Add(a, uint32(b)+456)) = uint8(oF)
	aW = fL
	goto cs
ct:
	oG = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if oG&32 != 0 {
		goto hX
	}
	oH = Fn1935(m, aW, 1, l0)
	a = m.M
hX:
	eQ = aW + 1
	if bS|bL == 0 {
		aX = eQ
		goto r
	}
	oI = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if oI&32 != 0 {
		aX = eQ
		goto r
	}
	oJ = Fn1935(m, 33561751, 1, l0)
	a = m.M
	aX = eQ
	goto r
cw:
	kj = eR
	goto cx
cy:
	eU = aY
	goto cz
ce:
	eW = aZ
	goto cf
ck:
	kq = c
	goto cl
bj:
	kv = d + -27
	kw = ku
	mf = 4612530443357519872
	mg = 0
hY:
	Fn2133(m, b+240, mg, mf, 0, 4612530443357519872)
	a = m.M
	kx = kv + 1
	mh = *(*int64)(unsafe.Add(a, uint32(b)+248))
	mi = *(*int64)(unsafe.Add(a, uint32(b)+240))
	ky = kw + -1
	if ky != 0 {
		kv = kx
		kw = ky
		mf = mh
		mg = mi
		goto hY
	}
	kz = 0 - kx
	fC = mh
	fD = mi
	goto bk
bn:
	kG = b + 96
	o2 = m.G0
	kH = 16
	bW = o2 - kH
	m.G0 = bW
	Fn2135(m, bW, E, u, b7, b6)
	a = m.M
	qI = *(*int64)(unsafe.Add(a, uint32(bW)+8))
	qJ = *(*int64)(unsafe.Add(a, uint32(bW)))
	*(*int64)(unsafe.Add(a, uint32(kG))) = qJ
	*(*int64)(unsafe.Add(a, uint32(kG)+8)) = qI
	m.G0 = bW + kH
	kI = b + 80
	qK = *(*int64)(unsafe.Add(a, uint32(b)+96))
	qL = *(*int64)(unsafe.Add(a, uint32(b)+104))
	o3 = m.G0
	kJ = 16
	bX = o3 - kJ
	m.G0 = bX
	Fn2135(m, bX, qK, qL, b7, b6^int64(-9223372036854775807-1))
	a = m.M
	qM = *(*int64)(unsafe.Add(a, uint32(bX)+8))
	qN = *(*int64)(unsafe.Add(a, uint32(bX)))
	*(*int64)(unsafe.Add(a, uint32(kI))) = qN
	*(*int64)(unsafe.Add(a, uint32(kI)+8)) = qM
	m.G0 = bX + kJ
	qO = *(*int64)(unsafe.Add(a, uint32(b)+88))
	qP = *(*int64)(unsafe.Add(a, uint32(b)+80))
	fE = qO
	fF = qP
	goto Y
bo:
	o5 = 48
	*(*uint8)(unsafe.Add(a, uint32(b)+447)) = uint8(o5)
	e0 = fK
	goto bq
br:
	kO = 45
	goto bs
bu:
	Fn2149(m, cZ, fG, bh&281474976710655|281474976710656, (111-kP)&127)
	a = m.M
	kR = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if -1 < bh {
		goto hZ
	}
	kS = 0 - kR
h0:
	aw = kS
	goto Z
hZ:
	kS = kR
	goto h0
bv:
	kU = 31
	kV = aw >> (uint(kU) % 32)
	kW = aw ^ kV - kV
	mp = 0
	kX = base.I32_clz(kW) ^ kU
	Fn2150(m, bZ, base.I64_extend_i32_u(kW), mp, 112-kX)
	a = m.M
	qQ = *(*int64)(unsafe.Add(a, uint32(bZ)+8))
	if aw < 0 {
		goto h1
	}
	mq = mp
h2:
	qR = *(*int64)(unsafe.Add(a, uint32(bZ)))
	mr = qR
	ms = base.I64_extend_i32_u(kX)<<48 + (qQ ^ 281474976710656) + 4611404543450677248 | mq
	goto bw
h1:
	mq = int64(-9223372036854775807 - 1)
	goto h2
bx:
	kZ = base.B2i32(w != r)
	goto by
bz:
	if r&p < 0 {
		goto h3
	}
	if p == r {
		goto h4
	}
	k0 = base.B2i32(p < r)
h5:
	if k0 == 0 {
		goto h6
	}
	a0 = 33739552
	goto j
h7:
	if w^r|(p^r) == 0 {
		goto h8
	}
	k3 = 33739560
h9:
	a0 = k3
	goto j
h6:
	if w^r|(p^r) == 0 {
		goto ia
	}
	k2 = 33739560
ib:
	a0 = k2
	goto j
h3:
	if p == r {
		goto ic
	}
	k1 = base.B2i32(r < p)
id:
	if k1 == 0 {
		goto h7
	}
	a0 = 33739552
	goto j
h4:
	k0 = base.B2i32(uint64(w) < uint64(r))
	goto h5
ic:
	k1 = base.B2i32(uint64(r) < uint64(w))
	goto id
ia:
	k2 = 33739544
	goto ib
h8:
	k3 = 33739544
	goto h9
bA:
	k4 = 1
	goto bB
bC:
	k6 = base.B2i32(w != x)
	goto bD
bE:
	if x&p < 0 {
		goto ie
	}
	if p == x {
		goto ig
	}
	k7 = base.B2i32(p < x)
ih:
	if k7 == 0 {
		goto ii
	}
	a1 = 33739552
	goto k
ij:
	if w^x|(p^x) == 0 {
		goto ik
	}
	la = 33739560
il:
	a1 = la
	goto k
ii:
	if w^x|(p^x) == 0 {
		goto im
	}
	k9 = 33739560
in:
	a1 = k9
	goto k
ie:
	if p == x {
		goto io
	}
	k8 = base.B2i32(x < p)
ip:
	if k8 == 0 {
		goto ij
	}
	a1 = 33739552
	goto k
ig:
	k7 = base.B2i32(uint64(w) < uint64(x))
	goto ih
io:
	k8 = base.B2i32(uint64(x) < uint64(w))
	goto ip
im:
	k9 = 33739544
	goto in
ik:
	la = 33739544
	goto il
bF:
	lb = 1
	goto bG
bH:
	le = d + 2
	goto bI
bJ:
	e4 = le
	goto bK
bL:
	e6 = a2
	goto bM
bS:
	e8 = a3
	goto bT
bZ:
	fa = ax
	goto b0
b6:
	fc = a4
	goto b7
cc:
	ln = c
	goto cd
aP:
	c5 = ag
	goto aQ
aR:
	Q = c
	goto aS
aT:
	ff = a8
	goto aU
a0:
	fh = a9
	goto a1
a6:
	fj = ba
	goto a7
bd:
	fl = bb
	goto be
}
func Fn2116(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, b int32
	a = 0
	for {
		b = int32(*(*uint8)(unsafe.Add(c, uint32(l0+a))))
		if b != 0 {
			a = a + 1
			continue
		}
		break
		break
	}
	return a + 0
}
