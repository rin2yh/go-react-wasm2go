package p12

import (
	base "github.com/rin2yh/goreact/internal/engineserver/base"
	_ "github.com/rin2yh/goreact/internal/engineserver/p11"
	"math"
	"unsafe"
)

func Fn17(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn129(m *base.Module, l0 int32) {
	a := m.M
	var kI, b, kJ, kK, kL, h, b6, b7, a3, Q, kM, kN, kO, kP, c, kQ int32
	var R, b8, b9, kR, ca, kS, cb, a4, kT, kU, cc, kV, d, kW, kX, cd int32
	var kY, ce, cf, kZ, k0, k1, k2, cg, k3, ch, ci, k4, k5, k6, k7, cj int32
	var k8, ck, cl, k9, la, lb, lc, cm, ld, cn, co, le, lf, lg, lh, cp int32
	var li, cq, cr, lj, lk, ll, lm, ln, lo, cs, lp, ct, cu, lq, lr, ls int32
	var e, cv, lt, cw, lu, lv, cx, lw, cy, cz, lx, ly, cA, cB, lz, cC int32
	var cD, lA, cE, cF, a5, S, lB, lC, lD, lE, T, lF, lG, U, cG, cH int32
	var cI, V, lH, lI, cJ, lJ, lK, s, lL, F, a6, cK, a7, lM, lN, lO int32
	var a8, a9, ba, lP, lQ, cL, cM, lR, lS, lT, cN, cO, bb, W, lU, lV int32
	var lW, lX, k, lY, X, cP, cQ, lZ, cR, l1, cS, cT, l2, Y, l3, cU int32
	var l4, cV, cW, l5, l6, cX, D, cY, l7, cZ, l8, l9, c0, ma, c1, c2 int32
	var mb, mc, md, c3, me, c4, mf, c5, c6, bc, Z, mg, mh, mi, mj, aa int32
	var mk, ml, ab, c7, c8, c9, ac, mm, mn, da, mo, mp, t, mq, G, bd int32
	var db, be, mr, ms, mt, bf, bg, bh, mu, mv, dc, dd, mw, mx, my, de int32
	var df, bi, ad, mz, mA, mB, mC, l, mD, ae, dg, dh, mE, di, mF, dj int32
	var dk, mG, af, mH, dl, mI, dm, dn, mJ, mK, do, dp, mL, dq, mM, mN int32
	var dr, mO, ds, dt, mP, mQ, mR, du, mS, dv, mT, dw, dx, bj, ag, mU int32
	var mV, mW, mX, ah, mY, mZ, ai, dy, dz, dA, aj, m0, m1, dB, m2, m3 int32
	var u, m4, H, bk, dC, bl, m5, m6, m7, bm, bn, bo, m8, m9, dD, dE int32
	var na, nb, nc, dF, dG, bp, ak, nd, ne, nf, ng, n, nh, al, dH, dI int32
	var ni, dJ, nj, dK, dL, nk, am, nl, dM, nm, dN, dO, nn, no, dP, dQ int32
	var np, dR, nq, nr, dS, ns, dT, dU, nt, nu, nv, dV, nw, dW, nx, dX int32
	var dY, bq, an, ny, nz, nA, nB, ao, nC, nD, ap, dZ, d0, d1, aq, nE int32
	var nF, d2, nG, nH, v, nI, I, br, d3, bs, nJ, nK, nL, bt, bu, bv int32
	var nM, nN, d4, d5, nO, nP, nQ, d6, d7, bw, ar, nR, nS, nT, nU, o int32
	var nV, as, d8, d9, nW, ea, nX, eb, ec, nY, at, nZ, ed, n0, ee, ef int32
	var n1, n2, eg, eh, n3, ei, n4, n5, ej, n6, ek, el, n7, n8, n9, em int32
	var oa, en, ob, eo, ep, bx, au, oc, od, oe, of, av, og, oh, aw, eq int32
	var er, es, ax, oi, oj, et, ok, ol, w, om, J, by, eu, bz, on, oo int32
	var op, bA, bB, bC, oq, or, ev, ew, os, ot, ou, ex, ey, bD, ay, ov int32
	var ow, ox, oy, p, oz, az, ez, eA, oA, eB, oB, eC, eD, oC, aA, oD int32
	var eE, oE, eF, eG, oF, oG, eH, eI, oH, eJ, eK, eL, oI, eM, oJ, eN int32
	var eO, bE, aB, oK, oL, oM, oN, aC, oO, oP, aD, eP, eQ, eR, aE, oQ int32
	var oR, eS, oS, oT, x, oU, K, bF, eT, bG, oV, oW, oX, bH, bI, bJ int32
	var oY, oZ, eU, eV, o0, o1, o2, eW, eX, bK, aF, o3, o4, o5, o6, q int32
	var o7, aG, eY, eZ, o8, e0, o9, e1, e2, pa, aH, pb, e3, pc, e4, e5 int32
	var pd, pe, e6, e7, pf, e8, pg, ph, e9, pi, fa, fb, pj, pk, pl, fc int32
	var pm, fd, pn, fe, ff, bL, aI, po, pp, pq, pr, aJ, ps, pt, aK, fg int32
	var fh, fi, aL, pu, pv, fj, pw, px, y, py, L, bM, fk, bN, pz, pA int32
	var pB, bO, bP, bQ, pC, pD, fl, fm, pE, pF, pG, fn, fo, bR, aM, pH int32
	var pI, pJ, pK, r, pL, aN, fp, fq, pM, fr, pN, fs, ft, pO, aO, pP int32
	var fu, pQ, fv, fw, pR, pS, fx, fy, pT, fz, fA, fB, bS, aP, pU, pV int32
	var pW, pX, N, pY, fC, aQ, fD, fE, pZ, fF, p0, fG, fH, p1, p2, fI int32
	var fJ, bT, aR, p3, p4, p5, p6, O, p7, fK, aS, fL, fM, p8, fN, p9 int32
	var fO, fP, qa, qb, qc, qd, fQ, qe, fR, qf, qg, fS, qh, fT, qi, fU int32
	var qj, qk, ql, fV, qm, fW, qn, fX, qo, qp, qq, fY, fZ, qr, qs, f0 int32
	var f1, f2, qt, f3, qu, qv, f4, f5, qw, f6, qx, qy, f7, f8, qz, qA int32
	var f9, ga, gb, qB, gc, qC, qD, qE, gd, ge, qF, qG, gf, gg, gh, qH int32
	var gi, qI, qJ, qK, qL, gj, qM, gk, qN, qO, gl, qP, gm, gn, qQ, qR int32
	var qS, qT, qU, gp, qV, gq, gr, qW, qX, qY, qZ, q0, gs, q1, gt, gu int32
	var q2, q3, q4, q5, q6, gv, q7, gw, gx, q8, q9, ra, rb, rc, gy, rd int32
	var gz, gA, re, rf, gB, gC, rg, gD, rh, ri, bU, rj, rk, rl, aT, rm int32
	var P, bV, rn, i, gE, ro, gF, bW, rp, rq, rr, rs, rt, ru, bX, rv int32
	var rw, rx, aU, ry, gG, gH, bY, rz, rA, rB, aV, rC, rD, rE, gI, gJ int32
	var rF, gK, rG, gL, gM, rH, gN, rI, rJ, rK, gO, rL, gP, gQ, rM, rN int32
	var rO, gR, rP, gS, rQ, rR, gT, rS, gU, gV, rT, rU, rV, gW, rW, gX int32
	var rX, rY, rZ, gY, gZ, bZ, aW, r0, r1, r2, r3, g, g0, r4, aX, g1 int32
	var g2, r5, g3, g4, g5, r6, g6, r7, g7, r8, g8, r9, g9, sa, ha, sb int32
	var sc, sd, se, sf, sg, sh, hb, si, hc, hd, he, sj, hf, hg, hh, sk int32
	var hi, hj, hk, sl, hl, sm, hm, sn, hn, so, ho, sp, hp, sq, hq, sr int32
	var hr, ss, hs, st, ht, su, hu, hv, sv, hw, hx, hy, sw, hz, sx, hA int32
	var sy, hB, sz, hC, sA, hD, sB, sC, hE, sD, hF, hG, hH, sE, hI, sF int32
	var sG, hJ, hK, sH, hL, sI, sJ, hM, sK, hN, hO, sL, sM, sN, hP, sO int32
	var hQ, sP, sQ, hR, sR, hS, hT, sS, sT, sU, hU, sV, hV, sW, hW, sX int32
	var hX, sY, hY, sZ, hZ, h0, h1, s0, h2, s1, s2, h3, s3, h4, h5, s4 int32
	var s5, s6, s7, s8, s9 int32
	var f, h6, ta, tb, tc, td, te, tf, tg, th, ti, tj, h7, tk, h8, tl int64
	var tm, tn, to, h9, ia, tp, ib, tq, tr, ts, ic, id, tt, tu, tv, tw int64
	var tx, ty, ie, ig, tz, ih, tA, tB, tC, ii, ij, tD, tE, tF, tG, tH int64
	var tI, ik, il, tJ, im, tK, tL, tM, in, io, tN, tO, tP, tQ, tR, tS int64
	var ip, iq, tT, ir, tU, tV, tW, is, it, tX, tY, tZ, t0, t1, t2, iu int64
	var iv, t3, iw, t4, t5, t6, ix, iy, t7, t8, t9, ua, iz, iA, ub, iB int64
	var uc, ud, ue, iC, iD, uf, ug, uh, ui, uj, uk, iE, iF, ul, iG, um int64
	var un, uo, iH, iI, up, uq, ur, us, ut, uu, iJ, iK, iL, uv, iM, iN int64
	var iO, uw, iP, ux, iQ, iR, uy, uz, uA, uB, iS, iT, uC, uD, iU, uE int64
	var iV, iW, iX, iY, uF, uG, iZ, i0, i1, uH, uI, uJ, i2, i3, uK, uL int64
	var i4, uM, i5, i6, i7, i8, uN, uO, i9, ja, uP, uQ, jb, uR, jc, jd int64
	var je, jf, uS, uT, jg, jh, uU, uV, uW, uX, aY, uY, uZ, ji, jj, z int64
	var jk, u0, u1, aZ, u2, u3, jl, jm, A, jn, u4, u5, a0, u6, u7, jo int64
	var jp, B, jq, u8, u9, a1, va, vb, jr, js, C, jt, vc, vd, ju, ve int64
	var vf, vg, vh, vi, jv, vj, jw, vk, vl, b0, jx, jy, vm, vn, vo, vp int64
	var jz, E, jA, jB, jC, jD, vq, vr, b1, vs, vt, vu, vv, jE, vw, vx int64
	var b2, vy, vz, vA, vB, vC, vD, vE, vF, jF, jG, vG, vH, vI, vJ, jH int64
	var jI, jJ, vK, vL, vM, jK, jL, jM, vN, vO, vP, vQ, vR, vS, vT, vU int64
	var vV, vW, vX, vY, vZ, v0, v1, jN, v2, jO, v3, jP, v4, jQ, v5, v6 int64
	var v7, jR, jS, v8, v9, jT, jU, wa, wb, jV, jW, wc, wd, we, wf, wg int64
	var wh, wi, wj, wk, wl, wm, wn, jX, wo, a2, jY, wp, jZ, wq, j0, wr int64
	var j1, ws, j2, wt, j3, wu, j, j4, wv, ww, wx, wy, wz, j5, wA, j6 int64
	var wB, j7, wC, j8, wD, wE, wF, wG, wH, j9, wI, ka, wJ, wK, wL, wM int64
	var wN, wO, wP, wQ, wR, wS, wT, wU, wV, kb, wW, wX, wY, wZ, w0, kc int64
	var w1, w2, w3, w4, w5, kd, w6, w7, w8, w9, xa, ke int64
	var xb, kf, kg, kh, ki, kj, kk, kl, km, kn, ko, kp, kq, kr, ks, kt float64
	var ku, xc, xd, xe, xf, kv, kw, kx, ky, kz, b3, xg, xh, kA, kB, kC float64
	var kD, b4, kE, kF, kG, kH, b5, xi, xj, xk float64
	kI = m.G0
	b = kI - 7552
	m.G0 = b
	if 33030144 <= uint32(b+3456) {
		goto t
	}
	kJ = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(kJ-(b+3456)) < 131073 {
		goto t
	}
	Fn474(m, b+3456)
	a = m.M
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
t:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = f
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
	kL = 0
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	b6 = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(b6<<1)+uint32(_consts[2]))))
	a3 = b6 * 12
	Q = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[3])))
	kM = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[4])))
	if uint32(kM) <= uint32(Q) {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[3]))) = Q + b7
	kN = *(*int32)(unsafe.Add(a, _consts[5]))
	kO = 37
	*(*uint8)(unsafe.Add(a, uint32(kN+int32(uint32(Q)>>4)))) = uint8(kO)
	c = Q
ab:
	kQ = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(kQ+c))) = kL
	R = c + 32
	b8 = 0
ac:
	b9 = 0
	kR = *(*int32)(unsafe.Add(a, _consts[0]))
	ca = kR + R
	*(*uint8)(unsafe.Add(a, uint32(ca+-16))) = uint8(b9)
	h6 = 0
	*(*int64)(unsafe.Add(a, uint32(ca+-24))) = h6
	kS = *(*int32)(unsafe.Add(a, _consts[0]))
	cb = kS + R
	*(*uint8)(unsafe.Add(a, uint32(cb))) = uint8(b9)
	*(*int64)(unsafe.Add(a, uint32(cb+-8))) = h6
	a4 = b8 + 2
	if 24 != a4 {
		R = R + 32
		b8 = a4
		goto ac
	}
	kT = 0
	kU = *(*int32)(unsafe.Add(a, _consts[0]))
	cc = kU + c + a4<<4
	*(*int64)(unsafe.Add(a, uint32(cc)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(cc)+16)) = uint8(kT)
	kV = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(kV+c)+4)) = 25
	d = h + c
	kW = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+80)) = uint8(kW)
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = 4678972831512395776
	kX = 0
	cd = *(*int32)(unsafe.Add(a, _consts[6]))
	if cd == kX {
		goto u
	}
	if uint32(c) < uint32(cd) {
		goto ad
	}
	kY = *(*int32)(unsafe.Add(a, _consts[8]))
	ce = int32(uint32(c) >> 5)
	cf = kY + ce&134217472 + ce&224
	ta = *(*int64)(unsafe.Add(a, uint32(cf)))
	tb = *(*int64)(unsafe.Add(a, uint32(cf)+16))
	if ta&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(tb^-1) == 0 {
		goto u
	}
ad:
	kZ = *(*int32)(unsafe.Add(a, _consts[7]))
	k0 = 1
	*(*uint8)(unsafe.Add(a, uint32(kZ+int32(uint32(c)>>9)))) = uint8(k0)
u:
	k1 = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(k1)
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 4678975030535651328
	k2 = 0
	cg = *(*int32)(unsafe.Add(a, _consts[6]))
	if cg == k2 {
		goto v
	}
	if uint32(c) < uint32(cg) {
		goto ae
	}
	k3 = *(*int32)(unsafe.Add(a, _consts[8]))
	ch = int32(uint32(c) >> 5)
	ci = k3 + ch&134217472 + ch&224
	tc = *(*int64)(unsafe.Add(a, uint32(ci)))
	td = *(*int64)(unsafe.Add(a, uint32(ci)+16))
	if tc&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(td^-1) == 0 {
		goto v
	}
ae:
	k4 = *(*int32)(unsafe.Add(a, _consts[7]))
	k5 = 1
	*(*uint8)(unsafe.Add(a, uint32(k4+int32(uint32(c)>>9)))) = uint8(k5)
v:
	k6 = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(k6)
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = 4678976130047279104
	k7 = 0
	cj = *(*int32)(unsafe.Add(a, _consts[6]))
	if cj == k7 {
		goto w
	}
	if uint32(c) < uint32(cj) {
		goto af
	}
	k8 = *(*int32)(unsafe.Add(a, _consts[8]))
	ck = int32(uint32(c) >> 5)
	cl = k8 + ck&134217472 + ck&224
	te = *(*int64)(unsafe.Add(a, uint32(cl)))
	tf = *(*int64)(unsafe.Add(a, uint32(cl)+16))
	if te&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(tf^-1) == 0 {
		goto w
	}
af:
	k9 = *(*int32)(unsafe.Add(a, _consts[7]))
	la = 1
	*(*uint8)(unsafe.Add(a, uint32(k9+int32(uint32(c)>>9)))) = uint8(la)
w:
	lb = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(lb)
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 4678977229558906880
	lc = 0
	cm = *(*int32)(unsafe.Add(a, _consts[6]))
	if cm == lc {
		goto x
	}
	if uint32(c) < uint32(cm) {
		goto ag
	}
	ld = *(*int32)(unsafe.Add(a, _consts[8]))
	cn = int32(uint32(c) >> 5)
	co = ld + cn&134217472 + cn&224
	tg = *(*int64)(unsafe.Add(a, uint32(co)))
	th = *(*int64)(unsafe.Add(a, uint32(co)+16))
	if tg&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(th^-1) == 0 {
		goto x
	}
ag:
	le = *(*int32)(unsafe.Add(a, _consts[7]))
	lf = 1
	*(*uint8)(unsafe.Add(a, uint32(le+int32(uint32(c)>>9)))) = uint8(lf)
x:
	lg = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+96)) = uint8(lg)
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = 4678978329070534656
	lh = 0
	cp = *(*int32)(unsafe.Add(a, _consts[6]))
	if cp == lh {
		goto y
	}
	if uint32(c) < uint32(cp) {
		goto ah
	}
	li = *(*int32)(unsafe.Add(a, _consts[8]))
	cq = int32(uint32(c) >> 5)
	cr = li + cq&134217472 + cq&224
	ti = *(*int64)(unsafe.Add(a, uint32(cr)))
	tj = *(*int64)(unsafe.Add(a, uint32(cr)+16))
	if ti&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(tj^-1) == 0 {
		goto y
	}
ah:
	lj = *(*int32)(unsafe.Add(a, _consts[7]))
	lk = 1
	*(*uint8)(unsafe.Add(a, uint32(lj+int32(uint32(c)>>9)))) = uint8(lk)
y:
	ll = Fn975(m)
	a = m.M
	lm = m.ExcPending
	if lm != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = base.F64_convert_i32_u(ll)
	h7 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = h7
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = h7
	tk = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = tk
	Fn2110(m, b+5504, b+2144, 72264, 1052064)
	a = m.M
	ln = m.ExcPending
	if ln != 0 {
		goto a
	}
	xb = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(h8)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = xb
	if uint32(base.I32_wrap_i64(h8)) < 3 {
		goto c
	}
	lo = 0
	cs = *(*int32)(unsafe.Add(a, _consts[6]))
	if cs == lo {
		goto c
	}
	if uint32(c) < uint32(cs) {
		goto ai
	}
	lp = *(*int32)(unsafe.Add(a, _consts[8]))
	ct = int32(uint32(c) >> 5)
	cu = lp + ct&134217472 + ct&224
	tl = *(*int64)(unsafe.Add(a, uint32(cu)))
	tm = *(*int64)(unsafe.Add(a, uint32(cu)+16))
	if tl&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(tm^-1) == 0 {
		goto c
	}
ai:
	lq = *(*int32)(unsafe.Add(a, _consts[7]))
	lr = 1
	*(*uint8)(unsafe.Add(a, uint32(lq+int32(uint32(c)>>9)))) = uint8(lr)
c:
	ls = 0
	e = *(*int32)(unsafe.Add(a, _consts[12]))
	cv = Fn1981(m, ls, 6)
	a = m.M
	lt = *(*int32)(unsafe.Add(a, _consts[0]))
	cw = cv + lt
	*(*int32)(unsafe.Add(a, uint32(cw)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(cw))) = e + 4
	lu = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+112)) = uint8(lu)
	*(*float64)(unsafe.Add(a, uint32(d)+104)) = base.F64_convert_i32_u(cv)
	lv = 0
	cx = *(*int32)(unsafe.Add(a, _consts[6]))
	if cx == lv {
		goto z
	}
	if uint32(c) < uint32(cx) {
		goto aj
	}
	lw = *(*int32)(unsafe.Add(a, _consts[8]))
	cy = int32(uint32(c) >> 5)
	cz = lw + cy&134217472 + cy&224
	tn = *(*int64)(unsafe.Add(a, uint32(cz)))
	to = *(*int64)(unsafe.Add(a, uint32(cz)+16))
	if tn&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(to^-1) == 0 {
		goto z
	}
aj:
	lx = *(*int32)(unsafe.Add(a, _consts[7]))
	ly = 1
	*(*uint8)(unsafe.Add(a, uint32(lx+int32(uint32(c)>>9)))) = uint8(ly)
z:
	cA = 0
	cB = Fn1981(m, cA, 6)
	a = m.M
	lz = *(*int32)(unsafe.Add(a, _consts[0]))
	cC = cB + lz
	*(*int32)(unsafe.Add(a, uint32(cC)+4)) = cA
	*(*int32)(unsafe.Add(a, uint32(cC))) = e + 7
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = 6
	kf = base.F64_convert_i32_u(cB)
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = kf
	cD = b + 3424
	lA = 2
	cE = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(cE<<1)+uint32(_consts[2]))))
	a5 = cE * 12
	S = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[3])))
	lB = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[4])))
	if uint32(lB) <= uint32(S) {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[3]))) = S + cF
	lC = *(*int32)(unsafe.Add(a, _consts[5]))
	lD = 7
	*(*uint8)(unsafe.Add(a, uint32(lC+int32(uint32(S)>>4)))) = uint8(lD)
	T = S
al:
	*(*int64)(unsafe.Add(a, uint32(cD)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(cD))) = base.F64_convert_i32_u(T)
	lF = 0
	lG = *(*int32)(unsafe.Add(a, _consts[0]))
	U = lG + T
	*(*uint16)(unsafe.Add(a, uint32(U)+2)) = uint16(lA)
	*(*uint16)(unsafe.Add(a, uint32(U))) = uint16(lF)
	*(*int64)(unsafe.Add(a, uint32(U)+4)) = 65536
	cG = T + 16
	cH = 2147483647
	if uint32(cG) < uint32(cH) {
		goto am
	}
	cI = cH
an:
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = cI
	kg = *(*float64)(unsafe.Add(a, uint32(b)+3424))
	V = h + base.I32_trunc_sat_f64_u(kg)
	lH = 6
	*(*uint8)(unsafe.Add(a, uint32(V)+16)) = uint8(lH)
	*(*float64)(unsafe.Add(a, uint32(V)+24)) = kf
	lI = 1
	*(*uint16)(unsafe.Add(a, uint32(V))) = uint16(lI)
	cJ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[14])))
	if cJ != 0 {
		goto ao
	}
	lJ = 0
	lK = m.G0
	s = lK - 32
	m.G0 = s
	lL = *(*int32)(unsafe.Add(a, _consts[0]))
	F = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[15])))
	a6 = Fn2071(m, F, F)
	a = m.M
	cK = F << 3
	if cK == lJ {
		goto ap
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[0]))
	lM = *(*int32)(unsafe.Add(a, uint32(a7+a6)+4))
	base.MemoryCopy(m, a7+lM, a7+75888, cK)
ap:
	if F < 1 {
		goto aq
	}
	lN = 0
	lO = *(*int32)(unsafe.Add(a, _consts[0]))
	a8 = 75888
	a9 = lN
	ba = lO
ar:
	h9 = *(*int64)(unsafe.Add(a, uint32(ba+a8)))
	if h9&-8796093022208 != -1618481116086272 {
		cL = ba
		goto as
	}
	lP = Fn2080(m, base.I32_wrap_i64(h9))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(s)+16)) = base.F64_convert_i32_u(lP)
	ia = 72
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = ia
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = ia
	tp = *(*int64)(unsafe.Add(a, uint32(s)+16))
	*(*int64)(unsafe.Add(a, uint32(s))) = tp
	Fn2077(m, a6, a9, s)
	a = m.M
	lQ = *(*int32)(unsafe.Add(a, _consts[0]))
	cL = lQ
as:
	cM = a9 + 1
	if F != cM {
		a8 = a8 + 8
		a9 = cM
		ba = cL
		goto ar
	}
aq:
	m.G0 = s + 32
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = base.F64_convert_i32_u(a6)
	ib = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = ib
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = ib
	tq = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = tq
	tr = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = tr
	ts = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = ts
	Fn1003(m, b+5504, b+2128, 1053936, b+2112)
	a = m.M
	lR = m.ExcPending
	if lR != 0 {
		goto a
	}
at:
	ic = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	if 33030144 <= uint32(b+5504) {
		goto A
	}
	lS = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(lS-(b+5504)) < 131073 {
		goto A
	}
	Fn474(m, b+5504)
	a = m.M
	lT = m.ExcPending
	if lT != 0 {
		goto a
	}
A:
	cN = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	cO = int32(*(*uint16)(unsafe.Add(a, uint32(cN<<1)+uint32(_consts[2]))))
	bb = cN * 12
	W = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[3])))
	lU = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[4])))
	if uint32(lU) <= uint32(W) {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[3]))) = W + cO
	lV = *(*int32)(unsafe.Add(a, _consts[5]))
	lW = 37
	*(*uint8)(unsafe.Add(a, uint32(lV+int32(uint32(W)>>4)))) = uint8(lW)
	k = W
av:
	lY = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(lY+k))) = c
	X = k + 32
	cP = 0
aw:
	cQ = 0
	lZ = *(*int32)(unsafe.Add(a, _consts[0]))
	cR = lZ + X
	*(*uint8)(unsafe.Add(a, uint32(cR+-16))) = uint8(cQ)
	id = 0
	*(*int64)(unsafe.Add(a, uint32(cR+-24))) = id
	l1 = *(*int32)(unsafe.Add(a, _consts[0]))
	cS = l1 + X
	*(*uint8)(unsafe.Add(a, uint32(cS))) = uint8(cQ)
	*(*int64)(unsafe.Add(a, uint32(cS+-8))) = id
	cT = cP + 2
	if 2 != cT {
		X = X + 32
		cP = cT
		goto aw
	}
	l2 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(l2+k)+4)) = 2
	Y = h + k
	*(*uint8)(unsafe.Add(a, uint32(Y)+32)) = uint8(ic)
	*(*float64)(unsafe.Add(a, uint32(Y)+24)) = kg
	if uint32(base.I32_wrap_i64(ic)) < 3 {
		goto d
	}
	l3 = 0
	cU = *(*int32)(unsafe.Add(a, _consts[6]))
	if cU == l3 {
		goto d
	}
	if uint32(k) < uint32(cU) {
		goto ax
	}
	l4 = *(*int32)(unsafe.Add(a, _consts[8]))
	cV = int32(uint32(k) >> 5)
	cW = l4 + cV&134217472 + cV&224
	tt = *(*int64)(unsafe.Add(a, uint32(cW)))
	tu = *(*int64)(unsafe.Add(a, uint32(cW)+16))
	if tt&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(k)>>4)))%64))&(tu^-1) == 0 {
		goto d
	}
ax:
	l5 = *(*int32)(unsafe.Add(a, _consts[7]))
	l6 = 1
	*(*uint8)(unsafe.Add(a, uint32(l5+int32(uint32(k)>>9)))) = uint8(l6)
d:
	cX = 0
	*(*uint8)(unsafe.Add(a, uint32(Y)+16)) = uint8(cX)
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = 0
	D = e + 3
	cY = Fn1981(m, cX, 6)
	a = m.M
	l7 = *(*int32)(unsafe.Add(a, _consts[0]))
	cZ = cY + l7
	*(*int32)(unsafe.Add(a, uint32(cZ)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(cZ))) = D
	l8 = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+128)) = uint8(l8)
	*(*float64)(unsafe.Add(a, uint32(d)+120)) = base.F64_convert_i32_u(cY)
	l9 = 0
	c0 = *(*int32)(unsafe.Add(a, _consts[6]))
	if c0 == l9 {
		goto B
	}
	if uint32(c) < uint32(c0) {
		goto ay
	}
	ma = *(*int32)(unsafe.Add(a, _consts[8]))
	c1 = int32(uint32(c) >> 5)
	c2 = ma + c1&134217472 + c1&224
	tv = *(*int64)(unsafe.Add(a, uint32(c2)))
	tw = *(*int64)(unsafe.Add(a, uint32(c2)+16))
	if tv&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(tw^-1) == 0 {
		goto B
	}
ay:
	mb = *(*int32)(unsafe.Add(a, _consts[7]))
	mc = 1
	*(*uint8)(unsafe.Add(a, uint32(mb+int32(uint32(c)>>9)))) = uint8(mc)
B:
	md = 0
	c3 = Fn1981(m, md, 6)
	a = m.M
	me = *(*int32)(unsafe.Add(a, _consts[0]))
	c4 = c3 + me
	*(*int32)(unsafe.Add(a, uint32(c4)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(c4))) = e + 76
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = 6
	kh = base.F64_convert_i32_u(c3)
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = kh
	mf = 2
	c5 = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(c5<<1)+uint32(_consts[2]))))
	bc = c5 * 12
	Z = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[3])))
	mg = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[4])))
	if uint32(mg) <= uint32(Z) {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[3]))) = Z + c6
	mh = *(*int32)(unsafe.Add(a, _consts[5]))
	mi = 7
	*(*uint8)(unsafe.Add(a, uint32(mh+int32(uint32(Z)>>4)))) = uint8(mi)
	aa = Z
aA:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = base.F64_convert_i32_u(aa)
	mk = 0
	ml = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = ml + aa
	*(*uint16)(unsafe.Add(a, uint32(ab)+2)) = uint16(mf)
	*(*uint16)(unsafe.Add(a, uint32(ab))) = uint16(mk)
	*(*int64)(unsafe.Add(a, uint32(ab)+4)) = 65536
	c7 = aa + 16
	c8 = 2147483647
	if uint32(c7) < uint32(c8) {
		goto aB
	}
	c9 = c8
aC:
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = c9
	tx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = tx
	ty = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = ty
	ki = *(*float64)(unsafe.Add(a, uint32(b)+3424))
	ac = h + base.I32_trunc_sat_f64_u(ki)
	mm = 6
	*(*uint8)(unsafe.Add(a, uint32(ac)+16)) = uint8(mm)
	*(*float64)(unsafe.Add(a, uint32(ac)+24)) = kh
	mn = 1
	*(*uint16)(unsafe.Add(a, uint32(ac))) = uint16(mn)
	da = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[16])))
	if da != 0 {
		goto aD
	}
	mo = 0
	mp = m.G0
	t = mp - 32
	m.G0 = t
	mq = *(*int32)(unsafe.Add(a, _consts[0]))
	G = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[17])))
	bd = Fn2071(m, G, G)
	a = m.M
	db = G << 3
	if db == mo {
		goto aE
	}
	be = *(*int32)(unsafe.Add(a, _consts[0]))
	mr = *(*int32)(unsafe.Add(a, uint32(be+bd)+4))
	base.MemoryCopy(m, be+mr, be+75944, db)
aE:
	if G < 1 {
		goto aF
	}
	ms = 0
	mt = *(*int32)(unsafe.Add(a, _consts[0]))
	bf = 75944
	bg = ms
	bh = mt
aG:
	ie = *(*int64)(unsafe.Add(a, uint32(bh+bf)))
	if ie&-8796093022208 != -1618481116086272 {
		dc = bh
		goto aH
	}
	mu = Fn2080(m, base.I32_wrap_i64(ie))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(t)+16)) = base.F64_convert_i32_u(mu)
	ig = 72
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = ig
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = ig
	tz = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(t))) = tz
	Fn2077(m, bd, bg, t)
	a = m.M
	mv = *(*int32)(unsafe.Add(a, _consts[0]))
	dc = mv
aH:
	dd = bg + 1
	if G != dd {
		bf = bf + 8
		bg = dd
		bh = dc
		goto aG
	}
aF:
	m.G0 = t + 32
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = base.F64_convert_i32_u(bd)
	ih = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = ih
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = ih
	tA = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = tA
	tB = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = tB
	tC = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = tC
	Fn1003(m, b+5504, b+2096, 1054008, b+2080)
	a = m.M
	mw = m.ExcPending
	if mw != 0 {
		goto a
	}
aI:
	ii = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	if 33030144 <= uint32(b+5504) {
		goto C
	}
	mx = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(mx-(b+5504)) < 131073 {
		goto C
	}
	Fn474(m, b+5504)
	a = m.M
	my = m.ExcPending
	if my != 0 {
		goto a
	}
C:
	de = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	df = int32(*(*uint16)(unsafe.Add(a, uint32(de<<1)+uint32(_consts[2]))))
	bi = de * 12
	ad = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[3])))
	mz = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[4])))
	if uint32(mz) <= uint32(ad) {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[3]))) = ad + df
	mA = *(*int32)(unsafe.Add(a, _consts[5]))
	mB = 37
	*(*uint8)(unsafe.Add(a, uint32(mA+int32(uint32(ad)>>4)))) = uint8(mB)
	l = ad
aK:
	mD = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(mD+l))) = c
	ae = l + 32
	dg = 0
aL:
	dh = 0
	mE = *(*int32)(unsafe.Add(a, _consts[0]))
	di = mE + ae
	*(*uint8)(unsafe.Add(a, uint32(di+-16))) = uint8(dh)
	ij = 0
	*(*int64)(unsafe.Add(a, uint32(di+-24))) = ij
	mF = *(*int32)(unsafe.Add(a, _consts[0]))
	dj = mF + ae
	*(*uint8)(unsafe.Add(a, uint32(dj))) = uint8(dh)
	*(*int64)(unsafe.Add(a, uint32(dj+-8))) = ij
	dk = dg + 2
	if 2 != dk {
		ae = ae + 32
		dg = dk
		goto aL
	}
	mG = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(mG+l)+4)) = 2
	af = h + l
	*(*uint8)(unsafe.Add(a, uint32(af)+32)) = uint8(ii)
	*(*float64)(unsafe.Add(a, uint32(af)+24)) = ki
	if uint32(base.I32_wrap_i64(ii)) < 3 {
		goto e
	}
	mH = 0
	dl = *(*int32)(unsafe.Add(a, _consts[6]))
	if dl == mH {
		goto e
	}
	if uint32(l) < uint32(dl) {
		goto aM
	}
	mI = *(*int32)(unsafe.Add(a, _consts[8]))
	dm = int32(uint32(l) >> 5)
	dn = mI + dm&134217472 + dm&224
	tD = *(*int64)(unsafe.Add(a, uint32(dn)))
	tE = *(*int64)(unsafe.Add(a, uint32(dn)+16))
	if tD&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l)>>4)))%64))&(tE^-1) == 0 {
		goto e
	}
aM:
	mJ = *(*int32)(unsafe.Add(a, _consts[7]))
	mK = 1
	*(*uint8)(unsafe.Add(a, uint32(mJ+int32(uint32(l)>>9)))) = uint8(mK)
e:
	do = 0
	*(*uint8)(unsafe.Add(a, uint32(af)+16)) = uint8(do)
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = 0
	dp = Fn1981(m, do, 6)
	a = m.M
	mL = *(*int32)(unsafe.Add(a, _consts[0]))
	dq = dp + mL
	*(*int32)(unsafe.Add(a, uint32(dq)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(dq))) = D
	mM = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+144)) = uint8(mM)
	kj = base.F64_convert_i32_u(dp)
	*(*float64)(unsafe.Add(a, uint32(d)+136)) = kj
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3408)) = kj
	mN = 0
	dr = *(*int32)(unsafe.Add(a, _consts[6]))
	if dr == mN {
		goto D
	}
	if uint32(c) < uint32(dr) {
		goto aN
	}
	mO = *(*int32)(unsafe.Add(a, _consts[8]))
	ds = int32(uint32(c) >> 5)
	dt = mO + ds&134217472 + ds&224
	tF = *(*int64)(unsafe.Add(a, uint32(dt)))
	tG = *(*int64)(unsafe.Add(a, uint32(dt)+16))
	if tF&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(tG^-1) == 0 {
		goto D
	}
aN:
	mP = *(*int32)(unsafe.Add(a, _consts[7]))
	mQ = 1
	*(*uint8)(unsafe.Add(a, uint32(mP+int32(uint32(c)>>9)))) = uint8(mQ)
D:
	mR = 0
	du = Fn1981(m, mR, 6)
	a = m.M
	mS = *(*int32)(unsafe.Add(a, _consts[0]))
	dv = du + mS
	*(*int32)(unsafe.Add(a, uint32(dv)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(dv))) = e + 77
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = 6
	kk = base.F64_convert_i32_u(du)
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = kk
	mT = 2
	dw = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	dx = int32(*(*uint16)(unsafe.Add(a, uint32(dw<<1)+uint32(_consts[2]))))
	bj = dw * 12
	ag = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[3])))
	mU = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[4])))
	if uint32(mU) <= uint32(ag) {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[3]))) = ag + dx
	mV = *(*int32)(unsafe.Add(a, _consts[5]))
	mW = 7
	*(*uint8)(unsafe.Add(a, uint32(mV+int32(uint32(ag)>>4)))) = uint8(mW)
	ah = ag
aP:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = base.F64_convert_i32_u(ah)
	mY = 0
	mZ = *(*int32)(unsafe.Add(a, _consts[0]))
	ai = mZ + ah
	*(*uint16)(unsafe.Add(a, uint32(ai)+2)) = uint16(mT)
	*(*uint16)(unsafe.Add(a, uint32(ai))) = uint16(mY)
	*(*int64)(unsafe.Add(a, uint32(ai)+4)) = 65536
	dy = ah + 16
	dz = 2147483647
	if uint32(dy) < uint32(dz) {
		goto aQ
	}
	dA = dz
aR:
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = dA
	tH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = tH
	tI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = tI
	kl = *(*float64)(unsafe.Add(a, uint32(b)+3424))
	aj = h + base.I32_trunc_sat_f64_u(kl)
	m0 = 6
	*(*uint8)(unsafe.Add(a, uint32(aj)+16)) = uint8(m0)
	*(*float64)(unsafe.Add(a, uint32(aj)+24)) = kk
	m1 = 1
	*(*uint16)(unsafe.Add(a, uint32(aj))) = uint16(m1)
	dB = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[18])))
	if dB != 0 {
		goto aS
	}
	m2 = 0
	m3 = m.G0
	u = m3 - 32
	m.G0 = u
	m4 = *(*int32)(unsafe.Add(a, _consts[0]))
	H = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[19])))
	bk = Fn2071(m, H, H)
	a = m.M
	dC = H << 3
	if dC == m2 {
		goto aT
	}
	bl = *(*int32)(unsafe.Add(a, _consts[0]))
	m5 = *(*int32)(unsafe.Add(a, uint32(bl+bk)+4))
	base.MemoryCopy(m, bl+m5, bl+77560, dC)
aT:
	if H < 1 {
		goto aU
	}
	m6 = 0
	m7 = *(*int32)(unsafe.Add(a, _consts[0]))
	bm = 77560
	bn = m6
	bo = m7
aV:
	ik = *(*int64)(unsafe.Add(a, uint32(bo+bm)))
	if ik&-8796093022208 != -1618481116086272 {
		dD = bo
		goto aW
	}
	m8 = Fn2080(m, base.I32_wrap_i64(ik))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(u)+16)) = base.F64_convert_i32_u(m8)
	il = 72
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = il
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = il
	tJ = *(*int64)(unsafe.Add(a, uint32(u)+16))
	*(*int64)(unsafe.Add(a, uint32(u))) = tJ
	Fn2077(m, bk, bn, u)
	a = m.M
	m9 = *(*int32)(unsafe.Add(a, _consts[0]))
	dD = m9
aW:
	dE = bn + 1
	if H != dE {
		bm = bm + 8
		bn = dE
		bo = dD
		goto aV
	}
aU:
	m.G0 = u + 32
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = base.F64_convert_i32_u(bk)
	im = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = im
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = im
	tK = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = tK
	tL = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = tL
	tM = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = tM
	Fn1003(m, b+5504, b+2064, 1054728, b+2048)
	a = m.M
	na = m.ExcPending
	if na != 0 {
		goto a
	}
aX:
	in = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	if 33030144 <= uint32(b+5504) {
		goto E
	}
	nb = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(nb-(b+5504)) < 131073 {
		goto E
	}
	Fn474(m, b+5504)
	a = m.M
	nc = m.ExcPending
	if nc != 0 {
		goto a
	}
E:
	dF = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	dG = int32(*(*uint16)(unsafe.Add(a, uint32(dF<<1)+uint32(_consts[2]))))
	bp = dF * 12
	ak = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[3])))
	nd = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[4])))
	if uint32(nd) <= uint32(ak) {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[3]))) = ak + dG
	ne = *(*int32)(unsafe.Add(a, _consts[5]))
	nf = 37
	*(*uint8)(unsafe.Add(a, uint32(ne+int32(uint32(ak)>>4)))) = uint8(nf)
	n = ak
aZ:
	nh = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(nh+n))) = c
	al = n + 32
	dH = 0
a0:
	dI = 0
	ni = *(*int32)(unsafe.Add(a, _consts[0]))
	dJ = ni + al
	*(*uint8)(unsafe.Add(a, uint32(dJ+-16))) = uint8(dI)
	io = 0
	*(*int64)(unsafe.Add(a, uint32(dJ+-24))) = io
	nj = *(*int32)(unsafe.Add(a, _consts[0]))
	dK = nj + al
	*(*uint8)(unsafe.Add(a, uint32(dK))) = uint8(dI)
	*(*int64)(unsafe.Add(a, uint32(dK+-8))) = io
	dL = dH + 2
	if 2 != dL {
		al = al + 32
		dH = dL
		goto a0
	}
	nk = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(nk+n)+4)) = 2
	am = h + n
	*(*uint8)(unsafe.Add(a, uint32(am)+32)) = uint8(in)
	*(*float64)(unsafe.Add(a, uint32(am)+24)) = kl
	if uint32(base.I32_wrap_i64(in)) < 3 {
		goto f
	}
	nl = 0
	dM = *(*int32)(unsafe.Add(a, _consts[6]))
	if dM == nl {
		goto f
	}
	if uint32(n) < uint32(dM) {
		goto a1
	}
	nm = *(*int32)(unsafe.Add(a, _consts[8]))
	dN = int32(uint32(n) >> 5)
	dO = nm + dN&134217472 + dN&224
	tN = *(*int64)(unsafe.Add(a, uint32(dO)))
	tO = *(*int64)(unsafe.Add(a, uint32(dO)+16))
	if tN&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(n)>>4)))%64))&(tO^-1) == 0 {
		goto f
	}
a1:
	nn = *(*int32)(unsafe.Add(a, _consts[7]))
	no = 1
	*(*uint8)(unsafe.Add(a, uint32(nn+int32(uint32(n)>>9)))) = uint8(no)
f:
	dP = 0
	*(*uint8)(unsafe.Add(a, uint32(am)+16)) = uint8(dP)
	*(*int64)(unsafe.Add(a, uint32(am)+8)) = 0
	dQ = Fn1981(m, dP, 6)
	a = m.M
	np = *(*int32)(unsafe.Add(a, _consts[0]))
	dR = dQ + np
	*(*int32)(unsafe.Add(a, uint32(dR)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(dR))) = D
	nq = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+160)) = uint8(nq)
	*(*float64)(unsafe.Add(a, uint32(d)+152)) = base.F64_convert_i32_u(dQ)
	nr = 0
	dS = *(*int32)(unsafe.Add(a, _consts[6]))
	if dS == nr {
		goto F
	}
	if uint32(c) < uint32(dS) {
		goto a2
	}
	ns = *(*int32)(unsafe.Add(a, _consts[8]))
	dT = int32(uint32(c) >> 5)
	dU = ns + dT&134217472 + dT&224
	tP = *(*int64)(unsafe.Add(a, uint32(dU)))
	tQ = *(*int64)(unsafe.Add(a, uint32(dU)+16))
	if tP&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(tQ^-1) == 0 {
		goto F
	}
a2:
	nt = *(*int32)(unsafe.Add(a, _consts[7]))
	nu = 1
	*(*uint8)(unsafe.Add(a, uint32(nt+int32(uint32(c)>>9)))) = uint8(nu)
F:
	nv = 0
	dV = Fn1981(m, nv, 6)
	a = m.M
	nw = *(*int32)(unsafe.Add(a, _consts[0]))
	dW = dV + nw
	*(*int32)(unsafe.Add(a, uint32(dW)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(dW))) = e + 96
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = 6
	km = base.F64_convert_i32_u(dV)
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = km
	nx = 2
	dX = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	dY = int32(*(*uint16)(unsafe.Add(a, uint32(dX<<1)+uint32(_consts[2]))))
	bq = dX * 12
	an = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[3])))
	ny = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[4])))
	if uint32(ny) <= uint32(an) {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[3]))) = an + dY
	nz = *(*int32)(unsafe.Add(a, _consts[5]))
	nA = 7
	*(*uint8)(unsafe.Add(a, uint32(nz+int32(uint32(an)>>4)))) = uint8(nA)
	ao = an
a4:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = base.F64_convert_i32_u(ao)
	nC = 0
	nD = *(*int32)(unsafe.Add(a, _consts[0]))
	ap = nD + ao
	*(*uint16)(unsafe.Add(a, uint32(ap)+2)) = uint16(nx)
	*(*uint16)(unsafe.Add(a, uint32(ap))) = uint16(nC)
	*(*int64)(unsafe.Add(a, uint32(ap)+4)) = 65536
	dZ = ao + 16
	d0 = 2147483647
	if uint32(dZ) < uint32(d0) {
		goto a5
	}
	d1 = d0
a6:
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = d1
	tR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = tR
	tS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = tS
	kn = *(*float64)(unsafe.Add(a, uint32(b)+3424))
	aq = h + base.I32_trunc_sat_f64_u(kn)
	nE = 6
	*(*uint8)(unsafe.Add(a, uint32(aq)+16)) = uint8(nE)
	*(*float64)(unsafe.Add(a, uint32(aq)+24)) = km
	nF = 1
	*(*uint16)(unsafe.Add(a, uint32(aq))) = uint16(nF)
	d2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[20])))
	if d2 != 0 {
		goto a7
	}
	nG = 0
	nH = m.G0
	v = nH - 32
	m.G0 = v
	nI = *(*int32)(unsafe.Add(a, _consts[0]))
	I = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[21])))
	br = Fn2071(m, I, I)
	a = m.M
	d3 = I << 3
	if d3 == nG {
		goto a8
	}
	bs = *(*int32)(unsafe.Add(a, _consts[0]))
	nJ = *(*int32)(unsafe.Add(a, uint32(bs+br)+4))
	base.MemoryCopy(m, bs+nJ, bs+77680, d3)
a8:
	if I < 1 {
		goto a9
	}
	nK = 0
	nL = *(*int32)(unsafe.Add(a, _consts[0]))
	bt = 77680
	bu = nK
	bv = nL
ba:
	ip = *(*int64)(unsafe.Add(a, uint32(bv+bt)))
	if ip&-8796093022208 != -1618481116086272 {
		d4 = bv
		goto bb
	}
	nM = Fn2080(m, base.I32_wrap_i64(ip))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(v)+16)) = base.F64_convert_i32_u(nM)
	iq = 72
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = iq
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = iq
	tT = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(v))) = tT
	Fn2077(m, br, bu, v)
	a = m.M
	nN = *(*int32)(unsafe.Add(a, _consts[0]))
	d4 = nN
bb:
	d5 = bu + 1
	if I != d5 {
		bt = bt + 8
		bu = d5
		bv = d4
		goto ba
	}
a9:
	m.G0 = v + 32
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = base.F64_convert_i32_u(br)
	ir = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = ir
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = ir
	tU = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = tU
	tV = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = tV
	tW = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = tW
	Fn1003(m, b+5504, b+2032, 1054872, b+2016)
	a = m.M
	nO = m.ExcPending
	if nO != 0 {
		goto a
	}
bc:
	is = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	if 33030144 <= uint32(b+5504) {
		goto G
	}
	nP = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(nP-(b+5504)) < 131073 {
		goto G
	}
	Fn474(m, b+5504)
	a = m.M
	nQ = m.ExcPending
	if nQ != 0 {
		goto a
	}
G:
	d6 = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	d7 = int32(*(*uint16)(unsafe.Add(a, uint32(d6<<1)+uint32(_consts[2]))))
	bw = d6 * 12
	ar = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[3])))
	nR = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[4])))
	if uint32(nR) <= uint32(ar) {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[3]))) = ar + d7
	nS = *(*int32)(unsafe.Add(a, _consts[5]))
	nT = 37
	*(*uint8)(unsafe.Add(a, uint32(nS+int32(uint32(ar)>>4)))) = uint8(nT)
	o = ar
be:
	nV = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(nV+o))) = c
	as = o + 32
	d8 = 0
bf:
	d9 = 0
	nW = *(*int32)(unsafe.Add(a, _consts[0]))
	ea = nW + as
	*(*uint8)(unsafe.Add(a, uint32(ea+-16))) = uint8(d9)
	it = 0
	*(*int64)(unsafe.Add(a, uint32(ea+-24))) = it
	nX = *(*int32)(unsafe.Add(a, _consts[0]))
	eb = nX + as
	*(*uint8)(unsafe.Add(a, uint32(eb))) = uint8(d9)
	*(*int64)(unsafe.Add(a, uint32(eb+-8))) = it
	ec = d8 + 2
	if 2 != ec {
		as = as + 32
		d8 = ec
		goto bf
	}
	nY = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(nY+o)+4)) = 2
	at = h + o
	*(*uint8)(unsafe.Add(a, uint32(at)+32)) = uint8(is)
	*(*float64)(unsafe.Add(a, uint32(at)+24)) = kn
	if uint32(base.I32_wrap_i64(is)) < 3 {
		goto g
	}
	nZ = 0
	ed = *(*int32)(unsafe.Add(a, _consts[6]))
	if ed == nZ {
		goto g
	}
	if uint32(o) < uint32(ed) {
		goto bg
	}
	n0 = *(*int32)(unsafe.Add(a, _consts[8]))
	ee = int32(uint32(o) >> 5)
	ef = n0 + ee&134217472 + ee&224
	tX = *(*int64)(unsafe.Add(a, uint32(ef)))
	tY = *(*int64)(unsafe.Add(a, uint32(ef)+16))
	if tX&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(o)>>4)))%64))&(tY^-1) == 0 {
		goto g
	}
bg:
	n1 = *(*int32)(unsafe.Add(a, _consts[7]))
	n2 = 1
	*(*uint8)(unsafe.Add(a, uint32(n1+int32(uint32(o)>>9)))) = uint8(n2)
g:
	eg = 0
	*(*uint8)(unsafe.Add(a, uint32(at)+16)) = uint8(eg)
	*(*int64)(unsafe.Add(a, uint32(at)+8)) = 0
	eh = Fn1981(m, eg, 6)
	a = m.M
	n3 = *(*int32)(unsafe.Add(a, _consts[0]))
	ei = eh + n3
	*(*int32)(unsafe.Add(a, uint32(ei)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(ei))) = D
	n4 = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+176)) = uint8(n4)
	ko = base.F64_convert_i32_u(eh)
	*(*float64)(unsafe.Add(a, uint32(d)+168)) = ko
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3392)) = ko
	n5 = 0
	ej = *(*int32)(unsafe.Add(a, _consts[6]))
	if ej == n5 {
		goto H
	}
	if uint32(c) < uint32(ej) {
		goto bh
	}
	n6 = *(*int32)(unsafe.Add(a, _consts[8]))
	ek = int32(uint32(c) >> 5)
	el = n6 + ek&134217472 + ek&224
	tZ = *(*int64)(unsafe.Add(a, uint32(el)))
	t0 = *(*int64)(unsafe.Add(a, uint32(el)+16))
	if tZ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(t0^-1) == 0 {
		goto H
	}
bh:
	n7 = *(*int32)(unsafe.Add(a, _consts[7]))
	n8 = 1
	*(*uint8)(unsafe.Add(a, uint32(n7+int32(uint32(c)>>9)))) = uint8(n8)
H:
	n9 = 0
	em = Fn1981(m, n9, 6)
	a = m.M
	oa = *(*int32)(unsafe.Add(a, _consts[0]))
	en = em + oa
	*(*int32)(unsafe.Add(a, uint32(en)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(en))) = e + 98
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = 6
	kp = base.F64_convert_i32_u(em)
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = kp
	ob = 2
	eo = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	ep = int32(*(*uint16)(unsafe.Add(a, uint32(eo<<1)+uint32(_consts[2]))))
	bx = eo * 12
	au = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[3])))
	oc = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[4])))
	if uint32(oc) <= uint32(au) {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[3]))) = au + ep
	od = *(*int32)(unsafe.Add(a, _consts[5]))
	oe = 7
	*(*uint8)(unsafe.Add(a, uint32(od+int32(uint32(au)>>4)))) = uint8(oe)
	av = au
bj:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = base.F64_convert_i32_u(av)
	og = 0
	oh = *(*int32)(unsafe.Add(a, _consts[0]))
	aw = oh + av
	*(*uint16)(unsafe.Add(a, uint32(aw)+2)) = uint16(ob)
	*(*uint16)(unsafe.Add(a, uint32(aw))) = uint16(og)
	*(*int64)(unsafe.Add(a, uint32(aw)+4)) = 65536
	eq = av + 16
	er = 2147483647
	if uint32(eq) < uint32(er) {
		goto bk
	}
	es = er
bl:
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = es
	t1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = t1
	t2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = t2
	kq = *(*float64)(unsafe.Add(a, uint32(b)+3424))
	ax = h + base.I32_trunc_sat_f64_u(kq)
	oi = 6
	*(*uint8)(unsafe.Add(a, uint32(ax)+16)) = uint8(oi)
	*(*float64)(unsafe.Add(a, uint32(ax)+24)) = kp
	oj = 1
	*(*uint16)(unsafe.Add(a, uint32(ax))) = uint16(oj)
	et = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[22])))
	if et != 0 {
		goto bm
	}
	ok = 0
	ol = m.G0
	w = ol - 32
	m.G0 = w
	om = *(*int32)(unsafe.Add(a, _consts[0]))
	J = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[23])))
	by = Fn2071(m, J, J)
	a = m.M
	eu = J << 3
	if eu == ok {
		goto bn
	}
	bz = *(*int32)(unsafe.Add(a, _consts[0]))
	on = *(*int32)(unsafe.Add(a, uint32(bz+by)+4))
	base.MemoryCopy(m, bz+on, bz+107096, eu)
bn:
	if J < 1 {
		goto bo
	}
	oo = 0
	op = *(*int32)(unsafe.Add(a, _consts[0]))
	bA = 107096
	bB = oo
	bC = op
bp:
	iu = *(*int64)(unsafe.Add(a, uint32(bC+bA)))
	if iu&-8796093022208 != -1618481116086272 {
		ev = bC
		goto bq
	}
	oq = Fn2080(m, base.I32_wrap_i64(iu))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(w)+16)) = base.F64_convert_i32_u(oq)
	iv = 72
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = iv
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = iv
	t3 = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(w))) = t3
	Fn2077(m, by, bB, w)
	a = m.M
	or = *(*int32)(unsafe.Add(a, _consts[0]))
	ev = or
bq:
	ew = bB + 1
	if J != ew {
		bA = bA + 8
		bB = ew
		bC = ev
		goto bp
	}
bo:
	m.G0 = w + 32
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = base.F64_convert_i32_u(by)
	iw = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = iw
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = iw
	t4 = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = t4
	t5 = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = t5
	t6 = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = t6
	Fn1003(m, b+5504, b+2000, 1063800, b+1984)
	a = m.M
	os = m.ExcPending
	if os != 0 {
		goto a
	}
br:
	ix = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	if 33030144 <= uint32(b+5504) {
		goto I
	}
	ot = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(ot-(b+5504)) < 131073 {
		goto I
	}
	Fn474(m, b+5504)
	a = m.M
	ou = m.ExcPending
	if ou != 0 {
		goto a
	}
I:
	ex = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	ey = int32(*(*uint16)(unsafe.Add(a, uint32(ex<<1)+uint32(_consts[2]))))
	bD = ex * 12
	ay = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[3])))
	ov = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[4])))
	if uint32(ov) <= uint32(ay) {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[3]))) = ay + ey
	ow = *(*int32)(unsafe.Add(a, _consts[5]))
	ox = 37
	*(*uint8)(unsafe.Add(a, uint32(ow+int32(uint32(ay)>>4)))) = uint8(ox)
	p = ay
bt:
	oz = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(oz+p))) = c
	az = p + 32
	ez = 0
bu:
	eA = 0
	oA = *(*int32)(unsafe.Add(a, _consts[0]))
	eB = oA + az
	*(*uint8)(unsafe.Add(a, uint32(eB+-16))) = uint8(eA)
	iy = 0
	*(*int64)(unsafe.Add(a, uint32(eB+-24))) = iy
	oB = *(*int32)(unsafe.Add(a, _consts[0]))
	eC = oB + az
	*(*uint8)(unsafe.Add(a, uint32(eC))) = uint8(eA)
	*(*int64)(unsafe.Add(a, uint32(eC+-8))) = iy
	eD = ez + 2
	if 2 != eD {
		az = az + 32
		ez = eD
		goto bu
	}
	oC = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(oC+p)+4)) = 2
	aA = h + p
	*(*uint8)(unsafe.Add(a, uint32(aA)+32)) = uint8(ix)
	*(*float64)(unsafe.Add(a, uint32(aA)+24)) = kq
	if uint32(base.I32_wrap_i64(ix)) < 3 {
		goto h
	}
	oD = 0
	eE = *(*int32)(unsafe.Add(a, _consts[6]))
	if eE == oD {
		goto h
	}
	if uint32(p) < uint32(eE) {
		goto bv
	}
	oE = *(*int32)(unsafe.Add(a, _consts[8]))
	eF = int32(uint32(p) >> 5)
	eG = oE + eF&134217472 + eF&224
	t7 = *(*int64)(unsafe.Add(a, uint32(eG)))
	t8 = *(*int64)(unsafe.Add(a, uint32(eG)+16))
	if t7&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(p)>>4)))%64))&(t8^-1) == 0 {
		goto h
	}
bv:
	oF = *(*int32)(unsafe.Add(a, _consts[7]))
	oG = 1
	*(*uint8)(unsafe.Add(a, uint32(oF+int32(uint32(p)>>9)))) = uint8(oG)
h:
	eH = 0
	*(*uint8)(unsafe.Add(a, uint32(aA)+16)) = uint8(eH)
	*(*int64)(unsafe.Add(a, uint32(aA)+8)) = 0
	eI = Fn1981(m, eH, 6)
	a = m.M
	oH = *(*int32)(unsafe.Add(a, _consts[0]))
	eJ = eI + oH
	*(*int32)(unsafe.Add(a, uint32(eJ)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(eJ))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = base.F64_convert_i32_u(eI)
	eK = 0
	eL = Fn1981(m, eK, 6)
	a = m.M
	oI = *(*int32)(unsafe.Add(a, _consts[0]))
	eM = eL + oI
	*(*int32)(unsafe.Add(a, uint32(eM)+4)) = eK
	*(*int32)(unsafe.Add(a, uint32(eM))) = e + 366
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = 6
	kr = base.F64_convert_i32_u(eL)
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = kr
	oJ = 2
	eN = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	eO = int32(*(*uint16)(unsafe.Add(a, uint32(eN<<1)+uint32(_consts[2]))))
	bE = eN * 12
	aB = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[3])))
	oK = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[4])))
	if uint32(oK) <= uint32(aB) {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[3]))) = aB + eO
	oL = *(*int32)(unsafe.Add(a, _consts[5]))
	oM = 7
	*(*uint8)(unsafe.Add(a, uint32(oL+int32(uint32(aB)>>4)))) = uint8(oM)
	aC = aB
bx:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = base.F64_convert_i32_u(aC)
	oO = 0
	oP = *(*int32)(unsafe.Add(a, _consts[0]))
	aD = oP + aC
	*(*uint16)(unsafe.Add(a, uint32(aD)+2)) = uint16(oJ)
	*(*uint16)(unsafe.Add(a, uint32(aD))) = uint16(oO)
	*(*int64)(unsafe.Add(a, uint32(aD)+4)) = 65536
	eP = aC + 16
	eQ = 2147483647
	if uint32(eP) < uint32(eQ) {
		goto by
	}
	eR = eQ
bz:
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = eR
	t9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = t9
	ua = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = ua
	ks = *(*float64)(unsafe.Add(a, uint32(b)+3424))
	aE = h + base.I32_trunc_sat_f64_u(ks)
	oQ = 6
	*(*uint8)(unsafe.Add(a, uint32(aE)+16)) = uint8(oQ)
	*(*float64)(unsafe.Add(a, uint32(aE)+24)) = kr
	oR = 1
	*(*uint16)(unsafe.Add(a, uint32(aE))) = uint16(oR)
	eS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[24])))
	if eS != 0 {
		goto bA
	}
	oS = 0
	oT = m.G0
	x = oT - 32
	m.G0 = x
	oU = *(*int32)(unsafe.Add(a, _consts[0]))
	K = *(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[25])))
	bF = Fn2071(m, K, K)
	a = m.M
	eT = K << 3
	if eT == oS {
		goto bB
	}
	bG = *(*int32)(unsafe.Add(a, _consts[0]))
	oV = *(*int32)(unsafe.Add(a, uint32(bG+bF)+4))
	base.MemoryCopy(m, bG+oV, bG+107256, eT)
bB:
	if K < 1 {
		goto bC
	}
	oW = 0
	oX = *(*int32)(unsafe.Add(a, _consts[0]))
	bH = 107256
	bI = oW
	bJ = oX
bD:
	iz = *(*int64)(unsafe.Add(a, uint32(bJ+bH)))
	if iz&-8796093022208 != -1618481116086272 {
		eU = bJ
		goto bE
	}
	oY = Fn2080(m, base.I32_wrap_i64(iz))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(x)+16)) = base.F64_convert_i32_u(oY)
	iA = 72
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = iA
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = iA
	ub = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(x))) = ub
	Fn2077(m, bF, bI, x)
	a = m.M
	oZ = *(*int32)(unsafe.Add(a, _consts[0]))
	eU = oZ
bE:
	eV = bI + 1
	if K != eV {
		bH = bH + 8
		bI = eV
		bJ = eU
		goto bD
	}
bC:
	m.G0 = x + 32
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = base.F64_convert_i32_u(bF)
	iB = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = iB
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = iB
	uc = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = uc
	ud = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = ud
	ue = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = ue
	Fn1003(m, b+5504, b+1968, 1063944, b+1952)
	a = m.M
	o0 = m.ExcPending
	if o0 != 0 {
		goto a
	}
bF:
	iC = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	if 33030144 <= uint32(b+5504) {
		goto J
	}
	o1 = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(o1-(b+5504)) < 131073 {
		goto J
	}
	Fn474(m, b+5504)
	a = m.M
	o2 = m.ExcPending
	if o2 != 0 {
		goto a
	}
J:
	eW = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	eX = int32(*(*uint16)(unsafe.Add(a, uint32(eW<<1)+uint32(_consts[2]))))
	bK = eW * 12
	aF = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[3])))
	o3 = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[4])))
	if uint32(o3) <= uint32(aF) {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[3]))) = aF + eX
	o4 = *(*int32)(unsafe.Add(a, _consts[5]))
	o5 = 37
	*(*uint8)(unsafe.Add(a, uint32(o4+int32(uint32(aF)>>4)))) = uint8(o5)
	q = aF
bH:
	o7 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(o7+q))) = c
	aG = q + 32
	eY = 0
bI:
	eZ = 0
	o8 = *(*int32)(unsafe.Add(a, _consts[0]))
	e0 = o8 + aG
	*(*uint8)(unsafe.Add(a, uint32(e0+-16))) = uint8(eZ)
	iD = 0
	*(*int64)(unsafe.Add(a, uint32(e0+-24))) = iD
	o9 = *(*int32)(unsafe.Add(a, _consts[0]))
	e1 = o9 + aG
	*(*uint8)(unsafe.Add(a, uint32(e1))) = uint8(eZ)
	*(*int64)(unsafe.Add(a, uint32(e1+-8))) = iD
	e2 = eY + 2
	if 2 != e2 {
		aG = aG + 32
		eY = e2
		goto bI
	}
	pa = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(pa+q)+4)) = 2
	aH = h + q
	*(*uint8)(unsafe.Add(a, uint32(aH)+32)) = uint8(iC)
	*(*float64)(unsafe.Add(a, uint32(aH)+24)) = ks
	if uint32(base.I32_wrap_i64(iC)) < 3 {
		goto i
	}
	pb = 0
	e3 = *(*int32)(unsafe.Add(a, _consts[6]))
	if e3 == pb {
		goto i
	}
	if uint32(q) < uint32(e3) {
		goto bJ
	}
	pc = *(*int32)(unsafe.Add(a, _consts[8]))
	e4 = int32(uint32(q) >> 5)
	e5 = pc + e4&134217472 + e4&224
	uf = *(*int64)(unsafe.Add(a, uint32(e5)))
	ug = *(*int64)(unsafe.Add(a, uint32(e5)+16))
	if uf&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(q)>>4)))%64))&(ug^-1) == 0 {
		goto i
	}
bJ:
	pd = *(*int32)(unsafe.Add(a, _consts[7]))
	pe = 1
	*(*uint8)(unsafe.Add(a, uint32(pd+int32(uint32(q)>>9)))) = uint8(pe)
i:
	e6 = 0
	*(*uint8)(unsafe.Add(a, uint32(aH)+16)) = uint8(e6)
	*(*int64)(unsafe.Add(a, uint32(aH)+8)) = 0
	e7 = Fn1981(m, e6, 6)
	a = m.M
	pf = *(*int32)(unsafe.Add(a, _consts[0]))
	e8 = e7 + pf
	*(*int32)(unsafe.Add(a, uint32(e8)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(e8))) = D
	pg = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+192)) = uint8(pg)
	*(*float64)(unsafe.Add(a, uint32(d)+184)) = base.F64_convert_i32_u(e7)
	ph = 0
	e9 = *(*int32)(unsafe.Add(a, _consts[6]))
	if e9 == ph {
		goto K
	}
	if uint32(c) < uint32(e9) {
		goto bK
	}
	pi = *(*int32)(unsafe.Add(a, _consts[8]))
	fa = int32(uint32(c) >> 5)
	fb = pi + fa&134217472 + fa&224
	uh = *(*int64)(unsafe.Add(a, uint32(fb)))
	ui = *(*int64)(unsafe.Add(a, uint32(fb)+16))
	if uh&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(ui^-1) == 0 {
		goto K
	}
bK:
	pj = *(*int32)(unsafe.Add(a, _consts[7]))
	pk = 1
	*(*uint8)(unsafe.Add(a, uint32(pj+int32(uint32(c)>>9)))) = uint8(pk)
K:
	pl = 0
	fc = Fn1981(m, pl, 6)
	a = m.M
	pm = *(*int32)(unsafe.Add(a, _consts[0]))
	fd = fc + pm
	*(*int32)(unsafe.Add(a, uint32(fd)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(fd))) = e + 368
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = 6
	kt = base.F64_convert_i32_u(fc)
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = kt
	pn = 2
	fe = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	ff = int32(*(*uint16)(unsafe.Add(a, uint32(fe<<1)+uint32(_consts[2]))))
	bL = fe * 12
	aI = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[3])))
	po = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[4])))
	if uint32(po) <= uint32(aI) {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[3]))) = aI + ff
	pp = *(*int32)(unsafe.Add(a, _consts[5]))
	pq = 7
	*(*uint8)(unsafe.Add(a, uint32(pp+int32(uint32(aI)>>4)))) = uint8(pq)
	aJ = aI
bM:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = base.F64_convert_i32_u(aJ)
	ps = 0
	pt = *(*int32)(unsafe.Add(a, _consts[0]))
	aK = pt + aJ
	*(*uint16)(unsafe.Add(a, uint32(aK)+2)) = uint16(pn)
	*(*uint16)(unsafe.Add(a, uint32(aK))) = uint16(ps)
	*(*int64)(unsafe.Add(a, uint32(aK)+4)) = 65536
	fg = aJ + 16
	fh = 2147483647
	if uint32(fg) < uint32(fh) {
		goto bN
	}
	fi = fh
bO:
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = fi
	uj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = uj
	uk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = uk
	ku = *(*float64)(unsafe.Add(a, uint32(b)+3424))
	aL = h + base.I32_trunc_sat_f64_u(ku)
	pu = 6
	*(*uint8)(unsafe.Add(a, uint32(aL)+16)) = uint8(pu)
	*(*float64)(unsafe.Add(a, uint32(aL)+24)) = kt
	pv = 1
	*(*uint16)(unsafe.Add(a, uint32(aL))) = uint16(pv)
	fj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[26])))
	if fj != 0 {
		goto bP
	}
	pw = 0
	px = m.G0
	y = px - 32
	m.G0 = y
	py = *(*int32)(unsafe.Add(a, _consts[0]))
	L = *(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[27])))
	bM = Fn2071(m, L, L)
	a = m.M
	fk = L << 3
	if fk == pw {
		goto bQ
	}
	bN = *(*int32)(unsafe.Add(a, _consts[0]))
	pz = *(*int32)(unsafe.Add(a, uint32(bN+bM)+4))
	base.MemoryCopy(m, bN+pz, bN+107320, fk)
bQ:
	if L < 1 {
		goto bR
	}
	pA = 0
	pB = *(*int32)(unsafe.Add(a, _consts[0]))
	bO = 107320
	bP = pA
	bQ = pB
bS:
	iE = *(*int64)(unsafe.Add(a, uint32(bQ+bO)))
	if iE&-8796093022208 != -1618481116086272 {
		fl = bQ
		goto bT
	}
	pC = Fn2080(m, base.I32_wrap_i64(iE))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(y)+16)) = base.F64_convert_i32_u(pC)
	iF = 72
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = iF
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = iF
	ul = *(*int64)(unsafe.Add(a, uint32(y)+16))
	*(*int64)(unsafe.Add(a, uint32(y))) = ul
	Fn2077(m, bM, bP, y)
	a = m.M
	pD = *(*int32)(unsafe.Add(a, _consts[0]))
	fl = pD
bT:
	fm = bP + 1
	if L != fm {
		bO = bO + 8
		bP = fm
		bQ = fl
		goto bS
	}
bR:
	m.G0 = y + 32
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = base.F64_convert_i32_u(bM)
	iG = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = iG
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = iG
	um = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = um
	un = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = un
	uo = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = uo
	Fn1003(m, b+5504, b+1936, 1064016, b+1920)
	a = m.M
	pE = m.ExcPending
	if pE != 0 {
		goto a
	}
bU:
	iH = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	if 33030144 <= uint32(b+5504) {
		goto L
	}
	pF = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(pF-(b+5504)) < 131073 {
		goto L
	}
	Fn474(m, b+5504)
	a = m.M
	pG = m.ExcPending
	if pG != 0 {
		goto a
	}
L:
	fn = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	fo = int32(*(*uint16)(unsafe.Add(a, uint32(fn<<1)+uint32(_consts[2]))))
	bR = fn * 12
	aM = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[3])))
	pH = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[4])))
	if uint32(pH) <= uint32(aM) {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[3]))) = aM + fo
	pI = *(*int32)(unsafe.Add(a, _consts[5]))
	pJ = 37
	*(*uint8)(unsafe.Add(a, uint32(pI+int32(uint32(aM)>>4)))) = uint8(pJ)
	r = aM
bW:
	pL = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(pL+r))) = c
	aN = r + 32
	fp = 0
bX:
	fq = 0
	pM = *(*int32)(unsafe.Add(a, _consts[0]))
	fr = pM + aN
	*(*uint8)(unsafe.Add(a, uint32(fr+-16))) = uint8(fq)
	iI = 0
	*(*int64)(unsafe.Add(a, uint32(fr+-24))) = iI
	pN = *(*int32)(unsafe.Add(a, _consts[0]))
	fs = pN + aN
	*(*uint8)(unsafe.Add(a, uint32(fs))) = uint8(fq)
	*(*int64)(unsafe.Add(a, uint32(fs+-8))) = iI
	ft = fp + 2
	if 2 != ft {
		aN = aN + 32
		fp = ft
		goto bX
	}
	pO = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(pO+r)+4)) = 2
	aO = h + r
	*(*uint8)(unsafe.Add(a, uint32(aO)+32)) = uint8(iH)
	*(*float64)(unsafe.Add(a, uint32(aO)+24)) = ku
	if uint32(base.I32_wrap_i64(iH)) < 3 {
		goto j
	}
	pP = 0
	fu = *(*int32)(unsafe.Add(a, _consts[6]))
	if fu == pP {
		goto j
	}
	if uint32(r) < uint32(fu) {
		goto bY
	}
	pQ = *(*int32)(unsafe.Add(a, _consts[8]))
	fv = int32(uint32(r) >> 5)
	fw = pQ + fv&134217472 + fv&224
	up = *(*int64)(unsafe.Add(a, uint32(fw)))
	uq = *(*int64)(unsafe.Add(a, uint32(fw)+16))
	if up&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(r)>>4)))%64))&(uq^-1) == 0 {
		goto j
	}
bY:
	pR = *(*int32)(unsafe.Add(a, _consts[7]))
	pS = 1
	*(*uint8)(unsafe.Add(a, uint32(pR+int32(uint32(r)>>9)))) = uint8(pS)
j:
	fx = 0
	*(*uint8)(unsafe.Add(a, uint32(aO)+16)) = uint8(fx)
	*(*int64)(unsafe.Add(a, uint32(aO)+8)) = 0
	fy = Fn1981(m, fx, 6)
	a = m.M
	pT = *(*int32)(unsafe.Add(a, _consts[0]))
	fz = fy + pT
	*(*int32)(unsafe.Add(a, uint32(fz)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(fz))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = base.F64_convert_i32_u(fy)
	fA = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	fB = int32(*(*uint16)(unsafe.Add(a, uint32(fA<<1)+uint32(_consts[2]))))
	bS = fA * 12
	aP = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[3])))
	pU = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[4])))
	if uint32(pU) <= uint32(aP) {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[3]))) = aP + fB
	pV = *(*int32)(unsafe.Add(a, _consts[5]))
	pW = 72
	*(*uint8)(unsafe.Add(a, uint32(pV+int32(uint32(aP)>>4)))) = uint8(pW)
	N = aP
b0:
	pY = 0
	fC = *(*int32)(unsafe.Add(a, _consts[0]))
	aQ = fC + N
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = pY
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = 4
	fD = N + 16
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = fD
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 0
	base.MemoryFill(m, fC+fD, int32(0), int32(32))
	fE = 0
	*(*int32)(unsafe.Add(a, uint32(h+N))) = fE
	*(*float64)(unsafe.Add(a, uint32(d)+200)) = base.F64_convert_i32_u(N)
	pZ = 72
	*(*uint8)(unsafe.Add(a, uint32(d)+208)) = uint8(pZ)
	fF = *(*int32)(unsafe.Add(a, _consts[6]))
	if fF == fE {
		goto M
	}
	if uint32(c) < uint32(fF) {
		goto b1
	}
	p0 = *(*int32)(unsafe.Add(a, _consts[8]))
	fG = int32(uint32(c) >> 5)
	fH = p0 + fG&134217472 + fG&224
	ur = *(*int64)(unsafe.Add(a, uint32(fH)))
	us = *(*int64)(unsafe.Add(a, uint32(fH)+16))
	if ur&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(us^-1) == 0 {
		goto M
	}
b1:
	p1 = *(*int32)(unsafe.Add(a, _consts[7]))
	p2 = 1
	*(*uint8)(unsafe.Add(a, uint32(p1+int32(uint32(c)>>9)))) = uint8(p2)
M:
	fI = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	fJ = int32(*(*uint16)(unsafe.Add(a, uint32(fI<<1)+uint32(_consts[2]))))
	bT = fI * 12
	aR = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[3])))
	p3 = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[4])))
	if uint32(p3) <= uint32(aR) {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[3]))) = aR + fJ
	p4 = *(*int32)(unsafe.Add(a, _consts[5]))
	p5 = 72
	*(*uint8)(unsafe.Add(a, uint32(p4+int32(uint32(aR)>>4)))) = uint8(p5)
	O = aR
b3:
	p7 = 0
	fK = *(*int32)(unsafe.Add(a, _consts[0]))
	aS = fK + O
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = p7
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = 4
	fL = O + 16
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = fL
	*(*int32)(unsafe.Add(a, uint32(aS))) = 0
	base.MemoryFill(m, fK+fL, int32(0), int32(32))
	fM = 0
	*(*int32)(unsafe.Add(a, uint32(h+O))) = fM
	*(*float64)(unsafe.Add(a, uint32(d)+232)) = base.F64_convert_i32_u(O)
	p8 = 72
	*(*uint8)(unsafe.Add(a, uint32(d)+240)) = uint8(p8)
	fN = *(*int32)(unsafe.Add(a, _consts[6]))
	if fN == fM {
		goto N
	}
	if uint32(c) < uint32(fN) {
		goto b4
	}
	p9 = *(*int32)(unsafe.Add(a, _consts[8]))
	fO = int32(uint32(c) >> 5)
	fP = p9 + fO&134217472 + fO&224
	ut = *(*int64)(unsafe.Add(a, uint32(fP)))
	uu = *(*int64)(unsafe.Add(a, uint32(fP)+16))
	if ut&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(uu^-1) == 0 {
		goto N
	}
b4:
	qa = *(*int32)(unsafe.Add(a, _consts[7]))
	qb = 1
	*(*uint8)(unsafe.Add(a, uint32(qa+int32(uint32(c)>>9)))) = uint8(qb)
N:
	qc = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+224)) = uint8(qc)
	*(*int64)(unsafe.Add(a, uint32(d)+216)) = 0
	qd = 0
	fQ = Fn1981(m, qd, 6)
	a = m.M
	qe = *(*int32)(unsafe.Add(a, _consts[0]))
	fR = fQ + qe
	*(*int32)(unsafe.Add(a, uint32(fR)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(fR))) = e + 370
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = base.F64_convert_i32_u(fQ)
	iJ = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = iJ
	iK = 4680089385570402304
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = iK
	iL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = iL
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = iK
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = iL
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = iJ
	uv = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = uv
	Fn130(m, b+5504, b+1904, b+1888)
	a = m.M
	qf = m.ExcPending
	if qf != 0 {
		goto a
	}
	qg = 0
	fS = Fn1981(m, qg, 6)
	a = m.M
	qh = *(*int32)(unsafe.Add(a, _consts[0]))
	fT = fS + qh
	*(*int32)(unsafe.Add(a, uint32(fT)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(fT))) = e + 372
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = base.F64_convert_i32_u(fS)
	iM = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = iM
	iN = 4682117434767835136
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = iN
	iO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = iO
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = iN
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = iO
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = iM
	uw = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = uw
	Fn130(m, b+5504, b+1872, b+1856)
	a = m.M
	qi = m.ExcPending
	if qi != 0 {
		goto a
	}
	fU = e + 373
	qj = 0
	qk = Fn1981(m, qj, 6)
	a = m.M
	ql = *(*int32)(unsafe.Add(a, _consts[0]))
	fV = qk + ql
	*(*int32)(unsafe.Add(a, uint32(fV)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(fV))) = fU
	qm = 0
	fW = Fn1981(m, qm, 6)
	a = m.M
	qn = *(*int32)(unsafe.Add(a, _consts[0]))
	fX = fW + qn
	*(*int32)(unsafe.Add(a, uint32(fX)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(fX))) = fU
	*(*float64)(unsafe.Add(a, uint32(b)+3344)) = base.F64_convert_i32_u(fW)
	iP = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = iP
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = iP
	ux = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = ux
	Fn2110(m, b+3440, b+1840, 328, 1245168)
	a = m.M
	qo = m.ExcPending
	if qo != 0 {
		goto a
	}
	iQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = iQ
	iR = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = iR
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = iR
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = iQ
	uy = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = uy
	uz = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = uz
	uA = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = uA
	uB = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = uB
	Fn724(m, b+5504, b+1824, b+1808, b+1792, 0)
	a = m.M
	qp = m.ExcPending
	if qp != 0 {
		goto a
	}
	iS = 4680081688989007872
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = iS
	iT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = iT
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = iS
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = iT
	uC = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = uC
	uD = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = uD
	Fn130(m, b+5504, b+1776, b+1760)
	a = m.M
	qq = m.ExcPending
	if qq != 0 {
		goto a
	}
	fY = e + 420
	fZ = 0
	qr = Fn1981(m, fZ, 6)
	a = m.M
	qs = *(*int32)(unsafe.Add(a, _consts[0]))
	f0 = qr + qs
	*(*int32)(unsafe.Add(a, uint32(f0)+4)) = fZ
	*(*int32)(unsafe.Add(a, uint32(f0))) = fY
	f1 = 0
	f2 = Fn1981(m, f1, 6)
	a = m.M
	qt = *(*int32)(unsafe.Add(a, _consts[0]))
	f3 = f2 + qt
	*(*int32)(unsafe.Add(a, uint32(f3)+4)) = f1
	*(*int32)(unsafe.Add(a, uint32(f3))) = fY
	*(*float64)(unsafe.Add(a, uint32(b)+3328)) = base.F64_convert_i32_u(f2)
	iU = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = iU
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = iU
	uE = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = uE
	Fn2110(m, b+5504, b+1744, 328, 1245240)
	a = m.M
	qu = m.ExcPending
	if qu != 0 {
		goto a
	}
	iV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = iW
	iX = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = iX
	iY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = iY
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = iX
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = iY
	uF = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = uF
	uG = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = uG
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = iW
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = iV
	Fn724(m, b+5504, b+1728, b+1712, b+1696, 0)
	a = m.M
	qv = m.ExcPending
	if qv != 0 {
		goto a
	}
	f4 = 0
	f5 = Fn1981(m, f4, 6)
	a = m.M
	qw = *(*int32)(unsafe.Add(a, _consts[0]))
	f6 = f5 + qw
	*(*int32)(unsafe.Add(a, uint32(f6)+4)) = f4
	*(*int32)(unsafe.Add(a, uint32(f6))) = e + 376
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = base.F64_convert_i32_u(f5)
	iZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = iZ
	i0 = 4680662780884287488
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = i0
	i1 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = i1
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = i0
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = iZ
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = i1
	uH = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = uH
	uI = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = uI
	uJ = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = uJ
	Fn1035(m, b+5504, b+1680, b+1664, b+1648)
	a = m.M
	qx = m.ExcPending
	if qx != 0 {
		goto a
	}
	i2 = 4680090485082030080
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = i2
	i3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = i3
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = i2
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = i3
	uK = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = uK
	uL = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = uL
	Fn130(m, b+5504, b+1632, b+1616)
	a = m.M
	qy = m.ExcPending
	if qy != 0 {
		goto a
	}
	f7 = e + 377
	f8 = 0
	qz = Fn1981(m, f8, 6)
	a = m.M
	qA = *(*int32)(unsafe.Add(a, _consts[0]))
	f9 = qz + qA
	*(*int32)(unsafe.Add(a, uint32(f9)+4)) = f8
	*(*int32)(unsafe.Add(a, uint32(f9))) = f7
	ga = 0
	gb = Fn1981(m, ga, 6)
	a = m.M
	qB = *(*int32)(unsafe.Add(a, _consts[0]))
	gc = gb + qB
	*(*int32)(unsafe.Add(a, uint32(gc)+4)) = ga
	*(*int32)(unsafe.Add(a, uint32(gc))) = f7
	*(*float64)(unsafe.Add(a, uint32(b)+3312)) = base.F64_convert_i32_u(gb)
	i4 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = i4
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = i4
	uM = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = uM
	Fn2110(m, b+5504, b+1600, 328, 1245384)
	a = m.M
	qC = m.ExcPending
	if qC != 0 {
		goto a
	}
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = i6
	i7 = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = i7
	i8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = i8
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = i7
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = i8
	uN = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = uN
	uO = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = uO
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = i6
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = i5
	Fn724(m, b+5504, b+1584, b+1568, b+1552, 0)
	a = m.M
	qD = m.ExcPending
	if qD != 0 {
		goto a
	}
	i9 = 4682033871884124160
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = i9
	ja = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = ja
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = i9
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ja
	uP = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = uP
	uQ = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = uQ
	Fn130(m, b+5504, b+1536, b+1520)
	a = m.M
	qE = m.ExcPending
	if qE != 0 {
		goto a
	}
	gd = e + 378
	ge = 0
	qF = Fn1981(m, ge, 6)
	a = m.M
	qG = *(*int32)(unsafe.Add(a, _consts[0]))
	gf = qF + qG
	*(*int32)(unsafe.Add(a, uint32(gf)+4)) = ge
	*(*int32)(unsafe.Add(a, uint32(gf))) = gd
	gg = 0
	gh = Fn1981(m, gg, 6)
	a = m.M
	qH = *(*int32)(unsafe.Add(a, _consts[0]))
	gi = gh + qH
	*(*int32)(unsafe.Add(a, uint32(gi)+4)) = gg
	*(*int32)(unsafe.Add(a, uint32(gi))) = gd
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = base.F64_convert_i32_u(gh)
	jb = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = jb
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = jb
	uR = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = uR
	Fn2110(m, b+5504, b+1504, 328, 1246032)
	a = m.M
	qI = m.ExcPending
	if qI != 0 {
		goto a
	}
	jc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = jd
	je = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = je
	jf = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = jf
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = je
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = jf
	uS = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = uS
	uT = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = uT
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = jd
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = jc
	Fn724(m, b+5504, b+1488, b+1472, b+1456, 0)
	a = m.M
	qJ = m.ExcPending
	if qJ != 0 {
		goto a
	}
	jg = 4682058061139935232
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = jg
	jh = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = jh
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = jg
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = jh
	uU = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = uU
	uV = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = uV
	Fn130(m, b+5504, b+1440, b+1424)
	a = m.M
	qK = m.ExcPending
	if qK != 0 {
		goto a
	}
	qL = 0
	gj = Fn1981(m, qL, 6)
	a = m.M
	qM = *(*int32)(unsafe.Add(a, _consts[0]))
	gk = gj + qM
	*(*int32)(unsafe.Add(a, uint32(gk)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(gk))) = e + 382
	qN = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+368)) = uint8(qN)
	*(*float64)(unsafe.Add(a, uint32(d)+360)) = base.F64_convert_i32_u(gj)
	qO = 0
	gl = *(*int32)(unsafe.Add(a, _consts[6]))
	if gl == qO {
		goto O
	}
	if uint32(c) < uint32(gl) {
		goto b5
	}
	qP = *(*int32)(unsafe.Add(a, _consts[8]))
	gm = int32(uint32(c) >> 5)
	gn = qP + gm&134217472 + gm&224
	uW = *(*int64)(unsafe.Add(a, uint32(gn)))
	uX = *(*int64)(unsafe.Add(a, uint32(gn)+16))
	if uW&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(uX^-1) == 0 {
		goto O
	}
b5:
	qQ = *(*int32)(unsafe.Add(a, _consts[7]))
	qR = 1
	*(*uint8)(unsafe.Add(a, uint32(qQ+int32(uint32(c)>>9)))) = uint8(qR)
O:
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aY
	uY = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = uY
	uZ = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = uZ
	Fn1311(m, b+5504, b+1408, b+1392)
	a = m.M
	qS = m.ExcPending
	if qS != 0 {
		goto a
	}
	ji = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = jj
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = jj
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ji
	Fn131(m, b+5504, c, b+1376, b+1360, b+1344)
	a = m.M
	qT = m.ExcPending
	if qT != 0 {
		goto a
	}
	xc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	jk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*uint8)(unsafe.Add(a, uint32(d)+320)) = uint8(jk)
	*(*float64)(unsafe.Add(a, uint32(d)+312)) = xc
	if uint32(base.I32_wrap_i64(jk)) < 3 {
		goto k
	}
	qU = 0
	gp = *(*int32)(unsafe.Add(a, _consts[6]))
	if gp == qU {
		goto k
	}
	if uint32(c) < uint32(gp) {
		goto b6
	}
	qV = *(*int32)(unsafe.Add(a, _consts[8]))
	gq = int32(uint32(c) >> 5)
	gr = qV + gq&134217472 + gq&224
	u0 = *(*int64)(unsafe.Add(a, uint32(gr)))
	u1 = *(*int64)(unsafe.Add(a, uint32(gr)+16))
	if u0&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(u1^-1) == 0 {
		goto k
	}
b6:
	qW = *(*int32)(unsafe.Add(a, _consts[7]))
	qX = 1
	*(*uint8)(unsafe.Add(a, uint32(qW+int32(uint32(c)>>9)))) = uint8(qX)
k:
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = aZ
	u2 = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = u2
	u3 = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = u3
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aZ
	Fn1311(m, b+5504, b+1328, b+1312)
	a = m.M
	qY = m.ExcPending
	if qY != 0 {
		goto a
	}
	jl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = jm
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = jm
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = jl
	Fn131(m, b+5504, c, b+1296, b+1280, b+1264)
	a = m.M
	qZ = m.ExcPending
	if qZ != 0 {
		goto a
	}
	xd = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	jn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*uint8)(unsafe.Add(a, uint32(d)+352)) = uint8(jn)
	*(*float64)(unsafe.Add(a, uint32(d)+344)) = xd
	if uint32(base.I32_wrap_i64(jn)) < 3 {
		goto l
	}
	q0 = 0
	gs = *(*int32)(unsafe.Add(a, _consts[6]))
	if gs == q0 {
		goto l
	}
	if uint32(c) < uint32(gs) {
		goto b7
	}
	q1 = *(*int32)(unsafe.Add(a, _consts[8]))
	gt = int32(uint32(c) >> 5)
	gu = q1 + gt&134217472 + gt&224
	u4 = *(*int64)(unsafe.Add(a, uint32(gu)))
	u5 = *(*int64)(unsafe.Add(a, uint32(gu)+16))
	if u4&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(u5^-1) == 0 {
		goto l
	}
b7:
	q2 = *(*int32)(unsafe.Add(a, _consts[7]))
	q3 = 1
	*(*uint8)(unsafe.Add(a, uint32(q2+int32(uint32(c)>>9)))) = uint8(q3)
l:
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = a0
	u6 = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = u6
	u7 = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = u7
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = a0
	Fn1311(m, b+5504, b+1248, b+1232)
	a = m.M
	q4 = m.ExcPending
	if q4 != 0 {
		goto a
	}
	jo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = jp
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = jp
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = jo
	Fn131(m, b+3280, c, b+1216, b+1200, b+1184)
	a = m.M
	q5 = m.ExcPending
	if q5 != 0 {
		goto a
	}
	xe = *(*float64)(unsafe.Add(a, uint32(b)+3280))
	*(*float64)(unsafe.Add(a, uint32(d)+248)) = xe
	jq = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*uint8)(unsafe.Add(a, uint32(d)+256)) = uint8(jq)
	if uint32(base.I32_wrap_i64(jq)) < 3 {
		goto m
	}
	q6 = 0
	gv = *(*int32)(unsafe.Add(a, _consts[6]))
	if gv == q6 {
		goto m
	}
	if uint32(c) < uint32(gv) {
		goto b8
	}
	q7 = *(*int32)(unsafe.Add(a, _consts[8]))
	gw = int32(uint32(c) >> 5)
	gx = q7 + gw&134217472 + gw&224
	u8 = *(*int64)(unsafe.Add(a, uint32(gx)))
	u9 = *(*int64)(unsafe.Add(a, uint32(gx)+16))
	if u8&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(u9^-1) == 0 {
		goto m
	}
b8:
	q8 = *(*int32)(unsafe.Add(a, _consts[7]))
	q9 = 1
	*(*uint8)(unsafe.Add(a, uint32(q8+int32(uint32(c)>>9)))) = uint8(q9)
m:
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = a1
	va = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = va
	vb = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = vb
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = a1
	Fn1311(m, b+5504, b+1168, b+1152)
	a = m.M
	ra = m.ExcPending
	if ra != 0 {
		goto a
	}
	jr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = js
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = js
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = jr
	Fn131(m, b+5504, c, b+1136, b+1120, b+1104)
	a = m.M
	rb = m.ExcPending
	if rb != 0 {
		goto a
	}
	xf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	jt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*uint8)(unsafe.Add(a, uint32(d)+272)) = uint8(jt)
	*(*float64)(unsafe.Add(a, uint32(d)+264)) = xf
	if uint32(base.I32_wrap_i64(jt)) < 3 {
		goto n
	}
	rc = 0
	gy = *(*int32)(unsafe.Add(a, _consts[6]))
	if gy == rc {
		goto n
	}
	if uint32(c) < uint32(gy) {
		goto b9
	}
	rd = *(*int32)(unsafe.Add(a, _consts[8]))
	gz = int32(uint32(c) >> 5)
	gA = rd + gz&134217472 + gz&224
	vc = *(*int64)(unsafe.Add(a, uint32(gA)))
	vd = *(*int64)(unsafe.Add(a, uint32(gA)+16))
	if vc&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(vd^-1) == 0 {
		goto n
	}
b9:
	re = *(*int32)(unsafe.Add(a, _consts[7]))
	rf = 1
	*(*uint8)(unsafe.Add(a, uint32(re+int32(uint32(c)>>9)))) = uint8(rf)
n:
	gB = 0
	gC = Fn1981(m, gB, 6)
	a = m.M
	rg = *(*int32)(unsafe.Add(a, _consts[0]))
	gD = gC + rg
	*(*int32)(unsafe.Add(a, uint32(gD)+4)) = gB
	*(*int32)(unsafe.Add(a, uint32(gD))) = e + 422
	kv = base.F64_convert_i32_u(gC)
	*(*float64)(unsafe.Add(a, uint32(b)+3264)) = kv
	ju = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = ju
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ju
	ve = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ve
	Fn2110(m, b+5504, b+1088, 328, 1246320)
	a = m.M
	rh = m.ExcPending
	if rh != 0 {
		goto a
	}
	vf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = vf
	vg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = vg
	vh = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = vh
	vi = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = vi
	Fn2110(m, b+5504, b+1072, 74288, 1246392)
	a = m.M
	ri = m.ExcPending
	if ri != 0 {
		goto a
	}
	jv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = jv
	vj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = vj
	if base.I32_wrap_i64(jv) != 7 {
		goto P
	}
	jw = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	if 1 < uint64(jw+-1) {
		goto ca
	}
	kw = *(*float64)(unsafe.Add(a, uint32(b)+3424))
	kx = float64(0)
	if base.F64_gt(kw, kx)|base.F64_lt(kw, kx) != 1 {
		goto o
	}
P:
	vo = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = vo
	vp = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = vp
	P = b + 2624
	bV = b + 1040
	rn = m.G0
	i = rn - 48
	m.G0 = i
	gE = *(*int32)(unsafe.Add(a, uint32(bV)+8))
	if gE == 6 {
		goto cb
	}
	if gE != 33 {
		goto cc
	}
	ro = 0
	gF = *(*int32)(unsafe.Add(a, _consts[0]))
	xg = *(*float64)(unsafe.Add(a, uint32(bV)))
	bW = gF + base.I32_trunc_sat_f64_u(xg)
	rp = *(*int32)(unsafe.Add(a, uint32(bW)))
	if rp == ro {
		goto cd
	}
	rq = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	if rq != 0 {
		goto ce
	}
cd:
	jz = 0
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = jz
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = jz
b:
	jB = *(*int64)(unsafe.Add(a, uint32(i)+40))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = jC
	*(*int64)(unsafe.Add(a, uint32(i))) = jC
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = jB
	Fn1040(m, P, i)
	a = m.M
Q:
	m.G0 = i + 48
	jD = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	if 1 < uint64(jD+-1) {
		goto cf
	}
	kA = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	kB = float64(0)
	if base.F64_gt(kA, kB)|base.F64_lt(kA, kB) == 1 {
		goto R
	}
S:
	Fn2001(m, 42, 107920)
	a = m.M
	s9 = m.ExcPending
	if s9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
aa:
	kP = Fn2003(m, b7, 37)
	a = m.M
	c = kP
	goto ab
ak:
	lE = Fn2003(m, cF, 7)
	a = m.M
	T = lE
	goto al
am:
	cI = cG
	goto an
ao:
	*(*uint16)(unsafe.Add(a, uint32(V)+6)) = uint16(cJ)
	goto at
au:
	lX = Fn2003(m, cO, 37)
	a = m.M
	k = lX
	goto av
az:
	mj = Fn2003(m, c6, 7)
	a = m.M
	aa = mj
	goto aA
aB:
	c9 = c7
	goto aC
aD:
	*(*uint16)(unsafe.Add(a, uint32(ac)+6)) = uint16(da)
	goto aI
aJ:
	mC = Fn2003(m, df, 37)
	a = m.M
	l = mC
	goto aK
aO:
	mX = Fn2003(m, dx, 7)
	a = m.M
	ah = mX
	goto aP
aQ:
	dA = dy
	goto aR
aS:
	*(*uint16)(unsafe.Add(a, uint32(aj)+6)) = uint16(dB)
	goto aX
aY:
	ng = Fn2003(m, dG, 37)
	a = m.M
	n = ng
	goto aZ
a3:
	nB = Fn2003(m, dY, 7)
	a = m.M
	ao = nB
	goto a4
a5:
	d1 = dZ
	goto a6
a7:
	*(*uint16)(unsafe.Add(a, uint32(aq)+6)) = uint16(d2)
	goto bc
bd:
	nU = Fn2003(m, d7, 37)
	a = m.M
	o = nU
	goto be
bi:
	of = Fn2003(m, ep, 7)
	a = m.M
	av = of
	goto bj
bk:
	es = eq
	goto bl
bm:
	*(*uint16)(unsafe.Add(a, uint32(ax)+6)) = uint16(et)
	goto br
bs:
	oy = Fn2003(m, ey, 37)
	a = m.M
	p = oy
	goto bt
bw:
	oN = Fn2003(m, eO, 7)
	a = m.M
	aC = oN
	goto bx
by:
	eR = eP
	goto bz
bA:
	*(*uint16)(unsafe.Add(a, uint32(aE)+6)) = uint16(eS)
	goto bF
bG:
	o6 = Fn2003(m, eX, 37)
	a = m.M
	q = o6
	goto bH
bL:
	pr = Fn2003(m, ff, 7)
	a = m.M
	aJ = pr
	goto bM
bN:
	fi = fg
	goto bO
bP:
	*(*uint16)(unsafe.Add(a, uint32(aL)+6)) = uint16(fj)
	goto bU
bV:
	pK = Fn2003(m, fo, 37)
	a = m.M
	r = pK
	goto bW
bZ:
	pX = Fn2003(m, fB, 72)
	a = m.M
	N = pX
	goto b0
b2:
	p6 = Fn2003(m, fJ, 72)
	a = m.M
	O = p6
	goto b3
p:
	Fn2001(m, 42, 107976)
	a = m.M
	s8 = m.ExcPending
	if s8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	jF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = jF
	jG = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = jG
	vG = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = vG
	vH = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = vH
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = jG
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = jF
	vI = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = vI
	vJ = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = vJ
	Fn724(m, b+5504, b+864, b+848, b+832, 0)
	a = m.M
	rE = m.ExcPending
	if rE != 0 {
		goto a
	}
	gI = 0
	gJ = Fn1981(m, gI, 6)
	a = m.M
	rF = *(*int32)(unsafe.Add(a, _consts[0]))
	gK = gJ + rF
	*(*int32)(unsafe.Add(a, uint32(gK)+4)) = gI
	*(*int32)(unsafe.Add(a, uint32(gK))) = e + 383
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = base.F64_convert_i32_u(gJ)
	jH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = jH
	jI = 4682160315721318400
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = jI
	jJ = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = jJ
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = jI
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = jH
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = jJ
	vK = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = vK
	vL = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = vL
	vM = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = vM
	Fn1035(m, b+5504, b+816, b+800, b+784)
	a = m.M
	rG = m.ExcPending
	if rG != 0 {
		goto a
	}
	gL = 0
	gM = Fn1981(m, gL, 6)
	a = m.M
	rH = *(*int32)(unsafe.Add(a, _consts[0]))
	gN = gM + rH
	*(*int32)(unsafe.Add(a, uint32(gN)+4)) = gL
	*(*int32)(unsafe.Add(a, uint32(gN))) = e + 384
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = base.F64_convert_i32_u(gM)
	jK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = jK
	jL = 4679896421279727616
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = jL
	jM = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = jM
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = jL
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = jK
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = jM
	vN = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = vN
	vO = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = vO
	vP = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = vP
	Fn1035(m, b+5504, b+768, b+752, b+736)
	a = m.M
	rI = m.ExcPending
	if rI != 0 {
		goto a
	}
	rJ = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+304)) = uint8(rJ)
	*(*float64)(unsafe.Add(a, uint32(d)+296)) = kv
	rK = 0
	gO = *(*int32)(unsafe.Add(a, _consts[6]))
	if gO == rK {
		goto U
	}
	if uint32(c) < uint32(gO) {
		goto cg
	}
	rL = *(*int32)(unsafe.Add(a, _consts[8]))
	gP = int32(uint32(c) >> 5)
	gQ = rL + gP&134217472 + gP&224
	vQ = *(*int64)(unsafe.Add(a, uint32(gQ)))
	vR = *(*int64)(unsafe.Add(a, uint32(gQ)+16))
	if vQ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(vR^-1) == 0 {
		goto U
	}
cg:
	rM = *(*int32)(unsafe.Add(a, _consts[7]))
	rN = 1
	*(*uint8)(unsafe.Add(a, uint32(rM+int32(uint32(c)>>9)))) = uint8(rN)
U:
	rO = 0
	gR = Fn1981(m, rO, 6)
	a = m.M
	rP = *(*int32)(unsafe.Add(a, _consts[0]))
	gS = gR + rP
	*(*int32)(unsafe.Add(a, uint32(gS)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(gS))) = e + 385
	rQ = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+288)) = uint8(rQ)
	*(*float64)(unsafe.Add(a, uint32(d)+280)) = base.F64_convert_i32_u(gR)
	rR = 0
	gT = *(*int32)(unsafe.Add(a, _consts[6]))
	if gT == rR {
		goto V
	}
	if uint32(c) < uint32(gT) {
		goto ch
	}
	rS = *(*int32)(unsafe.Add(a, _consts[8]))
	gU = int32(uint32(c) >> 5)
	gV = rS + gU&134217472 + gU&224
	vS = *(*int64)(unsafe.Add(a, uint32(gV)))
	vT = *(*int64)(unsafe.Add(a, uint32(gV)+16))
	if vS&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(vT^-1) == 0 {
		goto V
	}
ch:
	rT = *(*int32)(unsafe.Add(a, _consts[7]))
	rU = 1
	*(*uint8)(unsafe.Add(a, uint32(rT+int32(uint32(c)>>9)))) = uint8(rU)
V:
	vU = *(*int64)(unsafe.Add(a, _consts[29]))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = vU
	rV = 0
	vV = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = vV
	gW = Fn1981(m, rV, 6)
	a = m.M
	rW = *(*int32)(unsafe.Add(a, _consts[0]))
	gX = gW + rW
	*(*int32)(unsafe.Add(a, uint32(gX)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(gX))) = e + 386
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3424)) = base.F64_convert_i32_u(gW)
	rX = *(*int32)(unsafe.Add(a, uint32(b)+3448))
	if rX == 0 {
		goto ci
	}
	vW = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = vW
	vX = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = vX
	vY = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = vY
	vZ = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = vZ
	Fn727(m, b+5504, b+720, 108256, b+704, 1247400, 1)
	a = m.M
	rY = m.ExcPending
	if rY != 0 {
		goto a
	}
	v0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = v0
	v1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = v1
	rZ = 31
	gY = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	gZ = int32(*(*uint16)(unsafe.Add(a, uint32(gY<<1)+uint32(_consts[2]))))
	bZ = gY * 12
	aW = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[3])))
	r0 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[4])))
	if uint32(r0) <= uint32(aW) {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[3]))) = aW + gZ
	r1 = *(*int32)(unsafe.Add(a, _consts[5]))
	r2 = 72
	*(*uint8)(unsafe.Add(a, uint32(r1+int32(uint32(aW)>>4)))) = uint8(r2)
	g = aW
ck:
	g0 = 0
	r4 = *(*int32)(unsafe.Add(a, _consts[0]))
	aX = r4 + g
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = g0
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = rZ
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = g + 16
	*(*int32)(unsafe.Add(a, uint32(aX))) = g0
	g1 = 0
	g2 = Fn1981(m, g1, 6)
	a = m.M
	r5 = *(*int32)(unsafe.Add(a, _consts[0]))
	g3 = g2 + r5
	*(*int32)(unsafe.Add(a, uint32(g3)+4)) = g1
	*(*int32)(unsafe.Add(a, uint32(g3))) = e + 387
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = base.F64_convert_i32_u(g2)
	jN = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = jN
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = jN
	v2 = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = v2
	g4 = 0
	Fn2077(m, g, g4, b+688)
	a = m.M
	g5 = Fn1981(m, g4, 6)
	a = m.M
	r6 = *(*int32)(unsafe.Add(a, _consts[0]))
	g6 = g5 + r6
	*(*int32)(unsafe.Add(a, uint32(g6)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(g6))) = e + 388
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = base.F64_convert_i32_u(g5)
	jO = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = jO
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = jO
	v3 = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = v3
	Fn2077(m, g, 1, b+672)
	a = m.M
	r7 = 0
	g7 = Fn1981(m, r7, 6)
	a = m.M
	r8 = *(*int32)(unsafe.Add(a, _consts[0]))
	g8 = g7 + r8
	*(*int32)(unsafe.Add(a, uint32(g8)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(g8))) = e + 390
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = base.F64_convert_i32_u(g7)
	jP = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = jP
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = jP
	v4 = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = v4
	Fn2077(m, g, 2, b+656)
	a = m.M
	r9 = 0
	g9 = Fn1981(m, r9, 6)
	a = m.M
	sa = *(*int32)(unsafe.Add(a, _consts[0]))
	ha = g9 + sa
	*(*int32)(unsafe.Add(a, uint32(ha)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(ha))) = e + 391
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = base.F64_convert_i32_u(g9)
	jQ = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = jQ
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = jQ
	v5 = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = v5
	Fn2077(m, g, 3, b+640)
	a = m.M
	v6 = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = v6
	v7 = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = v7
	Fn2110(m, b+5504, b+624, 75656, 1247904)
	a = m.M
	sb = m.ExcPending
	if sb != 0 {
		goto a
	}
	jR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = jS
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = jS
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = jR
	Fn2077(m, g, 4, b+608)
	a = m.M
	v8 = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = v8
	v9 = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = v9
	Fn2110(m, b+5504, b+592, 75528, 1247976)
	a = m.M
	sc = m.ExcPending
	if sc != 0 {
		goto a
	}
	jT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = jU
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = jU
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = jT
	Fn2077(m, g, 5, b+576)
	a = m.M
	wa = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = wa
	wb = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = wb
	Fn2110(m, b+5504, b+560, 75632, 1248048)
	a = m.M
	sd = m.ExcPending
	if sd != 0 {
		goto a
	}
	jV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = jW
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = jW
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = jV
	Fn2077(m, g, 6, b+544)
	a = m.M
	wc = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = wc
	wd = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = wd
	Fn2110(m, b+3216, b+528, 75464, 1248120)
	a = m.M
	se = m.ExcPending
	if se != 0 {
		goto a
	}
	we = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = we
	wf = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = wf
	Fn2077(m, g, 7, b+512)
	a = m.M
	wg = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = wg
	wh = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = wh
	Fn2110(m, b+3200, b+496, 74744, 1248192)
	a = m.M
	sf = m.ExcPending
	if sf != 0 {
		goto a
	}
	wi = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = wi
	wj = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = wj
	Fn2077(m, g, 8, b+480)
	a = m.M
	wk = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = wk
	wl = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = wl
	Fn2110(m, b+3184, b+464, 75568, 1248264)
	a = m.M
	sg = m.ExcPending
	if sg != 0 {
		goto a
	}
	wm = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = wm
	wn = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = wn
	Fn2077(m, g, 9, b+448)
	a = m.M
	sh = 0
	hb = Fn1981(m, sh, 6)
	a = m.M
	si = *(*int32)(unsafe.Add(a, _consts[0]))
	hc = hb + si
	*(*int32)(unsafe.Add(a, uint32(hc)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(hc))) = e + 392
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = base.F64_convert_i32_u(hb)
	jX = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = jX
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = jX
	wo = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = wo
	Fn2077(m, g, 10, b+432)
	a = m.M
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a2
	Fn2077(m, g, 11, b+416)
	a = m.M
	hd = 0
	he = Fn1981(m, hd, 6)
	a = m.M
	sj = *(*int32)(unsafe.Add(a, _consts[0]))
	hf = he + sj
	*(*int32)(unsafe.Add(a, uint32(hf)+4)) = hd
	*(*int32)(unsafe.Add(a, uint32(hf))) = e + 393
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = base.F64_convert_i32_u(he)
	jY = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = jY
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = jY
	wp = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = wp
	Fn2077(m, g, 12, b+400)
	a = m.M
	hg = 0
	hh = Fn1981(m, hg, 6)
	a = m.M
	sk = *(*int32)(unsafe.Add(a, _consts[0]))
	hi = hh + sk
	*(*int32)(unsafe.Add(a, uint32(hi)+4)) = hg
	*(*int32)(unsafe.Add(a, uint32(hi))) = e + 395
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = base.F64_convert_i32_u(hh)
	jZ = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = jZ
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = jZ
	wq = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = wq
	Fn2077(m, g, 13, b+384)
	a = m.M
	hj = 0
	hk = Fn1981(m, hj, 6)
	a = m.M
	sl = *(*int32)(unsafe.Add(a, _consts[0]))
	hl = hk + sl
	*(*int32)(unsafe.Add(a, uint32(hl)+4)) = hj
	*(*int32)(unsafe.Add(a, uint32(hl))) = e + 396
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = base.F64_convert_i32_u(hk)
	j0 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = j0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = j0
	wr = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = wr
	Fn2077(m, g, 14, b+368)
	a = m.M
	sm = 0
	hm = Fn1981(m, sm, 6)
	a = m.M
	sn = *(*int32)(unsafe.Add(a, _consts[0]))
	hn = hm + sn
	*(*int32)(unsafe.Add(a, uint32(hn)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(hn))) = e + 397
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = base.F64_convert_i32_u(hm)
	j1 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = j1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j1
	ws = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ws
	Fn2077(m, g, 15, b+352)
	a = m.M
	so = 0
	ho = Fn1981(m, so, 6)
	a = m.M
	sp = *(*int32)(unsafe.Add(a, _consts[0]))
	hp = ho + sp
	*(*int32)(unsafe.Add(a, uint32(hp)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(hp))) = e + 398
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = base.F64_convert_i32_u(ho)
	j2 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = j2
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = j2
	wt = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = wt
	Fn2077(m, g, 16, b+336)
	a = m.M
	sq = 0
	hq = Fn1981(m, sq, 6)
	a = m.M
	sr = *(*int32)(unsafe.Add(a, _consts[0]))
	hr = hq + sr
	*(*int32)(unsafe.Add(a, uint32(hr)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(hr))) = e + 399
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = base.F64_convert_i32_u(hq)
	j3 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = j3
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = j3
	wu = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = wu
	Fn2077(m, g, 17, b+320)
	a = m.M
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = j
	Fn2077(m, g, 18, b+304)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = j
	Fn2077(m, g, 19, b+288)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = j
	Fn2077(m, g, 20, b+272)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	Fn2077(m, g, 21, b+256)
	a = m.M
	ss = 0
	hs = Fn1981(m, ss, 6)
	a = m.M
	st = *(*int32)(unsafe.Add(a, _consts[0]))
	ht = hs + st
	*(*int32)(unsafe.Add(a, uint32(ht)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(ht))) = e + 400
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = base.F64_convert_i32_u(hs)
	j4 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = j4
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j4
	wv = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = wv
	Fn2077(m, g, 22, b+240)
	a = m.M
	ww = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ww
	wx = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = wx
	Fn2110(m, b+3168, b+224, 75416, 1248768)
	a = m.M
	su = m.ExcPending
	if su != 0 {
		goto a
	}
	wy = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = wy
	wz = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = wz
	Fn2077(m, g, 23, b+208)
	a = m.M
	hu = 0
	hv = Fn1981(m, hu, 6)
	a = m.M
	sv = *(*int32)(unsafe.Add(a, _consts[0]))
	hw = hv + sv
	*(*int32)(unsafe.Add(a, uint32(hw)+4)) = hu
	*(*int32)(unsafe.Add(a, uint32(hw))) = e + 401
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = base.F64_convert_i32_u(hv)
	j5 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = j5
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j5
	wA = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = wA
	Fn2077(m, g, 24, b+192)
	a = m.M
	hx = 0
	hy = Fn1981(m, hx, 6)
	a = m.M
	sw = *(*int32)(unsafe.Add(a, _consts[0]))
	hz = hy + sw
	*(*int32)(unsafe.Add(a, uint32(hz)+4)) = hx
	*(*int32)(unsafe.Add(a, uint32(hz))) = e + 402
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = base.F64_convert_i32_u(hy)
	j6 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = j6
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j6
	wB = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = wB
	Fn2077(m, g, 25, b+176)
	a = m.M
	sx = 0
	hA = Fn1981(m, sx, 6)
	a = m.M
	sy = *(*int32)(unsafe.Add(a, _consts[0]))
	hB = hA + sy
	*(*int32)(unsafe.Add(a, uint32(hB)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(hB))) = e + 403
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = base.F64_convert_i32_u(hA)
	j7 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = j7
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j7
	wC = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = wC
	Fn2077(m, g, 26, b+160)
	a = m.M
	sz = 0
	hC = Fn1981(m, sz, 6)
	a = m.M
	sA = *(*int32)(unsafe.Add(a, _consts[0]))
	hD = hC + sA
	*(*int32)(unsafe.Add(a, uint32(hD)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(hD))) = e + 404
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = base.F64_convert_i32_u(hC)
	j8 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = j8
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = j8
	wD = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = wD
	Fn2077(m, g, 27, b+144)
	a = m.M
	wE = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = wE
	wF = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = wF
	Fn2110(m, b+3152, b+128, 75504, 1248984)
	a = m.M
	sB = m.ExcPending
	if sB != 0 {
		goto a
	}
	wG = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = wG
	wH = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = wH
	Fn2077(m, g, 28, b+112)
	a = m.M
	sC = 0
	hE = Fn1981(m, sC, 6)
	a = m.M
	sD = *(*int32)(unsafe.Add(a, _consts[0]))
	hF = hE + sD
	*(*int32)(unsafe.Add(a, uint32(hF)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(hF))) = e + 405
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = base.F64_convert_i32_u(hE)
	j9 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = j9
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j9
	wI = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = wI
	Fn2077(m, g, 29, b+96)
	a = m.M
	hG = 0
	hH = Fn1981(m, hG, 6)
	a = m.M
	sE = *(*int32)(unsafe.Add(a, _consts[0]))
	hI = hH + sE
	*(*int32)(unsafe.Add(a, uint32(hI)+4)) = hG
	*(*int32)(unsafe.Add(a, uint32(hI))) = e + 406
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = base.F64_convert_i32_u(hH)
	ka = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = ka
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ka
	wJ = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = wJ
	Fn2077(m, g, 30, b+80)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = base.F64_convert_i32_u(g)
	sF = *(*int32)(unsafe.Add(a, _consts[29]))
	if sF == 0 {
		goto cl
	}
	wK = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = wK
	wL = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = wL
	wM = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = wM
	wN = *(*int64)(unsafe.Add(a, _consts[29]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = wN
	Fn727(m, b+5504, b+64, 108360, b+48, 1249200, 1)
	a = m.M
	sG = m.ExcPending
	if sG != 0 {
		goto a
	}
	wO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = wO
	wP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = wP
	hJ = 0
	hK = Fn1981(m, hJ, 6)
	a = m.M
	sH = *(*int32)(unsafe.Add(a, _consts[0]))
	hL = hK + sH
	*(*int32)(unsafe.Add(a, uint32(hL)+4)) = hJ
	*(*int32)(unsafe.Add(a, uint32(hL))) = e + 407
	sI = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+384)) = uint8(sI)
	*(*float64)(unsafe.Add(a, uint32(d)+376)) = base.F64_convert_i32_u(hK)
	sJ = 0
	hM = *(*int32)(unsafe.Add(a, _consts[6]))
	if hM == sJ {
		goto W
	}
	if uint32(c) < uint32(hM) {
		goto cm
	}
	sK = *(*int32)(unsafe.Add(a, _consts[8]))
	hN = int32(uint32(c) >> 5)
	hO = sK + hN&134217472 + hN&224
	wQ = *(*int64)(unsafe.Add(a, uint32(hO)))
	wR = *(*int64)(unsafe.Add(a, uint32(hO)+16))
	if wQ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(wR^-1) == 0 {
		goto W
	}
cm:
	sL = *(*int32)(unsafe.Add(a, _consts[7]))
	sM = 1
	*(*uint8)(unsafe.Add(a, uint32(sL+int32(uint32(c)>>9)))) = uint8(sM)
W:
	sN = 0
	hP = Fn1981(m, sN, 6)
	a = m.M
	sO = *(*int32)(unsafe.Add(a, _consts[0]))
	hQ = hP + sO
	*(*int32)(unsafe.Add(a, uint32(hQ)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(hQ))) = e + 408
	sP = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+336)) = uint8(sP)
	*(*float64)(unsafe.Add(a, uint32(d)+328)) = base.F64_convert_i32_u(hP)
	sQ = 0
	hR = *(*int32)(unsafe.Add(a, _consts[6]))
	if hR == sQ {
		goto X
	}
	if uint32(c) < uint32(hR) {
		goto cn
	}
	sR = *(*int32)(unsafe.Add(a, _consts[8]))
	hS = int32(uint32(c) >> 5)
	hT = sR + hS&134217472 + hS&224
	wS = *(*int64)(unsafe.Add(a, uint32(hT)))
	wT = *(*int64)(unsafe.Add(a, uint32(hT)+16))
	if wS&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(wT^-1) == 0 {
		goto X
	}
cn:
	sS = *(*int32)(unsafe.Add(a, _consts[7]))
	sT = 1
	*(*uint8)(unsafe.Add(a, uint32(sS+int32(uint32(c)>>9)))) = uint8(sT)
X:
	wU = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = wU
	wV = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = wV
	sU = 0
	hU = Fn1981(m, sU, 6)
	a = m.M
	sV = *(*int32)(unsafe.Add(a, _consts[0]))
	hV = hU + sV
	*(*int32)(unsafe.Add(a, uint32(hV)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(hV))) = e + 409
	*(*float64)(unsafe.Add(a, uint32(b)+3424)) = base.F64_convert_i32_u(hU)
	kb = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = kb
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = kb
	wW = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = wW
	xi = *(*float64)(unsafe.Add(a, uint32(b)+3440))
	Fn2077(m, base.I32_trunc_sat_f64_u(xi), 21, b+32)
	a = m.M
	wX = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = wX
	wY = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = wY
	wZ = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = wZ
	w0 = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = w0
	sW = 0
	hW = Fn1981(m, sW, 6)
	a = m.M
	sX = *(*int32)(unsafe.Add(a, _consts[0]))
	hX = hW + sX
	*(*int32)(unsafe.Add(a, uint32(hX)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(hX))) = e + 410
	*(*float64)(unsafe.Add(a, uint32(b)+3424)) = base.F64_convert_i32_u(hW)
	kc = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = kc
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = kc
	w1 = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w1
	xj = *(*float64)(unsafe.Add(a, uint32(b)+3440))
	Fn2077(m, base.I32_trunc_sat_f64_u(xj), 19, b+16)
	a = m.M
	w2 = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = w2
	w3 = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = w3
	w4 = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = w4
	w5 = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = w5
	sY = 0
	hY = Fn1981(m, sY, 6)
	a = m.M
	sZ = *(*int32)(unsafe.Add(a, _consts[0]))
	hZ = hY + sZ
	*(*int32)(unsafe.Add(a, uint32(hZ)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(hZ))) = e + 415
	*(*float64)(unsafe.Add(a, uint32(b)+3424)) = base.F64_convert_i32_u(hY)
	kd = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = kd
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = kd
	w6 = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b))) = w6
	xk = *(*float64)(unsafe.Add(a, uint32(b)+3440))
	Fn2077(m, base.I32_trunc_sat_f64_u(xk), 20, b)
	a = m.M
	w7 = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = w7
	w8 = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = w8
	h0 = 0
	h1 = Fn1981(m, h0, 6)
	a = m.M
	s0 = *(*int32)(unsafe.Add(a, _consts[0]))
	h2 = h1 + s0
	*(*int32)(unsafe.Add(a, uint32(h2)+4)) = h0
	*(*int32)(unsafe.Add(a, uint32(h2))) = e + 418
	s1 = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+400)) = uint8(s1)
	*(*float64)(unsafe.Add(a, uint32(d)+392)) = base.F64_convert_i32_u(h1)
	s2 = 0
	h3 = *(*int32)(unsafe.Add(a, _consts[6]))
	if h3 == s2 {
		goto Y
	}
	if uint32(c) < uint32(h3) {
		goto co
	}
	s3 = *(*int32)(unsafe.Add(a, _consts[8]))
	h4 = int32(uint32(c) >> 5)
	h5 = s3 + h4&134217472 + h4&224
	w9 = *(*int64)(unsafe.Add(a, uint32(h5)))
	xa = *(*int64)(unsafe.Add(a, uint32(h5)+16))
	if w9&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(xa^-1) == 0 {
		goto Y
	}
co:
	s4 = *(*int32)(unsafe.Add(a, _consts[7]))
	s5 = 1
	*(*uint8)(unsafe.Add(a, uint32(s4+int32(uint32(c)>>9)))) = uint8(s5)
Y:
	ke = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ke
	*(*int64)(unsafe.Add(a, uint32(l0))) = ke
	m.G0 = b + 7552
	return
o:
	jx = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = jx
	jy = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = jy
	vm = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = vm
	vn = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = vn
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = jy
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = jx
	Fn681(m, b+5504, b+896, b+880)
	a = m.M
	rm = m.ExcPending
	if rm != 0 {
		goto a
	}
	goto T
ca:
	if jw == 0 {
		goto o
	}
	vk = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = vk
	vl = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = vl
	bU = b + 1056
	b0 = *(*int64)(unsafe.Add(a, uint32(bU)+8))
	if b0 != 1 {
		goto cp
	}
	ky = *(*float64)(unsafe.Add(a, uint32(bU)))
	kz = float64(0)
	aT = base.F64_gt(ky, kz) | base.F64_lt(ky, kz)
q:
	if aT != 0 {
		goto P
	}
	goto o
cp:
	b3 = *(*float64)(unsafe.Add(a, uint32(bU)))
	if b0&-129 == 67 {
		rj = 0
		rk = *(*int32)(unsafe.Add(a, _consts[0]))
		rl = *(*int32)(unsafe.Add(a, uint32(rk+base.I32_trunc_sat_f64_u(b3))))
		aT = base.B2i32(rl != rj)
		goto q
	}
	if b0 == 4 {
		aT = base.F64_ne(b3, float64(0))
		goto q
	}
	aT = base.B2i32(base.I32_trunc_sat_f64_u(b3) != 0)
	goto q
cb:
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = 2
	rs = *(*int32)(unsafe.Add(a, _consts[0]))
	xh = *(*float64)(unsafe.Add(a, uint32(bV)))
	rt = *(*int32)(unsafe.Add(a, uint32(rs+base.I32_trunc_sat_f64_u(xh))))
	ru = int32(*(*uint8)(unsafe.Add(a, uint32(rt)+uint32(_consts[32]))))
	*(*float64)(unsafe.Add(a, uint32(P))) = base.F64_convert_i32_u(int32(uint32(ru)>>4) & 1)
	goto Q
cc:
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(P))) = 0
	goto Q
ce:
	rr = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	E = *(*int64)(unsafe.Add(a, uint32(gF+rr)))
	if E == 0 {
		jA = 0
		*(*int64)(unsafe.Add(a, uint32(i)+40)) = jA
		*(*int64)(unsafe.Add(a, uint32(i)+32)) = jA
		goto b
	}
	if !(18444492273895866367 < uint64(E)) {
		*(*int64)(unsafe.Add(a, uint32(i)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(i)+32)) = E
		goto b
	}
	if E&4398046511104 != 0 {
		Fn1982(m, i+32, E)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = int64(uint64(E)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(E))
	goto b
R:
	vs = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = vs
	vt = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = vt
	Fn2110(m, b+3248, b+1008, 328, 1246464)
	a = m.M
	ry = m.ExcPending
	if ry != 0 {
		goto a
	}
	vu = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = vu
	vv = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = vv
	gG = b + 2608
	*(*int64)(unsafe.Add(a, uint32(gG)+8)) = 2
	gH = *(*int32)(unsafe.Add(a, uint32(b+992)+8))
	*(*float64)(unsafe.Add(a, uint32(gG))) = base.F64_convert_i32_u(base.B2i32(5 < gH) & base.B2i32(gH&-129 != 67))
	jE = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	if 1 < uint64(jE+-1) {
		goto cq
	}
	kE = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	kF = float64(0)
	if base.F64_gt(kE, kF)|base.F64_lt(kE, kF) == 1 {
		goto Z
	}
	goto p
cf:
	if jD == 0 {
		goto S
	}
	vq = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = vq
	vr = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = vr
	bX = b + 1024
	b1 = *(*int64)(unsafe.Add(a, uint32(bX)+8))
	if b1 != 1 {
		goto cr
	}
	kC = *(*float64)(unsafe.Add(a, uint32(bX)))
	kD = float64(0)
	aU = base.F64_gt(kC, kD) | base.F64_lt(kC, kD)
r:
	if aU == 0 {
		goto S
	}
	goto R
cr:
	b4 = *(*float64)(unsafe.Add(a, uint32(bX)))
	if b1&-129 == 67 {
		rv = 0
		rw = *(*int32)(unsafe.Add(a, _consts[0]))
		rx = *(*int32)(unsafe.Add(a, uint32(rw+base.I32_trunc_sat_f64_u(b4))))
		aU = base.B2i32(rx != rv)
		goto r
	}
	if b1 == 4 {
		aU = base.F64_ne(b4, float64(0))
		goto r
	}
	aU = base.B2i32(base.I32_trunc_sat_f64_u(b4) != 0)
	goto r
Z:
	vy = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = vy
	vz = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = vz
	vA = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = vA
	vB = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = vB
	Fn681(m, b+5504, b+960, b+944)
	a = m.M
	rC = m.ExcPending
	if rC != 0 {
		goto a
	}
	vC = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = vC
	vD = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = vD
	vE = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = vE
	vF = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = vF
	Fn681(m, b+5504, b+928, b+912)
	a = m.M
	rD = m.ExcPending
	if rD != 0 {
		goto a
	}
	goto T
cq:
	if jE == 0 {
		goto p
	}
	vw = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = vw
	vx = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = vx
	bY = b + 976
	b2 = *(*int64)(unsafe.Add(a, uint32(bY)+8))
	if b2 != 1 {
		goto cs
	}
	kG = *(*float64)(unsafe.Add(a, uint32(bY)))
	kH = float64(0)
	aV = base.F64_gt(kG, kH) | base.F64_lt(kG, kH)
s:
	if aV == 0 {
		goto p
	}
	goto Z
cs:
	b5 = *(*float64)(unsafe.Add(a, uint32(bY)))
	if b2&-129 == 67 {
		rz = 0
		rA = *(*int32)(unsafe.Add(a, _consts[0]))
		rB = *(*int32)(unsafe.Add(a, uint32(rA+base.I32_trunc_sat_f64_u(b5))))
		aV = base.B2i32(rB != rz)
		goto s
	}
	if b2 == 4 {
		aV = base.F64_ne(b5, float64(0))
		goto s
	}
	aV = base.B2i32(base.I32_trunc_sat_f64_u(b5) != 0)
	goto s
cl:
	Fn2001(m, 42, 72808)
	a = m.M
	s7 = m.ExcPending
	if s7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ci:
	Fn2001(m, 42, 72808)
	a = m.M
	s6 = m.ExcPending
	if s6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cj:
	r3 = Fn2003(m, gZ, 72)
	a = m.M
	g = r3
	goto ck
}
func Fn339(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var dy, b, dz, dA, dB, F, c, dC, ax, dD, ay, az, dE, dF, dG, aA int32
	var w, x, dH, dI, dJ, dK, dL, aB, f, dM, dN, dO, dP, dQ, dR, dS int32
	var dT, aC, dU, dV, dW, dX, aD, dY, G, dZ, d0, d1, y, d2, d3, d4 int32
	var H, d5, d6, d7, z, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei int32
	var ej, ek, aE, aF, aG, el, aH, I, em, en, eo, ep, J, eq, er, es int32
	var A, et, eu, aI, aJ, aK, aL, aM, ev, ew, ex, aN, aO, aP, ey, ez int32
	var eA, eB, aQ, aR, aS, K, aT, eC, eD, eE, aU, aV, aW, eF, eG, eH int32
	var eI, aX, aY, aZ, L, eJ, eK, eL, B, eM, eN, eO, a0, a1, a2, eP int32
	var eQ, eR, eS, a3, a4, a5, eT, eU, eV, a6, a7, a8, eW, eX, eY, eZ int32
	var e0, e1, e2, e3, e4, e5, e6, a9, ba, bb, N, bc, e7, e8, e9, bd int32
	var be, bf, fa, fb, fc, fd, bg, bh, bi, O, fe, ff, fg, C, fh, fi int32
	var fj, bj, bk, bl, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv int32
	var fw, P, fx, fy, fz, D, fA, fB, fC, fD, fE, fF, fG, fH, fI, Q int32
	var fJ, fK, fL, E int32
	var d, fM, fN, bm, fO, fP, fQ, fR, fS, bn, fT, bo, fU, fV, fW, fX int64
	var fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, g, f9, ga, gb, gc int64
	var gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, bp, bq, gq, br int64
	var gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, bs, gE, bt int64
	var gF, gG, bu, gH, gI, bv, bw, bx, by, bz, gJ, gK, gL, R, gM, gN int64
	var gO, gP, gQ, gR, gS, gT, S, gU, gV, gW, T, gX, gY, bA, gZ, g0 int64
	var g1, g2, g3, g4, bB, g5, g6, g7, g8, g9, ha, U, hb, hc, hd, V int64
	var he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, bC, bD int64
	var hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, bE, hD, hE, hF, bF int64
	var hG, hH, hI, hJ, hK, bG, hL, hM, hN, bH, hO, hP, hQ, hR, hS, bI int64
	var hT, hU, hV, bJ, hW, hX, hY, bK, bL, hZ, h0, h1, h2, h3, h4, bM int64
	var bN, h5, h6, bO, h7, h8, h9, bP, ia, ib, W, ic, id, bQ, ie, ig int64
	var ih, bR, bS, ii, ij, bT, ik, il, im, bU, in, io, ip, iq, ir, bV int64
	var is, it, iu, iv, iw, ix, iy, bW, iz, iA, iB, bX, bY, iC, iD, bZ int64
	var iE, iF, iG, b0, iH, iI, iJ, iK, iL, b1, iM, iN, iO, iP, iQ, b2 int64
	var iR, iS, iT, X, iU, iV, iW, Y, b3, iX, iY, b4, iZ, i0, i1, b5 int64
	var i2, i3, i4, b6, i5, i6, i7, i8, i9, ja, jb, b7, jc, jd, je, b8 int64
	var jf, jg, b9, jh, ji, jj, ca, jk, jl, jm, cb, jn, jo, jp, jq, jr int64
	var cc, js, jt, ju, jv, jw, jx, jy, jz, jA, cd, jB, jC, jD, ce, jE int64
	var jF, cf, jG, jH, jI, cg, jJ, jK, jL, jM, jN, ch, jO, jP, jQ, jR int64
	var jS, jT, jU, ci, jV, jW, jX, Z, jY, jZ, j0, aa, cj, ck, j1, j2 int64
	var cl, j3, j4, j5, cm, j6, j7, j8, j9, ka, cn, kb, kc, kd, ke, kf int64
	var co, kg, kh, ki, kj, kk, cp, cq, kl, km, kn, ko, cr, kp, kq, kr int64
	var ks, kt, ku, kv, kw, kx, ky, kz, cs, ct, kA, kB, kC, kD, kE, kF int64
	var cu, kG, kH, kI, kJ, kK, kL, kM, cv, cw, kN, kO, kP, kQ, kR, kS int64
	var cx, kT, kU, ab, cy, kV, kW, kX, kY, kZ, k0, k1, cz, k2, k3, k4 int64
	var k5, k6, k7, k8, k9, la, lb, lc, ld, cA, le, lf, ac, lg, lh int64
	var e, li, lj, h, lk, ll, cB, lm, ln, cC, cD, cE, cF, cG, ad, lo float64
	var cH, lp, cI, cJ, cK, cL, cM, ae, i, cN, af, cO, cP, lq, cQ, cR float64
	var cS, cT, ag, j, cU, ah, cV, k, cW, ai, cX, lr, l, cY, aj, cZ float64
	var n, c0, ak, c1, ls, o, c2, al, c3, c4, c5, c6, c7, am, p, c8 float64
	var an, c9, lt, q, da, ao, db, r, dc, ap, dd, lu, lv, s, de, aq float64
	var df, t, dg, ar, dh, lw, u, di, as, dj, dk, dl, dm, dn, at, v float64
	var do, au, dp, lx, ly, lz, lA, dq, dr, ds, dt, av, lB, lC, lD, du float64
	var dv, dw, dx, aw float64
	_ = dH
	dy = m.G0
	b = dy - 6976
	m.G0 = b
	if 33030144 <= uint32(b+2848) {
		goto r
	}
	dz = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(dz-(b+2848)) < 131073 {
		goto r
	}
	Fn474(m, b+2848)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
r:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 37
	e = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = d
	fM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = fN
	Fn2110(m, b+2832, b+2304, 88096, 1118016)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	c = F + l1
	li = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	*(*float64)(unsafe.Add(a, uint32(c)+3448)) = li
	bm = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*uint8)(unsafe.Add(a, uint32(c)+3456)) = uint8(bm)
	if uint32(base.I32_wrap_i64(bm)) < 3 {
		goto b
	}
	dC = 0
	ax = *(*int32)(unsafe.Add(a, _consts[6]))
	if ax == dC {
		goto b
	}
	if uint32(l1) < uint32(ax) {
		goto F
	}
	dD = *(*int32)(unsafe.Add(a, _consts[8]))
	ay = int32(uint32(l1) >> 5)
	az = dD + ay&134217472 + ay&224
	fO = *(*int64)(unsafe.Add(a, uint32(az)))
	fP = *(*int64)(unsafe.Add(a, uint32(az)+16))
	if fO&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(fP^-1) == 0 {
		goto b
	}
F:
	dE = *(*int32)(unsafe.Add(a, _consts[7]))
	dF = 1
	*(*uint8)(unsafe.Add(a, uint32(dE+int32(uint32(l1)>>9)))) = uint8(dF)
b:
	fQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = fR
	Fn2110(m, l0, b+2288, 89400, 1118088)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	fS = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = fS
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = 0
	bn = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = bn
	lj = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	aA = base.I32_trunc_sat_f64_u(lj)
	w = F + aA
	x = base.I32_wrap_i64(bn)
	dH = base.B2i32(x != 72)
	h = float64(0)
G:
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fT
	bo = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = bo
	if x != 72 {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = 1
	dI = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = base.F64_convert_i32_u(dI)
I:
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	if fY != 1 {
		goto J
	}
	lk = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	if base.F64_lt(h, lk) != 0 {
		goto s
	}
K:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bs
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gE
	aC = base.I32_wrap_i64(bs)
	if aC == 72 {
		goto L
	}
	if aC == 0 {
		goto M
	}
	bt = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = bt
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = gG
	bu = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = bt
	Fn727(m, b+2784, b+2176, 304, b+2160, 1120032, 1)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = gI
N:
	gK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = gL
	Fn2110(m, b+4928, b+2144, 88680, 1120104)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R
	gM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gM
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = R
	gN = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = gN
	if base.I32_wrap_i64(R) == 7 {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
P:
	gO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = gR
	Fn279(m, b+4928, l1, b+2128, b+2112)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	gS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gT
Q:
	S = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = S
	gU = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = gU
	if 1 < uint64(S+-1) {
		goto R
	}
	cD = *(*float64)(unsafe.Add(a, uint32(l0)))
	cE = float64(0)
	if base.F64_gt(cD, cE)|base.F64_lt(cD, cE) == 1 {
		goto t
	}
c:
	U = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = U
	hb = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = hb
	if 1 < uint64(U+-1) {
		goto S
	}
	cJ = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	cK = float64(0)
	if base.F64_gt(cJ, cK)|base.F64_lt(cJ, cK) == 1 {
		goto u
	}
d:
	ho = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = hr
	Fn2110(m, b+4928, b+1920, 88800, 1121040)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = bC
	hs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = ht
	Fn2110(m, b+2768, b+1904, 85864, 1121112)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	hu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = hz
	Fn334(m, b+4928, l1, b+1888, b+1872, b+1856)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	hA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = hB
	Fn2110(m, b+4928, b+1840, 85840, 1121184)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	hC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hC
	bE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = bE
	hD = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = hF
	Fn2110(m, b+4928, b+1824, 85864, 1121256)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hG
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bF
	hH = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = hJ
	Fn2110(m, b+4928, b+1808, 89560, 1121328)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	hK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hK
	bG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = bG
	hL = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = hN
	Fn2110(m, b+4928, b+1792, 88800, 1121400)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bH
	hO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hO
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = bH
	hP = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l4))) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = hR
	Fn2110(m, b+4928, b+1776, 90384, 1121472)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	hS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hS
	bI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = bI
	hT = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = hV
	Fn2110(m, b+4928, b+1760, 88488, 1121544)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bJ
	hW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hW
	if bJ == 1 {
		aE = l0
		goto T
	}
	hX = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = hY
	Fn782(m, b+4928, b+1744)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	aE = b + 4928
T:
	i = *(*float64)(unsafe.Add(a, uint32(aE)))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto U
	}
	aG = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
V:
	el = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if el == 0 {
		goto W
	}
	aH = 1
	I = int32(uint32(aG)>>7) & aH
	cP = base.F64_convert_i32_u(I)
	bK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = bK
	bL = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = bL
	hZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = h0
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = bL
	Fn727(m, b+4928, b+1728, 90384, b+1712, 1121616, aH)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	h1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = h4
	Fn2110(m, b+4928, b+1696, 89864, 1121688)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = bN
	h5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = h6
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = bM
	Fn150(m, b+4928, l1, b+1680, b+1664)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 37
	*(*float64)(unsafe.Add(a, uint32(l0))) = e
	bO = int64(*(*uint8)(unsafe.Add(a, uint32(c)+304)))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = bO
	lq = *(*float64)(unsafe.Add(a, uint32(c)+296))
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = lq
	h7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = h9
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = bO
	Fn150(m, b+4928, l1, b+1648, b+1632)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	if 1 < uint64(bP+-1) {
		goto X
	}
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	cR = float64(0)
	if base.F64_gt(cQ, cR)|base.F64_lt(cQ, cR) == 1 {
		goto v
	}
w:
	jz = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = jA
	Fn2110(m, b+4928, b+976, 88488, 1122336)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = cd
	jB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = jB
	if cd == 1 {
		a9 = b + 2832
		goto Y
	}
	jC = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = jD
	Fn782(m, b+4928, b+960)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	a9 = b + 4928
Y:
	s = *(*float64)(unsafe.Add(a, uint32(a9)))
	if base.F64_lt(base.F64_abs(s), float64(9.223372036854776e+18)) == 0 {
		goto Z
	}
	bb = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(s))
aa:
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = 2
	N = 1
	bc = int32(uint32(bb) >> (uint(N) % 32))
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = base.F64_convert_i32_u((bc ^ -1) & N)
	if bc&N != 0 {
		goto ab
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+2824))
	if e7 == 0 {
		goto ac
	}
	ce = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = ce
	jE = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = jF
	cf = 4680817262267990016
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ce
	Fn671(m, b+2640, b+944, b+928, 2012170045)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	jG = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	if jG == 1 {
		bd = b + 2640
		goto ad
	}
	jH = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = jI
	Fn782(m, b+4912, b+912)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	bd = b + 4912
ad:
	t = *(*float64)(unsafe.Add(a, uint32(bd)))
	if base.F64_lt(base.F64_abs(t), float64(9.223372036854776e+18)) == 0 {
		goto ae
	}
	bf = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(t))
af:
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = base.F64_convert_i32_s(bf | 2)
	cg = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = cg
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = jK
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cg
	jL = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = jL
	Fn727(m, b+4928, b+896, 88488, b+880, 1122408, 1)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	jM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = jN
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = e
	ch = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3536)))
	lw = *(*float64)(unsafe.Add(a, uint32(c)+3528))
	*(*float64)(unsafe.Add(a, uint32(b)+2736)) = lw
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = ch
	jO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = jQ
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ch
	Fn150(m, b+4928, l1, b+864, b+848)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	jR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = jS
ab:
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = cP
	if I == 0 {
		goto ag
	}
	jT = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = jU
	Fn2110(m, b+4928, b+832, 88488, 1122480)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = ci
	jV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = jV
	if ci == 1 {
		bg = b + 2752
		goto ah
	}
	jW = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = jX
	Fn782(m, b+4928, b+816)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	bg = b + 4928
ah:
	u = *(*float64)(unsafe.Add(a, uint32(bg)))
	if base.F64_lt(base.F64_abs(u), float64(9.223372036854776e+18)) == 0 {
		goto ai
	}
	bi = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(u))
aj:
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = base.F64_convert_i32_u(int32(uint32(bi^-1)>>8) & 1)
ag:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = Z
	jY = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = jY
	if 1 < uint64(Z+-1) {
		goto ak
	}
	dk = *(*float64)(unsafe.Add(a, uint32(b)+2768))
	dl = float64(0)
	if base.F64_gt(dk, dl)|base.F64_lt(dk, dl) == 1 {
		goto x
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2736)) = e
	co = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3600)))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = co
	ly = *(*float64)(unsafe.Add(a, uint32(c)+3592))
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = ly
	kg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ki
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = co
	Fn150(m, b+4928, l1, b+672, b+656)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	kj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kk
al:
	cp = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = cp
	cq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = cq
	kl = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = km
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cq
	Fn1313(m, b+4928, b+640, b+624)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	kn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ko
	lz = *(*float64)(unsafe.Add(a, uint32(c)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = lz
	cr = int64(*(*uint8)(unsafe.Add(a, uint32(c)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cr
	kp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = kp
	Fn2110(m, b+4912, b+608, 86240, 1089864)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	kq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = kv
	Fn1300(m, b+2816, b+592, b+576, b+560)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	kw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = kz
	Fn2110(m, b+4928, b+544, 89728, 1122624)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = ct
	kA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = kB
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cs
	Fn150(m, b+4928, l1, b+528, b+512)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	kC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = kF
	Fn150(m, b+4928, l1, b+496, b+480)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 37
	*(*float64)(unsafe.Add(a, uint32(l0))) = e
	cu = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3616)))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = cu
	lA = *(*float64)(unsafe.Add(a, uint32(c)+3608))
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = lA
	kG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = kI
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cu
	Fn150(m, b+4928, l1, b+464, b+448)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	kJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = kM
	Fn2110(m, b+4928, b+432, 90336, 1122696)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = cw
	kN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = kN
	kO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = kO
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cv
	Fn150(m, b+4928, l1, b+416, b+400)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	kP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = kS
	Fn150(m, b+4928, l1, b+384, b+368)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	if 1 < uint64(cx+-1) {
		goto am
	}
	dq = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	dr = float64(0)
	if base.F64_gt(dq, dr)|base.F64_lt(dq, dr) == 1 {
		goto y
	}
z:
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = e
	cz = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3648)))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = cz
	lC = *(*float64)(unsafe.Add(a, uint32(c)+3640))
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = lC
	k2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = k3
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k4
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cz
	Fn150(m, b+4928, l1, b+272, b+256)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
an:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 37
	*(*float64)(unsafe.Add(a, uint32(l0))) = e
	k5 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3664)))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = k5
	lD = *(*float64)(unsafe.Add(a, uint32(c)+3656))
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = lD
	if 33030144 <= uint32(b+4928) {
		goto A
	}
	fF = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(fF-(b+4928)) < 131073 {
		goto A
	}
	Fn474(m, b+4928)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
A:
	k6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = k6
	k7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = k7
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = k8
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = k9
	Fn150(m, b+4912, l1, b+240, b+224)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l4))) = 4607182418800017408
	la = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = la
	lb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = lc
	ld = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ld
	Fn328(m, l0, l1, b+208, b+192)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if 1 < uint64(cA+-1) {
		goto ao
	}
	du = *(*float64)(unsafe.Add(a, uint32(l0)))
	dv = float64(0)
	if base.F64_gt(du, dv)|base.F64_lt(du, dv) == 1 {
		goto B
	}
f:
	m.G0 = b + 6976
	return
a:
	return
H:
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = fV
	Fn1308(m, b+4928, b+2272)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	fW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = fX
	goto I
s:
	f3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = f8
	if x != 72 {
		goto ap
	}
	if base.F64_gt(h, float64(-1)) == 0 {
		goto C
	}
	if base.F64_lt(h, float64(4.294967296e+09)) == 0 {
		goto C
	}
	f = base.I32_trunc_sat_f64_u(h)
aq:
	if 2147483646 < uint32(f) {
		goto D
	}
	if base.F64_ne(h, base.F64_convert_i32_u(f)) != 0 {
		goto D
	}
	dM = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(dM) <= uint32(f) {
		goto g
	}
	dN = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if uint32(dN) <= uint32(f) {
		goto g
	}
	dO = *(*int32)(unsafe.Add(a, uint32(w)+4))
	g = *(*int64)(unsafe.Add(a, uint32(F+dO+f<<3)))
	if g == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(g) {
		goto ar
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = g
h:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = bq
	gq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = gq
	if base.I32_wrap_i64(bq) != 0 {
		goto as
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = base.F64_convert_i32_u(aA)
	br = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = br
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gr
	Fn1095(m, b+2720, b+64, f)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
as:
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = gt
i:
	gu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(l4)))
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b))) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gB
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gz
	Fn340(m, b+4928, l1, b+48, b+32, b+16, b)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = gD
	ll = *(*float64)(unsafe.Add(a, uint32(b)+2784))
	cB = base.F64_add(ll, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = cB
	h = cB
	goto G
J:
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = f2
	dK = Fn2105(m, b+2256, b+2240)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	if dK != -1 {
		goto K
	}
	goto s
g:
	bp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = bp
	goto h
ap:
	if x&-129 != 67 {
		goto at
	}
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gg
	Fn697(m, b+4928, b+128, b+112)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	gh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = gi
	goto i
C:
	if base.F64_gt(h, float64(0)) != 0 {
		goto au
	}
	aB = 0
av:
	f = aB
	goto aq
au:
	aB = -1
	goto av
D:
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gc
	Fn1301(m, b+2736, b+96, b+80)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	goto i
ar:
	if g&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto h
at:
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gm
	Fn1301(m, b+4928, b+160, b+144)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	gn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = gp
	goto i
M:
	Fn2001(m, 42, 72808)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	lm = *(*float64)(unsafe.Add(a, uint32(l0)))
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(lm))
	bv = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = bv
	bw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = bw
	bx = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = bx
	by = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = by
	bz = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = bz
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = gJ
	Fn709(m, b+4928, b+2224, b+2208, b+2192)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = 0
	goto N
O:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	ln = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	aD = base.I32_trunc_sat_f64_u(ln)
	if aD != 0 {
		goto aw
	}
	cC = float64(0)
ax:
	*(*float64)(unsafe.Add(a, uint32(l0))) = cC
	if aD == 0 {
		goto Q
	}
	goto P
aw:
	cC = float64(1)
	goto ax
ay:
	Fn2001(m, 42, 72808)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	Fn2001(m, 42, 72808)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
az:
	Fn2001(m, 42, 72808)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	Fn2001(m, 42, 72808)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	Fn2001(m, 42, 72808)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	Fn2001(m, 42, 72808)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	Fn2001(m, 42, 72808)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	Fn2001(m, 42, 72808)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = gY
	Fn2110(m, b+4928, b+2080, 88688, 1120176)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = bA
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = gZ
	if base.I32_wrap_i64(bA) != 1 {
		goto aE
	}
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = g1
aF:
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = g4
	bB = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = 1
	lo = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = base.F64_add(lo, float64(-1))
	if base.I32_wrap_i64(bB) == 0 {
		goto aD
	}
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = g8
	Fn727(m, b+4928, b+2048, 88688, b+2032, 1120248, 1)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = ha
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = 2
	cH = float64(0)
	lp = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	if base.F64_eq(lp, cH) != 0 {
		goto aG
	}
	cI = cH
aH:
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = cI
	goto c
R:
	if S == 0 {
		goto c
	}
	gV = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = gW
	G = b + 2096
	T = *(*int64)(unsafe.Add(a, uint32(G)+8))
	if T != 1 {
		goto aI
	}
	cF = *(*float64)(unsafe.Add(a, uint32(G)))
	cG = float64(0)
	y = base.F64_gt(cF, cG) | base.F64_lt(cF, cG)
j:
	if y == 0 {
		goto c
	}
	goto t
aI:
	ad = *(*float64)(unsafe.Add(a, uint32(G)))
	if T&-129 == 67 {
		dZ = 0
		d0 = *(*int32)(unsafe.Add(a, _consts[0]))
		d1 = *(*int32)(unsafe.Add(a, uint32(d0+base.I32_trunc_sat_f64_u(ad))))
		y = base.B2i32(d1 != dZ)
		goto j
	}
	if T == 4 {
		y = base.F64_ne(ad, float64(0))
		goto j
	}
	y = base.B2i32(base.I32_trunc_sat_f64_u(ad) != 0)
	goto j
aE:
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = g3
	Fn749(m, b+4928, b+2064)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	goto aF
aG:
	cI = float64(1)
	goto aH
u:
	he = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = hf
	Fn2110(m, b+4928, b+2000, 4208, 1111176)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = hh
	Fn2110(m, b+4912, b+1984, 88744, 1111248)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	hi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = hn
	Fn422(m, b+4896, l1, b+1968, b+1952, b+1936)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	goto d
S:
	if U == 0 {
		goto d
	}
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = hd
	H = b + 2016
	V = *(*int64)(unsafe.Add(a, uint32(H)+8))
	if V != 1 {
		goto aJ
	}
	cL = *(*float64)(unsafe.Add(a, uint32(H)))
	cM = float64(0)
	z = base.F64_gt(cL, cM) | base.F64_lt(cL, cM)
k:
	if z == 0 {
		goto d
	}
	goto u
aJ:
	ae = *(*float64)(unsafe.Add(a, uint32(H)))
	if V&-129 == 67 {
		d5 = 0
		d6 = *(*int32)(unsafe.Add(a, _consts[0]))
		d7 = *(*int32)(unsafe.Add(a, uint32(d6+base.I32_trunc_sat_f64_u(ae))))
		z = base.B2i32(d7 != d5)
		goto k
	}
	if V == 4 {
		z = base.F64_ne(ae, float64(0))
		goto k
	}
	z = base.B2i32(base.I32_trunc_sat_f64_u(ae) != 0)
	goto k
U:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		aF = 0
		goto aK
	}
	cN = float64(4.294967296e+09)
	af = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), cN)), i)
	if base.F64_lt(af, float64(0)) != 0 {
		goto aL
	}
	cO = af
aM:
	aF = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cO))
aK:
	aG = aF
	goto V
aL:
	cO = base.F64_add(af, cN)
	goto aM
v:
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = id
	Fn2110(m, b+4928, b+1600, 88488, 1121760)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = bQ
	ie = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = ie
	if bQ == 1 {
		aI = b + 2832
		goto aN
	}
	ig = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = ih
	Fn782(m, b+4928, b+1584)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	aI = b + 4928
aN:
	j = *(*float64)(unsafe.Add(a, uint32(aI)))
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto aO
	}
	aK = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
aP:
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = 2
	aL = int32(uint32(aK) >> 2)
	aM = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = base.F64_convert_i32_u((aL ^ -1) & aM)
	if aL&aM != 0 {
		goto aQ
	}
	ev = *(*int32)(unsafe.Add(a, uint32(b)+2824))
	if ev == 0 {
		goto aC
	}
	bR = 4680817262267990016
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = bR
	bS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = bS
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ij
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = bS
	Fn671(m, b+4928, b+1568, b+1552, 2012170045)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = bT
	ik = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = ik
	if bT == 1 {
		aN = b + 2720
		goto aR
	}
	il = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = im
	Fn782(m, b+4912, b+1536)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	aN = b + 4912
aR:
	k = *(*float64)(unsafe.Add(a, uint32(aN)))
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto aS
	}
	aP = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
aT:
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = base.F64_convert_i32_s(aP | 4)
	bU = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = bU
	in = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = io
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = bU
	ip = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = ip
	Fn727(m, b+4928, b+1520, 88488, b+1504, 1121832, 1)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	iq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = ir
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = e
	bV = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3520)))
	lr = *(*float64)(unsafe.Add(a, uint32(c)+3512))
	*(*float64)(unsafe.Add(a, uint32(b)+2736)) = lr
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = bV
	is = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = is
	it = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = iu
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = bV
	Fn150(m, b+4928, l1, b+1488, b+1472)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	iv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = iw
aQ:
	ix = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = iy
	Fn2110(m, b+4928, b+1456, 88488, 1121904)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = bW
	iz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = iz
	if bW == 1 {
		aQ = b + 2768
		goto aU
	}
	iA = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = iB
	Fn782(m, b+4928, b+1440)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	aQ = b + 4928
aU:
	l = *(*float64)(unsafe.Add(a, uint32(aQ)))
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto aV
	}
	aS = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
aW:
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = 2
	K = 1
	aT = int32(uint32(aS) >> (uint(K) % 32))
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = base.F64_convert_i32_u((aT ^ -1) & K)
	if aT&K != 0 {
		goto aX
	}
	eC = *(*int32)(unsafe.Add(a, uint32(b)+2824))
	if eC == 0 {
		goto aB
	}
	bX = 4680817262267990016
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = bX
	bY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = bY
	iC = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = iD
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bY
	Fn671(m, b+4928, b+1424, b+1408, 2012170045)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = bZ
	iE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = iE
	if bZ == 1 {
		aU = b + 2720
		goto aY
	}
	iF = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = iG
	Fn782(m, b+4912, b+1392)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	aU = b + 4912
aY:
	n = *(*float64)(unsafe.Add(a, uint32(aU)))
	if base.F64_lt(base.F64_abs(n), float64(9.223372036854776e+18)) == 0 {
		goto aZ
	}
	aW = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n))
a0:
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = base.F64_convert_i32_s(aW | 2)
	b0 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = b0
	iH = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = iI
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = b0
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = iJ
	Fn727(m, b+4928, b+1376, 88488, b+1360, 1121976, 1)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	iK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = iL
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = e
	b1 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3536)))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = b1
	ls = *(*float64)(unsafe.Add(a, uint32(c)+3528))
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = ls
	iM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	iN = *(*int64)(unsafe.Add(a, uint32(l3)))
	iO = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = iO
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = iN
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = iM
	Fn150(m, b+2752, l1, b+1344, b+1328)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
aX:
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2736)) = cP
	if I == 0 {
		goto a1
	}
	iP = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = iQ
	Fn2110(m, b+4928, b+1312, 88488, 1122048)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = b2
	iR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = iR
	if b2 == 1 {
		aX = b + 2720
		goto a2
	}
	iS = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = iT
	Fn782(m, b+4928, b+1296)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	aX = b + 4928
a2:
	o = *(*float64)(unsafe.Add(a, uint32(aX)))
	if base.F64_lt(base.F64_abs(o), float64(9.223372036854776e+18)) == 0 {
		goto a3
	}
	aZ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(o))
a4:
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2736)) = base.F64_convert_i32_u(int32(uint32(aZ^-1)>>8) & 1)
a1:
	X = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = X
	iU = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = iU
	if 1 < uint64(X+-1) {
		goto a5
	}
	c4 = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	c5 = float64(0)
	if base.F64_gt(c4, c5)|base.F64_lt(c4, c5) == 1 {
		goto E
	}
l:
	ja = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = jb
	Fn2110(m, b+4928, b+1152, 88488, 1122192)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = b7
	jc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = jc
	if b7 == 1 {
		a3 = b + 2688
		goto a6
	}
	jd = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = je
	Fn782(m, b+4928, b+1136)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	a3 = b + 4928
a6:
	q = *(*float64)(unsafe.Add(a, uint32(a3)))
	if base.F64_lt(base.F64_abs(q), float64(9.223372036854776e+18)) == 0 {
		goto a7
	}
	a5 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(q))
a8:
	if a5&8 != 0 {
		goto a9
	}
	eT = *(*int32)(unsafe.Add(a, uint32(b)+2824))
	if eT == 0 {
		goto az
	}
	b8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = b8
	jf = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = jg
	b9 = 4680817262267990016
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = b8
	Fn671(m, b+2640, b+1088, b+1072, 2012170045)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	jh = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	if jh == 1 {
		a6 = b + 2640
		goto ba
	}
	ji = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = jj
	Fn782(m, b+4928, b+1056)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	a6 = b + 4928
ba:
	r = *(*float64)(unsafe.Add(a, uint32(a6)))
	if base.F64_lt(base.F64_abs(r), float64(9.223372036854776e+18)) == 0 {
		goto bb
	}
	a8 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(r))
bc:
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = base.F64_convert_i32_s(a8 | 8)
	ca = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = ca
	jk = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = jl
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ca
	jm = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = jm
	Fn727(m, b+2656, b+1040, 88488, b+1024, 1122264, 1)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = 37
	lu = *(*float64)(unsafe.Add(a, uint32(c)+3560))
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = lu
	cb = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3568)))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = cb
	jn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = jp
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cb
	Fn150(m, b+4928, l1, b+1008, b+992)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	jq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = jr
bd:
	jx = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jy
	goto al
X:
	if bP == 0 {
		goto w
	}
	ia = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = ib
	J = b + 1616
	W = *(*int64)(unsafe.Add(a, uint32(J)+8))
	if W != 1 {
		goto be
	}
	cS = *(*float64)(unsafe.Add(a, uint32(J)))
	cT = float64(0)
	A = base.F64_gt(cS, cT) | base.F64_lt(cS, cT)
m:
	if A == 0 {
		goto w
	}
	goto v
be:
	ag = *(*float64)(unsafe.Add(a, uint32(J)))
	if W&-129 == 67 {
		eq = 0
		er = *(*int32)(unsafe.Add(a, _consts[0]))
		es = *(*int32)(unsafe.Add(a, uint32(er+base.I32_trunc_sat_f64_u(ag))))
		A = base.B2i32(es != eq)
		goto m
	}
	if W == 4 {
		A = base.F64_ne(ag, float64(0))
		goto m
	}
	A = base.B2i32(base.I32_trunc_sat_f64_u(ag) != 0)
	goto m
aO:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		aJ = 0
		goto bf
	}
	cU = float64(4.294967296e+09)
	ah = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), cU)), j)
	if base.F64_lt(ah, float64(0)) != 0 {
		goto bg
	}
	cV = ah
bh:
	aJ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cV))
bf:
	aK = aJ
	goto aP
bg:
	cV = base.F64_add(ah, cU)
	goto bh
aS:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		aO = 0
		goto bi
	}
	cW = float64(4.294967296e+09)
	ai = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), cW)), k)
	if base.F64_lt(ai, float64(0)) != 0 {
		goto bj
	}
	cX = ai
bk:
	aO = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cX))
bi:
	aP = aO
	goto aT
bj:
	cX = base.F64_add(ai, cW)
	goto bk
aV:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		aR = 0
		goto bl
	}
	cY = float64(4.294967296e+09)
	aj = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), cY)), l)
	if base.F64_lt(aj, float64(0)) != 0 {
		goto bm
	}
	cZ = aj
bn:
	aR = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cZ))
bl:
	aS = aR
	goto aW
bm:
	cZ = base.F64_add(aj, cY)
	goto bn
aZ:
	if 9218868437227405311 < base.I64_reinterpret_f64(n)&9223372036854775807 {
		aV = 0
		goto bo
	}
	c0 = float64(4.294967296e+09)
	ak = base.F64_copysign(base.F64_sub(n, base.F64_mul(base.F64_trunc(base.F64_mul(n, float64(2.3283064365386963e-10))), c0)), n)
	if base.F64_lt(ak, float64(0)) != 0 {
		goto bp
	}
	c1 = ak
bq:
	aV = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c1))
bo:
	aW = aV
	goto a0
bp:
	c1 = base.F64_add(ak, c0)
	goto bq
a3:
	if 9218868437227405311 < base.I64_reinterpret_f64(o)&9223372036854775807 {
		aY = 0
		goto br
	}
	c2 = float64(4.294967296e+09)
	al = base.F64_copysign(base.F64_sub(o, base.F64_mul(base.F64_trunc(base.F64_mul(o, float64(2.3283064365386963e-10))), c2)), o)
	if base.F64_lt(al, float64(0)) != 0 {
		goto bs
	}
	c3 = al
bt:
	aY = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c3))
br:
	aZ = aY
	goto a4
bs:
	c3 = base.F64_add(al, c2)
	goto bt
E:
	eM = *(*int32)(unsafe.Add(a, uint32(b)+2824))
	if eM == 0 {
		goto aA
	}
	b3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = b3
	iX = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = iY
	b4 = 4680817262267990016
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = b3
	Fn671(m, b+2672, b+1264, b+1248, 2012170045)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	if iZ == 1 {
		a0 = b + 2672
		goto bu
	}
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = i1
	Fn782(m, b+4928, b+1232)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	a0 = b + 4928
bu:
	p = *(*float64)(unsafe.Add(a, uint32(a0)))
	if base.F64_lt(base.F64_abs(p), float64(9.223372036854776e+18)) == 0 {
		goto bv
	}
	a2 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(p))
bw:
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = base.F64_convert_i32_s(a2 | 256)
	b5 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = b5
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = i3
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = b5
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = i4
	Fn727(m, b+2688, b+1216, 88488, b+1200, 1122120, 1)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = e
	b6 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3552)))
	lt = *(*float64)(unsafe.Add(a, uint32(c)+3544))
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = lt
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = b6
	i5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = i7
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = b6
	Fn150(m, b+4928, l1, b+1184, b+1168)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = i9
	goto l
a5:
	if X == 0 {
		goto l
	}
	iV = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = iW
	L = b + 1280
	Y = *(*int64)(unsafe.Add(a, uint32(L)+8))
	if Y != 1 {
		goto bx
	}
	c6 = *(*float64)(unsafe.Add(a, uint32(L)))
	c7 = float64(0)
	B = base.F64_gt(c6, c7) | base.F64_lt(c6, c7)
n:
	if B == 0 {
		goto l
	}
	goto E
bx:
	am = *(*float64)(unsafe.Add(a, uint32(L)))
	if Y&-129 == 67 {
		eJ = 0
		eK = *(*int32)(unsafe.Add(a, _consts[0]))
		eL = *(*int32)(unsafe.Add(a, uint32(eK+base.I32_trunc_sat_f64_u(am))))
		B = base.B2i32(eL != eJ)
		goto n
	}
	if Y == 4 {
		B = base.F64_ne(am, float64(0))
		goto n
	}
	B = base.B2i32(base.I32_trunc_sat_f64_u(am) != 0)
	goto n
bv:
	if 9218868437227405311 < base.I64_reinterpret_f64(p)&9223372036854775807 {
		a1 = 0
		goto by
	}
	c8 = float64(4.294967296e+09)
	an = base.F64_copysign(base.F64_sub(p, base.F64_mul(base.F64_trunc(base.F64_mul(p, float64(2.3283064365386963e-10))), c8)), p)
	if base.F64_lt(an, float64(0)) != 0 {
		goto bz
	}
	c9 = an
bA:
	a1 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c9))
by:
	a2 = a1
	goto bw
bz:
	c9 = base.F64_add(an, c8)
	goto bA
a7:
	if 9218868437227405311 < base.I64_reinterpret_f64(q)&9223372036854775807 {
		a4 = 0
		goto bB
	}
	da = float64(4.294967296e+09)
	ao = base.F64_copysign(base.F64_sub(q, base.F64_mul(base.F64_trunc(base.F64_mul(q, float64(2.3283064365386963e-10))), da)), q)
	if base.F64_lt(ao, float64(0)) != 0 {
		goto bC
	}
	db = ao
bD:
	a4 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(db))
bB:
	a5 = a4
	goto a8
bC:
	db = base.F64_add(ao, da)
	goto bD
a9:
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = e
	cc = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3584)))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = cc
	lv = *(*float64)(unsafe.Add(a, uint32(c)+3576))
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = lv
	js = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ju
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cc
	Fn150(m, b+4928, l1, b+1120, b+1104)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	jv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = jw
	goto bd
bb:
	if 9218868437227405311 < base.I64_reinterpret_f64(r)&9223372036854775807 {
		a7 = 0
		goto bE
	}
	dc = float64(4.294967296e+09)
	ap = base.F64_copysign(base.F64_sub(r, base.F64_mul(base.F64_trunc(base.F64_mul(r, float64(2.3283064365386963e-10))), dc)), r)
	if base.F64_lt(ap, float64(0)) != 0 {
		goto bF
	}
	dd = ap
bG:
	a7 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dd))
bE:
	a8 = a7
	goto bc
bF:
	dd = base.F64_add(ap, dc)
	goto bG
Z:
	if 9218868437227405311 < base.I64_reinterpret_f64(s)&9223372036854775807 {
		ba = 0
		goto bH
	}
	de = float64(4.294967296e+09)
	aq = base.F64_copysign(base.F64_sub(s, base.F64_mul(base.F64_trunc(base.F64_mul(s, float64(2.3283064365386963e-10))), de)), s)
	if base.F64_lt(aq, float64(0)) != 0 {
		goto bI
	}
	df = aq
bJ:
	ba = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(df))
bH:
	bb = ba
	goto aa
bI:
	df = base.F64_add(aq, de)
	goto bJ
ae:
	if 9218868437227405311 < base.I64_reinterpret_f64(t)&9223372036854775807 {
		be = 0
		goto bK
	}
	dg = float64(4.294967296e+09)
	ar = base.F64_copysign(base.F64_sub(t, base.F64_mul(base.F64_trunc(base.F64_mul(t, float64(2.3283064365386963e-10))), dg)), t)
	if base.F64_lt(ar, float64(0)) != 0 {
		goto bL
	}
	dh = ar
bM:
	be = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dh))
bK:
	bf = be
	goto af
bL:
	dh = base.F64_add(ar, dg)
	goto bM
ai:
	if 9218868437227405311 < base.I64_reinterpret_f64(u)&9223372036854775807 {
		bh = 0
		goto bN
	}
	di = float64(4.294967296e+09)
	as = base.F64_copysign(base.F64_sub(u, base.F64_mul(base.F64_trunc(base.F64_mul(u, float64(2.3283064365386963e-10))), di)), u)
	if base.F64_lt(as, float64(0)) != 0 {
		goto bO
	}
	dj = as
bP:
	bh = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dj))
bN:
	bi = bh
	goto aj
bO:
	dj = base.F64_add(as, di)
	goto bP
x:
	fh = *(*int32)(unsafe.Add(a, uint32(b)+2824))
	if fh == 0 {
		goto ay
	}
	cj = 4680817262267990016
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = cj
	ck = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = ck
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = j2
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ck
	Fn671(m, b+4928, b+784, b+768, 2012170045)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = cl
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = j3
	if cl == 1 {
		bj = b + 2640
		goto bQ
	}
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = j5
	Fn782(m, b+4912, b+752)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	bj = b + 4912
bQ:
	v = *(*float64)(unsafe.Add(a, uint32(bj)))
	if base.F64_lt(base.F64_abs(v), float64(9.223372036854776e+18)) == 0 {
		goto bR
	}
	bl = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(v))
bS:
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = base.F64_convert_i32_s(bl | 256)
	cm = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = cm
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = j7
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cm
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = j8
	Fn727(m, b+4928, b+736, 88488, b+720, 1122552, 1)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = ka
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = e
	cn = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3552)))
	lx = *(*float64)(unsafe.Add(a, uint32(c)+3544))
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = lx
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = cn
	kb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = kd
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cn
	Fn150(m, b+4928, l1, b+704, b+688)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	ke = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = kf
	goto e
ak:
	if Z == 0 {
		goto e
	}
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = j0
	O = b + 800
	aa = *(*int64)(unsafe.Add(a, uint32(O)+8))
	if aa != 1 {
		goto bT
	}
	dm = *(*float64)(unsafe.Add(a, uint32(O)))
	dn = float64(0)
	C = base.F64_gt(dm, dn) | base.F64_lt(dm, dn)
o:
	if C == 0 {
		goto e
	}
	goto x
bT:
	at = *(*float64)(unsafe.Add(a, uint32(O)))
	if aa&-129 == 67 {
		fe = 0
		ff = *(*int32)(unsafe.Add(a, _consts[0]))
		fg = *(*int32)(unsafe.Add(a, uint32(ff+base.I32_trunc_sat_f64_u(at))))
		C = base.B2i32(fg != fe)
		goto o
	}
	if aa == 4 {
		C = base.F64_ne(at, float64(0))
		goto o
	}
	C = base.B2i32(base.I32_trunc_sat_f64_u(at) != 0)
	goto o
bR:
	if 9218868437227405311 < base.I64_reinterpret_f64(v)&9223372036854775807 {
		bk = 0
		goto bU
	}
	do = float64(4.294967296e+09)
	au = base.F64_copysign(base.F64_sub(v, base.F64_mul(base.F64_trunc(base.F64_mul(v, float64(2.3283064365386963e-10))), do)), v)
	if base.F64_lt(au, float64(0)) != 0 {
		goto bV
	}
	dp = au
bW:
	bk = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dp))
bU:
	bl = bk
	goto bS
bV:
	dp = base.F64_add(au, do)
	goto bW
y:
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = e
	cy = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3632)))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = cy
	lB = *(*float64)(unsafe.Add(a, uint32(c)+3624))
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = lB
	kV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = kX
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cy
	Fn150(m, b+4928, l1, b+336, b+320)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	kY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = k1
	Fn159(m, b+4928, l1, b+304, b+288)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	goto an
am:
	if cx == 0 {
		goto z
	}
	kT = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = kU
	P = b + 352
	ab = *(*int64)(unsafe.Add(a, uint32(P)+8))
	if ab != 1 {
		goto bX
	}
	ds = *(*float64)(unsafe.Add(a, uint32(P)))
	dt = float64(0)
	D = base.F64_gt(ds, dt) | base.F64_lt(ds, dt)
p:
	if D == 0 {
		goto z
	}
	goto y
bX:
	av = *(*float64)(unsafe.Add(a, uint32(P)))
	if ab&-129 == 67 {
		fx = 0
		fy = *(*int32)(unsafe.Add(a, _consts[0]))
		fz = *(*int32)(unsafe.Add(a, uint32(fy+base.I32_trunc_sat_f64_u(av))))
		D = base.B2i32(fz != fx)
		goto p
	}
	if ab == 4 {
		D = base.F64_ne(av, float64(0))
		goto p
	}
	D = base.B2i32(base.I32_trunc_sat_f64_u(av) != 0)
	goto p
B:
	lg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = lh
	goto f
ao:
	if cA == 0 {
		goto f
	}
	le = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = le
	lf = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = lf
	Q = b + 176
	ac = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	if ac != 1 {
		goto bY
	}
	dw = *(*float64)(unsafe.Add(a, uint32(Q)))
	dx = float64(0)
	E = base.F64_gt(dw, dx) | base.F64_lt(dw, dx)
q:
	if E == 0 {
		goto f
	}
	goto B
bY:
	aw = *(*float64)(unsafe.Add(a, uint32(Q)))
	if ac&-129 == 67 {
		fJ = 0
		fK = *(*int32)(unsafe.Add(a, _consts[0]))
		fL = *(*int32)(unsafe.Add(a, uint32(fK+base.I32_trunc_sat_f64_u(aw))))
		E = base.B2i32(fL != fJ)
		goto q
	}
	if ac == 4 {
		E = base.F64_ne(aw, float64(0))
		goto q
	}
	E = base.B2i32(base.I32_trunc_sat_f64_u(aw) != 0)
	goto q
}
func Fn357(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var fx, b, fy, fz, cl, fA, cm, cn, aU, W, fB, fC, fD, fE, X, fF int32
	var fG, Y, co, cp, cq, aV, cr, fH, cs, fI, aW, fJ, fK, ct, f, C int32
	var cu, Z, fL, fM, fN, fO, fP, fQ, aa, fR, fS, fT, fU, fV, fW, fX int32
	var aX, cv, aY, aZ, fY, a0, cw, cx, a1, ab, a2, a3, fZ, f0, f1, a4 int32
	var f2, f3, f4, f5, f6, a5, f7, f8, f9, ac, a6, ga, gb, gc, ad, gd int32
	var ge, gf, gg, gh, a7, gi, gj, gk, ae, cy, cz, cA, a8, gl, cB, cC int32
	var gm, gn, a9, ba, bb, cD, cE, cF, cG, bc, af, bd, gp, gq, gr, ag int32
	var be, gs, gt, gu, ah, cH, cI, cJ, bf, gv, bg, bh, gw, gx, gy, gz int32
	var gA, gB, D, cK, cL, cM, bi, gC, bj, bk, gD, gE, E, bl, gF, gG int32
	var gH, ai, cN, n, gI, gJ, gK, gL, gM, gN, gO, cO, cP, aj, gP, gQ int32
	var gR, cQ, ak, cR, cS, cT, gS, cU, al, gT, am, cV, gU, an, cW, F int32
	var cX, cY, G, bm, gV, bn, bo, gW, cZ, c0, c1, gX, c2, c3, gY, gZ int32
	var c4, c5, ao, d, c6, ap, g0, g1, c7, c8, c9, bp, aq, g2, g3, g4 int32
	var H, ar, da, g5, db, g6, bq, dc, dd, g7, g8, de, g9, df, o, ha int32
	var hb, hc, hd, he, dg, dh, as, hf, hg, hh, di, at, dj, dk, dl, hi int32
	var dm, au, hj, av, dn, hk, aw, do, I, dp, dq, J, br, hl, bs, bt int32
	var hm, dr, ds, dt, hn, du, dv, ho, hp, bu, hq, hr, hs, ax, ht, bv int32
	var hu, hv, hw, ay, hx, K, dw, az, hy, hz, hA, hB, hC, hD, aA, hE int32
	var hF, hG, hH, hI, hJ, hK, dx, dy, bw, bx, hL, by, aB, L, bz, hM int32
	var hN, hO, dz, hP, hQ, hR, hS, hT, bA, hU, hV, hW, aC, dA, dB, p int32
	var dC, bB, hX, hY, hZ, h0, h1, h2, h3, N, h4, dD, dE, q, dF, bC int32
	var h5, h6, h7, h8, h9, ia, ib, ic, dG, dH, aD, id, ie, ig, dI, aE int32
	var dJ, dK, dL, ih, dM, aF, ii, aG, dN, ij, aH, dO, O, dP, dQ, P int32
	var bD, ik, bE, bF, il, dR, dS, dT, im, dU, dV, in, io, dW, ip, iq int32
	var bG, bH, bI, ir, is, it, iu, iv int32
	var c, dX, iw, ix, bJ, iy, iz, dY, iA, iB, iC, dZ, iD, iE, d0, iF int64
	var iG, d1, d2, iH, iI, iJ, iK, d3, iL, d4, iM, iN, iO, iP, iQ, iR int64
	var r, d5, d6, iS, iT, iU, iV, iW, iX, d7, iY, iZ, bK, i0, i1, d8 int64
	var i2, i3, d9, i4, i5, bL, ea, eb, i6, i7, ec, i8, i9, ja, jb, jc int64
	var ed, ee, jd, je, jf, jg, jh, ji, jj, jk, ef, eg, jl, jm, jn, jo int64
	var jp, jq, jr, js, bM, jt, ju, jv, bN, jw, jx, eh, bO, jy, jz, jA int64
	var bP, Q, jB, jC, bQ, jD, jE, ei, ej, jF, jG, ek, jH, jI, jJ, jK int64
	var A, jL, jM, bR, jN, jO, bS, s, jP, bT, el, jQ, jR, bU, jS, jT int64
	var jU, jV, jW, jX, jY, jZ, j0, j1, j2, j3, j4, j5, j6, j7, em, j8 int64
	var j9, ka, kb, kc, kd, ke, kf, kg, kh, ki, kj, kk, kl, km, kn, ko int64
	var kp, kq, kr, ks, kt, ku, kv, kw, kx, ky, kz, kA, kB, kC, kD, kE int64
	var kF, en, eo, ep, eq, er, aI, es, i, et, kG, kH, kI, eu, t, kJ int64
	var kK, kL, kM, kN, kO, ev, ew, kP, ex, kQ, kR, kS, kT, kU, kV, kW int64
	var kX, kY, kZ, k0, k1, k2, ey, k3, k4, k5, k6, k7, k8, k9, la, lb int64
	var lc, ld, le, lf, lg, lh, li, lj, lk, ll, lm, ln, lo, ez, lp, lq int64
	var bV, lr, ls, bW, lt, lu, lv, bX, lw, lx, aJ, bY, eA, ly, lz, lA int64
	var lB, lC, lD, u, eB, eC, lE, lF, lG, lH, lI, lJ, eD, lK, lL, bZ int64
	var lM, lN, eE, v, lO, b0, eF, lP, lQ, b1, lR, lS, lT, lU, lV, lW int64
	var b2, lX, lY, lZ, l8, l9, ma, b3, mb, mc, md, me, mf, mg, mh, mi int64
	var mj, mk, w, ml, mm, mn, mo, mp, mq, mr, ms, mt, mu, mv, mw, mx int64
	var my, mz, mA, mB, mC, eG, eH, mD, eI, mE, mF, mG, eJ, mH, mI, mJ int64
	var mK, mL, mM, mN, mO, mP, mQ, mR, eK, mS, mT, mU, mV, mW, mX, mY int64
	var mZ, m0, m1, m2, m3, m4, m5, b4, m6, m7, m8, m9, na, nb, nc, nd int64
	var ne, nf, ng, nh, ni, nj, nk, nl, nm, nn, no, np, nq int64
	var nr, ns, eL, nt, nu, nv, nw, eM, eN, eO, eP, b5, nx, eQ, eR, eS float64
	var eT, b6, ny, eU, eV, eW, eX, b7, nz, eY, eZ, e0, e1, e2, b8, aK float64
	var e3, e4, b9, nA, ca, aL, e5, nB, e6, aM, e7, e8, e9, fa, cb, g float64
	var R, nC, fb, nD, cc, nE, nF, nG, x, nH, nI, aN, aO, j, fc, cd float64
	var fd, nJ, aP, h, e, B, nK, nL, nM, fe, nN, nO, y, nP, nQ, aQ float64
	var aR, k, ff, ce, fg, fh, fi, fj, fk, fl, cf, fm, fn, fo, fp, cg float64
	var nR, nS, nT, fq, fr, fs, ft, ch, S, nU, nV, fu, nW, ci, nX, T float64
	var nY, nZ, U, n0, n1, n2, z, V, n3, n4, aS, aT, l, fv, cj, fw float64
	var n5, n6, ck, n7, n8 float64
	_, _, _, _ = fN, fU, hA, hH
	fx = m.G0
	b = fx - 4320
	m.G0 = b
	if 33030144 <= uint32(b+2256) {
		goto W
	}
	fy = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(fy-(b+2256)) < 131073 {
		goto W
	}
	Fn474(m, b+2256)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
W:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = c
	cl = b + 2208
	fA = 2
	cm = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(cm<<1)+uint32(_consts[2]))))
	aU = cm * 12
	W = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[3])))
	fB = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[4])))
	if uint32(fB) <= uint32(W) {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[3]))) = W + cn
	fC = *(*int32)(unsafe.Add(a, _consts[5]))
	fD = 7
	*(*uint8)(unsafe.Add(a, uint32(fC+int32(uint32(W)>>4)))) = uint8(fD)
	X = W
aS:
	*(*int64)(unsafe.Add(a, uint32(cl)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(cl))) = base.F64_convert_i32_u(X)
	fF = 0
	fG = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = fG + X
	*(*uint16)(unsafe.Add(a, uint32(Y)+2)) = uint16(fA)
	*(*uint16)(unsafe.Add(a, uint32(Y))) = uint16(fF)
	*(*int64)(unsafe.Add(a, uint32(Y)+4)) = 65536
	co = X + 16
	cp = 2147483647
	if uint32(co) < uint32(cp) {
		goto aT
	}
	cq = cp
aU:
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = 7
	dX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = dX
	iw = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = ix
	bJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if bJ == dX {
		ao = 0
		goto n
	}
	nr = *(*float64)(unsafe.Add(a, uint32(l5)))
	aV = base.I32_trunc_sat_f64_u(nr)
	if bJ != 7 {
		goto aV
	}
	cr = 0
	if aV == cr {
		ao = cr
		goto n
	}
aV:
	iy = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = iz
	Fn2110(m, b+4304, b+1776, 73544, 1073160)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	dY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = dY
	iA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = iA
	if base.I32_wrap_i64(dY) == 0 {
		goto aW
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = 4607182418800017408
aX:
	iB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = iC
	Fn2110(m, b+2160, b+1760, 73544, 1073232)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+2168))
	if aW < 6 {
		goto o
	}
	nt = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	if base.B2i32(aW == 7)&base.B2i32(base.I32_trunc_sat_f64_u(nt) == 0) != 0 {
		goto o
	}
	if aW|128 == 195 {
		goto o
	}
	dZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = dZ
	iD = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = iE
	d0 = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = dZ
	Fn660(m, b+2144, b+1744, b+1728)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
aY:
	d1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = d1
	d2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = d1
	iH = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = iI
	Fn897(m, b+2192, b+1712, b+1696)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = iK
aZ:
	d3 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = d3
	iL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = iL
	ct = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	d4 = d3 & 4294967295
	if d4 != 7 {
		aa = ct
		goto p
	}
	nu = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	C = base.I32_trunc_sat_f64_u(nu)
	cu = f + C
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(cu)+6)))
	if Z == 0 {
		aa = C
		goto p
	}
	iM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = iN
	fL = Fn715(m, b+1680)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	if fL != 0 {
		aa = C
		goto p
	}
	fN = 0
	fO = *(*int32)(unsafe.Add(a, _consts[0]))
	fP = *(*int32)(unsafe.Add(a, _consts[39]))
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(fO+fP+Z*24)+22)))
	if fQ == 0 {
		goto a0
	}
	aa = C
p:
	iO = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = iP
	Fn857(m, b+4304, b+1664)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = iR
	nv = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	fS = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(nv))))
	aX = ct
	cv = aa
	aY = fS
	aZ = 65536
a1:
	fY = *(*int32)(unsafe.Add(a, _consts[40]))
	if aY == 0 {
		ao = aX
		goto n
	}
	a0 = f + aV
	cw = f + l1
	cx = base.I32_wrap_i64(bJ)
	a1 = aX
	ab = 0
	a2 = f
a2:
	if aZ != 65536 {
		goto a3
	}
	nw = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	a3 = f + base.I32_trunc_sat_f64_u(nw)
	fZ = *(*int32)(unsafe.Add(a, uint32(a3)))
	if uint32(fZ) <= uint32(ab) {
		goto q
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	if uint32(f0) <= uint32(ab) {
		goto q
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	r = *(*int64)(unsafe.Add(a, uint32(a2+f1)))
	if r == 0 {
		goto q
	}
	if 18444492273895866367 < uint64(r) {
		goto a4
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = r
r:
	iS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = iT
a5:
	f4 = int32(*(*uint16)(unsafe.Add(a, uint32(f+cv)+6)))
	if aZ == f4 {
		goto e
	}
	if d4 != 7 {
		goto a6
	}
	f5 = *(*int32)(unsafe.Add(a, _consts[40]))
	if f5 == fY {
		goto e
	}
a6:
	iU = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = iX
	Fn632(m, b+1936, b+1648, b+1632)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	if 1 < uint64(d7+-1) {
		goto a7
	}
	eM = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	eN = float64(0)
	if base.F64_gt(eM, eN)|base.F64_lt(eM, eN) == 1 {
		goto e
	}
b:
	c4 = a1 + 12
	c5 = ab + 1
	if aY != c5 {
		a1 = c4
		ab = c5
		a2 = a2 + 8
		goto a2
	}
	ao = c4
n:
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = 1
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	nJ = *(*float64)(unsafe.Add(a, uint32(l7)))
	c6 = base.I32_trunc_sat_f64_u(nJ)
	ap = d + c6
	g0 = *(*int32)(unsafe.Add(a, uint32(ap)))
	aP = base.F64_add(base.F64_convert_i32_u(g0), float64(-2))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = aP
	if base.F64_ne(aP, float64(1)) != 0 {
		goto a8
	}
	kA = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = kD
	Fn727(m, b+4304, b+656, 74728, b+640, 1053432, 1)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
X:
	ez = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(ez+-1) {
		goto a9
	}
	fi = *(*float64)(unsafe.Add(a, uint32(l4)))
	fj = float64(0)
	if base.F64_gt(fi, fj)|base.F64_lt(fi, fj) == 1 {
		goto Y
	}
d:
	nd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = nd
	ne = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ne
	nf = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = nf
	ng = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ng
	nh = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = nh
	ni = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ni
	Fn344(m, b+2208, l1, b+64, b+48, b+32)
	a = m.M
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	iq = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if iq == 0 {
		goto ba
	}
	nj = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = nj
	nk = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = nk
	nl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = nl
	nm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = nm
	bG = b + 16
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	if bH < 6 {
		goto Z
	}
	if bH&2147483519 == 67 {
		goto Z
	}
	n8 = *(*float64)(unsafe.Add(a, uint32(bG)))
	if base.B2i32(bH != 7)|base.B2i32(base.I32_trunc_sat_f64_u(n8) != 0) != 0 {
		bI = bG
		goto bb
	}
Z:
	bI = b
bb:
	nn = *(*int64)(unsafe.Add(a, uint32(bI)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = nn
	no = *(*int64)(unsafe.Add(a, uint32(bI)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = no
bc:
	m.G0 = b + 4320
	return
a:
	return
aR:
	fE = Fn2003(m, cn, 7)
	a = m.M
	X = fE
	goto aS
aT:
	cq = co
	goto aU
bd:
	Fn2001(m, 42, 72808)
	a = m.M
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
be:
	Fn2001(m, 42, 72808)
	a = m.M
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	Fn2001(m, 42, 72808)
	a = m.M
	it = m.ExcPending
	if it != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	Fn2001(m, 42, 72808)
	a = m.M
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = 2
	ns = *(*float64)(unsafe.Add(a, uint32(b)+2208))
	cs = base.I32_trunc_sat_f64_u(ns)
	if cs != 0 {
		goto bh
	}
	eL = float64(0)
bi:
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = eL
	if cs == 0 {
		goto aZ
	}
	goto aX
bh:
	eL = float64(1)
	goto bi
o:
	iF = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = iG
	goto aY
a0:
	fT = int32(*(*uint16)(unsafe.Add(a, uint32(cu))))
	fU = 0
	fV = *(*int32)(unsafe.Add(a, _consts[0]))
	fW = *(*int32)(unsafe.Add(a, _consts[39]))
	fX = *(*int32)(unsafe.Add(a, uint32(fV+fW+Z*24)+8))
	aX = fX + 8
	cv = C
	aY = fT
	aZ = Z
	goto a1
q:
	d6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d6
	goto r
a3:
	a4 = f + a1
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(a4+8))))
	if f2&4 == 0 {
		goto b
	}
	d5 = int64(*(*uint8)(unsafe.Add(a, uint32(a4+9))))
	if d5 == 5 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = d5
	f3 = *(*int32)(unsafe.Add(a, uint32(a4+4)))
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = base.F64_convert_i32_u(f3)
	goto a5
a4:
	if r&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto r
e:
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = i1
	d8 = int64(*(*uint8)(unsafe.Add(a, uint32(cw)+288)))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = d8
	nx = *(*float64)(unsafe.Add(a, uint32(cw)+280))
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = nx
	if d8 != 6 {
		goto bj
	}
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = i3
	Fn581(m, b+1920, b+1520)
	a = m.M
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	if 1 < uint64(d9+-1) {
		goto bk
	}
	eQ = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	eR = float64(0)
	if base.F64_gt(eQ, eR)|base.F64_lt(eQ, eR) == 1 {
		goto aa
	}
ab:
	ef = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ef
	jl = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	jm = *(*int64)(unsafe.Add(a, uint32(l5)))
	jn = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = jo
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = jm
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = jl
	Fn1300(m, b+4304, b+1408, b+1392, b+1376)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	jp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = jq
bl:
	jr = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = js
bm:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = bM
	jt = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = jt
	if 1 < uint64(bM+-1) {
		goto bn
	}
	eU = *(*float64)(unsafe.Add(a, uint32(b)+2096))
	eV = float64(0)
	if base.F64_gt(eU, eV)|base.F64_lt(eU, eV) == 1 {
		goto ac
	}
s:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = bO
	jy = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = jy
	if 1 < uint64(bO+-1) {
		goto bo
	}
	eZ = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	e0 = float64(0)
	if base.F64_gt(eZ, e0)|base.F64_lt(eZ, e0) != 1 {
		goto t
	}
bp:
	jD = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = jE
	cH = b + 1312
	cI = 74696
	cJ = 6
	ei = *(*int64)(unsafe.Add(a, uint32(cH)+8))
	if ei&-129 == 67 {
		goto bq
	}
	D = 0
f:
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = 2
	if D != 0 {
		goto br
	}
	ca = float64(1)
bs:
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = ca
	ej = 2
	aL = ca
bt:
	e5 = float64(0)
	if base.F64_gt(aL, e5)|base.F64_lt(aL, e5) != 1 {
		A = ej
		aM = aL
		goto u
	}
bu:
	jF = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = jG
	cK = b + 1280
	cL = 74712
	cM = 8
	ek = *(*int64)(unsafe.Add(a, uint32(cK)+8))
	if ek&-129 == 67 {
		goto bv
	}
	E = 0
g:
	if E != 0 {
		goto bw
	}
	e6 = float64(1)
bx:
	A = 2
	aM = e6
u:
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = A
	if 1 < uint64(A+-1) {
		goto by
	}
	e7 = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	e8 = float64(0)
	if base.F64_gt(e7, e8)|base.F64_lt(e7, e8) == 1 {
		goto ad
	}
	goto b
a7:
	if d7 == 0 {
		goto b
	}
	iY = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = iZ
	a5 = b + 1616
	bK = *(*int64)(unsafe.Add(a, uint32(a5)+8))
	if bK != 1 {
		goto bz
	}
	eO = *(*float64)(unsafe.Add(a, uint32(a5)))
	eP = float64(0)
	ac = base.F64_gt(eO, eP) | base.F64_lt(eO, eP)
v:
	if ac == 0 {
		goto b
	}
	goto e
bz:
	b5 = *(*float64)(unsafe.Add(a, uint32(a5)))
	if bK&-129 == 67 {
		f7 = 0
		f8 = *(*int32)(unsafe.Add(a, _consts[0]))
		f9 = *(*int32)(unsafe.Add(a, uint32(f8+base.I32_trunc_sat_f64_u(b5))))
		ac = base.B2i32(f9 != f7)
		goto v
	}
	if bK == 4 {
		ac = base.F64_ne(b5, float64(0))
		goto v
	}
	ac = base.B2i32(base.I32_trunc_sat_f64_u(b5) != 0)
	goto v
bj:
	ed = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ed
	Fn2110(m, b+2032, b+1600, 72288, 1251936)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	jd = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	ji = *(*int64)(unsafe.Add(a, uint32(l5)))
	jj = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = jk
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = ji
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = jh
	Fn1307(m, b+2096, b+1584, b+1568, b+1552, b+1536)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	goto bm
aa:
	ea = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = ea
	Fn2110(m, b+4304, b+1488, 72288, 1073304)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	ny = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = ny
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = i7
	ec = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ec
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = jc
	Fn1307(m, b+2080, b+1472, b+1456, b+1440, b+1424)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	goto bl
bk:
	if d9 == 0 {
		goto ab
	}
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = i5
	a6 = b + 1504
	bL = *(*int64)(unsafe.Add(a, uint32(a6)+8))
	if bL != 1 {
		goto bA
	}
	eS = *(*float64)(unsafe.Add(a, uint32(a6)))
	eT = float64(0)
	ad = base.F64_gt(eS, eT) | base.F64_lt(eS, eT)
w:
	if ad == 0 {
		goto ab
	}
	goto aa
bA:
	b6 = *(*float64)(unsafe.Add(a, uint32(a6)))
	if bL&-129 == 67 {
		ga = 0
		gb = *(*int32)(unsafe.Add(a, _consts[0]))
		gc = *(*int32)(unsafe.Add(a, uint32(gb+base.I32_trunc_sat_f64_u(b6))))
		ad = base.B2i32(gc != ga)
		goto w
	}
	if bL == 4 {
		ad = base.F64_ne(b6, float64(0))
		goto w
	}
	ad = base.B2i32(base.I32_trunc_sat_f64_u(b6) != 0)
	goto w
ac:
	jw = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = jx
	cy = b + 1344
	cz = 73544
	cA = 3
	eh = *(*int64)(unsafe.Add(a, uint32(cy)+8))
	if eh&-129 == 67 {
		goto bB
	}
	af = 0
x:
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = 2
	if af != 0 {
		goto bC
	}
	eY = float64(1)
bD:
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = eY
	goto s
bn:
	if bM == 0 {
		goto s
	}
	ju = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = jv
	a7 = b + 1360
	bN = *(*int64)(unsafe.Add(a, uint32(a7)+8))
	if bN != 1 {
		goto bE
	}
	eW = *(*float64)(unsafe.Add(a, uint32(a7)))
	eX = float64(0)
	ae = base.F64_gt(eW, eX) | base.F64_lt(eW, eX)
y:
	if ae == 0 {
		goto s
	}
	goto ac
bE:
	b7 = *(*float64)(unsafe.Add(a, uint32(a7)))
	if bN&-129 == 67 {
		gi = 0
		gj = *(*int32)(unsafe.Add(a, _consts[0]))
		gk = *(*int32)(unsafe.Add(a, uint32(gj+base.I32_trunc_sat_f64_u(b7))))
		ae = base.B2i32(gk != gi)
		goto y
	}
	if bN == 4 {
		ae = base.F64_ne(b7, float64(0))
		goto y
	}
	ae = base.B2i32(base.I32_trunc_sat_f64_u(b7) != 0)
	goto y
bB:
	nz = *(*float64)(unsafe.Add(a, uint32(cy)))
	a8 = base.I32_trunc_sat_f64_u(nz)
	if cz == a8 {
		af = 1
		goto x
	}
	gl = 0
	cB = *(*int32)(unsafe.Add(a, _consts[0]))
	cC = cB + a8
	gm = *(*int32)(unsafe.Add(a, uint32(cC)))
	if gm != cA {
		bc = gl
		goto z
	}
	if eh == 195 {
		goto bF
	}
	gn = Fn2091(m, cz, a8, cA)
	a = m.M
	af = gn
	goto x
z:
	af = bc
	goto x
bF:
	a9 = cC + 4
	ba = cB + 73548
	bb = 2
bG:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	cF = base.B2i32(cD == cE)
	if cD != cE {
		bc = cF
		goto z
	}
	cG = 1
	if bb != 0 {
		a9 = a9 + cG
		ba = ba + cG
		bb = bb + -1
		goto bG
	}
	bc = cF
	goto z
bC:
	eY = float64(0)
	goto bD
t:
	aK = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	Q = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = Q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = aK
	if uint64(Q+-1) < 2 {
		ej = Q
		aL = aK
		goto bt
	}
	if Q != 0 {
		goto bH
	}
	A = 0
	aM = aK
	goto u
bo:
	if bO == 0 {
		goto t
	}
	jz = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = jA
	bd = b + 1328
	bP = *(*int64)(unsafe.Add(a, uint32(bd)+8))
	if bP != 1 {
		goto bI
	}
	e1 = *(*float64)(unsafe.Add(a, uint32(bd)))
	e2 = float64(0)
	ag = base.F64_gt(e1, e2) | base.F64_lt(e1, e2)
A:
	if ag != 0 {
		goto bp
	}
	goto t
bI:
	b8 = *(*float64)(unsafe.Add(a, uint32(bd)))
	if bP&-129 == 67 {
		gp = 0
		gq = *(*int32)(unsafe.Add(a, _consts[0]))
		gr = *(*int32)(unsafe.Add(a, uint32(gq+base.I32_trunc_sat_f64_u(b8))))
		ag = base.B2i32(gr != gp)
		goto A
	}
	if bP == 4 {
		ag = base.F64_ne(b8, float64(0))
		goto A
	}
	ag = base.B2i32(base.I32_trunc_sat_f64_u(b8) != 0)
	goto A
bH:
	jB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = jC
	be = b + 1296
	bQ = *(*int64)(unsafe.Add(a, uint32(be)+8))
	if bQ != 1 {
		goto bJ
	}
	e3 = *(*float64)(unsafe.Add(a, uint32(be)))
	e4 = float64(0)
	ah = base.F64_gt(e3, e4) | base.F64_lt(e3, e4)
B:
	if ah == 0 {
		A = Q
		aM = aK
		goto u
	}
	goto bu
bJ:
	b9 = *(*float64)(unsafe.Add(a, uint32(be)))
	if bQ&-129 == 67 {
		gs = 0
		gt = *(*int32)(unsafe.Add(a, _consts[0]))
		gu = *(*int32)(unsafe.Add(a, uint32(gt+base.I32_trunc_sat_f64_u(b9))))
		ah = base.B2i32(gu != gs)
		goto B
	}
	if bQ == 4 {
		ah = base.F64_ne(b9, float64(0))
		goto B
	}
	ah = base.B2i32(base.I32_trunc_sat_f64_u(b9) != 0)
	goto B
bq:
	nA = *(*float64)(unsafe.Add(a, uint32(cH)))
	bf = base.I32_trunc_sat_f64_u(nA)
	if cI == bf {
		D = 1
		goto f
	}
	gv = 0
	bg = *(*int32)(unsafe.Add(a, _consts[0]))
	bh = bg + bf
	gw = *(*int32)(unsafe.Add(a, uint32(bh)))
	if gw != cJ {
		goto bK
	}
	if ei == 195 {
		goto bL
	}
	gx = Fn2091(m, cI, bf, cJ)
	a = m.M
	D = gx
	goto f
bK:
	D = gv
	goto f
bL:
	gy = *(*int32)(unsafe.Add(a, uint32(bh+4)))
	gz = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[41])))
	gA = *(*int32)(unsafe.Add(a, uint32(bh+6)))
	gB = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[42])))
	D = base.B2i32(gy == gz) & base.B2i32(gA == gB)
	goto f
br:
	ca = float64(0)
	goto bs
bv:
	nB = *(*float64)(unsafe.Add(a, uint32(cK)))
	bi = base.I32_trunc_sat_f64_u(nB)
	if cL == bi {
		E = 1
		goto g
	}
	gC = 0
	bj = *(*int32)(unsafe.Add(a, _consts[0]))
	bk = bj + bi
	gD = *(*int32)(unsafe.Add(a, uint32(bk)))
	if gD != cM {
		goto bM
	}
	if ek == 195 {
		goto bN
	}
	gE = Fn2091(m, cL, bi, cM)
	a = m.M
	E = gE
	goto g
bM:
	E = gC
	goto g
bN:
	jH = *(*int64)(unsafe.Add(a, uint32(bk+4)))
	jI = *(*int64)(unsafe.Add(a, uint32(bj)+uint32(_consts[43])))
	jJ = *(*int64)(unsafe.Add(a, uint32(bk+4)))
	jK = *(*int64)(unsafe.Add(a, uint32(bj)+uint32(_consts[43])))
	E = base.B2i32(jH == jI) & base.B2i32(jJ == jK)
	goto g
bw:
	e6 = float64(0)
	goto bx
ad:
	jN = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = jO
	bS = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	g = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	if cx != 72 {
		goto bO
	}
	if bS != 1 {
		goto C
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	if base.F64_gt(R, float64(-1)) == 0 {
		goto ae
	}
	if base.F64_lt(R, float64(4.294967296e+09)) == 0 {
		goto ae
	}
	n = base.I32_trunc_sat_f64_u(R)
bP:
	if 2147483646 < uint32(n) {
		goto af
	}
	if base.F64_ne(R, base.F64_convert_i32_u(n)) != 0 {
		goto af
	}
	gI = *(*int32)(unsafe.Add(a, uint32(a0)))
	if uint32(gI) <= uint32(n) {
		goto h
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	if uint32(gJ) <= uint32(n) {
		goto h
	}
	gK = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	s = *(*int64)(unsafe.Add(a, uint32(f+gK+n<<3)))
	if s == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(s) {
		goto bQ
	}
	bU = 1
	cc = base.F64_reinterpret_i64(s)
ag:
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bU
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = cc
D:
	em = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2040)))
	if base.I32_wrap_i64(bS) != 1 {
		goto bR
	}
	cO = base.I32_wrap_i64(em)
	switch cO + -72 {
	case 0:
		goto bS
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto bT
	case 9:
		goto bU
	default:
	}
	if cO == 0 {
		goto bd
	}
bT:
	ko = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = kt
	Fn659(m, b+4304, b+992, b+976, b+960)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	goto b
by:
	if A == 0 {
		goto b
	}
	jL = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = jM
	bl = b + 1264
	bR = *(*int64)(unsafe.Add(a, uint32(bl)+8))
	if bR != 1 {
		goto bV
	}
	e9 = *(*float64)(unsafe.Add(a, uint32(bl)))
	fa = float64(0)
	ai = base.F64_gt(e9, fa) | base.F64_lt(e9, fa)
E:
	if ai == 0 {
		goto b
	}
	goto ad
bV:
	cb = *(*float64)(unsafe.Add(a, uint32(bl)))
	if bR&-129 == 67 {
		gF = 0
		gG = *(*int32)(unsafe.Add(a, _consts[0]))
		gH = *(*int32)(unsafe.Add(a, uint32(gG+base.I32_trunc_sat_f64_u(cb))))
		ai = base.B2i32(gH != gF)
		goto E
	}
	if bR == 4 {
		ai = base.F64_ne(cb, float64(0))
		goto E
	}
	ai = base.B2i32(base.I32_trunc_sat_f64_u(cb) != 0)
	goto E
C:
	j2 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = j5
	Fn1301(m, b+4304, b+1216, b+1200)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = j7
	goto D
bO:
	if cx&-129 != 67 {
		goto C
	}
	if bS != 1 {
		goto C
	}
	jW = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = jZ
	Fn697(m, b+4304, b+1248, b+1232)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = j1
	goto D
ae:
	if base.F64_gt(R, float64(0)) != 0 {
		goto bW
	}
	cN = 0
bX:
	n = cN
	goto bP
bW:
	cN = -1
	goto bX
af:
	jS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = jV
	Fn1301(m, b+2016, b+1184, b+1168)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	goto D
h:
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = base.F64_convert_i32_u(aV)
	el = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = el
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = el
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = jQ
	Fn1095(m, b+4304, b+1152, n)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	jR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	nD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	bU = jR
	cc = nD
	goto ag
bQ:
	if s&4398046511104 == 0 {
		goto bY
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
	jP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	nC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	bT = jP
	fb = nC
bZ:
	if base.I32_wrap_i64(bT) != 0 {
		bU = bT
		cc = fb
		goto ag
	}
	goto h
bY:
	bT = int64(uint64(s)>>43) & 255
	fb = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto bZ
bR:
	if em == 0 {
		goto bg
	}
	ku = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = kz
	Fn659(m, b+4304, b+1136, b+1120, b+1104)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	goto b
bU:
	kg = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	if kg != 1 {
		goto b0
	}
	nF = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	x = nF
b1:
	if base.F64_gt(g, float64(-1)) == 0 {
		goto ah
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto ah
	}
	ak = base.I32_trunc_sat_f64_u(g)
b2:
	if base.F64_ne(g, base.F64_convert_i32_u(ak)) != 0 {
		goto b
	}
	nH = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	cR = f + base.I32_trunc_sat_f64_u(nH)
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	if cS != -1 {
		c1 = cS
		goto b3
	}
	kl = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = km
	cT = b + 1072
	gS = 0
	cU = *(*int32)(unsafe.Add(a, _consts[0]))
	nI = *(*float64)(unsafe.Add(a, uint32(cT)))
	al = cU + base.I32_trunc_sat_f64_u(nI)
	gT = *(*int32)(unsafe.Add(a, uint32(al)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al)+8))
	cV = gT - am + cU
	gU = *(*int32)(unsafe.Add(a, uint32(cV)))
	if gU&2147483647 == 2147483646 {
		cZ = gS
		goto ai
	}
	aN = float64(0)
	an = *(*int32)(unsafe.Add(a, uint32(cV+-4)))
	if an < 0 {
		j = aN
		goto i
	}
	cW = *(*int32)(unsafe.Add(a, uint32(al)))
	if -1 < cW {
		bo = cW
		goto aj
	}
	kn = *(*int64)(unsafe.Add(a, uint32(cT)+8))
	F = base.I32_wrap_i64(kn)
	if 83 <= F {
		goto b4
	}
	G = 1
F:
	bm = *(*int32)(unsafe.Add(a, uint32(al)+12))
	if -1 < bm {
		goto b5
	}
	if an < am {
		j = aN
		goto i
	}
	aO = base.F64_floor(base.F64_div(base.F64_convert_i32_s(an-am), base.F64_convert_i32_u(G)))
	if base.F64_gt(aO, float64(-2.147483649e+09)) == 0 {
		goto ak
	}
	if base.F64_lt(aO, float64(2.147483648e+09)) == 0 {
		goto ak
	}
	bn = base.I32_trunc_sat_f64_s(aO)
b6:
	if bn < 0 {
		j = aN
		goto i
	}
	bo = bn
aj:
	j = base.F64_convert_i32_u(bo)
i:
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto al
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto al
	}
	c0 = base.I32_trunc_sat_f64_s(j)
b7:
	c1 = c0
b3:
	if uint32(c1) <= uint32(ak) {
		goto b
	}
	gX = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	if base.F64_lt(base.F64_abs(x), float64(9.223372036854776e+18)) == 0 {
		goto b8
	}
	c3 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(x))
b9:
	*(*uint8)(unsafe.Add(a, uint32(f+gX+ak)+4)) = uint8(c3)
	goto b
bS:
	nE = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	if base.F64_gt(g, float64(-1)) == 0 {
		goto am
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto am
	}
	aj = base.I32_trunc_sat_f64_u(g)
ca:
	if 2147483646 < uint32(aj) {
		goto an
	}
	if base.F64_ne(g, base.F64_convert_i32_u(aj)) != 0 {
		goto an
	}
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = j9
	Fn2077(m, base.I32_trunc_sat_f64_u(nE), aj, b+1008)
	a = m.M
	goto b
am:
	if base.F64_gt(g, float64(0)) != 0 {
		goto cb
	}
	cP = 0
cc:
	aj = cP
	goto ca
cb:
	cP = -1
	goto cc
an:
	ka = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = kf
	Fn659(m, b+4304, b+1056, b+1040, b+1024)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	goto b
b0:
	gQ = *(*int32)(unsafe.Add(a, uint32(b)+2024))
	if gQ != 1 {
		goto cd
	}
	kh = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ki
ce:
	nG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	x = nG
	goto b1
cd:
	kj = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = kk
	Fn749(m, b+4304, b+1088)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	goto ce
ah:
	if base.F64_gt(g, float64(0)) != 0 {
		goto cf
	}
	cQ = 0
cg:
	ak = cQ
	goto b2
cf:
	cQ = -1
	goto cg
ai:
	c0 = cZ
	goto b7
b4:
	if !(85 <= uint32(F)) {
		G = 2
		goto F
	}
	if !(87 <= uint32(F)) {
		G = 4
		goto F
	}
	if F == 90 {
		goto ch
	}
	cX = 8
ci:
	if F == 89 {
		goto cj
	}
	cY = cX
ck:
	G = cY
	goto F
ch:
	cX = 4
	goto ci
cj:
	cY = 2
	goto ck
ak:
	gV = Fn1990(m, aO)
	a = m.M
	bn = gV
	goto b6
b5:
	if bm*G+am <= an {
		bo = bm
		goto aj
	}
	j = aN
	goto i
al:
	gW = Fn1990(m, j)
	a = m.M
	cZ = gW
	goto ai
b8:
	if 9218868437227405311 < base.I64_reinterpret_f64(x)&9223372036854775807 {
		c2 = 0
		goto cl
	}
	fc = float64(4.294967296e+09)
	cd = base.F64_copysign(base.F64_sub(x, base.F64_mul(base.F64_trunc(base.F64_mul(x, float64(2.3283064365386963e-10))), fc)), x)
	if base.F64_lt(cd, float64(0)) != 0 {
		goto cm
	}
	fd = cd
cn:
	c2 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fd))
cl:
	c3 = c2
	goto b9
cm:
	fd = base.F64_add(cd, fc)
	goto cn
a8:
	if base.F64_gt(aP, float64(1)) == 0 {
		goto X
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	c8 = 72
	c9 = int32(*(*uint16)(unsafe.Add(a, uint32(c7<<1)+uint32(_consts[2]))))
	bp = c7 * 12
	aq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[3])))
	g2 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[4])))
	if uint32(g2) <= uint32(aq) {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[3]))) = aq + c9
	g3 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(g3+int32(uint32(aq)>>4)))) = uint8(c8)
	H = aq
cp:
	ar = d + H
	*(*int64)(unsafe.Add(a, uint32(ar)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = H + 16
	*(*int32)(unsafe.Add(a, uint32(ar))) = 0
	kE = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = kF
	da = b + 944
	h = *(*float64)(unsafe.Add(a, uint32(da)))
	en = *(*int64)(unsafe.Add(a, uint32(da)+8))
	eo = en + -1
	if 3 < uint64(eo) {
		goto G
	}
	switch base.I32_wrap_i64(eo) {
	default:
	case 1, 2:
		goto G
	case 3:
		goto cq
	}
	ep = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(ep) {
		goto cr
	}
	eq = ep
cs:
	aI = eq
ao:
	g7 = 0
	g8 = *(*int32)(unsafe.Add(a, _consts[0]))
	de = g8 + H
	*(*int32)(unsafe.Add(a, uint32(de))) = 1
	if aI == 0 {
		goto ct
	}
	es = aI
cu:
	*(*int64)(unsafe.Add(a, uint32(de+g7)+16)) = es
	*(*int32)(unsafe.Add(a, uint32(ar))) = 1
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = base.F64_convert_i32_u(H)
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = i
	et = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = et
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = et
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = i
	kG = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = kG
	Fn565(m, b+1984, b+928, b+912, b+896)
	a = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	e = float64(0)
cv:
	kH = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = kI
	eu = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = eu
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = e
	B = base.F64_add(e, float64(2))
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = B
	if base.F64_gt(B, float64(-1)) == 0 {
		goto ap
	}
	if base.F64_lt(B, float64(4.294967296e+09)) == 0 {
		goto ap
	}
	o = base.I32_trunc_sat_f64_u(B)
cw:
	if 2147483646 < uint32(o) {
		goto aq
	}
	if base.F64_ne(B, base.F64_convert_i32_u(o)) != 0 {
		goto aq
	}
	ha = *(*int32)(unsafe.Add(a, uint32(ap)))
	if uint32(ha) <= uint32(o) {
		goto H
	}
	hb = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if uint32(hb) <= uint32(o) {
		goto H
	}
	hc = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	t = *(*int64)(unsafe.Add(a, uint32(d+hc+o<<3)))
	if t == 0 {
		goto H
	}
	if 18444492273895866367 < uint64(t) {
		goto cx
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = t
I:
	ew = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = ew
	kP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = kP
	if base.I32_wrap_i64(ew) != 0 {
		goto cy
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = base.F64_convert_i32_u(c6)
	ex = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ex
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ex
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = kQ
	Fn1095(m, b+2128, b+848, o)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
cy:
	kR = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = kS
cz:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+2216))
	switch dg + -72 {
	case 0:
		goto cA
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto cB
	case 9:
		goto cC
	default:
	}
	if dg == 0 {
		goto be
	}
cB:
	ld = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ld
	le = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = le
	lf = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = lf
	lg = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = lh
	li = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = li
	Fn659(m, b+4304, b+736, b+720, b+704)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	lj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = lk
ar:
	fh = base.F64_add(e, float64(1))
	if base.F64_lt(fh, aP) != 0 {
		e = fh
		goto cv
	}
	ll = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ll
	lm = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = lm
	ln = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ln
	lo = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = lo
	Fn727(m, b+4304, b+688, 74728, b+672, 1053504, 1)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	goto X
co:
	g4 = Fn2003(m, c9, c8)
	a = m.M
	H = g4
	goto cp
G:
	aI = en<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto ao
cq:
	if base.F64_ge(h, float64(0)) == 0 {
		goto cD
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto G
	}
cD:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto as
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto as
	}
	dd = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
cE:
	aI = base.I64_extend_i32_u(dd) | -2212217395085312
	goto ao
cr:
	eq = 9221120237041090560
	goto cs
as:
	g5 = 0
	db = Fn1981(m, g5, 4)
	a = m.M
	g6 = *(*int32)(unsafe.Add(a, _consts[0]))
	bq = db + g6
	er = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(bq)+8)) = er
	*(*int32)(unsafe.Add(a, uint32(bq))) = base.F64_lt(h, float64(0))
	if uint64(er) < 4294967296 {
		goto cF
	}
	dc = 2
cG:
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = dc
	dd = db
	goto cE
cF:
	dc = 1
	goto cG
ct:
	es = -2243003720663040
	goto cu
ap:
	if base.F64_gt(B, float64(0)) != 0 {
		goto cH
	}
	df = 0
cI:
	o = df
	goto cw
cH:
	df = -1
	goto cI
H:
	ev = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ev
	goto I
aq:
	kJ = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = kM
	Fn656(m, b+4304, b+880, b+864)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	kN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = kN
	kO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = kO
	goto cz
cx:
	if t&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto I
cC:
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	if k3 != 1 {
		goto cJ
	}
	nN = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	y = nN
cK:
	if base.F64_gt(e, float64(-1)) == 0 {
		goto at
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto at
	}
	at = base.I32_trunc_sat_f64_u(e)
cL:
	if base.F64_ne(e, base.F64_convert_i32_u(at)) != 0 {
		goto au
	}
	nP = *(*float64)(unsafe.Add(a, uint32(b)+2208))
	dj = d + base.I32_trunc_sat_f64_u(nP)
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	if dk != -1 {
		dt = dk
		goto cM
	}
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = k8
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = k9
	dl = b + 816
	hi = 0
	dm = *(*int32)(unsafe.Add(a, _consts[0]))
	nQ = *(*float64)(unsafe.Add(a, uint32(dl)))
	au = dm + base.I32_trunc_sat_f64_u(nQ)
	hj = *(*int32)(unsafe.Add(a, uint32(au)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)+8))
	dn = hj - av + dm
	hk = *(*int32)(unsafe.Add(a, uint32(dn)))
	if hk&2147483647 == 2147483646 {
		dr = hi
		goto av
	}
	aQ = float64(0)
	aw = *(*int32)(unsafe.Add(a, uint32(dn+-4)))
	if aw < 0 {
		k = aQ
		goto j
	}
	do = *(*int32)(unsafe.Add(a, uint32(au)))
	if -1 < do {
		bt = do
		goto aw
	}
	la = *(*int64)(unsafe.Add(a, uint32(dl)+8))
	I = base.I32_wrap_i64(la)
	if 83 <= I {
		goto cN
	}
	J = 1
J:
	br = *(*int32)(unsafe.Add(a, uint32(au)+12))
	if -1 < br {
		goto cO
	}
	if aw < av {
		k = aQ
		goto j
	}
	aR = base.F64_floor(base.F64_div(base.F64_convert_i32_s(aw-av), base.F64_convert_i32_u(J)))
	if base.F64_gt(aR, float64(-2.147483649e+09)) == 0 {
		goto ax
	}
	if base.F64_lt(aR, float64(2.147483648e+09)) == 0 {
		goto ax
	}
	bs = base.I32_trunc_sat_f64_s(aR)
cP:
	if bs < 0 {
		k = aQ
		goto j
	}
	bt = bs
aw:
	k = base.F64_convert_i32_u(bt)
j:
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto ay
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto ay
	}
	ds = base.I32_trunc_sat_f64_s(k)
cQ:
	dt = ds
cM:
	if uint32(dt) <= uint32(at) {
		goto au
	}
	hn = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	if base.F64_lt(base.F64_abs(y), float64(9.223372036854776e+18)) == 0 {
		goto cR
	}
	dv = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(y))
cS:
	*(*uint8)(unsafe.Add(a, uint32(d+hn+at)+4)) = uint8(dv)
au:
	lb = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = lc
	goto ar
cA:
	nK = *(*float64)(unsafe.Add(a, uint32(b)+2208))
	if base.F64_gt(e, float64(-1)) == 0 {
		goto az
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto az
	}
	as = base.I32_trunc_sat_f64_u(e)
cT:
	if 2147483646 < uint32(as) {
		goto aA
	}
	if base.F64_ne(e, base.F64_convert_i32_u(as)) != 0 {
		goto aA
	}
	kT = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = kU
	Fn2077(m, base.I32_trunc_sat_f64_u(nK), as, b+752)
	a = m.M
	kV = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	nL = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	ey = kV
	fe = nL
cU:
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = ey
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = fe
	goto ar
az:
	if base.F64_gt(e, float64(0)) != 0 {
		goto cV
	}
	dh = 0
cW:
	as = dh
	goto cT
cV:
	dh = -1
	goto cW
aA:
	kW = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = kX
	kY = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = k1
	Fn659(m, b+4304, b+800, b+784, b+768)
	a = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	nM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	ey = k2
	fe = nM
	goto cU
cJ:
	hg = *(*int32)(unsafe.Add(a, uint32(b)+2152))
	if hg != 1 {
		goto cX
	}
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = k4
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = k5
cY:
	nO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	y = nO
	goto cK
cX:
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = k6
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = k7
	Fn749(m, b+4304, b+832)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	goto cY
at:
	if base.F64_gt(e, float64(0)) != 0 {
		goto cZ
	}
	di = 0
c0:
	at = di
	goto cL
cZ:
	di = -1
	goto c0
av:
	ds = dr
	goto cQ
cN:
	if !(85 <= uint32(I)) {
		J = 2
		goto J
	}
	if !(87 <= uint32(I)) {
		J = 4
		goto J
	}
	if I == 90 {
		goto c1
	}
	dp = 8
c2:
	if I == 89 {
		goto c3
	}
	dq = dp
c4:
	J = dq
	goto J
c1:
	dp = 4
	goto c2
c3:
	dq = 2
	goto c4
ax:
	hl = Fn1990(m, aR)
	a = m.M
	bs = hl
	goto cP
cO:
	if br*J+av <= aw {
		bt = br
		goto aw
	}
	k = aQ
	goto j
ay:
	hm = Fn1990(m, k)
	a = m.M
	dr = hm
	goto av
cR:
	if 9218868437227405311 < base.I64_reinterpret_f64(y)&9223372036854775807 {
		du = 0
		goto c5
	}
	ff = float64(4.294967296e+09)
	ce = base.F64_copysign(base.F64_sub(y, base.F64_mul(base.F64_trunc(base.F64_mul(y, float64(2.3283064365386963e-10))), ff)), y)
	if base.F64_lt(ce, float64(0)) != 0 {
		goto c6
	}
	fg = ce
c7:
	du = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fg))
c5:
	dv = du
	goto cS
c6:
	fg = base.F64_add(ce, ff)
	goto c7
c8:
	Fn2001(m, 42, 72808)
	a = m.M
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	lr = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = lr
	ls = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ls
	Fn2110(m, b+4304, b+608, 75000, 1073376)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = bW
	lt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = lt
	if 1 < uint64(bW+-1) {
		goto c9
	}
	fm = *(*float64)(unsafe.Add(a, uint32(b)+2208))
	fn = float64(0)
	if base.F64_gt(fm, fn)|base.F64_lt(fm, fn) == 1 {
		goto aB
	}
	goto d
a9:
	if ez == 0 {
		goto d
	}
	lp = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = lp
	lq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = lq
	bu = b + 624
	bV = *(*int64)(unsafe.Add(a, uint32(bu)+8))
	if bV != 1 {
		goto da
	}
	fk = *(*float64)(unsafe.Add(a, uint32(bu)))
	fl = float64(0)
	ax = base.F64_gt(fk, fl) | base.F64_lt(fk, fl)
K:
	if ax == 0 {
		goto d
	}
	goto Y
da:
	cf = *(*float64)(unsafe.Add(a, uint32(bu)))
	if bV&-129 == 67 {
		hq = 0
		hr = *(*int32)(unsafe.Add(a, _consts[0]))
		hs = *(*int32)(unsafe.Add(a, uint32(hr+base.I32_trunc_sat_f64_u(cf))))
		ax = base.B2i32(hs != hq)
		goto K
	}
	if bV == 4 {
		ax = base.F64_ne(cf, float64(0))
		goto K
	}
	ax = base.B2i32(base.I32_trunc_sat_f64_u(cf) != 0)
	goto K
aB:
	lw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = lw
	lx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = lx
	Fn2110(m, b+4304, b+576, 75000, 1073448)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = aJ
	bY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = bY
	eA = aJ & 4294967295
	if eA != 7 {
		aA = 0
		goto L
	}
	nR = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	K = base.I32_trunc_sat_f64_u(nR)
	dw = d + K
	az = int32(*(*uint16)(unsafe.Add(a, uint32(dw)+6)))
	if az == 0 {
		aA = K
		goto L
	}
	ly = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ly
	lz = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = lz
	hy = Fn715(m, b+560)
	a = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	if hy != 0 {
		aA = K
		goto L
	}
	hA = 0
	hB = *(*int32)(unsafe.Add(a, _consts[0]))
	hC = *(*int32)(unsafe.Add(a, _consts[39]))
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(hB+hC+az*24)+22)))
	if hD == 0 {
		goto db
	}
	aA = K
L:
	lA = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = lA
	lB = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = lB
	Fn857(m, b+4304, b+544)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	lC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = lC
	lD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = lD
	nS = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	hF = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(nS))))
	dx = ao
	dy = aA
	bw = hF
	bx = 65536
dc:
	hL = *(*int32)(unsafe.Add(a, _consts[40]))
	if bw == 0 {
		goto d
	}
	by = d
	aB = 0
	L = dx + d + 4
dd:
	if bx != 65536 {
		goto de
	}
	nT = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	bz = d + base.I32_trunc_sat_f64_u(nT)
	hM = *(*int32)(unsafe.Add(a, uint32(bz)))
	if uint32(hM) <= uint32(aB) {
		goto M
	}
	hN = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	if uint32(hN) <= uint32(aB) {
		goto M
	}
	hO = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	u = *(*int64)(unsafe.Add(a, uint32(by+hO)))
	if u == 0 {
		goto M
	}
	if 18444492273895866367 < uint64(u) {
		goto df
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = u
N:
	lE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = lF
dg:
	hR = int32(*(*uint16)(unsafe.Add(a, uint32(d+dy)+6)))
	if bx == hR {
		goto k
	}
	if eA != 7 {
		goto dh
	}
	hS = *(*int32)(unsafe.Add(a, _consts[40]))
	if hS == hL {
		goto k
	}
dh:
	lG = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = lG
	lH = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = lH
	lI = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = lJ
	Fn632(m, b+1824, b+528, b+512)
	a = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	if 1 < uint64(eD+-1) {
		goto di
	}
	fq = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	fr = float64(0)
	if base.F64_gt(fq, fr)|base.F64_lt(fq, fr) == 1 {
		goto k
	}
c:
	dW = aB + 1
	if bw != dW {
		by = by + 8
		aB = dW
		L = L + 12
		goto dd
	}
	goto d
c9:
	if bW == 0 {
		goto d
	}
	lu = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = lu
	lv = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = lv
	bv = b + 592
	bX = *(*int64)(unsafe.Add(a, uint32(bv)+8))
	if bX != 1 {
		goto dj
	}
	fo = *(*float64)(unsafe.Add(a, uint32(bv)))
	fp = float64(0)
	ay = base.F64_gt(fo, fp) | base.F64_lt(fo, fp)
O:
	if ay == 0 {
		goto d
	}
	goto aB
dj:
	cg = *(*float64)(unsafe.Add(a, uint32(bv)))
	if bX&-129 == 67 {
		hu = 0
		hv = *(*int32)(unsafe.Add(a, _consts[0]))
		hw = *(*int32)(unsafe.Add(a, uint32(hv+base.I32_trunc_sat_f64_u(cg))))
		ay = base.B2i32(hw != hu)
		goto O
	}
	if bX == 4 {
		ay = base.F64_ne(cg, float64(0))
		goto O
	}
	ay = base.B2i32(base.I32_trunc_sat_f64_u(cg) != 0)
	goto O
db:
	hG = int32(*(*uint16)(unsafe.Add(a, uint32(dw))))
	hH = 0
	hI = *(*int32)(unsafe.Add(a, _consts[0]))
	hJ = *(*int32)(unsafe.Add(a, _consts[39]))
	hK = *(*int32)(unsafe.Add(a, uint32(hI+hJ+az*24)+8))
	dx = hK + 8
	dy = K
	bw = hG
	bx = az
	goto dc
M:
	eC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = eC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = eC
	goto N
de:
	dz = 4
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(L+dz))))
	if hP&dz == 0 {
		goto c
	}
	eB = int64(*(*uint8)(unsafe.Add(a, uint32(L+5))))
	if eB == 5 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = eB
	hQ = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = base.F64_convert_i32_u(hQ)
	goto dg
df:
	if u&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto N
k:
	lM = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = lN
	dA = *(*int32)(unsafe.Add(a, uint32(b)+2232))
	if dA != 72 {
		goto dk
	}
	eE = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	if eE != 1 {
		b3 = eE
		goto P
	}
	S = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	if base.F64_gt(S, float64(-1)) == 0 {
		goto aC
	}
	if base.F64_lt(S, float64(4.294967296e+09)) == 0 {
		goto aC
	}
	p = base.I32_trunc_sat_f64_u(S)
dl:
	if 2147483646 < uint32(p) {
		goto aD
	}
	if base.F64_ne(S, base.F64_convert_i32_u(p)) != 0 {
		goto aD
	}
	nU = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	dC = base.I32_trunc_sat_f64_u(nU)
	bB = d + dC
	hX = *(*int32)(unsafe.Add(a, uint32(bB)))
	if uint32(hX) <= uint32(p) {
		goto l
	}
	hY = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	if uint32(hY) <= uint32(p) {
		goto l
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	v = *(*int64)(unsafe.Add(a, uint32(d+hZ+p<<3)))
	if v == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(v) {
		goto dm
	}
	b1 = 1
	ci = base.F64_reinterpret_i64(v)
aE:
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = b1
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = ci
	N = 1
Q:
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+2136))
	if h4 != 0 {
		goto c
	}
	nX = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	if base.I32_trunc_sat_f64_u(nX) != 0 {
		goto c
	}
	mh = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = mh
	mi = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = mj
	mk = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = mk
	dD = *(*int32)(unsafe.Add(a, uint32(b)+2008))
	if dD != 72 {
		goto dn
	}
	if N == 0 {
		goto aF
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	if base.F64_gt(T, float64(-1)) == 0 {
		goto aG
	}
	if base.F64_lt(T, float64(4.294967296e+09)) == 0 {
		goto aG
	}
	q = base.I32_trunc_sat_f64_u(T)
do:
	if 2147483646 < uint32(q) {
		goto aH
	}
	if base.F64_ne(T, base.F64_convert_i32_u(q)) != 0 {
		goto aH
	}
	nY = *(*float64)(unsafe.Add(a, uint32(b)+2000))
	dF = base.I32_trunc_sat_f64_u(nY)
	bC = d + dF
	h5 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if uint32(h5) <= uint32(q) {
		goto R
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	if uint32(h6) <= uint32(q) {
		goto R
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	w = *(*int64)(unsafe.Add(a, uint32(d+h7+q<<3)))
	if w == 0 {
		goto R
	}
	if 18444492273895866367 < uint64(w) {
		goto dp
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = w
S:
	eH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = eH
	mD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = mD
	if base.I32_wrap_i64(eH) != 0 {
		goto dq
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = base.F64_convert_i32_u(dF)
	eI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eI
	mE = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = mE
	Fn1095(m, b+2064, b+272, q)
	a = m.M
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
dq:
	mF = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = mF
	mG = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = mG
T:
	eJ = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2120)))
	ic = *(*int32)(unsafe.Add(a, uint32(b)+2104))
	if ic != 1 {
		goto dr
	}
	dG = base.I32_wrap_i64(eJ)
	switch dG + -72 {
	case 0:
		goto ds
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto dt
	case 9:
		goto du
	default:
	}
	if dG == 0 {
		goto bf
	}
dt:
	mZ = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = mZ
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = m0
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = m1
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = m2
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = m3
	m4 = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = m4
	Fn659(m, b+4304, b+112, b+96, b+80)
	a = m.M
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	n6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	b4 = m5
	ck = n6
aI:
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = b4
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = ck
	goto c
di:
	if eD == 0 {
		goto c
	}
	lK = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = lK
	lL = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = lL
	bA = b + 496
	bZ = *(*int64)(unsafe.Add(a, uint32(bA)+8))
	if bZ != 1 {
		goto dv
	}
	fs = *(*float64)(unsafe.Add(a, uint32(bA)))
	ft = float64(0)
	aC = base.F64_gt(fs, ft) | base.F64_lt(fs, ft)
U:
	if aC == 0 {
		goto c
	}
	goto k
dv:
	ch = *(*float64)(unsafe.Add(a, uint32(bA)))
	if bZ&-129 == 67 {
		hU = 0
		hV = *(*int32)(unsafe.Add(a, _consts[0]))
		hW = *(*int32)(unsafe.Add(a, uint32(hV+base.I32_trunc_sat_f64_u(ch))))
		aC = base.B2i32(hW != hU)
		goto U
	}
	if bZ == 4 {
		aC = base.F64_ne(ch, float64(0))
		goto U
	}
	aC = base.B2i32(base.I32_trunc_sat_f64_u(ch) != 0)
	goto U
P:
	mb = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = mb
	mc = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = mc
	md = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = md
	me = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = me
	Fn1301(m, b+4304, b+448, b+432)
	a = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	mf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = mf
	mg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = mg
	N = base.B2i32(b3 == 1)
	goto Q
dk:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	if dA&-129 != 67 {
		b3 = b2
		goto P
	}
	if b2 != 1 {
		b3 = b2
		goto P
	}
	lX = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = lX
	lY = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = lY
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = lZ
	l8 = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = l8
	Fn697(m, b+4304, b+480, b+464)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = l9
	ma = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = ma
	N = 1
	goto Q
aC:
	if base.F64_gt(S, float64(0)) != 0 {
		goto dw
	}
	dB = 0
dx:
	p = dB
	goto dl
dw:
	dB = -1
	goto dx
aD:
	lR = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = lR
	lS = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = lT
	lU = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = lU
	Fn1301(m, b+4304, b+416, b+400)
	a = m.M
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	lV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = lV
	lW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = lW
	N = 1
	goto Q
l:
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = base.F64_convert_i32_u(dC)
	eF = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = eF
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eF
	lP = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = lP
	Fn1095(m, b+4304, b+384, p)
	a = m.M
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	nW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	b1 = lQ
	ci = nW
	goto aE
dm:
	if v&4398046511104 == 0 {
		goto dy
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(v)), float64(2.251799813685248e+15))
	lO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	nV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	b0 = lO
	fu = nV
dz:
	if base.I32_wrap_i64(b0) != 0 {
		b1 = b0
		ci = fu
		goto aE
	}
	goto l
dy:
	b0 = int64(uint64(v)>>43) & 255
	fu = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	goto dz
R:
	eG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = eG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = eG
	goto S
aF:
	mx = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = mx
	my = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = my
	mz = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = mz
	mA = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = mA
	Fn1301(m, b+4304, b+336, b+320)
	a = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	mB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = mB
	mC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = mC
	goto T
dn:
	if base.B2i32(dD&-129 == 67)&N != 1 {
		goto aF
	}
	mr = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ms
	mt = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = mt
	mu = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = mu
	Fn697(m, b+4304, b+368, b+352)
	a = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	mv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = mv
	mw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = mw
	goto T
aG:
	if base.F64_gt(T, float64(0)) != 0 {
		goto dA
	}
	dE = 0
dB:
	q = dE
	goto do
dA:
	dE = -1
	goto dB
aH:
	ml = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ml
	mm = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = mm
	mn = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = mn
	mo = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = mo
	Fn1301(m, b+4304, b+304, b+288)
	a = m.M
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	mp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = mp
	mq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = mq
	goto T
dp:
	if w&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(w)), float64(2.251799813685248e+15))
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = int64(uint64(w)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = base.F64_convert_i32_u(base.I32_wrap_i64(w))
	goto S
dr:
	if eJ == 0 {
		goto c8
	}
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = m6
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = m7
	m8 = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = m8
	m9 = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = m9
	na = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = na
	nb = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = nb
	Fn659(m, b+4304, b+256, b+240, b+224)
	a = m.M
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	nc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = nc
	n7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = n7
	goto c
du:
	eK = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	if eK != 1 {
		goto dC
	}
	n1 = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	z = n1
dD:
	V = *(*float64)(unsafe.Add(a, uint32(b)+2096))
	if base.F64_gt(V, float64(-1)) == 0 {
		goto aJ
	}
	if base.F64_lt(V, float64(4.294967296e+09)) == 0 {
		goto aJ
	}
	aE = base.I32_trunc_sat_f64_u(V)
dE:
	if base.F64_ne(V, base.F64_convert_i32_u(aE)) != 0 {
		goto aK
	}
	n3 = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	dJ = d + base.I32_trunc_sat_f64_u(n3)
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if dK != -1 {
		dT = dK
		goto dF
	}
	mW = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = mW
	mX = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = mX
	dL = b + 192
	ih = 0
	dM = *(*int32)(unsafe.Add(a, _consts[0]))
	n4 = *(*float64)(unsafe.Add(a, uint32(dL)))
	aF = dM + base.I32_trunc_sat_f64_u(n4)
	ii = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	dN = ii - aG + dM
	ij = *(*int32)(unsafe.Add(a, uint32(dN)))
	if ij&2147483647 == 2147483646 {
		dR = ih
		goto aL
	}
	aS = float64(0)
	aH = *(*int32)(unsafe.Add(a, uint32(dN+-4)))
	if aH < 0 {
		l = aS
		goto m
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aF)))
	if -1 < dO {
		bF = dO
		goto aM
	}
	mY = *(*int64)(unsafe.Add(a, uint32(dL)+8))
	O = base.I32_wrap_i64(mY)
	if 83 <= O {
		goto dG
	}
	P = 1
V:
	bD = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	if -1 < bD {
		goto dH
	}
	if aH < aG {
		l = aS
		goto m
	}
	aT = base.F64_floor(base.F64_div(base.F64_convert_i32_s(aH-aG), base.F64_convert_i32_u(P)))
	if base.F64_gt(aT, float64(-2.147483649e+09)) == 0 {
		goto aN
	}
	if base.F64_lt(aT, float64(2.147483648e+09)) == 0 {
		goto aN
	}
	bE = base.I32_trunc_sat_f64_s(aT)
dI:
	if bE < 0 {
		l = aS
		goto m
	}
	bF = bE
aM:
	l = base.F64_convert_i32_u(bF)
m:
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto aO
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto aO
	}
	dS = base.I32_trunc_sat_f64_s(l)
dJ:
	dT = dS
dF:
	if uint32(dT) <= uint32(aE) {
		goto aK
	}
	im = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	if base.F64_lt(base.F64_abs(z), float64(9.223372036854776e+18)) == 0 {
		goto dK
	}
	dV = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(z))
dL:
	*(*uint8)(unsafe.Add(a, uint32(d+im+aE)+4)) = uint8(dV)
aK:
	n5 = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	b4 = eK
	ck = n5
	goto aI
ds:
	nZ = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	U = *(*float64)(unsafe.Add(a, uint32(b)+2096))
	if base.F64_gt(U, float64(-1)) == 0 {
		goto aP
	}
	if base.F64_lt(U, float64(4.294967296e+09)) == 0 {
		goto aP
	}
	aD = base.I32_trunc_sat_f64_u(U)
dM:
	if 2147483646 < uint32(aD) {
		goto aQ
	}
	if base.F64_ne(U, base.F64_convert_i32_u(aD)) != 0 {
		goto aQ
	}
	mH = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = mI
	Fn2077(m, base.I32_trunc_sat_f64_u(nZ), aD, b+128)
	a = m.M
	mJ = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = mJ
	mK = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = mK
dN:
	mR = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	n0 = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	b4 = mR
	ck = n0
	goto aI
aP:
	if base.F64_gt(U, float64(0)) != 0 {
		goto dO
	}
	dH = 0
dP:
	aD = dH
	goto dM
dO:
	dH = -1
	goto dP
aQ:
	mL = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = mM
	mN = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = mN
	mO = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = mO
	mP = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = mP
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = mQ
	Fn659(m, b+2048, b+176, b+160, b+144)
	a = m.M
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	goto dN
dC:
	ie = *(*int32)(unsafe.Add(a, uint32(b)+2088))
	if ie != 1 {
		goto dQ
	}
	mS = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = mS
	mT = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = mT
dR:
	n2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	z = n2
	goto dD
dQ:
	mU = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = mU
	mV = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = mV
	Fn749(m, b+4304, b+208)
	a = m.M
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	goto dR
aJ:
	if base.F64_gt(V, float64(0)) != 0 {
		goto dS
	}
	dI = 0
dT:
	aE = dI
	goto dE
dS:
	dI = -1
	goto dT
aL:
	dS = dR
	goto dJ
dG:
	if !(85 <= uint32(O)) {
		P = 2
		goto V
	}
	if !(87 <= uint32(O)) {
		P = 4
		goto V
	}
	if O == 90 {
		goto dU
	}
	dP = 8
dV:
	if O == 89 {
		goto dW
	}
	dQ = dP
dX:
	P = dQ
	goto V
dU:
	dP = 4
	goto dV
dW:
	dQ = 2
	goto dX
aN:
	ik = Fn1990(m, aT)
	a = m.M
	bE = ik
	goto dI
dH:
	if bD*P+aG <= aH {
		bF = bD
		goto aM
	}
	l = aS
	goto m
aO:
	il = Fn1990(m, l)
	a = m.M
	dR = il
	goto aL
dK:
	if 9218868437227405311 < base.I64_reinterpret_f64(z)&9223372036854775807 {
		dU = 0
		goto dY
	}
	fv = float64(4.294967296e+09)
	cj = base.F64_copysign(base.F64_sub(z, base.F64_mul(base.F64_trunc(base.F64_mul(z, float64(2.3283064365386963e-10))), fv)), z)
	if base.F64_lt(cj, float64(0)) != 0 {
		goto dZ
	}
	fw = cj
d0:
	dU = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fw))
dY:
	dV = dU
	goto dL
dZ:
	fw = base.F64_add(cj, fv)
	goto d0
ba:
	np = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = np
	nq = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = nq
	goto bc
}
func Fn451(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var gy, ax, gz, cb, cc, gA, ef, cd, eg, eh, ei, ej, gB, ek, el, em int32
	var en, eo, ep, eq, gC, gD, er, ce, gE, b, k, c, e, L, n, cf int32
	var p, d, i, g, H, I, J, ay, aj, ak, h, a1, gF, cg, es, gG int32
	var gH, gI, gJ, ch, et, oI, gK, ci, gL, gM, gN, gO, oJ, cj, a2, oK int32
	var a3, oL, gP, gQ, oM, gR, oN, gS, gT, oO, gU, oP, gV, gW, oQ, gX int32
	var oR, eu, ev, ck, cl, gY, oS, oT, gZ, g0, g1, g2, g3, g4, ew, g5 int32
	var oU, g6, g7, oV, g8, g9, ha, cm, oW, cn, a4, oX, a5, oY, hb, hc int32
	var oZ, hd, o0, he, hf, o1, hg, o2, hh, hi, o3, hj, o4, ex, hk, co int32
	var hl, hm, o5, hn, o6, ho, cp, hp, hq, hr, hs, cq, ey, o7, ht, cr int32
	var hu, hv, hw, hx, o8, cs, a6, o9, a7, pa, hy, hz, pb, hA, pc, hB int32
	var hC, pd, hD, pe, hE, hF, pf, hG, pg, ez, eA, ct, cu, hH, ph, pi int32
	var hI, hJ, hK, hL, pj, cv, a8, hM, eB, eC, al, hN, hO, eD, cw, hP int32
	var hQ, hR, hS, cx, a9, pk, ba, pl, hT, hU, pm, hV, pn, hW, hX, po int32
	var hY, pp, hZ, h0, pq, h1, pr, eE, h2, cy, h3, h4, ps, h5, pt, h6 int32
	var am, eF, cz, cA, h7, az, V, W, eG, aA, h8, h9, cB, bb, pu, bc int32
	var pv, ia, ib, pw, ic, px, id, ie, py, ig, pz, ih, ii, pA, ij, pB int32
	var eH, eI, cC, cD, ik, pC, pD, eJ, il, X, im, in, pE, pF, io, cE int32
	var bd, pG, be, pH, ip, iq, pI, ir, pJ, is, it, pK, iu, pL, iv, iw int32
	var pM, ix, pN, eK, iy, eL, cF, cG, iz, pO, pP, iA, iB, pQ, eM, cH int32
	var bf, pR, bg, pS, iC, iD, pT, iE, pU, iF, iG, pV, iH, pW, iI, iJ int32
	var pX, iK, pY, eN, eO, cI, cJ, iL, pZ, p0, iM, iN, p1, iO, an, Y int32
	var Z, eP, aB, p2, eQ, cK, bh, p3, bi, p4, iP, iQ, p5, iR, p6, iS int32
	var iT, p7, iU, p8, iV, iW, p9, iX, qa, eR, eS, cL, cM, iY, qb, qc int32
	var iZ, i0, aa, i1, i2, qd, qe, i3, cN, bj, qf, bk, qg, i4, i5, qh int32
	var i6, qi, i7, i8, qj, i9, qk, ja, jb, ql, jc, qm, eT, jd, eU, cO int32
	var cP, je, qn, qo, jf, jg, qp, eV, cQ, bl, qq, bm, qr, jh, ji, qs int32
	var jj, qt, jk, jl, qu, jm, qv, jn, jo, qw, jp, qx, eW, eX, cR, cS int32
	var jq, qy, qz, jr, js, qA, jt, ao, cT, ab, eY, aC, qB, eZ, cU, bn int32
	var qC, bo, qD, ju, jv, qE, jw, qF, jx, jy, qG, jz, qH, jA, jB, qI int32
	var jC, qJ, e0, e1, cV, cW, jD, qK, qL, jE, jF, ac, jG, jH, qM, qN int32
	var jI, jJ, jK, cX, bp, qO, bq, qP, jL, jM, qQ, jN, qR, jO, jP, qS int32
	var jQ, qT, jR, jS, qU, jT, qV, e2, e3, cY, cZ, jU, qW, qX, jV, jW int32
	var qY, e4, c0, br, qZ, bs, q0, jX, jY, q1, jZ, q2, j0, j1, q3, j2 int32
	var q4, j3, j4, q5, j5, q6, e5, j6, q7, j7, e6, c1, c2, j8, q8, q9 int32
	var j9, ka, ad, K, N, ae, aD, ra, e7, c3, bt, rb, bu, rc, kb, kc int32
	var rd, kd, re, ke, kf, rf, kg, rg, kh, ki, rh, kj, ri, e8, e9, c4 int32
	var c5, kk, rj, rk, kl, km, af, kn, ko, rl, rm, kp, c6, bv, rn, bw int32
	var ro, kq, kr, rp, ks, rq, kt, ku, rr, kv, rs, kw, kx, rt, ky, ru int32
	var fa, kz, fb, c7, c8, kA, rv, rw, kB, kC, rx, fc, c9, bx, ry, by int32
	var rz, kD, kE, rA, kF, rB, kG, kH, rC, kI, rD, kJ, kK, rE, kL, rF int32
	var fd, fe, da, db, kM, rG, rH, kN, kO, rI, kP, aE, ff, kQ, kR, dc int32
	var dd, de, bz, rJ, bA, rK, kS, kT, rL, kU, rM, kV, kW, rN, kX, rO int32
	var kY, kZ, rP, k0, rQ, fg, k1, df, k2, k3, rR, k4, rS, k5, k6, k7 int32
	var fh, rT, dg, fi, k8, rU, k9, bB, la, dh, di, fj, dj, dk, rV, lb int32
	var fk, rW, lc, rX, dl, bC, rY, bD, rZ, ld, le, r0, lf, r1, lg, lh int32
	var r2, li, r3, lj, lk, r4, ll, r5, fl, fm, dm, dn, lm, r6, r7, ln int32
	var lo, ap, fn, bE, lp, lq, fo, bF, fp, fq, lr, r8, ls, bG, do, r9 int32
	var lt, dp, bH, sa, bI, sb, lu, lv, sc, lw, sd, lx, ly, se, lz, sf int32
	var lA, lB, sg, lC, sh, fr, fs, dq, dr, lD, si, sj, lE, lF, ft, bJ int32
	var u, ds, bK, sk, bL, sl, lG, lH, sm, lI, sn, lJ, lK, so, lL, sp int32
	var lM, lN, sq, lO, sr, fu, fv, dt, du, lP, ss, st, lQ, lR, bM, lS int32
	var lT, fw, fx, dv, dw, lU, su, fy, fz, fA, sv, fB, aF, bN, lV, lW int32
	var dx, bO, sw, bP, sx, lX, lY, sy, lZ, sz, l4, l5, sA, l6, sB, l7 int32
	var l8, sC, l9, sD, fC, fD, dy, dz, ma, sE, sF, fE, mb, mc, dA, bQ int32
	var sG, bR, sH, md, me, sI, mf, sJ, mg, mh, sK, mi, sL, mj, mk, sM int32
	var ml, sN, fF, fG, dB, dC, mm, sO, sP, mn, mo, dD, dE, dF, ag, fH int32
	var aq, fI, ar, fJ, fK, dG, mp, mq, mr, fL, dH, ms, aG, mt, mu, mv int32
	var dI, mw, mx, my, dJ, dK, fM, mz, sQ, mA, mB, mC, sR, sS, fN, fO int32
	var fP, fQ, sT, dL, aH, O, fR, dM, dN, fS, mD, sU, mE, mF, sV, sW int32
	var fT, fU, fV, fW, sX, aI, aJ, as, bS, aK, at, dO, sY, mG, sZ, mH int32
	var dP, bT, s0, bU, s1, mI, mJ, s2, mK, s3, mL, mM, s4, mN, s5, mO int32
	var mP, s6, mQ, s7, fX, fY, dQ, dR, mR, s8, s9, mS, mT, mU, mV, bV int32
	var mW, mX, aL, mY, fZ, f0, dS, mZ, m0, f1, ta, m1, dT, bW, tb, bX int32
	var tc, m2, m3, td, m4, te, m5, m6, tf, m7, tg, m8, m9, th, na, ti int32
	var f2, nb, dU, nc, nd, tj, ne, tk, nf, ng, f3, f4, nh, dV, ni, f5 int32
	var f6, tl, nj, dW, bY, tm, bZ, tn, nk, nl, to, nm, tp, nn, no, tq int32
	var np, tr, nq, nr, ts, ns, tt, f7, nt, dX, nu, nv, tu, nw, tv, nx int32
	var dY, ny, dZ, b0, tw, b1, tx, nz, nA, ty, nB, tz, nC, nD, tA, nE int32
	var tB, nF, nG, tC, nH, tD, f8, f9, d0, d1, nI, tE, tF, nJ, nK, b2 int32
	var au, aM, nL, ah, ga, ai, tG, tH, nM, nN, nO, nP, nQ, nR, d2, nS int32
	var nT, nU, gb, nV, tI, nW, nX, tJ, nY, aN, av, aO, aP, aQ, aR, b3 int32
	var aS, aT, aU, aV, aW, aX, aY, b4, b5, aZ, aw, nZ, f, P, j, l int32
	var Q, R, v, q, w, x, S, T, U, n0, o, d3, gc, gd, d4, ge int32
	var d5, d6, n1, gf, tK, d7, b6, tL, b7, tM, n2, n3, tN, n4, tO, n5 int32
	var n6, tP, n7, tQ, n8, n9, tR, oa, tS, gg, ob, d8, oc, od, tT, oe int32
	var tU, of, og, oh, gh, tV, gi, b8, gj, gk, tW, gl, tX, oi, oj, d9 int32
	var ea, gm, gn, gp, gq, gr, gs, gt, tY, gu, eb, ec, ed, b9, tZ, ca int32
	var t0, ok, ol, t1, om, t2, on, oo, t3, op, t4, oq, or, t5, os, t6 int32
	var gv, ot, ee, ou, ov, t7, ow, t8, ox, oy, t9, oz, oA, ua, ub, oB int32
	var oC, uc, ud, ue, uf, oD, y, z, A, r, s, B, C, D, E, F int32
	var G, t, gw, a0, ug, uh, ui, uj, uk, ul int32
	var oE, um, gx, oF, oG, oH int64
	_, _ = oW, rX
	gy = m.G0
	ax = (gy - 704) & -64
	m.G0 = ax
	*(*int32)(unsafe.Add(a, uint32(ax)+60)) = l3
	*(*int32)(unsafe.Add(a, uint32(ax)+56)) = 1
	*(*int32)(unsafe.Add(a, uint32(ax)+48)) = l0
	*(*int32)(unsafe.Add(a, uint32(ax)+52)) = l2
	if l1 != 0 {
		goto U
	}
	gz = 0
V:
	cb = 0
	cc = 1
	gA = l2 << (uint(cc) % 32)
	ef = l0
	cd = l1
	eg = l2
	eh = l3
	ei = gy
	ej = ax
	gB = gz
	ek = cb - l2
	el = l2 & 3
	em = l2 & -4
	en = l2 + -1
	eo = gA
	ep = cb - gA
	eq = cb
	gC = cc
	gD = cc
	er = cc
	ce = cb
W:
	gE = cd - ce
	if uint32(gE) < 25 {
		f = ef
		P = cd
		j = eg
		l = eh
		Q = ei
		R = ej
		v = ek
		q = el
		w = em
		x = en
		S = eo
		T = ep
		U = eq
		n0 = er
		o = ce
		goto p
	}
	b = ef
	k = cd
	c = eg
	e = eh
	L = ei
	n = ej
	cf = gB
	p = ek
	d = el
	i = em
	g = en
	H = eo
	I = ep
	J = eq
	ay = gC
	aj = gD
	ak = er
	h = ce
	a1 = gE
X:
	if cf != 0 {
		goto Y
	}
	gF = int32(uint32(a1)>>1) + h
Z:
	cg = gF + -1
	es = cg - h
	if es < 0 {
		goto b
	}
	if c == 0 {
		goto aa
	}
	gG = es
	gH = cg
ab:
	gI = 1
	gJ = gG<<(uint(gI)%32) + h
	ch = gJ + gI
	if uint32(k) <= uint32(ch) {
		goto b
	}
	et = gJ + 2
	if uint32(k) <= uint32(et) {
		ci = ch
		goto ac
	}
	oI = m.T0[e].(func(*base.Module, int32, int32) int32)(m, b+ch*c, b+et*c)
	a = m.M
	if oI < 0 {
		goto ad
	}
	gK = ch
ae:
	ci = gK
ac:
	gL = ci * c
	gM = b + gL
	gN = gH * c
	gO = b + gN
	oJ = m.T0[e].(func(*base.Module, int32, int32) int32)(m, gM, gO)
	a = m.M
	if oJ < 0 {
		goto b
	}
	if uint32(g) < 3 {
		ev = 0
		goto af
	}
	cj = 0
ag:
	a2 = gM + cj
	oK = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	a3 = gO + cj
	oL = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	*(*uint8)(unsafe.Add(a, uint32(a2))) = uint8(oL)
	*(*uint8)(unsafe.Add(a, uint32(a3))) = uint8(oK)
	gP = 1
	gQ = a2 + gP
	oM = int32(*(*uint8)(unsafe.Add(a, uint32(gQ))))
	gR = a3 + gP
	oN = int32(*(*uint8)(unsafe.Add(a, uint32(gR))))
	*(*uint8)(unsafe.Add(a, uint32(gQ))) = uint8(oN)
	*(*uint8)(unsafe.Add(a, uint32(gR))) = uint8(oM)
	gS = 2
	gT = a2 + gS
	oO = int32(*(*uint8)(unsafe.Add(a, uint32(gT))))
	gU = a3 + gS
	oP = int32(*(*uint8)(unsafe.Add(a, uint32(gU))))
	*(*uint8)(unsafe.Add(a, uint32(gT))) = uint8(oP)
	*(*uint8)(unsafe.Add(a, uint32(gU))) = uint8(oO)
	gV = 3
	gW = a2 + gV
	oQ = int32(*(*uint8)(unsafe.Add(a, uint32(gW))))
	gX = a3 + gV
	oR = int32(*(*uint8)(unsafe.Add(a, uint32(gX))))
	*(*uint8)(unsafe.Add(a, uint32(gW))) = uint8(oR)
	*(*uint8)(unsafe.Add(a, uint32(gX))) = uint8(oQ)
	eu = cj + 4
	if i != eu {
		cj = eu
		goto ag
	}
	if d == 0 {
		goto ah
	}
	ev = eu
af:
	ck = b + (ev + gL)
	cl = b + (ev + gN)
	gY = d
ai:
	oS = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	oT = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	*(*uint8)(unsafe.Add(a, uint32(ck))) = uint8(oT)
	*(*uint8)(unsafe.Add(a, uint32(cl))) = uint8(oS)
	gZ = 1
	g0 = gY + -1
	if g0 != 0 {
		ck = ck + gZ
		cl = cl + gZ
		gY = g0
		goto ai
	}
ah:
	g1 = ci - h
	if -1 < g1 {
		gG = g1
		gH = ci
		goto ab
	}
b:
	if uint32(h) < uint32(cg) {
		gF = cg
		goto Z
	}
	if c == 0 {
		goto aj
	}
	g9 = b + h*c
	ha = k
	cm = b + c*(k+-1)
ak:
	oW = base.B2i32(uint32(g) < 3)
	if uint32(g) < 3 {
		hk = 0
		goto al
	}
	cn = 0
am:
	a4 = g9 + cn
	oX = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	a5 = cm + cn
	oY = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	*(*uint8)(unsafe.Add(a, uint32(a4))) = uint8(oY)
	*(*uint8)(unsafe.Add(a, uint32(a5))) = uint8(oX)
	hb = 1
	hc = a4 + hb
	oZ = int32(*(*uint8)(unsafe.Add(a, uint32(hc))))
	hd = a5 + hb
	o0 = int32(*(*uint8)(unsafe.Add(a, uint32(hd))))
	*(*uint8)(unsafe.Add(a, uint32(hc))) = uint8(o0)
	*(*uint8)(unsafe.Add(a, uint32(hd))) = uint8(oZ)
	he = 2
	hf = a4 + he
	o1 = int32(*(*uint8)(unsafe.Add(a, uint32(hf))))
	hg = a5 + he
	o2 = int32(*(*uint8)(unsafe.Add(a, uint32(hg))))
	*(*uint8)(unsafe.Add(a, uint32(hf))) = uint8(o2)
	*(*uint8)(unsafe.Add(a, uint32(hg))) = uint8(o1)
	hh = 3
	hi = a4 + hh
	o3 = int32(*(*uint8)(unsafe.Add(a, uint32(hi))))
	hj = a5 + hh
	o4 = int32(*(*uint8)(unsafe.Add(a, uint32(hj))))
	*(*uint8)(unsafe.Add(a, uint32(hi))) = uint8(o4)
	*(*uint8)(unsafe.Add(a, uint32(hj))) = uint8(o3)
	ex = cn + 4
	if i != ex {
		cn = ex
		goto am
	}
	if d == 0 {
		goto an
	}
	hk = ex
al:
	co = hk
	hl = d
ao:
	hm = g9 + co
	o5 = int32(*(*uint8)(unsafe.Add(a, uint32(hm))))
	hn = cm + co
	o6 = int32(*(*uint8)(unsafe.Add(a, uint32(hn))))
	*(*uint8)(unsafe.Add(a, uint32(hm))) = uint8(o6)
	*(*uint8)(unsafe.Add(a, uint32(hn))) = uint8(o5)
	ho = hl + -1
	if ho != 0 {
		co = co + 1
		hl = ho
		goto ao
	}
an:
	cp = ha + -1
	hp = 0
	hq = h
ap:
	hr = 1
	hs = hp<<(uint(hr)%32) + h
	cq = hs + hr
	if uint32(cp) <= uint32(cq) {
		goto q
	}
	ey = hs + 2
	if uint32(cp) <= uint32(ey) {
		cr = cq
		goto aq
	}
	o7 = m.T0[e].(func(*base.Module, int32, int32) int32)(m, b+cq*c, b+ey*c)
	a = m.M
	if o7 < 0 {
		goto ar
	}
	ht = cq
as:
	cr = ht
aq:
	hu = cr * c
	hv = b + hu
	hw = hq * c
	hx = b + hw
	o8 = m.T0[e].(func(*base.Module, int32, int32) int32)(m, hv, hx)
	a = m.M
	if o8 < 0 {
		goto q
	}
	if uint32(g) < 3 {
		eA = 0
		goto at
	}
	cs = 0
au:
	a6 = hv + cs
	o9 = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	a7 = hx + cs
	pa = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	*(*uint8)(unsafe.Add(a, uint32(a6))) = uint8(pa)
	*(*uint8)(unsafe.Add(a, uint32(a7))) = uint8(o9)
	hy = 1
	hz = a6 + hy
	pb = int32(*(*uint8)(unsafe.Add(a, uint32(hz))))
	hA = a7 + hy
	pc = int32(*(*uint8)(unsafe.Add(a, uint32(hA))))
	*(*uint8)(unsafe.Add(a, uint32(hz))) = uint8(pc)
	*(*uint8)(unsafe.Add(a, uint32(hA))) = uint8(pb)
	hB = 2
	hC = a6 + hB
	pd = int32(*(*uint8)(unsafe.Add(a, uint32(hC))))
	hD = a7 + hB
	pe = int32(*(*uint8)(unsafe.Add(a, uint32(hD))))
	*(*uint8)(unsafe.Add(a, uint32(hC))) = uint8(pe)
	*(*uint8)(unsafe.Add(a, uint32(hD))) = uint8(pd)
	hE = 3
	hF = a6 + hE
	pf = int32(*(*uint8)(unsafe.Add(a, uint32(hF))))
	hG = a7 + hE
	pg = int32(*(*uint8)(unsafe.Add(a, uint32(hG))))
	*(*uint8)(unsafe.Add(a, uint32(hF))) = uint8(pg)
	*(*uint8)(unsafe.Add(a, uint32(hG))) = uint8(pf)
	ez = cs + 4
	if i != ez {
		cs = ez
		goto au
	}
	if d == 0 {
		goto av
	}
	eA = ez
at:
	ct = b + (eA + hu)
	cu = b + (eA + hw)
	hH = d
aw:
	ph = int32(*(*uint8)(unsafe.Add(a, uint32(ct))))
	pi = int32(*(*uint8)(unsafe.Add(a, uint32(cu))))
	*(*uint8)(unsafe.Add(a, uint32(ct))) = uint8(pi)
	*(*uint8)(unsafe.Add(a, uint32(cu))) = uint8(ph)
	hI = 1
	hJ = hH + -1
	if hJ != 0 {
		ct = ct + hI
		cu = cu + hI
		hH = hJ
		goto aw
	}
av:
	hK = cr - h
	if -1 < hK {
		hp = hK
		hq = cr
		goto ap
	}
q:
	if uint32(h) < uint32(cp) {
		ha = cp
		cm = cm + p
		goto ak
	}
	y = b
	z = c
	A = e
	r = L
	s = n
	B = p
	C = d
	D = i
	E = g
	F = H
	G = I
	t = J
a:
	gw = t + -1
	if uint32(t) < uint32(gw) {
		goto r
	}
	a0 = s + 64 + gw<<4
	ug = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+12)))
	uh = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+13)))
	ui = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+14)))
	uj = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	uk = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	ul = *(*int32)(unsafe.Add(a, uint32(a0)))
	ef = y
	cd = uk
	eg = z
	eh = A
	ei = r
	ej = s
	gB = uj
	ek = B
	el = C
	em = D
	en = E
	eo = F
	ep = G
	eq = gw
	gC = ui
	gD = uh
	er = ug
	ce = ul
	goto W
U:
	gz = base.I32_clz(l1) ^ 31
	goto V
r:
	m.G0 = r
	return
p:
	if n0&1 == 0 {
		goto ax
	}
	d3 = o + 1
	if uint32(P) <= uint32(d3) {
		y = f
		z = j
		A = l
		r = Q
		s = R
		B = v
		C = q
		D = w
		E = x
		F = S
		G = T
		t = U
		goto a
	}
	if j == 0 {
		goto ay
	}
	gc = f + j*o
	gd = f + j*d3
	d4 = d3
az:
	if uint32(d4) <= uint32(o) {
		goto s
	}
	ge = d4
	d5 = gd
	d6 = gc
aA:
	n1 = -1
	gf = ge + n1
	tK = m.T0[l].(func(*base.Module, int32, int32) int32)(m, f+ge*j, f+gf*j)
	a = m.M
	if n1 < tK {
		goto s
	}
	if uint32(x) < 3 {
		ob = 0
		goto aB
	}
	d7 = 0
aC:
	b6 = d5 + d7
	tL = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	b7 = d6 + d7
	tM = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	*(*uint8)(unsafe.Add(a, uint32(b6))) = uint8(tM)
	*(*uint8)(unsafe.Add(a, uint32(b7))) = uint8(tL)
	n2 = 1
	n3 = b6 + n2
	tN = int32(*(*uint8)(unsafe.Add(a, uint32(n3))))
	n4 = b7 + n2
	tO = int32(*(*uint8)(unsafe.Add(a, uint32(n4))))
	*(*uint8)(unsafe.Add(a, uint32(n3))) = uint8(tO)
	*(*uint8)(unsafe.Add(a, uint32(n4))) = uint8(tN)
	n5 = 2
	n6 = b6 + n5
	tP = int32(*(*uint8)(unsafe.Add(a, uint32(n6))))
	n7 = b7 + n5
	tQ = int32(*(*uint8)(unsafe.Add(a, uint32(n7))))
	*(*uint8)(unsafe.Add(a, uint32(n6))) = uint8(tQ)
	*(*uint8)(unsafe.Add(a, uint32(n7))) = uint8(tP)
	n8 = 3
	n9 = b6 + n8
	tR = int32(*(*uint8)(unsafe.Add(a, uint32(n9))))
	oa = b7 + n8
	tS = int32(*(*uint8)(unsafe.Add(a, uint32(oa))))
	*(*uint8)(unsafe.Add(a, uint32(n9))) = uint8(tS)
	*(*uint8)(unsafe.Add(a, uint32(oa))) = uint8(tR)
	gg = d7 + 4
	if w != gg {
		d7 = gg
		goto aC
	}
	if q == 0 {
		goto aD
	}
	ob = gg
aB:
	d8 = ob
	oc = q
aE:
	od = d5 + d8
	tT = int32(*(*uint8)(unsafe.Add(a, uint32(od))))
	oe = d6 + d8
	tU = int32(*(*uint8)(unsafe.Add(a, uint32(oe))))
	*(*uint8)(unsafe.Add(a, uint32(od))) = uint8(tU)
	*(*uint8)(unsafe.Add(a, uint32(oe))) = uint8(tT)
	of = oc + -1
	if of != 0 {
		d8 = d8 + 1
		oc = of
		goto aE
	}
aD:
	if uint32(o) < uint32(gf) {
		ge = gf
		d5 = d5 + v
		d6 = d6 + v
		goto aA
	}
s:
	og = d4 + 1
	if og != P {
		gc = gc + j
		gd = gd + j
		d4 = og
		goto az
	}
	y = f
	z = j
	A = l
	r = Q
	s = R
	B = v
	C = q
	D = w
	E = x
	F = S
	G = T
	t = U
	goto a
aF:
	f = aN
	P = av
	j = aO
	l = aP
	Q = aQ
	R = aR
	v = aS
	q = aT
	w = aU
	x = aV
	S = aW
	T = aX
	U = aY
	n0 = aZ
	o = aw
	goto p
d:
	nZ = av - aw
	if 24 < uint32(nZ) {
		b = aN
		k = av
		c = aO
		e = aP
		L = aQ
		n = aR
		cf = b3
		p = aS
		d = aT
		i = aU
		g = aV
		H = aW
		I = aX
		J = aY
		ay = b4
		aj = b5
		ak = aZ
		h = aw
		a1 = nZ
		goto X
	}
	goto aF
aG:
	aN = b
	av = k
	aO = c
	aP = e
	aQ = L
	aR = n
	b3 = am
	aS = p
	aT = d
	aU = i
	aV = g
	aW = H
	aX = I
	aY = J
	b4 = ay
	b5 = aj
	aZ = ak
	aw = fj + 1
	goto d
aj:
	nR = k
aH:
	d2 = nR + -1
	nS = 0
aI:
	nT = 1
	nU = nS<<(uint(nT)%32) + h
	gb = nU + nT
	if uint32(d2) <= uint32(gb) {
		goto t
	}
	nV = nU + 2
	if uint32(d2) <= uint32(nV) {
		nX = gb
		goto aJ
	}
	tI = m.T0[e].(func(*base.Module, int32, int32) int32)(m, b, b)
	a = m.M
	if tI < 0 {
		goto aK
	}
	nW = gb
aL:
	nX = nW
aJ:
	tJ = m.T0[e].(func(*base.Module, int32, int32) int32)(m, b, b)
	a = m.M
	if tJ < 0 {
		goto t
	}
	nY = nX - h
	if -1 < nY {
		nS = nY
		goto aI
	}
t:
	if uint32(h) < uint32(d2) {
		nR = d2
		goto aH
	}
	y = b
	z = c
	A = e
	r = L
	s = n
	B = p
	C = d
	D = i
	E = g
	F = H
	G = I
	t = J
	goto a
Y:
	if aj&1 != 0 {
		am = cf
		goto aM
	}
	hL = n + 48
	pj = m.G0
	cv = pj - 16
	m.G0 = cv
	a8 = k - h
	if uint32(a8) <= 7 {
		goto i
	}
	hM = 1
	eB = int32(uint32(a8)>>(uint(hM)%32))&2147483646 + h
	eC = eB + -1
	if uint32(eB+hM) < uint32(eC) {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(hL)+4))
	hN = *(*int32)(unsafe.Add(a, uint32(hL)))
	oE = base.I64_extend_i32_u(a8)
	Fn2168(m, cv, 1, 0, (64-base.I32_wrap_i64(base.I64_clz(oE+-1)))&65535)
	a = m.M
	if al == 0 {
		goto i
	}
	um = *(*int64)(unsafe.Add(a, uint32(cv)))
	hO = al & 3
	eD = eC
	gx = oE
	cw = hN + al*eC
aN:
	hP = 0
	oF = gx<<13 ^ gx
	oG = int64(uint64(oF)>>7) ^ oF
	oH = oG<<17 ^ oG
	hQ = base.I32_wrap_i64(oH & (um + 4294967295))
	if uint32(hQ) < uint32(a8) {
		goto aO
	}
	hR = a8
aP:
	hS = hN + (h+hQ-hR)*al
	if uint32(al) < 4 {
		h2 = hP
		goto aQ
	}
	cx = 0
aR:
	a9 = cw + cx
	pk = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	ba = hS + cx
	pl = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	*(*uint8)(unsafe.Add(a, uint32(a9))) = uint8(pl)
	*(*uint8)(unsafe.Add(a, uint32(ba))) = uint8(pk)
	hT = 1
	hU = a9 + hT
	pm = int32(*(*uint8)(unsafe.Add(a, uint32(hU))))
	hV = ba + hT
	pn = int32(*(*uint8)(unsafe.Add(a, uint32(hV))))
	*(*uint8)(unsafe.Add(a, uint32(hU))) = uint8(pn)
	*(*uint8)(unsafe.Add(a, uint32(hV))) = uint8(pm)
	hW = 2
	hX = a9 + hW
	po = int32(*(*uint8)(unsafe.Add(a, uint32(hX))))
	hY = ba + hW
	pp = int32(*(*uint8)(unsafe.Add(a, uint32(hY))))
	*(*uint8)(unsafe.Add(a, uint32(hX))) = uint8(pp)
	*(*uint8)(unsafe.Add(a, uint32(hY))) = uint8(po)
	hZ = 3
	h0 = a9 + hZ
	pq = int32(*(*uint8)(unsafe.Add(a, uint32(h0))))
	h1 = ba + hZ
	pr = int32(*(*uint8)(unsafe.Add(a, uint32(h1))))
	*(*uint8)(unsafe.Add(a, uint32(h0))) = uint8(pr)
	*(*uint8)(unsafe.Add(a, uint32(h1))) = uint8(pq)
	eE = cx + 4
	if al&-4 != eE {
		cx = eE
		goto aR
	}
	if hO == 0 {
		goto aS
	}
	h2 = eE
aQ:
	cy = h2
	h3 = hO
aT:
	h4 = cw + cy
	ps = int32(*(*uint8)(unsafe.Add(a, uint32(h4))))
	h5 = hS + cy
	pt = int32(*(*uint8)(unsafe.Add(a, uint32(h5))))
	*(*uint8)(unsafe.Add(a, uint32(h4))) = uint8(pt)
	*(*uint8)(unsafe.Add(a, uint32(h5))) = uint8(ps)
	h6 = h3 + -1
	if h6 != 0 {
		cy = cy + 1
		h3 = h6
		goto aT
	}
aS:
	if base.B2i32(uint32(eB) < uint32(eD)) == 0 {
		eD = eD + 1
		gx = oH
		cw = cw + al
		goto aN
	}
i:
	m.G0 = cv + 16
	am = cf + -1
aM:
	eF = int32(uint32(a1) >> 2)
	cz = eF + h
	cA = eF*3 + h
	h7 = eF << 1
	az = h7 + h
	if 49 < uint32(a1) {
		goto aU
	}
	ad = 0
	K = az * c
	N = cz * c
c:
	ae = b + K
	aD = b + N
	ra = m.T0[e].(func(*base.Module, int32, int32) int32)(m, ae, aD)
	a = m.M
	if 0 <= ra {
		af = ad
		goto j
	}
	e7 = ad + 1
	if c == 0 {
		af = e7
		goto j
	}
	if uint32(g) < 3 {
		e9 = 0
		goto aV
	}
	c3 = 0
aW:
	bt = ae + c3
	rb = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	bu = aD + c3
	rc = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	*(*uint8)(unsafe.Add(a, uint32(bt))) = uint8(rc)
	*(*uint8)(unsafe.Add(a, uint32(bu))) = uint8(rb)
	kb = 1
	kc = bt + kb
	rd = int32(*(*uint8)(unsafe.Add(a, uint32(kc))))
	kd = bu + kb
	re = int32(*(*uint8)(unsafe.Add(a, uint32(kd))))
	*(*uint8)(unsafe.Add(a, uint32(kc))) = uint8(re)
	*(*uint8)(unsafe.Add(a, uint32(kd))) = uint8(rd)
	ke = 2
	kf = bt + ke
	rf = int32(*(*uint8)(unsafe.Add(a, uint32(kf))))
	kg = bu + ke
	rg = int32(*(*uint8)(unsafe.Add(a, uint32(kg))))
	*(*uint8)(unsafe.Add(a, uint32(kf))) = uint8(rg)
	*(*uint8)(unsafe.Add(a, uint32(kg))) = uint8(rf)
	kh = 3
	ki = bt + kh
	rh = int32(*(*uint8)(unsafe.Add(a, uint32(ki))))
	kj = bu + kh
	ri = int32(*(*uint8)(unsafe.Add(a, uint32(kj))))
	*(*uint8)(unsafe.Add(a, uint32(ki))) = uint8(ri)
	*(*uint8)(unsafe.Add(a, uint32(kj))) = uint8(rh)
	e8 = c3 + 4
	if i != e8 {
		c3 = e8
		goto aW
	}
	if d == 0 {
		af = e7
		goto j
	}
	e9 = e8
aV:
	c4 = b + (K + e9)
	c5 = b + (N + e9)
	kk = d
aX:
	rj = int32(*(*uint8)(unsafe.Add(a, uint32(c4))))
	rk = int32(*(*uint8)(unsafe.Add(a, uint32(c5))))
	*(*uint8)(unsafe.Add(a, uint32(c4))) = uint8(rk)
	*(*uint8)(unsafe.Add(a, uint32(c5))) = uint8(rj)
	kl = 1
	km = kk + -1
	if km != 0 {
		c4 = c4 + kl
		c5 = c5 + kl
		kk = km
		goto aX
	}
	af = e7
j:
	kn = cA * c
	ko = b + kn
	rl = m.T0[e].(func(*base.Module, int32, int32) int32)(m, ko, ae)
	a = m.M
	if rl < 0 {
		goto aY
	}
	rm = m.T0[e].(func(*base.Module, int32, int32) int32)(m, ae, aD)
	a = m.M
	if rm < 0 {
		goto aZ
	}
	aE = af
e:
	switch aE {
	case 0:
		fh = az
		goto u
	default:
		dg = az
	case 12:
		goto a0
	}
v:
	if h != 0 {
		goto a1
	}
	ft = dg * c
a2:
	bJ = h * c
	u = b + bJ
	if c == 0 {
		goto w
	}
	if uint32(g) < 3 {
		fv = 0
		goto a3
	}
	ds = 0
a4:
	bK = u + ds
	sk = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	bL = b + ft + ds
	sl = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	*(*uint8)(unsafe.Add(a, uint32(bK))) = uint8(sl)
	*(*uint8)(unsafe.Add(a, uint32(bL))) = uint8(sk)
	lG = 1
	lH = bK + lG
	sm = int32(*(*uint8)(unsafe.Add(a, uint32(lH))))
	lI = bL + lG
	sn = int32(*(*uint8)(unsafe.Add(a, uint32(lI))))
	*(*uint8)(unsafe.Add(a, uint32(lH))) = uint8(sn)
	*(*uint8)(unsafe.Add(a, uint32(lI))) = uint8(sm)
	lJ = 2
	lK = bK + lJ
	so = int32(*(*uint8)(unsafe.Add(a, uint32(lK))))
	lL = bL + lJ
	sp = int32(*(*uint8)(unsafe.Add(a, uint32(lL))))
	*(*uint8)(unsafe.Add(a, uint32(lK))) = uint8(sp)
	*(*uint8)(unsafe.Add(a, uint32(lL))) = uint8(so)
	lM = 3
	lN = bK + lM
	sq = int32(*(*uint8)(unsafe.Add(a, uint32(lN))))
	lO = bL + lM
	sr = int32(*(*uint8)(unsafe.Add(a, uint32(lO))))
	*(*uint8)(unsafe.Add(a, uint32(lN))) = uint8(sr)
	*(*uint8)(unsafe.Add(a, uint32(lO))) = uint8(sq)
	fu = ds + 4
	if i != fu {
		ds = fu
		goto a4
	}
	if d == 0 {
		goto w
	}
	fv = fu
a3:
	dt = b + (fv + bJ)
	du = b + (fv + ft)
	lP = d
a5:
	ss = int32(*(*uint8)(unsafe.Add(a, uint32(dt))))
	st = int32(*(*uint8)(unsafe.Add(a, uint32(du))))
	*(*uint8)(unsafe.Add(a, uint32(dt))) = uint8(st)
	*(*uint8)(unsafe.Add(a, uint32(du))) = uint8(ss)
	lQ = 1
	lR = lP + -1
	if lR != 0 {
		dt = dt + lQ
		du = du + lQ
		lP = lR
		goto a5
	}
w:
	bM = k + -1
	lS = h + 1
	lT = c * lS
	fw = b
	fx = b + lT
	dv = lS
a6:
	if k == dv {
		bN = bM
		goto a7
	}
	dw = dv + 1
	lU = fw + c
	su = m.T0[e].(func(*base.Module, int32, int32) int32)(m, fw+lT, u)
	a = m.M
	if su < 0 {
		fw = lU
		fx = fx + c
		dv = dw
		goto a6
	}
	fy = dv + -1
	if uint32(bM) <= uint32(fy) {
		aF = bM
		goto x
	}
	fz = b + c*bM
	fA = bM
a8:
	sv = m.T0[e].(func(*base.Module, int32, int32) int32)(m, fz, u)
	a = m.M
	if sv < 0 {
		aF = fA
		goto x
	}
	fB = fA + -1
	if uint32(fy) < uint32(fB) {
		fz = fz + p
		fA = fB
		goto a8
	}
	aF = fB
x:
	if uint32(fy) < uint32(aF) {
		goto a9
	}
	bN = aF
a7:
	lV = 1
	if c == 0 {
		b2 = lV
		au = bN
		goto k
	}
	lW = bN * c
	if uint32(g) < 3 {
		fD = 0
		goto ba
	}
	dx = 0
bb:
	bO = b + lW + dx
	sw = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	bP = u + dx
	sx = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	*(*uint8)(unsafe.Add(a, uint32(bO))) = uint8(sx)
	*(*uint8)(unsafe.Add(a, uint32(bP))) = uint8(sw)
	lX = 1
	lY = bO + lX
	sy = int32(*(*uint8)(unsafe.Add(a, uint32(lY))))
	lZ = bP + lX
	sz = int32(*(*uint8)(unsafe.Add(a, uint32(lZ))))
	*(*uint8)(unsafe.Add(a, uint32(lY))) = uint8(sz)
	*(*uint8)(unsafe.Add(a, uint32(lZ))) = uint8(sy)
	l4 = 2
	l5 = bO + l4
	sA = int32(*(*uint8)(unsafe.Add(a, uint32(l5))))
	l6 = bP + l4
	sB = int32(*(*uint8)(unsafe.Add(a, uint32(l6))))
	*(*uint8)(unsafe.Add(a, uint32(l5))) = uint8(sB)
	*(*uint8)(unsafe.Add(a, uint32(l6))) = uint8(sA)
	l7 = 3
	l8 = bO + l7
	sC = int32(*(*uint8)(unsafe.Add(a, uint32(l8))))
	l9 = bP + l7
	sD = int32(*(*uint8)(unsafe.Add(a, uint32(l9))))
	*(*uint8)(unsafe.Add(a, uint32(l8))) = uint8(sD)
	*(*uint8)(unsafe.Add(a, uint32(l9))) = uint8(sC)
	fC = dx + 4
	if i != fC {
		dx = fC
		goto bb
	}
	if d == 0 {
		b2 = lV
		au = bN
		goto k
	}
	fD = fC
ba:
	dy = b + (fD + lW)
	dz = b + (fD + bJ)
	ma = d
bc:
	sE = int32(*(*uint8)(unsafe.Add(a, uint32(dy))))
	sF = int32(*(*uint8)(unsafe.Add(a, uint32(dz))))
	*(*uint8)(unsafe.Add(a, uint32(dy))) = uint8(sF)
	*(*uint8)(unsafe.Add(a, uint32(dz))) = uint8(sE)
	fE = 1
	mb = ma + -1
	if mb != 0 {
		dy = dy + fE
		dz = dz + fE
		ma = mb
		goto bc
	}
	b2 = fE
	au = bN
k:
	aM = n + 64 + J<<4
	*(*uint8)(unsafe.Add(a, uint32(aM)+14)) = uint8(b2)
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = am
	nL = 1
	ah = au - h
	ga = au + nL
	ai = k - ga
	tG = base.B2i32(uint32(ai) <= uint32(ah)) & ak
	*(*uint8)(unsafe.Add(a, uint32(aM)+12)) = uint8(tG)
	tH = base.B2i32(uint32(ah) < uint32(ai))
	if uint32(ah) < uint32(ai) {
		goto bd
	}
	nM = au
be:
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = nM
	if uint32(ah) < uint32(ai) {
		goto bf
	}
	nN = h
bg:
	*(*int32)(unsafe.Add(a, uint32(aM))) = nN
	if uint32(ah) < uint32(ai) {
		goto bh
	}
	nO = ai
bi:
	*(*uint8)(unsafe.Add(a, uint32(aM)+13)) = uint8(base.B2i32(uint32(int32(uint32(a1)>>3)) <= uint32(nO)))
	if uint32(ah) < uint32(ai) {
		goto bj
	}
	nP = k
bk:
	if uint32(ah) < uint32(ai) {
		goto bl
	}
	nQ = ga
bm:
	aN = b
	av = nP
	aO = c
	aP = e
	aQ = L
	aR = n
	b3 = am
	aS = p
	aT = d
	aU = i
	aV = g
	aW = H
	aX = I
	aY = J + 1
	b4 = b2
	b5 = nL
	aZ = tH & ak
	aw = nQ
	goto d
aa:
	g2 = es
bn:
	g3 = 1
	g4 = g2<<(uint(g3)%32) + h
	ew = g4 + g3
	if uint32(k) <= uint32(ew) {
		goto b
	}
	g5 = g4 + 2
	if uint32(k) <= uint32(g5) {
		g7 = ew
		goto bo
	}
	oU = m.T0[e].(func(*base.Module, int32, int32) int32)(m, b, b)
	a = m.M
	if oU < 0 {
		goto bp
	}
	g6 = ew
bq:
	g7 = g6
bo:
	oV = m.T0[e].(func(*base.Module, int32, int32) int32)(m, b, b)
	a = m.M
	if oV < 0 {
		goto b
	}
	g8 = g7 - h
	if 0 <= g8 {
		g2 = g8
		goto bn
	}
	goto b
ad:
	gK = et
	goto ae
bp:
	g6 = g5
	goto bq
ar:
	ht = ey
	goto as
aO:
	hR = hP
	goto aP
aU:
	V = cz * c
	W = b + V
	eG = (cz + -1) * c
	aA = b + eG
	h8 = m.T0[e].(func(*base.Module, int32, int32) int32)(m, W, aA)
	a = m.M
	h9 = int32(uint32(h8) >> 31)
	if c == 0 {
		X = h9
		goto l
	}
	if -1 < h8 {
		X = h9
		goto l
	}
	if uint32(g) < 3 {
		eI = 0
		goto y
	}
	cB = 0
br:
	bb = W + cB
	pu = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	bc = aA + cB
	pv = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	*(*uint8)(unsafe.Add(a, uint32(bb))) = uint8(pv)
	*(*uint8)(unsafe.Add(a, uint32(bc))) = uint8(pu)
	ia = 1
	ib = bb + ia
	pw = int32(*(*uint8)(unsafe.Add(a, uint32(ib))))
	ic = bc + ia
	px = int32(*(*uint8)(unsafe.Add(a, uint32(ic))))
	*(*uint8)(unsafe.Add(a, uint32(ib))) = uint8(px)
	*(*uint8)(unsafe.Add(a, uint32(ic))) = uint8(pw)
	id = 2
	ie = bb + id
	py = int32(*(*uint8)(unsafe.Add(a, uint32(ie))))
	ig = bc + id
	pz = int32(*(*uint8)(unsafe.Add(a, uint32(ig))))
	*(*uint8)(unsafe.Add(a, uint32(ie))) = uint8(pz)
	*(*uint8)(unsafe.Add(a, uint32(ig))) = uint8(py)
	ih = 3
	ii = bb + ih
	pA = int32(*(*uint8)(unsafe.Add(a, uint32(ii))))
	ij = bc + ih
	pB = int32(*(*uint8)(unsafe.Add(a, uint32(ij))))
	*(*uint8)(unsafe.Add(a, uint32(ii))) = uint8(pB)
	*(*uint8)(unsafe.Add(a, uint32(ij))) = uint8(pA)
	eH = cB + 4
	if i != eH {
		cB = eH
		goto br
	}
	if d != 0 {
		eI = eH
		goto y
	}
	X = 1
l:
	im = (cz + 1) * c
	in = b + im
	pE = m.T0[e].(func(*base.Module, int32, int32) int32)(m, in, W)
	a = m.M
	if pE < 0 {
		goto bs
	}
	pF = m.T0[e].(func(*base.Module, int32, int32) int32)(m, W, aA)
	a = m.M
	if pF < 0 {
		goto bt
	}
	an = X
f:
	Y = az * c
	Z = b + Y
	eP = (az + -1) * c
	aB = b + eP
	p2 = m.T0[e].(func(*base.Module, int32, int32) int32)(m, Z, aB)
	a = m.M
	if 0 <= p2 {
		aa = an
		goto m
	}
	eQ = an + 1
	if c == 0 {
		aa = eQ
		goto m
	}
	if uint32(g) < 3 {
		eS = 0
		goto bu
	}
	cK = 0
bv:
	bh = Z + cK
	p3 = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	bi = aB + cK
	p4 = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	*(*uint8)(unsafe.Add(a, uint32(bh))) = uint8(p4)
	*(*uint8)(unsafe.Add(a, uint32(bi))) = uint8(p3)
	iP = 1
	iQ = bh + iP
	p5 = int32(*(*uint8)(unsafe.Add(a, uint32(iQ))))
	iR = bi + iP
	p6 = int32(*(*uint8)(unsafe.Add(a, uint32(iR))))
	*(*uint8)(unsafe.Add(a, uint32(iQ))) = uint8(p6)
	*(*uint8)(unsafe.Add(a, uint32(iR))) = uint8(p5)
	iS = 2
	iT = bh + iS
	p7 = int32(*(*uint8)(unsafe.Add(a, uint32(iT))))
	iU = bi + iS
	p8 = int32(*(*uint8)(unsafe.Add(a, uint32(iU))))
	*(*uint8)(unsafe.Add(a, uint32(iT))) = uint8(p8)
	*(*uint8)(unsafe.Add(a, uint32(iU))) = uint8(p7)
	iV = 3
	iW = bh + iV
	p9 = int32(*(*uint8)(unsafe.Add(a, uint32(iW))))
	iX = bi + iV
	qa = int32(*(*uint8)(unsafe.Add(a, uint32(iX))))
	*(*uint8)(unsafe.Add(a, uint32(iW))) = uint8(qa)
	*(*uint8)(unsafe.Add(a, uint32(iX))) = uint8(p9)
	eR = cK + 4
	if i != eR {
		cK = eR
		goto bv
	}
	if d == 0 {
		aa = eQ
		goto m
	}
	eS = eR
bu:
	cL = b + (eS + Y)
	cM = b + (eS + eP)
	iY = d
bw:
	qb = int32(*(*uint8)(unsafe.Add(a, uint32(cL))))
	qc = int32(*(*uint8)(unsafe.Add(a, uint32(cM))))
	*(*uint8)(unsafe.Add(a, uint32(cL))) = uint8(qc)
	*(*uint8)(unsafe.Add(a, uint32(cM))) = uint8(qb)
	iZ = 1
	i0 = iY + -1
	if i0 != 0 {
		cL = cL + iZ
		cM = cM + iZ
		iY = i0
		goto bw
	}
	aa = eQ
m:
	i1 = (az + 1) * c
	i2 = b + i1
	qd = m.T0[e].(func(*base.Module, int32, int32) int32)(m, i2, Z)
	a = m.M
	if qd < 0 {
		goto bx
	}
	qe = m.T0[e].(func(*base.Module, int32, int32) int32)(m, Z, aB)
	a = m.M
	if qe < 0 {
		goto by
	}
	ao = aa
g:
	cT = cA * c
	ab = b + cT
	eY = (cA + -1) * c
	aC = b + eY
	qB = m.T0[e].(func(*base.Module, int32, int32) int32)(m, ab, aC)
	a = m.M
	if 0 <= qB {
		ac = ao
		goto n
	}
	eZ = ao + 1
	if c == 0 {
		ac = eZ
		goto n
	}
	if uint32(g) < 3 {
		e1 = 0
		goto bz
	}
	cU = 0
bA:
	bn = ab + cU
	qC = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	bo = aC + cU
	qD = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	*(*uint8)(unsafe.Add(a, uint32(bn))) = uint8(qD)
	*(*uint8)(unsafe.Add(a, uint32(bo))) = uint8(qC)
	ju = 1
	jv = bn + ju
	qE = int32(*(*uint8)(unsafe.Add(a, uint32(jv))))
	jw = bo + ju
	qF = int32(*(*uint8)(unsafe.Add(a, uint32(jw))))
	*(*uint8)(unsafe.Add(a, uint32(jv))) = uint8(qF)
	*(*uint8)(unsafe.Add(a, uint32(jw))) = uint8(qE)
	jx = 2
	jy = bn + jx
	qG = int32(*(*uint8)(unsafe.Add(a, uint32(jy))))
	jz = bo + jx
	qH = int32(*(*uint8)(unsafe.Add(a, uint32(jz))))
	*(*uint8)(unsafe.Add(a, uint32(jy))) = uint8(qH)
	*(*uint8)(unsafe.Add(a, uint32(jz))) = uint8(qG)
	jA = 3
	jB = bn + jA
	qI = int32(*(*uint8)(unsafe.Add(a, uint32(jB))))
	jC = bo + jA
	qJ = int32(*(*uint8)(unsafe.Add(a, uint32(jC))))
	*(*uint8)(unsafe.Add(a, uint32(jB))) = uint8(qJ)
	*(*uint8)(unsafe.Add(a, uint32(jC))) = uint8(qI)
	e0 = cU + 4
	if i != e0 {
		cU = e0
		goto bA
	}
	if d == 0 {
		ac = eZ
		goto n
	}
	e1 = e0
bz:
	cV = b + (e1 + cT)
	cW = b + (e1 + eY)
	jD = d
bB:
	qK = int32(*(*uint8)(unsafe.Add(a, uint32(cV))))
	qL = int32(*(*uint8)(unsafe.Add(a, uint32(cW))))
	*(*uint8)(unsafe.Add(a, uint32(cV))) = uint8(qL)
	*(*uint8)(unsafe.Add(a, uint32(cW))) = uint8(qK)
	jE = 1
	jF = jD + -1
	if jF != 0 {
		cV = cV + jE
		cW = cW + jE
		jD = jF
		goto bB
	}
	ac = eZ
n:
	jG = (cA + 1) * c
	jH = b + jG
	qM = m.T0[e].(func(*base.Module, int32, int32) int32)(m, jH, ab)
	a = m.M
	if qM < 0 {
		goto bC
	}
	qN = m.T0[e].(func(*base.Module, int32, int32) int32)(m, ab, aC)
	a = m.M
	if 0 <= qN {
		ad = ac
		K = Y
		N = V
		goto c
	}
	jI = ac + 1
	if c != 0 {
		e4 = jI
		goto z
	}
	jJ = 0
	ad = jI
	K = jJ
	N = jJ
	goto c
y:
	cC = b + (eI + V)
	cD = b + (eI + eG)
	ik = d
bD:
	pC = int32(*(*uint8)(unsafe.Add(a, uint32(cC))))
	pD = int32(*(*uint8)(unsafe.Add(a, uint32(cD))))
	*(*uint8)(unsafe.Add(a, uint32(cC))) = uint8(pD)
	*(*uint8)(unsafe.Add(a, uint32(cD))) = uint8(pC)
	eJ = 1
	il = ik + -1
	if il != 0 {
		cC = cC + eJ
		cD = cD + eJ
		ik = il
		goto bD
	}
	X = eJ
	goto l
bE:
	p1 = m.T0[e].(func(*base.Module, int32, int32) int32)(m, W, aA)
	a = m.M
	if p1 < 0 {
		goto bF
	}
	iO = io
bG:
	an = iO
	goto f
A:
	if uint32(g) < 3 {
		eO = 0
		goto bH
	}
	cH = 0
bI:
	bf = W + cH
	pR = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	bg = aA + cH
	pS = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	*(*uint8)(unsafe.Add(a, uint32(bf))) = uint8(pS)
	*(*uint8)(unsafe.Add(a, uint32(bg))) = uint8(pR)
	iC = 1
	iD = bf + iC
	pT = int32(*(*uint8)(unsafe.Add(a, uint32(iD))))
	iE = bg + iC
	pU = int32(*(*uint8)(unsafe.Add(a, uint32(iE))))
	*(*uint8)(unsafe.Add(a, uint32(iD))) = uint8(pU)
	*(*uint8)(unsafe.Add(a, uint32(iE))) = uint8(pT)
	iF = 2
	iG = bf + iF
	pV = int32(*(*uint8)(unsafe.Add(a, uint32(iG))))
	iH = bg + iF
	pW = int32(*(*uint8)(unsafe.Add(a, uint32(iH))))
	*(*uint8)(unsafe.Add(a, uint32(iG))) = uint8(pW)
	*(*uint8)(unsafe.Add(a, uint32(iH))) = uint8(pV)
	iI = 3
	iJ = bf + iI
	pX = int32(*(*uint8)(unsafe.Add(a, uint32(iJ))))
	iK = bg + iI
	pY = int32(*(*uint8)(unsafe.Add(a, uint32(iK))))
	*(*uint8)(unsafe.Add(a, uint32(iJ))) = uint8(pY)
	*(*uint8)(unsafe.Add(a, uint32(iK))) = uint8(pX)
	eN = cH + 4
	if i != eN {
		cH = eN
		goto bI
	}
	if d == 0 {
		an = eM
		goto f
	}
	eO = eN
bH:
	cI = b + (eO + V)
	cJ = b + (eO + eG)
	iL = d
bJ:
	pZ = int32(*(*uint8)(unsafe.Add(a, uint32(cI))))
	p0 = int32(*(*uint8)(unsafe.Add(a, uint32(cJ))))
	*(*uint8)(unsafe.Add(a, uint32(cI))) = uint8(p0)
	*(*uint8)(unsafe.Add(a, uint32(cJ))) = uint8(pZ)
	iM = 1
	iN = iL + -1
	if iN != 0 {
		cI = cI + iM
		cJ = cJ + iM
		iL = iN
		goto bJ
	}
	an = eM
	goto f
B:
	pQ = m.T0[e].(func(*base.Module, int32, int32) int32)(m, W, aA)
	a = m.M
	if -1 < pQ {
		an = io
		goto f
	}
	eM = X | 2
	goto A
C:
	cF = b + (eL + im)
	cG = b + (eL + V)
	iz = d
bK:
	pO = int32(*(*uint8)(unsafe.Add(a, uint32(cF))))
	pP = int32(*(*uint8)(unsafe.Add(a, uint32(cG))))
	*(*uint8)(unsafe.Add(a, uint32(cF))) = uint8(pP)
	*(*uint8)(unsafe.Add(a, uint32(cG))) = uint8(pO)
	iA = 1
	iB = iz + -1
	if iB != 0 {
		cF = cF + iA
		cG = cG + iA
		iz = iB
		goto bK
	}
	goto B
bL:
	if d == 0 {
		goto B
	}
	eL = eK
	goto C
bt:
	iy = X + 1
	if c == 0 {
		an = iy
		goto f
	}
	eM = iy
	goto A
bs:
	io = X + 1
	if c == 0 {
		goto bE
	}
	if uint32(g) < 3 {
		eL = 0
		goto C
	}
	cE = 0
bM:
	bd = in + cE
	pG = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	be = W + cE
	pH = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	*(*uint8)(unsafe.Add(a, uint32(bd))) = uint8(pH)
	*(*uint8)(unsafe.Add(a, uint32(be))) = uint8(pG)
	ip = 1
	iq = bd + ip
	pI = int32(*(*uint8)(unsafe.Add(a, uint32(iq))))
	ir = be + ip
	pJ = int32(*(*uint8)(unsafe.Add(a, uint32(ir))))
	*(*uint8)(unsafe.Add(a, uint32(iq))) = uint8(pJ)
	*(*uint8)(unsafe.Add(a, uint32(ir))) = uint8(pI)
	is = 2
	it = bd + is
	pK = int32(*(*uint8)(unsafe.Add(a, uint32(it))))
	iu = be + is
	pL = int32(*(*uint8)(unsafe.Add(a, uint32(iu))))
	*(*uint8)(unsafe.Add(a, uint32(it))) = uint8(pL)
	*(*uint8)(unsafe.Add(a, uint32(iu))) = uint8(pK)
	iv = 3
	iw = bd + iv
	pM = int32(*(*uint8)(unsafe.Add(a, uint32(iw))))
	ix = be + iv
	pN = int32(*(*uint8)(unsafe.Add(a, uint32(ix))))
	*(*uint8)(unsafe.Add(a, uint32(iw))) = uint8(pN)
	*(*uint8)(unsafe.Add(a, uint32(ix))) = uint8(pM)
	eK = cE + 4
	if i != eK {
		cE = eK
		goto bM
	}
	goto bL
bF:
	iO = X | 2
	goto bG
bN:
	qA = m.T0[e].(func(*base.Module, int32, int32) int32)(m, Z, aB)
	a = m.M
	if qA < 0 {
		goto bO
	}
	jt = i3
bP:
	ao = jt
	goto g
D:
	if uint32(g) < 3 {
		eX = 0
		goto bQ
	}
	cQ = 0
bR:
	bl = Z + cQ
	qq = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	bm = aB + cQ
	qr = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	*(*uint8)(unsafe.Add(a, uint32(bl))) = uint8(qr)
	*(*uint8)(unsafe.Add(a, uint32(bm))) = uint8(qq)
	jh = 1
	ji = bl + jh
	qs = int32(*(*uint8)(unsafe.Add(a, uint32(ji))))
	jj = bm + jh
	qt = int32(*(*uint8)(unsafe.Add(a, uint32(jj))))
	*(*uint8)(unsafe.Add(a, uint32(ji))) = uint8(qt)
	*(*uint8)(unsafe.Add(a, uint32(jj))) = uint8(qs)
	jk = 2
	jl = bl + jk
	qu = int32(*(*uint8)(unsafe.Add(a, uint32(jl))))
	jm = bm + jk
	qv = int32(*(*uint8)(unsafe.Add(a, uint32(jm))))
	*(*uint8)(unsafe.Add(a, uint32(jl))) = uint8(qv)
	*(*uint8)(unsafe.Add(a, uint32(jm))) = uint8(qu)
	jn = 3
	jo = bl + jn
	qw = int32(*(*uint8)(unsafe.Add(a, uint32(jo))))
	jp = bm + jn
	qx = int32(*(*uint8)(unsafe.Add(a, uint32(jp))))
	*(*uint8)(unsafe.Add(a, uint32(jo))) = uint8(qx)
	*(*uint8)(unsafe.Add(a, uint32(jp))) = uint8(qw)
	eW = cQ + 4
	if i != eW {
		cQ = eW
		goto bR
	}
	if d == 0 {
		ao = eV
		goto g
	}
	eX = eW
bQ:
	cR = b + (eX + Y)
	cS = b + (eX + eP)
	jq = d
bS:
	qy = int32(*(*uint8)(unsafe.Add(a, uint32(cR))))
	qz = int32(*(*uint8)(unsafe.Add(a, uint32(cS))))
	*(*uint8)(unsafe.Add(a, uint32(cR))) = uint8(qz)
	*(*uint8)(unsafe.Add(a, uint32(cS))) = uint8(qy)
	jr = 1
	js = jq + -1
	if js != 0 {
		cR = cR + jr
		cS = cS + jr
		jq = js
		goto bS
	}
	ao = eV
	goto g
E:
	qp = m.T0[e].(func(*base.Module, int32, int32) int32)(m, Z, aB)
	a = m.M
	if -1 < qp {
		ao = i3
		goto g
	}
	eV = aa + 2
	goto D
F:
	cO = b + (eU + i1)
	cP = b + (eU + Y)
	je = d
bT:
	qn = int32(*(*uint8)(unsafe.Add(a, uint32(cO))))
	qo = int32(*(*uint8)(unsafe.Add(a, uint32(cP))))
	*(*uint8)(unsafe.Add(a, uint32(cO))) = uint8(qo)
	*(*uint8)(unsafe.Add(a, uint32(cP))) = uint8(qn)
	jf = 1
	jg = je + -1
	if jg != 0 {
		cO = cO + jf
		cP = cP + jf
		je = jg
		goto bT
	}
	goto E
bU:
	if d == 0 {
		goto E
	}
	eU = eT
	goto F
by:
	jd = aa + 1
	if c == 0 {
		ao = jd
		goto g
	}
	eV = jd
	goto D
bx:
	i3 = aa + 1
	if c == 0 {
		goto bN
	}
	if uint32(g) < 3 {
		eU = 0
		goto F
	}
	cN = 0
bV:
	bj = i2 + cN
	qf = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	bk = Z + cN
	qg = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	*(*uint8)(unsafe.Add(a, uint32(bj))) = uint8(qg)
	*(*uint8)(unsafe.Add(a, uint32(bk))) = uint8(qf)
	i4 = 1
	i5 = bj + i4
	qh = int32(*(*uint8)(unsafe.Add(a, uint32(i5))))
	i6 = bk + i4
	qi = int32(*(*uint8)(unsafe.Add(a, uint32(i6))))
	*(*uint8)(unsafe.Add(a, uint32(i5))) = uint8(qi)
	*(*uint8)(unsafe.Add(a, uint32(i6))) = uint8(qh)
	i7 = 2
	i8 = bj + i7
	qj = int32(*(*uint8)(unsafe.Add(a, uint32(i8))))
	i9 = bk + i7
	qk = int32(*(*uint8)(unsafe.Add(a, uint32(i9))))
	*(*uint8)(unsafe.Add(a, uint32(i8))) = uint8(qk)
	*(*uint8)(unsafe.Add(a, uint32(i9))) = uint8(qj)
	ja = 3
	jb = bj + ja
	ql = int32(*(*uint8)(unsafe.Add(a, uint32(jb))))
	jc = bk + ja
	qm = int32(*(*uint8)(unsafe.Add(a, uint32(jc))))
	*(*uint8)(unsafe.Add(a, uint32(jb))) = uint8(qm)
	*(*uint8)(unsafe.Add(a, uint32(jc))) = uint8(ql)
	eT = cN + 4
	if i != eT {
		cN = eT
		goto bV
	}
	goto bU
bO:
	jt = aa + 2
	goto bP
G:
	c1 = b + (e6 + cT)
	c2 = b + (e6 + eY)
	j8 = d
bW:
	q8 = int32(*(*uint8)(unsafe.Add(a, uint32(c1))))
	q9 = int32(*(*uint8)(unsafe.Add(a, uint32(c2))))
	*(*uint8)(unsafe.Add(a, uint32(c1))) = uint8(q9)
	*(*uint8)(unsafe.Add(a, uint32(c2))) = uint8(q8)
	j9 = 1
	ka = j8 + -1
	if ka != 0 {
		c1 = c1 + j9
		c2 = c2 + j9
		j8 = ka
		goto bW
	}
	ad = e4
	K = Y
	N = V
	goto c
bX:
	if d == 0 {
		ad = e4
		K = Y
		N = V
		goto c
	}
	e6 = e5
	goto G
bY:
	j6 = 0
	q7 = m.T0[e].(func(*base.Module, int32, int32) int32)(m, ab, aC)
	a = m.M
	if q7 < j6 {
		goto bZ
	}
	j7 = jK
b0:
	ad = j7
	K = 0
	N = j6
	goto c
z:
	if uint32(g) < 3 {
		e6 = 0
		goto G
	}
	c0 = 0
b1:
	br = ab + c0
	qZ = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	bs = aC + c0
	q0 = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	*(*uint8)(unsafe.Add(a, uint32(br))) = uint8(q0)
	*(*uint8)(unsafe.Add(a, uint32(bs))) = uint8(qZ)
	jX = 1
	jY = br + jX
	q1 = int32(*(*uint8)(unsafe.Add(a, uint32(jY))))
	jZ = bs + jX
	q2 = int32(*(*uint8)(unsafe.Add(a, uint32(jZ))))
	*(*uint8)(unsafe.Add(a, uint32(jY))) = uint8(q2)
	*(*uint8)(unsafe.Add(a, uint32(jZ))) = uint8(q1)
	j0 = 2
	j1 = br + j0
	q3 = int32(*(*uint8)(unsafe.Add(a, uint32(j1))))
	j2 = bs + j0
	q4 = int32(*(*uint8)(unsafe.Add(a, uint32(j2))))
	*(*uint8)(unsafe.Add(a, uint32(j1))) = uint8(q4)
	*(*uint8)(unsafe.Add(a, uint32(j2))) = uint8(q3)
	j3 = 3
	j4 = br + j3
	q5 = int32(*(*uint8)(unsafe.Add(a, uint32(j4))))
	j5 = bs + j3
	q6 = int32(*(*uint8)(unsafe.Add(a, uint32(j5))))
	*(*uint8)(unsafe.Add(a, uint32(j4))) = uint8(q6)
	*(*uint8)(unsafe.Add(a, uint32(j5))) = uint8(q5)
	e5 = c0 + 4
	if i != e5 {
		c0 = e5
		goto b1
	}
	goto bX
bC:
	jK = ac + 1
	if c == 0 {
		goto bY
	}
	if uint32(g) < 3 {
		e3 = 0
		goto b2
	}
	cX = 0
b3:
	bp = jH + cX
	qO = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	bq = ab + cX
	qP = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	*(*uint8)(unsafe.Add(a, uint32(bp))) = uint8(qP)
	*(*uint8)(unsafe.Add(a, uint32(bq))) = uint8(qO)
	jL = 1
	jM = bp + jL
	qQ = int32(*(*uint8)(unsafe.Add(a, uint32(jM))))
	jN = bq + jL
	qR = int32(*(*uint8)(unsafe.Add(a, uint32(jN))))
	*(*uint8)(unsafe.Add(a, uint32(jM))) = uint8(qR)
	*(*uint8)(unsafe.Add(a, uint32(jN))) = uint8(qQ)
	jO = 2
	jP = bp + jO
	qS = int32(*(*uint8)(unsafe.Add(a, uint32(jP))))
	jQ = bq + jO
	qT = int32(*(*uint8)(unsafe.Add(a, uint32(jQ))))
	*(*uint8)(unsafe.Add(a, uint32(jP))) = uint8(qT)
	*(*uint8)(unsafe.Add(a, uint32(jQ))) = uint8(qS)
	jR = 3
	jS = bp + jR
	qU = int32(*(*uint8)(unsafe.Add(a, uint32(jS))))
	jT = bq + jR
	qV = int32(*(*uint8)(unsafe.Add(a, uint32(jT))))
	*(*uint8)(unsafe.Add(a, uint32(jS))) = uint8(qV)
	*(*uint8)(unsafe.Add(a, uint32(jT))) = uint8(qU)
	e2 = cX + 4
	if i != e2 {
		cX = e2
		goto b3
	}
	if d == 0 {
		goto b4
	}
	e3 = e2
b2:
	cY = b + (e3 + jG)
	cZ = b + (e3 + cT)
	jU = d
b5:
	qW = int32(*(*uint8)(unsafe.Add(a, uint32(cY))))
	qX = int32(*(*uint8)(unsafe.Add(a, uint32(cZ))))
	*(*uint8)(unsafe.Add(a, uint32(cY))) = uint8(qX)
	*(*uint8)(unsafe.Add(a, uint32(cZ))) = uint8(qW)
	jV = 1
	jW = jU + -1
	if jW != 0 {
		cY = cY + jV
		cZ = cZ + jV
		jU = jW
		goto b5
	}
b4:
	qY = m.T0[e].(func(*base.Module, int32, int32) int32)(m, ab, aC)
	a = m.M
	if !(qY <= -1) {
		ad = jK
		K = Y
		N = V
		goto c
	}
	e4 = ac + 2
	goto z
bZ:
	j7 = ac + 2
	goto b0
b6:
	rI = m.T0[e].(func(*base.Module, int32, int32) int32)(m, ae, aD)
	a = m.M
	if rI < 0 {
		goto b7
	}
	kP = kp
b8:
	aE = kP
	goto e
H:
	if uint32(g) < 3 {
		fe = 0
		goto b9
	}
	c9 = 0
ca:
	bx = ae + c9
	ry = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	by = aD + c9
	rz = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	*(*uint8)(unsafe.Add(a, uint32(bx))) = uint8(rz)
	*(*uint8)(unsafe.Add(a, uint32(by))) = uint8(ry)
	kD = 1
	kE = bx + kD
	rA = int32(*(*uint8)(unsafe.Add(a, uint32(kE))))
	kF = by + kD
	rB = int32(*(*uint8)(unsafe.Add(a, uint32(kF))))
	*(*uint8)(unsafe.Add(a, uint32(kE))) = uint8(rB)
	*(*uint8)(unsafe.Add(a, uint32(kF))) = uint8(rA)
	kG = 2
	kH = bx + kG
	rC = int32(*(*uint8)(unsafe.Add(a, uint32(kH))))
	kI = by + kG
	rD = int32(*(*uint8)(unsafe.Add(a, uint32(kI))))
	*(*uint8)(unsafe.Add(a, uint32(kH))) = uint8(rD)
	*(*uint8)(unsafe.Add(a, uint32(kI))) = uint8(rC)
	kJ = 3
	kK = bx + kJ
	rE = int32(*(*uint8)(unsafe.Add(a, uint32(kK))))
	kL = by + kJ
	rF = int32(*(*uint8)(unsafe.Add(a, uint32(kL))))
	*(*uint8)(unsafe.Add(a, uint32(kK))) = uint8(rF)
	*(*uint8)(unsafe.Add(a, uint32(kL))) = uint8(rE)
	fd = c9 + 4
	if i != fd {
		c9 = fd
		goto ca
	}
	if d == 0 {
		aE = fc
		goto e
	}
	fe = fd
b9:
	da = b + (K + fe)
	db = b + (N + fe)
	kM = d
cb:
	rG = int32(*(*uint8)(unsafe.Add(a, uint32(da))))
	rH = int32(*(*uint8)(unsafe.Add(a, uint32(db))))
	*(*uint8)(unsafe.Add(a, uint32(da))) = uint8(rH)
	*(*uint8)(unsafe.Add(a, uint32(db))) = uint8(rG)
	kN = 1
	kO = kM + -1
	if kO != 0 {
		da = da + kN
		db = db + kN
		kM = kO
		goto cb
	}
	aE = fc
	goto e
I:
	rx = m.T0[e].(func(*base.Module, int32, int32) int32)(m, ae, aD)
	a = m.M
	if -1 < rx {
		aE = kp
		goto e
	}
	fc = af + 2
	goto H
J:
	c7 = b + (fb + kn)
	c8 = b + (K + fb)
	kA = d
cc:
	rv = int32(*(*uint8)(unsafe.Add(a, uint32(c7))))
	rw = int32(*(*uint8)(unsafe.Add(a, uint32(c8))))
	*(*uint8)(unsafe.Add(a, uint32(c7))) = uint8(rw)
	*(*uint8)(unsafe.Add(a, uint32(c8))) = uint8(rv)
	kB = 1
	kC = kA + -1
	if kC != 0 {
		c7 = c7 + kB
		c8 = c8 + kB
		kA = kC
		goto cc
	}
	goto I
cd:
	if d == 0 {
		goto I
	}
	fb = fa
	goto J
aZ:
	kz = af + 1
	if c == 0 {
		aE = kz
		goto e
	}
	fc = kz
	goto H
aY:
	kp = af + 1
	if c == 0 {
		goto b6
	}
	if uint32(g) < 3 {
		fb = 0
		goto J
	}
	c6 = 0
ce:
	bv = ko + c6
	rn = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	bw = ae + c6
	ro = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	*(*uint8)(unsafe.Add(a, uint32(bv))) = uint8(ro)
	*(*uint8)(unsafe.Add(a, uint32(bw))) = uint8(rn)
	kq = 1
	kr = bv + kq
	rp = int32(*(*uint8)(unsafe.Add(a, uint32(kr))))
	ks = bw + kq
	rq = int32(*(*uint8)(unsafe.Add(a, uint32(ks))))
	*(*uint8)(unsafe.Add(a, uint32(kr))) = uint8(rq)
	*(*uint8)(unsafe.Add(a, uint32(ks))) = uint8(rp)
	kt = 2
	ku = bv + kt
	rr = int32(*(*uint8)(unsafe.Add(a, uint32(ku))))
	kv = bw + kt
	rs = int32(*(*uint8)(unsafe.Add(a, uint32(kv))))
	*(*uint8)(unsafe.Add(a, uint32(ku))) = uint8(rs)
	*(*uint8)(unsafe.Add(a, uint32(kv))) = uint8(rr)
	kw = 3
	kx = bv + kw
	rt = int32(*(*uint8)(unsafe.Add(a, uint32(kx))))
	ky = bw + kw
	ru = int32(*(*uint8)(unsafe.Add(a, uint32(ky))))
	*(*uint8)(unsafe.Add(a, uint32(kx))) = uint8(ru)
	*(*uint8)(unsafe.Add(a, uint32(ky))) = uint8(rt)
	fa = c6 + 4
	if i != fa {
		c6 = fa
		goto ce
	}
	goto cd
b7:
	kP = af + 2
	goto b8
u:
	if aj&ay&1 == 0 {
		dg = fh
		goto v
	}
	rT = Fn454(m, h, k, n+48)
	a = m.M
	if rT&1 != 0 {
		y = b
		z = c
		A = e
		r = L
		s = n
		B = p
		C = d
		D = i
		E = g
		F = H
		G = I
		t = J
		goto a
	}
	dg = fh
	goto v
a0:
	ff = k + -1
	if c == 0 {
		goto cf
	}
	kQ = ff
	kR = h
	dc = b + c*h
	dd = b + c*ff
cg:
	if uint32(g) < 3 {
		k1 = 0
		goto ch
	}
	de = 0
ci:
	bz = dc + de
	rJ = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	bA = dd + de
	rK = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	*(*uint8)(unsafe.Add(a, uint32(bz))) = uint8(rK)
	*(*uint8)(unsafe.Add(a, uint32(bA))) = uint8(rJ)
	kS = 1
	kT = bz + kS
	rL = int32(*(*uint8)(unsafe.Add(a, uint32(kT))))
	kU = bA + kS
	rM = int32(*(*uint8)(unsafe.Add(a, uint32(kU))))
	*(*uint8)(unsafe.Add(a, uint32(kT))) = uint8(rM)
	*(*uint8)(unsafe.Add(a, uint32(kU))) = uint8(rL)
	kV = 2
	kW = bz + kV
	rN = int32(*(*uint8)(unsafe.Add(a, uint32(kW))))
	kX = bA + kV
	rO = int32(*(*uint8)(unsafe.Add(a, uint32(kX))))
	*(*uint8)(unsafe.Add(a, uint32(kW))) = uint8(rO)
	*(*uint8)(unsafe.Add(a, uint32(kX))) = uint8(rN)
	kY = 3
	kZ = bz + kY
	rP = int32(*(*uint8)(unsafe.Add(a, uint32(kZ))))
	k0 = bA + kY
	rQ = int32(*(*uint8)(unsafe.Add(a, uint32(k0))))
	*(*uint8)(unsafe.Add(a, uint32(kZ))) = uint8(rQ)
	*(*uint8)(unsafe.Add(a, uint32(k0))) = uint8(rP)
	fg = de + 4
	if i != fg {
		de = fg
		goto ci
	}
	if d == 0 {
		goto cj
	}
	k1 = fg
ch:
	df = k1
	k2 = d
ck:
	k3 = dc + df
	rR = int32(*(*uint8)(unsafe.Add(a, uint32(k3))))
	k4 = dd + df
	rS = int32(*(*uint8)(unsafe.Add(a, uint32(k4))))
	*(*uint8)(unsafe.Add(a, uint32(k3))) = uint8(rS)
	*(*uint8)(unsafe.Add(a, uint32(k4))) = uint8(rR)
	k5 = k2 + -1
	if k5 != 0 {
		df = df + 1
		k2 = k5
		goto ck
	}
cj:
	k6 = kR + 1
	k7 = kQ + -1
	if uint32(k6) < uint32(k7) {
		kQ = k7
		kR = k6
		dc = dc + c
		dd = dd + p
		goto cg
	}
cf:
	fh = ff - h7
	goto u
a1:
	fi = dg * c
	k8 = b + fi
	rU = m.T0[e].(func(*base.Module, int32, int32) int32)(m, b+(h+-1)*c, k8)
	a = m.M
	if rU < 0 {
		ft = fi
		goto a2
	}
	k9 = h * c
	bB = b + k9
	if c != 0 {
		goto cl
	}
	la = k
	dh = h
cm:
	di = la + -1
	if uint32(di) < uint32(dh) {
		goto cn
	}
	fj = di
co:
	dj = dh
cp:
	if fj == dj {
		goto aG
	}
	dk = dj + 1
	rV = m.T0[e].(func(*base.Module, int32, int32) int32)(m, bB, b)
	a = m.M
	if -1 < rV {
		dj = dk
		goto cp
	}
	lb = dj + 0
	if uint32(di) <= uint32(lb) {
		aN = b
		av = k
		aO = c
		aP = e
		aQ = L
		aR = n
		b3 = am
		aS = p
		aT = d
		aU = i
		aV = g
		aW = H
		aX = I
		aY = J
		b4 = ay
		b5 = aj
		aZ = ak
		aw = dk
		goto d
	}
	fk = di
cq:
	rW = m.T0[e].(func(*base.Module, int32, int32) int32)(m, bB, b)
	a = m.M
	if -1 < rW {
		la = fk
		dh = dk
		goto cm
	}
	lc = fk + -1
	if uint32(lc) <= uint32(lb) {
		aN = b
		av = k
		aO = c
		aP = e
		aQ = L
		aR = n
		b3 = am
		aS = p
		aT = d
		aU = i
		aV = g
		aW = H
		aX = I
		aY = J
		b4 = ay
		b5 = aj
		aZ = ak
		aw = dk
		goto d
	}
	fk = lc
	goto cq
cl:
	rX = base.B2i32(uint32(g) < 3)
	if uint32(g) < 3 {
		fm = 0
		goto K
	}
	dl = 0
cr:
	bC = bB + dl
	rY = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	bD = k8 + dl
	rZ = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	*(*uint8)(unsafe.Add(a, uint32(bC))) = uint8(rZ)
	*(*uint8)(unsafe.Add(a, uint32(bD))) = uint8(rY)
	ld = 1
	le = bC + ld
	r0 = int32(*(*uint8)(unsafe.Add(a, uint32(le))))
	lf = bD + ld
	r1 = int32(*(*uint8)(unsafe.Add(a, uint32(lf))))
	*(*uint8)(unsafe.Add(a, uint32(le))) = uint8(r1)
	*(*uint8)(unsafe.Add(a, uint32(lf))) = uint8(r0)
	lg = 2
	lh = bC + lg
	r2 = int32(*(*uint8)(unsafe.Add(a, uint32(lh))))
	li = bD + lg
	r3 = int32(*(*uint8)(unsafe.Add(a, uint32(li))))
	*(*uint8)(unsafe.Add(a, uint32(lh))) = uint8(r3)
	*(*uint8)(unsafe.Add(a, uint32(li))) = uint8(r2)
	lj = 3
	lk = bC + lj
	r4 = int32(*(*uint8)(unsafe.Add(a, uint32(lk))))
	ll = bD + lj
	r5 = int32(*(*uint8)(unsafe.Add(a, uint32(ll))))
	*(*uint8)(unsafe.Add(a, uint32(lk))) = uint8(r5)
	*(*uint8)(unsafe.Add(a, uint32(ll))) = uint8(r4)
	fl = dl + 4
	if i != fl {
		dl = fl
		goto cr
	}
	if d != 0 {
		fm = fl
		goto K
	}
cs:
	ap = h
	fn = k
L:
	bE = fn + -1
	if uint32(bE) < uint32(ap) {
		goto ct
	}
	lp = bE
cu:
	lq = c * (ap + 1)
	fo = b
	bF = ap
	fp = b + lq
cv:
	if lp == bF {
		goto M
	}
	fq = bF + 1
	lr = fo + c
	r8 = m.T0[e].(func(*base.Module, int32, int32) int32)(m, bB, fo+lq)
	a = m.M
	if -1 < r8 {
		fo = lr
		bF = fq
		fp = fp + c
		goto cv
	}
	ls = bF + 0
	if uint32(bE) <= uint32(ls) {
		goto M
	}
	bG = b + c*bE
	do = bE
cw:
	r9 = m.T0[e].(func(*base.Module, int32, int32) int32)(m, bB, bG)
	a = m.M
	if 0 <= r9 {
		goto cx
	}
	lt = do + -1
	if uint32(ls) < uint32(lt) {
		bG = bG + p
		do = lt
		goto cw
	}
M:
	aN = b
	av = k
	aO = c
	aP = e
	aQ = L
	aR = n
	b3 = am
	aS = p
	aT = d
	aU = i
	aV = g
	aW = H
	aX = I
	aY = J
	b4 = ay
	b5 = aj
	aZ = ak
	aw = bF + 1
	goto d
cn:
	fj = dh
	goto co
K:
	dm = b + (fm + k9)
	dn = b + (fm + fi)
	lm = d
cy:
	r6 = int32(*(*uint8)(unsafe.Add(a, uint32(dm))))
	r7 = int32(*(*uint8)(unsafe.Add(a, uint32(dn))))
	*(*uint8)(unsafe.Add(a, uint32(dm))) = uint8(r7)
	*(*uint8)(unsafe.Add(a, uint32(dn))) = uint8(r6)
	ln = 1
	lo = lm + -1
	if lo != 0 {
		dm = dm + ln
		dn = dn + ln
		lm = lo
		goto cy
	}
	goto cs
ct:
	lp = ap
	goto cu
cx:
	if uint32(g) < 3 {
		fs = 0
		goto cz
	}
	dp = 0
cA:
	bH = lr + c*ap + dp
	sa = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	bI = bG + dp
	sb = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	*(*uint8)(unsafe.Add(a, uint32(bH))) = uint8(sb)
	*(*uint8)(unsafe.Add(a, uint32(bI))) = uint8(sa)
	lu = 1
	lv = bH + lu
	sc = int32(*(*uint8)(unsafe.Add(a, uint32(lv))))
	lw = bI + lu
	sd = int32(*(*uint8)(unsafe.Add(a, uint32(lw))))
	*(*uint8)(unsafe.Add(a, uint32(lv))) = uint8(sd)
	*(*uint8)(unsafe.Add(a, uint32(lw))) = uint8(sc)
	lx = 2
	ly = bH + lx
	se = int32(*(*uint8)(unsafe.Add(a, uint32(ly))))
	lz = bI + lx
	sf = int32(*(*uint8)(unsafe.Add(a, uint32(lz))))
	*(*uint8)(unsafe.Add(a, uint32(ly))) = uint8(sf)
	*(*uint8)(unsafe.Add(a, uint32(lz))) = uint8(se)
	lA = 3
	lB = bH + lA
	sg = int32(*(*uint8)(unsafe.Add(a, uint32(lB))))
	lC = bI + lA
	sh = int32(*(*uint8)(unsafe.Add(a, uint32(lC))))
	*(*uint8)(unsafe.Add(a, uint32(lB))) = uint8(sh)
	*(*uint8)(unsafe.Add(a, uint32(lC))) = uint8(sg)
	fr = dp + 4
	if i != fr {
		dp = fr
		goto cA
	}
	if d == 0 {
		ap = fq
		fn = do
		goto L
	}
	fs = fr
cz:
	dq = bG + fs
	dr = fp + fs
	lD = d
cB:
	si = int32(*(*uint8)(unsafe.Add(a, uint32(dr))))
	sj = int32(*(*uint8)(unsafe.Add(a, uint32(dq))))
	*(*uint8)(unsafe.Add(a, uint32(dr))) = uint8(sj)
	*(*uint8)(unsafe.Add(a, uint32(dq))) = uint8(si)
	lE = 1
	lF = lD + -1
	if lF != 0 {
		dq = dq + lE
		dr = dr + lE
		lD = lF
		goto cB
	}
	ap = fq
	fn = do
	goto L
a9:
	if c == 0 {
		goto N
	}
	mc = aF * c
	if uint32(g) < 3 {
		fG = 0
		goto cC
	}
	dA = 0
cD:
	bQ = lU + bJ + dA
	sG = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	bR = b + mc + dA
	sH = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	*(*uint8)(unsafe.Add(a, uint32(bQ))) = uint8(sH)
	*(*uint8)(unsafe.Add(a, uint32(bR))) = uint8(sG)
	md = 1
	me = bQ + md
	sI = int32(*(*uint8)(unsafe.Add(a, uint32(me))))
	mf = bR + md
	sJ = int32(*(*uint8)(unsafe.Add(a, uint32(mf))))
	*(*uint8)(unsafe.Add(a, uint32(me))) = uint8(sJ)
	*(*uint8)(unsafe.Add(a, uint32(mf))) = uint8(sI)
	mg = 2
	mh = bQ + mg
	sK = int32(*(*uint8)(unsafe.Add(a, uint32(mh))))
	mi = bR + mg
	sL = int32(*(*uint8)(unsafe.Add(a, uint32(mi))))
	*(*uint8)(unsafe.Add(a, uint32(mh))) = uint8(sL)
	*(*uint8)(unsafe.Add(a, uint32(mi))) = uint8(sK)
	mj = 3
	mk = bQ + mj
	sM = int32(*(*uint8)(unsafe.Add(a, uint32(mk))))
	ml = bR + mj
	sN = int32(*(*uint8)(unsafe.Add(a, uint32(ml))))
	*(*uint8)(unsafe.Add(a, uint32(mk))) = uint8(sN)
	*(*uint8)(unsafe.Add(a, uint32(ml))) = uint8(sM)
	fF = dA + 4
	if i != fF {
		dA = fF
		goto cD
	}
	if d == 0 {
		goto N
	}
	fG = fF
cC:
	dB = fx + fG
	dC = b + (fG + mc)
	mm = d
cE:
	sO = int32(*(*uint8)(unsafe.Add(a, uint32(dB))))
	sP = int32(*(*uint8)(unsafe.Add(a, uint32(dC))))
	*(*uint8)(unsafe.Add(a, uint32(dB))) = uint8(sP)
	*(*uint8)(unsafe.Add(a, uint32(dC))) = uint8(sO)
	mn = 1
	mo = mm + -1
	if mo != 0 {
		dB = dB + mn
		dC = dC + mn
		mm = mo
		goto cE
	}
N:
	dD = aF + -1
	if uint32(dD) < uint32(dw) {
		dY = dD
		goto O
	}
	dE = 0
	dF = dE
	ag = dE
	fH = dD
	aq = dw
	fI = dw
	ar = dD
	fJ = dE
	fK = dE
cF:
	dG = ar - aq + 1
	if dF == 0 {
		goto cG
	}
	mp = 0
	if ag == mp {
		goto cH
	}
	aI = dF
	aJ = ag
	as = aq
	bS = 0
o:
	aK = ar - bS
	if uint32(aI) < uint32(aJ) {
		goto cI
	}
	at = aJ
cJ:
	if at == 0 {
		goto P
	}
	if c == 0 {
		goto P
	}
	dO = 0
cK:
	sY = int32(*(*uint8)(unsafe.Add(a, uint32(n+640+fK+dO))))
	mG = (fH - sY) * c
	sZ = int32(*(*uint8)(unsafe.Add(a, uint32(n+576+fJ+dO))))
	mH = (fI + sZ) * c
	if uint32(g) < 3 {
		fY = 0
		goto cL
	}
	dP = 0
cM:
	bT = b + mH + dP
	s0 = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	bU = b + mG + dP
	s1 = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	*(*uint8)(unsafe.Add(a, uint32(bT))) = uint8(s1)
	*(*uint8)(unsafe.Add(a, uint32(bU))) = uint8(s0)
	mI = 1
	mJ = bT + mI
	s2 = int32(*(*uint8)(unsafe.Add(a, uint32(mJ))))
	mK = bU + mI
	s3 = int32(*(*uint8)(unsafe.Add(a, uint32(mK))))
	*(*uint8)(unsafe.Add(a, uint32(mJ))) = uint8(s3)
	*(*uint8)(unsafe.Add(a, uint32(mK))) = uint8(s2)
	mL = 2
	mM = bT + mL
	s4 = int32(*(*uint8)(unsafe.Add(a, uint32(mM))))
	mN = bU + mL
	s5 = int32(*(*uint8)(unsafe.Add(a, uint32(mN))))
	*(*uint8)(unsafe.Add(a, uint32(mM))) = uint8(s5)
	*(*uint8)(unsafe.Add(a, uint32(mN))) = uint8(s4)
	mO = 3
	mP = bT + mO
	s6 = int32(*(*uint8)(unsafe.Add(a, uint32(mP))))
	mQ = bU + mO
	s7 = int32(*(*uint8)(unsafe.Add(a, uint32(mQ))))
	*(*uint8)(unsafe.Add(a, uint32(mP))) = uint8(s7)
	*(*uint8)(unsafe.Add(a, uint32(mQ))) = uint8(s6)
	fX = dP + 4
	if i != fX {
		dP = fX
		goto cM
	}
	if d == 0 {
		goto cN
	}
	fY = fX
cL:
	dQ = b + (fY + mH)
	dR = b + (fY + mG)
	mR = d
cO:
	s8 = int32(*(*uint8)(unsafe.Add(a, uint32(dQ))))
	s9 = int32(*(*uint8)(unsafe.Add(a, uint32(dR))))
	*(*uint8)(unsafe.Add(a, uint32(dQ))) = uint8(s9)
	*(*uint8)(unsafe.Add(a, uint32(dR))) = uint8(s8)
	mS = 1
	mT = mR + -1
	if mT != 0 {
		dQ = dQ + mS
		dR = dR + mS
		mR = mT
		goto cO
	}
cN:
	mU = dO + 1
	if mU != at {
		dO = mU
		goto cK
	}
P:
	mV = at + fK
	bV = aJ - at
	if bV != 0 {
		goto cP
	}
	mW = 0
cQ:
	mX = at + fJ
	aL = aI - at
	if aL != 0 {
		goto cR
	}
	mY = 0
cS:
	if bV != 0 {
		goto cT
	}
	fZ = aK
cU:
	if aL != 0 {
		goto cV
	}
	f0 = as
cW:
	if uint32(as) <= uint32(aK) {
		dF = aL
		ag = bV
		fH = fZ
		aq = as
		fI = f0
		ar = aK
		fJ = mY
		fK = mW
		goto cF
	}
	if aL == 0 {
		f4 = as
		nh = aK
		goto cX
	}
	if c == 0 {
		goto cY
	}
	dS = b + c*(ar-bS)
	mZ = aL
	m0 = aK
cZ:
	f1 = mZ + -1
	ta = int32(*(*uint8)(unsafe.Add(a, uint32(n+576+mX+f1))))
	m1 = b + (f0+ta)*c
	if uint32(g) < 3 {
		nb = 0
		goto c0
	}
	dT = 0
c1:
	bW = m1 + dT
	tb = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	bX = dS + dT
	tc = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	*(*uint8)(unsafe.Add(a, uint32(bW))) = uint8(tc)
	*(*uint8)(unsafe.Add(a, uint32(bX))) = uint8(tb)
	m2 = 1
	m3 = bW + m2
	td = int32(*(*uint8)(unsafe.Add(a, uint32(m3))))
	m4 = bX + m2
	te = int32(*(*uint8)(unsafe.Add(a, uint32(m4))))
	*(*uint8)(unsafe.Add(a, uint32(m3))) = uint8(te)
	*(*uint8)(unsafe.Add(a, uint32(m4))) = uint8(td)
	m5 = 2
	m6 = bW + m5
	tf = int32(*(*uint8)(unsafe.Add(a, uint32(m6))))
	m7 = bX + m5
	tg = int32(*(*uint8)(unsafe.Add(a, uint32(m7))))
	*(*uint8)(unsafe.Add(a, uint32(m6))) = uint8(tg)
	*(*uint8)(unsafe.Add(a, uint32(m7))) = uint8(tf)
	m8 = 3
	m9 = bW + m8
	th = int32(*(*uint8)(unsafe.Add(a, uint32(m9))))
	na = bX + m8
	ti = int32(*(*uint8)(unsafe.Add(a, uint32(na))))
	*(*uint8)(unsafe.Add(a, uint32(m9))) = uint8(ti)
	*(*uint8)(unsafe.Add(a, uint32(na))) = uint8(th)
	f2 = dT + 4
	if i != f2 {
		dT = f2
		goto c1
	}
	if d == 0 {
		goto c2
	}
	nb = f2
c0:
	dU = nb
	nc = d
c3:
	nd = m1 + dU
	tj = int32(*(*uint8)(unsafe.Add(a, uint32(nd))))
	ne = dS + dU
	tk = int32(*(*uint8)(unsafe.Add(a, uint32(ne))))
	*(*uint8)(unsafe.Add(a, uint32(nd))) = uint8(tk)
	*(*uint8)(unsafe.Add(a, uint32(ne))) = uint8(tj)
	nf = nc + -1
	if nf != 0 {
		dU = dU + 1
		nc = nf
		goto c3
	}
c2:
	ng = m0 + -1
	if f1 != 0 {
		dS = dS + p
		mZ = f1
		m0 = ng
		goto cZ
	}
	f3 = ng
c4:
	f4 = f3 + 1
	nh = f3
cX:
	if bV == 0 {
		dY = nh
		goto O
	}
	dV = b + c*f4
	ni = bV
	f5 = f4
c5:
	f6 = ni + -1
	if c == 0 {
		goto Q
	}
	tl = int32(*(*uint8)(unsafe.Add(a, uint32(n+640+mV+f6))))
	nj = b + (fZ-tl)*c
	if uint32(g) < 3 {
		nt = 0
		goto c6
	}
	dW = 0
c7:
	bY = nj + dW
	tm = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	bZ = dV + dW
	tn = int32(*(*uint8)(unsafe.Add(a, uint32(bZ))))
	*(*uint8)(unsafe.Add(a, uint32(bY))) = uint8(tn)
	*(*uint8)(unsafe.Add(a, uint32(bZ))) = uint8(tm)
	nk = 1
	nl = bY + nk
	to = int32(*(*uint8)(unsafe.Add(a, uint32(nl))))
	nm = bZ + nk
	tp = int32(*(*uint8)(unsafe.Add(a, uint32(nm))))
	*(*uint8)(unsafe.Add(a, uint32(nl))) = uint8(tp)
	*(*uint8)(unsafe.Add(a, uint32(nm))) = uint8(to)
	nn = 2
	no = bY + nn
	tq = int32(*(*uint8)(unsafe.Add(a, uint32(no))))
	np = bZ + nn
	tr = int32(*(*uint8)(unsafe.Add(a, uint32(np))))
	*(*uint8)(unsafe.Add(a, uint32(no))) = uint8(tr)
	*(*uint8)(unsafe.Add(a, uint32(np))) = uint8(tq)
	nq = 3
	nr = bY + nq
	ts = int32(*(*uint8)(unsafe.Add(a, uint32(nr))))
	ns = bZ + nq
	tt = int32(*(*uint8)(unsafe.Add(a, uint32(ns))))
	*(*uint8)(unsafe.Add(a, uint32(nr))) = uint8(tt)
	*(*uint8)(unsafe.Add(a, uint32(ns))) = uint8(ts)
	f7 = dW + 4
	if i != f7 {
		dW = f7
		goto c7
	}
	if d == 0 {
		goto Q
	}
	nt = f7
c6:
	dX = nt
	nu = d
c8:
	nv = nj + dX
	tu = int32(*(*uint8)(unsafe.Add(a, uint32(nv))))
	nw = dV + dX
	tv = int32(*(*uint8)(unsafe.Add(a, uint32(nw))))
	*(*uint8)(unsafe.Add(a, uint32(nv))) = uint8(tv)
	*(*uint8)(unsafe.Add(a, uint32(nw))) = uint8(tu)
	nx = nu + -1
	if nx != 0 {
		dX = dX + 1
		nu = nx
		goto c8
	}
Q:
	if f6 != 0 {
		dV = dV + c
		ni = f6
		f5 = f5 + 1
		goto c5
	}
	dY = f5
O:
	ny = dY * c
	if c == 0 {
		goto R
	}
	if uint32(g) < 3 {
		f9 = 0
		goto c9
	}
	dZ = 0
da:
	b0 = b + ny + dZ
	tw = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	b1 = u + dZ
	tx = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	*(*uint8)(unsafe.Add(a, uint32(b0))) = uint8(tx)
	*(*uint8)(unsafe.Add(a, uint32(b1))) = uint8(tw)
	nz = 1
	nA = b0 + nz
	ty = int32(*(*uint8)(unsafe.Add(a, uint32(nA))))
	nB = b1 + nz
	tz = int32(*(*uint8)(unsafe.Add(a, uint32(nB))))
	*(*uint8)(unsafe.Add(a, uint32(nA))) = uint8(tz)
	*(*uint8)(unsafe.Add(a, uint32(nB))) = uint8(ty)
	nC = 2
	nD = b0 + nC
	tA = int32(*(*uint8)(unsafe.Add(a, uint32(nD))))
	nE = b1 + nC
	tB = int32(*(*uint8)(unsafe.Add(a, uint32(nE))))
	*(*uint8)(unsafe.Add(a, uint32(nD))) = uint8(tB)
	*(*uint8)(unsafe.Add(a, uint32(nE))) = uint8(tA)
	nF = 3
	nG = b0 + nF
	tC = int32(*(*uint8)(unsafe.Add(a, uint32(nG))))
	nH = b1 + nF
	tD = int32(*(*uint8)(unsafe.Add(a, uint32(nH))))
	*(*uint8)(unsafe.Add(a, uint32(nG))) = uint8(tD)
	*(*uint8)(unsafe.Add(a, uint32(nH))) = uint8(tC)
	f8 = dZ + 4
	if i != f8 {
		dZ = f8
		goto da
	}
	if d == 0 {
		goto R
	}
	f9 = f8
c9:
	d0 = b + (ny + f9)
	d1 = b + (f9 + bJ)
	nI = d
db:
	tE = int32(*(*uint8)(unsafe.Add(a, uint32(d0))))
	tF = int32(*(*uint8)(unsafe.Add(a, uint32(d1))))
	*(*uint8)(unsafe.Add(a, uint32(d0))) = uint8(tF)
	*(*uint8)(unsafe.Add(a, uint32(d1))) = uint8(tE)
	nJ = 1
	nK = nI + -1
	if nK != 0 {
		d0 = d0 + nJ
		d1 = d1 + nJ
		nI = nK
		goto db
	}
R:
	b2 = 0
	au = dY
	goto k
h:
	fR = dL + aq
	if O != 0 {
		goto dc
	}
	aI = aH
	aJ = ag
	as = fR
	bS = 0
	goto o
cG:
	fL = 0
	dH = int32(uint32(dG) >> (uint(base.B2i32(ag == fL)) % 32))
	ms = 64
	if uint32(dH) < uint32(ms) {
		goto dd
	}
	aG = ms
de:
	mt = dG - aG
	mu = 64
	if uint32(mt) < uint32(mu) {
		goto df
	}
	mv = mu
dg:
	if ag != 0 {
		goto dh
	}
	dI = mv
di:
	if dH != 0 {
		goto dj
	}
	dL = 0
	aH = fL
	O = dI
	goto h
cH:
	mq = 64
	if uint32(dG) < uint32(mq) {
		goto dk
	}
	mr = mq
dl:
	dL = mp
	aH = dF
	O = mr
	goto h
dk:
	mr = dG
	goto dl
dd:
	aG = dH
	goto de
df:
	mv = mt
	goto dg
dh:
	dI = fL
	goto di
dj:
	mw = 0
	if dH == 1 {
		fP = mw
		fQ = mw
		goto dm
	}
	mx = 1
	my = 0
	dJ = my
	dK = b
	fM = my
dn:
	mz = n + 576
	*(*uint8)(unsafe.Add(a, uint32(mz+fM))) = uint8(dJ)
	sQ = m.T0[e].(func(*base.Module, int32, int32) int32)(m, dK+c*aq, u)
	a = m.M
	mA = -1
	mB = 31
	mC = fM + int32(uint32(sQ^mA)>>(uint(mB)%32))
	sR = dJ + 1
	*(*uint8)(unsafe.Add(a, uint32(mz+mC))) = uint8(sR)
	sS = m.T0[e].(func(*base.Module, int32, int32) int32)(m, dK+c*(aq+mx), u)
	a = m.M
	fN = mC + int32(uint32(sS^mA)>>(uint(mB)%32))
	fO = dJ + 2
	if aG&126 != fO {
		dJ = fO
		dK = dK + H
		fM = fN
		goto dn
	}
	if aG&mx == 0 {
		dL = aG
		aH = fN
		O = dI
		goto h
	}
	fP = fO
	fQ = fN
dm:
	*(*uint8)(unsafe.Add(a, uint32(n+576+fQ))) = uint8(fP)
	sT = m.T0[e].(func(*base.Module, int32, int32) int32)(m, b+(fP+aq)*c, u)
	a = m.M
	dL = aG
	aH = fQ + int32(uint32(sT^-1)>>31)
	O = dI
	goto h
dc:
	if O == 1 {
		fV = 0
		fW = ag
		goto do
	}
	dM = 0
	dN = b
	fS = ag
dp:
	mD = n + 640
	*(*uint8)(unsafe.Add(a, uint32(mD+fS))) = uint8(dM)
	sU = m.T0[e].(func(*base.Module, int32, int32) int32)(m, dN+c*ar, u)
	a = m.M
	mE = 31
	mF = int32(uint32(sU)>>(uint(mE)%32)) + fS
	sV = dM + 1
	*(*uint8)(unsafe.Add(a, uint32(mD+mF))) = uint8(sV)
	sW = m.T0[e].(func(*base.Module, int32, int32) int32)(m, dN+c*(ar+-1), u)
	a = m.M
	fT = int32(uint32(sW)>>(uint(mE)%32)) + mF
	fU = dM + 2
	if O&-2 != fU {
		dM = fU
		dN = dN + I
		fS = fT
		goto dp
	}
	if O&1 == 0 {
		aI = aH
		aJ = fT
		as = fR
		bS = O
		goto o
	}
	fV = fU
	fW = fT
do:
	*(*uint8)(unsafe.Add(a, uint32(n+640+fW))) = uint8(fV)
	sX = m.T0[e].(func(*base.Module, int32, int32) int32)(m, b+(ar-fV)*c, u)
	a = m.M
	aI = aH
	aJ = int32(uint32(sX)>>31) + fW
	as = fR
	bS = O
	goto o
cI:
	at = aI
	goto cJ
cP:
	mW = mV
	goto cQ
cR:
	mY = mX
	goto cS
cT:
	fZ = fH
	goto cU
cV:
	f0 = fI
	goto cW
cY:
	f3 = aK - aL
	goto c4
bd:
	nM = k
	goto be
bf:
	nN = ga
	goto bg
bh:
	nO = ah
	goto bi
bj:
	nP = au
	goto bk
bl:
	nQ = h
	goto bm
aK:
	nW = nV
	goto aL
ax:
	d9 = o + 1
	if uint32(P) <= uint32(d9) {
		y = f
		z = j
		A = l
		r = Q
		s = R
		B = v
		C = q
		D = w
		E = x
		F = S
		G = T
		t = U
		goto a
	}
	if j == 0 {
		goto dq
	}
	gm = d9
	gp = o
	gr = j * o
	gt = j * d9
	ea = gm
	gn = gp
	gq = gr
	gs = gt
dr:
	tY = m.T0[l].(func(*base.Module, int32, int32) int32)(m, f+ea*j, f+gn*j)
	a = m.M
	if -1 < tY {
		goto ds
	}
	gu = gn
	eb = gq
	ec = gs
dt:
	if uint32(x) < 3 {
		ot = 0
		goto du
	}
	ed = 0
dv:
	b9 = f + ec + ed
	tZ = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	ca = f + eb + ed
	t0 = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	*(*uint8)(unsafe.Add(a, uint32(b9))) = uint8(t0)
	*(*uint8)(unsafe.Add(a, uint32(ca))) = uint8(tZ)
	ok = 1
	ol = b9 + ok
	t1 = int32(*(*uint8)(unsafe.Add(a, uint32(ol))))
	om = ca + ok
	t2 = int32(*(*uint8)(unsafe.Add(a, uint32(om))))
	*(*uint8)(unsafe.Add(a, uint32(ol))) = uint8(t2)
	*(*uint8)(unsafe.Add(a, uint32(om))) = uint8(t1)
	on = 2
	oo = b9 + on
	t3 = int32(*(*uint8)(unsafe.Add(a, uint32(oo))))
	op = ca + on
	t4 = int32(*(*uint8)(unsafe.Add(a, uint32(op))))
	*(*uint8)(unsafe.Add(a, uint32(oo))) = uint8(t4)
	*(*uint8)(unsafe.Add(a, uint32(op))) = uint8(t3)
	oq = 3
	or = b9 + oq
	t5 = int32(*(*uint8)(unsafe.Add(a, uint32(or))))
	os = ca + oq
	t6 = int32(*(*uint8)(unsafe.Add(a, uint32(os))))
	*(*uint8)(unsafe.Add(a, uint32(or))) = uint8(t6)
	*(*uint8)(unsafe.Add(a, uint32(os))) = uint8(t5)
	gv = ed + 4
	if w != gv {
		ed = gv
		goto dv
	}
	if q == 0 {
		goto dw
	}
	ot = gv
du:
	ee = ot
	ou = q
dx:
	ov = f + ec + ee
	t7 = int32(*(*uint8)(unsafe.Add(a, uint32(ov))))
	ow = f + eb + ee
	t8 = int32(*(*uint8)(unsafe.Add(a, uint32(ow))))
	*(*uint8)(unsafe.Add(a, uint32(ov))) = uint8(t8)
	*(*uint8)(unsafe.Add(a, uint32(ow))) = uint8(t7)
	ox = ou + -1
	if ox != 0 {
		ee = ee + 1
		ou = ox
		goto dx
	}
dw:
	oy = gu + -1
	t9 = m.T0[l].(func(*base.Module, int32, int32) int32)(m, f+gu*j, f+oy*j)
	a = m.M
	if t9 < 0 {
		gu = oy
		eb = eb - j
		ec = ec - j
		goto dt
	}
ds:
	oz = ea + 1
	if oz != P {
		gm = oz
		gp = ea
		gr = gq + j
		gt = gs + j
		ea = gm
		gn = gp
		gq = gr
		gs = gt
		goto dr
	}
	y = f
	z = j
	A = l
	r = Q
	s = R
	B = v
	C = q
	D = w
	E = x
	F = S
	G = T
	t = U
	goto a
ay:
	oh = P + (o ^ -1)
	if oh&1 == 0 {
		gi = d3
		goto dy
	}
	gh = o
dz:
	tV = m.T0[l].(func(*base.Module, int32, int32) int32)(m, f, f)
	a = m.M
	if -1 < tV {
		goto dA
	}
	if uint32(o) < uint32(gh) {
		gh = gh + -1
		goto dz
	}
dA:
	gi = o + 2
dy:
	if oh == 1 {
		y = f
		z = j
		A = l
		r = Q
		s = R
		B = v
		C = q
		D = w
		E = x
		F = S
		G = T
		t = U
		goto a
	}
	b8 = gi
	gj = gi + -1
dB:
	if uint32(b8) <= uint32(o) {
		goto S
	}
	gk = gj
dC:
	tW = m.T0[l].(func(*base.Module, int32, int32) int32)(m, f, f)
	a = m.M
	if -1 < tW {
		goto S
	}
	if uint32(o) < uint32(gk) {
		gk = gk + -1
		goto dC
	}
S:
	if uint32(b8) < uint32(o) {
		goto T
	}
	gl = b8
dD:
	tX = m.T0[l].(func(*base.Module, int32, int32) int32)(m, f, f)
	a = m.M
	if -1 < tX {
		goto T
	}
	if uint32(o) < uint32(gl) {
		gl = gl + -1
		goto dD
	}
T:
	oi = 2
	oj = b8 + oi
	if oj != P {
		b8 = oj
		gj = gj + oi
		goto dB
	}
	y = f
	z = j
	A = l
	r = Q
	s = R
	B = v
	C = q
	D = w
	E = x
	F = S
	G = T
	t = U
	goto a
dq:
	oA = P + (o ^ -1)
	if oA&1 == 0 {
		oB = d9
		goto dE
	}
	ua = m.T0[l].(func(*base.Module, int32, int32) int32)(m, f, f)
	a = m.M
	if -1 < ua {
		goto dF
	}
dG:
	ub = m.T0[l].(func(*base.Module, int32, int32) int32)(m, f, f)
	a = m.M
	if ub < 0 {
		goto dG
	}
dF:
	oB = o + 2
dE:
	if oA == 1 {
		y = f
		z = j
		A = l
		r = Q
		s = R
		B = v
		C = q
		D = w
		E = x
		F = S
		G = T
		t = U
		goto a
	}
	oC = oB
dH:
	uc = m.T0[l].(func(*base.Module, int32, int32) int32)(m, f, f)
	a = m.M
	if -1 < uc {
		goto dI
	}
dJ:
	ud = m.T0[l].(func(*base.Module, int32, int32) int32)(m, f, f)
	a = m.M
	if ud < 0 {
		goto dJ
	}
dI:
	ue = m.T0[l].(func(*base.Module, int32, int32) int32)(m, f, f)
	a = m.M
	if -1 < ue {
		goto dK
	}
dL:
	uf = m.T0[l].(func(*base.Module, int32, int32) int32)(m, f, f)
	a = m.M
	if uf < 0 {
		goto dL
	}
dK:
	oD = oC + 2
	if oD != P {
		oC = oD
		goto dH
	}
	y = f
	z = j
	A = l
	r = Q
	s = R
	B = v
	C = q
	D = w
	E = x
	F = S
	G = T
	t = U
	goto a
	goto r
}
func Fn672(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, aX, cC, cD, hr, hs, ht, I, hu, hv, hw, hx, hy, hz, hA, hB int64
	var hC, hD, hE, hF, hG, cE, hH, hI, cF, hJ, hK, hL, hM, hN, hO, hP int64
	var cG, cH, hQ, hR, cI, cJ, hS, hT, hU, hV, hW, hX, cK, hY, cL, cM int64
	var hZ, h0, cN, cO, h1, h2, cP, h3, h4, aY, cQ, h5, cR, cS, h6, h7 int64
	var cT, cU, h8, h9, aZ, ia, ib, ic, a0, cV, id, cW, cX, ie, ig, a1 int64
	var cY, cZ, ih, ii, c0, c1, c2, ij, ik, c3, c4, il, im, a2, c5, c6 int64
	var in, io, a3, ip, iq, ir, a4, c7, is, c8, c9, it, iu, ag, da, db int64
	var iv, iw, ah, a5, dc, dd, ix, iy, ai, de, df, iz, iA, aj, a6, iB int64
	var iC, iD, iE, dg, dh, iF, iG, a7, iH, iI, a8, iJ, iK, a9, di, dj int64
	var iL, iM, iN, u, dk, iO, iP, dl, iQ, iR, dm, dn, iS, iT, do, dp int64
	var dq, dr, iU, iV, ds, dt, iW, iX, du, dv, dw, dx, iY, iZ, dy, dz int64
	var dA, dB, i0, i1, dC, dD, dE, dF, i2, i3, dG, dH, j, dI, i4, i5 int64
	var ba, dJ, i6, i7, bb, dK, i8, i9, bc, ja, jb, bd, jc, jd, je, jf int64
	var jg, jh, ji, jj, jk, jl, jm, jn, jo, p, jp, dL, jq, jr, js, jt int64
	var dM, dN, ju, jv, dO, jw, jx, jy, jz, jA, jB, jC, jD, jE, jF, jG int64
	var jH, jI, jJ, jK, jL, jM, q, jN, dP, jO, jP, jQ, jR, dQ, dR, jS int64
	var jT, dS, jU, jV, jW, jX, jY, jZ, j0, j1, j2, j3, j4, j5, j6, dT int64
	var j7, j8, j9, ka, kb, kc, kd int64
	var ke, b, y, J, be, kf, dU, kg, kh, ki, kj, kk, kl, km, kn, ko int32
	var kp, K, kq, dV, dW, kr, ks, d, kt, ku, bf, kv, kw, kx, ak, bg int32
	var ky, kz, bh, kA, kB, kC, al, bi, kD, kE, kF, kG, bj, kH, kI, kJ int32
	var am, bk, kK, kL, kM, kN, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6 int32
	var d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, kO, eh, bl, kP, kQ, kR int32
	var an, bm, kS, kT, kU, ao, bn, bo, kV, kW, kX, ap, bp, kY, kZ, k0 int32
	var k1, k2, k3, k4, k5, L, bq, k6, k7, k8, aq, n, br, k9, la, lb int32
	var ar, o, bs, lc, ld, le, as, v, bt, lf, lg, lh, at, bu, li, ei int32
	var bv, ej, z, au, bw, ek, el, em, en, bx, eo, N, by, ep, eq, er int32
	var es, av, bz, O, et, eu, ev, bA, bB, ew, ex, ey, ez, eA, lj, lk int32
	var ll, lm, ln, lo, e, bC, lp, lq, lr, ls, lt, eB, bD, eC, A, bE int32
	var eD, eE, eF, eG, bF, eH, P, bG, eI, eJ, eK, eL, aw, bH, Q, eM int32
	var eN, eO, bI, bJ, eP, eQ, eR, eS, eT, bK, ax, eU, eV, lu, eW, ay int32
	var bL, lv, eX, bM, eY, eZ, R, e0, e1, w, e2, B, az, lw, bN, C int32
	var e3, e4, e5, e6, aA, e7, lx, ly, e8, e9, S, bO, lz, fa, lA, fb int32
	var fc, lB, fd, aB, lC, bP, bQ, aC, fe, ff, lD, aD, bR, aE, lE, fg int32
	var T, fh, fi, lF, fj, fk, lG, fl, bS, lH, lI, bT, fm, fn, fo, U int32
	var lJ, fp, fq, lK, lL, bU, fr, fs, bV, bW, lM, ft, lN, V, lO, fu int32
	var fv, lP, lQ, bX, D, lR, fw, lS, lT, aF, fx, lU, lV, fy, fz, fA int32
	var fB, fC, aG, lW, bY, bZ, lX, fD, fE, lY, fF, fG, lZ, fH, fI, l4 int32
	var fJ, fK, fL, l5, l6, W, l7, X, aH, b0, b1, b2, fM, fN, l8, l9 int32
	var b3, fO, b4, ma, mb, mc, md, b5, aI, fP, fQ, me, fR, aJ, b6, mf int32
	var fS, b7, fT, fU, Y, fV, fW, x, fX, f, E, aK, mg, b8, Z, fY int32
	var fZ, f0, f1, aL, f2, mh, mi, f3, f4, aa, b9, mj, f5, mk, f6, f7 int32
	var ml, f8, aM, mm, ca, cb, aN, f9, ga, mn, aO, cc, aP, mo, gb, ab int32
	var gc, gd, mp, ge, gf, mq, gg, cd, mr, ms, gh, ce, gi, gj, ac, gk int32
	var mt, mu, cf, cg, ch, mv, gl, mw, F, mx, gm, gn, my, mz, mA, aQ int32
	var ci, mB, mC, gp, gq, gr, gs, gt, aR, mD, cj, ck, mE, gu, gv, mF int32
	var aS, gw, mG, gx, gy, mH, gz, cl, gA, cm, cn, mI, mJ, mK, mL, mM int32
	var ad, mN, gB, co, gC, mO, gD, mP, mQ, aT, gE, aU, mR, mS int32
	var mT, mU, cp, mV, aV, mW, mX, gF, gG, cq, gH, gI, gJ, gK, gL, cr float64
	var gM, gN, gO, gP, gQ, gR, cs, gS, k, gT, l, gU, gV, gW, gX, ct float64
	var gY, h, mY, i, mZ, aW, gZ, g0, g1, g2, cu, g3, g4, g5, cv, g6 float64
	var g7, g8, cw, m0, r, g9, g, ha, hb, hc, hd, cx, he, hf, hg, hh float64
	var cy, hi, hj, hk, hl, cz, hm, hn, ho, cA, m1, m2, m3, hp, s, m4 float64
	var ae, G, m5, hq, t, m6, af, H, m7, m8, m9, na, cB float64
	c = 0
	ke = m.G0
	b = ke - 2160
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = c
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if y&-129 == 67 {
		goto o
	}
	if y < 6 {
		goto o
	}
	mT = *(*float64)(unsafe.Add(a, uint32(l1)))
	J = base.I32_trunc_sat_f64_u(mT)
	if base.B2i32(y == 7)&base.B2i32(J == 0) != 0 {
		goto o
	}
	be = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if be&-129 == 67 {
		goto p
	}
	if be < 6 {
		goto p
	}
	mU = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.B2i32(be == 7)&base.B2i32(base.I32_trunc_sat_f64_u(mU) == 0) != 0 {
		goto p
	}
	cp = *(*float64)(unsafe.Add(a, uint32(l2)))
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(aX) != 7 {
		aV = cp
		I = aX
		goto E
	}
	if base.I32_trunc_sat_f64_u(cp) == 0 {
		aV = cp
		I = aX
		goto E
	}
	cC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = cC
	cD = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = cD
	hr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = hs
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = cC
	Fn660(m, b+2128, b+1568, b+1552)
	a = m.M
	kf = m.ExcPending
	if kf != 0 {
		goto a
	}
	mV = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	aV = mV
	I = ht
E:
	dU = base.I32_wrap_i64(I)
	if dU != 5 {
		goto al
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = aV
F:
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = hz
	if y != 33 {
		goto am
	}
	hA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hF
	Fn790(m, b+2144, b+32, b+16, b)
	a = m.M
	kh = m.ExcPending
	if kh != 0 {
		goto a
	}
	mW = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	if base.F64_ne(mW, float64(0)) != 0 {
		goto d
	}
	Fn2001(m, 42, 53656)
	a = m.M
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
an:
	Fn2001(m, 42, 6752)
	a = m.M
	mS = m.ExcPending
	if mS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	kc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kd
	m.G0 = b + 2160
	return
q:
	hq = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	fX = base.I32_trunc_sat_f64_u(hq)
	if fX == 0 {
		goto c
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	t = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	E = f + fX
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(E)+6)))
	if aK != 0 {
		goto ao
	}
	jN = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = jN
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = hq
	mg = *(*int32)(unsafe.Add(a, uint32(E)))
	b8 = mg * 20
	Z = *(*int32)(unsafe.Add(a, uint32(E)+12))
	fY = b8 + Z
	if base.I32_wrap_i64(q) != 5 {
		goto ap
	}
	if b8 < 1 {
		goto c
	}
	fZ = base.I32_trunc_sat_f64_u(t)
	f0 = 2147483647
	if uint32(fZ) < uint32(f0) {
		goto aq
	}
	f1 = f0
ar:
	aL = Z
as:
	f2 = f + aL
	mh = *(*int32)(unsafe.Add(a, uint32(f2+4)))
	if mh != f1 {
		goto at
	}
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(f2+18))))
	if mi&255 == 5 {
		F = aL
		goto g
	}
at:
	f3 = aL + 20
	if f3 < fY {
		aL = f3
		goto as
	}
c:
	gA = *(*int32)(unsafe.Add(a, _consts[0]))
	m7 = *(*float64)(unsafe.Add(a, uint32(l1)))
	cm = base.I32_trunc_sat_f64_u(m7)
	cn = gA + cm
	mI = *(*int32)(unsafe.Add(a, uint32(cn)))
	if uint32(mI) <= uint32(d) {
		goto G
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(cn)+8))
	if uint32(mJ) <= uint32(d) {
		goto G
	}
	mK = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	jW = *(*int64)(unsafe.Add(a, uint32(gA+mK+d<<3)))
	if jW != 0 {
		aT = cm
		goto r
	}
G:
	jX = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = jY
	Fn1036(m, b+2144, b+272)
	a = m.M
	mL = m.ExcPending
	if mL != 0 {
		goto a
	}
	m8 = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	if base.F64_eq(m8, float64(0)) != 0 {
		aT = cm
		goto r
	}
	Fn2001(m, 42, 6784)
	a = m.M
	mM = m.ExcPending
	if mM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fV = (int32(uint32(Y)>>15) ^ Y) * -2048144777
	fW = (int32(uint32(fV)>>13) ^ fV) * -1028477379
	x = int32(uint32(fW)>>16) ^ fW
	goto q
au:
	b5 = z + bw
	if bw < 4 {
		aJ = z
		b6 = 374761393
		goto av
	}
	aI = z
	fP = 374761393
aw:
	fQ = aI + 4
	me = *(*int32)(unsafe.Add(a, uint32(au+4+aI)))
	fR = base.I32_rotl(me*-1028477379+fP, int32(17)) * 668265263
	if aI+8 <= b5 {
		aI = fQ
		fP = fR
		goto aw
	}
	aJ = fQ
	b6 = fR
av:
	if b5 == aJ {
		b7 = b6
		goto ax
	}
	mf = *(*int32)(unsafe.Add(a, uint32(au+aJ)+4))
	fS = -1
	b7 = base.I32_rotl(mf&int32(int64(fS<<(uint((b5-aJ)<<3)%32))^int64(fS))*-1028477379+b6, int32(17)) * 668265263
ax:
	fT = (int32(uint32(b7)>>15) ^ b7) * -2048144777
	fU = (int32(uint32(fT)>>13) ^ fT) * -1028477379
	x = int32(uint32(fU)>>16) ^ fU
	goto q
b:
	Fn2001(m, 42, 6784)
	a = m.M
	md = m.ExcPending
	if md != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if base.F64_eq(g, float64(0)) != 0 {
		goto ay
	}
	jy = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = jF
	Fn958(m, b+2144, b+144, b+128, b+112, b+96, v)
	a = m.M
	l5 = m.ExcPending
	if l5 != 0 {
		goto a
	}
az:
	if d == -1 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = 72
	m5 = *(*float64)(unsafe.Add(a, uint32(l1)))
	W = base.I32_trunc_sat_f64_u(m5)
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = base.F64_convert_i32_u(W)
	l7 = *(*int32)(unsafe.Add(a, _consts[0]))
	jM = int64(*(*uint32)(unsafe.Add(a, uint32(l7+W))))
	if base.I64_extend_i32_s(d) < jM {
		goto aA
	}
	X = d + 1
	aH = *(*int32)(unsafe.Add(a, _consts[0]))
	b0 = aH + W
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if uint32(b1) <= uint32(X) {
		b3 = aH
		goto H
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	if uint32(b2) <= uint32(X) {
		b3 = aH
		goto H
	}
	if uint32(b1) < uint32(b2) {
		goto aB
	}
	fM = b2
aC:
	fN = (fM - X) << 3
	if fN == 0 {
		goto aD
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	base.MemoryFill(m, aH+l8+X<<3, int32(0), fN)
aD:
	l9 = *(*int32)(unsafe.Add(a, _consts[0]))
	b3 = l9
H:
	*(*int32)(unsafe.Add(a, uint32(b3+W))) = X
aA:
	fO = *(*int32)(unsafe.Add(a, _consts[0]))
	b4 = fO + W
	ma = *(*int32)(unsafe.Add(a, uint32(b4)))
	if uint32(ma) <= uint32(d) {
		goto I
	}
	mb = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	if uint32(mb) <= uint32(d) {
		goto I
	}
	mc = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	*(*int64)(unsafe.Add(a, uint32(fO+mc+d<<3))) = 0
I:
	goto d
J:
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	bC = e + J
	lp = *(*int32)(unsafe.Add(a, uint32(bC)))
	if uint32(lp) <= uint32(d) {
		goto K
	}
	lq = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	if uint32(lq) <= uint32(d) {
		goto K
	}
	lr = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	ji = *(*int64)(unsafe.Add(a, uint32(e+lr+d<<3)))
	if ji != 0 {
		goto f
	}
K:
	jj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = jk
	Fn1036(m, b+2144, b+576)
	a = m.M
	ls = m.ExcPending
	if ls != 0 {
		goto a
	}
	m2 = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	if base.F64_eq(m2, float64(0)) != 0 {
		goto f
	}
	jl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = jm
	Fn662(m, b+2064, b+560)
	a = m.M
	lt = m.ExcPending
	if lt != 0 {
		goto a
	}
	jn = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = jo
	eB = *(*int32)(unsafe.Add(a, uint32(b)+2104))
	if eB == 5 {
		w = 0
		goto L
	}
	m3 = *(*float64)(unsafe.Add(a, uint32(b)+2096))
	bD = base.I32_trunc_sat_f64_u(m3)
	eC = 2147483647
	if uint32(bD) < uint32(eC) {
		goto aE
	}
	A = eC
aF:
	bE = *(*int32)(unsafe.Add(a, uint32(e+bD)))
	if eB != 67 {
		goto aG
	}
	eD = 1
	eE = bE << (uint(eD) % 32)
	if eD <= eE {
		goto aH
	}
	R = 374761393
s:
	e0 = (int32(uint32(R)>>15) ^ R) * -2048144777
	e1 = (int32(uint32(e0)>>13) ^ e0) * -1028477379
	w = int32(uint32(e1)>>16) ^ e1
L:
	hp = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	e2 = base.I32_trunc_sat_f64_u(hp)
	if e2 == 0 {
		goto b
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	s = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	B = e + e2
	az = int32(*(*uint16)(unsafe.Add(a, uint32(B)+6)))
	if az != 0 {
		goto aI
	}
	jp = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = jp
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = hp
	lw = *(*int32)(unsafe.Add(a, uint32(B)))
	bN = lw * 20
	C = *(*int32)(unsafe.Add(a, uint32(B)+12))
	e3 = bN + C
	if base.I32_wrap_i64(p) != 5 {
		goto aJ
	}
	if bN < 1 {
		goto b
	}
	e4 = base.I32_trunc_sat_f64_u(s)
	e5 = 2147483647
	if uint32(e4) < uint32(e5) {
		goto aK
	}
	e6 = e5
aL:
	aA = C
aM:
	e7 = e + aA
	lx = *(*int32)(unsafe.Add(a, uint32(e7+4)))
	if lx != e6 {
		goto aN
	}
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(e7+18))))
	if ly&255 == 5 {
		D = aA
		goto h
	}
aN:
	e8 = aA + 20
	if e8 < e3 {
		aA = e8
		goto aM
	}
	goto b
o:
	Fn2001(m, 42, 6360)
	a = m.M
	lo = m.ExcPending
	if lo != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn2001(m, 42, 6392)
	a = m.M
	ln = m.ExcPending
	if ln != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
al:
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = aV
	if dU&-129 == 67 {
		hu = *(*int64)(unsafe.Add(a, uint32(b)+2152))
		*(*int64)(unsafe.Add(a, uint32(b)+2136)) = hu
		hv = *(*int64)(unsafe.Add(a, uint32(b)+2144))
		*(*int64)(unsafe.Add(a, uint32(b)+2128)) = hv
		goto F
	}
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = hx
	Fn575(m, b+2128, b+1536)
	a = m.M
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	goto F
am:
	if 11 < uint32(y+-80) {
		goto aO
	}
	hG = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	if hG&4294967167 == 67 {
		goto aP
	}
	cE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = cE
aQ:
	cF = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = cF
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = hJ
	if base.I32_wrap_i64(cF) == 1 {
		goto aR
	}
	d = -1
i:
	cL = 4663591763351437312
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = cL
	cM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = cM
	hZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = h0
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = cM
	Fn613(m, b+2144, b+1408, b+1392)
	a = m.M
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	cq = float64(0)
	gH = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	if base.F64_eq(gH, cq) != 0 {
		gM = cq
		goto aS
	}
	cN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = cN
	cO = 4663591763351437312
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = cO
	h1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = h2
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = cN
	Fn671(m, b+2048, b+1376, b+1360, -2091850227)
	a = m.M
	ku = m.ExcPending
	if ku != 0 {
		goto a
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	if 1 < uint64(cP+-1) {
		goto aT
	}
	gI = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	gJ = float64(0)
	bg = base.F64_gt(gI, gJ) | base.F64_lt(gI, gJ)
M:
	gM = base.F64_convert_i32_s(bg)
aS:
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = gM
	cQ = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = cQ
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = h5
	cR = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = cR
	cS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = cS
	h6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = h7
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cS
	Fn613(m, b+2144, b+1328, b+1312)
	a = m.M
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	gN = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	if base.F64_eq(gN, float64(0)) != 0 {
		gS = cq
		goto aU
	}
	cT = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = cT
	cU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = cU
	h8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = h9
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cU
	Fn671(m, b+2144, b+1296, b+1280, 378559351)
	a = m.M
	kz = m.ExcPending
	if kz != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = aZ
	ia = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = ia
	if 1 < uint64(aZ+-1) {
		goto aV
	}
	gO = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	gP = float64(0)
	bi = base.F64_gt(gO, gP) | base.F64_lt(gO, gP)
N:
	gS = base.F64_convert_i32_s(bi)
aU:
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = gS
	cV = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = cV
	id = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = id
	cW = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = cW
	cX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = cX
	ie = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ig
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cX
	Fn613(m, b+2144, b+1248, b+1232)
	a = m.M
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	k = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	if base.F64_eq(k, float64(0)) != 0 {
		goto aW
	}
	cY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = cY
	cZ = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = cZ
	ih = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ii = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ii
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ih
	Fn671(m, b+2144, b+1216, b+1200, 344506837)
	a = m.M
	kE = m.ExcPending
	if kE != 0 {
		goto a
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = c0
aX:
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = ik
	c3 = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = c3
	c4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = c4
	il = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = il
	im = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = im
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = c4
	Fn613(m, b+2144, b+1184, b+1168)
	a = m.M
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	gT = float64(0)
	l = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	if base.F64_eq(l, gT) != 0 {
		gY = gT
		goto aY
	}
	c5 = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = c5
	c6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = c6
	in = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = in
	io = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = io
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = c6
	Fn671(m, b+2144, b+1152, b+1136, 1217607948)
	a = m.M
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = a3
	ip = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = ip
	if 1 < uint64(a3+-1) {
		goto aZ
	}
	gU = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	gV = float64(0)
	bk = base.F64_gt(gU, gV) | base.F64_lt(gU, gV)
O:
	gY = base.F64_convert_i32_s(bk)
aY:
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = gY
	c7 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = c7
	is = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = is
	c8 = 4663626947723526144
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = c8
	c9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = c9
	it = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = iu
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = c9
	Fn613(m, b+2144, b+1104, b+1088)
	a = m.M
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	if base.F64_ne(h, float64(0)) != 0 {
		goto a0
	}
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = ag
P:
	dc = 4663635743816548352
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = dc
	dd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = dd
	ix = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = iy
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dd
	Fn613(m, b+2144, b+1040, b+1024)
	a = m.M
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	i = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	if base.F64_ne(i, float64(0)) != 0 {
		goto a1
	}
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = ai
Q:
	dX = base.F64_gt(h, float64(-2.147483649e+09)) & base.F64_lt(h, float64(2.147483648e+09))
	if dX != 1 {
		goto a2
	}
	d0 = base.I32_trunc_sat_f64_s(h)
a3:
	d1 = base.F64_gt(i, float64(-2.147483649e+09)) & base.F64_lt(i, float64(2.147483648e+09))
	if d1 != 1 {
		goto a4
	}
	d4 = base.I32_trunc_sat_f64_s(i)
a5:
	if d4|d0 == 0 {
		goto a6
	}
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto R
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto R
	}
	d7 = base.I32_trunc_sat_f64_s(k)
a7:
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto S
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto S
	}
	ea = base.I32_trunc_sat_f64_s(l)
a8:
	if ea|d7 != 0 {
		goto a9
	}
a6:
	if dX == 0 {
		goto ba
	}
	ed = base.I32_trunc_sat_f64_s(h)
bb:
	if d1 == 0 {
		goto bc
	}
	eg = base.I32_trunc_sat_f64_s(i)
bd:
	iB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = iE
	Fn673(m, b+1936, b+976, b+960)
	a = m.M
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	eh = eg | ed
	aW = base.F64_convert_i32_s(eh)
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	if 1 < uint64(dg+-1) {
		goto be
	}
	gZ = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	g0 = float64(0)
	if base.F64_gt(gZ, g0)|base.F64_lt(gZ, g0) == 1 {
		goto T
	}
	j = 2
	g = aW
e:
	L = base.F64_ne(g, float64(0))
	dI = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	if 1 < uint64(dI+-1) {
		goto bf
	}
	ha = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	hb = float64(0)
	if base.F64_gt(ha, hb)|base.F64_lt(ha, hb) != 1 {
		n = L
		goto l
	}
	n = L | 2
l:
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	if 1 < uint64(dJ+-1) {
		goto bg
	}
	he = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	hf = float64(0)
	if base.F64_gt(he, hf)|base.F64_lt(he, hf) != 1 {
		o = n
		goto m
	}
	o = n | 4
m:
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	if 1 < uint64(dK+-1) {
		goto bh
	}
	hi = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	hj = float64(0)
	if base.F64_gt(hi, hj)|base.F64_lt(hi, hj) != 1 {
		v = o
		goto n
	}
	v = o | 8
n:
	if d == -1 {
		goto f
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = j
	if 1 < uint64(j+-1) {
		goto bi
	}
	hm = float64(0)
	bu = base.F64_gt(g, hm) | base.F64_lt(g, hm) ^ 1
U:
	if v != 14 {
		goto J
	}
	if bu == 0 {
		goto J
	}
	jc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = jd
	Fn662(m, b+1920, b+432)
	a = m.M
	li = m.ExcPending
	if li != 0 {
		goto a
	}
	je = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = jh
	ei = *(*int32)(unsafe.Add(a, uint32(b)+2104))
	if ei == 5 {
		x = 0
		goto q
	}
	m1 = *(*float64)(unsafe.Add(a, uint32(b)+2096))
	bv = base.I32_trunc_sat_f64_u(m1)
	ej = 2147483647
	if uint32(bv) < uint32(ej) {
		goto bj
	}
	z = ej
bk:
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	bw = *(*int32)(unsafe.Add(a, uint32(au+bv)))
	if ei != 67 {
		goto au
	}
	ek = 1
	el = bw << (uint(ek) % 32)
	if ek <= el {
		goto bl
	}
	Y = 374761393
	goto k
bm:
	Fn2001(m, 42, 6552)
	a = m.M
	lm = m.ExcPending
	if lm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	if y == 72 {
		goto bn
	}
	d = -1
	goto i
aP:
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = hI
	Fn615(m, b+2144, b+1424)
	a = m.M
	kj = m.ExcPending
	if kj != 0 {
		goto a
	}
	goto aQ
aR:
	hK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = hP
	Fn728(m, b+2144, b+80, b+64, b+48)
	a = m.M
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	mX = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	if base.F64_ne(mX, float64(0)) != 0 {
		goto d
	}
	Fn2001(m, 42, 6424)
	a = m.M
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	cG = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	if base.I32_wrap_i64(cG) != 195 {
		goto t
	}
	gF = *(*float64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = cG
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = gF
	km = *(*int32)(unsafe.Add(a, _consts[0]))
	kn = *(*int32)(unsafe.Add(a, uint32(km+base.I32_trunc_sat_f64_u(gF))))
	if kn != 6 {
		goto t
	}
	cH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = cH
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = hR
	cI = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = cH
	ko = Fn2093(m, b+1520, b+1504)
	a = m.M
	if ko == 0 {
		goto t
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = base.F64_convert_i32_u(J)
	cJ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = cJ
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = hU
	Fn612(m, b+2144, b+1488, b+1472)
	a = m.M
	kp = m.ExcPending
	if kp != 0 {
		goto a
	}
	goto d
t:
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = hW
	K = Fn802(m, b+1456)
	a = m.M
	kq = m.ExcPending
	if kq != 0 {
		goto a
	}
	if K == -1 {
		d = -1
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = 72
	gG = base.F64_convert_i32_u(J)
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = gG
	dV = *(*int32)(unsafe.Add(a, _consts[0]))
	hX = int64(*(*uint32)(unsafe.Add(a, uint32(dV+J))))
	if !(hX <= base.I64_extend_i32_s(K)) {
		d = K
		goto i
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = gG
	cK = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = cK
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = hY
	dW = Fn614(m, b+1440)
	a = m.M
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
	if dW == 0 {
		d = K
		goto i
	}
	ks = int32(*(*uint8)(unsafe.Add(a, uint32(dV+dW)+16)))
	if ks&8 == 0 {
		goto bm
	}
	d = K
	goto i
aT:
	if base.B2i32(cP == 0) != 0 {
		bg = 0
		goto M
	}
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = h4
	bf = b + 1344
	aY = *(*int64)(unsafe.Add(a, uint32(bf)+8))
	if aY != 1 {
		goto bo
	}
	gK = *(*float64)(unsafe.Add(a, uint32(bf)))
	gL = float64(0)
	ak = base.F64_gt(gK, gL) | base.F64_lt(gK, gL)
u:
	bg = ak
	goto M
bo:
	cr = *(*float64)(unsafe.Add(a, uint32(bf)))
	if aY&-129 == 67 {
		kv = 0
		kw = *(*int32)(unsafe.Add(a, _consts[0]))
		kx = *(*int32)(unsafe.Add(a, uint32(kw+base.I32_trunc_sat_f64_u(cr))))
		ak = base.B2i32(kx != kv)
		goto u
	}
	if aY == 4 {
		ak = base.F64_ne(cr, float64(0))
		goto u
	}
	ak = base.B2i32(base.I32_trunc_sat_f64_u(cr) != 0)
	goto u
aV:
	if base.B2i32(aZ == 0) != 0 {
		bi = 0
		goto N
	}
	ib = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ic
	bh = b + 1264
	a0 = *(*int64)(unsafe.Add(a, uint32(bh)+8))
	if a0 != 1 {
		goto bp
	}
	gQ = *(*float64)(unsafe.Add(a, uint32(bh)))
	gR = float64(0)
	al = base.F64_gt(gQ, gR) | base.F64_lt(gQ, gR)
v:
	bi = al
	goto N
bp:
	cs = *(*float64)(unsafe.Add(a, uint32(bh)))
	if a0&-129 == 67 {
		kA = 0
		kB = *(*int32)(unsafe.Add(a, _consts[0]))
		kC = *(*int32)(unsafe.Add(a, uint32(kB+base.I32_trunc_sat_f64_u(cs))))
		al = base.B2i32(kC != kA)
		goto v
	}
	if a0 == 4 {
		al = base.F64_ne(cs, float64(0))
		goto v
	}
	al = base.B2i32(base.I32_trunc_sat_f64_u(cs) != 0)
	goto v
aW:
	c2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = c2
	goto aX
aZ:
	if base.B2i32(a3 == 0) != 0 {
		bk = 0
		goto O
	}
	iq = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ir
	bj = b + 1120
	a4 = *(*int64)(unsafe.Add(a, uint32(bj)+8))
	if a4 != 1 {
		goto bq
	}
	gW = *(*float64)(unsafe.Add(a, uint32(bj)))
	gX = float64(0)
	am = base.F64_gt(gW, gX) | base.F64_lt(gW, gX)
w:
	bk = am
	goto O
bq:
	ct = *(*float64)(unsafe.Add(a, uint32(bj)))
	if a4&-129 == 67 {
		kH = 0
		kI = *(*int32)(unsafe.Add(a, _consts[0]))
		kJ = *(*int32)(unsafe.Add(a, uint32(kI+base.I32_trunc_sat_f64_u(ct))))
		am = base.B2i32(kJ != kH)
		goto w
	}
	if a4 == 4 {
		am = base.F64_ne(ct, float64(0))
		goto w
	}
	am = base.B2i32(base.I32_trunc_sat_f64_u(ct) != 0)
	goto w
V:
	Fn2001(m, 42, 6608)
	a = m.M
	ll = m.ExcPending
	if ll != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	da = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = da
	db = 4663626947723526144
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = db
	iv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	iw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = iw
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = iv
	Fn671(m, b+2144, b+1072, b+1056, -1892672149)
	a = m.M
	kL = m.ExcPending
	if kL != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = ah
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = a5
	switch base.I32_wrap_i64(ah) {
	case 0:
	default:
		goto V
	case 6:
		goto P
	}
	mY = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	if base.I32_trunc_sat_f64_u(mY) != 0 {
		goto V
	}
	goto P
W:
	Fn2001(m, 42, 6640)
	a = m.M
	lk = m.ExcPending
	if lk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	de = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = de
	df = 4663635743816548352
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = df
	iz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	iA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = iA
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = iz
	Fn671(m, b+2144, b+1008, b+992, 1512546099)
	a = m.M
	kN = m.ExcPending
	if kN != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = aj
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = a6
	switch base.I32_wrap_i64(aj) {
	case 0:
	default:
		goto W
	case 6:
		goto Q
	}
	mZ = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	if base.I32_trunc_sat_f64_u(mZ) != 0 {
		goto W
	}
	goto Q
a2:
	if base.F64_lt(h, float64(0)) != 0 {
		goto br
	}
	dY = 2147483647
bs:
	if base.F64_ne(h, h) != 0 {
		goto bt
	}
	dZ = dY
bu:
	d0 = dZ
	goto a3
br:
	dY = -2147483648
	goto bs
bt:
	dZ = 0
	goto bu
a4:
	if base.F64_lt(i, float64(0)) != 0 {
		goto bv
	}
	d2 = 2147483647
bw:
	if base.F64_ne(i, i) != 0 {
		goto bx
	}
	d3 = d2
by:
	d4 = d3
	goto a5
bv:
	d2 = -2147483648
	goto bw
bx:
	d3 = 0
	goto by
a9:
	Fn2001(m, 42, 6672)
	a = m.M
	lj = m.ExcPending
	if lj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	if base.F64_lt(k, float64(0)) != 0 {
		goto bz
	}
	d5 = 2147483647
bA:
	if base.F64_ne(k, k) != 0 {
		goto bB
	}
	d6 = d5
bC:
	d7 = d6
	goto a7
bz:
	d5 = -2147483648
	goto bA
bB:
	d6 = 0
	goto bC
S:
	if base.F64_lt(l, float64(0)) != 0 {
		goto bD
	}
	d8 = 2147483647
bE:
	if base.F64_ne(l, l) != 0 {
		goto bF
	}
	d9 = d8
bG:
	ea = d9
	goto a8
bD:
	d8 = -2147483648
	goto bE
bF:
	d9 = 0
	goto bG
ba:
	if base.F64_lt(h, float64(0)) != 0 {
		goto bH
	}
	eb = 2147483647
bI:
	if base.F64_ne(h, h) != 0 {
		goto bJ
	}
	ec = eb
bK:
	ed = ec
	goto bb
bH:
	eb = -2147483648
	goto bI
bJ:
	ec = 0
	goto bK
bc:
	if base.F64_lt(i, float64(0)) != 0 {
		goto bL
	}
	ee = 2147483647
bM:
	if base.F64_ne(i, i) != 0 {
		goto bN
	}
	ef = ee
bO:
	eg = ef
	goto bd
bL:
	ee = -2147483648
	goto bM
bN:
	ef = 0
	goto bO
T:
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = a1
	if 1 < uint64(a1+-1) {
		goto bP
	}
	g3 = float64(0)
	bn = base.F64_gt(k, g3) | base.F64_lt(k, g3) ^ 1
X:
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = a2
	if 1 < uint64(a2+-1) {
		goto bQ
	}
	g6 = float64(0)
	bp = base.F64_gt(l, g6) | base.F64_lt(l, g6) ^ 1
Y:
	if base.B2i32(eh == 0)&bn&bp != 1 {
		u = 2
		r = aW
		goto bR
	}
	di = 4663626947723526144
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = di
	dj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = dj
	iL = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = iM
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dj
	Fn613(m, b+2144, b+896, b+880)
	a = m.M
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
	iN = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	m0 = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	u = iN
	r = m0
bR:
	if base.F64_ne(gN, float64(0)) != 0 {
		goto bS
	}
	dk = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dk
	iO = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = iP
	dl = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dk
	Fn671(m, b+2064, b+864, b+848, 378559351)
	a = m.M
	kZ = m.ExcPending
	if kZ != 0 {
		goto a
	}
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = iR
bS:
	if base.F64_ne(gH, float64(0)) != 0 {
		goto bT
	}
	dm = 4663591763351437312
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = dm
	dn = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = dn
	iS = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = iT
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dn
	Fn671(m, b+2144, b+832, b+816, -2091850227)
	a = m.M
	k0 = m.ExcPending
	if k0 != 0 {
		goto a
	}
	do = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = do
bT:
	dq = 4663626947723526144
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = dq
	dr = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = dr
	iU = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = iV
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dr
	Fn613(m, b+2144, b+800, b+784)
	a = m.M
	k1 = m.ExcPending
	if k1 != 0 {
		goto a
	}
	g9 = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	if base.F64_eq(r, float64(0)) != 0 {
		goto bU
	}
	if base.F64_eq(g9, float64(0)) != 0 {
		j = u
		g = r
		goto e
	}
	if base.F64_ne(h, float64(0)) != 0 {
		goto bV
	}
	ds = 4663626947723526144
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = ds
	dt = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = dt
	iW = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = iX
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dt
	Fn671(m, b+2144, b+704, b+688, -1892672149)
	a = m.M
	k2 = m.ExcPending
	if k2 != 0 {
		goto a
	}
	du = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = du
bV:
	if base.F64_ne(i, float64(0)) != 0 {
		j = u
		g = r
		goto e
	}
	dw = 4663635743816548352
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = dw
	dx = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = dx
	iY = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = iZ
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dx
	Fn671(m, b+2144, b+672, b+656, 1512546099)
	a = m.M
	k3 = m.ExcPending
	if k3 != 0 {
		goto a
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = dy
	j = u
	g = r
	goto e
be:
	dh = 2
	if dg == 0 {
		j = dh
		g = aW
		goto e
	}
	iF = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = iG
	bl = b + 944
	a7 = *(*int64)(unsafe.Add(a, uint32(bl)+8))
	if a7 != 1 {
		goto bW
	}
	g1 = *(*float64)(unsafe.Add(a, uint32(bl)))
	g2 = float64(0)
	an = base.F64_gt(g1, g2) | base.F64_lt(g1, g2)
x:
	if an == 0 {
		j = dh
		g = aW
		goto e
	}
	goto T
bW:
	cu = *(*float64)(unsafe.Add(a, uint32(bl)))
	if a7&-129 == 67 {
		kP = 0
		kQ = *(*int32)(unsafe.Add(a, _consts[0]))
		kR = *(*int32)(unsafe.Add(a, uint32(kQ+base.I32_trunc_sat_f64_u(cu))))
		an = base.B2i32(kR != kP)
		goto x
	}
	if a7 == 4 {
		an = base.F64_ne(cu, float64(0))
		goto x
	}
	an = base.B2i32(base.I32_trunc_sat_f64_u(cu) != 0)
	goto x
bP:
	if base.B2i32(a1 == 0) != 0 {
		bn = 1
		goto X
	}
	iH = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = iI
	bm = b + 928
	a8 = *(*int64)(unsafe.Add(a, uint32(bm)+8))
	if a8 != 1 {
		goto bX
	}
	g4 = *(*float64)(unsafe.Add(a, uint32(bm)))
	g5 = float64(0)
	ao = base.F64_gt(g4, g5) | base.F64_lt(g4, g5)
y:
	bn = base.B2i32(ao == 0)
	goto X
bX:
	cv = *(*float64)(unsafe.Add(a, uint32(bm)))
	if a8&-129 == 67 {
		kS = 0
		kT = *(*int32)(unsafe.Add(a, _consts[0]))
		kU = *(*int32)(unsafe.Add(a, uint32(kT+base.I32_trunc_sat_f64_u(cv))))
		ao = base.B2i32(kU != kS)
		goto y
	}
	if a8 == 4 {
		ao = base.F64_ne(cv, float64(0))
		goto y
	}
	ao = base.B2i32(base.I32_trunc_sat_f64_u(cv) != 0)
	goto y
bQ:
	if base.B2i32(a2 == 0) != 0 {
		bp = 1
		goto Y
	}
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = iK
	bo = b + 912
	a9 = *(*int64)(unsafe.Add(a, uint32(bo)+8))
	if a9 != 1 {
		goto bY
	}
	g7 = *(*float64)(unsafe.Add(a, uint32(bo)))
	g8 = float64(0)
	ap = base.F64_gt(g7, g8) | base.F64_lt(g7, g8)
z:
	bp = base.B2i32(ap == 0)
	goto Y
bY:
	cw = *(*float64)(unsafe.Add(a, uint32(bo)))
	if a9&-129 == 67 {
		kV = 0
		kW = *(*int32)(unsafe.Add(a, _consts[0]))
		kX = *(*int32)(unsafe.Add(a, uint32(kW+base.I32_trunc_sat_f64_u(cw))))
		ap = base.B2i32(kX != kV)
		goto z
	}
	if a9 == 4 {
		ap = base.F64_ne(cw, float64(0))
		goto z
	}
	ap = base.B2i32(base.I32_trunc_sat_f64_u(cw) != 0)
	goto z
bU:
	if base.F64_ne(g9, float64(0)) != 0 {
		j = u
		g = r
		goto e
	}
	if base.F64_ne(k, float64(0)) != 0 {
		goto bZ
	}
	dA = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = dA
	dB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = dB
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = i1
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dB
	Fn671(m, b+2144, b+768, b+752, 344506837)
	a = m.M
	k4 = m.ExcPending
	if k4 != 0 {
		goto a
	}
	dC = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = dC
bZ:
	if base.F64_ne(l, float64(0)) != 0 {
		j = u
		g = r
		goto e
	}
	dE = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = dE
	dF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = dF
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = i3
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dF
	Fn671(m, b+2144, b+736, b+720, 1217607948)
	a = m.M
	k5 = m.ExcPending
	if k5 != 0 {
		goto a
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = dG
	j = u
	g = r
	goto e
bf:
	if dI == 0 {
		n = L
		goto l
	}
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = i5
	bq = b + 640
	ba = *(*int64)(unsafe.Add(a, uint32(bq)+8))
	if ba != 1 {
		goto b0
	}
	hc = *(*float64)(unsafe.Add(a, uint32(bq)))
	hd = float64(0)
	aq = base.F64_gt(hc, hd) | base.F64_lt(hc, hd)
A:
	if aq == 0 {
		n = L
		goto l
	}
	n = L | 2
	goto l
b0:
	cx = *(*float64)(unsafe.Add(a, uint32(bq)))
	if ba&-129 == 67 {
		k6 = 0
		k7 = *(*int32)(unsafe.Add(a, _consts[0]))
		k8 = *(*int32)(unsafe.Add(a, uint32(k7+base.I32_trunc_sat_f64_u(cx))))
		aq = base.B2i32(k8 != k6)
		goto A
	}
	if ba == 4 {
		aq = base.F64_ne(cx, float64(0))
		goto A
	}
	aq = base.B2i32(base.I32_trunc_sat_f64_u(cx) != 0)
	goto A
bg:
	if dJ == 0 {
		o = n
		goto m
	}
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = i7
	br = b + 624
	bb = *(*int64)(unsafe.Add(a, uint32(br)+8))
	if bb != 1 {
		goto b1
	}
	hg = *(*float64)(unsafe.Add(a, uint32(br)))
	hh = float64(0)
	ar = base.F64_gt(hg, hh) | base.F64_lt(hg, hh)
B:
	if ar == 0 {
		o = n
		goto m
	}
	o = n | 4
	goto m
b1:
	cy = *(*float64)(unsafe.Add(a, uint32(br)))
	if bb&-129 == 67 {
		k9 = 0
		la = *(*int32)(unsafe.Add(a, _consts[0]))
		lb = *(*int32)(unsafe.Add(a, uint32(la+base.I32_trunc_sat_f64_u(cy))))
		ar = base.B2i32(lb != k9)
		goto B
	}
	if bb == 4 {
		ar = base.F64_ne(cy, float64(0))
		goto B
	}
	ar = base.B2i32(base.I32_trunc_sat_f64_u(cy) != 0)
	goto B
bh:
	if dK == 0 {
		v = o
		goto n
	}
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = i9
	bs = b + 608
	bc = *(*int64)(unsafe.Add(a, uint32(bs)+8))
	if bc != 1 {
		goto b2
	}
	hk = *(*float64)(unsafe.Add(a, uint32(bs)))
	hl = float64(0)
	as = base.F64_gt(hk, hl) | base.F64_lt(hk, hl)
C:
	if as == 0 {
		v = o
		goto n
	}
	v = o | 8
	goto n
b2:
	cz = *(*float64)(unsafe.Add(a, uint32(bs)))
	if bc&-129 == 67 {
		lc = 0
		ld = *(*int32)(unsafe.Add(a, _consts[0]))
		le = *(*int32)(unsafe.Add(a, uint32(ld+base.I32_trunc_sat_f64_u(cz))))
		as = base.B2i32(le != lc)
		goto C
	}
	if bc == 4 {
		as = base.F64_ne(cz, float64(0))
		goto C
	}
	as = base.B2i32(base.I32_trunc_sat_f64_u(cz) != 0)
	goto C
bi:
	if base.B2i32(j == 0) != 0 {
		bu = 1
		goto U
	}
	ja = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = jb
	bt = b + 592
	bd = *(*int64)(unsafe.Add(a, uint32(bt)+8))
	if bd != 1 {
		goto b3
	}
	hn = *(*float64)(unsafe.Add(a, uint32(bt)))
	ho = float64(0)
	at = base.F64_gt(hn, ho) | base.F64_lt(hn, ho)
D:
	bu = base.B2i32(at == 0)
	goto U
b3:
	cA = *(*float64)(unsafe.Add(a, uint32(bt)))
	if bd&-129 == 67 {
		lf = 0
		lg = *(*int32)(unsafe.Add(a, _consts[0]))
		lh = *(*int32)(unsafe.Add(a, uint32(lg+base.I32_trunc_sat_f64_u(cA))))
		at = base.B2i32(lh != lf)
		goto D
	}
	if bd == 4 {
		at = base.F64_ne(cA, float64(0))
		goto D
	}
	at = base.B2i32(base.I32_trunc_sat_f64_u(cA) != 0)
	goto D
bj:
	z = bv
	goto bk
bl:
	em = el + z
	en = 0
	bx = en
	eo = en
	N = z + 2
	by = 374761393
b4:
	ep = int32(*(*uint16)(unsafe.Add(a, uint32(au+N+2))))
	eq = int32(int64(ep&255<<(uint(bx)%32)) | int64(eo))
	er = bx + 8
	if er != 32 {
		av = er
		bz = eq
		O = by
		goto b5
	}
	es = 0
	av = es
	bz = es
	O = base.I32_rotl(eq*-1028477379+by, int32(17)) * 668265263
b5:
	et = int32(uint32(ep) >> 8)
	if et == 0 {
		bA = av
		bB = bz
		goto b6
	}
	eu = int32(int64(et<<(uint(av)%32)) | int64(bz))
	ev = av + 8
	if ev == 32 {
		goto b7
	}
	bA = ev
	bB = eu
b6:
	if em <= N {
		goto b8
	}
	ey = bA
	ez = bB
	eA = O
b9:
	bx = ey
	eo = ez
	N = N + 2
	by = eA
	goto b4
b8:
	if bA == 0 {
		Y = O
		goto k
	}
	Y = base.I32_rotl(bB*-1028477379+O, int32(17)) * 668265263
	goto k
b7:
	ew = base.I32_rotl(eu*-1028477379+O, int32(17)) * 668265263
	ex = 0
	if N < em {
		ey = ex
		ez = ex
		eA = ew
		goto b9
	}
	Y = ew
	goto k
aE:
	A = bD
	goto aF
aG:
	bK = A + bE
	if bE < 4 {
		ay = A
		bL = 374761393
		goto ca
	}
	ax = A
	eU = 374761393
cb:
	eV = ax + 4
	lu = *(*int32)(unsafe.Add(a, uint32(e+4+ax)))
	eW = base.I32_rotl(lu*-1028477379+eU, int32(17)) * 668265263
	if ax+8 <= bK {
		ax = eV
		eU = eW
		goto cb
	}
	ay = eV
	bL = eW
ca:
	if bK == ay {
		bM = bL
		goto cc
	}
	lv = *(*int32)(unsafe.Add(a, uint32(e+ay)+4))
	eX = -1
	bM = base.I32_rotl(lv&int32(int64(eX<<(uint((bK-ay)<<3)%32))^int64(eX))*-1028477379+bL, int32(17)) * 668265263
cc:
	eY = (int32(uint32(bM)>>15) ^ bM) * -2048144777
	eZ = (int32(uint32(eY)>>13) ^ eY) * -1028477379
	w = int32(uint32(eZ)>>16) ^ eZ
	goto L
aH:
	eF = A + eE
	eG = 0
	bF = eG
	eH = eG
	P = A + 2
	bG = 374761393
cd:
	eI = int32(*(*uint16)(unsafe.Add(a, uint32(e+P+2))))
	eJ = int32(int64(eI&255<<(uint(bF)%32)) | int64(eH))
	eK = bF + 8
	if eK != 32 {
		aw = eK
		bH = eJ
		Q = bG
		goto ce
	}
	eL = 0
	aw = eL
	bH = eL
	Q = base.I32_rotl(eJ*-1028477379+bG, int32(17)) * 668265263
ce:
	eM = int32(uint32(eI) >> 8)
	if eM == 0 {
		bI = aw
		bJ = bH
		goto cf
	}
	eN = int32(int64(eM<<(uint(aw)%32)) | int64(bH))
	eO = aw + 8
	if eO == 32 {
		goto cg
	}
	bI = eO
	bJ = eN
cf:
	if eF <= P {
		goto ch
	}
	eR = bI
	eS = bJ
	eT = Q
ci:
	bF = eR
	eH = eS
	P = P + 2
	bG = eT
	goto cd
ch:
	if bI == 0 {
		R = Q
		goto s
	}
	R = base.I32_rotl(bJ*-1028477379+Q, int32(17)) * 668265263
	goto s
cg:
	eP = base.I32_rotl(eN*-1028477379+Q, int32(17)) * 668265263
	eQ = 0
	if P < eF {
		eR = eQ
		eS = eQ
		eT = eP
		goto ci
	}
	R = eP
	goto s
Z:
	if fL == 0 {
		goto b
	}
	goto f
aa:
	if base.F64_lt(G, float64(0)) != 0 {
		goto cj
	}
	fJ = 2147483647
ck:
	if base.F64_ne(G, G) != 0 {
		goto cl
	}
	fK = fJ
cm:
	fL = fK
	goto Z
aI:
	if base.I32_wrap_i64(p) != 5 {
		goto cn
	}
	fw = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	if fw == 0 {
		goto b
	}
	lS = *(*int32)(unsafe.Add(a, _consts[39]))
	lT = *(*int32)(unsafe.Add(a, uint32(e+lS+az*24)+8))
	aF = lT + e + 17
	fx = fw
co:
	lU = *(*int32)(unsafe.Add(a, uint32(aF+-5)))
	if lU != base.I32_trunc_sat_f64_u(s) {
		goto cp
	}
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if lV&255 == 5 {
		goto f
	}
cp:
	fy = fx + -1
	if fy == 0 {
		goto b
	}
	aF = aF + 12
	fx = fy
	goto co
h:
	if D == 0 {
		goto b
	}
	lR = *(*int32)(unsafe.Add(a, uint32(B)+12))
	G = base.F64_add(base.F64_div(base.F64_convert_i32_s(D-lR), float64(20)), float64(1))
	if base.F64_gt(G, float64(-2.147483649e+09)) == 0 {
		goto aa
	}
	if base.F64_lt(G, float64(2.147483648e+09)) == 0 {
		goto aa
	}
	fL = base.I32_trunc_sat_f64_s(G)
	goto Z
aJ:
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if e9&8 != 0 {
		goto cq
	}
	if bN < 1 {
		goto b
	}
	S = C
cr:
	bO = e + S
	lz = *(*int32)(unsafe.Add(a, uint32(bO)))
	if lz != w {
		goto cs
	}
	fa = *(*int32)(unsafe.Add(a, uint32(bO+4)))
	if fa == base.I32_trunc_sat_f64_u(s) {
		D = S
		goto h
	}
	dL = int64(*(*uint8)(unsafe.Add(a, uint32(bO+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = base.F64_convert_i32_s(fa)
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = dL
	jq = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = jr
	lA = Fn2093(m, b+464, b+448)
	a = m.M
	if lA != 0 {
		D = S
		goto h
	}
cs:
	fb = S + 20
	if fb < e3 {
		S = fb
		goto cr
	}
	goto b
aK:
	e6 = e4
	goto aL
cq:
	if e9&32 == 0 {
		goto ct
	}
	js = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = jt
	fc = b + 2144
	lB = 0
	fd = *(*int32)(unsafe.Add(a, _consts[0]))
	m4 = *(*float64)(unsafe.Add(a, uint32(b+512)))
	aB = fd + base.I32_trunc_sat_f64_u(m4)
	lC = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	bP = fd + lC
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+19)))
	aC = bQ & 31
	fe = *(*int32)(unsafe.Add(a, uint32(aB)))
	ff = int32(1) << (uint(bQ) % 32)
	if ff < 16 {
		aD = lB
		goto ab
	}
	if 15 < uint32(aC) {
		goto cu
	}
	ae = base.F64_convert_i32_u(int32(5) << (uint(aC) % 32))
cv:
	if base.F64_gt(ae, float64(-2.147483649e+09)) == 0 {
		goto ac
	}
	if base.F64_lt(ae, float64(2.147483648e+09)) == 0 {
		goto ac
	}
	aD = base.I32_trunc_sat_f64_s(ae)
ab:
	bR = int32(int64(bP) + int64(int32(20)<<(uint(bQ)%32)))
	if aD == 0 {
		goto cw
	}
	base.MemoryFill(m, bR, int32(0), aD)
cw:
	if fe < 1 {
		goto cx
	}
	aE = 0
cy:
	lE = *(*int32)(unsafe.Add(a, uint32(bP+aE*20)))
	fg = lE
cz:
	T = fg & int32(int64(int32(2)<<(uint(aC)%32))+int64(int32(-1)))
	if ff < 32769 {
		goto cA
	}
	fh = 2
	fi = bR + int32(uint32(T)>>(uint(fh)%32))*20 + T<<(uint(fh)%32)&12
	lF = *(*int32)(unsafe.Add(a, uint32(fi)))
	if lF != 0 {
		goto ad
	}
	fj = aE + 1
	*(*int32)(unsafe.Add(a, uint32(fi))) = fj
	bS = fj
cB:
	if bS != fe {
		aE = bS
		goto cy
	}
cx:
	dM = 0
	*(*int64)(unsafe.Add(a, uint32(fc))) = dM
	*(*int64)(unsafe.Add(a, uint32(fc)+8)) = dM
	lH = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+4)))
	lI = lH & 223
	*(*uint8)(unsafe.Add(a, uint32(aB)+4)) = uint8(lI)
ct:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(e+C)+19)))
	fm = int32(int64(int32(20)<<(uint(bT)%32)) + int64(C))
	fn = int32(1) << (uint(bT) % 32)
	fo = int32(int64(int32(2)<<(uint(bT)%32)) + int64(int32(-1)))
	U = w & fo
	lJ = *(*int32)(unsafe.Add(a, _consts[0]))
	fp = lJ + fm
	if fn < 32769 {
		goto cC
	}
	fq = 2
	lK = *(*int32)(unsafe.Add(a, uint32(fp+int32(uint32(U)>>(uint(fq)%32))*20+U<<(uint(fq)%32)&12)))
	bU = lK
cD:
	if bU == 0 {
		goto b
	}
	fr = bU
	fs = U
cE:
	bV = C + -20 + fr*20
	bW = e + bV
	lM = *(*int32)(unsafe.Add(a, uint32(bW)))
	if lM != w {
		goto cF
	}
	ft = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	if ft == base.I32_trunc_sat_f64_u(s) {
		D = bV
		goto h
	}
	dN = int64(*(*uint8)(unsafe.Add(a, uint32(bW)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = base.F64_convert_i32_s(ft)
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = dN
	ju = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = jv
	lN = Fn2093(m, b+496, b+480)
	a = m.M
	if lN != 0 {
		D = bV
		goto h
	}
cF:
	V = (fs + 1) & fo
	lO = *(*int32)(unsafe.Add(a, _consts[0]))
	fu = lO + fm
	if fn < 32769 {
		goto cG
	}
	fv = 2
	lP = *(*int32)(unsafe.Add(a, uint32(fu+int32(uint32(V)>>(uint(fv)%32))*20+V<<(uint(fv)%32)&12)))
	bX = lP
cH:
	if bX != 0 {
		fr = bX
		fs = V
		goto cE
	}
	goto b
ac:
	lD = Fn1990(m, ae)
	a = m.M
	aD = lD
	goto ab
cu:
	ae = base.F64_convert_i32_s(int32(10) << (uint(aC) % 32))
	goto cv
cI:
	fl = aE + 1
	*(*uint16)(unsafe.Add(a, uint32(fk))) = uint16(fl)
	bS = fl
	goto cB
ad:
	fg = T + 1
	goto cz
cA:
	fk = bR + T>>3*20 + T<<1&14
	lG = int32(*(*uint16)(unsafe.Add(a, uint32(fk))))
	if lG == 0 {
		goto cI
	}
	goto ad
cC:
	lL = int32(*(*uint16)(unsafe.Add(a, uint32(fp+U>>3*20+U<<1&14))))
	bU = lL
	goto cD
cG:
	lQ = int32(*(*uint16)(unsafe.Add(a, uint32(fu+V>>3*20+V<<1&14))))
	bX = lQ
	goto cH
cn:
	if az == 1 {
		goto b
	}
	fz = *(*int32)(unsafe.Add(a, _consts[39]))
	fA = az * 24
	fB = fz + fA
	fC = e + fB
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(fC)+6)))
	if 11 < uint32(aG) {
		goto cJ
	}
	if aG == 0 {
		goto b
	}
	lW = *(*int32)(unsafe.Add(a, uint32(fC)+8))
	bY = e + lW + 8
	bZ = 0
cK:
	lX = *(*int32)(unsafe.Add(a, uint32(bY)))
	if lX == w {
		goto cL
	}
	fD = bZ + 1
	if aG != fD {
		bY = bY + 12
		bZ = fD
		goto cK
	}
	goto b
ae:
	lZ = *(*int32)(unsafe.Add(a, uint32(e+fG+fA)+8))
	fH = e + lZ + fF*12
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	if fI == base.I32_trunc_sat_f64_u(s) {
		goto f
	}
	dO = int64(*(*uint8)(unsafe.Add(a, uint32(fH+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = base.F64_convert_i32_s(fI)
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = dO
	jw = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = jx
	l4 = Fn2093(m, b+544, b+528)
	a = m.M
	if l4 == 0 {
		goto b
	}
	goto f
cL:
	fF = bZ + 1
	fG = fz
	goto ae
cJ:
	fE = Fn1188(m, fB, aG, w)
	a = m.M
	if fE == 0 {
		goto b
	}
	lY = *(*int32)(unsafe.Add(a, _consts[39]))
	fF = fE
	fG = lY
	goto ae
cj:
	fJ = -2147483648
	goto ck
cl:
	fK = 0
	goto cm
ay:
	jG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = jL
	Fn724(m, b+2144, b+192, b+176, b+160, v)
	a = m.M
	l6 = m.ExcPending
	if l6 != 0 {
		goto a
	}
	goto az
aB:
	fM = b1
	goto aC
r:
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = base.F64_convert_i32_u(aT)
	cB = base.F64_convert_i32_s(d)
	if -1 < d {
		aU = d
		goto cM
	}
	if base.F64_gt(cB, float64(0)) != 0 {
		goto cN
	}
	gE = 0
cO:
	aU = gE
cM:
	if 2147483646 < uint32(aU) {
		goto af
	}
	if base.F64_ne(cB, base.F64_convert_i32_u(aU)) != 0 {
		goto af
	}
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = j6
	Fn2077(m, aT, aU, b+208)
	a = m.M
	goto d
j:
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = j0
	mN = *(*int32)(unsafe.Add(a, _consts[39]))
	m9 = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	gB = f + base.I32_trunc_sat_f64_u(m9)
	co = int32(*(*uint16)(unsafe.Add(a, uint32(gB)+6)))
	if co != 0 {
		goto cP
	}
	gC = gB + 12
cQ:
	mO = *(*int32)(unsafe.Add(a, uint32(gC)))
	if co != 0 {
		goto cR
	}
	gD = 20
cS:
	mP = int32(*(*uint8)(unsafe.Add(a, uint32(f+mO+(ad+-1)*gD+16))))
	if mP&2 == 0 {
		goto an
	}
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = j4
	Fn668(m, b+2144, b+304, b+288)
	a = m.M
	mQ = m.ExcPending
	if mQ != 0 {
		goto a
	}
	na = *(*float64)(unsafe.Add(a, uint32(l1)))
	aT = base.I32_trunc_sat_f64_u(na)
	goto r
ag:
	if base.F64_lt(H, float64(0)) != 0 {
		goto cT
	}
	gz = 2147483647
cU:
	if base.F64_ne(H, H) != 0 {
		goto cV
	}
	cl = gz
cW:
	if cl != 0 {
		ad = cl
		goto j
	}
	goto c
ao:
	if base.I32_wrap_i64(q) != 5 {
		goto cX
	}
	gn = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	if gn == 0 {
		goto c
	}
	my = 0
	mz = *(*int32)(unsafe.Add(a, _consts[39]))
	mA = *(*int32)(unsafe.Add(a, uint32(f+mz+aK*24)+8))
	aQ = mA + f + 17
	ci = my
cY:
	mB = *(*int32)(unsafe.Add(a, uint32(aQ+-5)))
	if mB != base.I32_trunc_sat_f64_u(t) {
		goto cZ
	}
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if mC&255 == 5 {
		goto c0
	}
cZ:
	gp = ci + 1
	if gn != gp {
		aQ = aQ + 12
		ci = gp
		goto cY
	}
	goto c
g:
	if F == 0 {
		goto c
	}
	mx = *(*int32)(unsafe.Add(a, uint32(E)+12))
	H = base.F64_add(base.F64_div(base.F64_convert_i32_s(F-mx), float64(20)), float64(1))
	if base.F64_gt(H, float64(-2.147483649e+09)) == 0 {
		goto ag
	}
	if base.F64_lt(H, float64(2.147483648e+09)) == 0 {
		goto ag
	}
	gm = base.I32_trunc_sat_f64_s(H)
	if gm != 0 {
		ad = gm
		goto j
	}
	goto c
ap:
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	if f4&8 != 0 {
		goto c1
	}
	if b8 < 1 {
		goto c
	}
	aa = Z
c2:
	b9 = f + aa
	mj = *(*int32)(unsafe.Add(a, uint32(b9)))
	if mj != x {
		goto c3
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(b9+4)))
	if f5 == base.I32_trunc_sat_f64_u(t) {
		F = aa
		goto g
	}
	dP = int64(*(*uint8)(unsafe.Add(a, uint32(b9+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = base.F64_convert_i32_s(f5)
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = dP
	jO = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = jP
	mk = Fn2093(m, b+336, b+320)
	a = m.M
	if mk != 0 {
		F = aa
		goto g
	}
c3:
	f6 = aa + 20
	if f6 < fY {
		aa = f6
		goto c2
	}
	goto c
aq:
	f1 = fZ
	goto ar
c1:
	if f4&32 == 0 {
		goto c4
	}
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = jR
	f7 = b + 2144
	ml = 0
	f8 = *(*int32)(unsafe.Add(a, _consts[0]))
	m6 = *(*float64)(unsafe.Add(a, uint32(b+384)))
	aM = f8 + base.I32_trunc_sat_f64_u(m6)
	mm = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	ca = f8 + mm
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(ca)+19)))
	aN = cb & 31
	f9 = *(*int32)(unsafe.Add(a, uint32(aM)))
	ga = int32(1) << (uint(cb) % 32)
	if ga < 16 {
		aO = ml
		goto ah
	}
	if 15 < uint32(aN) {
		goto c5
	}
	af = base.F64_convert_i32_u(int32(5) << (uint(aN) % 32))
c6:
	if base.F64_gt(af, float64(-2.147483649e+09)) == 0 {
		goto ai
	}
	if base.F64_lt(af, float64(2.147483648e+09)) == 0 {
		goto ai
	}
	aO = base.I32_trunc_sat_f64_s(af)
ah:
	cc = int32(int64(ca) + int64(int32(20)<<(uint(cb)%32)))
	if aO == 0 {
		goto c7
	}
	base.MemoryFill(m, cc, int32(0), aO)
c7:
	if f9 < 1 {
		goto c8
	}
	aP = 0
c9:
	mo = *(*int32)(unsafe.Add(a, uint32(ca+aP*20)))
	gb = mo
da:
	ab = gb & int32(int64(int32(2)<<(uint(aN)%32))+int64(int32(-1)))
	if ga < 32769 {
		goto db
	}
	gc = 2
	gd = cc + int32(uint32(ab)>>(uint(gc)%32))*20 + ab<<(uint(gc)%32)&12
	mp = *(*int32)(unsafe.Add(a, uint32(gd)))
	if mp != 0 {
		goto aj
	}
	ge = aP + 1
	*(*int32)(unsafe.Add(a, uint32(gd))) = ge
	cd = ge
dc:
	if cd != f9 {
		aP = cd
		goto c9
	}
c8:
	dQ = 0
	*(*int64)(unsafe.Add(a, uint32(f7))) = dQ
	*(*int64)(unsafe.Add(a, uint32(f7)+8)) = dQ
	mr = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+4)))
	ms = mr & 223
	*(*uint8)(unsafe.Add(a, uint32(aM)+4)) = uint8(ms)
c4:
	gh = f + Z
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(gh)+19)))
	gi = int32(int64(gh) + int64(int32(20)<<(uint(ce)%32)))
	gj = x
dd:
	ac = gj & int32(int64(int32(2)<<(uint(ce)%32))+int64(int32(-1)))
	if int32(1)<<(uint(ce)%32) < 32769 {
		goto de
	}
	gk = 2
	mt = *(*int32)(unsafe.Add(a, uint32(gi+int32(uint32(ac)>>(uint(gk)%32))*20+ac<<(uint(gk)%32)&12)))
	cf = mt
df:
	if cf == 0 {
		goto c
	}
	cg = Z + -20 + cf*20
	ch = f + cg
	mv = *(*int32)(unsafe.Add(a, uint32(ch)))
	if mv != x {
		goto dg
	}
	gl = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	if gl == base.I32_trunc_sat_f64_u(t) {
		F = cg
		goto g
	}
	dR = int64(*(*uint8)(unsafe.Add(a, uint32(ch)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = base.F64_convert_i32_s(gl)
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = dR
	jS = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = jT
	mw = Fn2093(m, b+368, b+352)
	a = m.M
	if mw != 0 {
		F = cg
		goto g
	}
dg:
	gj = ac + 1
	goto dd
ai:
	mn = Fn1990(m, af)
	a = m.M
	aO = mn
	goto ah
c5:
	af = base.F64_convert_i32_s(int32(10) << (uint(aN) % 32))
	goto c6
dh:
	gg = aP + 1
	*(*uint16)(unsafe.Add(a, uint32(gf))) = uint16(gg)
	cd = gg
	goto dc
aj:
	gb = ab + 1
	goto da
db:
	gf = cc + ab>>3*20 + ab<<1&14
	mq = int32(*(*uint16)(unsafe.Add(a, uint32(gf))))
	if mq == 0 {
		goto dh
	}
	goto aj
de:
	mu = int32(*(*uint16)(unsafe.Add(a, uint32(gi+ac>>3*20+ac<<1&14))))
	cf = mu
	goto df
c0:
	ad = ci + 1
	goto j
cX:
	if aK == 1 {
		goto c
	}
	gq = *(*int32)(unsafe.Add(a, _consts[39]))
	gr = aK * 24
	gs = gq + gr
	gt = f + gs
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(gt)+6)))
	if 11 < uint32(aR) {
		goto di
	}
	if aR == 0 {
		goto c
	}
	mD = *(*int32)(unsafe.Add(a, uint32(gt)+8))
	cj = f + mD + 8
	ck = 0
dj:
	mE = *(*int32)(unsafe.Add(a, uint32(cj)))
	if mE == x {
		goto dk
	}
	gu = ck + 1
	if aR != gu {
		cj = cj + 12
		ck = gu
		goto dj
	}
	goto c
ak:
	mG = *(*int32)(unsafe.Add(a, uint32(f+gw+gr)+8))
	gx = f + mG + aS*12
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	if gy == base.I32_trunc_sat_f64_u(t) {
		ad = aS
		goto j
	}
	dS = int64(*(*uint8)(unsafe.Add(a, uint32(gx+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = base.F64_convert_i32_s(gy)
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = dS
	jU = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = jV
	mH = Fn2093(m, b+416, b+400)
	a = m.M
	if mH != 0 {
		ad = aS
		goto j
	}
	goto c
dk:
	aS = ck + 1
	gw = gq
	goto ak
di:
	gv = Fn1188(m, gs, aR, x)
	a = m.M
	if gv == 0 {
		goto c
	}
	mF = *(*int32)(unsafe.Add(a, _consts[39]))
	aS = gv
	gw = mF
	goto ak
cT:
	gz = -2147483648
	goto cU
cV:
	cl = 0
	goto cW
cP:
	gC = f + mN + co*24 + 8
	goto cQ
cR:
	gD = 12
	goto cS
cN:
	gE = -1
	goto cO
af:
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = cB
	dT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = dT
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j8
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dT
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = kb
	Fn659(m, b+2144, b+256, b+240, b+224)
	a = m.M
	mR = m.ExcPending
	if mR != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn692(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, ba, cA, cB, g9, ha, hb, S, hc, hd, he, hf, cC, cD, hg, hh int64
	var hi, hj, hk, hl, hm, hn, bb, ho, bc, cE, cF, hp, hq, hr, T, hs int64
	var ht, hu, hv, cG, hw, cH, hx, hy, cI, hz, hA, hB, hC, hD, hE, hF int64
	var hG, cJ, cK, hH, hI, hJ, hK, hL, hM, cL, hN, hO, bd, be, cM, cN int64
	var hP, hQ, hR, U, hS, hT, hU, hV, hW, hX, bf, hY, cO, cP, cQ, hZ int64
	var h0, cR, h1, h2, cS, cT, h3, h4, at, bg, u, cU, h5, h6, cV, cW int64
	var cX, cY, h7, h8, h9, ia, ib, h, ic, id, cZ, ie, ig, ih, ii, c0 int64
	var c1, ij, ik, c2, il, im, in, c3, c4, io, ip, iq, ir, is, it, iu int64
	var iv, iw, ix, iy, iz, iA, c5, iB, iC, c6, bh, iD, iE, c7, iF, iG int64
	var iH, iI, iJ, iK, iL, c8, c9, da, db, dc, bi, iM, iN, iO, iP, j int64
	var dd, iQ, iR, iS, iT, de, df, iU, iV, dg, iW, iX, dh, iY, iZ, i0 int64
	var i1, i2, di, i3, i4, i5, dj, i6, i7, i8, i9, ja, jb, jc, bj, jd int64
	var je, jf, jg, jh, dk, dl, ji, jj, au, jk, jl, jm, jn, jo, jp, jq int64
	var jr, js, jt, dm, ju, jv, jw, jx, jy, jz, jA, jB, jC, bk, V, jD int64
	var jE, jF, jG, jH, jI, jJ, jK, jL, jM, jN, jO, jP, dn, do, v, dp int64
	var jQ, jR, jS, jT, dq, dr, jU, jV, ds, jW, jX, dt, jY, jZ, j0, j1 int64
	var j2, du, j3, j4, bl, j5, j6, j7, j8, j9, ka, kb, kc, kd, ke, kf int64
	var kg, bm, kh, bn, ki, kj, kk, kl, dv, km, kn, ko, kp, kq, kr, ks int64
	var kt, ku, kv, dw, kw, kx, dx, ky, kz, bo, kA, kB, kC, kD, kE, kF int64
	var kG, kH, kI, kJ, bp, kK, kL, kM, kN int64
	var kO, b, w, kP, dy, kQ, kR, kS, dz, kT, kU, kV, kW, dA, kX, kY int32
	var kZ, dB, dC, dD, k0, av, k1, dE, k2, bq, dF, dG, br, k3, k4, k5 int32
	var k6, k7, bs, dH, k8, dI, dJ, dK, dL, k9, W, E, bt, bu, dM, F int32
	var aw, dN, dO, dP, dQ, bv, X, dR, bw, dS, dT, dU, dV, ax, bx, Y int32
	var dW, dX, dY, by, bz, dZ, d0, d1, d2, d3, bA, ay, d4, d5, la, d6 int32
	var az, bB, lb, d7, D, d8, d9, Z, aA, lc, ld, i, r, x, p, le int32
	var n, G, aB, lf, bC, aa, ea, eb, ec, ed, aC, ee, lg, lh, ef, eg int32
	var ab, bD, li, eh, lj, ei, ej, lk, ek, aD, ll, bE, bF, aE, el, em int32
	var lm, aF, bG, aG, ln, en, ac, eo, ep, lo, eq, er, lp, es, bH, lq int32
	var lr, et, bI, eu, ev, ad, ew, ls, lt, bJ, bK, bL, lu, ex, lv, H int32
	var lw, ey, ez, eA, lx, ly, aH, eB, lz, lA, eC, eD, eE, eF, eG, eH int32
	var aI, lB, bM, bN, lC, eI, eJ, lD, eK, eL, lE, eM, eN, eO, lF, o int32
	var lG, y, aJ, lH, lI, bO, lJ, lK, lL, lM, bP, lN, lO, lP, lQ, eP int32
	var k, eQ, eR, eS, eT, eU, lR, eV, eW, lS, eX, ae, I, lT, z, eY int32
	var eZ, lU, aK, aL, lV, e0, lW, bQ, e1, e2, lX, lY, e3, lZ, e4, e5 int32
	var l4, l5, l6, e6, e7, l7, bR, l8, l9, ma, bS, mb, mc, e8, md, me int32
	var c, A, s, g, J, aM, mf, bT, af, e9, fa, fb, fc, aN, fd, mg int32
	var mh, fe, ff, ag, bU, mi, fg, mj, fh, fi, mk, fj, aO, ml, bV, bW int32
	var aP, fk, fl, mm, aQ, bX, aR, mn, fm, ah, fn, fo, mo, fp, fq, mp int32
	var fr, bY, mq, mr, fs, bZ, ft, fu, ai, fv, ms, mt, b0, b1, b2, mu int32
	var fw, mv, K, mw, fx, mx, my, mz, aS, b3, mA, mB, fy, fz, fA, fB int32
	var fC, aT, mC, b4, b5, mD, fD, fE, mE, aU, fF, mF, fG, fH, mG, fI int32
	var fJ, b6, fK, mH, mI, mJ, mK, fL, mL, fM, mM, mN, mO, mP, fN, mQ int32
	var mR, fO, fP, mS, aV, mT, fQ, b7, fR, mU, aj, fS, fT, fU, mV, mW int32
	var fV, fW, mX, fX, mY, mZ, L, fY, fZ, e, b8, N, aW, m0, b9, ak int32
	var f0, aX, f1, m1, m2, f2, f3, al, ca, m3, f4, m4, f5, f6, m5, f7 int32
	var aY, m6, cb, cc, aZ, f8, f9, m7, a0, cd, a1, m8, ga, am, gb, gc int32
	var m9, gd, ge, na, gf, ce, nb, nc, gg, cf, gh, gi, an, gj, nd, ne int32
	var cg, ch, ci, nf, gk, ng, O, nh, gl, ni, nj, nk, a2, cj, nl, nm int32
	var gm, gn, gp, gq, gr, a3, nn, ck, cl, no, gs, gt, np, a4, gu, nq int32
	var gv, gw, nr, gx, gy, cm, gz, ns, nt, nu, gA, nv, gB, nw, nx, gC int32
	var gD, cn, ao, ny, gE, co, gF, nz, gG, gH, gI, nA, nB, gJ, gK, nC int32
	var gL, nD, cp, nE, nF, nG, a5, nH, nI, nJ, nK, nL, nM, ap, cq, q int32
	var gM, gN, nN, gO, gP, gQ, nO, nP, gR, nQ, gS, gT, nR, nS, nT, gU int32
	var gV, nU, cr, nV, nW, nX, cs, nY, nZ, gW, n0, n1 int32
	var ct, n2, a6, cu, n3, a7, n4, l, cv, cw, n5, a8, gX, n6, n7, cx float64
	var gY, B, n8, f, n9, aq, P, oa, ob, oc, od, oe, of, og, oh, C float64
	var oi, gZ, d, oj, ar, Q, ok, ol, om, g0, on, oo, op, g1, oq, g2 float64
	var cy, or, as, R, os, g3, ot, ou, g4, g5, g6, g7, cz, ov, a9, ow float64
	var g8 float64
	_ = lG
	t = 0
	kO = m.G0
	b = kO - 1664
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = t
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if w != 33 {
		goto av
	}
	ct = *(*float64)(unsafe.Add(a, uint32(l2)))
	ba = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(ba) != 7 {
		a6 = ct
		S = ba
		goto z
	}
	if base.I32_trunc_sat_f64_u(ct) == 0 {
		a6 = ct
		S = ba
		goto z
	}
	cA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = cA
	cB = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = cB
	g9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ha
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cA
	Fn660(m, b+1632, b+96, b+80)
	a = m.M
	kP = m.ExcPending
	if kP != 0 {
		goto a
	}
	n2 = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	hb = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	a6 = n2
	S = hb
z:
	dy = base.I32_wrap_i64(S)
	if dy != 5 {
		goto aw
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = a6
A:
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = cD
	hg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = hh
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cC
	hi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hl
	Fn665(m, b+1648, b+48, b+32, b+16, b)
	a = m.M
	kR = m.ExcPending
	if kR != 0 {
		goto a
	}
	hm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hn
b:
	m.G0 = b + 1664
	return
av:
	bb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = bb
	ho = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = ho
	if base.I32_wrap_i64(bb) == 7 {
		bd = bb
		goto B
	}
	if 11 < uint32(w+-80) {
		goto ax
	}
	cu = *(*float64)(unsafe.Add(a, uint32(l2)))
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(bc) != 7 {
		a7 = cu
		T = bc
		goto C
	}
	if base.I32_trunc_sat_f64_u(cu) == 0 {
		a7 = cu
		T = bc
		goto C
	}
	cE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = cE
	cF = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = cF
	hp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = hq
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = cE
	Fn660(m, b+1632, b+1424, b+1408)
	a = m.M
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	n3 = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	hr = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	a7 = n3
	T = hr
C:
	dz = base.I32_wrap_i64(T)
	if dz != 5 {
		goto ay
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = a7
D:
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = cG
	hw = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(l2))) = hw
	if cG&4294967167 == 67 {
		goto az
	}
	cH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = cH
aA:
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = cI
	hz = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = hz
	if base.I32_wrap_i64(cI) != 1 {
		goto e
	}
	hA = *(*int64)(unsafe.Add(a, uint32(l1)))
	hB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	hC = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = hC
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = hB
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = hA
	hD = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = hF
	Fn731(m, l0, b+1344, b+1328, b+1312)
	a = m.M
	kV = m.ExcPending
	if kV == 0 {
		goto b
	}
a:
	return
aw:
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = a6
	if dy&-129 == 67 {
		hc = *(*int64)(unsafe.Add(a, uint32(b)+1656))
		*(*int64)(unsafe.Add(a, uint32(b)+1640)) = hc
		hd = *(*int64)(unsafe.Add(a, uint32(b)+1648))
		*(*int64)(unsafe.Add(a, uint32(b)+1632)) = hd
		goto A
	}
	he = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hf
	Fn575(m, b+1632, b+64)
	a = m.M
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	goto A
B:
	cv = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	av = base.I32_trunc_sat_f64_u(cv)
	if av == 0 {
		goto aB
	}
	cw = *(*float64)(unsafe.Add(a, uint32(l2)))
	be = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(be) != 7 {
		a8 = cw
		U = be
		goto E
	}
	if base.I32_trunc_sat_f64_u(cw) == 0 {
		a8 = cw
		U = be
		goto E
	}
	cM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = cM
	cN = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = cN
	hP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = hQ
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cM
	Fn660(m, b+1632, b+1296, b+1280)
	a = m.M
	k1 = m.ExcPending
	if k1 != 0 {
		goto a
	}
	n5 = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	hR = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	a8 = n5
	U = hR
E:
	dE = base.I32_wrap_i64(U)
	if dE != 5 {
		goto aC
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = a8
F:
	hW = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(l2))) = hX
	if w != 36 {
		goto aD
	}
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gX = *(*float64)(unsafe.Add(a, uint32(l2)))
	bq = *(*int32)(unsafe.Add(a, _consts[0]))
	n6 = *(*float64)(unsafe.Add(a, uint32(l1)))
	dF = base.I32_trunc_sat_f64_u(n6)
	dG = *(*int32)(unsafe.Add(a, uint32(bq+dF)))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bf
	hY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = hY
	br = Fn802(m, b+1248)
	a = m.M
	k3 = m.ExcPending
	if k3 != 0 {
		goto a
	}
	if br == -1 {
		goto aE
	}
	if br < dG {
		goto aF
	}
	cO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = cO
r:
	k7 = *(*int32)(unsafe.Add(a, uint32(b)+1528))
	if k7 != 0 {
		goto aG
	}
	n7 = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	if base.I32_trunc_sat_f64_u(n7) == 0 {
		goto aH
	}
aG:
	h3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = h4
	goto b
e:
	hL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = hM
	Fn662(m, b+1568, b+1360)
	a = m.M
	k0 = m.ExcPending
	if k0 != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	if base.I32_wrap_i64(cL) == 7 {
		bd = cL
		goto B
	}
	hN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hO
	goto b
ax:
	if w != 9 {
		goto e
	}
	kW = *(*int32)(unsafe.Add(a, _consts[0]))
	n4 = *(*float64)(unsafe.Add(a, uint32(l1)))
	dA = kW + base.I32_trunc_sat_f64_u(n4)
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(dA)+20)))
	if kX != 0 {
		goto e
	}
	hG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hG&4294967167 != 67 {
		goto e
	}
	cJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = cJ
	cK = 4643774165772402688
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = cK
	hH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = hI
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = cJ
	kY = Fn2093(m, b+1456, b+1440)
	a = m.M
	if kY == 0 {
		goto e
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if kZ != 1 {
		goto e
	}
	l = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_ne(l, base.F64_trunc(l)) != 0 {
		goto e
	}
	if base.F64_gt(l, float64(2.147483647e+09)) != 0 {
		goto e
	}
	if base.F64_lt(l, float64(-2.147483648e+09)) != 0 {
		goto e
	}
	if base.F64_ne(l, float64(0)) != 0 {
		goto aI
	}
	if base.F64_lt(base.F64_div(float64(1), l), float64(0)) != 0 {
		goto e
	}
aI:
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto G
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto G
	}
	dD = base.I32_trunc_sat_f64_s(l)
aJ:
	*(*int32)(unsafe.Add(a, uint32(dA)+8)) = dD
	hJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hK
	goto b
ay:
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = a7
	if dz&-129 == 67 {
		hs = *(*int64)(unsafe.Add(a, uint32(b)+1656))
		*(*int64)(unsafe.Add(a, uint32(b)+1640)) = hs
		ht = *(*int64)(unsafe.Add(a, uint32(b)+1648))
		*(*int64)(unsafe.Add(a, uint32(b)+1632)) = ht
		goto D
	}
	hu = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = hv
	Fn575(m, b+1632, b+1392)
	a = m.M
	kT = m.ExcPending
	if kT != 0 {
		goto a
	}
	goto D
az:
	hx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = hy
	Fn615(m, b+1648, b+1376)
	a = m.M
	kU = m.ExcPending
	if kU != 0 {
		goto a
	}
	goto aA
G:
	if base.F64_lt(l, float64(0)) != 0 {
		goto aK
	}
	dB = 2147483647
aL:
	if base.F64_ne(l, l) != 0 {
		goto aM
	}
	dC = dB
aN:
	dD = dC
	goto aJ
aK:
	dB = -2147483648
	goto aL
aM:
	dC = 0
	goto aN
h:
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	J = g + av
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(J)+6)))
	if aM != 0 {
		goto aO
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = bd
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = cv
	mf = *(*int32)(unsafe.Add(a, uint32(J)))
	bT = mf * 20
	af = *(*int32)(unsafe.Add(a, uint32(J)+12))
	e9 = bT + af
	if s == 0 {
		goto aP
	}
	if bT < 1 {
		goto d
	}
	fa = base.I32_trunc_sat_f64_u(d)
	fb = 2147483647
	if uint32(fa) < uint32(fb) {
		goto aQ
	}
	fc = fb
aR:
	aN = af
aS:
	fd = g + aN
	mg = *(*int32)(unsafe.Add(a, uint32(fd+4)))
	if mg != fc {
		goto aT
	}
	mh = int32(*(*uint8)(unsafe.Add(a, uint32(fd+18))))
	if mh&255 == 5 {
		K = aN
		goto k
	}
aT:
	fe = aN + 20
	if fe < e9 {
		aN = fe
		goto aS
	}
d:
	if w != 7 {
		goto aU
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = dh
	iY = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = iY
	fK = base.I32_wrap_i64(dh)
	if fK == 7 {
		goto H
	}
	if fK != 33 {
		goto aV
	}
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = i0
	Fn664(m, b+1632, b+624)
	a = m.M
	mH = m.ExcPending
	if mH != 0 {
		goto a
	}
I:
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = i5
aW:
	jf = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = jg
	if c == 212292208 {
		goto aX
	}
	jh = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	bk = jh
aY:
	if bk == 0 {
		goto j
	}
	V = bk
J:
	g1 = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	if V != 7 {
		goto aZ
	}
	if base.I32_trunc_sat_f64_u(g1) == 0 {
		goto j
	}
aZ:
	fX = base.I32_wrap_i64(V)
	if fX == 7 {
		dn = V
		g2 = g1
		goto K
	}
	if fX != 33 {
		goto a0
	}
	jD = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = jK
	Fn665(m, b+1648, b+528, b+512, b+496, b+480)
	a = m.M
	mY = m.ExcPending
	if mY != 0 {
		goto a
	}
	jL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jM
	goto b
l:
	ic = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = id
	p = Fn802(m, b+1088)
	a = m.M
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	G = n + av
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(G)+6)))
	if aB != 0 {
		goto a1
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = bd
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = cv
	lf = *(*int32)(unsafe.Add(a, uint32(G)))
	bC = lf * 20
	aa = *(*int32)(unsafe.Add(a, uint32(G)+12))
	ea = bC + aa
	if x == 0 {
		goto a2
	}
	if bC < 1 {
		goto p
	}
	eb = base.I32_trunc_sat_f64_u(f)
	ec = 2147483647
	if uint32(eb) < uint32(ec) {
		goto a3
	}
	ed = ec
a4:
	aC = aa
a5:
	ee = n + aC
	lg = *(*int32)(unsafe.Add(a, uint32(ee+4)))
	if lg != ed {
		goto a6
	}
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(ee+18))))
	if lh&255 == 5 {
		H = aC
		goto m
	}
a6:
	ef = aC + 20
	if ef < ea {
		aC = ef
		goto a5
	}
p:
	o = 0
f:
	if p == -1 {
		d = f
		j = h
		c = i
		A = r
		s = x
		goto h
	}
	if o != 0 {
		d = f
		j = h
		c = i
		A = r
		s = x
		goto h
	}
	lG = 0
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	oa = *(*float64)(unsafe.Add(a, uint32(l1)))
	aJ = base.I32_trunc_sat_f64_u(oa)
	lH = *(*int32)(unsafe.Add(a, _consts[45]))
	if lH != 0 {
		goto a7
	}
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(y+av)+5)))
	if lI&255 == 0 {
		goto s
	}
a7:
	bO = y + aJ
	lJ = *(*int32)(unsafe.Add(a, uint32(bO)))
	if uint32(lJ) <= uint32(p) {
		goto L
	}
	lK = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	if uint32(lK) <= uint32(p) {
		goto L
	}
	lL = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	in = *(*int64)(unsafe.Add(a, uint32(y+lL+p<<3)))
	if in != 0 {
		goto s
	}
L:
	c3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = c3
	c4 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = c4
	io = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	it = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = it
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = is
	Fn812(m, b+1648, b+960, b+944, i, b+928, b+912)
	a = m.M
	lM = m.ExcPending
	if lM != 0 {
		goto a
	}
	ob = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	if base.F64_eq(ob, float64(0)) != 0 {
		goto s
	}
	iu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iv
	goto b
M:
	bu = base.I32_trunc_sat_f64_u(B)
	dM = 2147483647
	if uint32(bu) < uint32(dM) {
		goto a8
	}
	F = dM
a9:
	aw = *(*int32)(unsafe.Add(a, uint32(W+bu)))
	if bt != 67 {
		goto ba
	}
	dN = 1
	dO = aw << (uint(dN) % 32)
	if dN <= dO {
		goto bb
	}
	D = 374761393
n:
	d8 = (int32(uint32(D)>>15) ^ D) * -2048144777
	d9 = (int32(uint32(d8)>>13) ^ d8) * -1028477379
	Z = int32(uint32(d9)>>16) ^ d9
	if w == 72 {
		goto bc
	}
	d = B
	j = u
	c = Z
	A = E
	s = 0
	goto h
aB:
	Fn2001(m, 42, 6296)
	a = m.M
	k9 = m.ExcPending
	if k9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = a8
	if dE&-129 == 67 {
		hS = *(*int64)(unsafe.Add(a, uint32(b)+1656))
		*(*int64)(unsafe.Add(a, uint32(b)+1640)) = hS
		hT = *(*int64)(unsafe.Add(a, uint32(b)+1648))
		*(*int64)(unsafe.Add(a, uint32(b)+1632)) = hT
		goto F
	}
	hU = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = hV
	Fn575(m, b+1632, b+1264)
	a = m.M
	k2 = m.ExcPending
	if k2 != 0 {
		goto a
	}
	goto F
bd:
	dK = 0
	dL = 1
	if w == 72 {
		f = cx
		h = at
		i = dK
		r = bs
		x = dL
		goto l
	}
	d = cx
	j = at
	c = dK
	A = bs
	s = dL
	goto h
aH:
	dI = l2 + 8
	gY = *(*float64)(unsafe.Add(a, uint32(l2)))
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dJ = base.I32_wrap_i64(bg)
	if dJ != 5 {
		B = gY
		u = bg
		W = bq
		E = dI
		bt = dJ
		goto M
	}
	d = gY
	j = bg
	c = 0
	A = dI
	s = 1
	goto h
aD:
	bs = l2 + 8
	cx = *(*float64)(unsafe.Add(a, uint32(l2)))
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dH = base.I32_wrap_i64(at)
	if dH == 5 {
		goto bd
	}
	k8 = *(*int32)(unsafe.Add(a, _consts[0]))
	B = cx
	u = at
	W = k8
	E = bs
	bt = dH
	goto M
aE:
	if base.I32_wrap_i64(bf) != 195 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = bf
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = gX
	k5 = *(*int32)(unsafe.Add(a, uint32(bq+base.I32_trunc_sat_f64_u(gX))))
	if k5 != 6 {
		goto t
	}
	cR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = cR
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = h2
	cS = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cR
	k6 = Fn2093(m, b+1200, b+1184)
	a = m.M
	if k6 == 0 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = base.F64_convert_i32_s(dG)
	goto r
aF:
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = base.F64_convert_i32_u(dF)
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = base.F64_convert_i32_s(br)
	cP = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = cP
	cQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cQ
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = h0
	Fn697(m, b+1520, b+1232, b+1216)
	a = m.M
	k4 = m.ExcPending
	if k4 != 0 {
		goto a
	}
	goto r
t:
	cT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = cT
	goto r
a8:
	F = bu
	goto a9
ba:
	bA = F + aw
	if aw < 4 {
		az = F
		bB = 374761393
		goto be
	}
	ay = F
	d4 = 374761393
bf:
	d5 = ay + 4
	la = *(*int32)(unsafe.Add(a, uint32(W+4+ay)))
	d6 = base.I32_rotl(la*-1028477379+d4, int32(17)) * 668265263
	if ay+8 <= bA {
		ay = d5
		d4 = d6
		goto bf
	}
	az = d5
	bB = d6
be:
	if bA == az {
		D = bB
		goto n
	}
	lb = *(*int32)(unsafe.Add(a, uint32(W+az)+4))
	d7 = -1
	D = base.I32_rotl(lb&int32(int64(d7<<(uint((bA-az)<<3)%32))^int64(d7))*-1028477379+bB, int32(17)) * 668265263
	goto n
bb:
	dP = dO + F
	dQ = 0
	bv = dQ
	X = F + 2
	dR = dQ
	bw = 374761393
bg:
	dS = int32(*(*uint16)(unsafe.Add(a, uint32(W+X+2))))
	dT = int32(int64(dS&255<<(uint(bv)%32)) | int64(dR))
	dU = bv + 8
	if dU != 32 {
		ax = dU
		bx = dT
		Y = bw
		goto bh
	}
	dV = 0
	ax = dV
	bx = dV
	Y = base.I32_rotl(dT*-1028477379+bw, int32(17)) * 668265263
bh:
	dW = int32(uint32(dS) >> 8)
	if dW == 0 {
		by = ax
		bz = bx
		goto bi
	}
	dX = int32(int64(dW<<(uint(ax)%32)) | int64(bx))
	dY = ax + 8
	if dY == 32 {
		goto bj
	}
	by = dY
	bz = dX
bi:
	if dP <= X {
		goto bk
	}
	d1 = by
	d2 = bz
	d3 = Y
bl:
	bv = d1
	X = X + 2
	dR = d2
	bw = d3
	goto bg
bk:
	if by == 0 {
		D = Y
		goto n
	}
	D = base.I32_rotl(bz*-1028477379+Y, int32(17)) * 668265263
	goto n
bj:
	dZ = base.I32_rotl(dX*-1028477379+Y, int32(17)) * 668265263
	d0 = 0
	if X < dP {
		d1 = d0
		d2 = d0
		d3 = dZ
		goto bl
	}
	D = dZ
	goto n
bc:
	aA = 0
	if bt != 195 {
		f = B
		h = u
		i = Z
		r = E
		x = aA
		goto l
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = u
	if base.I32_wrap_i64(u) != 195 {
		f = B
		h = u
		i = Z
		r = E
		x = aA
		goto l
	}
	if aw != 6 {
		f = B
		h = u
		i = Z
		r = E
		x = aA
		goto l
	}
	cU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = cU
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = h6
	cV = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cU
	lc = Fn2093(m, b+1168, b+1152)
	a = m.M
	if lc == 0 {
		f = B
		h = u
		i = Z
		r = E
		x = aA
		goto l
	}
	n8 = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(n8))
	cW = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = cW
	cX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = cX
	cY = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cW
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	h9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = h9
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = h8
	Fn709(m, b+1648, b+1136, b+1120, b+1104)
	a = m.M
	ld = m.ExcPending
	if ld != 0 {
		goto a
	}
	ia = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ib
	goto b
a1:
	if x == 0 {
		goto bm
	}
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	if eA != 0 {
		goto bn
	}
	o = 0
	goto f
m:
	if H != 0 {
		goto bo
	}
	o = 0
	goto f
a2:
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	if eg&8 != 0 {
		goto bp
	}
	if bC < 1 {
		goto p
	}
	ab = aa
bq:
	bD = n + ab
	li = *(*int32)(unsafe.Add(a, uint32(bD)))
	if li != i {
		goto br
	}
	eh = *(*int32)(unsafe.Add(a, uint32(bD+4)))
	if eh == base.I32_trunc_sat_f64_u(f) {
		H = ab
		goto m
	}
	cZ = int64(*(*uint8)(unsafe.Add(a, uint32(bD+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = base.F64_convert_i32_s(eh)
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = cZ
	ie = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ig
	lj = Fn2093(m, b+992, b+976)
	a = m.M
	if lj != 0 {
		H = ab
		goto m
	}
br:
	ei = ab + 20
	if ei < ea {
		ab = ei
		goto bq
	}
	goto p
a3:
	ed = eb
	goto a4
bp:
	if eg&32 == 0 {
		goto bs
	}
	ih = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ii
	ej = b + 1648
	lk = 0
	ek = *(*int32)(unsafe.Add(a, _consts[0]))
	n9 = *(*float64)(unsafe.Add(a, uint32(b+1040)))
	aD = ek + base.I32_trunc_sat_f64_u(n9)
	ll = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	bE = ek + ll
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+19)))
	aE = bF & 31
	el = *(*int32)(unsafe.Add(a, uint32(aD)))
	em = int32(1) << (uint(bF) % 32)
	if em < 16 {
		aF = lk
		goto N
	}
	if 15 < uint32(aE) {
		goto bt
	}
	aq = base.F64_convert_i32_u(int32(5) << (uint(aE) % 32))
bu:
	if base.F64_gt(aq, float64(-2.147483649e+09)) == 0 {
		goto O
	}
	if base.F64_lt(aq, float64(2.147483648e+09)) == 0 {
		goto O
	}
	aF = base.I32_trunc_sat_f64_s(aq)
N:
	bG = int32(int64(bE) + int64(int32(20)<<(uint(bF)%32)))
	if aF == 0 {
		goto bv
	}
	base.MemoryFill(m, bG, int32(0), aF)
bv:
	if el < 1 {
		goto bw
	}
	aG = 0
bx:
	ln = *(*int32)(unsafe.Add(a, uint32(bE+aG*20)))
	en = ln
by:
	ac = en & int32(int64(int32(2)<<(uint(aE)%32))+int64(int32(-1)))
	if em < 32769 {
		goto bz
	}
	eo = 2
	ep = bG + int32(uint32(ac)>>(uint(eo)%32))*20 + ac<<(uint(eo)%32)&12
	lo = *(*int32)(unsafe.Add(a, uint32(ep)))
	if lo != 0 {
		goto P
	}
	eq = aG + 1
	*(*int32)(unsafe.Add(a, uint32(ep))) = eq
	bH = eq
bA:
	if bH != el {
		aG = bH
		goto bx
	}
bw:
	c0 = 0
	*(*int64)(unsafe.Add(a, uint32(ej))) = c0
	*(*int64)(unsafe.Add(a, uint32(ej)+8)) = c0
	lq = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+4)))
	lr = lq & 223
	*(*uint8)(unsafe.Add(a, uint32(aD)+4)) = uint8(lr)
bs:
	et = n + aa
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(et)+19)))
	eu = int32(int64(et) + int64(int32(20)<<(uint(bI)%32)))
	ev = i
bB:
	ad = ev & int32(int64(int32(2)<<(uint(bI)%32))+int64(int32(-1)))
	if int32(1)<<(uint(bI)%32) < 32769 {
		goto bC
	}
	ew = 2
	ls = *(*int32)(unsafe.Add(a, uint32(eu+int32(uint32(ad)>>(uint(ew)%32))*20+ad<<(uint(ew)%32)&12)))
	bJ = ls
bD:
	if bJ == 0 {
		goto p
	}
	bK = aa + -20 + bJ*20
	bL = n + bK
	lu = *(*int32)(unsafe.Add(a, uint32(bL)))
	if lu != i {
		goto bE
	}
	ex = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	if ex == base.I32_trunc_sat_f64_u(f) {
		H = bK
		goto m
	}
	c1 = int64(*(*uint8)(unsafe.Add(a, uint32(bL)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = base.F64_convert_i32_s(ex)
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = c1
	ij = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ik
	lv = Fn2093(m, b+1024, b+1008)
	a = m.M
	if lv != 0 {
		H = bK
		goto m
	}
bE:
	ev = ad + 1
	goto bB
O:
	lm = Fn1990(m, aq)
	a = m.M
	aF = lm
	goto N
bt:
	aq = base.F64_convert_i32_s(int32(10) << (uint(aE) % 32))
	goto bu
bF:
	es = aG + 1
	*(*uint16)(unsafe.Add(a, uint32(er))) = uint16(es)
	bH = es
	goto bA
P:
	en = ac + 1
	goto by
bz:
	er = bG + ac>>3*20 + ac<<1&14
	lp = int32(*(*uint16)(unsafe.Add(a, uint32(er))))
	if lp == 0 {
		goto bF
	}
	goto P
bC:
	lt = int32(*(*uint16)(unsafe.Add(a, uint32(eu+ad>>3*20+ad<<1&14))))
	bJ = lt
	goto bD
bo:
	lw = *(*int32)(unsafe.Add(a, uint32(G)+12))
	P = base.F64_add(base.F64_div(base.F64_convert_i32_s(H-lw), float64(20)), float64(1))
	if base.F64_gt(P, float64(-2.147483649e+09)) == 0 {
		goto bG
	}
	if base.F64_lt(P, float64(2.147483648e+09)) != 0 {
		o = base.I32_trunc_sat_f64_s(P)
		goto f
	}
bG:
	if base.F64_lt(P, float64(0)) != 0 {
		goto bH
	}
	ey = 2147483647
bI:
	if base.F64_ne(P, P) != 0 {
		goto bJ
	}
	ez = ey
bK:
	o = ez
	goto f
bH:
	ey = -2147483648
	goto bI
bJ:
	ez = 0
	goto bK
bm:
	if aB != 1 {
		goto bL
	}
	o = 0
	goto f
bn:
	lx = *(*int32)(unsafe.Add(a, _consts[39]))
	ly = *(*int32)(unsafe.Add(a, uint32(n+lx+aB*24)+8))
	aH = ly + n + 17
	eB = eA
bM:
	lz = *(*int32)(unsafe.Add(a, uint32(aH+-5)))
	if lz != base.I32_trunc_sat_f64_u(f) {
		goto bN
	}
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if lA&255 == 5 {
		goto bO
	}
bN:
	eC = eB + -1
	if eC != 0 {
		aH = aH + 12
		eB = eC
		goto bM
	}
	o = 0
	goto f
bO:
	d = f
	j = h
	c = i
	A = r
	s = 1
	goto h
bL:
	eD = 0
	eE = *(*int32)(unsafe.Add(a, _consts[39]))
	eF = aB * 24
	eG = eE + eF
	eH = n + eG
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(eH)+6)))
	if 11 < uint32(aI) {
		goto bP
	}
	if aI == 0 {
		o = eD
		goto f
	}
	lB = *(*int32)(unsafe.Add(a, uint32(eH)+8))
	bM = n + lB + 8
	bN = 0
bQ:
	lC = *(*int32)(unsafe.Add(a, uint32(bM)))
	if lC == i {
		goto bR
	}
	eI = bN + 1
	if aI != eI {
		bM = bM + 12
		bN = eI
		goto bQ
	}
	o = 0
	goto f
Q:
	lE = *(*int32)(unsafe.Add(a, uint32(n+eL+eF)+8))
	eM = n + lE + eK*12
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	if eN != base.I32_trunc_sat_f64_u(f) {
		goto bS
	}
	d = f
	j = h
	c = i
	A = r
	s = 0
	goto h
bR:
	eK = bN + 1
	eL = eE
	goto Q
bP:
	eJ = Fn1188(m, eG, aI, i)
	a = m.M
	if eJ == 0 {
		o = eD
		goto f
	}
	lD = *(*int32)(unsafe.Add(a, _consts[39]))
	eK = eJ
	eL = lD
	goto Q
bS:
	c2 = int64(*(*uint8)(unsafe.Add(a, uint32(eM+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = base.F64_convert_i32_s(eN)
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = c2
	il = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = im
	eO = 0
	lF = Fn2093(m, b+1072, b+1056)
	a = m.M
	if lF == eO {
		o = eO
		goto f
	}
	d = f
	j = h
	c = i
	A = r
	s = 0
	goto h
s:
	bP = y + aJ
	lN = *(*int32)(unsafe.Add(a, uint32(bP)))
	if uint32(lN) <= uint32(p) {
		goto R
	}
	lO = *(*int32)(unsafe.Add(a, uint32(bP)+8))
	if uint32(lO) <= uint32(p) {
		goto R
	}
	lP = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	iw = *(*int64)(unsafe.Add(a, uint32(y+lP+p<<3)))
	if iw != 0 {
		goto bT
	}
R:
	ix = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = iy
	Fn1036(m, b+1648, b+896)
	a = m.M
	lQ = m.ExcPending
	if lQ != 0 {
		goto a
	}
	oc = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	if base.F64_eq(oc, float64(0)) == 0 {
		iz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iz
		iA = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = iA
		goto b
	}
bT:
	eP = 2147483647
	if uint32(aJ) < uint32(eP) {
		goto bU
	}
	k = eP
bV:
	eQ = p + 1
	eR = Fn2076(m, k, eQ)
	a = m.M
	eS = 2147483647
	if uint32(eR) < uint32(eS) {
		goto bW
	}
	eT = eS
bX:
	eU = y + k
	lR = *(*int32)(unsafe.Add(a, uint32(eU)))
	if p < lR {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(eU))) = eQ
bY:
	eV = eT + p<<3
	c5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	eW = base.I32_wrap_i64(c5)
	if eW != 1 {
		goto u
	}
	if c5 == 1 {
		eX = l3
		goto bZ
	}
	iB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = iC
	Fn782(m, b+1648, b+880)
	a = m.M
	lS = m.ExcPending
	if lS != 0 {
		goto a
	}
	eX = b + 1648
bZ:
	c6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = c6
	bh = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = bh
	od = *(*float64)(unsafe.Add(a, uint32(eX)))
	iD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = iE
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bh
	ae = b + 864
	I = b + 848
	lT = m.G0
	z = lT - 32
	m.G0 = z
	c7 = *(*int64)(unsafe.Add(a, uint32(ae)+8))
	if c7 != bh {
		goto b0
	}
	iF = *(*int64)(unsafe.Add(a, uint32(I)+8))
	oe = *(*float64)(unsafe.Add(a, uint32(ae)))
	of = *(*float64)(unsafe.Add(a, uint32(I)))
	aK = base.B2i32(iF == 1) & base.F64_eq(oe, of)
v:
	m.G0 = z + 32
	if base.F64_ne(base.F64_div(float64(1), od), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto u
	}
	if aK == 0 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(y+eV))) = -2243003720663040
S:
	iO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iP
	goto b
bU:
	k = aJ
	goto bV
bW:
	eT = eR
	goto bX
u:
	iK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = iL
	aL = b + 832
	c8 = *(*int64)(unsafe.Add(a, uint32(aL)+8))
	c9 = c8 + -1
	if 3 < uint64(c9) {
		goto T
	}
	switch base.I32_wrap_i64(c9) {
	default:
	case 1, 2:
		goto T
	case 3:
		goto b1
	}
	da = *(*int64)(unsafe.Add(a, uint32(aL)))
	if 18444492273895866367 < uint64(da) {
		goto b2
	}
	db = da
b3:
	bi = db
U:
	*(*int64)(unsafe.Add(a, uint32(y+eV))) = bi
	if uint32(eW) < 3 {
		goto S
	}
	lX = 72
	if k == 0 {
		goto i
	}
	lY = 0
	e3 = *(*int32)(unsafe.Add(a, _consts[6]))
	if e3 == lY {
		goto i
	}
	if uint32(k) < uint32(e3) {
		goto b4
	}
	lZ = *(*int32)(unsafe.Add(a, _consts[8]))
	e4 = int32(uint32(k) >> 5)
	e5 = lZ + e4&134217472 + e4&224
	iM = *(*int64)(unsafe.Add(a, uint32(e5)))
	iN = *(*int64)(unsafe.Add(a, uint32(e5)+16))
	if iM&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(k)>>4)))%64))&(iN^-1) == 0 {
		goto b5
	}
b4:
	l4 = *(*int32)(unsafe.Add(a, _consts[7]))
	l5 = 1
	*(*uint8)(unsafe.Add(a, uint32(l4+int32(uint32(k)>>9)))) = uint8(l5)
b5:
	l6 = *(*int32)(unsafe.Add(a, _consts[5]))
	e6 = l6 + int32(uint32(k)>>4)
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(e6))))
	if e7 == 72 {
		goto i
	}
	if e7 == 246 {
		goto i
	}
	l7 = *(*int32)(unsafe.Add(a, _consts[46]))
	bR = int32(uint32(k) >> 13)
	l8 = int32(*(*uint8)(unsafe.Add(a, uint32(l7+bR))))
	switch l8 + -1 {
	case 0:
		goto b6
	case 1:
		goto b7
	default:
	}
i:
	goto S
b0:
	eY = *(*int32)(unsafe.Add(a, uint32(I)+8))
	eZ = base.I32_wrap_i64(c7)
	if eZ&-129 != 67 {
		goto b8
	}
	if eY&-129 == 67 {
		iG = *(*int64)(unsafe.Add(a, uint32(ae)+8))
		*(*int64)(unsafe.Add(a, uint32(z)+24)) = iG
		iH = *(*int64)(unsafe.Add(a, uint32(ae)))
		*(*int64)(unsafe.Add(a, uint32(z)+16)) = iH
		iI = *(*int64)(unsafe.Add(a, uint32(I)))
		*(*int64)(unsafe.Add(a, uint32(z))) = iI
		iJ = *(*int64)(unsafe.Add(a, uint32(I)+8))
		*(*int64)(unsafe.Add(a, uint32(z)+8)) = iJ
		lU = Fn2093(m, z+16, z)
		a = m.M
		aK = lU
		goto v
	}
b8:
	if eZ != eY {
		aK = 0
		goto v
	}
	og = *(*float64)(unsafe.Add(a, uint32(ae)))
	oh = *(*float64)(unsafe.Add(a, uint32(I)))
	aK = base.B2i32(base.I32_trunc_sat_f64_u(og) == base.I32_trunc_sat_f64_u(oh))
	goto v
V:
	bi = c8<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(gZ)) | -2251799813685248
	goto U
T:
	oi = *(*float64)(unsafe.Add(a, uint32(aL)))
	gZ = oi
	goto V
b1:
	C = *(*float64)(unsafe.Add(a, uint32(aL)))
	if base.F64_ge(C, float64(0)) == 0 {
		goto b9
	}
	if base.F64_lt(C, float64(4.294967296e+09)) != 0 {
		gZ = C
		goto V
	}
b9:
	if base.F64_ge(C, float64(2.251799813685248e+15)) == 0 {
		goto W
	}
	if base.F64_lt(C, float64(2.251804108652544e+15)) == 0 {
		goto W
	}
	e2 = base.I32_trunc_sat_f64_u(base.F64_add(C, float64(-2.251799813685248e+15)))
ca:
	bi = base.I64_extend_i32_u(e2) | -2212217395085312
	goto U
b2:
	db = 9221120237041090560
	goto b3
W:
	lV = 0
	e0 = Fn1981(m, lV, 4)
	a = m.M
	lW = *(*int32)(unsafe.Add(a, _consts[0]))
	bQ = e0 + lW
	dc = base.I64_trunc_sat_f64_u(base.F64_abs(C))
	*(*int64)(unsafe.Add(a, uint32(bQ)+8)) = dc
	*(*int32)(unsafe.Add(a, uint32(bQ))) = base.F64_lt(C, float64(0))
	if uint64(dc) < 4294967296 {
		goto cb
	}
	e1 = 2
cc:
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = e1
	e2 = e0
	goto ca
cb:
	e1 = 1
	goto cc
X:
	*(*uint8)(unsafe.Add(a, uint32(e6))) = uint8(lX)
	goto i
b7:
	if k&8191 != 0 {
		goto i
	}
	goto X
b6:
	l9 = 0
	ma = *(*int32)(unsafe.Add(a, _consts[47]))
	bS = ma + bR*12
	mb = int32(*(*uint8)(unsafe.Add(a, uint32(bS)+2)))
	if mb&8 == l9 {
		e8 = bR
		goto cd
	}
	mc = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	e8 = mc
cd:
	md = int32(*(*uint16)(unsafe.Add(a, uint32(bS))))
	me = base.I32_rem_u_s(k-e8<<13, md)
	if me == 0 {
		goto X
	}
	goto i
Y:
	kI = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = kJ
	cq = *(*int32)(unsafe.Add(a, _consts[0]))
	ow = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	q = base.I32_trunc_sat_f64_u(ow)
	gM = cq + q
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+12))
	bp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	g8 = *(*float64)(unsafe.Add(a, uint32(l3)))
	nN = int32(*(*uint16)(unsafe.Add(a, uint32(gM)+6)))
	if nN != 0 {
		goto ce
	}
	gO = cq + gN + ap*20
	*(*uint8)(unsafe.Add(a, uint32(gO)+17)) = uint8(bp)
	*(*float64)(unsafe.Add(a, uint32(gO)+8)) = g8
cf:
	if uint32(base.I32_wrap_i64(bp)) < 3 {
		goto g
	}
	nO = 7
	if q == 0 {
		goto g
	}
	nP = 0
	gR = *(*int32)(unsafe.Add(a, _consts[6]))
	if gR == nP {
		goto g
	}
	if uint32(q) < uint32(gR) {
		goto cg
	}
	nQ = *(*int32)(unsafe.Add(a, _consts[8]))
	gS = int32(uint32(q) >> 5)
	gT = nQ + gS&134217472 + gS&224
	kK = *(*int64)(unsafe.Add(a, uint32(gT)))
	kL = *(*int64)(unsafe.Add(a, uint32(gT)+16))
	if kK&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(q)>>4)))%64))&(kL^-1) == 0 {
		goto ch
	}
cg:
	nR = *(*int32)(unsafe.Add(a, _consts[7]))
	nS = 1
	*(*uint8)(unsafe.Add(a, uint32(nR+int32(uint32(q)>>9)))) = uint8(nS)
ch:
	nT = *(*int32)(unsafe.Add(a, _consts[5]))
	gU = nT + int32(uint32(q)>>4)
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(gU))))
	if gV == 7 {
		goto g
	}
	if gV == 246 {
		goto g
	}
	nU = *(*int32)(unsafe.Add(a, _consts[46]))
	cr = int32(uint32(q) >> 13)
	nV = int32(*(*uint8)(unsafe.Add(a, uint32(nU+cr))))
	switch nV + -1 {
	case 0:
		goto ci
	case 1:
		goto cj
	default:
	}
g:
	kM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kN
	goto b
j:
	kv = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = kv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = dw
	gL = base.I32_wrap_i64(dw)
	if gL == 7 {
		goto Z
	}
	if gL != 33 {
		goto ck
	}
	kw = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = kx
	Fn791(m, b+1648, b+176)
	a = m.M
	nD = m.ExcPending
	if nD != 0 {
		goto a
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	if 1 < uint64(dx+-1) {
		goto cl
	}
	g4 = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	g5 = float64(0)
	a9 = base.F64_convert_i32_u(base.F64_gt(g4, g5) | base.F64_lt(g4, g5) ^ 1)
w:
	if base.F64_eq(a9, float64(0)) != 0 {
		goto aa
	}
	kC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kD
	goto b
q:
	jq = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = jr
	mT = *(*int32)(unsafe.Add(a, _consts[39]))
	oo = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	fQ = g + base.I32_trunc_sat_f64_u(oo)
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(fQ)+6)))
	if b7 != 0 {
		goto cm
	}
	fR = fQ + 12
cn:
	mU = *(*int32)(unsafe.Add(a, uint32(fR)))
	aj = aV + -1
	if b7 != 0 {
		goto co
	}
	fS = 20
cp:
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(g+mU+aj*fS+16))))
	if fT&1 == 0 {
		goto cq
	}
	op = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	fU = g + base.I32_trunc_sat_f64_u(op)
	mV = *(*int32)(unsafe.Add(a, uint32(fU)+12))
	mW = int32(*(*uint16)(unsafe.Add(a, uint32(fU)+6)))
	if mW != 0 {
		goto cr
	}
	fV = aj*20 + 8
cs:
	fW = *(*int32)(unsafe.Add(a, uint32(g+fV+mV)+4))
	if fW != 0 {
		goto ct
	}
	js = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jt
	goto b
cu:
	aV = b3 + 1
	goto q
ab:
	if b6 != 0 {
		aV = b6
		goto q
	}
	goto d
ac:
	if base.F64_lt(Q, float64(0)) != 0 {
		goto cv
	}
	fI = 2147483647
cw:
	if base.F64_ne(Q, Q) != 0 {
		goto cx
	}
	fJ = fI
cy:
	b6 = fJ
	goto ab
aO:
	if s == 0 {
		goto cz
	}
	fx = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	if fx == 0 {
		goto d
	}
	mx = 0
	my = *(*int32)(unsafe.Add(a, _consts[39]))
	mz = *(*int32)(unsafe.Add(a, uint32(g+my+aM*24)+8))
	aS = mz + g + 17
	b3 = mx
cA:
	mA = *(*int32)(unsafe.Add(a, uint32(aS+-5)))
	if mA != base.I32_trunc_sat_f64_u(d) {
		goto cB
	}
	mB = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if mB&255 == 5 {
		goto cu
	}
cB:
	fy = b3 + 1
	if fx != fy {
		aS = aS + 12
		b3 = fy
		goto cA
	}
	goto d
k:
	if K == 0 {
		goto d
	}
	mw = *(*int32)(unsafe.Add(a, uint32(J)+12))
	Q = base.F64_add(base.F64_div(base.F64_convert_i32_s(K-mw), float64(20)), float64(1))
	if base.F64_gt(Q, float64(-2.147483649e+09)) == 0 {
		goto ac
	}
	if base.F64_lt(Q, float64(2.147483648e+09)) == 0 {
		goto ac
	}
	b6 = base.I32_trunc_sat_f64_s(Q)
	goto ab
aP:
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(J)+4)))
	if ff&8 != 0 {
		goto cC
	}
	if bT < 1 {
		goto d
	}
	ag = af
cD:
	bU = g + ag
	mi = *(*int32)(unsafe.Add(a, uint32(bU)))
	if mi != c {
		goto cE
	}
	fg = *(*int32)(unsafe.Add(a, uint32(bU+4)))
	if fg == base.I32_trunc_sat_f64_u(d) {
		K = ag
		goto k
	}
	dd = int64(*(*uint8)(unsafe.Add(a, uint32(bU+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = base.F64_convert_i32_s(fg)
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = dd
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = iR
	mj = Fn2093(m, b+736, b+720)
	a = m.M
	if mj != 0 {
		K = ag
		goto k
	}
cE:
	fh = ag + 20
	if fh < e9 {
		ag = fh
		goto cD
	}
	goto d
aQ:
	fc = fa
	goto aR
cC:
	if ff&32 == 0 {
		goto cF
	}
	iS = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = iT
	fi = b + 1648
	mk = 0
	fj = *(*int32)(unsafe.Add(a, _consts[0]))
	oj = *(*float64)(unsafe.Add(a, uint32(b+784)))
	aO = fj + base.I32_trunc_sat_f64_u(oj)
	ml = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	bV = fj + ml
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+19)))
	aP = bW & 31
	fk = *(*int32)(unsafe.Add(a, uint32(aO)))
	fl = int32(1) << (uint(bW) % 32)
	if fl < 16 {
		aQ = mk
		goto ad
	}
	if 15 < uint32(aP) {
		goto cG
	}
	ar = base.F64_convert_i32_u(int32(5) << (uint(aP) % 32))
cH:
	if base.F64_gt(ar, float64(-2.147483649e+09)) == 0 {
		goto ae
	}
	if base.F64_lt(ar, float64(2.147483648e+09)) == 0 {
		goto ae
	}
	aQ = base.I32_trunc_sat_f64_s(ar)
ad:
	bX = int32(int64(bV) + int64(int32(20)<<(uint(bW)%32)))
	if aQ == 0 {
		goto cI
	}
	base.MemoryFill(m, bX, int32(0), aQ)
cI:
	if fk < 1 {
		goto cJ
	}
	aR = 0
cK:
	mn = *(*int32)(unsafe.Add(a, uint32(bV+aR*20)))
	fm = mn
cL:
	ah = fm & int32(int64(int32(2)<<(uint(aP)%32))+int64(int32(-1)))
	if fl < 32769 {
		goto cM
	}
	fn = 2
	fo = bX + int32(uint32(ah)>>(uint(fn)%32))*20 + ah<<(uint(fn)%32)&12
	mo = *(*int32)(unsafe.Add(a, uint32(fo)))
	if mo != 0 {
		goto af
	}
	fp = aR + 1
	*(*int32)(unsafe.Add(a, uint32(fo))) = fp
	bY = fp
cN:
	if bY != fk {
		aR = bY
		goto cK
	}
cJ:
	de = 0
	*(*int64)(unsafe.Add(a, uint32(fi))) = de
	*(*int64)(unsafe.Add(a, uint32(fi)+8)) = de
	mq = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+4)))
	mr = mq & 223
	*(*uint8)(unsafe.Add(a, uint32(aO)+4)) = uint8(mr)
cF:
	fs = g + af
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(fs)+19)))
	ft = int32(int64(fs) + int64(int32(20)<<(uint(bZ)%32)))
	fu = c
cO:
	ai = fu & int32(int64(int32(2)<<(uint(bZ)%32))+int64(int32(-1)))
	if int32(1)<<(uint(bZ)%32) < 32769 {
		goto cP
	}
	fv = 2
	ms = *(*int32)(unsafe.Add(a, uint32(ft+int32(uint32(ai)>>(uint(fv)%32))*20+ai<<(uint(fv)%32)&12)))
	b0 = ms
cQ:
	if b0 == 0 {
		goto d
	}
	b1 = af + -20 + b0*20
	b2 = g + b1
	mu = *(*int32)(unsafe.Add(a, uint32(b2)))
	if mu != c {
		goto cR
	}
	fw = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	if fw == base.I32_trunc_sat_f64_u(d) {
		K = b1
		goto k
	}
	df = int64(*(*uint8)(unsafe.Add(a, uint32(b2)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = base.F64_convert_i32_s(fw)
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = df
	iU = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = iV
	mv = Fn2093(m, b+768, b+752)
	a = m.M
	if mv != 0 {
		K = b1
		goto k
	}
cR:
	fu = ai + 1
	goto cO
ae:
	mm = Fn1990(m, ar)
	a = m.M
	aQ = mm
	goto ad
cG:
	ar = base.F64_convert_i32_s(int32(10) << (uint(aP) % 32))
	goto cH
cS:
	fr = aR + 1
	*(*uint16)(unsafe.Add(a, uint32(fq))) = uint16(fr)
	bY = fr
	goto cN
af:
	fm = ah + 1
	goto cL
cM:
	fq = bX + ah>>3*20 + ah<<1&14
	mp = int32(*(*uint16)(unsafe.Add(a, uint32(fq))))
	if mp == 0 {
		goto cS
	}
	goto af
cP:
	mt = int32(*(*uint16)(unsafe.Add(a, uint32(ft+ai>>3*20+ai<<1&14))))
	b0 = mt
	goto cQ
cz:
	if aM == 1 {
		goto d
	}
	fz = *(*int32)(unsafe.Add(a, _consts[39]))
	fA = aM * 24
	fB = fz + fA
	fC = g + fB
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(fC)+6)))
	if 11 < uint32(aT) {
		goto cT
	}
	if aT == 0 {
		goto d
	}
	mC = *(*int32)(unsafe.Add(a, uint32(fC)+8))
	b4 = g + mC + 8
	b5 = 0
cU:
	mD = *(*int32)(unsafe.Add(a, uint32(b4)))
	if mD == c {
		goto cV
	}
	fD = b5 + 1
	if aT != fD {
		b4 = b4 + 12
		b5 = fD
		goto cU
	}
	goto d
ag:
	mF = *(*int32)(unsafe.Add(a, uint32(g+fF+fA)+8))
	fG = g + mF + aU*12
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	if fH == base.I32_trunc_sat_f64_u(d) {
		aV = aU
		goto q
	}
	dg = int64(*(*uint8)(unsafe.Add(a, uint32(fG+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = base.F64_convert_i32_s(fH)
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = dg
	iW = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = iX
	mG = Fn2093(m, b+816, b+800)
	a = m.M
	if mG == 0 {
		goto d
	}
	aV = aU
	goto q
cV:
	aU = b5 + 1
	fF = fz
	goto ag
cT:
	fE = Fn1188(m, fB, aT, c)
	a = m.M
	if fE == 0 {
		goto d
	}
	mE = *(*int32)(unsafe.Add(a, _consts[39]))
	aU = fE
	fF = mE
	goto ag
cv:
	fI = -2147483648
	goto cw
cx:
	fJ = 0
	goto cy
aU:
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = dj
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = i6
	fM = base.I32_wrap_i64(dj)
	if fM == 7 {
		goto ah
	}
	if fM != 33 {
		goto cW
	}
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = i8
	Fn664(m, b+1632, b+656)
	a = m.M
	mM = m.ExcPending
	if mM != 0 {
		goto a
	}
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	ol = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	bj = i9
	g0 = ol
cX:
	if base.I32_wrap_i64(bj) == 0 {
		goto ai
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = bj
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = g0
cY:
	jd = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = je
	goto aW
H:
	mK = *(*int32)(unsafe.Add(a, _consts[0]))
	ok = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	fL = mK + base.I32_trunc_sat_f64_u(ok)
	i3 = int64(*(*uint8)(unsafe.Add(a, uint32(fL)+5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = i3
	mL = *(*int32)(unsafe.Add(a, uint32(fL)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = base.F64_convert_i32_s(mL)
	goto I
aV:
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = i2
	Fn662(m, b+1648, b+608)
	a = m.M
	mI = m.ExcPending
	if mI != 0 {
		goto a
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(b)+1656))
	if mJ == 7 {
		goto H
	}
	di = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = di
	goto I
ai:
	Fn1039(m, b+1648, w)
	a = m.M
	mR = m.ExcPending
	if mR != 0 {
		goto a
	}
	goto cY
ah:
	mP = *(*int32)(unsafe.Add(a, _consts[0]))
	om = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	fN = mP + base.I32_trunc_sat_f64_u(om)
	jc = int64(*(*uint8)(unsafe.Add(a, uint32(fN)+5)))
	mQ = *(*int32)(unsafe.Add(a, uint32(fN)+8))
	bj = jc
	g0 = base.F64_convert_i32_s(mQ)
	goto cX
cW:
	ja = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = jb
	Fn662(m, b+1648, b+640)
	a = m.M
	mN = m.ExcPending
	if mN != 0 {
		goto a
	}
	mO = *(*int32)(unsafe.Add(a, uint32(b)+1656))
	if mO != 7 {
		goto ai
	}
	goto ah
aX:
	dk = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = dk
	dl = 4645040803167600640
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = dl
	ji = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = jj
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dk
	fO = Fn2093(m, b+592, b+576)
	a = m.M
	au = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	if base.I32_wrap_i64(au) != 7 {
		goto cZ
	}
	on = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	if base.I32_trunc_sat_f64_u(on) == 0 {
		V = au
		goto J
	}
	if fO == 0 {
		V = au
		goto J
	}
c0:
	fP = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fP < 6 {
		goto aj
	}
	if fP&-129 == 67 {
		goto aj
	}
	jk = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = jn
	Fn666(m, b+1648, b+560, b+544)
	a = m.M
	mS = m.ExcPending
	if mS != 0 {
		goto a
	}
aj:
	jo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jp
	goto b
cZ:
	if fO == 0 {
		bk = au
		goto aY
	}
	goto c0
cq:
	if fT&8 != 0 {
		ap = aj
		goto Y
	}
	jB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jC
	goto b
cm:
	fR = g + mT + b7*24 + 8
	goto cn
co:
	fS = 12
	goto cp
cr:
	fV = aj<<3 + aj&-8 + 8
	goto cs
ct:
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = base.F64_convert_i32_u(fW)
	dm = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dm
	ju = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = jy
	Fn1300(m, b+1648, b+704, b+688, b+672)
	a = m.M
	mX = m.ExcPending
	if mX != 0 {
		goto a
	}
	jz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jA
	goto b
K:
	L = base.I32_trunc_sat_f64_u(d)
	fY = 2147483647
	if uint32(L) < uint32(fY) {
		goto c1
	}
	fZ = fY
c2:
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	do = dn
	cy = g2
c3:
	b8 = base.I32_trunc_sat_f64_u(cy)
	if b8 == 0 {
		goto c
	}
	v = *(*int64)(unsafe.Add(a, uint32(A)))
	N = e + b8
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(N)+6)))
	if aW != 0 {
		goto c4
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = do
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = cy
	m0 = *(*int32)(unsafe.Add(a, uint32(N)))
	b9 = m0 * 20
	ak = *(*int32)(unsafe.Add(a, uint32(N)+12))
	f0 = b9 + ak
	if base.I32_wrap_i64(v) != 5 {
		goto c5
	}
	if b9 < 1 {
		goto c
	}
	aX = ak
c6:
	f1 = e + aX
	m1 = *(*int32)(unsafe.Add(a, uint32(f1+4)))
	if m1 != fZ {
		goto c7
	}
	m2 = int32(*(*uint8)(unsafe.Add(a, uint32(f1+18))))
	if m2&255 == 5 {
		O = aX
		goto o
	}
c7:
	f2 = aX + 20
	if f2 < f0 {
		aX = f2
		goto c6
	}
c:
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = dt
	jY = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = jY
	gz = base.I32_wrap_i64(dt)
	if gz == 7 {
		goto ak
	}
	if gz != 33 {
		goto c8
	}
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = j0
	Fn664(m, b+1632, b+288)
	a = m.M
	ns = m.ExcPending
	if ns != 0 {
		goto a
	}
al:
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = j4
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = bl
	gB = base.I32_wrap_i64(bl)
	if gB == 7 {
		bn = bl
		goto am
	}
	if gB != 33 {
		goto c9
	}
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = kc
	Fn665(m, b+1648, b+256, b+240, b+224, b+208)
	a = m.M
	nw = m.ExcPending
	if nw != 0 {
		goto a
	}
	kd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ke
	goto b
a0:
	jN = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = jO
	Fn662(m, b+1536, b+464)
	a = m.M
	mZ = m.ExcPending
	if mZ != 0 {
		goto a
	}
	jP = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	oq = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	dn = jP
	g2 = oq
	goto K
c1:
	fZ = L
	goto c2
an:
	ki = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = kj
	ny = *(*int32)(unsafe.Add(a, _consts[39]))
	ot = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	gE = e + base.I32_trunc_sat_f64_u(ot)
	co = int32(*(*uint16)(unsafe.Add(a, uint32(gE)+6)))
	if co != 0 {
		goto da
	}
	gF = gE + 12
db:
	nz = *(*int32)(unsafe.Add(a, uint32(gF)))
	if co != 0 {
		goto dc
	}
	gG = 20
dd:
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(e+nz+ao*gG+16))))
	if gH&1 == 0 {
		goto de
	}
	ou = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	gI = e + base.I32_trunc_sat_f64_u(ou)
	nA = *(*int32)(unsafe.Add(a, uint32(gI)+12))
	nB = int32(*(*uint16)(unsafe.Add(a, uint32(gI)+6)))
	if nB != 0 {
		goto df
	}
	gJ = ao*20 + 8
dg:
	gK = *(*int32)(unsafe.Add(a, uint32(e+gJ+nA)+4))
	if gK != 0 {
		goto dh
	}
	kk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kl
	goto b
x:
	ao = cn + -1
	goto an
ao:
	if cm != 0 {
		cn = cm
		goto x
	}
	goto c
ap:
	if base.F64_lt(R, float64(0)) != 0 {
		goto di
	}
	gx = 2147483647
dj:
	if base.F64_ne(R, R) != 0 {
		goto dk
	}
	gy = gx
dl:
	cm = gy
	goto ao
c4:
	if base.I32_wrap_i64(v) != 5 {
		goto dm
	}
	gl = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	if gl == 0 {
		goto c
	}
	ni = 0
	nj = *(*int32)(unsafe.Add(a, _consts[39]))
	nk = *(*int32)(unsafe.Add(a, uint32(e+nj+aW*24)+8))
	a2 = e + 17 + nk
	cj = ni
dn:
	nl = *(*int32)(unsafe.Add(a, uint32(a2+-5)))
	if nl != L {
		goto do
	}
	nm = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if nm&255 == 5 {
		ao = cj
		goto an
	}
do:
	gm = cj + 1
	if gl != gm {
		a2 = a2 + 12
		cj = gm
		goto dn
	}
	goto c
o:
	if O == 0 {
		goto c
	}
	nh = *(*int32)(unsafe.Add(a, uint32(N)+12))
	R = base.F64_add(base.F64_div(base.F64_convert_i32_s(O-nh), float64(20)), float64(1))
	if base.F64_gt(R, float64(-2.147483649e+09)) == 0 {
		goto ap
	}
	if base.F64_lt(R, float64(2.147483648e+09)) == 0 {
		goto ap
	}
	cm = base.I32_trunc_sat_f64_s(R)
	goto ao
c5:
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(N)+4)))
	if f3&8 != 0 {
		goto dp
	}
	if b9 < 1 {
		goto c
	}
	al = ak
dq:
	ca = e + al
	m3 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if m3 != c {
		goto dr
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(ca+4)))
	if f4 == L {
		O = al
		goto o
	}
	dp = int64(*(*uint8)(unsafe.Add(a, uint32(ca+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = base.F64_convert_i32_s(f4)
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = dp
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = jR
	m4 = Fn2093(m, b+368, b+352)
	a = m.M
	if m4 != 0 {
		O = al
		goto o
	}
dr:
	f5 = al + 20
	if f5 < f0 {
		al = f5
		goto dq
	}
	goto c
dp:
	if f3&32 == 0 {
		goto ds
	}
	jS = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = jT
	f6 = b + 1648
	m5 = 0
	f7 = *(*int32)(unsafe.Add(a, _consts[0]))
	or = *(*float64)(unsafe.Add(a, uint32(b+416)))
	aY = f7 + base.I32_trunc_sat_f64_u(or)
	m6 = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	cb = f7 + m6
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(cb)+19)))
	aZ = cc & 31
	f8 = *(*int32)(unsafe.Add(a, uint32(aY)))
	f9 = int32(1) << (uint(cc) % 32)
	if f9 < 16 {
		a0 = m5
		goto aq
	}
	if 15 < uint32(aZ) {
		goto dt
	}
	as = base.F64_convert_i32_u(int32(5) << (uint(aZ) % 32))
du:
	if base.F64_gt(as, float64(-2.147483649e+09)) == 0 {
		goto ar
	}
	if base.F64_lt(as, float64(2.147483648e+09)) == 0 {
		goto ar
	}
	a0 = base.I32_trunc_sat_f64_s(as)
aq:
	cd = int32(int64(cb) + int64(int32(20)<<(uint(cc)%32)))
	if a0 == 0 {
		goto dv
	}
	base.MemoryFill(m, cd, int32(0), a0)
dv:
	if f8 < 1 {
		goto dw
	}
	a1 = 0
dx:
	m8 = *(*int32)(unsafe.Add(a, uint32(cb+a1*20)))
	ga = m8
dy:
	am = ga & int32(int64(int32(2)<<(uint(aZ)%32))+int64(int32(-1)))
	if f9 < 32769 {
		goto dz
	}
	gb = 2
	gc = cd + int32(uint32(am)>>(uint(gb)%32))*20 + am<<(uint(gb)%32)&12
	m9 = *(*int32)(unsafe.Add(a, uint32(gc)))
	if m9 != 0 {
		goto as
	}
	gd = a1 + 1
	*(*int32)(unsafe.Add(a, uint32(gc))) = gd
	ce = gd
dA:
	if ce != f8 {
		a1 = ce
		goto dx
	}
dw:
	dq = 0
	*(*int64)(unsafe.Add(a, uint32(f6))) = dq
	*(*int64)(unsafe.Add(a, uint32(f6)+8)) = dq
	nb = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+4)))
	nc = nb & 223
	*(*uint8)(unsafe.Add(a, uint32(aY)+4)) = uint8(nc)
ds:
	gg = e + ak
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(gg)+19)))
	gh = int32(int64(gg) + int64(int32(20)<<(uint(cf)%32)))
	gi = c
dB:
	an = gi & int32(int64(int32(2)<<(uint(cf)%32))+int64(int32(-1)))
	if int32(1)<<(uint(cf)%32) < 32769 {
		goto dC
	}
	gj = 2
	nd = *(*int32)(unsafe.Add(a, uint32(gh+int32(uint32(an)>>(uint(gj)%32))*20+an<<(uint(gj)%32)&12)))
	cg = nd
dD:
	if cg == 0 {
		goto c
	}
	ch = ak + -20 + cg*20
	ci = e + ch
	nf = *(*int32)(unsafe.Add(a, uint32(ci)))
	if nf != c {
		goto dE
	}
	gk = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	if gk == L {
		O = ch
		goto o
	}
	dr = int64(*(*uint8)(unsafe.Add(a, uint32(ci)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = base.F64_convert_i32_s(gk)
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = dr
	jU = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = jV
	ng = Fn2093(m, b+400, b+384)
	a = m.M
	if ng != 0 {
		O = ch
		goto o
	}
dE:
	gi = an + 1
	goto dB
ar:
	m7 = Fn1990(m, as)
	a = m.M
	a0 = m7
	goto aq
dt:
	as = base.F64_convert_i32_s(int32(10) << (uint(aZ) % 32))
	goto du
dF:
	gf = a1 + 1
	*(*uint16)(unsafe.Add(a, uint32(ge))) = uint16(gf)
	ce = gf
	goto dA
as:
	ga = am + 1
	goto dy
dz:
	ge = cd + am>>3*20 + am<<1&14
	na = int32(*(*uint16)(unsafe.Add(a, uint32(ge))))
	if na == 0 {
		goto dF
	}
	goto as
dC:
	ne = int32(*(*uint16)(unsafe.Add(a, uint32(gh+an>>3*20+an<<1&14))))
	cg = ne
	goto dD
dm:
	if aW == 1 {
		goto c
	}
	gn = *(*int32)(unsafe.Add(a, _consts[39]))
	gp = aW * 24
	gq = gn + gp
	gr = e + gq
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(gr)+6)))
	if 11 < uint32(a3) {
		goto dG
	}
	if a3 == 0 {
		goto c
	}
	nn = *(*int32)(unsafe.Add(a, uint32(gr)+8))
	ck = e + nn + 8
	cl = 0
dH:
	no = *(*int32)(unsafe.Add(a, uint32(ck)))
	if no == c {
		goto dI
	}
	gs = cl + 1
	if a3 != gs {
		ck = ck + 12
		cl = gs
		goto dH
	}
	goto c
at:
	nq = *(*int32)(unsafe.Add(a, uint32(e+gu+gp)+8))
	gv = e + nq + a4*12
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	if gw == L {
		cn = a4
		goto x
	}
	ds = int64(*(*uint8)(unsafe.Add(a, uint32(gv+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = base.F64_convert_i32_s(gw)
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = ds
	jW = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = jX
	nr = Fn2093(m, b+448, b+432)
	a = m.M
	if nr == 0 {
		goto c
	}
	cn = a4
	goto x
dI:
	a4 = cl + 1
	gu = gn
	goto at
dG:
	gt = Fn1188(m, gq, a3, c)
	a = m.M
	if gt == 0 {
		goto c
	}
	np = *(*int32)(unsafe.Add(a, _consts[39]))
	a4 = gt
	gu = np
	goto at
di:
	gx = -2147483648
	goto dj
dk:
	gy = 0
	goto dl
ak:
	os = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	gA = e + base.I32_trunc_sat_f64_u(os)
	j3 = int64(*(*uint8)(unsafe.Add(a, uint32(gA)+5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = j3
	nv = *(*int32)(unsafe.Add(a, uint32(gA)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = base.F64_convert_i32_s(nv)
	goto al
c8:
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = j2
	Fn662(m, b+1648, b+272)
	a = m.M
	nt = m.ExcPending
	if nt != 0 {
		goto a
	}
	nu = *(*int32)(unsafe.Add(a, uint32(b)+1656))
	if nu == 7 {
		goto ak
	}
	du = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = du
	goto al
am:
	g3 = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	gC = base.I32_trunc_sat_f64_u(g3)
	if gC == b8 {
		goto j
	}
	gD = 0
	if base.B2i32(bn == 7)&base.B2i32(gC == gD) == gD {
		do = bn
		cy = g3
		goto c3
	}
	goto j
c9:
	kf = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = kg
	Fn662(m, b+1648, b+192)
	a = m.M
	nx = m.ExcPending
	if nx != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = bm
	kh = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = kh
	if bm == 0 {
		goto j
	}
	bn = bm
	goto am
de:
	if gH&8 != 0 {
		goto j
	}
	kt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ku
	goto b
da:
	gF = e + ny + co*24 + 8
	goto db
dc:
	gG = 12
	goto dd
df:
	gJ = ao<<3 + ao&-8 + 8
	goto dg
dh:
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = base.F64_convert_i32_u(gK)
	dv = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dv
	km = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = kq
	Fn1300(m, b+1648, b+336, b+320, b+304)
	a = m.M
	nC = m.ExcPending
	if nC != 0 {
		goto a
	}
	kr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ks
	goto b
aa:
	kE = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = kH
	nL = Fn719(m, b+128, b+112, c, 14)
	a = m.M
	nM = m.ExcPending
	if nM != 0 {
		goto a
	}
	ap = nL
	goto Y
Z:
	nJ = *(*int32)(unsafe.Add(a, _consts[0]))
	ov = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	nK = int32(*(*uint8)(unsafe.Add(a, uint32(nJ+base.I32_trunc_sat_f64_u(ov))+4)))
	a9 = base.F64_convert_i32_u(nK & 1)
	goto w
ck:
	kA = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = kB
	Fn662(m, b+1632, b+144)
	a = m.M
	nH = m.ExcPending
	if nH != 0 {
		goto a
	}
	nI = *(*int32)(unsafe.Add(a, uint32(b)+1640))
	if nI != 7 {
		goto aa
	}
	goto Z
cl:
	if base.B2i32(dx == 0) != 0 {
		a9 = base.F64_convert_i32_u(int32(1))
		goto w
	}
	ky = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = kz
	cp = b + 160
	bo = *(*int64)(unsafe.Add(a, uint32(cp)+8))
	if bo != 1 {
		goto dJ
	}
	g6 = *(*float64)(unsafe.Add(a, uint32(cp)))
	g7 = float64(0)
	a5 = base.F64_gt(g6, g7) | base.F64_lt(g6, g7)
y:
	a9 = base.F64_convert_i32_u(base.B2i32(a5 == 0))
	goto w
dJ:
	cz = *(*float64)(unsafe.Add(a, uint32(cp)))
	if bo&-129 == 67 {
		nE = 0
		nF = *(*int32)(unsafe.Add(a, _consts[0]))
		nG = *(*int32)(unsafe.Add(a, uint32(nF+base.I32_trunc_sat_f64_u(cz))))
		a5 = base.B2i32(nG != nE)
		goto y
	}
	if bo == 4 {
		a5 = base.F64_ne(cz, float64(0))
		goto y
	}
	a5 = base.B2i32(base.I32_trunc_sat_f64_u(cz) != 0)
	goto y
ce:
	gP = cq + gN
	gQ = ap << 3
	*(*float64)(unsafe.Add(a, uint32(gP+gQ+ap&-8+8))) = g8
	*(*uint8)(unsafe.Add(a, uint32(gP+ap+gQ&-64))) = uint8(bp)
	goto cf
au:
	*(*uint8)(unsafe.Add(a, uint32(gU))) = uint8(nO)
	goto g
cj:
	if q&8191 != 0 {
		goto g
	}
	goto au
ci:
	nW = 0
	nX = *(*int32)(unsafe.Add(a, _consts[47]))
	cs = nX + cr*12
	nY = int32(*(*uint8)(unsafe.Add(a, uint32(cs)+2)))
	if nY&8 == nW {
		gW = cr
		goto dK
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(cs)+8))
	gW = nZ
dK:
	n0 = int32(*(*uint16)(unsafe.Add(a, uint32(cs))))
	n1 = base.I32_rem_u_s(q-gW<<13, n0)
	if n1 == 0 {
		goto au
	}
	goto g
	goto g
}
func Fn1128(m *base.Module) {
	base.Wasm_trap_unreachable()
	for {
	}
}
