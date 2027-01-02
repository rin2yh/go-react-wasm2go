package p64

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p63"
	"unsafe"
)

func Fn1476(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f5, b, f6, f7, aY, c, i, f8, j, U, f9, aZ, a0, a1, ga, gb int32
	var a2, k, gc, l, V, gd, a3, a4, a5, ge, gf, a6, n, gg, o, W int32
	var gh, a7, a8, a9, gi, gj, ba, p, gk, q, X, gl, bb, bc, bd, gm int32
	var gn, r, g, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB int32
	var gC, gD, gE, be, s, gF, t, Y, gG, bf, bg, bh, gH, bi, e, gI int32
	var bj, gJ, gK, gL, bk, u, gM, v, Z, gN, bl, bm, bn, gO, bo, f int32
	var gP, bp, gQ, gR, gS, bq, w, gT, x, aa, gU, br, bs, bt, gV, gW int32
	var bu, y, gX, z, ab, gY, bv, bw, bx, gZ, g0, by, A, g1, B, ac int32
	var g2, bz, bA, bB, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he int32
	var hf, hg, hh, hi, hj, hk, bC, hl, hm, hn, ho, hp, hq, hr, hs, ht int32
	var hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ int32
	var hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ int32
	var h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic, id, ie, ig int32
	var ih, ii, ij, ik, il, im, in, io, ip, iq, ir, ad, is, it, iu, iv int32
	var iw, ix, iy, iz, iA, iB, iC, iD, iE, iF, iG, iH, iI, iJ, iK, iL int32
	var iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ, i0, i1 int32
	var i2, i3, i4, i5, i6, i7, bD, bE, i8, i9, ja, jb, jc, jd, je, jf int32
	var jg, ae, jh, ji, jj, jk, jl, jm, jn, jo, jp, jq, jr, js, jt, ju int32
	var jv, jw, jx, jy, jz, jA, jB, jC, jD, jE, jF, jG, jH, jI, jJ, jK int32
	var jL, bF, C, jM, D, af, jN, bG, bH, bI, jO, jP, bJ, E, jQ, F int32
	var ag, jR, bK, bL, bM, jS, jT, jU, jV, bN, G, jW, H, ah, jX, bO int32
	var bP, bQ, jY, jZ, bR, I, j0, J, ai, j1, bS, bT, bU, j2, j3, j4 int32
	var j5, j6, j7, j8, j9, ka, kb, kc, bV, K, kd, L, aj, ke, bW, bX int32
	var bY, kf, kg, bZ, N, kh, O, ak, ki, b0, b1, b2, kj, kk, b3, P int32
	var kl, Q, al, km, b4, b5, b6, kn, ko, kp, kq, b7, R, kr, S, am int32
	var ks, b8, b9, ca, kt, ku, kv, kw, kx, ky, kz int32
	var d, kA, kB, kC, kD, cb, cc, kE, kF, kG, kH, kI, kJ, cd, ce, kK int64
	var kL, T, kM, kN, kO, kP, cf, cg, ch, ci, kQ, kR, kS, kT, cj, ck int64
	var an, kU, cl, kV, kW, cm, cn, kX, kY, co, cp, kZ, k0, cq, cr, k1 int64
	var k2, cs, ct, k3, k4, cu, cv, k5, k6, cw, cx, k7, k8, cy, cz, k9 int64
	var la, cA, cB, lb, lc, cC, cD, ld, le, cE, cF, lf, lg, cG, cH, lh int64
	var li, cI, lj, lk, cJ, cK, ll, lm, ln, lo, lp, lq, lr, ls, cL, cM int64
	var ao, cN, cO, lt, lu, lv, lw, lx, ly, lz, lA, lB, lC, lD, lE, lF int64
	var lG, lH, cP, cQ, ap, cR, cS, lI, lJ, lK, lL, lM, lN, lO, lP, lQ int64
	var lR, lS, lT, lU, cT, lV, cU, lW, lX, cV, lY, lZ, l3, l4, cW, cX int64
	var l5, l6, l7, l8, l9, ma, cY, mb, mc, md, me, mf, mg, mh, mi, mj int64
	var cZ, c0, mk, ml, mm, mn, c1, c2, mo, mp, c3, mq, mr, c4, c5, ms int64
	var mt, c6, mu, mv, mw, mx, c7, c8, my, mz, c9, mA, mB, da, db, mC int64
	var mD, dc, mE, mF, mG, mH, dd, de, mI, mJ, df, dg, dh, di, mK, mL int64
	var dj, mM, mN, dk, mO, mP, dl, mQ, dm, dn, mR, mS, mT, mU, mV, mW int64
	var do, dp, mX, mY, mZ, m0, dq, m1, m2, m3, m4, m5, m6, m7, m8, m9 int64
	var dr, ds, aq, na, nb, nc, dt, du, nd, ne, dv, nf, ng, dw, dx, nh int64
	var ni, dy, nj, nk, nl, nm, dz, dA, nn, no, dB, dC, dD, dE, dF, dG int64
	var np, nq, nr, ns, ar, as, dH, dI, nt, nu, nv, nw, nx, ny, dJ, dK int64
	var nz, nA, nB, nC, nD, nE, nF, nG, nH, nI, nJ, nK, nL, nM, nN, nO int64
	var at, au, dL, dM, nP, nQ, nR, nS, nT, nU, dN, dO, dP, dQ, nV, nW int64
	var dR, dS, nX, nY, dT, nZ, n0, n1, n2, n3, n4, dU, dV, n5, n6, n7 int64
	var n8, n9, oa, dW, dX, ob, oc, od, oe, of, og, oh, oi, oj, ok, dY int64
	var dZ, ol, om, on, oo, op, oq, or, os, d0, d1, ot, ou, d2, d3, d4 int64
	var d5, d6, d7, ov, ow, ox, oy, oz, oA, oB, oC, d8, d9, oD, oE, ea int64
	var eb, ec, ed, ee, ef, oF, oG, oH, oI, oJ, oK, oL, oM, oN, oO, av int64
	var aw, eg, eh, oP, oQ, oR, oS, oT, oU, oV, oW, oX, oY, ax, ay, ei int64
	var ej, oZ, o0, o1, o2, o3, o4, o5, o6, o7, o8, az, aA, ek, el, o9 int64
	var pa, pb, pc, pd, pe, pf, pg, ph, pi, aB, aC, em, en, pj, pk, pl int64
	var pm, pn, po, eo, ep, eq, er, es, pp, pq, pr, ps, et, eu, ev, ew int64
	var pt, pu, ex, pv, ey, ez, eA, eB, pw, px, py, pz, pA, pB, pC, pD int64
	var pE, pF, pG, pH, pI, pJ, pK, pL, eC, eD, pM, pN, eE, eF, eG, eH int64
	var eI, eJ, pO, pP, pQ, pR, pS, pT, eK, eL, eM, eN, eO, pU, pV, pW int64
	var pX, pY, pZ, eP, eQ, p0, p1, p2, p3, eR, p4, p5, p6, p7, p8, p9 int64
	var qa, qb, qc, qd, qe, qf, qg, qh, qi, qj, qk, ql, qm, qn, qo, qp int64
	var qq, qr, qs, qt, qu, qv, qw, qx, qy, qz, qA, qB, qC, qD, qE, qF int64
	var qG, qH, eS, eT, qI, qJ, eU, qK, qL, qM, qN, qO, qP, eV, eW, qQ int64
	var qR, qS, qT, qU, qV, eX, eY, qW, qX, qY, qZ, q0, q1, q2, q3, q4 int64
	var q5, q6, q7, eZ, e0, e1, e2, q8, q9, ra, rb, rc, rd, re, rf, rg int64
	var rh, ri, rj, rk, rl, rm, rn, ro, rp, rq, aD, aE, e3, e4, rr, rs int64
	var e5, rt, ru, rv, rw, rx, ry, e6, e7, rz, rA, rB, rC, aF, aG, rD int64
	var rE, rF, rG, rH, rI, e8, rJ, rK, rL, rM, rN, rO, rP, e9, fa, rQ int64
	var rR, rS, rT, rU, rV, rW, rX, rY, rZ, r0, r1, r2, r3, r4, r5, r6 int64
	var r7, r8, r9, sa, sb, sc, sd, se, sf, sg, sh, si, sj, sk, sl, sm int64
	var sn, so, sp, sq, sr, ss, st, su, sv, aH, aI, fb, fc, sw, sx, sy int64
	var sz, sA, sB, aJ, aK, fd, fe, sC, sD, sE, sF, sG, sH, ff, fg, sI int64
	var sJ, sK, sL, sM, sN, sO, sP, sQ, sR, fh, fi, sS, sT, sU, sV, sW int64
	var sX, aL, aM, fj, fk, sY, sZ, s0, s1, s2, s3, s4, s5, fl, fm, s6 int64
	var s7, s8, s9, ta, tb, tc, td, fn, fo, te, tf, tg, th, ti, tj, tk int64
	var tl, tm, tn, to, tp, aN, aO, fp, fq, tq, tr, ts, tt, tu, tv, fr int64
	var fs, tw, tx, ty, tz, tA, tB, tC, tD, tE, tF, tG, tH, tI, tJ, tK int64
	var tL, tM, tN, tO, tP, tQ, tR, tS, tT, tU, tV, tW, tX, tY, tZ, t0 int64
	var t1, t2, t3, t4, t5, t6, t7, t8, t9, ua, ub, aP, aQ, ft, fu, uc int64
	var ud, ue, uf, ug, uh, ui, uj, aR, aS, fv, fw, uk, ul, um, un, uo int64
	var up, uq, ur, fx, fy, us, ut, uu, uv, uw, ux, uy, uz, uA, uB, uC int64
	var uD, uE, uF, uG, uH, aT, aU, fz, fA, uI, uJ, uK, uL int64
	var uM, uN, uO, uP, uQ, uR, uS, uT, h, uU, uV, uW, uX, uY, uZ, u0 float64
	var u1, u2, u3, u4, u5, fB, fC, fD, fE, fF, fG, fH, fI, aV, aW, aX float64
	var fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, u6, fW, fX float64
	var fY, fZ, f0, f1, f2, u7, f3, f4, u8, u9, va, vb, vc, vd, ve, vf float64
	var vg, vh, vi, vj, vk, vl, vm, vn float64
	_, _ = gp, gq
	f5 = m.G0
	b = f5 - 8784
	m.G0 = b
	if 33030144 <= uint32(b+6720) {
		goto o
	}
	f6 = *(*int32)(unsafe.Add(a, _consts[51]))
	if uint32(f6-(b+6720)) < 131073 {
		goto o
	}
	Fn8678(m, b+6720)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
o:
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
	aY = 0
	c = *(*int32)(unsafe.Add(a, _consts[44]))
	uM = *(*float64)(unsafe.Add(a, uint32(l2)))
	kA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if kA == 7 {
		goto X
	}
	i = aY
Y:
	if i == 0 {
		j = aY
		goto Z
	}
	f8 = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = f8
Z:
	if j == 0 {
		goto p
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[52])))
	if int32(uint32(U)>>16) != j {
		goto p
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	aZ = c + f9
	a0 = U & 65535
	a1 = a0 << 3
	kB = int64(*(*uint8)(unsafe.Add(a, uint32(aZ+a0+a1&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = kB
	uN = *(*float64)(unsafe.Add(a, uint32(aZ+a1+U&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = uN
aa:
	cb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = cb
	Fn10157(m, b+6672, b+5344, 262944, 3167016)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	kE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = kF
	a2 = 0
	uO = *(*float64)(unsafe.Add(a, uint32(l2)))
	kG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if kG == 7 {
		goto ab
	}
	k = a2
ac:
	if k == 0 {
		l = a2
		goto ad
	}
	gc = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = gc
ad:
	if l == 0 {
		goto q
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[53])))
	if int32(uint32(V)>>16) != l {
		goto q
	}
	gd = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	a3 = c + gd
	a4 = V & 65535
	a5 = a4 << 3
	kH = int64(*(*uint8)(unsafe.Add(a, uint32(a3+a4+a5&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = kH
	uP = *(*float64)(unsafe.Add(a, uint32(a3+a5+V&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = uP
ae:
	cd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = cd
	kK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = kL
	Fn9881(m, b+6656, b+5312, b+5296)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = T
	a6 = 0
	uQ = *(*float64)(unsafe.Add(a, uint32(l2)))
	kM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if kM == 7 {
		goto af
	}
	n = a6
ag:
	if n == 0 {
		o = a6
		goto ah
	}
	gg = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = gg
ah:
	if o == 0 {
		goto r
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[58])))
	if int32(uint32(W)>>16) != o {
		goto r
	}
	gh = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	a7 = c + gh
	a8 = W & 65535
	a9 = a8 << 3
	kN = int64(*(*uint8)(unsafe.Add(a, uint32(a7+a8+a9&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = kN
	uR = *(*float64)(unsafe.Add(a, uint32(a7+a9+W&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = uR
ai:
	cf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = cf
	Fn10157(m, b+8768, b+5264, 263416, 3167232)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ch
	ba = 0
	uS = *(*float64)(unsafe.Add(a, uint32(l2)))
	kQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if kQ == 7 {
		goto aj
	}
	p = ba
ak:
	if p == 0 {
		q = ba
		goto al
	}
	gk = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = gk
al:
	if q == 0 {
		goto s
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[61])))
	if int32(uint32(X)>>16) != q {
		goto s
	}
	gl = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	bb = c + gl
	bc = X & 65535
	bd = bc << 3
	kR = int64(*(*uint8)(unsafe.Add(a, uint32(bb+bc+bd&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = kR
	uT = *(*float64)(unsafe.Add(a, uint32(bb+bd+X&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = uT
am:
	cj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = cj
	Fn10157(m, b+8768, b+5232, 97528, 3167376)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = an
	kU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = kU
	h = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	if an != 1 {
		goto an
	}
	if base.F64_eq(h, float64(5)) != 0 {
		goto t
	}
	if base.F64_eq(h, float64(6)) != 0 {
		goto u
	}
	if base.F64_eq(h, float64(0)) != 0 {
		goto v
	}
	if base.F64_ne(h, float64(47)) != 0 {
		goto e
	}
ao:
	bF = 0
	u8 = *(*float64)(unsafe.Add(a, uint32(l2)))
	s2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if s2 == 7 {
		goto ap
	}
	C = bF
aq:
	if C == 0 {
		D = bF
		goto ar
	}
	jM = int32(*(*uint16)(unsafe.Add(a, uint32(c+C)+6)))
	D = jM
ar:
	if D == 0 {
		goto w
	}
	af = *(*int32)(unsafe.Add(a, uint32(c+D<<2&28)+uint32(_consts[64])))
	if int32(uint32(af)>>16) != D {
		goto w
	}
	jN = *(*int32)(unsafe.Add(a, uint32(c+C)+12))
	bG = c + jN
	bH = af & 65535
	bI = bH << 3
	s3 = int64(*(*uint8)(unsafe.Add(a, uint32(bG+bH+bI&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = s3
	u9 = *(*float64)(unsafe.Add(a, uint32(bG+bI+af&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = u9
as:
	fl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = fm
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = fm
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = fl
	s6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = s6
	s7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = s7
	Fn9881(m, b+6528, b+976, b+960)
	a = m.M
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
	s8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = s8
	s9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = s9
	bJ = 0
	va = *(*float64)(unsafe.Add(a, uint32(l2)))
	ta = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ta == 7 {
		goto at
	}
	E = bJ
au:
	if E == 0 {
		F = bJ
		goto av
	}
	jQ = int32(*(*uint16)(unsafe.Add(a, uint32(c+E)+6)))
	F = jQ
av:
	if F == 0 {
		goto x
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+F<<2&28)+uint32(_consts[65])))
	if int32(uint32(ag)>>16) != F {
		goto x
	}
	jR = *(*int32)(unsafe.Add(a, uint32(c+E)+12))
	bK = c + jR
	bL = ag & 65535
	bM = bL << 3
	tb = int64(*(*uint8)(unsafe.Add(a, uint32(bK+bL+bM&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = tb
	vb = *(*float64)(unsafe.Add(a, uint32(bK+bM+ag&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = vb
aw:
	fn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = fo
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = fo
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = fn
	te = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = te
	tf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = tf
	Fn9881(m, b+6560, b+928, b+912)
	a = m.M
	jT = m.ExcPending
	if jT != 0 {
		goto a
	}
	jU = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	if jU == 0 {
		goto ax
	}
	tg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = tg
	th = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = th
	ti = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ti
	tj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = tj
	Fn9166(m, b+6544, b+896, 127936, b+880, 3168096, 1)
	a = m.M
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
	tk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = tk
	tl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = tl
	bN = 0
	vc = *(*float64)(unsafe.Add(a, uint32(l2)))
	tm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if tm == 7 {
		goto ay
	}
	G = bN
az:
	if G == 0 {
		H = bN
		goto aA
	}
	jW = int32(*(*uint16)(unsafe.Add(a, uint32(c+G)+6)))
	H = jW
aA:
	if H == 0 {
		goto y
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c+H<<2&28)+uint32(_consts[66])))
	if int32(uint32(ah)>>16) != H {
		goto y
	}
	jX = *(*int32)(unsafe.Add(a, uint32(c+G)+12))
	bO = c + jX
	bP = ah & 65535
	bQ = bP << 3
	tn = int64(*(*uint8)(unsafe.Add(a, uint32(bO+bP+bQ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = tn
	vd = *(*float64)(unsafe.Add(a, uint32(bO+bQ+ah&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = vd
aB:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aN
	fp = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = fp
	fq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = fq
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aN
	tq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = tq
	tr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = tr
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fq
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fp
	Fn9870(m, b+8768, b+848, b+832, b+816)
	a = m.M
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	bR = 0
	ve = *(*float64)(unsafe.Add(a, uint32(l2)))
	ts = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ts == 7 {
		goto aC
	}
	I = bR
aD:
	if I == 0 {
		J = bR
		goto aE
	}
	j0 = int32(*(*uint16)(unsafe.Add(a, uint32(c+I)+6)))
	J = j0
aE:
	if J == 0 {
		goto z
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+J<<2&28)+uint32(_consts[69])))
	if int32(uint32(ai)>>16) != J {
		goto z
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(c+I)+12))
	bS = c + j1
	bT = ai & 65535
	bU = bT << 3
	tt = int64(*(*uint8)(unsafe.Add(a, uint32(bS+bT+bU&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = tt
	vf = *(*float64)(unsafe.Add(a, uint32(bS+bU+ai&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = vf
aF:
	fr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = fs
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = fs
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = fr
	tw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = tw
	tx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = tx
	Fn9881(m, b+6640, b+784, b+768)
	a = m.M
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
	ty = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ty
	tz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = tz
	tA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = tA
	tB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = tB
	Fn10157(m, b+6576, b+752, 135176, 3168312)
	a = m.M
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	if j5 == 0 {
		goto aG
	}
	tC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = tC
	tD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = tD
	tE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = tE
	tF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = tF
	Fn9166(m, b+8768, b+736, 135176, b+720, 3168384, 1)
	a = m.M
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
	tG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = tG
	tH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = tH
	tI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = tI
	tJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = tJ
	tK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = tK
	tL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = tL
	Fn10157(m, b+8768, b+704, 158320, 3168456)
	a = m.M
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	tM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = tM
	tN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = tN
	j8 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	if j8 == 0 {
		goto aH
	}
	tO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = tO
	tP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = tP
	tQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = tQ
	tR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = tR
	Fn9166(m, b+8768, b+688, 158320, b+672, 3168528, 1)
	a = m.M
	j9 = m.ExcPending
	if j9 != 0 {
		goto a
	}
	tS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = tS
	tT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = tT
	tU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = tU
	tV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = tV
	tW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = tW
	tX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = tX
	Fn10157(m, b+8768, b+656, 250776, 3168600)
	a = m.M
	ka = m.ExcPending
	if ka != 0 {
		goto a
	}
	tY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = tY
	tZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = tZ
	kb = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	if kb == 0 {
		goto aI
	}
	t0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = t0
	t1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = t1
	t2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = t2
	t3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = t3
	Fn9166(m, b+8768, b+640, 111704, b+624, 3168672, 1)
	a = m.M
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
	t4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t4
	t5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = t5
	t6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = t6
	t7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = t7
	bV = 0
	vg = *(*float64)(unsafe.Add(a, uint32(l2)))
	t8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if t8 == 7 {
		goto aJ
	}
	K = bV
aK:
	if K == 0 {
		L = bV
		goto aL
	}
	kd = int32(*(*uint16)(unsafe.Add(a, uint32(c+K)+6)))
	L = kd
aL:
	if L == 0 {
		goto A
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+L<<2&28)+uint32(_consts[70])))
	if int32(uint32(aj)>>16) != L {
		goto A
	}
	ke = *(*int32)(unsafe.Add(a, uint32(c+K)+12))
	bW = c + ke
	bX = aj & 65535
	bY = bX << 3
	t9 = int64(*(*uint8)(unsafe.Add(a, uint32(bW+bX+bY&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = t9
	vh = *(*float64)(unsafe.Add(a, uint32(bW+bY+aj&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = vh
aM:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aP
	ft = 4622382067542392832
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = ft
	fu = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = fu
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aP
	uc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = uc
	ud = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ud
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = fu
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ft
	Fn9870(m, b+8768, b+592, b+576, b+560)
	a = m.M
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	ue = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ue
	uf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = uf
	bZ = 0
	vi = *(*float64)(unsafe.Add(a, uint32(l2)))
	ug = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ug == 7 {
		goto aN
	}
	N = bZ
aO:
	if N == 0 {
		O = bZ
		goto aP
	}
	kh = int32(*(*uint16)(unsafe.Add(a, uint32(c+N)+6)))
	O = kh
aP:
	if O == 0 {
		goto B
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c+O<<2&28)+uint32(_consts[73])))
	if int32(uint32(ak)>>16) != O {
		goto B
	}
	ki = *(*int32)(unsafe.Add(a, uint32(c+N)+12))
	b0 = c + ki
	b1 = ak & 65535
	b2 = b1 << 3
	uh = int64(*(*uint8)(unsafe.Add(a, uint32(b0+b1+b2&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = uh
	vj = *(*float64)(unsafe.Add(a, uint32(b0+b2+ak&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = vj
aQ:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aR
	fv = 4626041242239631360
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = fv
	fw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = fw
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aR
	uk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = uk
	ul = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ul
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fw
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fv
	Fn9870(m, b+8768, b+528, b+512, b+496)
	a = m.M
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	um = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = um
	un = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = un
	b3 = 0
	vk = *(*float64)(unsafe.Add(a, uint32(l2)))
	uo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if uo == 7 {
		goto aR
	}
	P = b3
aS:
	if P == 0 {
		Q = b3
		goto aT
	}
	kl = int32(*(*uint16)(unsafe.Add(a, uint32(c+P)+6)))
	Q = kl
aT:
	if Q == 0 {
		goto C
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+Q<<2&28)+uint32(_consts[76])))
	if int32(uint32(al)>>16) != Q {
		goto C
	}
	km = *(*int32)(unsafe.Add(a, uint32(c+P)+12))
	b4 = c + km
	b5 = al & 65535
	b6 = b5 << 3
	up = int64(*(*uint8)(unsafe.Add(a, uint32(b4+b5+b6&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = up
	vl = *(*float64)(unsafe.Add(a, uint32(b4+b6+al&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = vl
aU:
	fx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = fy
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = fy
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = fx
	us = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = us
	ut = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ut
	Fn9881(m, b+8768, b+464, b+448)
	a = m.M
	ko = m.ExcPending
	if ko != 0 {
		goto a
	}
	uu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uu
	uv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uv
	kp = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	if kp == 0 {
		goto aV
	}
	uw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = uw
	ux = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ux
	uy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = uy
	uz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = uz
	Fn9166(m, b+8768, b+432, 127960, b+416, 3168960, 1)
	a = m.M
	kq = m.ExcPending
	if kq != 0 {
		goto a
	}
	uA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uA
	uB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uB
	uC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uC
	uD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = uD
	b7 = 0
	vm = *(*float64)(unsafe.Add(a, uint32(l2)))
	uE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if uE == 7 {
		goto aW
	}
	R = b7
aX:
	if R == 0 {
		S = b7
		goto aY
	}
	kr = int32(*(*uint16)(unsafe.Add(a, uint32(c+R)+6)))
	S = kr
aY:
	if S == 0 {
		goto D
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+S<<2&28)+uint32(_consts[77])))
	if int32(uint32(am)>>16) != S {
		goto D
	}
	ks = *(*int32)(unsafe.Add(a, uint32(c+R)+12))
	b8 = c + ks
	b9 = am & 65535
	ca = b9 << 3
	uF = int64(*(*uint8)(unsafe.Add(a, uint32(b8+b9+ca&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = uF
	vn = *(*float64)(unsafe.Add(a, uint32(b8+ca+am&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = vn
E:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aT
	fz = 4681838158814380032
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = fz
	fA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = fA
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aT
	uI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = uI
	uJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = uJ
	uK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = uK
	uL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = uL
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fA
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = fz
	Fn9876(m, l0, b+384, b+368, b+352, b+336)
	a = m.M
	ku = m.ExcPending
	if ku != 0 {
		goto a
	}
b:
	m.G0 = b + 8784
	return
a:
	return
X:
	i = base.I32_trunc_sat_f64_u(uM)
	goto Y
p:
	kC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = kD
	Fn9162(m, b+8768, b+5360, 245536, 3166944)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	goto aa
ab:
	k = base.I32_trunc_sat_f64_u(uO)
	goto ac
q:
	kI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = kJ
	Fn9162(m, b+8768, b+5328, 244960, 3167088)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	goto ae
af:
	n = base.I32_trunc_sat_f64_u(uQ)
	goto ag
r:
	kO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = kP
	Fn9162(m, b+8768, b+5280, 245536, 3167160)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	goto ai
aj:
	p = base.I32_trunc_sat_f64_u(uS)
	goto ak
s:
	kS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = kT
	Fn9162(m, b+8768, b+5248, 245536, 3167304)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	goto am
aV:
	Fn10017(m, 42, 96824)
	a = m.M
	kz = m.ExcPending
	if kz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	Fn10017(m, 42, 96824)
	a = m.M
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	Fn10017(m, 42, 96824)
	a = m.M
	kx = m.ExcPending
	if kx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	Fn10017(m, 42, 96824)
	a = m.M
	kw = m.ExcPending
	if kw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	Fn10017(m, 42, 96824)
	a = m.M
	kv = m.ExcPending
	if kv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	if 1 < uint64(e5+-1) {
		goto aZ
	}
	f3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	f4 = float64(0)
	if base.F64_gt(f3, f4)|base.F64_lt(f3, f4) == 1 {
		goto F
	}
G:
	rO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = rO
	rP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = rP
	Fn10155(m, b+8768, b+4176, 277296, 3170400, 1)
	a = m.M
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = fa
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = fa
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = e9
	rQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = rQ
	rR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = rR
	Fn9881(m, b+6640, b+4160, b+4144)
	a = m.M
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
a0:
	rS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = rS
	rT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = rT
	rU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = rU
	rV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = rV
	Fn10157(m, b+8768, b+4128, 135176, 3170472)
	a = m.M
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	rW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = rW
	rX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = rX
	jn = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	if jn == 0 {
		goto a1
	}
	rY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = rY
	rZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = rZ
	r0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = r0
	r1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = r1
	Fn9166(m, b+8768, b+4112, 135176, b+4096, 3170544, 1)
	a = m.M
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	r2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = r2
	r3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = r3
	r4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = r4
	r5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = r5
	r6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = r6
	r7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = r7
	Fn10157(m, b+8768, b+4080, 158320, 3170616)
	a = m.M
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	r8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = r8
	r9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = r9
	jq = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	if jq == 0 {
		goto a2
	}
	sa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = sa
	sb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = sb
	sc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = sc
	sd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = sd
	Fn9166(m, b+8768, b+4064, 158320, b+4048, 3170688, 1)
	a = m.M
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	se = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = se
	sf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = sf
	sg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = sg
	sh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = sh
	si = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = si
	sj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = sj
	Fn10157(m, b+8768, b+4032, 250776, 3170760)
	a = m.M
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	sk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = sk
	sl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = sl
	jt = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	if jt == 0 {
		goto a3
	}
	sm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = sm
	sn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = sn
	so = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = so
	sp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = sp
	Fn9166(m, b+8768, b+4016, 111704, b+4000, 3170832, 1)
	a = m.M
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
	sq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = sq
	sr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = sr
	ss = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ss
	st = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = st
	su = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = su
	sv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = sv
	Fn10155(m, b+8768, b+3984, 268080, 3170904, 1)
	a = m.M
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aI
	fb = 4622382067542392832
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = fb
	fc = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = fc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = fb
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = fc
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = aH
	sw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = sw
	sx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = sx
	Fn9870(m, b+8768, b+3968, b+3952, b+3936)
	a = m.M
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
	sy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = sy
	sz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = sz
	sA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = sA
	sB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = sB
	Fn10155(m, b+8768, b+3920, 268080, 3170976, 1)
	a = m.M
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aK
	fd = 4626041242239631360
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = fd
	fe = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = fe
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = fd
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = fe
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = aJ
	sC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = sC
	sD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = sD
	Fn9870(m, b+8768, b+3904, b+3888, b+3872)
	a = m.M
	jy = m.ExcPending
	if jy != 0 {
		goto a
	}
	sE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = sE
	sF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = sF
	sG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = sG
	sH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = sH
	Fn10155(m, b+8768, b+3856, 277048, 3171048, 1)
	a = m.M
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	ff = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = fg
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = fg
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = ff
	sI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = sI
	sJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = sJ
	Fn9881(m, b+8768, b+3840, b+3824)
	a = m.M
	jA = m.ExcPending
	if jA != 0 {
		goto a
	}
	sK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = sK
	sL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = sL
	jB = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	if jB == 0 {
		goto a4
	}
	sM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = sM
	sN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = sN
	sO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = sO
	sP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = sP
	Fn9166(m, b+8768, b+3808, 127960, b+3792, 3171120, 1)
	a = m.M
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
	sQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = sQ
	sR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = sR
	jD = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	if jD == 0 {
		goto a5
	}
	fh = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = fh
	fi = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = fi
	sS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = sS
	sT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = sT
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = fh
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = fi
	Fn9166(m, b+8768, b+3776, 127936, b+3760, 3171192, 1)
	a = m.M
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	sU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = sU
	sV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = sV
	sW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = sW
	sX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = sX
	Fn10155(m, b+8768, b+3744, 245008, 3171264, 1)
	a = m.M
	jF = m.ExcPending
	if jF != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aM
	fj = 4681838158814380032
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = fj
	fk = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = fk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = aL
	sY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = sY
	sZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = sZ
	s0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = s0
	s1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = s1
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = fk
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = fj
	Fn9876(m, l0, b+3728, b+3712, b+3696, b+3680)
	a = m.M
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	goto b
f:
	rn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = rn
	ro = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ro
	rp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = rp
	rq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = rq
	Fn10155(m, b+8768, b+4400, 264544, 3170184, 1)
	a = m.M
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aE
	e3 = 4622945017495814144
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = e3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aD
	e4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = e4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = aD
	rr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	rs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = e4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = e3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = rs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = rr
	Fn9870(m, b+8768, b+4384, b+4368, b+4352)
	a = m.M
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	goto c
g:
	eS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = eS
	eT = 4639024275540410368
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = eT
	qI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = qI
	qJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = qJ
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = eS
	Fn9906(m, b+5616, b+2944, b+2928)
	a = m.M
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	eU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	if 1 < uint64(eU+-1) {
		goto a6
	}
	f0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	f1 = float64(0)
	if base.F64_gt(f0, f1)|base.F64_lt(f0, f1) == 1 {
		goto H
	}
I:
	q4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = q4
	q5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = q5
	q6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = q6
	q7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = q7
	Fn10155(m, b+8768, b+2752, 245448, 3172272, 1)
	a = m.M
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = e0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = eZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e0
	e1 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = e1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = e1
	bD = *(*int32)(unsafe.Add(a, uint32(c+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = base.F64_convert_i32_u(bD)
	bE = c + bD
	e2 = int64(*(*uint8)(unsafe.Add(a, uint32(bE)+944)))
	u7 = *(*float64)(unsafe.Add(a, uint32(bE)+936))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = u7
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = e2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e2
	q8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = q8
	Fn10157(m, b+6432, b+2736, 276144, 3172344)
	a = m.M
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
	q9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = q9
	ra = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = ra
	Fn10155(m, b+6400, b+2720, 245536, 3172416, 1)
	a = m.M
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
	rb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = rb
	rc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = rc
	Fn10157(m, b+6384, b+2704, 262944, 3172488)
	a = m.M
	ja = m.ExcPending
	if ja != 0 {
		goto a
	}
	rd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = rd
	re = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = re
	rf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	rg = *(*int64)(unsafe.Add(a, uint32(l2)))
	rh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = rh
	ri = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = ri
	rj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = rj
	rk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = rk
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = rg
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = rf
	Fn9876(m, b+5568, b+2688, b+2672, b+2656, b+2640)
	a = m.M
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	rl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = rl
	rm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = rm
	Fn10015(m, b+2624)
	a = m.M
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	pS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = pS
	pT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = pT
	Fn10155(m, b+8768, b+1392, 245536, 3173784, 1)
	a = m.M
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	eK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = eL
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = eL
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = eK
	Fn10157(m, b+8768, b+1376, 97528, 3173856)
	a = m.M
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	eM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = eM
	Fn1472(m, b+8768, b+1360)
	a = m.M
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	eO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	if 1 < uint64(eO+-1) {
		goto a7
	}
	fW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	fX = float64(0)
	if base.F64_gt(fW, fX)|base.F64_lt(fW, fX) == 1 {
		goto J
	}
K:
	qA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = qA
	qB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = qB
	Fn10155(m, b+6688, b+1056, 227976, 3174216, 1)
	a = m.M
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	qC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = qC
	qD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = qD
	qE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = qE
	qF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = qF
	Fn9881(m, b+5376, b+1040, b+1024)
	a = m.M
	iW = m.ExcPending
	if iW != 0 {
		goto a
	}
	qG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = qG
	qH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = qH
	Fn10015(m, b+1008)
	a = m.M
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	Fn10017(m, 42, 96824)
	a = m.M
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	Fn10017(m, 42, 96824)
	a = m.M
	iG = m.ExcPending
	if iG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	Fn10017(m, 42, 96824)
	a = m.M
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	Fn10017(m, 42, 96824)
	a = m.M
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	Fn10017(m, 42, 96824)
	a = m.M
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	pI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = pI
	pJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = pJ
	pK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = pK
	pL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = pL
	Fn10155(m, b+8768, b+3568, 244232, 3171336, 1)
	a = m.M
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	eC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = eD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = eD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = eC
	pM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = pM
	pN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = pN
	Fn10155(m, b+8768, b+3552, 245536, 3171408, 1)
	a = m.M
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	eE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = eF
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = eF
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = eE
	Fn10157(m, b+8768, b+3536, 3152, 3171480)
	a = m.M
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	eG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = eH
	eI = 4681835959791124480
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = eI
	eJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = eI
	pO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = pO
	pP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = pP
	pQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = pQ
	pR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = pR
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = eG
	Fn9876(m, l0, b+3520, b+3504, b+3488, b+3472)
	a = m.M
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	goto b
be:
	pn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = pn
	po = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = po
	Fn10155(m, b+8768, b+1664, 245536, 3173424, 1)
	a = m.M
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	eo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = eo
	Fn10157(m, b+8768, b+1648, 97528, 3173496)
	a = m.M
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	eq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = er
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = eq
	Fn1473(m, b+8768, b+1632)
	a = m.M
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	es = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	if 1 < uint64(es+-1) {
		goto bf
	}
	fT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	fU = float64(0)
	if base.F64_gt(fT, fU)|base.F64_lt(fT, fU) == 1 {
		goto L
	}
	goto h
bg:
	pd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = pd
	pe = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = pe
	Fn9907(m, b+8768, b+1840)
	a = m.M
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	pf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = pf
	pg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = pg
	ph = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = ph
	pi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = pi
	Fn10155(m, b+8768, b+1824, 245008, 3173280, 1)
	a = m.M
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aC
	em = 4681705117907419136
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = em
	en = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = en
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = aB
	pj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = pj
	pk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = pk
	pl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = pl
	pm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = pm
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = en
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = em
	Fn9876(m, l0, b+1808, b+1792, b+1776, b+1760)
	a = m.M
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	goto b
bh:
	o3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = o3
	o4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = o4
	Fn9907(m, b+8768, b+1968)
	a = m.M
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	o5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = o5
	o6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = o6
	o7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = o7
	o8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = o8
	Fn10155(m, b+8768, b+1952, 245008, 3173208, 1)
	a = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aA
	ek = 4681857400267866112
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = ek
	el = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = el
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = az
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = az
	o9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = o9
	pa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = pa
	pb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = pb
	pc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = pc
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = el
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = ek
	Fn9876(m, l0, b+1936, b+1920, b+1904, b+1888)
	a = m.M
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	goto b
bi:
	oT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = oT
	oU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = oU
	Fn9907(m, b+8768, b+2096)
	a = m.M
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	oV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = oV
	oW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = oW
	oX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = oX
	oY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = oY
	Fn10155(m, b+8768, b+2080, 245008, 3173136, 1)
	a = m.M
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ay
	ei = 4681813419802755072
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = ei
	ej = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = ax
	oZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = oZ
	o0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = o0
	o1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = o1
	o2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = o2
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = ei
	Fn9876(m, l0, b+2064, b+2048, b+2032, b+2016)
	a = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	goto b
bj:
	oJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = oJ
	oK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = oK
	Fn9907(m, b+8768, b+2224)
	a = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	oL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = oL
	oM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = oM
	oN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = oN
	oO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = oO
	Fn10155(m, b+8768, b+2208, 245008, 3173064, 1)
	a = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aw
	eg = 4681859049535307776
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = eg
	eh = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = eh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = av
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = av
	oP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = oP
	oQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = oQ
	oR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = oR
	oS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = oS
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = eh
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = eg
	Fn9876(m, l0, b+2192, b+2176, b+2160, b+2144)
	a = m.M
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	goto b
bk:
	oz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = oz
	oA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = oA
	oB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = oB
	oC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = oC
	Fn10155(m, b+8768, b+2368, 244232, 3172848, 1)
	a = m.M
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = d8
	oD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = oD
	oE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = oE
	Fn10155(m, b+8768, b+2352, 245536, 3172920, 1)
	a = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	ea = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = ea
	Fn10157(m, b+8768, b+2336, 3152, 3172992)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	ec = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ed
	ee = 4688542156086837248
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = ee
	ef = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = ee
	oF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = oF
	oG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = oG
	oH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = oH
	oI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = oI
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = ec
	Fn9876(m, l0, b+2320, b+2304, b+2288, b+2272)
	a = m.M
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	goto b
bl:
	op = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = op
	oq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = oq
	or = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = or
	os = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = os
	Fn10155(m, b+8768, b+2512, 244232, 3172632, 1)
	a = m.M
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = d0
	ot = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = ot
	ou = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = ou
	Fn10155(m, b+8768, b+2496, 245536, 3172704, 1)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = d2
	Fn10157(m, b+8768, b+2480, 3152, 3172776)
	a = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = d5
	d6 = 4681833760767868928
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = d6
	d7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = d6
	ov = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = ov
	ow = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = ow
	ox = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = ox
	oy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = oy
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = d4
	Fn9876(m, l0, b+2464, b+2448, b+2432, b+2416)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	goto b
bm:
	nT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = nT
	nU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = nU
	Fn10155(m, b+8768, b+3200, 245536, 3171696, 1)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	dN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = dN
	Fn10157(m, b+8768, b+3184, 3152, 3171768)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	dP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = dP
	hN = Fn10129(m, b+3168, 6344, 1)
	a = m.M
	if hN == 0 {
		goto bn
	}
	nV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = nV
	nW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = nW
	Fn9907(m, b+8768, b+3152)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	dR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = dR
	dS = 4638989091168321536
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = dS
	nX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	nY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = nY
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = nX
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = dS
	Fn9906(m, b+5664, b+3136, b+3120)
	a = m.M
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	dT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140])))
	if 1 < uint64(dT+-1) {
		goto bo
	}
	fQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[141])))
	fR = float64(0)
	if base.F64_gt(fQ, fR)|base.F64_lt(fQ, fR) == 1 {
		goto M
	}
	goto g
N:
	nx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = nx
	ny = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ny
	dJ = 4635681760191971328
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = dJ
	dK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = dK
	nz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = nz
	nA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = nA
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = dK
	Fn9906(m, b+8768, b+3392, b+3376)
	a = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	nB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = nB
	nC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = nC
	hG = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	if hG == 0 {
		goto a8
	}
	nD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = nD
	nE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = nE
	nF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = nF
	nG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = nG
	Fn9166(m, b+8768, b+3360, 3152, b+3344, 3171552, 1)
	a = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	nH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = nH
	nI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = nI
	nJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = nJ
	nK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = nK
	Fn9907(m, b+8768, b+3328)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	nL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = nL
	nM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = nM
	nN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = nN
	nO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = nO
	Fn10155(m, b+8768, b+3312, 245008, 3171624, 1)
	a = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = au
	dL = 4681521499465580544
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = dL
	dM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = at
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = at
	nP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = nP
	nQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = nQ
	nR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = nR
	nS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = nS
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = dL
	Fn9876(m, l0, b+3296, b+3280, b+3264, b+3248)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	goto b
bp:
	mi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = mj
	Fn10155(m, b+8768, b+5184, 244960, 3169104, 1)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = cZ
	mk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = mk
	ml = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = ml
	Fn9881(m, b+6512, b+5168, b+5152)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	mm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = mm
	mn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))) = mn
	Fn9907(m, b+8768, b+5136)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	c1 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = c1
	c2 = 4622382067542392832
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = c2
	mo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	mp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = mp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = mo
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = c2
	Fn9906(m, b+6048, b+5120, b+5104)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	if 1 < uint64(c3+-1) {
		goto bq
	}
	fB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	fC = float64(0)
	if base.F64_gt(fB, fC)|base.F64_lt(fB, fC) != 1 {
		goto i
	}
	goto c
v:
	bq = 0
	u0 = *(*float64)(unsafe.Add(a, uint32(l2)))
	lR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if lR == 7 {
		goto br
	}
	w = bq
bs:
	if w == 0 {
		x = bq
		goto bt
	}
	gT = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	x = gT
bt:
	if x == 0 {
		goto O
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[162])))
	if int32(uint32(aa)>>16) != x {
		goto O
	}
	gU = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	br = c + gU
	bs = aa & 65535
	bt = bs << 3
	lS = int64(*(*uint8)(unsafe.Add(a, uint32(br+bs+bt&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = lS
	u1 = *(*float64)(unsafe.Add(a, uint32(br+bt+aa&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = u1
bu:
	cT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = cT
	lV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = lV
	if base.I32_wrap_i64(cT) == 0 {
		goto bc
	}
	cU = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = cU
	lW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = lW
	lX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = lX
	cV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cU
	Fn9166(m, b+6576, b+304, 263416, b+288, 3167664, 1)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	bu = 0
	u2 = *(*float64)(unsafe.Add(a, uint32(l2)))
	lY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if lY == 7 {
		goto bv
	}
	y = bu
bw:
	if y == 0 {
		z = bu
		goto bx
	}
	gX = int32(*(*uint16)(unsafe.Add(a, uint32(c+y)+6)))
	z = gX
bx:
	if z == 0 {
		goto P
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+z<<2&28)+uint32(_consts[165])))
	if int32(uint32(ab)>>16) != z {
		goto P
	}
	gY = *(*int32)(unsafe.Add(a, uint32(c+y)+12))
	bv = c + gY
	bw = ab & 65535
	bx = bw << 3
	lZ = int64(*(*uint8)(unsafe.Add(a, uint32(bv+bw+bx&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = lZ
	u3 = *(*float64)(unsafe.Add(a, uint32(bv+bx+ab&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = u3
by:
	cW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cW
	l5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = l5
	l6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = l6
	Fn9881(m, b+6624, b+256, b+240)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	by = 0
	u4 = *(*float64)(unsafe.Add(a, uint32(l2)))
	l7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if l7 == 7 {
		goto bz
	}
	A = by
bA:
	if A == 0 {
		B = by
		goto bB
	}
	g1 = int32(*(*uint16)(unsafe.Add(a, uint32(c+A)+6)))
	B = g1
bB:
	if B == 0 {
		goto Q
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+B<<2&28)+uint32(_consts[166])))
	if int32(uint32(ac)>>16) != B {
		goto Q
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(c+A)+12))
	bz = c + g2
	bA = ac & 65535
	bB = bA << 3
	l8 = int64(*(*uint8)(unsafe.Add(a, uint32(bz+bA+bB&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = l8
	u5 = *(*float64)(unsafe.Add(a, uint32(bz+bB+ac&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = u5
bC:
	cY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = cY
	mb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = mb
	if base.I32_wrap_i64(cY) == 0 {
		goto bb
	}
	mc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = mc
	md = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = md
	me = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = me
	mf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = mf
	Fn9166(m, b+8768, b+208, 263416, b+192, 3167880, 1)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	mg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = mg
	mh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = mh
	goto b
u:
	lC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = lC
	lD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = lD
	bk = 0
	uX = *(*float64)(unsafe.Add(a, uint32(l2)))
	lE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if lE == 7 {
		goto bD
	}
	u = bk
bE:
	if u == 0 {
		v = bk
		goto bF
	}
	gM = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = gM
bF:
	if v == 0 {
		goto R
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[167])))
	if int32(uint32(Z)>>16) != v {
		goto R
	}
	gN = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	bl = c + gN
	bm = Z & 65535
	bn = bm << 3
	lF = int64(*(*uint8)(unsafe.Add(a, uint32(bl+bm+bn&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = lF
	uY = *(*float64)(unsafe.Add(a, uint32(bl+bn+Z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = uY
bG:
	cP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = cP
	bo = 5
	Fn9120(m, b+6544, bo)
	a = m.M
	uZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	f = c + base.I32_trunc_sat_f64_u(uZ)
	gP = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(gP)
	*(*int32)(unsafe.Add(a, uint32(f)+17)) = 33686018
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = ap
	cR = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = cR
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = cR
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = ap
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = ap
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(bo)
	bp = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[168])))
	if bp != 0 {
		goto bH
	}
	gQ = Fn10115(m, 279232)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = base.F64_convert_i32_u(gQ)
	cS = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cS
	lI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = lK
	Fn9394(m, b+8768, b+160, 2216112, b+144)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
bI:
	lL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = lO
	lP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = lP
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = lQ
	Fn9870(m, l0, b+128, b+112, b+96)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	goto b
t:
	ln = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ln
	lo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = lo
	be = 0
	uU = *(*float64)(unsafe.Add(a, uint32(l2)))
	lp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if lp == 7 {
		goto bJ
	}
	s = be
bK:
	if s == 0 {
		t = be
		goto bL
	}
	gF = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = gF
bL:
	if t == 0 {
		goto S
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[171])))
	if int32(uint32(Y)>>16) != t {
		goto S
	}
	gG = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	bf = c + gG
	bg = Y & 65535
	bh = bg << 3
	lq = int64(*(*uint8)(unsafe.Add(a, uint32(bf+bg+bh&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = lq
	uV = *(*float64)(unsafe.Add(a, uint32(bf+bh+Y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = uV
bM:
	cL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = cL
	bi = 5
	Fn9120(m, b+6544, bi)
	a = m.M
	uW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	e = c + base.I32_trunc_sat_f64_u(uW)
	gI = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(gI)
	*(*int32)(unsafe.Add(a, uint32(e)+17)) = 33686018
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ao
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = ao
	cN = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = cN
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = ao
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = cN
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(bi)
	bj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[172])))
	if bj != 0 {
		goto bN
	}
	gJ = Fn10115(m, 279176)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = base.F64_convert_i32_u(gJ)
	cO = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cO
	lt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = lt
	lu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = lu
	lv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = lv
	Fn9394(m, b+8768, b+64, 2216040, b+48)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
bO:
	lw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = lw
	lx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ly
	lz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = lz
	lA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b))) = lA
	lB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = lB
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	goto b
e:
	cl = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = cl
	kV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = kW
	cm = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = cl
	gr = Fn10154(m, b+5216, b+5200)
	a = m.M
	if gr != 0 {
		goto bp
	}
	cn = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = cn
	kX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = kX
	kY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = kY
	co = 4638953906796232704
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = co
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = cn
	gs = Fn10154(m, b+3600, b+3584)
	a = m.M
	if gs != 0 {
		goto bd
	}
	cp = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = cp
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = k0
	cq = 4635681760191971328
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = cp
	gt = Fn10154(m, b+3456, b+3440)
	a = m.M
	if gt != 0 {
		goto N
	}
	cr = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = cr
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = k2
	cs = 4635752128936148992
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = cr
	gu = Fn10154(m, b+3424, b+3408)
	a = m.M
	if gu != 0 {
		goto N
	}
	ct = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187]))) = ct
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = k3
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = k4
	cu = 4632655904192331776
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188]))) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = ct
	gv = Fn10154(m, b+3232, b+3216)
	a = m.M
	if gv != 0 {
		goto bm
	}
	cv = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[189]))) = cv
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = k5
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = k6
	cw = 4638989091168321536
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[190]))) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = cv
	gw = Fn10154(m, b+2544, b+2528)
	a = m.M
	if gw != 0 {
		goto bl
	}
	cx = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191]))) = cx
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = k7
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = k8
	cy = 4639024275540410368
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192]))) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = cx
	gx = Fn10154(m, b+2400, b+2384)
	a = m.M
	if gx != 0 {
		goto bk
	}
	cz = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193]))) = cz
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = k9
	la = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = la
	cA = 4635892866424504320
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[194]))) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = cz
	gy = Fn10154(m, b+2256, b+2240)
	a = m.M
	if gy != 0 {
		goto bj
	}
	cB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[195]))) = cB
	lb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = lc
	cC = 4635611391447793664
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[196]))) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = cB
	gz = Fn10154(m, b+2128, b+2112)
	a = m.M
	if gz != 0 {
		goto bi
	}
	cD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[197]))) = cD
	ld = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = ld
	le = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = le
	cE = 4635189178982727680
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198]))) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = cD
	gA = Fn10154(m, b+2000, b+1984)
	a = m.M
	if gA != 0 {
		goto bh
	}
	cF = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))) = cF
	lf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = lf
	lg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = lg
	cG = 4632937379169042432
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200]))) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = cF
	gB = Fn10154(m, b+1872, b+1856)
	a = m.M
	if gB != 0 {
		goto bg
	}
	cH = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[201]))) = cH
	lh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = lh
	li = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = li
	cI = 4635822497680326656
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[202]))) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = cH
	gC = Fn10154(m, b+1744, b+1728)
	a = m.M
	if gC == 0 {
		goto be
	}
	lj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = lk
	Fn10155(m, b+8768, b+1712, 278992, 3173352, 1)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = cJ
	ll = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = ll
	lm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = lm
	Fn9881(m, l0, b+1696, b+1680)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	goto b
an:
	r = base.I32_trunc_sat_f64_u(h)
	g = base.I32_wrap_i64(an)
	gp = base.B2i32(g != 1)
	if g != 1 {
		goto bP
	}
	if r == 5 {
		goto t
	}
bP:
	if g != 1 {
		goto bQ
	}
	if r == 6 {
		goto u
	}
bQ:
	gq = base.B2i32(g != 1)
	if g != 1 {
		goto bR
	}
	if r == 0 {
		goto v
	}
bR:
	if g != 1 {
		goto e
	}
	if r == 47 {
		goto ao
	}
	goto e
bJ:
	s = base.I32_trunc_sat_f64_u(uU)
	goto bK
S:
	lr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = lr
	ls = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ls
	Fn9162(m, b+8768, b+80, 277856, 3167448)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	goto bM
bN:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(bj)
	goto bO
bD:
	u = base.I32_trunc_sat_f64_u(uX)
	goto bE
R:
	lG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = lG
	lH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = lH
	Fn9162(m, b+8768, b+176, 277856, 3167520)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	goto bG
bH:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(bp)
	goto bI
br:
	w = base.I32_trunc_sat_f64_u(u0)
	goto bs
O:
	lT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = lT
	lU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = lU
	Fn9162(m, b+8768, b+320, 245536, 3167592)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	goto bu
bv:
	y = base.I32_trunc_sat_f64_u(u2)
	goto bw
P:
	l3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = l3
	l4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = l4
	Fn9162(m, b+8768, b+272, 279040, 3167736)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	goto by
bz:
	A = base.I32_trunc_sat_f64_u(u4)
	goto bA
Q:
	l9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = l9
	ma = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ma
	Fn9162(m, b+8768, b+224, 245536, 3167808)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	goto bC
i:
	c4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203]))) = c4
	c5 = 4626604192193052672
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = c5
	ms = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = ms
	mt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = mt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[207]))) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208]))) = c4
	Fn9906(m, b+6016, b+5072, b+5056)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209])))
	if 1 < uint64(c6+-1) {
		goto bS
	}
	fD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[210])))
	fE = float64(0)
	if base.F64_gt(fD, fE)|base.F64_lt(fD, fE) == 1 {
		goto c
	}
T:
	mw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211]))) = mw
	mx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212]))) = mx
	Fn10155(m, b+8768, b+5024, 245536, 3169176, 1)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[213]))) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[214]))) = c7
	Fn10157(m, b+6576, b+5008, 97528, 3169248)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	my = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215]))) = my
	mz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[216]))) = mz
	Fn1472(m, b+8768, b+4992)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	if 1 < uint64(c9+-1) {
		goto bT
	}
	fF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	fG = float64(0)
	if base.F64_gt(fF, fG)|base.F64_lt(fF, fG) != 1 {
		goto j
	}
k:
	mG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[217]))) = mG
	mH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[218]))) = mH
	Fn10155(m, b+8768, b+4912, 264728, 3169320, 1)
	a = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = de
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[219]))) = de
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[220]))) = dd
	mI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[221]))) = mI
	mJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[222]))) = mJ
	Fn9881(m, b+8768, b+4896, b+4880)
	a = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	df = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223]))) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[224]))) = df
	Fn10157(m, b+6496, b+4864, 97528, 3169392)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	dh = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[225]))) = dh
	di = 4625478292286210048
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[226]))) = di
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = di
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = dh
	mK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = mK
	mL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = mL
	bC = Fn10154(m, b+4848, b+4832)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = 2
	if bC != 0 {
		goto bU
	}
	aV = float64(1)
bV:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aV
	if bC != 0 {
		aX = aV
		goto bW
	}
	dj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = dj
	mM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = mM
	mN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = mN
	dk = 4624070917402656768
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = dj
	hl = Fn10154(m, b+4816, b+4800)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = 2
	if hl != 0 {
		goto bX
	}
	aW = float64(1)
bY:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aW
	aX = aW
bW:
	fJ = float64(0)
	if base.F64_gt(aX, fJ)|base.F64_lt(aX, fJ) != 1 {
		goto c
	}
l:
	mO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = mO
	mP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = mP
	Fn10155(m, b+8768, b+4784, 245536, 3169464, 1)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = dl
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = mQ
	if base.I32_wrap_i64(dl) == 0 {
		goto ba
	}
	dm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = dm
	dn = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = dn
	mR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = mR
	mS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[242]))) = mS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[243]))) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244]))) = dn
	Fn9166(m, b+8768, b+4768, 263416, b+4752, 3169536, 1)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	mT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = mT
	mU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = mU
	mV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245]))) = mV
	mW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[246]))) = mW
	Fn10155(m, b+8768, b+4736, 277048, 3169608, 1)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	do = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247]))) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248]))) = do
	mX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249]))) = mX
	mY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[250]))) = mY
	Fn9881(m, b+6624, b+4720, b+4704)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	mZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251]))) = mZ
	m0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252]))) = m0
	Fn10155(m, b+8768, b+4688, 245536, 3169680, 1)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = dq
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = m1
	if base.I32_wrap_i64(dq) == 0 {
		goto a9
	}
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253]))) = m2
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254]))) = m3
	m4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255]))) = m4
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256]))) = m5
	Fn9166(m, b+8768, b+4672, 263416, b+4656, 3169752, 1)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = m6
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = m7
	m8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257]))) = m8
	m9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = m9
	Fn10155(m, b+8768, b+4640, 245536, 3169824, 1)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260]))) = dr
	Fn10157(m, b+8768, b+4624, 263416, 3169896)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aq
	na = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = na
	if 1 < uint64(aq+-1) {
		goto bZ
	}
	fK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	fL = float64(0)
	if base.F64_gt(fK, fL)|base.F64_lt(fK, fL) != 1 {
		goto m
	}
d:
	np = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = np
	nq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = nq
	nr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = nr
	ns = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = ns
	Fn10155(m, b+8768, b+3664, 268080, 3170112, 1)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = as
	dH = 4622382067542392832
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261]))) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ar
	dI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = ar
	nt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	nu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = nu
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = nt
	Fn9870(m, b+8768, b+3648, b+3632, b+3616)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	nv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = nv
	nw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = nw
	goto b
bq:
	if c3 == 0 {
		goto i
	}
	mq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263]))) = mq
	mr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[264]))) = mr
	g9 = Fn10003(m, b+5088)
	a = m.M
	if g9 != 0 {
		goto c
	}
	goto i
bS:
	if c6 == 0 {
		goto T
	}
	mu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265]))) = mu
	mv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[210])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266]))) = mv
	hb = Fn10003(m, b+5040)
	a = m.M
	if hb != 0 {
		goto c
	}
	goto T
j:
	da = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267]))) = da
	db = 4635189178982727680
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268]))) = db
	mC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269]))) = mC
	mD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[270]))) = mD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[271]))) = db
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[272]))) = da
	Fn9906(m, b+5984, b+4960, b+4944)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	dc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[273])))
	if 1 < uint64(dc+-1) {
		goto b0
	}
	fH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[274])))
	fI = float64(0)
	if base.F64_gt(fH, fI)|base.F64_lt(fH, fI) == 1 {
		goto k
	}
	goto l
bT:
	if c9 == 0 {
		goto j
	}
	mA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275]))) = mA
	mB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[276]))) = mB
	hf = Fn10003(m, b+4976)
	a = m.M
	if hf != 0 {
		goto k
	}
	goto j
b0:
	if dc == 0 {
		goto l
	}
	mE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[273])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[277]))) = mE
	mF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[278]))) = mF
	hh = Fn10003(m, b+4928)
	a = m.M
	if hh == 0 {
		goto l
	}
	goto k
bU:
	aV = float64(0)
	goto bV
bX:
	aW = float64(0)
	goto bY
m:
	dt = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[279]))) = dt
	du = 4622945017495814144
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280]))) = du
	nd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281]))) = nd
	ne = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[282]))) = ne
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[283]))) = du
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284]))) = dt
	Fn9906(m, b+5904, b+4592, b+4576)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285])))
	if 1 < uint64(dv+-1) {
		goto b1
	}
	fM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[286])))
	fN = float64(0)
	if base.F64_gt(fM, fN)|base.F64_lt(fM, fN) != 1 {
		goto n
	}
	goto f
bZ:
	if aq == 0 {
		goto m
	}
	nb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287]))) = nb
	nc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[288]))) = nc
	hu = Fn10003(m, b+4608)
	a = m.M
	if hu != 0 {
		goto d
	}
	goto m
n:
	dw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[289]))) = dw
	dx = 4622382067542392832
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[290]))) = dx
	nh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[291]))) = nh
	ni = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[292]))) = ni
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[293]))) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[294]))) = dw
	Fn9906(m, b+5872, b+4544, b+4528)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[295])))
	if 1 < uint64(dy+-1) {
		goto b2
	}
	fO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[296])))
	fP = float64(0)
	if base.F64_gt(fO, fP)|base.F64_lt(fO, fP) == 1 {
		goto U
	}
	goto d
b1:
	if dv == 0 {
		goto n
	}
	nf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[297]))) = nf
	ng = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[298]))) = ng
	hw = Fn10003(m, b+4560)
	a = m.M
	if hw != 0 {
		goto f
	}
	goto n
U:
	nl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[299]))) = nl
	nm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[300]))) = nm
	Fn10155(m, b+8768, b+4496, 264728, 3169968, 1)
	a = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	dz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[301]))) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[302]))) = dz
	nn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[303]))) = nn
	no = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[304]))) = no
	Fn9881(m, b+8768, b+4480, b+4464)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	dB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[305]))) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[306]))) = dB
	Fn10157(m, b+8768, b+4448, 97528, 3170040)
	a = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = dE
	dF = 4626041242239631360
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[307]))) = dF
	dG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[308]))) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[309]))) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[310]))) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[311]))) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[312]))) = dD
	hC = Fn10154(m, b+4432, b+4416)
	a = m.M
	if hC != 0 {
		goto f
	}
	goto d
b2:
	if dy == 0 {
		goto d
	}
	nj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[295])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[313]))) = nj
	nk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[296])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[314]))) = nk
	hy = Fn10003(m, b+4512)
	a = m.M
	if hy == 0 {
		goto d
	}
	goto U
bn:
	oj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = oj
	ok = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = ok
	Fn10155(m, b+8768, b+2608, 227976, 3172560, 1)
	a = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	dY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = dY
	ol = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = ol
	om = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = om
	Fn9881(m, b+5552, b+2592, b+2576)
	a = m.M
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	on = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[315])))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = on
	oo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = oo
	Fn10015(m, b+2560)
	a = m.M
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	n1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = n1
	n2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = n2
	n3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = n3
	n4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = n4
	Fn10155(m, b+8768, b+3088, 279288, 3171840, 1)
	a = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = dU
	n5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = n5
	n6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = n6
	Fn10155(m, b+6480, b+3072, 245536, 3171912, 1)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	n7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = n7
	n8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = n8
	Fn10157(m, b+6464, b+3056, 3152, 3171984)
	a = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	n9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = n9
	oa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = oa
	Fn9067(m, b+6448, b+3040)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	fS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	hV = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	if hV != 4 {
		goto b3
	}
	Fn9010(m, b+6432, 1, float64(0), fS)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
b4:
	dW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[317]))) = dW
	dX = 4681833760767868928
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[318]))) = dX
	ob = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = ob
	oc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = oc
	od = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	oe = *(*int64)(unsafe.Add(a, uint32(l2)))
	of = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = of
	og = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = og
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = oe
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = od
	oh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = oh
	oi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = oi
	Fn9933(m, l0, b+3024, b+3008, b+2992, b+2976, b+2960)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	goto b
bo:
	if dT == 0 {
		goto g
	}
	nZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = nZ
	n0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = n0
	hQ = Fn10003(m, b+3104)
	a = m.M
	if hQ == 0 {
		goto g
	}
	goto M
b3:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = base.F64_neg(fS)
	goto b4
L:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = 37
	fV = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = fV
	pr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = pr
	ps = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ps
	Fn10155(m, b+8768, b+1600, 245536, 3173568, 1)
	a = m.M
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	et = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = et
	Fn10157(m, b+8768, b+1584, 97528, 3173640)
	a = m.M
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	ev = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ew
	ad = c + l1
	is = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = ew
	Fn1474(m, b+6368, is, b+1568)
	a = m.M
	it = m.ExcPending
	if it != 0 {
		goto a
	}
	pt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = pt
	pu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = pu
	Fn9907(m, b+8768, b+1552)
	a = m.M
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = fV
	ex = int64(*(*uint8)(unsafe.Add(a, uint32(ad)+16)))
	u6 = *(*float64)(unsafe.Add(a, uint32(ad)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = u6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = ex
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ex
	pv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = pv
	Fn10157(m, b+8768, b+1536, 376, 3173712)
	a = m.M
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	ey = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = ey
	Fn8763(m, b+5440, b+1520)
	a = m.M
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	eA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319]))) = eA
	eB = 4688524014144978944
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320]))) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = eA
	pw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[321])))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = pw
	px = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[322])))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = px
	py = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = py
	pz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = pz
	Fn9218(m, b+6480, b+1504, b+1488, b+1472)
	a = m.M
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	pA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = pA
	pB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = pB
	pC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	pD = *(*int64)(unsafe.Add(a, uint32(l2)))
	pE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = pE
	pF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = pF
	pG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = pG
	pH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = pH
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = pD
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = pC
	Fn9876(m, l0, b+1456, b+1440, b+1424, b+1408)
	a = m.M
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	goto b
bf:
	if es == 0 {
		goto h
	}
	pp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = pp
	pq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = pq
	ip = Fn10003(m, b+1616)
	a = m.M
	if ip == 0 {
		goto h
	}
	goto L
J:
	pW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = pW
	pX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = pX
	pY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = pY
	pZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = pZ
	Fn10155(m, b+6480, b+1328, 267832, 3173928, 1)
	a = m.M
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	eP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[323]))) = eP
	eQ = 4638777984935788544
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[324]))) = eQ
	p0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = p0
	p1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = p1
	p2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	p3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = eP
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = p3
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = p2
	Fn9870(m, b+5408, b+1312, b+1296, b+1280)
	a = m.M
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
	eR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[325])))
	if 1 < uint64(eR+-1) {
		goto b5
	}
	fY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[326])))
	fZ = float64(0)
	if base.F64_gt(fY, fZ)|base.F64_lt(fY, fZ) == 1 {
		goto V
	}
W:
	qc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = qc
	qd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = qd
	qe = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = qe
	qf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = qf
	Fn10155(m, b+8768, b+1200, 279144, 3174072, 1)
	a = m.M
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	qg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = qg
	qh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = qh
	qi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = qi
	qj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = qj
	qk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = qk
	ql = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ql
	Fn10155(m, b+6416, b+1184, 269720, 3174144, 1)
	a = m.M
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	qm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = qm
	qn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = qn
	qo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = qo
	qp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = qp
	Fn9881(m, b+6400, b+1168, b+1152)
	a = m.M
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	qq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = qq
	qr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = qr
	qs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	qt = *(*int64)(unsafe.Add(a, uint32(l2)))
	qu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = qu
	qv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = qv
	qw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = qw
	qx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = qx
	qy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = qy
	qz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = qz
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = qt
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = qs
	Fn9933(m, l0, b+1136, b+1120, b+1104, b+1088, b+1072)
	a = m.M
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	goto b
a7:
	if eO == 0 {
		goto K
	}
	pU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = pU
	pV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = pV
	iL = Fn10003(m, b+1344)
	a = m.M
	if iL == 0 {
		goto K
	}
	goto J
V:
	p6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = p6
	p7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = p7
	Fn10155(m, b+6448, b+1248, 278576, 3174000, 1)
	a = m.M
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	p8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = p8
	p9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = p9
	qa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = qa
	qb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = qb
	Fn9881(m, l0, b+1232, b+1216)
	a = m.M
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	goto b
b5:
	if eR == 0 {
		goto W
	}
	p4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[325])))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = p4
	p5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[326])))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = p5
	iO = Fn10003(m, b+1264)
	a = m.M
	if iO == 0 {
		goto W
	}
	goto V
H:
	qM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = qM
	qN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = qN
	qO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = qO
	qP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = qP
	Fn10155(m, b+8768, b+2896, 279288, 3172056, 1)
	a = m.M
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	eV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = eW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = eW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = eV
	qQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = qQ
	qR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = qR
	Fn10155(m, b+6480, b+2880, 245536, 3172128, 1)
	a = m.M
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	qS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = qS
	qT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = qT
	Fn10157(m, b+6464, b+2864, 3152, 3172200)
	a = m.M
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
	qU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = qU
	qV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = qV
	Fn9067(m, b+6448, b+2848)
	a = m.M
	i3 = m.ExcPending
	if i3 != 0 {
		goto a
	}
	f2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	i4 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	if i4 != 4 {
		goto b6
	}
	Fn9010(m, b+6432, 1, float64(0), f2)
	a = m.M
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
b7:
	eX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[327]))) = eX
	eY = 4688542156086837248
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[328]))) = eY
	qW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = qW
	qX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = qX
	qY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	qZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	q0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = q0
	q1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = q1
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = eY
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = eX
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = qZ
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = qY
	q2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = q2
	q3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = q3
	Fn9933(m, l0, b+2832, b+2816, b+2800, b+2784, b+2768)
	a = m.M
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	goto b
a6:
	if eU == 0 {
		goto I
	}
	qK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = qK
	qL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = qL
	iZ = Fn10003(m, b+2912)
	a = m.M
	if iZ == 0 {
		goto I
	}
	goto H
b6:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = base.F64_neg(f2)
	goto b7
F:
	rv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = rv
	rw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = rw
	rx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329]))) = rx
	ry = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330]))) = ry
	Fn10155(m, b+8768, b+4320, 277296, 3170256, 1)
	a = m.M
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = e7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = e7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = e6
	ae = Fn10106(m, 0, 2)
	a = m.M
	rz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = rz
	rA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = rA
	rB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[331]))) = rB
	rC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[332]))) = rC
	Fn10155(m, b+8768, b+4304, 279064, 3170328, 1)
	a = m.M
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[333]))) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[334]))) = aG
	rD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[335]))) = rD
	rE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336]))) = rE
	rF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[337]))) = rF
	rG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[338]))) = rG
	Fn9870(m, b+5792, b+4288, b+4272, b+4256)
	a = m.M
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	rH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[340]))) = rH
	rI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[341])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[342]))) = rI
	Fn10112(m, ae, 0, b+4240)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+ae))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = base.F64_convert_i32_u(ae)
	e8 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = e8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[343]))) = e8
	rJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[344]))) = rJ
	rK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = rK
	rL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = rL
	rM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[347]))) = rM
	rN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[348]))) = rN
	Fn9870(m, b+6640, b+4224, b+4208, b+4192)
	a = m.M
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	goto a0
aZ:
	if e5 == 0 {
		goto G
	}
	rt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349]))) = rt
	ru = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[350]))) = ru
	jf = Fn10003(m, b+4336)
	a = m.M
	if jf == 0 {
		goto G
	}
	goto F
a5:
	Fn10017(m, 42, 96824)
	a = m.M
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	Fn10017(m, 42, 96824)
	a = m.M
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	Fn10017(m, 42, 96824)
	a = m.M
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	Fn10017(m, 42, 96824)
	a = m.M
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	Fn10017(m, 42, 96824)
	a = m.M
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	C = base.I32_trunc_sat_f64_u(u8)
	goto aq
w:
	s4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = s4
	s5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = s5
	Fn9162(m, b+8768, b+992, 244960, 3167952)
	a = m.M
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	goto as
at:
	E = base.I32_trunc_sat_f64_u(va)
	goto au
x:
	tc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = tc
	td = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = td
	Fn9162(m, b+8768, b+944, 277256, 3168024)
	a = m.M
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	goto aw
ay:
	G = base.I32_trunc_sat_f64_u(vc)
	goto az
y:
	to = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = to
	tp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = tp
	Fn9162(m, b+8768, b+864, 268080, 3168168)
	a = m.M
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	goto aB
aC:
	I = base.I32_trunc_sat_f64_u(ve)
	goto aD
z:
	tu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = tu
	tv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = tv
	Fn9162(m, b+8768, b+800, 277296, 3168240)
	a = m.M
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	goto aF
aJ:
	K = base.I32_trunc_sat_f64_u(vg)
	goto aK
A:
	ua = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ua
	ub = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ub
	Fn9162(m, b+8768, b+608, 268080, 3168744)
	a = m.M
	kf = m.ExcPending
	if kf != 0 {
		goto a
	}
	goto aM
aN:
	N = base.I32_trunc_sat_f64_u(vi)
	goto aO
B:
	ui = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ui
	uj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = uj
	Fn9162(m, b+8768, b+544, 268080, 3168816)
	a = m.M
	kj = m.ExcPending
	if kj != 0 {
		goto a
	}
	goto aQ
aR:
	P = base.I32_trunc_sat_f64_u(vk)
	goto aS
C:
	uq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = uq
	ur = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ur
	Fn9162(m, b+8768, b+480, 277048, 3168888)
	a = m.M
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	goto aU
aW:
	R = base.I32_trunc_sat_f64_u(vm)
	goto aX
D:
	uG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = uG
	uH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = uH
	Fn9162(m, b+8768, b+400, 245008, 3169032)
	a = m.M
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	goto E
	goto E
}
func Fn3563(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var e7, a, e8, e9, E, fa, f, s, ad, ae, x, fb, g, af, fc, fd int32
	var fe, ff, fg, fh, fi, fj, fk, fl, fm, ag, ah, F, h, ai, fn, fo int32
	var fp, G, fq, fr, fs, ft, fu, fv, fw, fx, y, u, fy, aj, fz, fA int32
	var ak, H, fB, fC, fD, fE, fF, fG, I, fH, fI, fJ, al, J, d, am int32
	var fK, fL, fM, K, fN, fO, fP, fQ, fR, fS, e, fT, fU, v, i, fV int32
	var fW, fX, an, fY, fZ, f0, ao, ap, f1, f2, f3, aq, f4, ar, as, at int32
	var f5, f6, f7, f8, au, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, gj int32
	var gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA int32
	var gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ int32
	var gR, gS, gT, av, gU, gV, gW, gX, gY, gZ, aw, g0, g1, g2, g3, g4 int32
	var g5, ax, g6, g7, g8, g9, ha, ay, az, L, hb, hc, hd, he, hf, hg int32
	var hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, aA, aB, ht, aC int32
	var k, aD, hu, hv, hw, hx, hy, aE, j, aF, aG, hz, hA, hB, hC, hD int32
	var hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT int32
	var hU, hV, hW, hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9 int32
	var ia, ib, ic, id, ie, ig, ih, ii, ij, ik, il, im, in, io, ip, iq int32
	var ir, is, it, iu, iv, iw, ix, iy, iz, iA, iB, iC, iD, iE int32
	var c, aH, aI, aJ, aK, aL, iF, iG, iH, iI, iJ, aM, iK, iL, iM, iN int64
	var iO, iP, iQ, iR, aN, aO, iS, iT, iU, iV, iW, iX, aP, aQ, iY, aR int64
	var iZ, i0, aS, aT, aU, l, i1, i2, i3, i4, n, aV, aW, i5, i6, i7 int64
	var i8, i9, ja, jb, aX, aY, jc, jd, aZ, a0, je, a1, jf, jg, N, a2 int64
	var a3, jh, ji, a4, a5, O, a6, jj, jk, jl, jm, jn, z, o, a7, a8 int64
	var a9, jo, jp, ba, bb, jq, jr, js, bc, P, jt, bd, ju, jv, be, Q int64
	var R, jw, jx, jy, jz, bf, bg, bh, jA, jB, jC, jD, p, jE, jF, jG int64
	var jH, q, bi, bj, jI, jJ, jK, jL, jM, jN, bk, bl, jO, bm, jP, S int64
	var T, bn, bo, bp, jQ, jR, bq, jS, jT, br, bs, jU, jV, bt, jW, jX int64
	var bu, bv, jY, jZ, bw, j0, j1, U, j2, t, bx, by, j3, j4, bz, j5 int64
	var j6, bA, bB, bC, bD, j7, j8, j9, ka, kb, kc, kd, ke, kf, kg, kh int64
	var ki, kj, kk, kl, km, bE, bF, bG, bH, kn, ko, kp, kq, bI, bJ, bK int64
	var bL, bM, bN, bO, bP, kr, ks, kt, ku, kv, kw, bQ, bR, kx, V, ky int64
	var kz, kA, kB, kC, kD, kE, kF, kG, kH, bS, bT, W, X, kI, kJ, kK int64
	var kL, kM, kN, A, kO, kP, kQ, kR, kS, kT, bU, kU, kV, kW, kX, bV int64
	var bW, bX, bY, bZ, b0, kY, kZ, k0, k1, k2, k3, b1, k4, k5, b2, b3 int64
	var b4, b5, k6, k7, k8, k9, b6, b7, b8, b9, ca, cb, la, lb, lc, ld int64
	var le, lf, lg, lh, cc, li, lj, cd, lk, ll, ce, cf, cg, ch, lm, ln int64
	var ci, cj, lo, lp, lq, lr, ck, cl, ls, lt, cm, cn, co, cp, B, lu int64
	var lv, lw, lx, ly, lz, lA, lB, lC, lD, lE, lF, cq, cr, C, lG, lH int64
	var lI, lJ, lK, lL, lM, lN, lO, lP, lQ, lR, cs, ct, D, lS, lT, lU int64
	var lV, lW, lX, lY, lZ, l4, l5, l6, l7, cu, cv, cw, l8, r, cx, cy int64
	var l9, ma, mb, mc, cz, cA, md, me, mf, mg, cB, cC, mh, cD, mi, mj int64
	var mk, ml, mm, Y, cE, mn, mo, cF, cG, mp, mq, cH, mr, ms, cI, cJ int64
	var cK, cL, mt, mu, mv, mw, cM, cN, cO, cP, mx, my, mz, mA, mB, mC int64
	var mD, mE, cQ, cR, cS, cT, mF, mG, mH, mI, cU, cV, cW, cX, cY, mJ int64
	var cZ, c0, mK, mL, c1, mM, mN, mO, mP, mQ, mR, mS, mT, mU, c2, c3 int64
	var mV, mW, mX, c4, mY, mZ, m0, m1, m2, m3, m4, m5, m6, m7, m8, m9 int64
	var na, nb, nc, nd, ne, c5, c6, c7, c8, c9, da, nf, ng, nh, ni, nj int64
	var nk, nl, nm, db, dc, dd, de, df, dg, dh, di, nn, no, np, nq, dj int64
	var nr, ns, nt, nu, dk, nv, nw, dl, dm, dn, do, nx, ny, nz, nA, dp int64
	var dq, dr, ds, dt, du, dv, dw, dx, dy, nB, nC, nD, nE, nF, nG, nH int64
	var nI, nJ, nK, nL, nM, nN, nO, nP, nQ, dz, dA, dB, dC, dD, dE, dF int64
	var dG, dH, dI, nR, nS, dJ, dK, dL, dM, nT, nU, nV, nW, nX, nY, nZ int64
	var n0, dN, n1, n2, dO, dP, dQ, dR, n3, n4, n5, n6, dS, dT, dU, dV int64
	var dW, dX, n7, n8, dY, dZ, d0, d1, n9, oa, ob, oc, od, oe, of, og int64
	var oh, oi, d2, d3, d4, d5, d6, d7, oj, ok, d8, d9, ea, eb, ol, om int64
	var on, oo, op, oq, or, os, ot, ou, ec, ed, ee, ef, eg, eh, ov, ow int64
	var ox, oy, ei, oz, oA, oB, oC, ej, oD, oE, ek, el, em, en, oF, oG int64
	var oH, oI, eo, ep, eq, er, es, et, oJ, oK, oL, oM, oN, oO, oP, oQ int64
	var oR, oS, oT, oU, oV, oW, oX, oY, eu, ev, ew, ex, ey, ez, oZ, o0 int64
	var eA, eB, o1, o2, o3, o4, o5, o6, o7, o8 int64
	var o9, pa, pb, eC, eD, pc, pd, eE, eF, pe, pf, pg, ph, pi, pj, Z float64
	var eG, pk, eH, eI, pl, pm, eJ, eK, eL, eM, eN, w, eO, eP, pn, eQ float64
	var eR, aa, eS, ab, eT, ac, eU, po, pp, eV, eW, pq, pr, ps, pt, pu float64
	var eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6 float64
	e7 = m.G0
	a = e7 - 7424
	m.G0 = a
	if 33030144 <= uint32(a+5312) {
		goto z
	}
	e8 = *(*int32)(unsafe.Add(b, _consts[51]))
	if uint32(e8-(a+5312)) < 131073 {
		goto z
	}
	Fn8678(m, a+5312)
	b = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
z:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[177]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[176]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[180]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[179]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[147]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[146]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[149]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[150]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[153]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[158]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[157]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[156]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[159]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[263]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[264]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[206]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[205]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[208]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[207]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[265]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[266]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[212]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[211]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[214]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[213]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[216]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[215]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[275]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[276]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[270]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[269]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[272]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[271]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[277]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[278]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[220]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[221]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[224]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[223]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[230]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[229]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[228]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[227]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[233]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[232]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[236]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[235]))) = c
	E = Fn10114(m, l1, 1)
	b = m.M
	aH = 6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[238]))) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[241]))) = c
	aI = 7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[242]))) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[243]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[244]))) = c
	aJ = 4680770533023809536
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[237]))) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94]))) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+4080)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = c
	Fn9121(m, a+5296, a+4112, a+4096, a+4080)
	b = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, _consts[44]))
	s = E + f
	o9 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[56])))
	*(*float64)(unsafe.Add(b, uint32(s)+8)) = o9
	aK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*uint8)(unsafe.Add(b, uint32(s)+16)) = uint8(aK)
	if uint32(base.I32_wrap_i64(aK)) < 3 {
		goto U
	}
	Fn10056(m, E)
	b = m.M
U:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60]))) = 37
	ad = *(*int32)(unsafe.Add(b, uint32(s)))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[59]))) = base.F64_convert_i32_u(ad)
	ae = f + ad
	aL = int64(*(*uint8)(unsafe.Add(b, uint32(ae)+1120)))
	pa = *(*float64)(unsafe.Add(b, uint32(ae)+1112))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[85]))) = pa
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+4072)) = aL
	iF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(b, uint32(a)+4064)) = iF
	x = a + 4064
	fb = m.G0
	g = fb - 48
	m.G0 = g
	af = *(*int32)(unsafe.Add(b, uint32(x)+8))
	if af == 6 {
		goto V
	}
	if af != 33 {
		goto W
	}
	iG = *(*int64)(unsafe.Add(b, uint32(x)+8))
	*(*int64)(unsafe.Add(b, uint32(g)+24)) = iG
	iH = *(*int64)(unsafe.Add(b, uint32(x)))
	*(*int64)(unsafe.Add(b, uint32(g)+16)) = iH
	Fn8721(m, g+32, g+16)
	b = m.M
	iI = *(*int64)(unsafe.Add(b, uint32(g)+40))
	*(*int64)(unsafe.Add(b, uint32(g)+8)) = iI
	iJ = *(*int64)(unsafe.Add(b, uint32(g)+32))
	*(*int64)(unsafe.Add(b, uint32(g))) = iJ
	Fn8779(m, a+4736, g)
	b = m.M
A:
	m.G0 = g + 48
	aM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[246])))
	if 1 < uint64(aM+-1) {
		goto X
	}
	eC = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[245])))
	eD = float64(0)
	if base.F64_gt(eC, eD)|base.F64_lt(eC, eD) == 1 {
		goto B
	}
C:
	Fn10017(m, 42, 243456)
	b = m.M
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
V:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[246]))) = 2
	fc = *(*int32)(unsafe.Add(b, _consts[44]))
	pb = *(*float64)(unsafe.Add(b, uint32(x)))
	fd = *(*int32)(unsafe.Add(b, uint32(fc+base.I32_trunc_sat_f64_u(pb))))
	fe = int32(*(*uint8)(unsafe.Add(b, uint32(fd)+uint32(_consts[351]))))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[245]))) = base.F64_convert_i32_u(int32(uint32(fe)>>4) & 1)
	goto A
W:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[246]))) = 2
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[245]))) = 0
	goto A
B:
	Fn9120(m, a+5232, 4)
	b = m.M
	iM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = iM
	iN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(b, uint32(a)+4032)) = iN
	Fn10157(m, a+5216, a+4032, 376, 5059104)
	b = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	iO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(b, uint32(a)+4016)) = iO
	iP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(b, uint32(a)+4024)) = iP
	iQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(b, uint32(a)+4000)) = iQ
	iR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(b, uint32(a)+4008)) = iR
	Fn9306(m, a+7408, a+4016, a+4000)
	b = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[248]))) = -2251799813685248
	aN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = aO
	iS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(b, uint32(a)+3968)) = iS
	iT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(b, uint32(a)+3976)) = iT
	*(*int64)(unsafe.Add(b, uint32(a)+3952)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+3960)) = aO
	Fn9895(m, a+5280, a+3984, a+3968, a+3952, 0, a+4728)
	b = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	iU = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3944)) = iU
	iV = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+3936)) = iV
	Fn10157(m, a+5264, a+3936, 127048, 5059176)
	b = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	iW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(b, uint32(a)+3928)) = iW
	iX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(b, uint32(a)+3920)) = iX
	Fn10157(m, a+5248, a+3920, 622128, 5059248)
	b = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	aP = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[176]))) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[177]))) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63]))) = aQ
	iY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62]))) = iY
	aR = aQ & 4294967295
	if aR == 72 {
		goto Y
	}
	iZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(b, uint32(a)+3904)) = iZ
	i0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+3912)) = i0
	Fn9115(m, a+7408, a+3904)
	b = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[177]))) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[176]))) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+3888)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+3896)) = aS
	Fn10116(m, a+3888)
	b = m.M
Y:
	fm = 0
	ag = *(*int32)(unsafe.Add(b, _consts[354]))
	pc = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[62])))
	ah = base.I32_trunc_sat_f64_u(pc)
	F = f + ah
	aU = aR
	h = fm
Z:
	if base.I32_wrap_i64(aU) != 72 {
		goto aa
	}
	ai = *(*int32)(unsafe.Add(b, uint32(F)))
	if ai <= h {
		goto d
	}
	if uint32(ai) <= uint32(h) {
		goto e
	}
	fn = *(*int32)(unsafe.Add(b, uint32(F)+8))
	if uint32(fn) <= uint32(h) {
		goto e
	}
	fo = *(*int32)(unsafe.Add(b, uint32(F)+4))
	l = *(*int64)(unsafe.Add(b, uint32(f+fo+h<<3)))
	if l == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(l) {
		goto ab
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353]))) = l
f:
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[147]))) = a0
	je = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[146]))) = je
	if base.I32_wrap_i64(a0) != 0 {
		goto ac
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[250]))) = base.F64_convert_i32_u(ah)
	a1 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[247]))) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+3784)) = a1
	jf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[250])))
	*(*int64)(unsafe.Add(b, uint32(a)+3776)) = jf
	Fn9424(m, a+5184, a+3776, h)
	b = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
ac:
	y = h + 1
g:
	jg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[179]))) = jg
	N = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[146]))) = N
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[147]))) = N
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[180]))) = a2
	u = base.I32_wrap_i64(a2)
	if uint32(u+-80) < 12 {
		a7 = N
		goto D
	}
	pf = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[179])))
	a3 = 0
	if u == 72 {
		z = a3
		goto h
	}
	if u == 195 {
		z = a3
		goto h
	}
	jh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(b, uint32(a)+3760)) = jh
	ji = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(b, uint32(a)+3768)) = ji
	Fn9115(m, a+7408, a+3760)
	b = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[147]))) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[146]))) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+3744)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+3752)) = a4
	Fn10116(m, a+3744)
	b = m.M
	pg = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[146])))
	aj = base.I32_trunc_sat_f64_u(pg)
	O = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[147])))
	a6 = O & 4294967295
	if a6 != 0 {
		goto ad
	}
	if aj == 0 {
		z = O
		goto h
	}
ad:
	jj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(b, uint32(a)+3712)) = jj
	jk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = jk
	Fn8912(m, a+7408, a+3712)
	b = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	jl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(b, uint32(a)+3696)) = jl
	jm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = jm
	Fn9207(m, a+7408, a+3696)
	b = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	jn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	ph = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	I = base.B2i32(a6 == 0) | base.B2i32(aj != 0)
	Q = jn
	Z = ph
	R = O
E:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[149]))) = Q
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[148]))) = Z
	if R != 0 {
		goto ae
	}
	if I == 0 {
		goto af
	}
ae:
	Fn10117(m)
	b = m.M
	jw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(b, uint32(a)+3616)) = jw
	jx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(b, uint32(a)+3624)) = jx
	Fn9116(m, a+7408, a+3616)
	b = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
af:
	jy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(b, uint32(a)+3600)) = jy
	jz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = jz
	Fn10157(m, a+7408, a+3600, 622176, 5059320)
	b = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	bf = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152]))) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[153]))) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151]))) = bg
	eG = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[150]))) = eG
	bh = bg & 4294967295
	if bh == 72 {
		goto ag
	}
	jA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = jA
	jB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(b, uint32(a)+3584)) = jB
	Fn9115(m, a+5136, a+3584)
	b = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	jC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = jC
	jD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = jD
	Fn10116(m, a+3568)
	b = m.M
ag:
	al = base.I32_trunc_sat_f64_u(eG)
	J = f + al
	d = 0
b:
	if bh != 72 {
		goto ah
	}
	am = *(*int32)(unsafe.Add(b, uint32(J)))
	if am <= d {
		goto i
	}
	if uint32(am) <= uint32(d) {
		goto j
	}
	fK = *(*int32)(unsafe.Add(b, uint32(J)+8))
	if uint32(fK) <= uint32(d) {
		goto j
	}
	fL = *(*int32)(unsafe.Add(b, uint32(J)+4))
	p = *(*int64)(unsafe.Add(b, uint32(f+fL+d<<3)))
	if p == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(p) {
		goto ai
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353]))) = p
k:
	bl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[156]))) = bl
	jO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[159]))) = jO
	if base.I32_wrap_i64(bl) != 0 {
		goto aj
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[260]))) = base.F64_convert_i32_u(al)
	bm = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[257]))) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = bm
	jP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = jP
	Fn9424(m, a+5104, a+3504, d)
	b = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
aj:
	e = d + 1
l:
	S = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[158]))) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[157]))) = T
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[264]))) = T
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[263]))) = S
	*(*int64)(unsafe.Add(b, uint32(a)+3488)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = S
	Fn10157(m, a+7408, a+3488, 3152, 5059392)
	b = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[156]))) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[159]))) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+3472)) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+3480)) = bn
	Fn10157(m, a+5072, a+3472, 139696, 5059464)
	b = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[206])))
	if v|128 != 195 {
		d = e
		goto b
	}
	pm = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[205])))
	i = f + base.I32_trunc_sat_f64_u(pm)
	fV = *(*int32)(unsafe.Add(b, uint32(i)))
	switch fV + -9 {
	case 0:
		goto ak
	case 1:
		goto al
	default:
		d = e
		goto b
	case 5:
		goto am
	case 9:
		goto an
	}
X:
	if aM == 0 {
		goto C
	}
	iK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[246])))
	*(*int64)(unsafe.Add(b, uint32(a)+4056)) = iK
	iL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[245])))
	*(*int64)(unsafe.Add(b, uint32(a)+4048)) = iL
	ff = Fn10003(m, a+4048)
	b = m.M
	if ff == 0 {
		goto C
	}
	goto B
e:
	aZ = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352]))) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353]))) = aZ
	goto f
d:
	i7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[177])))
	if i7 != 0 {
		goto ao
	}
	pe = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[176])))
	if base.I32_trunc_sat_f64_u(pe) == 0 {
		goto ap
	}
ao:
	Fn10117(m)
	b = m.M
	i8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(b, uint32(a)+3840)) = i8
	i9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(b, uint32(a)+3848)) = i9
	Fn9116(m, a+7408, a+3840)
	b = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
ap:
	ja = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+3824)) = ja
	jb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = jb
	Fn10157(m, a+7408, a+3824, 631168, 5071272)
	b = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60]))) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59]))) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+3808)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = aX
	jc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+3792)) = jc
	jd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = jd
	Fn9881(m, l0, a+3808, a+3792)
	b = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	m.G0 = a + 7424
	return
aa:
	i1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(b, uint32(a)+3872)) = i1
	i2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(b, uint32(a)+3880)) = i2
	Fn9207(m, a+7408, a+3872)
	b = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	i3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[147]))) = i3
	i4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[146]))) = i4
	pd = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[176])))
	G = f + base.I32_trunc_sat_f64_u(pd)
	fq = *(*int32)(unsafe.Add(b, uint32(G)))
	if uint32(fq) < 3 {
		goto m
	}
	fr = *(*int32)(unsafe.Add(b, uint32(G)+8))
	if uint32(fr) <= 2 {
		goto m
	}
	fs = *(*int32)(unsafe.Add(b, uint32(G)+4))
	n = *(*int64)(unsafe.Add(b, uint32(f+fs)+16))
	if n == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(n) {
		goto aq
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[249]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[252]))) = n
n:
	aW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[249])))
	if 1 < uint64(aW+-1) {
		goto ar
	}
	eE = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[252])))
	eF = float64(0)
	if base.F64_gt(eE, eF)|base.F64_lt(eE, eF) != 1 {
		y = h
		goto g
	}
	goto d
ab:
	if l&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[353]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352]))) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[353]))) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto f
m:
	aV = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[249]))) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[252]))) = aV
	goto n
aq:
	if n&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[249]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[252]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[249]))) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[252]))) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto n
ar:
	if aW == 0 {
		y = h
		goto g
	}
	i5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(b, uint32(a)+3864)) = i5
	i6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[252])))
	*(*int64)(unsafe.Add(b, uint32(a)+3856)) = i6
	ft = Fn10003(m, a+3856)
	b = m.M
	if ft == 0 {
		y = h
		goto g
	}
	goto d
c:
	P = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151]))) = P
	jt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[150]))) = jt
	if base.I32_wrap_i64(P) != 0 {
		be = P
		goto as
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[254]))) = base.F64_convert_i32_u(ak)
	bd = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[251]))) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = bd
	ju = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[254])))
	*(*int64)(unsafe.Add(b, uint32(a)+3728)) = ju
	Fn9424(m, a+5152, a+3728, 1)
	b = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	jv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151])))
	be = jv
as:
	pj = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[150])))
	I = 0
	Q = be
	Z = pj
	R = z
	goto E
o:
	bc = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352]))) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353]))) = bc
	goto c
D:
	if u&-129 != 67 {
		goto at
	}
	a8 = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[256]))) = a8
	a9 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[253]))) = a9
	jo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(b, uint32(a)+3648)) = jo
	jp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = jp
	*(*int64)(unsafe.Add(b, uint32(a)+3632)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+3640)) = a9
	Fn9060(m, a+7408, a+3648, a+3632)
	b = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
au:
	js = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	pi = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	I = 0
	Q = js
	Z = pi
	R = a7
	goto E
h:
	if u != 72 {
		a7 = z
		goto D
	}
	ak = base.I32_trunc_sat_f64_u(pf)
	H = f + ak
	fB = *(*int32)(unsafe.Add(b, uint32(H)))
	if uint32(fB) < 2 {
		goto o
	}
	fC = *(*int32)(unsafe.Add(b, uint32(H)+8))
	if uint32(fC) <= 1 {
		goto o
	}
	fD = *(*int32)(unsafe.Add(b, uint32(H)+4))
	o = *(*int64)(unsafe.Add(b, uint32(f+fD)+8))
	if o == 0 {
		goto o
	}
	if !(18444492273895866367 < uint64(o)) {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352]))) = 1
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353]))) = o
		goto c
	}
	if o&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[353]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352]))) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[353]))) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto c
at:
	ba = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[258]))) = ba
	bb = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[255]))) = bb
	jq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(b, uint32(a)+3680)) = jq
	jr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = jr
	*(*int64)(unsafe.Add(b, uint32(a)+3664)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = bb
	Fn9878(m, a+7408, a+3680, a+3664)
	b = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	goto au
j:
	bk = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352]))) = bk
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353]))) = bk
	goto k
i:
	jK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[153])))
	if jK != 0 {
		goto av
	}
	pl = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[152])))
	if base.I32_trunc_sat_f64_u(pl) == 0 {
		goto aw
	}
av:
	Fn10117(m)
	b = m.M
	jL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(b, uint32(a)+3520)) = jL
	jM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(b, uint32(a)+3528)) = jM
	Fn9116(m, a+7408, a+3520)
	b = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
aw:
	jN = int64(*(*uint32)(unsafe.Add(b, uint32(a)+uint32(_consts[63]))))
	aU = jN
	h = y
	goto Z
ah:
	jE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(b, uint32(a)+3552)) = jE
	jF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = jF
	Fn9207(m, a+7408, a+3552)
	b = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	jG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[156]))) = jG
	jH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[159]))) = jH
	pk = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[152])))
	K = f + base.I32_trunc_sat_f64_u(pk)
	fN = *(*int32)(unsafe.Add(b, uint32(K)))
	if uint32(fN) < 3 {
		goto p
	}
	fO = *(*int32)(unsafe.Add(b, uint32(K)+8))
	if uint32(fO) <= 2 {
		goto p
	}
	fP = *(*int32)(unsafe.Add(b, uint32(K)+4))
	q = *(*int64)(unsafe.Add(b, uint32(f+fP)+16))
	if q == 0 {
		goto p
	}
	if 18444492273895866367 < uint64(q) {
		goto ax
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[259]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[287]))) = q
q:
	bj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[259])))
	if 1 < uint64(bj+-1) {
		goto ay
	}
	eH = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[287])))
	eI = float64(0)
	if base.F64_gt(eH, eI)|base.F64_lt(eH, eI) != 1 {
		e = d
		goto l
	}
	goto i
ai:
	if p&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[353]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352]))) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[353]))) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto k
p:
	bi = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[259]))) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[287]))) = bi
	goto q
ax:
	if q&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[259]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[287]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto q
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[259]))) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[287]))) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto q
ay:
	if bj == 0 {
		e = d
		goto l
	}
	jI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(b, uint32(a)+3544)) = jI
	jJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[287])))
	*(*int64)(unsafe.Add(b, uint32(a)+3536)) = jJ
	fQ = Fn10003(m, a+3536)
	b = m.M
	if fQ == 0 {
		e = d
		goto l
	}
	goto i
F:
	ei = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[208])))
	if 1 < uint64(ei+-1) {
		goto az
	}
	e3 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[207])))
	e4 = float64(0)
	if base.F64_gt(e3, e4)|base.F64_lt(e3, e4) != 1 {
		d = e
		goto b
	}
aA:
	oB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = oB
	oC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = oC
	Fn8778(m, a+4488, a+320)
	b = m.M
	ej = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	if 1 < uint64(ej+-1) {
		goto aB
	}
	e5 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[302])))
	e6 = float64(0)
	if base.F64_gt(e5, e6)|base.F64_lt(e5, e6) == 1 {
		goto r
	}
G:
	oX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = oX
	oY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = oY
	Fn10157(m, a+7408, a+112, 594632, 5060472)
	b = m.M
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	eu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[212]))) = eu
	ev = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[211]))) = ev
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = ev
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = eu
	Fn10157(m, a+7408, a+96, 183536, 5060544)
	b = m.M
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	ew = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[214]))) = ew
	ex = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[213]))) = ex
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ex
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = ew
	Fn10157(m, a+7408, a+80, 111736, 5060616)
	b = m.M
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	ey = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[216]))) = ey
	ez = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[215]))) = ez
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[276]))) = ez
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[275]))) = ey
	oZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = oZ
	o0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = o0
	Fn10157(m, a+7408, a+64, 3152, 5060688)
	b = m.M
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	eA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[270]))) = eA
	eB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[269]))) = eB
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = eB
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = eA
	Fn10157(m, a+4944, a+48, 594416, 5060760)
	b = m.M
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	o1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = o1
	o2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = o2
	o3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = o3
	o4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[216])))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = o4
	o5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[271])))
	*(*int64)(unsafe.Add(b, uint32(a))) = o5
	o6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[272])))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = o6
	Fn8759(m, a+7408, a+32, a+16, a)
	b = m.M
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	o7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[265]))) = o7
	o8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[266]))) = o8
	d = e
	goto b
s:
	or = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = or
	os = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = os
	Fn10157(m, a+5040, a+432, 3152, 5059824)
	b = m.M
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	ot = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[266])))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = ot
	ou = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[265])))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = ou
	Fn10157(m, a+7408, a+416, 594416, 5059896)
	b = m.M
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	ec = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[212]))) = ec
	ed = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[211]))) = ed
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = ed
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = ec
	Fn10157(m, a+7408, a+400, 183536, 5059968)
	b = m.M
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	ee = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[214]))) = ee
	ef = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[213]))) = ef
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = ef
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = ee
	Fn10157(m, a+7408, a+384, 111736, 5060040)
	b = m.M
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	eg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[216]))) = eg
	eh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[215]))) = eh
	ov = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = ov
	ow = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = ow
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = eh
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = eg
	Fn8758(m, a+7408, a+368, a+352)
	b = m.M
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	ox = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[208]))) = ox
	oy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[207]))) = oy
	goto F
H:
	dj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[208])))
	if 1 < uint64(dj+-1) {
		goto aC
	}
	eX = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[207])))
	eY = float64(0)
	if base.F64_gt(eX, eY)|base.F64_lt(eX, eY) != 1 {
		d = e
		goto b
	}
aD:
	nt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = nt
	nu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = nu
	Fn8778(m, a+4424, a+1376)
	b = m.M
	dk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[311])))
	if 1 < uint64(dk+-1) {
		goto aE
	}
	eZ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[310])))
	e0 = float64(0)
	if base.F64_gt(eZ, e0)|base.F64_lt(eZ, e0) == 1 {
		goto I
	}
J:
	nP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = nP
	nQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = nQ
	Fn10157(m, a+7408, a+1136, 3152, 5061912)
	b = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	dz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[212]))) = dz
	dA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[211]))) = dA
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = dA
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = dz
	Fn10157(m, a+7408, a+1120, 594632, 5061984)
	b = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	dB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[214]))) = dB
	dC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[213]))) = dC
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = dC
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = dB
	Fn10157(m, a+7408, a+1104, 594416, 5062056)
	b = m.M
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	dD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[216]))) = dD
	dE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[215]))) = dE
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = dE
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = dD
	Fn10157(m, a+7408, a+1088, 183536, 5062128)
	b = m.M
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	dF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[275]))) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[276]))) = dG
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = dG
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = dF
	Fn10157(m, a+7408, a+1072, 111736, 5062200)
	b = m.M
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	dH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[270]))) = dH
	dI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[269]))) = dI
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[271]))) = dI
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[272]))) = dH
	nR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = nR
	nS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = nS
	Fn10157(m, a+7408, a+1056, 3152, 5062272)
	b = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[277]))) = dJ
	dK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[278]))) = dK
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = dK
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = dJ
	Fn10157(m, a+7408, a+1040, 3152, 5062344)
	b = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	dL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218]))) = dL
	dM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217]))) = dM
	nT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = nT
	nU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = nU
	nV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = nV
	nW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[270])))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = nW
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = dM
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = dL
	Fn8759(m, a+7408, a+1024, a+1008, a+992)
	b = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	nX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[265]))) = nX
	nY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[266]))) = nY
aF:
	nZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = nZ
	n0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = n0
	Fn8778(m, a+4392, a+976)
	b = m.M
	dN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[106])))
	if 1 < uint64(dN+-1) {
		goto aG
	}
	e1 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	e2 = float64(0)
	if base.F64_gt(e1, e2)|base.F64_lt(e1, e2) == 1 {
		goto K
	}
L:
	oh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = oh
	oi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = oi
	Fn10157(m, a+7408, a+768, 594632, 5062776)
	b = m.M
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[212]))) = d2
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[211]))) = d3
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = d3
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = d2
	Fn10157(m, a+7408, a+752, 183536, 5062848)
	b = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[214]))) = d4
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[213]))) = d5
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = d5
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = d4
	Fn10157(m, a+7408, a+736, 111736, 5062920)
	b = m.M
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[216]))) = d6
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[215]))) = d7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[276]))) = d7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[275]))) = d6
	oj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = oj
	ok = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = ok
	Fn10157(m, a+7408, a+720, 3152, 5062992)
	b = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[270]))) = d8
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[269]))) = d9
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = d9
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = d8
	Fn10157(m, a+7408, a+704, 3152, 5063064)
	b = m.M
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	ea = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[272]))) = ea
	eb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[271]))) = eb
	ol = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = ol
	om = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = om
	on = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = on
	oo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[216])))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = oo
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = eb
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = ea
	Fn8759(m, a+7408, a+688, a+672, a+656)
	b = m.M
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	op = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[265]))) = op
	oq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[266]))) = oq
	d = e
	goto b
t:
	nl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = nl
	nm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = nm
	Fn10157(m, a+7408, a+1488, 3152, 5061120)
	b = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[265]))) = db
	dc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[266]))) = dc
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = dc
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = db
	Fn10157(m, a+7408, a+1472, 3152, 5061192)
	b = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	dd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[212]))) = dd
	de = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[211]))) = de
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = de
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = dd
	Fn10157(m, a+7408, a+1456, 183536, 5061264)
	b = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	df = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[214]))) = df
	dg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[213]))) = dg
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = dg
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = df
	Fn10157(m, a+7408, a+1440, 111736, 5061336)
	b = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	dh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[216]))) = dh
	di = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[215]))) = di
	nn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = nn
	no = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = no
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = di
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = dh
	Fn8758(m, a+7408, a+1424, a+1408)
	b = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	np = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[208]))) = np
	nq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[207]))) = nq
	goto H
u:
	nd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = nd
	ne = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = ne
	Fn10157(m, a+7408, a+2896, 594632, 5069040)
	b = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[275]))) = c5
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[276]))) = c6
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = c6
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = c5
	Fn10157(m, a+7408, a+2880, 183536, 5069112)
	b = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[270]))) = c7
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[269]))) = c8
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = c8
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = c7
	Fn10157(m, a+7408, a+2864, 111736, 5069184)
	b = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[272]))) = c9
	da = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[271]))) = da
	nf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = nf
	ng = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = ng
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = da
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = c9
	nh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = nh
	ni = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = ni
	Fn8759(m, a+7408, a+2848, a+2832, a+2816)
	b = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	nj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[216]))) = nj
	nk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[215]))) = nk
	d = e
	goto b
M:
	lk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = lk
	ll = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = ll
	Fn10157(m, a+7408, a+2768, 3152, 5069256)
	b = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[208]))) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[207]))) = cf
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = cf
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = ce
	Fn10157(m, a+7408, a+2752, 139696, 5069328)
	b = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[265]))) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[266]))) = ch
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = ch
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = cg
	gM = Fn10129(m, a+2736, 599464, 10)
	b = m.M
	if gM == 0 {
		goto aH
	}
	lm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = lm
	ln = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = ln
	Fn10157(m, a+7408, a+2720, 3152, 5069400)
	b = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[214]))) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[213]))) = cj
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = cj
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = ci
	Fn10157(m, a+7408, a+2704, 599480, 5069472)
	b = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	lo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[216]))) = lo
	lp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[215]))) = lp
aI:
	cm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[216])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[212]))) = cm
	cn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[211]))) = cn
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = cn
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = cm
	Fn10157(m, a+7408, a+2656, 183536, 5069688)
	b = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[208]))) = co
	cp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[207]))) = cp
	B = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[355]))) = B
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[356]))) = B
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = cp
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = co
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[357]))) = B
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[358]))) = B
	Fn10157(m, a+7408, a+2640, 97528, 4828848)
	b = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	lu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = lu
	lv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = lv
	Fn10157(m, a+7392, a+2624, 139696, 4828920)
	b = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	lw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[359])))
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = lw
	lx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[360])))
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = lx
	av = Fn10129(m, a+2608, 135696, 8)
	b = m.M
	if av != 0 {
		goto aJ
	}
	aa = base.F64_convert_i32_u(av)
aK:
	eS = float64(0)
	if base.F64_gt(aa, eS)|base.F64_lt(aa, eS) != 0 {
		goto N
	}
	lE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = lE
	lF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = lF
	Fn10157(m, a+7408, a+2544, 183536, 5070048)
	b = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[265]))) = cq
	cr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[266]))) = cr
	C = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[355]))) = C
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[356]))) = C
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = cr
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = cq
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[357]))) = C
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[358]))) = C
	Fn10157(m, a+7408, a+2528, 97528, 5069760)
	b = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	lG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = lG
	lH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = lH
	Fn10157(m, a+7392, a+2512, 139696, 5069832)
	b = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	lI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[359])))
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = lI
	lJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[360])))
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = lJ
	aw = Fn10129(m, a+2496, 135696, 8)
	b = m.M
	if aw != 0 {
		goto aL
	}
	ab = base.F64_convert_i32_u(aw)
aM:
	eT = float64(0)
	if base.F64_gt(ab, eT)|base.F64_lt(ab, eT) != 0 {
		goto N
	}
	lQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = lQ
	lR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = lR
	Fn10157(m, a+7408, a+2432, 183536, 5070408)
	b = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[265]))) = cs
	ct = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[266]))) = ct
	D = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[355]))) = D
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[356]))) = D
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = ct
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = cs
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[357]))) = D
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[358]))) = D
	Fn10157(m, a+7408, a+2416, 97528, 5070120)
	b = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	lS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = lS
	lT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = lT
	Fn10157(m, a+7392, a+2400, 139696, 5070192)
	b = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	lU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[359])))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = lU
	lV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[360])))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = lV
	ax = Fn10129(m, a+2384, 135696, 8)
	b = m.M
	if ax != 0 {
		goto aN
	}
	ac = base.F64_convert_i32_u(ax)
aO:
	eU = float64(0)
	if base.F64_gt(ac, eU)|base.F64_lt(ac, eU) != 1 {
		d = e
		goto b
	}
N:
	l6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = l6
	l7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = l7
	Fn10157(m, a+7408, a+2320, 3152, 5070480)
	b = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[265]))) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[266]))) = cv
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = cv
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = cu
	Fn10157(m, a+7408, a+2304, 459608, 5070552)
	b = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[212]))) = cw
	l8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[211]))) = l8
	ay = base.I32_wrap_i64(cw)
	if ay != 72 {
		goto aP
	}
	po = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[211])))
	az = base.I32_trunc_sat_f64_u(po)
	L = f + az
	hb = *(*int32)(unsafe.Add(b, uint32(L)))
	if hb == 0 {
		goto v
	}
	hc = *(*int32)(unsafe.Add(b, uint32(L)+8))
	if hc == 0 {
		goto v
	}
	hd = *(*int32)(unsafe.Add(b, uint32(L)+4))
	r = *(*int64)(unsafe.Add(b, uint32(f+hd)))
	if r == 0 {
		goto v
	}
	if 18444492273895866367 < uint64(r) {
		goto aQ
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353]))) = r
w:
	cC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[216]))) = cC
	mh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[215]))) = mh
	if base.I32_wrap_i64(cC) != 0 {
		goto aR
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[344]))) = base.F64_convert_i32_u(az)
	cD = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[345]))) = cD
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = cD
	mi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[344])))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = mi
	Fn9424(m, a+7408, a+2224, 0)
	b = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	mj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[216]))) = mj
	mk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[215]))) = mk
aR:
	ml = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[216])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[214]))) = ml
	mm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[213]))) = mm
O:
	Y = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[214])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[230]))) = Y
	cE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[213])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[229]))) = cE
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[266]))) = cE
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[265]))) = Y
	if base.I32_wrap_i64(Y) != 0 {
		goto aS
	}
	pp = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[266])))
	if base.I32_trunc_sat_f64_u(pp) == 0 {
		d = e
		goto b
	}
aS:
	mn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[213])))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = mn
	mo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[214])))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = mo
	Fn10157(m, a+7408, a+2208, 139696, 5070624)
	b = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[212]))) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[211]))) = cG
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = cG
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = cF
	hi = Fn10129(m, a+2192, 102208, 10)
	b = m.M
	if hi == 0 {
		d = e
		goto b
	}
	mp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = mp
	mq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = mq
	Fn8778(m, a+4176, a+2176)
	b = m.M
	cH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[87])))
	if 1 < uint64(cH+-1) {
		goto aT
	}
	eV = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[86])))
	eW = float64(0)
	if base.F64_gt(eV, eW)|base.F64_lt(eV, eW) == 1 {
		goto P
	}
Q:
	mD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[213])))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = mD
	mE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[214])))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = mE
	Fn10157(m, a+7408, a+2032, 183536, 5070840)
	b = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[214]))) = cQ
	cR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[213]))) = cR
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = cR
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = cQ
	Fn10157(m, a+7408, a+2016, 111736, 5070912)
	b = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[216]))) = cS
	cT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[215]))) = cT
	mF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = mF
	mG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = mG
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = cT
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = cS
	Fn8757(m, a+7408, a+2000, a+1984)
	b = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	mH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[212]))) = mH
	mI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[211]))) = mI
aU:
	hr = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[212])))
	if hr != 0 {
		goto aV
	}
	pq = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[211])))
	if base.I32_trunc_sat_f64_u(pq) == 0 {
		d = e
		goto b
	}
aV:
	cU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[214]))) = cU
	cV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[213]))) = cV
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = cV
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = cU
	Fn10157(m, a+7408, a+1968, 593312, 5070984)
	b = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[216]))) = cW
	cX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[215]))) = cX
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[275]))) = cW
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[276]))) = cX
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[270]))) = 37
	aA = *(*int32)(unsafe.Add(b, uint32(s)))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[269]))) = base.F64_convert_i32_u(aA)
	aB = f + aA
	cY = int64(*(*uint8)(unsafe.Add(b, uint32(aB)+1104)))
	pr = *(*float64)(unsafe.Add(b, uint32(aB)+1096))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[271]))) = pr
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[272]))) = cY
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = cY
	mJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[271])))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = mJ
	Fn10157(m, a+7408, a+1952, 465008, 5071056)
	b = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[277]))) = cZ
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[278]))) = c0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217]))) = c0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218]))) = cZ
	aC = 4
	Fn9120(m, a+7408, aC)
	b = m.M
	mK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219]))) = mK
	mL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[220]))) = mL
	ps = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[219])))
	k = f + base.I32_trunc_sat_f64_u(ps)
	*(*int32)(unsafe.Add(b, uint32(k)+16)) = 130270147
	*(*int64)(unsafe.Add(b, uint32(k)+32)) = 4694010989484441600
	*(*int64)(unsafe.Add(b, uint32(k)+24)) = 4694010783326011392
	*(*int64)(unsafe.Add(b, uint32(k)+40)) = 4694011745398685696
	*(*int64)(unsafe.Add(b, uint32(k)+48)) = 0
	*(*uint16)(unsafe.Add(b, uint32(k))) = uint16(aC)
	aD = *(*int32)(unsafe.Add(b, uint32(f)+uint32(_consts[361])))
	if aD != 0 {
		goto aW
	}
	hu = Fn10115(m, 671688)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[90]))) = base.F64_convert_i32_u(hu)
	c1 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91]))) = c1
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = c1
	mM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = mM
	mN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = mN
	mO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = mO
	Fn9394(m, a+7408, a+1936, 2427648, a+1920)
	b = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
aX:
	mP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[278])))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = mP
	mQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[277])))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = mQ
	mR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[271])))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = mR
	mS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[272])))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = mS
	mT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = mT
	mU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = mU
	Fn9870(m, a+7408, a+1904, a+1888, a+1872)
	b = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222]))) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[221]))) = c3
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = c3
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = c2
	Fn10157(m, a+4832, a+1856, 593496, 5071128)
	b = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	mV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = mV
	mW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = mW
	Fn10157(m, a+7408, a+1840, 128032, 5071200)
	b = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	pt = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	mX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	aE = 3
	Fn9120(m, a+4816, aE)
	b = m.M
	pu = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[232])))
	j = f + base.I32_trunc_sat_f64_u(pu)
	*(*uint8)(unsafe.Add(b, uint32(j)+17)) = uint8(mX)
	aF = 195
	*(*uint8)(unsafe.Add(b, uint32(j)+16)) = uint8(aF)
	*(*uint8)(unsafe.Add(b, uint32(j)+18)) = uint8(aF)
	*(*int64)(unsafe.Add(b, uint32(j)+24)) = 4688354277037441024
	*(*float64)(unsafe.Add(b, uint32(j)+32)) = pt
	*(*int64)(unsafe.Add(b, uint32(j)+40)) = 4694017380395778048
	*(*uint16)(unsafe.Add(b, uint32(j))) = uint16(aE)
	aG = *(*int32)(unsafe.Add(b, uint32(f)+uint32(_consts[362])))
	if aG != 0 {
		goto aY
	}
	hz = Fn10115(m, 671792)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = base.F64_convert_i32_u(hz)
	c4 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93]))) = c4
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = c4
	mY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = mY
	mZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[233])))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = mZ
	m0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = m0
	Fn9394(m, a+7408, a+1824, 2427720, a+1808)
	b = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
aZ:
	m1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[228])))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = m1
	m2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[227])))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = m2
	m3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = m3
	m4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = m4
	m5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = m5
	m6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[233])))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = m6
	Fn9870(m, a+4800, a+1792, a+1776, a+1760)
	b = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	m7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[276])))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = m7
	m8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[275])))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = m8
	m9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[213])))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = m9
	na = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[214])))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = na
	nb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[235])))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = nb
	nc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[236])))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = nc
	Fn9870(m, a+7408, a+1744, a+1728, a+1712)
	b = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	d = e
	goto b
a0:
	cc = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[283]))) = cc
	li = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[205])))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = li
	lj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = lj
	cd = 4693396568642945024
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[297]))) = cd
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = cd
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = cc
	gJ = Fn10130(m, a+2800, a+2784)
	b = m.M
	if gJ == 0 {
		d = e
		goto b
	}
	goto M
x:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[334]))) = V
	ky = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = ky
	kz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[350])))
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = kz
	kA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[332])))
	*(*int64)(unsafe.Add(b, uint32(a)+3360)) = kA
	kB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = kB
	kC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[333])))
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = kC
	kD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[331])))
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = kD
	Fn9927(m, a+4344, 2, ag+7352, a+3376, f6, a+3360, a+3344, 1, a+4288)
	b = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	kE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = kE
	kF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = kF
	kG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(b, uint32(a)+3312)) = kG
	kH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+3320)) = kH
	Fn9212(m, a+7408, a+3328, a+3312)
	b = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[265]))) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[266]))) = eN
	gr = Fn10113(m, ag+8424, E)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[212]))) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[211]))) = base.F64_convert_i32_u(gr)
	gs = *(*int32)(unsafe.Add(b, uint32(at)+12))
	if gs == 0 {
		goto a1
	}
	bS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[265])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[216]))) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[266])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[215]))) = bT
	*(*int64)(unsafe.Add(b, uint32(a)+3296)) = bT
	*(*int64)(unsafe.Add(b, uint32(a)+3304)) = bS
	Fn10157(m, a+7408, a+3296, 266656, 5063424)
	b = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[275]))) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[276]))) = X
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[269]))) = X
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[270]))) = W
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = W
	kI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[266])))
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = kI
	kJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[265])))
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = kJ
	kK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = kK
	kL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = kL
	Fn9870(m, a+7408, a+3280, a+3264, a+3248)
	b = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	kM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[214]))) = kM
	kN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[213]))) = kN
a2:
	bU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[214])))
	if 1 < uint64(bU+-1) {
		goto a3
	}
	eO = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[213])))
	eP = float64(0)
	if base.F64_gt(eO, eP)|base.F64_lt(eO, eP) != 1 {
		d = e
		goto b
	}
a4:
	kW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = kW
	kX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = kX
	Fn10157(m, a+7408, a+3168, 3152, 5068608)
	b = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[216]))) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[215]))) = bW
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = bW
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = bV
	Fn10157(m, a+7408, a+3152, 597000, 5068680)
	b = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[275]))) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[276]))) = bY
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = bY
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = bX
	Fn10157(m, a+7408, a+3136, 596928, 5068752)
	b = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[270]))) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[269]))) = b0
	gA = *(*int32)(unsafe.Add(b, uint32(s)))
	kY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = kY
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = bZ
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = b0
	kZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = kZ
	k0 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = k0
	k1 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = k1
	Fn5817(m, a+4864, gA, a+3120, a+3104, a+3088)
	b = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	gC = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[224])))
	if gC != 7 {
		goto a5
	}
	pn = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[223])))
	if base.I32_trunc_sat_f64_u(pn) == 0 {
		d = e
		goto b
	}
a5:
	k2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = k2
	k3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = k3
	Fn8778(m, a+4256, a+3072)
	b = m.M
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	if 1 < uint64(b1+-1) {
		goto a6
	}
	eQ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[337])))
	eR = float64(0)
	if base.F64_gt(eQ, eR)|base.F64_lt(eQ, eR) == 1 {
		goto R
	}
	goto u
y:
	V = U<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(w)) | -2251799813685248
	goto x
a7:
	if base.F64_ge(w, float64(0)) == 0 {
		goto a8
	}
	if base.F64_lt(w, float64(4.294967296e+09)) != 0 {
		goto y
	}
a8:
	kx = Fn9997(m, w)
	b = m.M
	V = kx
	goto x
a9:
	bQ = base.I64_reinterpret_f64(w)
	if 18444492273895866367 < uint64(bQ) {
		goto ba
	}
	bR = bQ
bb:
	V = bR
	goto x
S:
	bE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[265]))) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[266]))) = bF
	bG = 4686342583075471360
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[312]))) = bG
	bH = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[305]))) = bH
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = bF
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = bE
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = bG
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = bH
	Fn9303(m, a+7408, a+1632, a+1616, -1535856657)
	b = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	kn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[212]))) = kn
	ko = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[211]))) = ko
	kp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = kp
	kq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = kq
	Fn10157(m, a+7408, a+1600, 3152, 5060832)
	b = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[214]))) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[213]))) = bJ
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = bJ
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = bI
	Fn10157(m, a+7408, a+1584, 3152, 5060904)
	b = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[216]))) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[215]))) = bL
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = bL
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = bK
	Fn10157(m, a+7408, a+1568, 183536, 5060976)
	b = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[275]))) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[276]))) = bN
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = bN
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = bM
	Fn10157(m, a+7408, a+1552, 111736, 5061048)
	b = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[270]))) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[269]))) = bP
	kr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = kr
	ks = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = ks
	kt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = kt
	ku = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = ku
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = bP
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = bO
	Fn9870(m, a+7408, a+1536, a+1520, a+1504)
	b = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	kv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[208]))) = kv
	kw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[207]))) = kw
	goto H
bc:
	if bu == 0 {
		goto t
	}
	kl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[303])))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = kl
	km = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[306])))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = km
	gh = Fn10003(m, a+1648)
	b = m.M
	if gh == 0 {
		goto t
	}
	goto S
T:
	bA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[265]))) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[266]))) = bB
	bC = 4686342583075471360
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[300]))) = bC
	bD = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[314]))) = bD
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = bB
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = bA
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = bC
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = bD
	Fn9303(m, a+5024, a+576, a+560, -1535856657)
	b = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	j7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = j7
	j8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = j8
	Fn10157(m, a+5008, a+544, 3152, 5059536)
	b = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	j9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[214])))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = j9
	ka = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[213])))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = ka
	Fn10157(m, a+4992, a+528, 594416, 5059608)
	b = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	kb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[216])))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = kb
	kc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = kc
	Fn10157(m, a+4976, a+512, 183536, 5059680)
	b = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	kd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[275])))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = kd
	ke = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[276])))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = ke
	Fn10157(m, a+4960, a+496, 111736, 5059752)
	b = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	kf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = kf
	kg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = kg
	kh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = kh
	ki = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = ki
	kj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = kj
	kk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[270])))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = kk
	Fn9870(m, a+5056, a+480, a+464, a+448)
	b = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	goto F
bd:
	if br == 0 {
		goto s
	}
	j5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[293])))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = j5
	j6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[313])))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = j6
	ga = Fn10003(m, a+592)
	b = m.M
	if ga == 0 {
		goto s
	}
	goto T
am:
	if v != 195 {
		goto be
	}
	f7 = int32(*(*uint8)(unsafe.Add(b, uint32(i)+4)))
	au = f7
bf:
	if au != 67 {
		d = e
		goto b
	}
	by = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291]))) = by
	j3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[205])))
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = j3
	j4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = j4
	bz = 4681533044337672192
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[294]))) = bz
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = bz
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = by
	f9 = Fn10130(m, a+3456, a+3440)
	b = m.M
	if f9 == 0 {
		d = e
		goto b
	}
	goto M
an:
	if v != 195 {
		goto bg
	}
	f2 = int32(*(*uint8)(unsafe.Add(b, uint32(i)+4)))
	aq = f2
bh:
	if aq != 70 {
		d = e
		goto b
	}
	bv = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = bv
	jY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[205])))
	*(*int64)(unsafe.Add(b, uint32(a)+3424)) = jY
	jZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = jZ
	bw = 4681508855081861120
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292]))) = bw
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = bw
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = bv
	f4 = Fn10130(m, a+3424, a+3408)
	b = m.M
	if f4 == 0 {
		d = e
		goto b
	}
	ar = 0
	as = Fn10106(m, ar, 2)
	b = m.M
	at = f + as
	*(*int32)(unsafe.Add(b, uint32(at))) = ar
	j0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = j0
	j1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = j1
	Fn10157(m, a+7408, a+3392, 3152, 5063136)
	b = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[208]))) = U
	j2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[207]))) = j2
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[114]))) = 72
	eN = base.F64_convert_i32_u(as)
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[112]))) = eN
	t = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[330]))) = t
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[350]))) = t
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[332]))) = t
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[329]))) = t
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[333]))) = t
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[331]))) = t
	f6 = *(*int32)(unsafe.Add(b, uint32(s)))
	w = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[207])))
	bx = U + -1
	if 3 < uint64(bx) {
		goto y
	}
	switch base.I32_wrap_i64(bx) {
	default:
		goto a9
	case 1, 2:
		goto y
	case 3:
		goto a7
	}
al:
	if v != 195 {
		goto bi
	}
	fZ = int32(*(*uint8)(unsafe.Add(b, uint32(i)+4)))
	ao = fZ
bj:
	ap = ao & 65535
	if ap == 77 {
		goto a0
	}
	if ap != 83 {
		d = e
		goto b
	}
	bs = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[281]))) = bs
	jU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[205])))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = jU
	jV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = jV
	bt = 4693360284759228416
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[284]))) = bt
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = bt
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = bs
	f1 = Fn10130(m, a+1696, a+1680)
	b = m.M
	if f1 == 0 {
		d = e
		goto b
	}
	jW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = jW
	jX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = jX
	Fn8778(m, a+4456, a+1664)
	b = m.M
	bu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[303])))
	if 1 < uint64(bu+-1) {
		goto bc
	}
	eL = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[306])))
	eM = float64(0)
	if base.F64_gt(eL, eM)|base.F64_lt(eL, eM) == 1 {
		goto S
	}
	goto t
ak:
	if v != 195 {
		goto bk
	}
	fW = int32(*(*uint8)(unsafe.Add(b, uint32(i)+4)))
	an = fW
bl:
	if an != 76 {
		d = e
		goto b
	}
	bp = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[288]))) = bp
	jQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[205])))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = jQ
	jR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = jR
	bq = 4693353069214171136
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[282]))) = bq
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = bq
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = bp
	fY = Fn10130(m, a+640, a+624)
	b = m.M
	if fY == 0 {
		d = e
		goto b
	}
	jS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = jS
	jT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = jT
	Fn8778(m, a+4520, a+608)
	b = m.M
	br = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[293])))
	if 1 < uint64(br+-1) {
		goto bd
	}
	eJ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[313])))
	eK = float64(0)
	if base.F64_gt(eJ, eK)|base.F64_lt(eJ, eK) == 1 {
		goto T
	}
	goto s
bk:
	fX = int32(*(*uint16)(unsafe.Add(b, uint32(i)+4)))
	an = fX
	goto bl
bi:
	f0 = int32(*(*uint16)(unsafe.Add(b, uint32(i)+4)))
	ao = f0
	goto bj
bg:
	f3 = int32(*(*uint16)(unsafe.Add(b, uint32(i)+4)))
	aq = f3
	goto bh
be:
	f8 = int32(*(*uint16)(unsafe.Add(b, uint32(i)+4)))
	au = f8
	goto bf
ba:
	bR = 9221120237041090560
	goto bb
a1:
	A = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[335]))) = A
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[336]))) = A
	kO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[266])))
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = kO
	kP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[265])))
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = kP
	kQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = kQ
	kR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = kR
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = A
	Fn9195(m, a+7408, a+3232, a+3216, a+3200)
	b = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	kS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[214]))) = kS
	kT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[213]))) = kT
	goto a2
a3:
	if bU == 0 {
		d = e
		goto b
	}
	kU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[214])))
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = kU
	kV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[213])))
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = kV
	gw = Fn10003(m, a+3184)
	b = m.M
	if gw == 0 {
		d = e
		goto b
	}
	goto a4
R:
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[275]))) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[276]))) = b3
	b4 = 4659096959817089024
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[342]))) = b4
	b5 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[340]))) = b5
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = b3
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = b2
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = b4
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = b5
	Fn9303(m, a+7408, a+3040, a+3024, 1512546099)
	b = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	k6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[270]))) = k6
	k7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[269]))) = k7
	k8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = k8
	k9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = k9
	Fn10157(m, a+7408, a+3008, 594632, 5068824)
	b = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[272]))) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[271]))) = b7
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = b7
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = b6
	Fn10157(m, a+7408, a+2992, 183536, 5068896)
	b = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[277]))) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[278]))) = b9
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = b9
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = b8
	Fn10157(m, a+7408, a+2976, 111736, 5068968)
	b = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218]))) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217]))) = cb
	la = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = la
	lb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[270])))
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = lb
	lc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = lc
	ld = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = ld
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = cb
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = ca
	le = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = le
	lf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = lf
	Fn9876(m, a+7408, a+2960, a+2944, a+2928, a+2912)
	b = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	lg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[216]))) = lg
	lh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[215]))) = lh
	d = e
	goto b
a6:
	if b1 == 0 {
		goto u
	}
	k4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = k4
	k5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[337])))
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = k5
	gD = Fn10003(m, a+3056)
	b = m.M
	if gD == 0 {
		goto u
	}
	goto R
aH:
	lq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = lq
	lr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = lr
	Fn10157(m, a+7408, a+2688, 3152, 5069544)
	b = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[214]))) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[213]))) = cl
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = cl
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = ck
	Fn10157(m, a+7408, a+2672, 129200, 5069616)
	b = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	ls = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[216]))) = ls
	lt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[215]))) = lt
	goto aI
aJ:
	ly = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = ly
	lz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[207])))
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = lz
	Fn10157(m, a+7376, a+2592, 97528, 4828992)
	b = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	lA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[355])))
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = lA
	lB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[356])))
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = lB
	Fn10157(m, a+7360, a+2576, 607976, 4829064)
	b = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	lC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[357])))
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = lC
	lD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[358])))
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = lD
	gW = Fn10129(m, a+2560, 641400, 20)
	b = m.M
	aa = base.F64_convert_i32_s(gW)
	goto aK
aL:
	lK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[265])))
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = lK
	lL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[266])))
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = lL
	Fn10157(m, a+7376, a+2480, 97528, 5069904)
	b = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	lM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[355])))
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = lM
	lN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[356])))
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = lN
	Fn10157(m, a+7360, a+2464, 607976, 5069976)
	b = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	lO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[357])))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = lO
	lP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[358])))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = lP
	g2 = Fn10129(m, a+2448, 670896, 26)
	b = m.M
	ab = base.F64_convert_i32_s(g2)
	goto aM
aN:
	lW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[265])))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = lW
	lX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[266])))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = lX
	Fn10157(m, a+7376, a+2368, 97528, 5070264)
	b = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	lY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[355])))
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = lY
	lZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[356])))
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = lZ
	Fn10157(m, a+7360, a+2352, 607976, 5070336)
	b = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	l4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[357])))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = l4
	l5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[358])))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = l5
	g8 = Fn10129(m, a+2336, 670928, 29)
	b = m.M
	ac = base.F64_convert_i32_s(g8)
	goto aO
v:
	cB = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352]))) = cB
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353]))) = cB
	goto w
aP:
	if ay&-129 != 67 {
		goto bm
	}
	cx = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[346]))) = cx
	cy = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[347]))) = cy
	l9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = l9
	ma = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = ma
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = cx
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = cy
	Fn9060(m, a+7408, a+2256, a+2240)
	b = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	mb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[214]))) = mb
	mc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[213]))) = mc
	goto O
aQ:
	if r&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[353]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto w
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352]))) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[353]))) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto w
bm:
	cz = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[348]))) = cz
	cA = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[343]))) = cA
	md = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = md
	me = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = me
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = cz
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = cA
	Fn9878(m, a+7408, a+2288, a+2272)
	b = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	mf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[214]))) = mf
	mg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[213]))) = mg
	goto O
P:
	cI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[214]))) = cI
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[213]))) = cJ
	cK = 4659079367631044608
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[88]))) = cK
	cL = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89]))) = cL
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = cJ
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = cI
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = cK
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = cL
	Fn9303(m, a+7408, a+2144, a+2128, -1892672149)
	b = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	mt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[216]))) = mt
	mu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[215]))) = mu
	mv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[229])))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = mv
	mw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[230])))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = mw
	Fn10157(m, a+7408, a+2112, 183536, 5070696)
	b = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	cM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[275]))) = cM
	cN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[276]))) = cN
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = cN
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = cM
	Fn10157(m, a+7408, a+2096, 111736, 5070768)
	b = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[270]))) = cO
	cP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[269]))) = cP
	mx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = mx
	my = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[216])))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = my
	mz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = mz
	mA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = mA
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = cP
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = cO
	Fn9870(m, a+7408, a+2080, a+2064, a+2048)
	b = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	mB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[212]))) = mB
	mC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[211]))) = mC
	goto aU
aT:
	if cH == 0 {
		goto Q
	}
	mr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = mr
	ms = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = ms
	hj = Fn10003(m, a+2160)
	b = m.M
	if hj == 0 {
		goto Q
	}
	goto P
aW:
	*(*uint16)(unsafe.Add(b, uint32(k)+6)) = uint16(aD)
	goto aX
aY:
	*(*uint16)(unsafe.Add(b, uint32(j)+6)) = uint16(aG)
	goto aZ
aC:
	if dj == 0 {
		d = e
		goto b
	}
	nr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = nr
	ns = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[207])))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = ns
	hM = Fn10003(m, a+1392)
	b = m.M
	if hM == 0 {
		d = e
		goto b
	}
	goto aD
I:
	dl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[212]))) = dl
	dm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[211]))) = dm
	dn = 4659096959817089024
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[107]))) = dn
	do = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[309]))) = do
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = dm
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = dl
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = dn
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = do
	Fn9303(m, a+7408, a+1344, a+1328, 1512546099)
	b = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	nx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[214]))) = nx
	ny = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[213]))) = ny
	nz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = nz
	nA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = nA
	Fn10157(m, a+7408, a+1312, 3152, 5061408)
	b = m.M
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	dp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[216]))) = dp
	dq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[215]))) = dq
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = dq
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = dp
	Fn10157(m, a+7408, a+1296, 594632, 5061480)
	b = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	dr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[275]))) = dr
	ds = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[276]))) = ds
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = ds
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = dr
	Fn10157(m, a+7408, a+1280, 594416, 5061552)
	b = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	dt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[270]))) = dt
	du = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[269]))) = du
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = du
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = dt
	Fn10157(m, a+7408, a+1264, 183536, 5061624)
	b = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	dv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[272]))) = dv
	dw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[271]))) = dw
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = dw
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = dv
	Fn10157(m, a+7408, a+1248, 111736, 5061696)
	b = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	dx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[277]))) = dx
	dy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[278]))) = dy
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217]))) = dy
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218]))) = dx
	nB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = nB
	nC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = nC
	Fn10157(m, a+4896, a+1232, 3152, 5061768)
	b = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	nD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = nD
	nE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = nE
	Fn10157(m, a+4880, a+1216, 3152, 5061840)
	b = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	nF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[213])))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = nF
	nG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[214])))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = nG
	nH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = nH
	nI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = nI
	nJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[278])))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = nJ
	nK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[277])))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = nK
	nL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = nL
	nM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = nM
	Fn9876(m, a+7408, a+1200, a+1184, a+1168, a+1152)
	b = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	nN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[265]))) = nN
	nO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[266]))) = nO
	goto aF
aE:
	if dk == 0 {
		goto J
	}
	nv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[311])))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = nv
	nw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[310])))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = nw
	hN = Fn10003(m, a+1360)
	b = m.M
	if hN == 0 {
		goto J
	}
	goto I
K:
	dO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[212]))) = dO
	dP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[211]))) = dP
	dQ = 4659096959817089024
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115]))) = dQ
	dR = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110]))) = dR
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = dP
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = dO
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = dQ
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = dR
	Fn9303(m, a+7408, a+944, a+928, 1512546099)
	b = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	n3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[214]))) = n3
	n4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[213]))) = n4
	n5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = n5
	n6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = n6
	Fn10157(m, a+7408, a+912, 594632, 5062416)
	b = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	dS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[216]))) = dS
	dT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[215]))) = dT
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = dT
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = dS
	Fn10157(m, a+7408, a+896, 183536, 5062488)
	b = m.M
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	dU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[275]))) = dU
	dV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[276]))) = dV
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = dV
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = dU
	Fn10157(m, a+7408, a+880, 111736, 5062560)
	b = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	dW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[270]))) = dW
	dX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[269]))) = dX
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[271]))) = dX
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[272]))) = dW
	n7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = n7
	n8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = n8
	Fn10157(m, a+7408, a+864, 3152, 5062632)
	b = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	dY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[277]))) = dY
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[278]))) = dZ
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = dZ
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = dY
	Fn10157(m, a+7408, a+848, 3152, 5062704)
	b = m.M
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218]))) = d0
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217]))) = d1
	n9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[213])))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = n9
	oa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[214])))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = oa
	ob = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = ob
	oc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = oc
	od = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = od
	oe = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[270])))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = oe
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = d0
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = d1
	Fn9876(m, a+7408, a+832, a+816, a+800, a+784)
	b = m.M
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	of = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[265]))) = of
	og = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[266]))) = og
	d = e
	goto b
aG:
	if dN == 0 {
		goto L
	}
	n1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = n1
	n2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = n2
	h5 = Fn10003(m, a+960)
	b = m.M
	if h5 == 0 {
		goto L
	}
	goto K
az:
	if ei == 0 {
		d = e
		goto b
	}
	oz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = oz
	oA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[207])))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = oA
	ip = Fn10003(m, a+336)
	b = m.M
	if ip == 0 {
		d = e
		goto b
	}
	goto aA
r:
	ek = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[212]))) = ek
	el = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[211]))) = el
	em = 4659096959817089024
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[304]))) = em
	en = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[301]))) = en
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = el
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = ek
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = em
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = en
	Fn9303(m, a+7408, a+288, a+272, 1512546099)
	b = m.M
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	oF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[214]))) = oF
	oG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[213]))) = oG
	oH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = oH
	oI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = oI
	Fn10157(m, a+7408, a+256, 594632, 5060112)
	b = m.M
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	eo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[216]))) = eo
	ep = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[215]))) = ep
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = ep
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = eo
	Fn10157(m, a+7408, a+240, 183536, 5060184)
	b = m.M
	it = m.ExcPending
	if it != 0 {
		goto a
	}
	eq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[275]))) = eq
	er = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[276]))) = er
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = er
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = eq
	Fn10157(m, a+7408, a+224, 111736, 5060256)
	b = m.M
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	es = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[270]))) = es
	et = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[269]))) = et
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[271]))) = et
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[272]))) = es
	oJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = oJ
	oK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = oK
	Fn10157(m, a+4928, a+208, 3152, 5060328)
	b = m.M
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	oL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[277])))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = oL
	oM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[278])))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = oM
	Fn10157(m, a+4912, a+192, 594416, 5060400)
	b = m.M
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	oN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[213])))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = oN
	oO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[214])))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = oO
	oP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = oP
	oQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = oQ
	oR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = oR
	oS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[270])))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = oS
	oT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = oT
	oU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = oU
	Fn9876(m, a+7408, a+176, a+160, a+144, a+128)
	b = m.M
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	oV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[265]))) = oV
	oW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[266]))) = oW
	d = e
	goto b
aB:
	if ej == 0 {
		goto G
	}
	oD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = oD
	oE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[302])))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = oE
	iq = Fn10003(m, a+304)
	b = m.M
	if iq == 0 {
		goto G
	}
	goto r
	goto r
}
func Fn7040(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var gY, b, gZ, g0, c, e, g1, g2, g3, g4, g5, ce, aU, cf, am, cg int32
	var ae, g6, g7, g8, g9, ha, hb, hc, hd, he, ch, o, ci, bh, hf, hg int32
	var hh, hi, hj, hk, hl, hm, hn, ho, cj, bi, ck, cl, g, cm, hp, hq int32
	var hr, bj, hs, ht, hu, hv, hw, hx, aV, hy, cn, aW, hz, hA, co, aX int32
	var cp, bk, hB, hC, an, cq, cr, hD, hE, hF, cs, ct, cu, cv, cw, hG int32
	var cx, cy, hH, hI, ao, hJ, cz, cA, hK, hL, hM, hN, hO, cB, aY, cC int32
	var cD, af, hP, hQ, hR, hS, hT, hU, hV, cE, cF, p, cG, bl, hW, hX int32
	var hY, hZ, h0, h1, h2, ap, h3, cH, aZ, cI, cJ, bm, cK, cL, aq, bn int32
	var h4, h5, h6, cM, q, h7, h8, h9, ia, ib, ic, id, ie, ig, bo, ih int32
	var cN, a0, ii, ij, ik, cO, a1, cP, cQ, bp, il, im, ar, cR, cS, in int32
	var io, ip, cT, cU, cV, cW, cX, iq, cY, cZ, ir, is, as, c0, c1, it int32
	var iu, bq, c2, r, c3, br, iv, iw, ix, iy, iz, iA, iB, iC, iD, c4 int32
	var c5, bs, h, c6, iE, iF, iG, bt, iH, iI, iJ, c7, iK, iL, iM, a2 int32
	var at, c8, c9, s, da, bu, iN, iO, iP, iQ, iR, iS, iT, au, iU, bv int32
	var iV, db, a3, iW, iX, iY, dc, a4, dd, de, bw, iZ, i0, av, df, dg int32
	var i1, i2, i3, dh, di, dj, dk, dl, i4, dm, dn, i5, i6, aw, do, dp int32
	var t, dq, bx, i7, i8, i9, ja, jb, jc, jd, je, jf, jg, dr, ds, jh int32
	var dt, a5, du, ji, ag, dv, jj, jk, jl, jm, jn, by, dw, u, dx, bz int32
	var jo, jp, jq, jr, js, jt, ju, j, jv, bA, dy, v, dz, bB, jw, jx int32
	var jy, jz, jA, jB, jC, bC, dA, w, dB, bD, jD, jE, jF, jG, jH, jI int32
	var jJ, jK, bE, dC, x, dD, bF, jL, jM, jN, jO, jP, jQ, jR, jS, jT int32
	var dE, bG, jU, ax, jV, dF, y, dG, bH, jW, jX, jY, jZ, j0, j1, j2 int32
	var j3, j4, j5, dH, bI, f, dI, j6, j7, j8, bJ, j9, ka, kb, dJ, dK int32
	var kc, kd, ke, ah, ay, dL, z, dM, bK, kf, kg, kh, ki, kj, kk, kl int32
	var km, kn, dN, a6, a7, dO, ko, kp, bL, kq, dP, a8, kr, ks, kt, dQ int32
	var a9, dR, dS, bM, ku, kv, az, dT, dU, kw, kx, ky, dV, dW, dX, dY int32
	var dZ, kz, d0, d1, kA, kB, kC, d2, d3, kD, d4, ba, d5, d6, bN, d7 int32
	var bO, aA, d8, kE, kF, kG, kH, kI, d9, A, kJ, kK, kL, kM, kN, kO int32
	var kP, kQ, ea, eb, kR, kS int32
	var d, ec, kT, kU, kV, ed, kW, kX, kY, kZ, k0, k1, k2, k3, bP, ee int64
	var ef, k4, k5, k6, k7, B, k8, bQ, eg, k9, la, ai, lb, eh, lc, ld int64
	var ei, le, lf, ej, lg, lh, ek, C, li, lj, lk, ll, lm, ln, lo, lp int64
	var lq, lr, ls, lt, lu, lv, lw, lx, ly, lz, el, em, lA, en, lB, lC int64
	var lD, lE, lF, lG, lH, lI, lJ, lK, lL, eo, ep, lM, eq, lN, lO, er int64
	var es, et, D, lP, lQ, lR, lS, E, eu, ev, lT, lU, lV, lW, lX, ew int64
	var ex, lY, ey, lZ, ez, bR, l5, l6, l7, l8, l9, ma, mb, mc, md, me int64
	var mf, mg, mh, mi, mj, mk, ml, mm, mn, mo, mp, mq, mr, ms, mt, mu int64
	var mv, mw, mx, my, mz, mA, mB, mC, mD, mE, mF, mG, bb, eA, mH, mI int64
	var mJ, eB, eC, mK, mL, mM, mN, mO, mP, mQ, mR, F, mS, bS, eD, mT int64
	var mU, aB, eE, eF, mV, mW, mX, mY, eG, mZ, m0, eH, eI, G, m1, m2 int64
	var m3, m4, m5, m6, bT, m7, m8, m9, na, nb, nc, bU, nd, ne, nf, ng int64
	var nh, ni, eJ, eK, nj, eL, nk, nl, nm, nn, no, eM, eN, np, nq, H int64
	var eO, eP, nr, eQ, ns, bc, eR, nt, nu, nv, nw, I, nx, ny, nz, nA int64
	var nB, nC, nD, nE, nF, nG, nH, nI, nJ, nK, nL, nM, nN, nO, eS, eT int64
	var nP, eU, nQ, nR, nS, nT, nU, nV, nW, eV, nX, nY, nZ, n0, n1, n2 int64
	var n3, n4, n5, n6, n7, n8, n9, oa, ob, oc, od, oe, of, og, oh, oi int64
	var oj, ok, ol, om, on, oo, op, oq, or, os, ot, ou, ov, ow, ox, oy int64
	var oz, oA, oB, oC, oD, oE, oF, J, oG, oH, oI, oJ, oK, oL, oM, oN int64
	var oO, oP, oQ, oR, oS, oT, oU, oV, oW, oX, eW, eX, oY, eY, oZ, o0 int64
	var o1, bV, eZ, e0, e1, o2, o3, e2, e3, e4, K, o4, o5, o6, o7, L int64
	var e5, e6, o8, o9, pa, pb, pc, e7, e8, pd, e9, pe, pf, pg, bW, bX int64
	var fa, N, ph, pi, pj, pk, pl, pm, bY, pn, po, pp, pq, pr, ps, bZ int64
	var pt, pu, pv, pw, px, py, fb, fc, pz, fd, pA, pB, pC, pD, pE, b0 int64
	var pF, pG, pH, pI, fe, pJ, pK, pL, pM, pN, pO, pP, pQ, pR, pS, pT int64
	var pU, pV, pW, pX, pY, pZ, p0, p1, p2, p3, p4, p5, p6, p7, p8, p9 int64
	var qa, qb, qc, qd, qe, qf, qg, qh, qi, qj, qk, ql, ff, fg, fh, O int64
	var qm, qn, qo, qp, qq, qr, qs, qt, qu, qv, qw, qx, qy, qz, qA, qB int64
	var qC, qD, fi, fj, qE, fk, qF, qG, qH, qI, qJ, qK, qL, qM, qN, qO int64
	var qP, qQ, qR, qS, qT, P, qU, b1, fl, qV, qW, aC, fm, fn, qX, qY int64
	var fo, Q, qZ, q0, q1, q2, q3, q4, b2, q5, q6, q7, q8, q9, ra, b3 int64
	var rb, rc, rd, re, rf, rg, fp, fq, rh, fr, ri, rj, rk, rl, rm, fs int64
	var ft, rn, fu, ro, R, rp, rq, rr, rs, rt, ru, rv, rw, rx, ry, rz int64
	var rA, rB, rC, rD, rE, rF, rG, fv, fw, fx, rH, S, rI, rJ, rK, rL int64
	var rM, rN, rO, rP, rQ, rR, rS, rT, rU, rV, rW, rX, rY, rZ, fy, fz int64
	var r0, fA, r1, r2, r3, r4, r5, fB, bd, fC, fD, r6, b4, r7, r8, r9 int64
	var T, sa, sb, sc, sd, se, sf, sg, sh, si, sj, sk, sl, sm, sn, so int64
	var sp, sq, sr, fE, fF, ss, fG, st, su, sv, sw, sx, sy, aj, fH, fI int64
	var sz, fJ, sA, sB, sC, sD, sE, fK, be, fL, fM, sF, sG, sH, sI, sJ int64
	var sK, sL, fN, fO, sM, sN, b5, U, sO, sP, sQ, sR, sS, sT, sU, sV int64
	var sW, sX, sY, sZ, s0, s1, s2, s3, s4, s5, fP, fQ, s6, fR, s7, s8 int64
	var s9, ta, tb, tc, td, te, tf, tg, th, ti, tj, fS, fT, tk, tl, fU int64
	var fV, V, tm, tn, to, tp, W, fW, fX, tq, tr, ts, tt, tu, fY, fZ int64
	var tv, f0, tw, tx, ty, f1, bf, X, tz, tA, tB, tC, tD, tE, tF, tG int64
	var tH, tI, tJ, tK, tL, tM, tN, tO, tP, tQ, f2, f3, tR, f4, tS, tT int64
	var tU, tV, tW, f5, tX, tY, tZ, t0, t1, t2, t3, t4, t5, t6, t7, t8 int64
	var t9, ua, f6, ub, uc, ud, ue, uf, f7, ug, uh, ui, uj, uk, ul, um int64
	var un, uo, up, uq, ur, us, ut, uu, uv, uw, ux, uy, uz, uA, uB, uC int64
	var uD, uE, uF, uG, uH, uI, uJ, uK, uL, uM, uN, uO, uP, uQ, uR, uS int64
	var uT, uU, f8, f9, uV, uW, Y, uX, b6, ga, uY, uZ, ak, u0, gb, u1 int64
	var u2, Z, u3, u4, u5, u6, u7, u8, u9, va, vb, vc, vd, ve, vf, vg int64
	var vh, vi, vj, vk, gc, gd, vl, ge, vm, vn, vo, vp, vq, vr, vs, vt int64
	var vu, vv, vw, vx, vy int64
	var vz, gf, gg, vA, vB, gh, vC, l, gi, gj, vD, gk, gl, gm, vE, vF float64
	var vG, vH, vI, gn, gp, vJ, i, vK, aa, vL, gq, b7, gr, k, vM, vN float64
	var vO, gs, vP, b8, gt, gu, gv, gw, aD, vQ, vR, vS, aE, vT, aF, vU float64
	var vV, ab, aG, vW, vX, gx, b9, gy, gz, aH, bg, vY, gA, gB, vZ, aI float64
	var v0, gC, v1, aJ, v2, v3, ac, aK, v4, v5, gD, ca, gE, aL, v6, v7 float64
	var v8, gF, v9, cb, gG, gH, gI, aM, wa, wb, wc, gJ, aN, wd, we, gK float64
	var aO, wf, aP, gL, wg, al, gM, wh, gN, gO, cc, aQ, wi, wj, gP, gQ float64
	var wk, aR, wl, gR, gS, wm, aS, wn, wo, ad, aT, wp, wq, gT, cd, gU float64
	var wr, ws, wt, gV, wu, n, gW, gX float64
	_ = jV
	gY = m.G0
	b = gY - 6800
	m.G0 = b
	if 33030144 <= uint32(b+4736) {
		goto aH
	}
	gZ = *(*int32)(unsafe.Add(a, _consts[51]))
	if uint32(gZ-(b+4736)) < 131073 {
		goto aH
	}
	Fn8678(m, b+4736)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
aH:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[250]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[288]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[282]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[283]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[297]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[298]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[292]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[291]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[294]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[293]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[313]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[314]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[300]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[299]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[302]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[301]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[304]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[303]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[306]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[305]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[312]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[311]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[310]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[309]))) = d
	c = *(*int32)(unsafe.Add(a, _consts[44]))
	e = c + l1
	ec = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	vz = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[247]))) = vz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248]))) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = d
	kT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247])))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = kT
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = d
	kU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = kV
	Fn9870(m, b+4400, b+3744, b+3728, b+3712)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	ed = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	if 1 < uint64(ed+-1) {
		goto bG
	}
	gf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	gg = float64(0)
	if base.F64_gt(gf, gg)|base.F64_lt(gf, gg) == 1 {
		goto aI
	}
aJ:
	bP = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+8)))
	if bP == 0 {
		goto bH
	}
	ee = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = ee
	ef = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = ef
	k4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = k4
	k5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = k5
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = ef
	Fn9166(m, b+6784, b+3648, 429224, b+3632, 3684480, 1)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	k6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = k6
	k7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = k7
	Fn9551(m, b+6784, b+3616)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	vA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	ce = base.I32_trunc_sat_f64_u(vA)
	aU = c + ce
	cf = *(*int32)(unsafe.Add(a, uint32(aU)))
	if cf < 1 {
		goto bI
	}
	am = base.I32_wrap_i64(bP)
	cg = cf
	ae = 0
bJ:
	if uint32(cg) <= uint32(ae) {
		goto e
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	if uint32(g6) <= uint32(ae) {
		goto e
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	B = *(*int64)(unsafe.Add(a, uint32(c+g7+ae<<3)))
	if B == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(B) {
		goto bK
	}
	ai = 1
	l = base.F64_reinterpret_i64(B)
aK:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[247]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248]))) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = ai
	lb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247])))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = lb
	Fn7041(m, b+6784, b+3584)
	a = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	eh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	if 1 < uint64(eh+-1) {
		goto bL
	}
	gi = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	gj = float64(0)
	if base.F64_gt(gi, gj)|base.F64_lt(gi, gj) != 1 {
		goto n
	}
d:
	cz = ae + 1
	cA = *(*int32)(unsafe.Add(a, uint32(aU)))
	if cz < cA {
		cg = cA
		ae = cz
		goto bJ
	}
bI:
	k = base.F64_convert_i32_u(l1)
	vM = *(*float64)(unsafe.Add(a, uint32(e)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[247]))) = vM
	bb = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[337]))) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[338]))) = bb
	eA = int64(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248]))) = eA
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = eA
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = bb
	mH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = mI
	mJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = mJ
	Fn9870(m, b+6784, b+3056, b+3040, b+3024)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	eB = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[342]))) = eB
	eC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[340]))) = eC
	mK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = mK
	mL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = mL
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = eC
	Fn8736(m, b+6784, b+3008, b+2992)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	mM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = mM
	mN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = mN
	Fn7042(m, b+6784, b, b+2976)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	mO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = mO
	mP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = mP
	Fn7043(m, b+6784, b+2960)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	mQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = mQ
	mR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = mR
	Fn9551(m, b+6784, b+2944)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	vN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	cB = base.I32_trunc_sat_f64_u(vN)
	aY = c + cB
	cC = *(*int32)(unsafe.Add(a, uint32(aY)))
	if cC < 1 {
		goto bM
	}
	cD = cC
	af = 0
bN:
	if uint32(cD) <= uint32(af) {
		goto f
	}
	hP = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	if uint32(hP) <= uint32(af) {
		goto f
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	F = *(*int64)(unsafe.Add(a, uint32(c+hQ+af<<3)))
	if F == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(F) {
		goto bO
	}
	aB = 1
	b8 = base.F64_reinterpret_i64(F)
aL:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[247]))) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248]))) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[297]))) = aB
	eE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[298]))) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = eE
	Fn7041(m, b+6784, b+2912)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	eF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	if 1 < uint64(eF+-1) {
		goto bP
	}
	gt = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	gu = float64(0)
	if base.F64_gt(gt, gu)|base.F64_lt(gt, gu) != 1 {
		goto o
	}
b:
	dr = af + 1
	ds = *(*int32)(unsafe.Add(a, uint32(aY)))
	if dr < ds {
		cD = ds
		af = dr
		goto bN
	}
bM:
	qS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = qS
	qT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = qT
	Fn9551(m, b+6784, b+1632)
	a = m.M
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	v7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	dt = base.I32_trunc_sat_f64_u(v7)
	a5 = c + dt
	du = *(*int32)(unsafe.Add(a, uint32(a5)))
	if du < 1 {
		goto bQ
	}
	ji = int32(*(*uint8)(unsafe.Add(a, _consts[365])))
	ag = 0
	dv = du
bR:
	if uint32(dv) <= uint32(ag) {
		goto g
	}
	jj = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	if uint32(jj) <= uint32(ag) {
		goto g
	}
	jk = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	P = *(*int64)(unsafe.Add(a, uint32(c+jk+ag<<3)))
	if P == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(P) {
		goto bS
	}
	aC = 1
	cb = base.F64_reinterpret_i64(P)
aM:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[247]))) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248]))) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[312]))) = aC
	fm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[311]))) = fm
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = fm
	Fn7041(m, b+6784, b+1600)
	a = m.M
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	fn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	if 1 < uint64(fn+-1) {
		goto bT
	}
	gG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	gH = float64(0)
	if base.F64_gt(gG, gH)|base.F64_lt(gG, gH) != 1 {
		goto p
	}
c:
	d2 = ag + 1
	d3 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if d2 < d3 {
		ag = d2
		dv = d3
		goto bR
	}
bQ:
	uV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = uV
	uW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = uW
	Fn9551(m, b+6784, b+208)
	a = m.M
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	wr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	d4 = base.I32_trunc_sat_f64_u(wr)
	ba = c + d4
	d5 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if d5 < 1 {
		goto bU
	}
	ws = *(*float64)(unsafe.Add(a, uint32(l4)))
	d6 = base.I32_trunc_sat_f64_u(ws)
	bN = c + d6
	d7 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	bO = c
	aA = 0
	d8 = d5
bV:
	if uint32(d8) <= uint32(aA) {
		goto h
	}
	kE = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	if uint32(kE) <= uint32(aA) {
		goto h
	}
	kF = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	Y = *(*int64)(unsafe.Add(a, uint32(bO+kF)))
	if Y == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(Y) {
		goto bW
	}
	ak = 1
	n = base.F64_reinterpret_i64(Y)
aN:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[247]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ak
	u0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = u0
	Fn7041(m, b+6784, b+176)
	a = m.M
	kH = m.ExcPending
	if kH != 0 {
		goto a
	}
	gb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	if 1 < uint64(gb+-1) {
		goto bX
	}
	gW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	gX = float64(0)
	if base.F64_gt(gW, gX)|base.F64_lt(gW, gX) != 1 {
		goto q
	}
aO:
	ea = aA + 1
	eb = *(*int32)(unsafe.Add(a, uint32(ba)))
	if ea < eb {
		bO = bO + 8
		aA = ea
		d8 = eb
		goto bV
	}
bU:
	kR = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if kR == 0 {
		goto bY
	}
	vt = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = vt
	vu = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = vu
	vv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = vv
	vw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = vw
	Fn10004(m, l0, b+16, b)
	a = m.M
r:
	m.G0 = b + 6800
	return
a:
	return
bH:
	Fn10017(m, 42, 96824)
	a = m.M
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	g3 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if g3 == 0 {
		goto bZ
	}
	kY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = k1
	Fn10004(m, l0, b+3680, b+3664)
	a = m.M
	goto r
bG:
	if ed == 0 {
		goto aJ
	}
	kW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = kX
	g2 = Fn10003(m, b+3696)
	a = m.M
	if g2 == 0 {
		goto aJ
	}
	goto aI
bZ:
	k2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = k3
	goto r
e:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = base.F64_convert_i32_u(ce)
	eg = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = eg
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = k9
	Fn9424(m, b+6784, b+3600, ae)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	la = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	vC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	ai = la
	l = vC
	goto aK
bK:
	if B&4398046511104 == 0 {
		goto b0
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(B)), float64(2.251799813685248e+15))
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	vB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	bQ = k8
	gh = vB
b1:
	if base.I32_wrap_i64(bQ) != 0 {
		ai = bQ
		l = gh
		goto aK
	}
	goto e
b0:
	bQ = int64(uint64(B)>>43) & 255
	gh = base.F64_convert_i32_u(base.I32_wrap_i64(B))
	goto b1
n:
	ei = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349]))) = ei
	le = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247])))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = le
	lf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = lf
	ej = 4683507217465344000
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[350]))) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = ei
	Fn9888(m, b+4704, b+3552, b+3536)
	a = m.M
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	hc = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[250])))
	if hc != 72 {
		goto b2
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252]))) = 1
	vD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[249])))
	hd = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(vD))))
	gk = base.F64_convert_i32_u(hd)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[251]))) = gk
	gm = gk
b3:
	if base.F64_eq(gm, float64(1)) != 0 {
		goto d
	}
aP:
	if am != 72 {
		goto b4
	}
	if ai != 1 {
		goto s
	}
	if base.F64_gt(l, float64(-1)) == 0 {
		goto aQ
	}
	if base.F64_lt(l, float64(4.294967296e+09)) == 0 {
		goto aQ
	}
	o = base.I32_trunc_sat_f64_u(l)
b5:
	if 2147483646 < uint32(o) {
		goto aR
	}
	if base.F64_ne(l, base.F64_convert_i32_u(o)) != 0 {
		goto aR
	}
	vE = *(*float64)(unsafe.Add(a, uint32(l4)))
	ci = base.I32_trunc_sat_f64_u(vE)
	bh = c + ci
	hf = *(*int32)(unsafe.Add(a, uint32(bh)))
	if uint32(hf) <= uint32(o) {
		goto t
	}
	hg = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	if uint32(hg) <= uint32(o) {
		goto t
	}
	hh = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	C = *(*int64)(unsafe.Add(a, uint32(c+hh+o<<3)))
	if C == 0 {
		goto t
	}
	if 18444492273895866367 < uint64(C) {
		goto b6
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = C
u:
	em = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256]))) = em
	lA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255]))) = lA
	if base.I32_wrap_i64(em) != 0 {
		goto b7
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[329]))) = base.F64_convert_i32_u(ci)
	en = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330]))) = en
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = en
	lB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = lB
	Fn9424(m, b+4656, b+3408, o)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
b7:
	lC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252]))) = lC
	lD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251]))) = lD
v:
	lE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254]))) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253]))) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247])))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = lG
	lH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = lH
	Fn9074(m, b+4304, b+3392)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	lI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[331])))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = lK
	lL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[332])))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = lL
	Fn8736(m, b+6784, b+3376, b+3360)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	eo = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255]))) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256]))) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[250])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252]))) = ep
	lM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251]))) = lM
	eq = ep & 4294967295
	if eq == 72 {
		goto b8
	}
	lN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[250])))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = lO
	Fn9115(m, b+6784, b+3344)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	er = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256]))) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255]))) = es
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = er
	Fn10116(m, b+3328)
	a = m.M
b8:
	et = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254])))
	vF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[251])))
	cj = base.I32_trunc_sat_f64_u(vF)
	bi = c + cj
	vG = *(*float64)(unsafe.Add(a, uint32(l4)))
	ck = base.I32_trunc_sat_f64_u(vG)
	cl = c + ck
	vH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[253])))
	g = 0
b9:
	if eq != 72 {
		goto ca
	}
	cm = *(*int32)(unsafe.Add(a, uint32(bi)))
	if cm <= g {
		goto w
	}
	if uint32(cm) <= uint32(g) {
		goto x
	}
	hp = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	if uint32(hp) <= uint32(g) {
		goto x
	}
	hq = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	D = *(*int64)(unsafe.Add(a, uint32(c+hq+g<<3)))
	if D == 0 {
		goto x
	}
	if 18444492273895866367 < uint64(D) {
		goto cb
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = D
y:
	ex = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287]))) = ex
	lY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[288]))) = lY
	if base.I32_wrap_i64(ex) != 0 {
		goto cc
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[334]))) = base.F64_convert_i32_u(cj)
	ey = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[333]))) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = ey
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[334])))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = lZ
	Fn9424(m, b+4608, b+3264, g)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
cc:
	aV = g + 1
z:
	ez = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[288])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = ez
	bR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260]))) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257]))) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = bR
	if base.I32_wrap_i64(bR) != 1 {
		goto cd
	}
	i = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	if am == 72 {
		goto ce
	}
	if am == 81 {
		goto cf
	}
	if am != 0 {
		goto cg
	}
	Fn10017(m, 42, 96824)
	a = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	if eh == 0 {
		goto n
	}
	lc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = lc
	ld = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = ld
	ha = Fn10003(m, b+3568)
	a = m.M
	if ha != 0 {
		goto d
	}
	goto n
ch:
	if base.I32_wrap_i64(ek) != 1 {
		goto aP
	}
	if base.I32_trunc_sat_f64_u(gl) == 1 {
		goto d
	}
	goto aP
b2:
	lg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[250])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = lh
	Fn9872(m, b+4688, b+3520)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	gl = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[251])))
	ek = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252])))
	if ek != 1 {
		goto ch
	}
	gm = gl
	goto b3
t:
	el = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = el
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = el
	goto u
s:
	lu = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = lu
	lv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = lv
	lw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = lw
	lx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = lx
	Fn9878(m, b+6784, b+3472, b+3456)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	ly = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252]))) = ly
	lz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251]))) = lz
	goto v
b4:
	if am&-129 != 67 {
		goto s
	}
	if ai != 1 {
		goto s
	}
	lo = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = lo
	lp = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = lp
	lq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = lq
	lr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = lr
	Fn9060(m, b+6784, b+3504, b+3488)
	a = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	ls = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252]))) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251]))) = lt
	goto v
aQ:
	if base.F64_gt(l, float64(0)) != 0 {
		goto ci
	}
	ch = 0
cj:
	o = ch
	goto b5
ci:
	ch = -1
	goto cj
aR:
	li = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247])))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = lk
	ll = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = ll
	Fn9878(m, b+6784, b+3440, b+3424)
	a = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	lm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252]))) = lm
	ln = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251]))) = ln
	goto v
b6:
	if C&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(C)), float64(2.251799813685248e+15))
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = int64(uint64(C)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = base.F64_convert_i32_u(base.I32_wrap_i64(C))
	goto u
ck:
	Fn10017(m, 42, 96824)
	a = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	ew = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = ew
	goto y
w:
	lV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256])))
	if lV != 0 {
		goto cl
	}
	vJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[255])))
	if base.I32_trunc_sat_f64_u(vJ) == 0 {
		goto d
	}
cl:
	Fn10117(m)
	a = m.M
	lW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255])))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = lW
	lX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256])))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = lX
	Fn9116(m, b+6784, b+3280)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	goto d
ca:
	lP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255])))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = lP
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256])))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = lQ
	Fn9207(m, b+6784, b+3312)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	lR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287]))) = lR
	lS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[288]))) = lS
	vI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[255])))
	bj = c + base.I32_trunc_sat_f64_u(vI)
	hs = *(*int32)(unsafe.Add(a, uint32(bj)))
	if uint32(hs) < 3 {
		goto A
	}
	ht = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	if uint32(ht) <= 2 {
		goto A
	}
	hu = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	E = *(*int64)(unsafe.Add(a, uint32(c+hu)+16))
	if E == 0 {
		goto A
	}
	if 18444492273895866367 < uint64(E) {
		goto cm
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[335]))) = E
B:
	ev = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336])))
	if 1 < uint64(ev+-1) {
		goto cn
	}
	gn = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[335])))
	gp = float64(0)
	if base.F64_gt(gn, gp)|base.F64_lt(gn, gp) != 1 {
		aV = g
		goto z
	}
	goto w
cb:
	if D&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(D)), float64(2.251799813685248e+15))
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = int64(uint64(D)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = base.F64_convert_i32_u(base.I32_wrap_i64(D))
	goto y
A:
	eu = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336]))) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[335]))) = eu
	goto B
cm:
	if E&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[335]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(E)), float64(2.251799813685248e+15))
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336]))) = int64(uint64(E)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[335]))) = base.F64_convert_i32_u(base.I32_wrap_i64(E))
	goto B
cn:
	if ev == 0 {
		aV = g
		goto z
	}
	lT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336])))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = lT
	lU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[335])))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = lU
	hv = Fn10003(m, b+3296)
	a = m.M
	if hv == 0 {
		aV = g
		goto z
	}
	goto w
i:
	mF = *(*int64)(unsafe.Add(a, uint32(ao)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287]))) = mF
	mG = *(*int64)(unsafe.Add(a, uint32(ao)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[288]))) = mG
	g = aV
	goto b9
cd:
	if bP == 0 {
		goto ck
	}
	mx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = mx
	my = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = my
	mz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = mz
	mA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = mA
	mB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253])))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = mB
	mC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254])))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = mC
	Fn9292(m, b+6784, b+3248, b+3232, b+3216)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	mD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284]))) = mD
	mE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[283]))) = mE
	ao = b + 4576
	goto i
cg:
	mr = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = ms
	mt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = mt
	mu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = mu
	mv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = mv
	mw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = mw
	Fn9292(m, b+4592, b+3104, b+3088, b+3072)
	a = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	ao = b + 4592
	goto i
cf:
	if et == 1 {
		aa = vH
		goto co
	}
	if et&4294967295 != 1 {
		goto cp
	}
	mh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = mh
	mi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = mi
cq:
	vK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	aa = vK
co:
	if base.F64_gt(i, float64(-1)) == 0 {
		goto aS
	}
	if base.F64_lt(i, float64(4.294967296e+09)) == 0 {
		goto aS
	}
	aX = base.I32_trunc_sat_f64_u(i)
cr:
	if base.F64_ne(i, base.F64_convert_i32_u(aX)) != 0 {
		goto aT
	}
	cp = *(*int32)(unsafe.Add(a, uint32(cl)))
	if cp != -1 {
		cw = cp
		goto cs
	}
	ml = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = ml
	mm = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = mm
	bk = b + 3184
	hB = 0
	hC = m.G0
	an = hC - 16
	m.G0 = an
	cq = *(*int32)(unsafe.Add(a, _consts[44]))
	vL = *(*float64)(unsafe.Add(a, uint32(bk)))
	cr = cq + base.I32_trunc_sat_f64_u(vL)
	hD = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	hE = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	hF = *(*int32)(unsafe.Add(a, uint32(hD-hE+cq)))
	if hF&2147483647 == 2147483646 {
		cv = hB
		goto ct
	}
	mn = *(*int64)(unsafe.Add(a, uint32(bk)+8))
	*(*int64)(unsafe.Add(a, uint32(an)+8)) = mn
	mo = *(*int64)(unsafe.Add(a, uint32(bk)))
	*(*int64)(unsafe.Add(a, uint32(an))) = mo
	cs = Fn9061(m, an)
	a = m.M
	ct = 0
	if ct < cs {
		goto cu
	}
	cu = ct
cv:
	cv = cu
ct:
	m.G0 = an + 16
	cw = cv
cs:
	if uint32(cw) <= uint32(aX) {
		goto aT
	}
	hG = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	if base.F64_lt(base.F64_abs(aa), float64(9.223372036854776e+18)) == 0 {
		goto cw
	}
	cy = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aa))
cx:
	*(*uint8)(unsafe.Add(a, uint32(c+hG+aX)+4)) = uint8(cy)
aT:
	mp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[282]))) = mp
	mq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281]))) = mq
	ao = b + 4592
	goto i
ce:
	if base.F64_gt(i, float64(-1)) == 0 {
		goto aU
	}
	if base.F64_lt(i, float64(4.294967296e+09)) == 0 {
		goto aU
	}
	aW = base.I32_trunc_sat_f64_u(i)
cy:
	if 2147483646 < uint32(aW) {
		goto aV
	}
	if base.F64_ne(i, base.F64_convert_i32_u(aW)) != 0 {
		goto aV
	}
	l5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = l5
	l6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = l6
	Fn10112(m, ck, aW, b+3120)
	a = m.M
	l7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284]))) = l7
	l8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[283]))) = l8
cz:
	mf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[282]))) = mf
	mg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[283])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281]))) = mg
	ao = b + 4592
	goto i
aU:
	if base.F64_gt(i, float64(0)) != 0 {
		goto cA
	}
	cn = 0
cB:
	aW = cn
	goto cy
cA:
	cn = -1
	goto cB
aV:
	l9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = l9
	ma = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = ma
	mb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = mb
	mc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = mc
	md = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = md
	me = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = me
	Fn9292(m, b+4576, b+3168, b+3152, b+3136)
	a = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	goto cz
cp:
	mj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254])))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = mj
	mk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253])))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = mk
	Fn9062(m, b+6784, b+3200)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	goto cq
aS:
	if base.F64_gt(i, float64(0)) != 0 {
		goto cC
	}
	co = 0
cD:
	aX = co
	goto cr
cC:
	co = -1
	goto cD
cu:
	cu = cs
	goto cv
cw:
	if 9218868437227405311 < base.I64_reinterpret_f64(aa)&9223372036854775807 {
		cx = 0
		goto cE
	}
	gq = float64(4.294967296e+09)
	b7 = base.F64_copysign(base.F64_sub(aa, base.F64_mul(base.F64_trunc(base.F64_mul(aa, float64(2.3283064365386963e-10))), gq)), aa)
	if base.F64_lt(b7, float64(0)) != 0 {
		goto cF
	}
	gr = b7
cG:
	cx = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(gr))
cE:
	cy = cx
	goto cx
cF:
	gr = base.F64_add(b7, gq)
	goto cG
f:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[344]))) = base.F64_convert_i32_u(cB)
	eD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = eD
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = eD
	mT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[344])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = mT
	Fn9424(m, b+6784, b+2928, af)
	a = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	mU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	vP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	aB = mU
	b8 = vP
	goto aL
bO:
	if F&4398046511104 == 0 {
		goto cH
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(F)), float64(2.251799813685248e+15))
	mS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	vO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	bS = mS
	gs = vO
cI:
	if base.I32_wrap_i64(bS) != 0 {
		aB = bS
		b8 = gs
		goto aL
	}
	goto f
cH:
	bS = int64(uint64(F)>>43) & 255
	gs = base.F64_convert_i32_u(base.I32_wrap_i64(F))
	goto cI
o:
	mX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = mX
	mY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247])))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = mY
	Fn7039(m, b+4208, l1, b+2880)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	eG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[347])))
	if 1 < uint64(eG+-1) {
		goto cJ
	}
	gv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	gw = float64(0)
	if base.F64_gt(gv, gw)|base.F64_lt(gv, gw) == 1 {
		goto aW
	}
	goto b
bP:
	if eF == 0 {
		goto o
	}
	mV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = mV
	mW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = mW
	hT = Fn10003(m, b+2896)
	a = m.M
	if hT != 0 {
		goto b
	}
	goto o
aW:
	eH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	cE = base.I32_wrap_i64(eH)
	if cE != 72 {
		goto cK
	}
	eI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[297])))
	if eI != 1 {
		bU = eI
		goto C
	}
	aD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[298])))
	if base.F64_gt(aD, float64(-1)) == 0 {
		goto aX
	}
	if base.F64_lt(aD, float64(4.294967296e+09)) == 0 {
		goto aX
	}
	p = base.I32_trunc_sat_f64_u(aD)
cL:
	if 2147483646 < uint32(p) {
		goto aY
	}
	if base.F64_ne(aD, base.F64_convert_i32_u(p)) != 0 {
		goto aY
	}
	vQ = *(*float64)(unsafe.Add(a, uint32(l4)))
	cG = base.I32_trunc_sat_f64_u(vQ)
	bl = c + cG
	hW = *(*int32)(unsafe.Add(a, uint32(bl)))
	if uint32(hW) <= uint32(p) {
		goto D
	}
	hX = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	if uint32(hX) <= uint32(p) {
		goto D
	}
	hY = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	G = *(*int64)(unsafe.Add(a, uint32(c+hY+p<<3)))
	if G == 0 {
		goto D
	}
	if 18444492273895866367 < uint64(G) {
		goto cM
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = G
E:
	eK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256]))) = eK
	nj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255]))) = nj
	if base.I32_wrap_i64(eK) != 0 {
		goto cN
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[348]))) = base.F64_convert_i32_u(cG)
	eL = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[343]))) = eL
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = eL
	nk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[348])))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = nk
	Fn9424(m, b+6784, b+2752, p)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	nl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256]))) = nl
	nm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255]))) = nm
cN:
	nn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252]))) = nn
	no = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251]))) = no
	ap = 1
F:
	eM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[292]))) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[291]))) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = eM
	Fn9551(m, b+6784, b+2736)
	a = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	np = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251]))) = np
	nq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252]))) = nq
	vR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[251])))
	cH = base.I32_trunc_sat_f64_u(vR)
	aZ = c + cH
	cI = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if cI < 1 {
		goto aZ
	}
	vS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[291])))
	cJ = base.I32_trunc_sat_f64_u(vS)
	bm = c + cJ
	cK = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[292])))
	cL = cI
	aq = 0
	bn = c
cO:
	if uint32(cL) <= uint32(aq) {
		goto G
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	if uint32(h4) <= uint32(aq) {
		goto G
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	H = *(*int64)(unsafe.Add(a, uint32(bn+h5)))
	if H == 0 {
		goto G
	}
	if 18444492273895866367 < uint64(H) {
		goto cP
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = H
H:
	eP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = eP
	nr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257]))) = nr
	if base.I32_wrap_i64(eP) != 0 {
		goto cQ
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = base.F64_convert_i32_u(cH)
	eQ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = eQ
	ns = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = ns
	Fn9424(m, b+4640, b+2720, aq)
	a = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
cQ:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256]))) = bc
	eR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255]))) = eR
	nt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = nt
	nu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260]))) = nu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[288]))) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287]))) = bc
	nv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281]))) = nv
	nw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[297])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[282]))) = nw
	if cK != 72 {
		goto cR
	}
	if bc != 1 {
		goto I
	}
	aE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[257])))
	if base.F64_gt(aE, float64(-1)) == 0 {
		goto a0
	}
	if base.F64_lt(aE, float64(4.294967296e+09)) == 0 {
		goto a0
	}
	q = base.I32_trunc_sat_f64_u(aE)
cS:
	if 2147483646 < uint32(q) {
		goto a1
	}
	if base.F64_ne(aE, base.F64_convert_i32_u(q)) != 0 {
		goto a1
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if uint32(h7) <= uint32(q) {
		goto J
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	if uint32(h8) <= uint32(q) {
		goto J
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	I = *(*int64)(unsafe.Add(a, uint32(c+h9+q<<3)))
	if I == 0 {
		goto J
	}
	if 18444492273895866367 < uint64(I) {
		goto cT
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = I
K:
	eT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[294]))) = eT
	nP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[293]))) = nP
	if base.I32_wrap_i64(eT) != 0 {
		goto cU
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = base.F64_convert_i32_u(cJ)
	eU = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = eU
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = eU
	nQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = nQ
	Fn9424(m, b+4528, b+2608, q)
	a = m.M
	id = m.ExcPending
	if id != 0 {
		goto a
	}
cU:
	nR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[294])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284]))) = nR
	nS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[293])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[283]))) = nS
L:
	nT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[297])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = nT
	nU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = nU
	nV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[283])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = nV
	nW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = nW
	Fn7044(m, b+4528, l1, b+2592, b+2576)
	a = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	eV = int64(*(*uint32)(unsafe.Add(a, uint32(b)+uint32(_consts[260]))))
	ig = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[287])))
	if ig != 1 {
		goto cV
	}
	bo = base.I32_wrap_i64(eV)
	if bo == 72 {
		goto cW
	}
	if bo == 81 {
		goto cX
	}
	if bo != 0 {
		goto cY
	}
	Fn10017(m, 42, 96824)
	a = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cJ:
	if eG == 0 {
		goto b
	}
	mZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[347])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = mZ
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = m0
	hV = Fn10003(m, b+2864)
	a = m.M
	if hV == 0 {
		goto b
	}
	goto aW
D:
	eJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = eJ
	goto E
C:
	nd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = nd
	ne = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = ne
	nf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = nf
	ng = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = ng
	Fn9878(m, b+6784, b+2816, b+2800)
	a = m.M
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	nh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252]))) = nh
	ni = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251]))) = ni
	ap = base.B2i32(bU == 1)
	goto F
cK:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[297])))
	if cE&-129 != 67 {
		bU = bT
		goto C
	}
	if bT != 1 {
		bU = bT
		goto C
	}
	m7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = m7
	m8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = m8
	m9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247])))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = m9
	na = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = na
	Fn9060(m, b+6784, b+2848, b+2832)
	a = m.M
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	nb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252]))) = nb
	nc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251]))) = nc
	ap = 1
	goto F
aX:
	if base.F64_gt(aD, float64(0)) != 0 {
		goto cZ
	}
	cF = 0
c0:
	p = cF
	goto cL
cZ:
	cF = -1
	goto c0
aY:
	m1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = m1
	m2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = m2
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247])))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = m3
	m4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = m4
	Fn9878(m, b+6784, b+2784, b+2768)
	a = m.M
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252]))) = m5
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251]))) = m6
	ap = 1
	goto F
cM:
	if G&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(G)), float64(2.251799813685248e+15))
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = int64(uint64(G)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = base.F64_convert_i32_u(base.I32_wrap_i64(G))
	goto E
j:
	bg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[257])))
	bV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258])))
	eZ = bV & 4294967295
	if eZ != 7 {
		goto c1
	}
	if base.I32_trunc_sat_f64_u(bg) == 0 {
		goto c2
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252]))) = bV
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[251]))) = bg
	e0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255]))) = e0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256]))) = e0
c3:
	o2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = o2
	o3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = o3
	Fn9115(m, b+6784, b+2208)
	a = m.M
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256]))) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255]))) = e3
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = e3
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = e2
	Fn10116(m, b+2192)
	a = m.M
	c4 = 0
c4:
	c5 = base.I32_trunc_sat_f64_u(bg)
	bs = c + c5
	h = 0
	e4 = eH
c5:
	if c4 == 0 {
		goto c6
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if c6 <= h {
		goto M
	}
	if uint32(c6) <= uint32(h) {
		goto N
	}
	iE = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	if uint32(iE) <= uint32(h) {
		goto N
	}
	iF = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	K = *(*int64)(unsafe.Add(a, uint32(c+iF+h<<3)))
	if K == 0 {
		goto N
	}
	if 18444492273895866367 < uint64(K) {
		goto c7
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = K
O:
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287]))) = e8
	pd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[288]))) = pd
	if base.I32_wrap_i64(e8) != 0 {
		goto c8
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = base.F64_convert_i32_u(c5)
	e9 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = e9
	pe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = pe
	Fn9424(m, b+6784, b+2128, h)
	a = m.M
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	pf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287]))) = pf
	pg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[288]))) = pg
c8:
	a2 = h + 1
	at = b + 4608
P:
	bW = *(*int64)(unsafe.Add(a, uint32(at)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260]))) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(at)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257]))) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[303]))) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[304]))) = bW
	c8 = base.I32_wrap_i64(e4)
	if c8 != 72 {
		goto c9
	}
	fa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[304])))
	if fa != 1 {
		bZ = fa
		goto Q
	}
	aI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[303])))
	if base.F64_gt(aI, float64(-1)) == 0 {
		goto a2
	}
	if base.F64_lt(aI, float64(4.294967296e+09)) == 0 {
		goto a2
	}
	s = base.I32_trunc_sat_f64_u(aI)
da:
	if 2147483646 < uint32(s) {
		goto a3
	}
	if base.F64_ne(aI, base.F64_convert_i32_u(s)) != 0 {
		goto a3
	}
	v0 = *(*float64)(unsafe.Add(a, uint32(l4)))
	da = base.I32_trunc_sat_f64_u(v0)
	bu = c + da
	iN = *(*int32)(unsafe.Add(a, uint32(bu)))
	if uint32(iN) <= uint32(s) {
		goto R
	}
	iO = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	if uint32(iO) <= uint32(s) {
		goto R
	}
	iP = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	N = *(*int64)(unsafe.Add(a, uint32(c+iP+s<<3)))
	if N == 0 {
		goto R
	}
	if 18444492273895866367 < uint64(N) {
		goto db
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = N
S:
	fc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[282]))) = fc
	pz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281]))) = pz
	if base.I32_wrap_i64(fc) != 0 {
		goto dc
	}
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = base.F64_convert_i32_u(da)
	fd = 72
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = fd
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = fd
	pA = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = pA
	Fn9424(m, b+6784, b+2016, s)
	a = m.M
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	pB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[282]))) = pB
	pC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281]))) = pC
dc:
	pD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[282])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287]))) = pD
	pE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[288]))) = pE
	au = 1
T:
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287])))
	if b0 == 0 {
		goto a4
	}
	gC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[288])))
	if b0 != 7 {
		goto dd
	}
	if base.I32_trunc_sat_f64_u(gC) == 0 {
		goto a4
	}
dd:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[282]))) = b0
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[281]))) = gC
de:
	fh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	do = base.I32_wrap_i64(fh)
	if do != 72 {
		goto df
	}
	if au == 0 {
		goto a5
	}
	aL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[303])))
	if base.F64_gt(aL, float64(-1)) == 0 {
		goto a6
	}
	if base.F64_lt(aL, float64(4.294967296e+09)) == 0 {
		goto a6
	}
	t = base.I32_trunc_sat_f64_u(aL)
dg:
	if 2147483646 < uint32(t) {
		goto a7
	}
	if base.F64_ne(aL, base.F64_convert_i32_u(t)) != 0 {
		goto a7
	}
	v6 = *(*float64)(unsafe.Add(a, uint32(l4)))
	dq = base.I32_trunc_sat_f64_u(v6)
	bx = c + dq
	i7 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if uint32(i7) <= uint32(t) {
		goto U
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	if uint32(i8) <= uint32(t) {
		goto U
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	O = *(*int64)(unsafe.Add(a, uint32(c+i9+t<<3)))
	if O == 0 {
		goto U
	}
	if 18444492273895866367 < uint64(O) {
		goto dh
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = O
V:
	fj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[282]))) = fj
	qE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281]))) = qE
	if base.I32_wrap_i64(fj) != 0 {
		goto di
	}
	*(*float64)(unsafe.Add(a, uint32(b)+4064)) = base.F64_convert_i32_u(dq)
	fk = 72
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = fk
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = fk
	qF = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = qF
	Fn9424(m, b+6784, b+1712, t)
	a = m.M
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	qG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[282]))) = qG
	qH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281]))) = qH
di:
	qI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[282])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287]))) = qI
	qJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[288]))) = qJ
W:
	qK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[288])))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = qK
	qL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287])))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = qL
	qM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = qM
	qN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = qN
	Fn7045(m, b+6784, b+1696, b+1680)
	a = m.M
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	h = a2
	e4 = fh
	goto c5
k:
	eX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260]))) = eX
	oY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = oY
	if base.I32_wrap_i64(eX) != 0 {
		goto dj
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = base.F64_convert_i32_u(c3)
	eY = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = eY
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = eY
	oZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = oZ
	Fn9424(m, b+4624, b+2224, r)
	a = m.M
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
dj:
	o0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = o0
	o1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257]))) = o1
	goto j
X:
	eW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = eW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = eW
	goto k
dk:
	Fn10017(m, 42, 96824)
	a = m.M
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	oA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[297])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = oA
	oB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = oB
	Fn9074(m, b+4144, b+2368)
	a = m.M
	it = m.ExcPending
	if it != 0 {
		goto a
	}
	oC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = oC
	oD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = oD
	oE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = oE
	oF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = oF
	Fn8736(m, b+6784, b+2352, b+2336)
	a = m.M
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[251]))) = k
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	gz = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[255]))) = gz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256]))) = base.I64_extend_i32_u(bq)
	if bq != 72 {
		goto dl
	}
	if ap == 0 {
		goto a8
	}
	aH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[298])))
	if base.F64_gt(aH, float64(-1)) == 0 {
		goto a9
	}
	if base.F64_lt(aH, float64(4.294967296e+09)) == 0 {
		goto a9
	}
	r = base.I32_trunc_sat_f64_u(aH)
dm:
	if 2147483646 < uint32(r) {
		goto ba
	}
	if base.F64_ne(aH, base.F64_convert_i32_u(r)) != 0 {
		goto ba
	}
	c3 = base.I32_trunc_sat_f64_u(gz)
	br = c + c3
	iv = *(*int32)(unsafe.Add(a, uint32(br)))
	if uint32(iv) <= uint32(r) {
		goto X
	}
	iw = *(*int32)(unsafe.Add(a, uint32(br)+8))
	if uint32(iw) <= uint32(r) {
		goto X
	}
	ix = *(*int32)(unsafe.Add(a, uint32(br)+4))
	J = *(*int64)(unsafe.Add(a, uint32(c+ix+r<<3)))
	if J == 0 {
		goto X
	}
	if 18444492273895866367 < uint64(J) {
		goto dn
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = J
	goto k
G:
	eO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = eO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = eO
	goto H
cP:
	if H&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(H)), float64(2.251799813685248e+15))
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = int64(uint64(H)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = base.F64_convert_i32_u(base.I32_wrap_i64(H))
	goto H
J:
	eS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = eS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = eS
	goto K
I:
	nJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = nJ
	nK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = nK
	nL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = nL
	nM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = nM
	Fn9878(m, b+6784, b+2672, b+2656)
	a = m.M
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	nN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284]))) = nN
	nO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[283]))) = nO
	goto L
cR:
	if cK&-129 != 67 {
		goto I
	}
	if bc != 1 {
		goto I
	}
	nD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = nD
	nE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = nE
	nF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257])))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = nF
	nG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258])))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = nG
	Fn9060(m, b+6784, b+2704, b+2688)
	a = m.M
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	nH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284]))) = nH
	nI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[283]))) = nI
	goto L
a0:
	if base.F64_gt(aE, float64(0)) != 0 {
		goto do
	}
	cM = 0
dp:
	q = cM
	goto cS
do:
	cM = -1
	goto dp
a1:
	nx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = nx
	ny = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = ny
	nz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = nz
	nA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = nA
	Fn9878(m, b+6784, b+2640, b+2624)
	a = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	nB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284]))) = nB
	nC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[283]))) = nC
	goto L
cT:
	if I&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(I)), float64(2.251799813685248e+15))
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = int64(uint64(I)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = base.F64_convert_i32_u(base.I32_wrap_i64(I))
	goto K
l:
	oy = *(*int64)(unsafe.Add(a, uint32(as)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[313]))) = oy
	oz = *(*int64)(unsafe.Add(a, uint32(as)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[314]))) = oz
	c0 = aq + 1
	c1 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if c0 < c1 {
		cL = c1
		aq = c0
		bn = bn + 8
		goto cO
	}
	goto aZ
cV:
	if eV == 0 {
		goto dk
	}
	oq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = oq
	or = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = or
	os = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = os
	ot = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = ot
	ou = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[293])))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = ou
	ov = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[294])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = ov
	Fn9292(m, b+6784, b+2560, b+2544, b+2528)
	a = m.M
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	ow = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[302]))) = ow
	ox = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[301]))) = ox
	as = b + 4480
	goto l
cY:
	ok = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = ok
	ol = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = ol
	om = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = om
	on = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = on
	oo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[293])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = oo
	op = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[294])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = op
	Fn9292(m, b+4496, b+2416, b+2400, b+2384)
	a = m.M
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	as = b + 4496
	goto l
cX:
	n9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[294])))
	if n9 != 1 {
		goto dq
	}
	vU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[293])))
	ab = vU
dr:
	aG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[288])))
	if base.F64_gt(aG, float64(-1)) == 0 {
		goto bb
	}
	if base.F64_lt(aG, float64(4.294967296e+09)) == 0 {
		goto bb
	}
	a1 = base.I32_trunc_sat_f64_u(aG)
ds:
	if base.F64_ne(aG, base.F64_convert_i32_u(a1)) != 0 {
		goto bc
	}
	vW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	cP = c + base.I32_trunc_sat_f64_u(vW)
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	if cQ != -1 {
		cX = cQ
		goto dt
	}
	oe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = oe
	of = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = of
	bp = b + 2496
	il = 0
	im = m.G0
	ar = im - 16
	m.G0 = ar
	cR = *(*int32)(unsafe.Add(a, _consts[44]))
	vX = *(*float64)(unsafe.Add(a, uint32(bp)))
	cS = cR + base.I32_trunc_sat_f64_u(vX)
	in = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	io = *(*int32)(unsafe.Add(a, uint32(cS)+8))
	ip = *(*int32)(unsafe.Add(a, uint32(in-io+cR)))
	if ip&2147483647 == 2147483646 {
		cW = il
		goto du
	}
	og = *(*int64)(unsafe.Add(a, uint32(bp)+8))
	*(*int64)(unsafe.Add(a, uint32(ar)+8)) = og
	oh = *(*int64)(unsafe.Add(a, uint32(bp)))
	*(*int64)(unsafe.Add(a, uint32(ar))) = oh
	cT = Fn9061(m, ar)
	a = m.M
	cU = 0
	if cU < cT {
		goto dv
	}
	cV = cU
dw:
	cW = cV
du:
	m.G0 = ar + 16
	cX = cW
dt:
	if uint32(cX) <= uint32(a1) {
		goto bc
	}
	iq = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	if base.F64_lt(base.F64_abs(ab), float64(9.223372036854776e+18)) == 0 {
		goto dx
	}
	cZ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ab))
dy:
	*(*uint8)(unsafe.Add(a, uint32(c+iq+a1)+4)) = uint8(cZ)
bc:
	oi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[294])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[300]))) = oi
	oj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[293])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[299]))) = oj
	as = b + 4496
	goto l
cW:
	vT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	aF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[288])))
	if base.F64_gt(aF, float64(-1)) == 0 {
		goto bd
	}
	if base.F64_lt(aF, float64(4.294967296e+09)) == 0 {
		goto bd
	}
	a0 = base.I32_trunc_sat_f64_u(aF)
dz:
	if 2147483646 < uint32(a0) {
		goto be
	}
	if base.F64_ne(aF, base.F64_convert_i32_u(a0)) != 0 {
		goto be
	}
	nX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[294])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = nX
	nY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[293])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = nY
	Fn10112(m, base.I32_trunc_sat_f64_u(vT), a0, b+2432)
	a = m.M
	nZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[294])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[302]))) = nZ
	n0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[293])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[301]))) = n0
dA:
	n7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[302])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[300]))) = n7
	n8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[301])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[299]))) = n8
	as = b + 4496
	goto l
bd:
	if base.F64_gt(aF, float64(0)) != 0 {
		goto dB
	}
	cN = 0
dC:
	a0 = cN
	goto dz
dB:
	cN = -1
	goto dC
be:
	n1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = n1
	n2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = n2
	n3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = n3
	n4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258])))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = n4
	n5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[293])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = n5
	n6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[294])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = n6
	Fn9292(m, b+4480, b+2480, b+2464, b+2448)
	a = m.M
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	goto dA
dq:
	ij = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[294])))
	if ij != 1 {
		goto dD
	}
	oa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[294])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = oa
	ob = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[293])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = ob
dE:
	vV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	ab = vV
	goto dr
dD:
	oc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[294])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = oc
	od = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[293])))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = od
	Fn9062(m, b+6784, b+2512)
	a = m.M
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	goto dE
bb:
	if base.F64_gt(aG, float64(0)) != 0 {
		goto dF
	}
	cO = 0
dG:
	a1 = cO
	goto ds
dF:
	cO = -1
	goto dG
dv:
	cV = cT
	goto dw
dx:
	if 9218868437227405311 < base.I64_reinterpret_f64(ab)&9223372036854775807 {
		cY = 0
		goto dH
	}
	gx = float64(4.294967296e+09)
	b9 = base.F64_copysign(base.F64_sub(ab, base.F64_mul(base.F64_trunc(base.F64_mul(ab, float64(2.3283064365386963e-10))), gx)), ab)
	if base.F64_lt(b9, float64(0)) != 0 {
		goto dI
	}
	gy = b9
dJ:
	cY = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(gy))
dH:
	cZ = cY
	goto dy
dI:
	gy = base.F64_add(b9, gx)
	goto dJ
a8:
	oS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = oS
	oT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = oT
	oU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = oU
	oV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[297])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = oV
	Fn9878(m, b+6784, b+2288, b+2272)
	a = m.M
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	oW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = oW
	oX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257]))) = oX
	goto j
dl:
	if base.B2i32(bq&127 == 67)&ap != 1 {
		goto a8
	}
	oM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = oM
	oN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = oN
	oO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = oO
	oP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[297])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = oP
	Fn9060(m, b+6784, b+2320, b+2304)
	a = m.M
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	oQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = oQ
	oR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257]))) = oR
	goto j
a9:
	if base.F64_gt(aH, float64(0)) != 0 {
		goto dK
	}
	c2 = 0
dL:
	r = c2
	goto dm
dK:
	c2 = -1
	goto dL
ba:
	oG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255])))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = oG
	oH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256])))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = oH
	oI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = oI
	oJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[297])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = oJ
	Fn9878(m, b+6784, b+2256, b+2240)
	a = m.M
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	oK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = oK
	oL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257]))) = oL
	goto j
dn:
	if J&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(J)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = int64(uint64(J)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = base.F64_convert_i32_u(base.I32_wrap_i64(J))
	goto k
c2:
	qO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = qO
	qP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = qP
	qQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = qQ
	qR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = qR
	Fn7045(m, b+6784, b+1664, b+1648)
	a = m.M
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	goto b
c1:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252]))) = bV
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[251]))) = bg
	e1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255]))) = e1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256]))) = e1
	if eZ == 72 {
		c4 = 1
		goto c4
	}
	goto c3
N:
	e7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = e7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = e7
	goto O
M:
	pa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256])))
	if pa != 0 {
		goto dM
	}
	vZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[255])))
	if base.I32_trunc_sat_f64_u(vZ) == 0 {
		goto b
	}
dM:
	Fn10117(m)
	a = m.M
	pb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = pb
	pc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = pc
	Fn9116(m, b+6784, b+2144)
	a = m.M
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	goto b
c6:
	o4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = o4
	o5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = o5
	Fn9207(m, b+6784, b+2176)
	a = m.M
	iG = m.ExcPending
	if iG != 0 {
		goto a
	}
	o6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[302]))) = o6
	o7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[301]))) = o7
	vY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[255])))
	bt = c + base.I32_trunc_sat_f64_u(vY)
	iH = *(*int32)(unsafe.Add(a, uint32(bt)))
	if uint32(iH) < 3 {
		goto Y
	}
	iI = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	if uint32(iI) <= 2 {
		goto Y
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	L = *(*int64)(unsafe.Add(a, uint32(c+iJ)+16))
	if L == 0 {
		goto Y
	}
	if 18444492273895866367 < uint64(L) {
		goto dN
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = L
Z:
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	if 1 < uint64(e6+-1) {
		goto dO
	}
	gA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	gB = float64(0)
	if base.F64_gt(gA, gB)|base.F64_lt(gA, gB) != 1 {
		a2 = h
		at = b + 4480
		goto P
	}
	goto M
c7:
	if K&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(K)), float64(2.251799813685248e+15))
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = int64(uint64(K)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = base.F64_convert_i32_u(base.I32_wrap_i64(K))
	goto O
Y:
	e5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = e5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = e5
	goto Z
dN:
	if L&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(L)), float64(2.251799813685248e+15))
		goto Z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = int64(uint64(L)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = base.F64_convert_i32_u(base.I32_wrap_i64(L))
	goto Z
dO:
	c7 = b + 4480
	if e6 == 0 {
		a2 = h
		at = c7
		goto P
	}
	o8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = o8
	o9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = o9
	iK = Fn10003(m, b+2160)
	a = m.M
	if iK == 0 {
		a2 = h
		at = c7
		goto P
	}
	goto M
R:
	fb = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = fb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = fb
	goto S
Q:
	pt = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = pt
	pu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = pu
	pv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = pv
	pw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = pw
	Fn9878(m, b+6784, b+2080, b+2064)
	a = m.M
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	px = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287]))) = px
	py = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[288]))) = py
	au = base.B2i32(bZ == 1)
	goto T
c9:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[304])))
	if c8&-129 != 67 {
		bZ = bY
		goto Q
	}
	if bY != 1 {
		bZ = bY
		goto Q
	}
	pn = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = pn
	po = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = po
	pp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = pp
	pq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = pq
	Fn9060(m, b+6784, b+2112, b+2096)
	a = m.M
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	pr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287]))) = pr
	ps = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[288]))) = ps
	au = 1
	goto T
a2:
	if base.F64_gt(aI, float64(0)) != 0 {
		goto dP
	}
	c9 = 0
dQ:
	s = c9
	goto da
dP:
	c9 = -1
	goto dQ
a3:
	ph = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = ph
	pi = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = pi
	pj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = pj
	pk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = pk
	Fn9878(m, b+6784, b+2048, b+2032)
	a = m.M
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	pl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287]))) = pl
	pm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[288]))) = pm
	au = 1
	goto T
db:
	if N&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(N)), float64(2.251799813685248e+15))
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = int64(uint64(N)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = base.F64_convert_i32_u(base.I32_wrap_i64(N))
	goto S
U:
	fi = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = fi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = fi
	goto V
dR:
	Fn10017(m, 42, 96824)
	a = m.M
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	pF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[293]))) = pF
	pG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[294]))) = pG
	pH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284]))) = pH
	pI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[283]))) = pI
	Fn9120(m, b+4512, 2)
	a = m.M
	fe = int64(*(*uint32)(unsafe.Add(a, uint32(b)+uint32(_consts[284]))))
	iU = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[294])))
	if iU != 1 {
		goto dS
	}
	bv = base.I32_wrap_i64(fe)
	if bv == 72 {
		goto dT
	}
	if bv == 81 {
		goto dU
	}
	if bv != 0 {
		goto dV
	}
	Fn10017(m, 42, 96824)
	a = m.M
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ff = *(*int64)(unsafe.Add(a, uint32(aw)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[300]))) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(aw)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[299]))) = fg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281]))) = fg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[282]))) = ff
	goto de
dS:
	if fe == 0 {
		goto dR
	}
	qe = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = qe
	qf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = qf
	qg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = qg
	qh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = qh
	qi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[314])))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = qi
	qj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[313])))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = qj
	Fn9292(m, b+6784, b+2000, b+1984, b+1968)
	a = m.M
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	qk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[306]))) = qk
	ql = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[305]))) = ql
	aw = b + 4448
	goto m
dV:
	p6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = p6
	p7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = p7
	p8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = p8
	p9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = p9
	qa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[314])))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = qa
	qb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[313])))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = qb
	Fn9292(m, b+6784, b+1856, b+1840, b+1824)
	a = m.M
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
	qc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[302]))) = qc
	qd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[301]))) = qd
	aw = b + 4480
	goto m
dU:
	pV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[313])))
	if pV != 1 {
		goto dW
	}
	v2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[314])))
	ac = v2
dX:
	aK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[293])))
	if base.F64_gt(aK, float64(-1)) == 0 {
		goto bf
	}
	if base.F64_lt(aK, float64(4.294967296e+09)) == 0 {
		goto bf
	}
	a4 = base.I32_trunc_sat_f64_u(aK)
dY:
	if base.F64_ne(aK, base.F64_convert_i32_u(a4)) != 0 {
		goto bg
	}
	v4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[283])))
	dd = c + base.I32_trunc_sat_f64_u(v4)
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	if de != -1 {
		dl = de
		goto dZ
	}
	p0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = p0
	p1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = p1
	bw = b + 1936
	iZ = 0
	i0 = m.G0
	av = i0 - 16
	m.G0 = av
	df = *(*int32)(unsafe.Add(a, _consts[44]))
	v5 = *(*float64)(unsafe.Add(a, uint32(bw)))
	dg = df + base.I32_trunc_sat_f64_u(v5)
	i1 = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	i2 = *(*int32)(unsafe.Add(a, uint32(dg)+8))
	i3 = *(*int32)(unsafe.Add(a, uint32(i1-i2+df)))
	if i3&2147483647 == 2147483646 {
		dk = iZ
		goto d0
	}
	p2 = *(*int64)(unsafe.Add(a, uint32(bw)+8))
	*(*int64)(unsafe.Add(a, uint32(av)+8)) = p2
	p3 = *(*int64)(unsafe.Add(a, uint32(bw)))
	*(*int64)(unsafe.Add(a, uint32(av))) = p3
	dh = Fn9061(m, av)
	a = m.M
	di = 0
	if di < dh {
		goto d1
	}
	dj = di
d2:
	dk = dj
d0:
	m.G0 = av + 16
	dl = dk
dZ:
	if uint32(dl) <= uint32(a4) {
		goto bg
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	if base.F64_lt(base.F64_abs(ac), float64(9.223372036854776e+18)) == 0 {
		goto d3
	}
	dn = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ac))
d4:
	*(*uint8)(unsafe.Add(a, uint32(c+i4+a4)+4)) = uint8(dn)
bg:
	p4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[313])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[302]))) = p4
	p5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[314])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[301]))) = p5
	aw = b + 4480
	goto m
dT:
	v1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[283])))
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[293])))
	if base.F64_gt(aJ, float64(-1)) == 0 {
		goto bh
	}
	if base.F64_lt(aJ, float64(4.294967296e+09)) == 0 {
		goto bh
	}
	a3 = base.I32_trunc_sat_f64_u(aJ)
d5:
	if 2147483646 < uint32(a3) {
		goto bi
	}
	if base.F64_ne(aJ, base.F64_convert_i32_u(a3)) != 0 {
		goto bi
	}
	pJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[313])))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = pJ
	pK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[314])))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = pK
	Fn10112(m, base.I32_trunc_sat_f64_u(v1), a3, b+1872)
	a = m.M
	pL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[313])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[306]))) = pL
	pM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[314])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[305]))) = pM
d6:
	pT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[306])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[302]))) = pT
	pU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[305])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[301]))) = pU
	aw = b + 4480
	goto m
bh:
	if base.F64_gt(aJ, float64(0)) != 0 {
		goto d7
	}
	db = 0
d8:
	a3 = db
	goto d5
d7:
	db = -1
	goto d8
bi:
	pN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = pN
	pO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = pO
	pP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = pP
	pQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = pQ
	pR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[314])))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = pR
	pS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[313])))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = pS
	Fn9292(m, b+4448, b+1920, b+1904, b+1888)
	a = m.M
	iW = m.ExcPending
	if iW != 0 {
		goto a
	}
	goto d6
dW:
	iX = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[313])))
	if iX != 1 {
		goto d9
	}
	pW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[313])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = pW
	pX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[314])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = pX
ea:
	v3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	ac = v3
	goto dX
d9:
	pY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[313])))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = pY
	pZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[314])))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = pZ
	Fn9062(m, b+6784, b+1952)
	a = m.M
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	goto ea
bf:
	if base.F64_gt(aK, float64(0)) != 0 {
		goto eb
	}
	dc = 0
ec:
	a4 = dc
	goto dY
eb:
	dc = -1
	goto ec
d1:
	dj = dh
	goto d2
d3:
	if 9218868437227405311 < base.I64_reinterpret_f64(ac)&9223372036854775807 {
		dm = 0
		goto ed
	}
	gD = float64(4.294967296e+09)
	ca = base.F64_copysign(base.F64_sub(ac, base.F64_mul(base.F64_trunc(base.F64_mul(ac, float64(2.3283064365386963e-10))), gD)), ac)
	if base.F64_lt(ca, float64(0)) != 0 {
		goto ee
	}
	gE = ca
ef:
	dm = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(gE))
ed:
	dn = dm
	goto d4
ee:
	gE = base.F64_add(ca, gD)
	goto ef
a5:
	qy = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = qy
	qz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = qz
	qA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[303])))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = qA
	qB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[304])))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = qB
	Fn9878(m, b+6784, b+1776, b+1760)
	a = m.M
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	qC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287]))) = qC
	qD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[288]))) = qD
	goto W
df:
	if base.B2i32(do&-129 == 67)&au != 1 {
		goto a5
	}
	qs = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = qs
	qt = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = qt
	qu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[303])))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = qu
	qv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[304])))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = qv
	Fn9060(m, b+6784, b+1808, b+1792)
	a = m.M
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	qw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287]))) = qw
	qx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[288]))) = qx
	goto W
a6:
	if base.F64_gt(aL, float64(0)) != 0 {
		goto eg
	}
	dp = 0
eh:
	t = dp
	goto dg
eg:
	dp = -1
	goto eh
a7:
	qm = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = qm
	qn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = qn
	qo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[303])))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = qo
	qp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[304])))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = qp
	Fn9878(m, b+6784, b+1744, b+1728)
	a = m.M
	ja = m.ExcPending
	if ja != 0 {
		goto a
	}
	qq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287]))) = qq
	qr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[288]))) = qr
	goto W
dh:
	if O&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(O)), float64(2.251799813685248e+15))
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = int64(uint64(O)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = base.F64_convert_i32_u(base.I32_wrap_i64(O))
	goto V
g:
	*(*float64)(unsafe.Add(a, uint32(b)+4048)) = base.F64_convert_i32_u(dt)
	fl = 72
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = fl
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = fl
	qV = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = qV
	Fn9424(m, b+6784, b+1616, ag)
	a = m.M
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	qW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	v9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	aC = qW
	cb = v9
	goto aM
bS:
	if P&4398046511104 == 0 {
		goto ei
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(P)), float64(2.251799813685248e+15))
	qU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	v8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	b1 = qU
	gF = v8
ej:
	if base.I32_wrap_i64(b1) != 0 {
		aC = b1
		cb = gF
		goto aM
	}
	goto g
ei:
	b1 = int64(uint64(P)>>43) & 255
	gF = base.F64_convert_i32_u(base.I32_wrap_i64(P))
	goto ej
p:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[251]))) = k
	by = int32(*(*uint8)(unsafe.Add(a, uint32(e)+64)))
	gI = *(*float64)(unsafe.Add(a, uint32(e)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[255]))) = gI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256]))) = base.I64_extend_i32_u(by)
	if by != 72 {
		goto ek
	}
	fo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[312])))
	if fo != 1 {
		b3 = fo
		goto aa
	}
	aM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[311])))
	if base.F64_gt(aM, float64(-1)) == 0 {
		goto bj
	}
	if base.F64_lt(aM, float64(4.294967296e+09)) == 0 {
		goto bj
	}
	u = base.I32_trunc_sat_f64_u(aM)
el:
	if 2147483646 < uint32(u) {
		goto bk
	}
	if base.F64_ne(aM, base.F64_convert_i32_u(u)) != 0 {
		goto bk
	}
	dx = base.I32_trunc_sat_f64_u(gI)
	bz = c + dx
	jo = *(*int32)(unsafe.Add(a, uint32(bz)))
	if uint32(jo) <= uint32(u) {
		goto ab
	}
	jp = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	if uint32(jp) <= uint32(u) {
		goto ab
	}
	jq = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	Q = *(*int64)(unsafe.Add(a, uint32(c+jq+u<<3)))
	if Q == 0 {
		goto ab
	}
	if 18444492273895866367 < uint64(Q) {
		goto em
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = Q
ac:
	fq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260]))) = fq
	rh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = rh
	if base.I32_wrap_i64(fq) != 0 {
		goto en
	}
	*(*float64)(unsafe.Add(a, uint32(b)+4032)) = base.F64_convert_i32_u(dx)
	fr = 72
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = fr
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = fr
	ri = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ri
	Fn9424(m, b+6784, b+1472, u)
	a = m.M
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
	rj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260]))) = rj
	rk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = rk
en:
	rl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = rl
	rm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257]))) = rm
	j = 1
ad:
	fs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251]))) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252]))) = ft
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[255]))) = k
	rn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258])))
	wa = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[257])))
	wb = *(*float64)(unsafe.Add(a, uint32(e)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+4016)) = wb
	fu = int64(*(*uint8)(unsafe.Add(a, uint32(e)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = fu
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = fu
	ro = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ro
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = fs
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ft
	Fn8774(m, b+6784, b+1456, b+1440)
	a = m.M
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	wc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	if base.F64_eq(wc, float64(0)) != 0 {
		goto eo
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[257]))) = k
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+80)))
	gJ = *(*float64)(unsafe.Add(a, uint32(e)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = gJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260]))) = base.I64_extend_i32_u(bA)
	if bA != 72 {
		goto ep
	}
	if j == 0 {
		goto bl
	}
	aN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[311])))
	if base.F64_gt(aN, float64(-1)) == 0 {
		goto bm
	}
	if base.F64_lt(aN, float64(4.294967296e+09)) == 0 {
		goto bm
	}
	v = base.I32_trunc_sat_f64_u(aN)
eq:
	if 2147483646 < uint32(v) {
		goto bn
	}
	if base.F64_ne(aN, base.F64_convert_i32_u(v)) != 0 {
		goto bn
	}
	dz = base.I32_trunc_sat_f64_u(gJ)
	bB = c + dz
	jw = *(*int32)(unsafe.Add(a, uint32(bB)))
	if uint32(jw) <= uint32(v) {
		goto ae
	}
	jx = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	if uint32(jx) <= uint32(v) {
		goto ae
	}
	jy = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	R = *(*int64)(unsafe.Add(a, uint32(c+jy+v<<3)))
	if R == 0 {
		goto ae
	}
	if 18444492273895866367 < uint64(R) {
		goto er
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = R
af:
	fI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[282]))) = fI
	sz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281]))) = sz
	if base.I32_wrap_i64(fI) != 0 {
		goto es
	}
	*(*float64)(unsafe.Add(a, uint32(b)+4000)) = base.F64_convert_i32_u(dz)
	fJ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = fJ
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = fJ
	sA = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = sA
	Fn9424(m, b+6784, b+992, v)
	a = m.M
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	sB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[282]))) = sB
	sC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281]))) = sC
es:
	sD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[282])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287]))) = sD
	sE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[288]))) = sE
ag:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[257]))) = k
	fK = int64(*(*uint8)(unsafe.Add(a, uint32(e)+96)))
	wh = *(*float64)(unsafe.Add(a, uint32(e)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = wh
	be = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = be
	fL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = fL
	fM = 4691128619752226816
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = fM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260]))) = fK
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = fK
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = be
	sF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = sF
	sG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[311])))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = sG
	sH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[312])))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = sH
	sI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287])))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = sI
	sJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[288])))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = sJ
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = fL
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = fM
	Fn9933(m, b+6784, b+976, b+960, b+944, b+928, b+912)
	a = m.M
	jT = m.ExcPending
	if jT != 0 {
		goto a
	}
	dE = 0
	bG = Fn10106(m, dE, 2)
	a = m.M
	sK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287])))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = sK
	sL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[288])))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = sL
	Fn10109(m, bG, dE, b+896)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+bG))) = 1
	fN = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = fN
	gN = base.F64_convert_i32_u(bG)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = gN
	fO = fN
	gO = gN
et:
	sM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = sM
	sN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = sN
	jU = Fn10003(m, b+880)
	a = m.M
	if jU == 0 {
		goto c
	}
	b5 = fO
	cc = gO
eu:
	ax = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	jV = base.B2i32(ax != 72)
	if ax != 72 {
		goto ev
	}
	if j == 0 {
		goto bo
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[311])))
	if base.F64_gt(aQ, float64(-1)) == 0 {
		goto bp
	}
	if base.F64_lt(aQ, float64(4.294967296e+09)) == 0 {
		goto bp
	}
	y = base.I32_trunc_sat_f64_u(aQ)
ew:
	if 2147483646 < uint32(y) {
		goto bq
	}
	if base.F64_ne(aQ, base.F64_convert_i32_u(y)) != 0 {
		goto bq
	}
	wi = *(*float64)(unsafe.Add(a, uint32(l4)))
	dG = base.I32_trunc_sat_f64_u(wi)
	bH = c + dG
	jW = *(*int32)(unsafe.Add(a, uint32(bH)))
	if uint32(jW) <= uint32(y) {
		goto ah
	}
	jX = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	if uint32(jX) <= uint32(y) {
		goto ah
	}
	jY = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	U = *(*int64)(unsafe.Add(a, uint32(c+jY+y<<3)))
	if U == 0 {
		goto ah
	}
	if 18444492273895866367 < uint64(U) {
		goto ex
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = U
ai:
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256]))) = fQ
	s6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255]))) = s6
	if base.I32_wrap_i64(fQ) != 0 {
		goto ey
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = base.F64_convert_i32_u(dG)
	fR = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = fR
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = fR
	s7 = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = s7
	Fn9424(m, b+6784, b+768, y)
	a = m.M
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	s8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256]))) = s8
	s9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255]))) = s9
ey:
	ta = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252]))) = ta
	tb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251]))) = tb
aj:
	tc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[310]))) = tc
	td = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[309]))) = td
	te = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[311])))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = te
	tf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[312])))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = tf
	Fn9074(m, b+3856, b+752)
	a = m.M
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
	tg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = tg
	th = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = th
	ti = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ti
	tj = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = tj
	Fn8736(m, b+6784, b+736, b+720)
	a = m.M
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[251]))) = cc
	fS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255]))) = fS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256]))) = fS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252]))) = b5
	fT = b5 & 4294967295
	if fT == 72 {
		goto ez
	}
	tk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251])))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = tk
	tl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252])))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = tl
	Fn9115(m, b+6784, b+704)
	a = m.M
	j5 = m.ExcPending
	if j5 != 0 {
		goto a
	}
	fU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256]))) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255]))) = fV
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fV
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = fU
	Fn10116(m, b+688)
	a = m.M
ez:
	dH = base.I32_trunc_sat_f64_u(cc)
	bI = c + dH
	f = 0
ak:
	if fT != 72 {
		goto eA
	}
	dI = *(*int32)(unsafe.Add(a, uint32(bI)))
	if dI <= f {
		goto al
	}
	if uint32(dI) <= uint32(f) {
		goto am
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	if uint32(j6) <= uint32(f) {
		goto am
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	V = *(*int64)(unsafe.Add(a, uint32(c+j7+f<<3)))
	if V == 0 {
		goto am
	}
	if 18444492273895866367 < uint64(V) {
		goto eB
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = V
an:
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287]))) = fZ
	tv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[288]))) = tv
	if base.I32_wrap_i64(fZ) != 0 {
		goto eC
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3840)) = base.F64_convert_i32_u(dH)
	f0 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = f0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = f0
	tw = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = tw
	Fn9424(m, b+6784, b+624, f)
	a = m.M
	ke = m.ExcPending
	if ke != 0 {
		goto a
	}
	tx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287]))) = tx
	ty = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[288]))) = ty
eC:
	ah = f + 1
	ay = b + 4608
ao:
	f1 = *(*int64)(unsafe.Add(a, uint32(ay)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = f1
	bf = *(*int64)(unsafe.Add(a, uint32(ay)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260]))) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257]))) = f1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = bf
	if ax != 72 {
		goto eD
	}
	if bf != 1 {
		goto ap
	}
	aR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	if base.F64_gt(aR, float64(-1)) == 0 {
		goto br
	}
	if base.F64_lt(aR, float64(4.294967296e+09)) == 0 {
		goto br
	}
	z = base.I32_trunc_sat_f64_u(aR)
eE:
	if 2147483646 < uint32(z) {
		goto bs
	}
	if base.F64_ne(aR, base.F64_convert_i32_u(z)) != 0 {
		goto bs
	}
	wl = *(*float64)(unsafe.Add(a, uint32(l4)))
	dM = base.I32_trunc_sat_f64_u(wl)
	bK = c + dM
	kf = *(*int32)(unsafe.Add(a, uint32(bK)))
	if uint32(kf) <= uint32(z) {
		goto aq
	}
	kg = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	if uint32(kg) <= uint32(z) {
		goto aq
	}
	kh = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	X = *(*int64)(unsafe.Add(a, uint32(c+kh+z<<3)))
	if X == 0 {
		goto aq
	}
	if 18444492273895866367 < uint64(X) {
		goto eF
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = X
ar:
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[282]))) = f3
	tR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281]))) = tR
	if base.I32_wrap_i64(f3) != 0 {
		goto eG
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3808)) = base.F64_convert_i32_u(dM)
	f4 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = f4
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = f4
	tS = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = tS
	Fn9424(m, b+6784, b+512, z)
	a = m.M
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	tT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[282]))) = tT
	tU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281]))) = tU
eG:
	tV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[282])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287]))) = tV
	tW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[288]))) = tW
as:
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287])))
	if 1 < uint64(f5+-1) {
		goto eH
	}
	gR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[288])))
	gS = float64(0)
	if base.F64_gt(gR, gS)|base.F64_lt(gR, gS) == 1 {
		goto bt
	}
bu:
	t3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281]))) = t3
	t4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[282]))) = t4
	t5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287]))) = t5
	t6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[288]))) = t6
	dN = b + 6784
	Fn9120(m, dN, 2)
	a = m.M
	t7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284]))) = t7
	t8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[283]))) = t8
	a6 = Fn10049(m, ji, 72)
	a = m.M
	a7 = c + a6
	*(*int64)(unsafe.Add(a, uint32(a7)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = a6 + 16
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(a7))) = dO
	t9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[310])))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = t9
	ua = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[309])))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ua
	Fn10109(m, a6, dO, b+448)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a7))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3792)) = base.F64_convert_i32_u(a6)
	f6 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = f6
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = f6
	ub = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[283])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ub
	uc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = uc
	ud = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ud
	Fn9309(m, dN, b+432, b+416)
	a = m.M
	ko = m.ExcPending
	if ko != 0 {
		goto a
	}
	ue = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[294]))) = ue
	uf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[293]))) = uf
	f7 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+uint32(_consts[287]))))
	kp = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[282])))
	if kp != 1 {
		goto eI
	}
	bL = base.I32_wrap_i64(f7)
	if bL == 72 {
		goto eJ
	}
	if bL == 81 {
		goto eK
	}
	if bL != 0 {
		goto eL
	}
	Fn10017(m, 42, 96824)
	a = m.M
	kq = m.ExcPending
	if kq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	if fn == 0 {
		goto p
	}
	qX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = qX
	qY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = qY
	jn = Fn10003(m, b+1584)
	a = m.M
	if jn != 0 {
		goto c
	}
	goto p
ab:
	fp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = fp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = fp
	goto ac
aa:
	rb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255])))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = rb
	rc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256])))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = rc
	rd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247])))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = rd
	re = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = re
	Fn9878(m, b+6784, b+1536, b+1520)
	a = m.M
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
	rf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = rf
	rg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257]))) = rg
	j = base.B2i32(b3 == 1)
	goto ad
ek:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[312])))
	if by&127 != 67 {
		b3 = b2
		goto aa
	}
	if b2 != 1 {
		b3 = b2
		goto aa
	}
	q5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255])))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = q5
	q6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256])))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = q6
	q7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247])))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = q7
	q8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = q8
	Fn9060(m, b+6784, b+1568, b+1552)
	a = m.M
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	q9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = q9
	ra = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257]))) = ra
	j = 1
	goto ad
bj:
	if base.F64_gt(aM, float64(0)) != 0 {
		goto eM
	}
	dw = 0
eN:
	u = dw
	goto el
eM:
	dw = -1
	goto eN
bk:
	qZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255])))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = qZ
	q0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256])))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = q0
	q1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247])))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = q1
	q2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = q2
	Fn9878(m, b+6784, b+1504, b+1488)
	a = m.M
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	q3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = q3
	q4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257]))) = q4
	j = 1
	goto ad
em:
	if Q&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(Q)), float64(2.251799813685248e+15))
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = int64(uint64(Q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = base.F64_convert_i32_u(base.I32_wrap_i64(Q))
	goto ac
ae:
	fH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = fH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = fH
	goto af
eo:
	fv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257]))) = fw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = k
	wd = *(*float64)(unsafe.Add(a, uint32(e)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+3952)) = wd
	fx = int64(*(*uint8)(unsafe.Add(a, uint32(e)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = fx
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = fx
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = fw
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = fv
	rH = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = rH
	Fn8774(m, b+6784, b+1424, b+1408)
	a = m.M
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
	we = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	if base.F64_eq(we, float64(0)) != 0 {
		aj = rn
		al = wa
		goto eO
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[288]))) = k
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+112)))
	gK = *(*float64)(unsafe.Add(a, uint32(e)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[281]))) = gK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[282]))) = base.I64_extend_i32_u(bC)
	if bC != 72 {
		goto eP
	}
	if j == 0 {
		goto bv
	}
	aO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[311])))
	if base.F64_gt(aO, float64(-1)) == 0 {
		goto bw
	}
	if base.F64_lt(aO, float64(4.294967296e+09)) == 0 {
		goto bw
	}
	w = base.I32_trunc_sat_f64_u(aO)
eQ:
	if 2147483646 < uint32(w) {
		goto bx
	}
	if base.F64_ne(aO, base.F64_convert_i32_u(w)) != 0 {
		goto bx
	}
	dB = base.I32_trunc_sat_f64_u(gK)
	bD = c + dB
	jD = *(*int32)(unsafe.Add(a, uint32(bD)))
	if uint32(jD) <= uint32(w) {
		goto at
	}
	jE = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	if uint32(jE) <= uint32(w) {
		goto at
	}
	jF = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	S = *(*int64)(unsafe.Add(a, uint32(c+jF+w<<3)))
	if S == 0 {
		goto at
	}
	if 18444492273895866367 < uint64(S) {
		goto eR
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = S
au:
	fz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[294]))) = fz
	r0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[293]))) = r0
	if base.I32_wrap_i64(fz) != 0 {
		goto eS
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3936)) = base.F64_convert_i32_u(dB)
	fA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = fA
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = fA
	r1 = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = r1
	Fn9424(m, b+6784, b+1296, w)
	a = m.M
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	r2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[294]))) = r2
	r3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[293]))) = r3
eS:
	r4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[294])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284]))) = r4
	r5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[293])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[283]))) = r5
av:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[288]))) = k
	fB = int64(*(*uint8)(unsafe.Add(a, uint32(e)+96)))
	wf = *(*float64)(unsafe.Add(a, uint32(e)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[281]))) = wf
	bd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = bd
	fC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = fC
	fD = 4691128619752226816
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = fD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[282]))) = fB
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = fB
	r6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = r6
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284])))
	aP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[283])))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bd
	r7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[311])))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = r7
	r8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[312])))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = r8
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = b4
	r9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[283])))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = r9
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = fC
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = fD
	Fn9933(m, b+6784, b+1280, b+1264, b+1248, b+1232, b+1216)
	a = m.M
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[288]))) = k
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(e)+64)))
	gL = *(*float64)(unsafe.Add(a, uint32(e)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[281]))) = gL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[282]))) = base.I64_extend_i32_u(bE)
	if bE != 72 {
		goto eT
	}
	if b4 != 1 {
		goto aw
	}
	if base.F64_gt(aP, float64(-1)) == 0 {
		goto by
	}
	if base.F64_lt(aP, float64(4.294967296e+09)) == 0 {
		goto by
	}
	x = base.I32_trunc_sat_f64_u(aP)
eU:
	if 2147483646 < uint32(x) {
		goto bz
	}
	if base.F64_ne(aP, base.F64_convert_i32_u(x)) != 0 {
		goto bz
	}
	dD = base.I32_trunc_sat_f64_u(gL)
	bF = c + dD
	jL = *(*int32)(unsafe.Add(a, uint32(bF)))
	if uint32(jL) <= uint32(x) {
		goto ax
	}
	jM = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	if uint32(jM) <= uint32(x) {
		goto ax
	}
	jN = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	T = *(*int64)(unsafe.Add(a, uint32(c+jN+x<<3)))
	if T == 0 {
		goto ax
	}
	if 18444492273895866367 < uint64(T) {
		goto eV
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = T
ay:
	fF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[294]))) = fF
	ss = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[293]))) = ss
	if base.I32_wrap_i64(fF) != 0 {
		goto eW
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3888)) = base.F64_convert_i32_u(dD)
	fG = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = fG
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = fG
	st = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = st
	Fn9424(m, b+6784, b+1104, x)
	a = m.M
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	su = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[294]))) = su
	sv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[293]))) = sv
eW:
	sw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[294])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284]))) = sw
	sx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[293])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[283]))) = sx
az:
	sy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284])))
	wg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[283])))
	aj = sy
	al = wg
eO:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = aj
	if 1 < uint64(aj+-1) {
		goto eX
	}
	gM = float64(0)
	if base.F64_gt(al, gM)|base.F64_lt(al, gM) != 1 {
		goto c
	}
	b5 = aj
	cc = al
	goto eu
bl:
	rB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = rB
	rC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = rC
	rD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247])))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = rD
	rE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = rE
	Fn9878(m, b+6784, b+1056, b+1040)
	a = m.M
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	rF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287]))) = rF
	rG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[288]))) = rG
	goto ag
ep:
	if base.B2i32(bA&127 == 67)&j != 1 {
		goto bl
	}
	rv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = rv
	rw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = rw
	rx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247])))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = rx
	ry = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ry
	Fn9060(m, b+6784, b+1088, b+1072)
	a = m.M
	jA = m.ExcPending
	if jA != 0 {
		goto a
	}
	rz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287]))) = rz
	rA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[288]))) = rA
	goto ag
bm:
	if base.F64_gt(aN, float64(0)) != 0 {
		goto eY
	}
	dy = 0
eZ:
	v = dy
	goto eq
eY:
	dy = -1
	goto eZ
bn:
	rp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = rp
	rq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = rq
	rr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247])))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = rr
	rs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = rs
	Fn9878(m, b+6784, b+1024, b+1008)
	a = m.M
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	rt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287]))) = rt
	ru = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[288]))) = ru
	goto ag
er:
	if R&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(R)), float64(2.251799813685248e+15))
		goto af
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = int64(uint64(R)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = base.F64_convert_i32_u(base.I32_wrap_i64(R))
	goto af
at:
	fy = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = fy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = fy
	goto au
bv:
	rU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = rU
	rV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[282])))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = rV
	rW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247])))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = rW
	rX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = rX
	Fn9878(m, b+6784, b+1360, b+1344)
	a = m.M
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	rY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284]))) = rY
	rZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[283]))) = rZ
	goto av
eP:
	if base.B2i32(bC&127 == 67)&j != 1 {
		goto bv
	}
	rO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = rO
	rP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[282])))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = rP
	rQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247])))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = rQ
	rR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = rR
	Fn9060(m, b+6784, b+1392, b+1376)
	a = m.M
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
	rS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284]))) = rS
	rT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[283]))) = rT
	goto av
bw:
	if base.F64_gt(aO, float64(0)) != 0 {
		goto e0
	}
	dA = 0
e1:
	w = dA
	goto eQ
e0:
	dA = -1
	goto e1
bx:
	rI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = rI
	rJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[282])))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = rJ
	rK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[311])))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = rK
	rL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[312])))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = rL
	Fn9878(m, b+6784, b+1328, b+1312)
	a = m.M
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	rM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284]))) = rM
	rN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[283]))) = rN
	goto av
eR:
	if S&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(S)), float64(2.251799813685248e+15))
		goto au
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = int64(uint64(S)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = base.F64_convert_i32_u(base.I32_wrap_i64(S))
	goto au
ax:
	fE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = fE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = fE
	goto ay
aw:
	sm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = sm
	sn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[282])))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = sn
	so = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[283])))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = so
	sp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284])))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = sp
	Fn9878(m, b+6784, b+1168, b+1152)
	a = m.M
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	sq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284]))) = sq
	sr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[283]))) = sr
	goto az
eT:
	if bE&127 != 67 {
		goto aw
	}
	if b4 != 1 {
		goto aw
	}
	sg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = sg
	sh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[282])))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = sh
	si = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[283])))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = si
	sj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284])))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = sj
	Fn9060(m, b+6784, b+1200, b+1184)
	a = m.M
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
	sk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284]))) = sk
	sl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[283]))) = sl
	goto az
by:
	if base.F64_gt(aP, float64(0)) != 0 {
		goto e2
	}
	dC = 0
e3:
	x = dC
	goto eU
e2:
	dC = -1
	goto e3
bz:
	sa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = sa
	sb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[282])))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = sb
	sc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[283])))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = sc
	sd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284])))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = sd
	Fn9878(m, b+6784, b+1136, b+1120)
	a = m.M
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	se = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284]))) = se
	sf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[283]))) = sf
	goto az
eV:
	if T&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(T)), float64(2.251799813685248e+15))
		goto ay
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = int64(uint64(T)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = base.F64_convert_i32_u(base.I32_wrap_i64(T))
	goto ay
eX:
	if aj == 0 {
		goto c
	}
	fO = aj
	gO = al
	goto et
ah:
	fP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = fP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = fP
	goto ai
bo:
	s0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = s0
	s1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = s1
	s2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[311])))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = s2
	s3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[312])))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = s3
	Fn9878(m, b+6784, b+832, b+816)
	a = m.M
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
	s4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252]))) = s4
	s5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251]))) = s5
	goto aj
ev:
	if base.B2i32(ax&-129 == 67)&j != 1 {
		goto bo
	}
	sU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = sU
	sV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = sV
	sW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[311])))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = sW
	sX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[312])))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = sX
	Fn9060(m, b+6784, b+864, b+848)
	a = m.M
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	sY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252]))) = sY
	sZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251]))) = sZ
	goto aj
bp:
	if base.F64_gt(aQ, float64(0)) != 0 {
		goto e4
	}
	dF = 0
e5:
	y = dF
	goto ew
e4:
	dF = -1
	goto e5
bq:
	sO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = sO
	sP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = sP
	sQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[311])))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = sQ
	sR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[312])))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = sR
	Fn9878(m, b+6784, b+800, b+784)
	a = m.M
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	sS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252]))) = sS
	sT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251]))) = sT
	goto aj
ex:
	if U&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(U)), float64(2.251799813685248e+15))
		goto ai
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = int64(uint64(U)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = base.F64_convert_i32_u(base.I32_wrap_i64(U))
	goto ai
e6:
	Fn10017(m, 42, 96824)
	a = m.M
	kC = m.ExcPending
	if kC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
am:
	fY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = fY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = fY
	goto an
al:
	ts = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256])))
	if ts != 0 {
		goto e7
	}
	wk = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[255])))
	if base.I32_trunc_sat_f64_u(wk) == 0 {
		goto c
	}
e7:
	Fn10117(m)
	a = m.M
	tt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255])))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = tt
	tu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256])))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = tu
	Fn9116(m, b+6784, b+640)
	a = m.M
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	goto c
eA:
	tm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255])))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = tm
	tn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256])))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = tn
	Fn9207(m, b+6784, b+672)
	a = m.M
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	to = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[306]))) = to
	tp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[305]))) = tp
	wj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[255])))
	bJ = c + base.I32_trunc_sat_f64_u(wj)
	j9 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if uint32(j9) < 3 {
		goto aA
	}
	ka = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	if uint32(ka) <= 2 {
		goto aA
	}
	kb = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	W = *(*int64)(unsafe.Add(a, uint32(c+kb)+16))
	if W == 0 {
		goto aA
	}
	if 18444492273895866367 < uint64(W) {
		goto e8
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = W
aB:
	fX = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	if 1 < uint64(fX+-1) {
		goto e9
	}
	gP = *(*float64)(unsafe.Add(a, uint32(b)+3824))
	gQ = float64(0)
	if base.F64_gt(gP, gQ)|base.F64_lt(gP, gQ) != 1 {
		ah = f
		ay = b + 4448
		goto ao
	}
	goto al
eB:
	if V&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(V)), float64(2.251799813685248e+15))
		goto an
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = int64(uint64(V)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = base.F64_convert_i32_u(base.I32_wrap_i64(V))
	goto an
aA:
	fW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = fW
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = fW
	goto aB
e8:
	if W&4398046511104 != 0 {
		dJ = b + 3824
		*(*int64)(unsafe.Add(a, uint32(dJ)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(dJ))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(W)), float64(2.251799813685248e+15))
		goto aB
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = int64(uint64(W)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3824)) = base.F64_convert_i32_u(base.I32_wrap_i64(W))
	goto aB
e9:
	dK = b + 4448
	if fX == 0 {
		ah = f
		ay = dK
		goto ao
	}
	tq = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = tq
	tr = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = tr
	kc = Fn10003(m, b+656)
	a = m.M
	if kc == 0 {
		ah = f
		ay = dK
		goto ao
	}
	goto al
aq:
	f2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = f2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = f2
	goto ar
ap:
	tL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = tL
	tM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = tM
	tN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = tN
	tO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = tO
	Fn9878(m, b+6784, b+576, b+560)
	a = m.M
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	tP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287]))) = tP
	tQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[288]))) = tQ
	goto as
eD:
	if ax&-129 != 67 {
		goto ap
	}
	if bf != 1 {
		goto ap
	}
	tF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = tF
	tG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = tG
	tH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = tH
	tI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = tI
	Fn9060(m, b+6784, b+608, b+592)
	a = m.M
	kj = m.ExcPending
	if kj != 0 {
		goto a
	}
	tJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287]))) = tJ
	tK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[288]))) = tK
	goto as
br:
	if base.F64_gt(aR, float64(0)) != 0 {
		goto fa
	}
	dL = 0
fb:
	z = dL
	goto eE
fa:
	dL = -1
	goto fb
bs:
	tz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = tz
	tA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = tA
	tB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = tB
	tC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = tC
	Fn9878(m, b+6784, b+544, b+528)
	a = m.M
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
	tD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287]))) = tD
	tE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[288]))) = tE
	goto as
eF:
	if X&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(X)), float64(2.251799813685248e+15))
		goto ar
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = int64(uint64(X)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = base.F64_convert_i32_u(base.I32_wrap_i64(X))
	goto ar
bt:
	tZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[288])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = tZ
	t0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = t0
	t1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[309])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = t1
	t2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[310])))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = t2
	Fn7045(m, b+6784, b+480, b+464)
	a = m.M
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	f = ah
	goto ak
eH:
	if f5 == 0 {
		goto bu
	}
	tX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287])))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = tX
	tY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[288])))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = tY
	km = Fn10003(m, b+496)
	a = m.M
	if km == 0 {
		goto bu
	}
	goto bt
eI:
	if f7 == 0 {
		goto e6
	}
	uP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = uP
	uQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = uQ
	uR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = uR
	uS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = uS
	uT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[293])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = uT
	uU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[294])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = uU
	Fn9292(m, b+6784, b+400, b+384, b+368)
	a = m.M
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[306]))) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[305]))) = f9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[314]))) = f9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[313]))) = f8
	f = ah
	goto ak
aC:
	uN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[300])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[313]))) = uN
	uO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[314]))) = uO
	f = ah
	goto ak
eL:
	uF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = uF
	uG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = uG
	uH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = uH
	uI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = uI
	uJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[293])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = uJ
	uK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[294])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = uK
	Fn9292(m, b+6784, b+256, b+240, b+224)
	a = m.M
	kA = m.ExcPending
	if kA != 0 {
		goto a
	}
	uL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[300]))) = uL
	uM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[299]))) = uM
	goto aC
eK:
	uu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[294])))
	if uu != 1 {
		goto fc
	}
	wn = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[293])))
	ad = wn
fd:
	aT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	if base.F64_gt(aT, float64(-1)) == 0 {
		goto bA
	}
	if base.F64_lt(aT, float64(4.294967296e+09)) == 0 {
		goto bA
	}
	a9 = base.I32_trunc_sat_f64_u(aT)
fe:
	if base.F64_ne(aT, base.F64_convert_i32_u(a9)) != 0 {
		goto bB
	}
	wp = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[288])))
	dR = c + base.I32_trunc_sat_f64_u(wp)
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	if dS != -1 {
		dZ = dS
		goto ff
	}
	uz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = uz
	uA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = uA
	bM = b + 336
	ku = 0
	kv = m.G0
	az = kv - 16
	m.G0 = az
	dT = *(*int32)(unsafe.Add(a, _consts[44]))
	wq = *(*float64)(unsafe.Add(a, uint32(bM)))
	dU = dT + base.I32_trunc_sat_f64_u(wq)
	kw = *(*int32)(unsafe.Add(a, uint32(dU)+4))
	kx = *(*int32)(unsafe.Add(a, uint32(dU)+8))
	ky = *(*int32)(unsafe.Add(a, uint32(kw-kx+dT)))
	if ky&2147483647 == 2147483646 {
		dY = ku
		goto fg
	}
	uB = *(*int64)(unsafe.Add(a, uint32(bM)+8))
	*(*int64)(unsafe.Add(a, uint32(az)+8)) = uB
	uC = *(*int64)(unsafe.Add(a, uint32(bM)))
	*(*int64)(unsafe.Add(a, uint32(az))) = uC
	dV = Fn9061(m, az)
	a = m.M
	dW = 0
	if dW < dV {
		goto fh
	}
	dX = dW
fi:
	dY = dX
fg:
	m.G0 = az + 16
	dZ = dY
ff:
	if uint32(dZ) <= uint32(a9) {
		goto bB
	}
	kz = *(*int32)(unsafe.Add(a, uint32(dR)+4))
	if base.F64_lt(base.F64_abs(ad), float64(9.223372036854776e+18)) == 0 {
		goto fj
	}
	d1 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ad))
fk:
	*(*uint8)(unsafe.Add(a, uint32(c+kz+a9)+4)) = uint8(d1)
bB:
	uD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[294])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[300]))) = uD
	uE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[293])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[299]))) = uE
	goto aC
eJ:
	wm = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[288])))
	aS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	if base.F64_gt(aS, float64(-1)) == 0 {
		goto bC
	}
	if base.F64_lt(aS, float64(4.294967296e+09)) == 0 {
		goto bC
	}
	a8 = base.I32_trunc_sat_f64_u(aS)
fl:
	if 2147483646 < uint32(a8) {
		goto bD
	}
	if base.F64_ne(aS, base.F64_convert_i32_u(a8)) != 0 {
		goto bD
	}
	ug = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[294])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ug
	uh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[293])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = uh
	Fn10112(m, base.I32_trunc_sat_f64_u(wm), a8, b+272)
	a = m.M
	ui = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[294])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[302]))) = ui
	uj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[293])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[301]))) = uj
fm:
	us = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[302])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[300]))) = us
	ut = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[301])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[299]))) = ut
	goto aC
bC:
	if base.F64_gt(aS, float64(0)) != 0 {
		goto fn
	}
	dP = 0
fo:
	a8 = dP
	goto fl
fn:
	dP = -1
	goto fo
bD:
	uk = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = uk
	ul = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ul
	um = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = um
	un = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = un
	uo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[293])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = uo
	up = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[294])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = up
	Fn9292(m, b+6784, b+320, b+304, b+288)
	a = m.M
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
	uq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[302]))) = uq
	ur = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[301]))) = ur
	goto fm
fc:
	ks = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[294])))
	if ks != 1 {
		goto fp
	}
	uv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[294])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = uv
	uw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[293])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = uw
fq:
	wo = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	ad = wo
	goto fd
fp:
	ux = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[294])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ux
	uy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[293])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = uy
	Fn9062(m, b+6784, b+352)
	a = m.M
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	goto fq
bA:
	if base.F64_gt(aT, float64(0)) != 0 {
		goto fr
	}
	dQ = 0
fs:
	a9 = dQ
	goto fe
fr:
	dQ = -1
	goto fs
fh:
	dX = dV
	goto fi
fj:
	if 9218868437227405311 < base.I64_reinterpret_f64(ad)&9223372036854775807 {
		d0 = 0
		goto ft
	}
	gT = float64(4.294967296e+09)
	cd = base.F64_copysign(base.F64_sub(ad, base.F64_mul(base.F64_trunc(base.F64_mul(ad, float64(2.3283064365386963e-10))), gT)), ad)
	if base.F64_lt(cd, float64(0)) != 0 {
		goto fu
	}
	gU = cd
fv:
	d0 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(gU))
ft:
	d1 = d0
	goto fk
fu:
	gU = base.F64_add(cd, gT)
	goto fv
h:
	*(*float64)(unsafe.Add(a, uint32(b)+3776)) = base.F64_convert_i32_u(d4)
	ga = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = ga
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ga
	uY = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = uY
	Fn9424(m, b+6784, b+192, aA)
	a = m.M
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
	uZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	wu = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	ak = uZ
	n = wu
	goto aN
bW:
	if Y&4398046511104 == 0 {
		goto fw
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(Y)), float64(2.251799813685248e+15))
	uX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	wt = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	b6 = uX
	gV = wt
fx:
	if base.I32_wrap_i64(b6) != 0 {
		ak = b6
		n = gV
		goto aN
	}
	goto h
fw:
	b6 = int64(uint64(Y)>>43) & 255
	gV = base.F64_convert_i32_u(base.I32_wrap_i64(Y))
	goto fx
q:
	if d7 != 72 {
		goto fy
	}
	if ak != 1 {
		goto aD
	}
	if base.F64_gt(n, float64(-1)) == 0 {
		goto bE
	}
	if base.F64_lt(n, float64(4.294967296e+09)) == 0 {
		goto bE
	}
	A = base.I32_trunc_sat_f64_u(n)
fz:
	if 2147483646 < uint32(A) {
		goto bF
	}
	if base.F64_ne(n, base.F64_convert_i32_u(A)) != 0 {
		goto bF
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(bN)))
	if uint32(kJ) <= uint32(A) {
		goto aE
	}
	kK = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	if uint32(kK) <= uint32(A) {
		goto aE
	}
	kL = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	Z = *(*int64)(unsafe.Add(a, uint32(c+kL+A<<3)))
	if Z == 0 {
		goto aE
	}
	if 18444492273895866367 < uint64(Z) {
		goto fA
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = Z
aF:
	gd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256]))) = gd
	vl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255]))) = vl
	if base.I32_wrap_i64(gd) != 0 {
		goto fB
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = base.F64_convert_i32_u(d6)
	ge = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = ge
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ge
	vm = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = vm
	Fn9424(m, b+6784, b+48, A)
	a = m.M
	kP = m.ExcPending
	if kP != 0 {
		goto a
	}
	vn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256]))) = vn
	vo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255]))) = vo
fB:
	vp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252]))) = vp
	vq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251]))) = vq
aG:
	vr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = vr
	vs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = vs
	Fn7043(m, b+6784, b+32)
	a = m.M
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	goto aO
bX:
	if gb == 0 {
		goto q
	}
	u1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = u1
	u2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = u2
	kI = Fn10003(m, b+160)
	a = m.M
	if kI != 0 {
		goto aO
	}
	goto q
aE:
	gc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = gc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = gc
	goto aF
aD:
	vf = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = vf
	vg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = vg
	vh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = vh
	vi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = vi
	Fn9878(m, b+6784, b+112, b+96)
	a = m.M
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	vj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252]))) = vj
	vk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251]))) = vk
	goto aG
fy:
	if d7&-129 != 67 {
		goto aD
	}
	if ak != 1 {
		goto aD
	}
	u9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = u9
	va = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = va
	vb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = vb
	vc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = vc
	Fn9060(m, b+6784, b+144, b+128)
	a = m.M
	kN = m.ExcPending
	if kN != 0 {
		goto a
	}
	vd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252]))) = vd
	ve = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251]))) = ve
	goto aG
bE:
	if base.F64_gt(n, float64(0)) != 0 {
		goto fC
	}
	d9 = 0
fD:
	A = d9
	goto fz
fC:
	d9 = -1
	goto fD
bF:
	u3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u3
	u4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = u4
	u5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u5
	u6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u6
	Fn9878(m, b+6784, b+80, b+64)
	a = m.M
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	u7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252]))) = u7
	u8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251]))) = u8
	goto aG
fA:
	if Z&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(Z)), float64(2.251799813685248e+15))
		goto aF
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = int64(uint64(Z)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = base.F64_convert_i32_u(base.I32_wrap_i64(Z))
	goto aF
bY:
	vx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = vx
	vy = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = vy
	goto r
}
func Fn9906(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, b, f, g, d, h, i, j, k int32
	var c, l, n, o, p, q, r, s, t, u, v, w, x, y, z, A int64
	var B int64
	e = m.G0
	b = e - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, _consts[51]))
	if uint32(f-(b+144)) < 131073 {
		goto c
	}
	Fn8678(m, b+144)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d == 195 {
		goto d
	}
	if d != 67 {
		goto e
	}
	l = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	Fn9613(m, l0, b+80, b+64)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	m.G0 = b + 2192
	return
a:
	return
e:
	u = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
	Fn10157(m, b+128, b+48, 1236824, 6360368)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
d:
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	Fn9522(m, l0, b+112, b+96)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
