package p9

import (
	base "github.com/rin2yh/go-react-wasm2go/internal/engine/base"
	_ "github.com/rin2yh/go-react-wasm2go/internal/engine/p8"
	"unsafe"
)

func Fn150(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var am, jo, dn, fo, L, j, b8, G, b, jp, fp, c, d, e, f, H int32
	var I, ai, b9, ca, cb, cc, cd, ce, cf, fq, jq, jr, js, D, z, do int32
	var O, P, Q, R, S, jt, fr, ju, fs, ft, jv, jw, jx, jy, jz, jA int32
	var jB, jC, fu, jD, fv, fw, dp, cg, jE, jF, jG, jH, ch, jI, jJ, ci int32
	var fx, fy, fz, aY, jK, fA, jL, jM, ay, jN, bs, dq, fB, dr, jO, jP int32
	var jQ, ds, dt, du, jR, jS, fC, fD, jT, jU, ah, jV, jW, jX, jY, jZ int32
	var j0, j1, j2, j3, j4, j5, j6, j7, j8, j9, fE, fF, ka, kb, fG, dv int32
	var dw, bt, fH, kc, kd, fI, ke, fJ, kf, fK, fL, Y, A, Z, aa, ab int32
	var T, B, ac, fM, kg, kh, ki, kj, aj, ak, fN, fO, fP, fQ, kk, fR int32
	var fS, kl, fT, fU, km, az, kn, ko, kp, kq, kr, ks, kt, ku, kv, kw int32
	var kx, ky, kz, kA, kB, kC, kD, fV, fW, kE, fX, fY, kF, aA, kG, kH int32
	var kI, kJ, kK, kL, kM, kN, kO, kP, kQ, kR, kS, kT, kU, kV, kW, kX int32
	var fZ, kY, kZ, k0, k1, k2, k3, al, f0, dx, dy, f1, f2, ao, dz, ar int32
	var dA, f3, k4, k5, f4, f5, cj, ck, aw, dB, k6, k7, k8, k9, la, lb int32
	var lc, ld, le, lf, lg, lh, li, lj, lk, ll, f6, f7, cl, cm, aN, dC int32
	var lm, ln, lo, lp, lq, lr, ls, lt, lu, lv, lw, lx, ly, lz, lA, lB int32
	var lC, lD, lE, lF, aZ, bu, bv, bw, bx, by, bz, bA, bB, a0, lG, aB int32
	var f8, f9, lH, cn, ga, lI, gb, gc, dD, co, lJ, lK, lL, lM, cp, lN int32
	var lO, cq, gd, ge, gf, a1, lP, gg, lQ, lR, aC, lS, bC, dE, gh, dF int32
	var lT, lU, lV, dG, dH, dI, lW, lX, gi, gj, lY, bD, bE, bF, bG, bH int32
	var bI, bJ, bK, bL, bM, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, lZ int32
	var a2, a3, a4, a5, a6, a7, a8, aD, aO, a9, gk, l5, gl, gm, dJ, cB int32
	var l6, l7, l8, l9, cC, ma, mb, cD, gn, gp, gq, bN, mc, md, gr, me int32
	var mf, aE, mg, bO, dK, gs, dL, mh, mi, mj, dM, dN, dO, mk, ml, gt int32
	var gu, mm, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, q, r, s, h int32
	var l, n, g, i, k, o, gv, mn, gw, gx, dZ, cE, mo, mp, mq, mr int32
	var cF, ms, mt, cG, gy, gz, gA, ba, mu, gB, mv, mw, aF, mx, bP, d0 int32
	var gC, d1, my, mz, mA, d2, d3, d4, mB, mC, gD, gE, mD, mE, gF, mF int32
	var gG, gH, mG, mH, mI, mJ, gI, mK, gJ, d5, gK, x, cH, mL, gL, mM int32
	var gM, gN, mN, mO, gO, gP, gQ, ag, y, ax, cI, mP, mQ, d6, cJ, cK int32
	var an, mR, mS, mT, mU, mV, mW, d7, aP, bb, mX, mY, mZ, gR, m0, m1 int32
	var m2, m3, bc, m4, gS, m5, gT, m6, cL, C, m7, m8, m9, na, nb, gU int32
	var d8, gV, bd, nc, nd, ne, ae, nf, ng, nh, ni, nj, nk, nl, gW, nm int32
	var gX, nn, no, np, nq, nr, ns, nt, nu, nv, nw, gY, d9, gZ, at, g0 int32
	var nx, ny, nz, g1, nA, g2, g3, nB, nC, nD, nE, g4, nF, g5, nG, nH int32
	var aQ, aR, ea, g6, g7, g8, nI, nJ, g9, nK, ha, hb, nL, nM, nN, hc int32
	var hd, eb, he, hf, nO, ec, nP, nQ, nR, nS, nT, nU, nV, nW, nX, nY int32
	var nZ, n0, n1, n2, n3 int32
	var hg, J, U, af, n4, n5, n6, n7, n8, n9, oa, ob, oc, od, oe, hh int64
	var of, og, hi, hj, oh, oi, oj, ok, hk, ol, om, on, oo, op, hl, hm int64
	var oq, hn, or, os, ot, ou, ho, ov, ow, cM, ox, oy, oz, oA, oB, hp int64
	var hq, ed, oC, oD, oE, hr, hs, oF, oG, ht, hu, ee, oH, oI, oJ, oK int64
	var hv, hw, oL, oM, ef, oN, oO, oP, oQ, oR, oS, oT, oU, oV, oW, oX int64
	var bQ, oY, oZ, o0, o1, o2, eg, E, F, o3, o4, o5, o6, o7, o8, o9 int64
	var eh, ei, hx, hy, hz, hA, hB, hC, hD, hE, aS, ej, hF, ek, hG, el int64
	var cN, em, cO, en, hH, eo, pa, pb, pc, pd, pe, pf, pg, ph, pi, cP int64
	var hI, ep, pj, pk, pl, pm, pn, cQ, cR, po, pp, pq, pr, ps, pt, pu int64
	var pv, pw, cS, hJ, eq, px, py, pz, pA, cT, pB, pC, pD, pE, pF, pG int64
	var pH, hK, pI, pJ, pK, er, hL, pL, pM, pN, pO, pP, pQ, pR, pS, pT int64
	var pU, pV, pW, pX, pY, pZ, p0, cU, bR, hM, p1, hN, hO, hP, es, et int64
	var aq, eu, bS, ev, ew, ex, ey, ez, eA, eB, p2, p3, p4, p5, p6, p7 int64
	var p8, p9, cV, eC, cW, qa, qb, qc, qd, cX, eD, cY, qe, qf, cZ, qg int64
	var qh, bT, bU, eE, hQ, hR, eF, hS, qi, qj, hT, qk, ql, qm, qn, qo int64
	var qp, qq, qr, qs, qt, hU, hV, qu, hW, qv, qw, qx, qy, c0, bV, bW int64
	var be, c1, c2, hX, qz, qA, bf, bg, qB, qC, hY, hZ, h0, qD, h1, qE int64
	var qF, qG, qH, eG, eH, eI, t, u, qI, qJ, qK, qL, qM, qN, qO, qP int64
	var h2, h3, qQ, h4, qR, qS, qT, h5, qU, qV, h6, qW, qX, h7, qY, qZ int64
	var eJ, aT, aG, au, h8, q0, q1, q2, q3, eK, h9, ia, ib, bh, aU, aV int64
	var ic, q4, q5, q6, q7, q8, q9, ra, rb, rc, rd, re, rf, rg, rh, aW int64
	var ri, eL, id, rj, rk, eM, rl, rm, rn, ro, rp, rq, rr, rs, rt, ru int64
	var rv, rw, rx, ry, rz, rA, rB, rC, c3, ie, ig, ih, aH, rD, rE, rF int64
	var rG, c4, c5, c6, rH, rI, ap, as, rJ, rK, rL, rM, rN, rO, rP, rQ int64
	var rR, rS, rT, rU, rV, rW, rX, eN, rY, rZ, r0, r1, r2, r3, r4, r5 int64
	var r6, r7, r8, r9, sa, sb, ii, ij, sc, sd, ik, se, sf, sg, il, eO int64
	var aI, sh, si, sj, sk, eP, eQ, sl, sm, sn, so, sp, sq, sr, ss, st int64
	var su, im, in, sv, sw, sx, sy, sz, sA, sB, eR, sC, sD, sE, sF, sG int64
	var sH, sI, sJ, sK, sL, eS, sM, sN, sO, aJ, sP, sQ, sR, sS, sT, sU int64
	var c7, sV, sW, sX, sY, bi, bj, bk, sZ, s0, s1, s2, s3, io int64
	var eT, K, V, c8, s4, N, ip, iq, ir, s5, is, s6, s7, s8, s9, it float64
	var iu, iv, iw, ta, ix, iy, iz, iA, tb, tc, bX, td, eU, W, X, ad float64
	var eV, iB, iC, iD, iE, iF, iG, iH, eW, eX, iI, eY, iJ, eZ, iK, e0 float64
	var aK, e1, iL, iM, iN, te, aL, iO, c9, tf, da, iP, iQ, iR, tg, aM float64
	var iS, db, th, ti, tj, tk, dc, bY, iT, iU, iV, tl, bZ, e2, av, e3 float64
	var e4, e5, dd, e6, de, e7, e8, e9, iW, b0, df, iX, fa, dg, iY, b1 float64
	var dh, iZ, fb, di, dj, tm, b2, b3, b4, i0, tn, to, tp, tq, i1, tr float64
	var fc, b5, b6, b7, bl, i2, dk, dl, dm, i3, bm, bn, bo, i4, fd, fe float64
	var ff, fg, v, w, p, i5, ts, tt, bp, i6, fh, i7, tu, tv, fi, i8 float64
	var fj, i9, ja, tw, jb, aX, tx, jc, ty, jd, tz, fk, tA, je, tB, bq float64
	var jf, fl, jg, jh, ji, tC, tD, tE, tF, tG, tH, br, jj, fm, jk, jl float64
	var jm, jn, fn, tI, tJ, tK float64
	_, _, _, _, _, _, _, _ = j9, kb, kc, ki, kk, k5, lE, mR
	am = 0
	hg = 0
	eT = float64(0)
	jo = m.G0
	dn = jo - 5440
	m.G0 = dn
	fo = l0
	L = l1
	j = l2
	b8 = l3
	G = l4
	b = dn
	jp = base.B2i32(33030144 <= uint32(dn+3216))
	fp = -1
	c = am
	d = am
	e = am
	f = am
	H = am
	I = am
	J = hg
	K = eT
	U = hg
	V = eT
	ai = am
	b9 = am
	ca = am
	cb = am
	cc = am
	cd = am
	ce = am
	c8 = eT
	cf = am
	fq = am
an:
	if fp == 1 {
		E = J
		W = K
		F = U
		X = V
		Y = ai
		A = b9
		Z = ca
		aa = cb
		ab = cc
		T = cd
		B = ce
		ad = c8
		ac = cf
		fM = fq
		goto C
	}
	if jp != 0 {
		goto D
	}
	jq = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(jq-(b+3216)) < 131073 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = J
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = U
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ce
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = c8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = cf
	Fn935(m, b+3216)
	a = m.M
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
D:
	af = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = J
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = U
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ce
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = c8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = cf
	n4 = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = n4
	n5 = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = n5
	Fn2643(m, b+2992, b+1768, 72688, 1333520)
	a = m.M
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	s4 = *(*float64)(unsafe.Add(a, uint32(b)+2992))
	n6 = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = n6
	*(*float64)(unsafe.Add(a, uint32(j))) = s4
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = 37
	N = base.F64_convert_i32_u(L)
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = N
	D = *(*int32)(unsafe.Add(a, _consts[20]))
	z = D + L
	do = int32(*(*uint8)(unsafe.Add(a, uint32(z)+3920)))
	ip = *(*float64)(unsafe.Add(a, uint32(z)+3912))
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = ip
	*(*float64)(unsafe.Add(a, uint32(z)+3896)) = ip
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = base.I64_extend_i32_u(do)
	*(*uint8)(unsafe.Add(a, uint32(z)+3904)) = uint8(do)
	O = j + 8
	P = z + 3920
	Q = z + 3912
	R = b + 3192
	S = b + 3208
	if uint32(do) < 3 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = J
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = U
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = O
	jt = 0
	fr = *(*int32)(unsafe.Add(a, _consts[21]))
	if fr == jt {
		goto j
	}
	if uint32(L) < uint32(fr) {
		goto ao
	}
	ju = *(*int32)(unsafe.Add(a, _consts[22]))
	fs = int32(uint32(L) >> 5)
	ft = ju + fs&134217472 + fs&224
	n7 = *(*int64)(unsafe.Add(a, uint32(ft)))
	n8 = *(*int64)(unsafe.Add(a, uint32(ft)+16))
	if n7&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(L)>>4)))%64))&(n8^-1) == 0 {
		goto j
	}
ao:
	jv = *(*int32)(unsafe.Add(a, _consts[23]))
	jw = 1
	*(*uint8)(unsafe.Add(a, uint32(jv+int32(uint32(L)>>9)))) = uint8(jw)
j:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = J
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = U
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = O
	n9 = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = n9
	oa = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = oa
	Fn146(m, b+2976, b, b+1752)
	a = m.M
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	ob = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = ob
	oc = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(j))) = oc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = J
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = U
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = O
	od = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = od
	oe = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = oe
	Fn147(m, b+5272, b+1736)
	a = m.M
	jy = m.ExcPending
	if jy != 0 {
		goto a
	}
	hh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	if 1 < uint64(hh+-1) {
		goto ap
	}
	iq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	ir = float64(0)
	if base.F64_gt(iq, ir)|base.F64_lt(iq, ir) == 1 {
		goto E
	}
F:
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = 0
	q = H
	r = I
	t = J
	v = K
	u = U
	w = V
	s = ai
	h = R
	l = P
	n = Q
	g = z
	i = D
	k = S
	p = N
	o = O
aq:
	qI = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = qI
	qJ = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = qJ
	qK = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = qK
	qL = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = qL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = o
	gv = b + 2400
	mn = 2
	gw = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	gx = int32(*(*uint16)(unsafe.Add(a, uint32(gw<<1)+uint32(_consts[27]))))
	dZ = gw * 12
	cE = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[28])))
	mo = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[29])))
	if uint32(mo) <= uint32(cE) {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[28]))) = cE + gx
	mp = *(*int32)(unsafe.Add(a, _consts[30]))
	mq = 7
	*(*uint8)(unsafe.Add(a, uint32(mp+int32(uint32(cE)>>4)))) = uint8(mq)
	cF = cE
as:
	*(*int64)(unsafe.Add(a, uint32(gv)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(gv))) = base.F64_convert_i32_u(cF)
	ms = 0
	mt = *(*int32)(unsafe.Add(a, _consts[20]))
	cG = mt + cF
	*(*uint16)(unsafe.Add(a, uint32(cG)+2)) = uint16(mn)
	*(*uint16)(unsafe.Add(a, uint32(cG))) = uint16(ms)
	*(*int64)(unsafe.Add(a, uint32(cG)+4)) = 65536
	gy = cF + 16
	gz = 2147483647
	if uint32(gy) < uint32(gz) {
		goto at
	}
	gA = gz
au:
	*(*int32)(unsafe.Add(a, uint32(cG)+12)) = gA
	qM = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = qM
	qN = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = qN
	i5 = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	ba = i + base.I32_trunc_sat_f64_u(i5)
	ts = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	*(*float64)(unsafe.Add(a, uint32(ba)+24)) = ts
	qO = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*uint8)(unsafe.Add(a, uint32(ba)+16)) = uint8(qO)
	tt = *(*float64)(unsafe.Add(a, uint32(b)+3184))
	*(*float64)(unsafe.Add(a, uint32(ba)+32)) = tt
	qP = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*uint8)(unsafe.Add(a, uint32(ba)+17)) = uint8(qP)
	mu = 2
	*(*uint16)(unsafe.Add(a, uint32(ba))) = uint16(mu)
	gB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[31])))
	if gB != 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = o
	mv = 0
	mw = m.G0
	aF = mw - 32
	m.G0 = aF
	mx = *(*int32)(unsafe.Add(a, _consts[20]))
	bP = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[32])))
	d0 = Fn2603(m, bP, bP)
	a = m.M
	gC = bP << 3
	if gC == mv {
		goto aw
	}
	d1 = *(*int32)(unsafe.Add(a, _consts[20]))
	my = *(*int32)(unsafe.Add(a, uint32(d1+d0)+4))
	base.MemoryCopy(m, d1+my, d1+107536, gC)
aw:
	if bP < 1 {
		goto ax
	}
	mz = 0
	mA = *(*int32)(unsafe.Add(a, _consts[20]))
	d2 = 107536
	d3 = mz
	d4 = mA
ay:
	h2 = *(*int64)(unsafe.Add(a, uint32(d4+d2)))
	if h2&-8796093022208 != -1618481116086272 {
		gD = d4
		goto az
	}
	mB = Fn2612(m, base.I32_wrap_i64(h2))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(aF)+16)) = base.F64_convert_i32_u(mB)
	h3 = 72
	*(*int64)(unsafe.Add(a, uint32(aF)+24)) = h3
	*(*int64)(unsafe.Add(a, uint32(aF)+8)) = h3
	qQ = *(*int64)(unsafe.Add(a, uint32(aF)+16))
	*(*int64)(unsafe.Add(a, uint32(aF))) = qQ
	Fn2609(m, d0, d3, aF)
	a = m.M
	mC = *(*int32)(unsafe.Add(a, _consts[20]))
	gD = mC
az:
	gE = d3 + 1
	if bP != gE {
		d2 = d2 + 8
		d3 = gE
		d4 = gD
		goto ay
	}
ax:
	m.G0 = aF + 32
	h4 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = h4
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = base.F64_convert_i32_u(d0)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = o
	qR = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = qR
	qS = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = qS
	qT = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = qT
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = h4
	Fn1487(m, b+2368, b+888, 1070072, b+872)
	a = m.M
	mD = m.ExcPending
	if mD != 0 {
		goto a
	}
aA:
	*(*float64)(unsafe.Add(a, uint32(g)+3928)) = i5
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*uint8)(unsafe.Add(a, uint32(g)+3936)) = uint8(h5)
	if uint32(base.I32_wrap_i64(h5)) < 3 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = o
	mE = 0
	gF = *(*int32)(unsafe.Add(a, _consts[21]))
	if gF == mE {
		goto k
	}
	if uint32(L) < uint32(gF) {
		goto aB
	}
	mF = *(*int32)(unsafe.Add(a, _consts[22]))
	gG = int32(uint32(L) >> 5)
	gH = mF + gG&134217472 + gG&224
	qU = *(*int64)(unsafe.Add(a, uint32(gH)))
	qV = *(*int64)(unsafe.Add(a, uint32(gH)+16))
	if qU&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(L)>>4)))%64))&(qV^-1) == 0 {
		goto k
	}
aB:
	mG = *(*int32)(unsafe.Add(a, _consts[23]))
	mH = 1
	*(*uint8)(unsafe.Add(a, uint32(mG+int32(uint32(L)>>9)))) = uint8(mH)
k:
	*(*int64)(unsafe.Add(a, uint32(n))) = 0
	mI = 2
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(mI)
	h6 = *(*int64)(unsafe.Add(a, uint32(G)+8))
	mJ = base.B2i32(h6 == 1)
	if h6 == 1 {
		gJ = G
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = o
	gI = b + 2352
	qW = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = qW
	qX = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = qX
	Fn1032(m, gI, b+856)
	a = m.M
	mK = m.ExcPending
	if mK != 0 {
		goto a
	}
	gJ = gI
aC:
	bp = *(*float64)(unsafe.Add(a, uint32(gJ)))
	if base.F64_lt(base.F64_abs(bp), float64(9.223372036854776e+18)) == 0 {
		goto aD
	}
	gK = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bp))
	x = f
aE:
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 2
	tu = *(*float64)(unsafe.Add(a, uint32(G)))
	cH = mJ & base.F64_eq(tu, base.F64_convert_i32_u(gK&335544064))
	*(*float64)(unsafe.Add(a, uint32(G))) = base.F64_convert_i32_u(cH)
	tv = *(*float64)(unsafe.Add(a, uint32(b8)))
	*(*float64)(unsafe.Add(a, uint32(g)+3944)) = tv
	h7 = *(*int64)(unsafe.Add(a, uint32(b8)+8))
	*(*uint8)(unsafe.Add(a, uint32(g)+3952)) = uint8(h7)
	if uint32(base.I32_wrap_i64(h7)) < 3 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = o
	mL = 0
	gL = *(*int32)(unsafe.Add(a, _consts[21]))
	if gL == mL {
		goto l
	}
	if uint32(L) < uint32(gL) {
		goto aF
	}
	mM = *(*int32)(unsafe.Add(a, _consts[22]))
	gM = int32(uint32(L) >> 5)
	gN = mM + gM&134217472 + gM&224
	qY = *(*int64)(unsafe.Add(a, uint32(gN)))
	qZ = *(*int64)(unsafe.Add(a, uint32(gN)+16))
	if qY&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(L)>>4)))%64))&(qZ^-1) == 0 {
		goto l
	}
aF:
	mN = *(*int32)(unsafe.Add(a, _consts[23]))
	mO = 1
	*(*uint8)(unsafe.Add(a, uint32(mN+int32(uint32(L)>>9)))) = uint8(mO)
l:
	*(*int64)(unsafe.Add(a, uint32(b8)+8)) = 1
	if cH != 0 {
		goto aG
	}
	fi = float64(1024)
aH:
	*(*float64)(unsafe.Add(a, uint32(b8))) = fi
	i8 = *(*float64)(unsafe.Add(a, uint32(g)+3944))
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3952)))
	if gO != 7 {
		goto aI
	}
	if base.I32_trunc_sat_f64_u(i8) == 0 {
		g6 = c
		g7 = d
		g8 = e
		goto aJ
	}
aI:
	gP = *(*int32)(unsafe.Add(a, _consts[33]))
	gQ = gP + 584
	eJ = 0
	ag = c
	y = d
	ax = e
	fj = i8
	aT = eJ
	cI = gO
	aG = eJ
	au = eJ
G:
	*(*int64)(unsafe.Add(a, uint32(k))) = 37
	*(*int64)(unsafe.Add(a, uint32(o))) = base.I64_extend_i32_u(cI) & 255
	*(*float64)(unsafe.Add(a, uint32(j))) = fj
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = p
	h8 = *(*int64)(unsafe.Add(a, uint32(G)+8))
	if 1 < uint64(h8+-1) {
		goto aK
	}
	i9 = *(*float64)(unsafe.Add(a, uint32(G)))
	ja = float64(0)
	if base.F64_gt(i9, ja)|base.F64_lt(i9, ja) == 1 {
		goto H
	}
	C = ax
	ap = aT
	as = aG
b:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = o
	rJ = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = rJ
	rK = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = rK
	Fn2643(m, b+2160, b+568, 87824, 1341080)
	a = m.M
	m7 = m.ExcPending
	if m7 != 0 {
		goto a
	}
	rL = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = rL
	rM = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = rM
	m8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if m8 != 7 {
		ae = ag
		goto m
	}
	tB = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	if base.I32_trunc_sat_f64_u(tB) != 0 {
		ae = ag
		goto m
	}
	if cI&255 != 9 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = o
	rN = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = rN
	rO = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = rO
	Fn1130(m, b+2144, b+536)
	a = m.M
	m9 = m.ExcPending
	if m9 != 0 {
		goto a
	}
	rP = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = rP
	rQ = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = rQ
aM:
	rV = *(*int64)(unsafe.Add(a, uint32(h)))
	if rV != 1 {
		goto aN
	}
	gU = b + 3184
aO:
	bq = *(*float64)(unsafe.Add(a, uint32(gU)))
	if base.F64_lt(base.F64_abs(bq), float64(9.223372036854776e+18)) == 0 {
		goto aP
	}
	gV = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bq))
	bd = ag
aQ:
	if gV&2 == 0 {
		ae = bd
		goto m
	}
	eN = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = eN
	rY = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = rY
	if 1 < uint64(eN+-1) {
		goto aR
	}
	jh = *(*float64)(unsafe.Add(a, uint32(G)))
	ji = float64(0)
	if base.F64_gt(jh, ji)|base.F64_lt(jh, ji) == 1 {
		goto I
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = o
	r3 = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = r3
	r4 = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = r4
	Fn886(m, b+2096, L, b+472)
	a = m.M
	ne = m.ExcPending
	if ne != 0 {
		goto a
	}
	aQ = bd
	aR = y
	bi = ap
	bj = as
	bk = au
f:
	fn = *(*float64)(unsafe.Add(a, uint32(g)+3944))
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3952)))
	if ea != 7 {
		ag = aQ
		y = aR
		ax = C
		fj = fn
		aT = bi
		cI = ea
		aG = bj
		au = bk
		goto G
	}
	if base.I32_trunc_sat_f64_u(fn) != 0 {
		ag = aQ
		y = aR
		ax = C
		fj = fn
		aT = bi
		cI = ea
		aG = bj
		au = bk
		goto G
	}
	g6 = aQ
	g7 = aR
	g8 = C
aJ:
	nI = 7
	*(*uint8)(unsafe.Add(a, uint32(g)+3744)) = uint8(nI)
	*(*int64)(unsafe.Add(a, uint32(g)+3736)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = o
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = p
	nJ = 0
	g9 = *(*int32)(unsafe.Add(a, _consts[21]))
	if g9 == nJ {
		goto J
	}
	if uint32(L) < uint32(g9) {
		goto aS
	}
	nK = *(*int32)(unsafe.Add(a, _consts[22]))
	ha = int32(uint32(L) >> 5)
	hb = nK + ha&134217472 + ha&224
	sZ = *(*int64)(unsafe.Add(a, uint32(hb)))
	s0 = *(*int64)(unsafe.Add(a, uint32(hb)+16))
	if sZ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(L)>>4)))%64))&(s0^-1) == 0 {
		goto J
	}
aS:
	nL = *(*int32)(unsafe.Add(a, _consts[23]))
	nM = 1
	*(*uint8)(unsafe.Add(a, uint32(nL+int32(uint32(L)>>9)))) = uint8(nM)
J:
	io = 0
	*(*int64)(unsafe.Add(a, uint32(fo)+8)) = io
	*(*int64)(unsafe.Add(a, uint32(fo))) = io
	m.G0 = b + 5440
	return
a:
	nN = int32(m.ExcTag)
	s1 = int64(m.ExcVals[0])
	m.ExcPending = 0
	if nN == 0 {
		goto aT
	}
	m.ExcPending = 1
aU:
	return
o:
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = eI
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = fg
	q = dP
	r = dQ
	t = eG
	v = fd
	u = eH
	w = fe
	s = dR
	h = dS
	l = dT
	n = dU
	g = dV
	i = dW
	k = dX
	p = ff
	o = dY
	goto aq
p:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = bf
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = bg
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aO
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = a9
	gk = b + 2448
	l5 = 2
	gl = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	gm = int32(*(*uint16)(unsafe.Add(a, uint32(gl<<1)+uint32(_consts[27]))))
	dJ = gl * 12
	cB = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[28])))
	l6 = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[29])))
	if uint32(l6) <= uint32(cB) {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[28]))) = cB + gm
	l7 = *(*int32)(unsafe.Add(a, _consts[30]))
	l8 = 7
	*(*uint8)(unsafe.Add(a, uint32(l7+int32(uint32(cB)>>4)))) = uint8(l8)
	cC = cB
aW:
	*(*int64)(unsafe.Add(a, uint32(gk)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(gk))) = base.F64_convert_i32_u(cC)
	ma = 0
	mb = *(*int32)(unsafe.Add(a, _consts[20]))
	cD = mb + cC
	*(*uint16)(unsafe.Add(a, uint32(cD)+2)) = uint16(l5)
	*(*uint16)(unsafe.Add(a, uint32(cD))) = uint16(ma)
	*(*int64)(unsafe.Add(a, uint32(cD)+4)) = 65536
	gn = cC + 16
	gp = 2147483647
	if uint32(gn) < uint32(gp) {
		goto aX
	}
	gq = gp
aY:
	*(*int32)(unsafe.Add(a, uint32(cD)+12)) = gq
	qB = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = qB
	qC = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = qC
	i4 = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	bN = aD + base.I32_trunc_sat_f64_u(i4)
	mc = 257
	*(*uint16)(unsafe.Add(a, uint32(bN)+16)) = uint16(mc)
	hY = 0
	*(*int64)(unsafe.Add(a, uint32(bN)+32)) = hY
	*(*int64)(unsafe.Add(a, uint32(bN)+24)) = hY
	md = 2
	*(*uint16)(unsafe.Add(a, uint32(bN))) = uint16(md)
	gr = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[34])))
	if gr != 0 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = bf
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = bg
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aO
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = a9
	me = 0
	mf = m.G0
	aE = mf - 32
	m.G0 = aE
	mg = *(*int32)(unsafe.Add(a, _consts[20]))
	bO = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[35])))
	dK = Fn2603(m, bO, bO)
	a = m.M
	gs = bO << 3
	if gs == me {
		goto a0
	}
	dL = *(*int32)(unsafe.Add(a, _consts[20]))
	mh = *(*int32)(unsafe.Add(a, uint32(dL+dK)+4))
	base.MemoryCopy(m, dL+mh, dL+107504, gs)
a0:
	if bO < 1 {
		goto a1
	}
	mi = 0
	mj = *(*int32)(unsafe.Add(a, _consts[20]))
	dM = 107504
	dN = mi
	dO = mj
a2:
	hZ = *(*int64)(unsafe.Add(a, uint32(dO+dM)))
	if hZ&-8796093022208 != -1618481116086272 {
		gt = dO
		goto a3
	}
	mk = Fn2612(m, base.I32_wrap_i64(hZ))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(aE)+16)) = base.F64_convert_i32_u(mk)
	h0 = 72
	*(*int64)(unsafe.Add(a, uint32(aE)+24)) = h0
	*(*int64)(unsafe.Add(a, uint32(aE)+8)) = h0
	qD = *(*int64)(unsafe.Add(a, uint32(aE)+16))
	*(*int64)(unsafe.Add(a, uint32(aE))) = qD
	Fn2609(m, dK, dN, aE)
	a = m.M
	ml = *(*int32)(unsafe.Add(a, _consts[20]))
	gt = ml
a3:
	gu = dN + 1
	if bO != gu {
		dM = dM + 8
		dN = gu
		dO = gt
		goto a2
	}
a1:
	m.G0 = aE + 32
	h1 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = h1
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = base.F64_convert_i32_u(dK)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = bf
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = bg
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aD
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = a9
	qE = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = qE
	qF = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = qF
	qG = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = qG
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = h1
	Fn1487(m, b+2416, b+920, 1070000, b+904)
	a = m.M
	mm = m.ExcPending
	if mm != 0 {
		goto a
	}
a4:
	qH = *(*int64)(unsafe.Add(a, uint32(aO)))
	dP = a2
	dQ = a3
	eG = bf
	fd = bm
	eH = bg
	fe = bn
	dR = a4
	dS = a5
	dT = a6
	dU = a7
	dV = a8
	dW = aD
	dX = aO
	ff = bo
	dY = a9
	fg = i4
	eI = qH
	goto o
K:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = c1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = c2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = dl
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = cy
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = cz
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = dm
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = cA
	qz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = qz
	qA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = qA
	lZ = Fn2518(m, b+936)
	a = m.M
	if lZ != 0 {
		dP = cr
		dQ = cs
		eG = c1
		fd = dk
		eH = c2
		fe = dl
		dR = ct
		dS = cu
		dT = cv
		dU = cw
		dV = cx
		dW = cy
		dX = cz
		ff = dm
		dY = cA
		fg = i3
		eI = hX
		goto o
	}
	a2 = cr
	a3 = cs
	bf = c1
	bm = dk
	bg = c2
	bn = dl
	a4 = ct
	a5 = cu
	a6 = cv
	a7 = cw
	a8 = cx
	aD = cy
	aO = cz
	bo = dm
	a9 = cA
	goto p
L:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = be
	if 1 < uint64(be+-1) {
		goto a5
	}
	i2 = float64(0)
	if base.F64_gt(bl, i2)|base.F64_lt(bl, i2) != 1 {
		a2 = bD
		a3 = bE
		bf = bV
		bm = b5
		bg = bW
		bn = b6
		a4 = bF
		a5 = bG
		a6 = bH
		a7 = bI
		a8 = bJ
		aD = bK
		aO = bL
		bo = b7
		a9 = bM
		goto p
	}
	dP = bD
	dQ = bE
	eG = bV
	fd = b5
	eH = bW
	fe = b6
	dR = bF
	dS = bG
	dT = bH
	dU = bI
	dV = bJ
	dW = bK
	dX = bL
	ff = b7
	dY = bM
	fg = bl
	eI = be
	goto o
q:
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = eA
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = e8
	i0 = float64(0)
	hR = 7
	if bS != 1 {
		goto a6
	}
	if base.F64_eq(bZ, float64(-1)) != 0 {
		fc = i0
		c0 = hR
		goto M
	}
a6:
	eF = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = eF
	hS = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = hS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = E
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ac
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = eF
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = hS
	qi = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = qi
	qj = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = qj
	bB = b + 1000
	a0 = b + 984
	lG = m.G0
	aB = lG - 32
	m.G0 = aB
	hT = *(*int64)(unsafe.Add(a, uint32(bB)+8))
	if hT != eF {
		goto a7
	}
	qk = *(*int64)(unsafe.Add(a, uint32(a0)+8))
	tn = *(*float64)(unsafe.Add(a, uint32(bB)))
	to = *(*float64)(unsafe.Add(a, uint32(a0)))
	cn = base.B2i32(qk == 1) & base.F64_eq(tn, to)
r:
	m.G0 = aB + 32
	if cn != 0 {
		fc = i0
		c0 = hR
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(B))) = bS
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = bZ
	qp = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = qp
	qq = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = qq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = X
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = B
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ac
	ga = b + 2496
	lI = 2
	gb = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	gc = int32(*(*uint16)(unsafe.Add(a, uint32(gb<<1)+uint32(_consts[27]))))
	dD = gb * 12
	co = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[28])))
	lJ = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[29])))
	if uint32(lJ) <= uint32(co) {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[28]))) = co + gc
	lK = *(*int32)(unsafe.Add(a, _consts[30]))
	lL = 7
	*(*uint8)(unsafe.Add(a, uint32(lK+int32(uint32(co)>>4)))) = uint8(lL)
	cp = co
a9:
	*(*int64)(unsafe.Add(a, uint32(ga)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ga))) = base.F64_convert_i32_u(cp)
	lN = 0
	lO = *(*int32)(unsafe.Add(a, _consts[20]))
	cq = lO + cp
	*(*uint16)(unsafe.Add(a, uint32(cq)+2)) = uint16(lI)
	*(*uint16)(unsafe.Add(a, uint32(cq))) = uint16(lN)
	*(*int64)(unsafe.Add(a, uint32(cq)+4)) = 65536
	gd = cp + 16
	ge = 2147483647
	if uint32(gd) < uint32(ge) {
		goto ba
	}
	gf = ge
bb:
	*(*int32)(unsafe.Add(a, uint32(cq)+12)) = gf
	qr = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = qr
	qs = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = qs
	i1 = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	a1 = T + base.I32_trunc_sat_f64_u(i1)
	*(*uint8)(unsafe.Add(a, uint32(a1)+16)) = uint8(bS)
	*(*float64)(unsafe.Add(a, uint32(a1)+24)) = bZ
	tr = *(*float64)(unsafe.Add(a, uint32(b)+3184))
	*(*float64)(unsafe.Add(a, uint32(a1)+32)) = tr
	qt = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*uint8)(unsafe.Add(a, uint32(a1)+17)) = uint8(qt)
	lP = 2
	*(*uint16)(unsafe.Add(a, uint32(a1))) = uint16(lP)
	gg = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[38])))
	if gg != 0 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = E
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = B
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ac
	lQ = 0
	lR = m.G0
	aC = lR - 32
	m.G0 = aC
	lS = *(*int32)(unsafe.Add(a, _consts[20]))
	bC = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[39])))
	dE = Fn2603(m, bC, bC)
	a = m.M
	gh = bC << 3
	if gh == lQ {
		goto bd
	}
	dF = *(*int32)(unsafe.Add(a, _consts[20]))
	lT = *(*int32)(unsafe.Add(a, uint32(dF+dE)+4))
	base.MemoryCopy(m, dF+lT, dF+107472, gh)
bd:
	if bC < 1 {
		goto be
	}
	lU = 0
	lV = *(*int32)(unsafe.Add(a, _consts[20]))
	dG = 107472
	dH = lU
	dI = lV
bf:
	hU = *(*int64)(unsafe.Add(a, uint32(dI+dG)))
	if hU&-8796093022208 != -1618481116086272 {
		gi = dI
		goto bg
	}
	lW = Fn2612(m, base.I32_wrap_i64(hU))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(aC)+16)) = base.F64_convert_i32_u(lW)
	hV = 72
	*(*int64)(unsafe.Add(a, uint32(aC)+24)) = hV
	*(*int64)(unsafe.Add(a, uint32(aC)+8)) = hV
	qu = *(*int64)(unsafe.Add(a, uint32(aC)+16))
	*(*int64)(unsafe.Add(a, uint32(aC))) = qu
	Fn2609(m, dE, dH, aC)
	a = m.M
	lX = *(*int32)(unsafe.Add(a, _consts[20]))
	gi = lX
bg:
	gj = dH + 1
	if bC != gj {
		dG = dG + 8
		dH = gj
		dI = gi
		goto bf
	}
be:
	m.G0 = aC + 32
	hW = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = hW
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = base.F64_convert_i32_u(dE)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = E
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ac
	qv = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = qv
	qw = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = qw
	qx = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = qx
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = hW
	Fn1487(m, b+2464, b+968, 1069928, b+952)
	a = m.M
	lY = m.ExcPending
	if lY != 0 {
		goto a
	}
bh:
	qy = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	fc = i1
	c0 = qy
M:
	*(*int64)(unsafe.Add(a, uint32(Y))) = c0
	bD = ao
	bE = ar
	bV = E
	b5 = W
	bW = F
	b6 = X
	bF = Y
	bG = A
	bH = Z
	bI = aa
	bJ = ab
	bK = T
	bL = B
	b7 = ad
	bM = ac
	bl = fc
	be = c0
	goto L
c:
	eE = 7
	*(*int64)(unsafe.Add(a, uint32(aZ))) = eE
	hQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = hQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = hQ
	cr = H
	cs = I
	c1 = bT
	dk = b2
	c2 = bU
	dl = b3
	ct = aZ
	cu = bu
	cv = bv
	cw = bw
	cx = bx
	cy = by
	cz = bz
	dm = b4
	cA = bA
	i3 = float64(0)
	hX = eE
	goto K
C:
	if fM != 0 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = E
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = B
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ac
	o3 = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = o3
	o4 = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = o4
	Fn2643(m, b+2704, b+1352, 72672, 1334384)
	a = m.M
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = E
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ac
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ad
	o5 = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = o5
	o6 = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = o6
	Fn2643(m, b+2688, b+1336, 72672, 1334456)
	a = m.M
	kh = m.ExcPending
	if kh != 0 {
		goto a
	}
	ki = 0
	kj = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, _consts[40])) = kj + -1
	o7 = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = o7
	o8 = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = o8
	o9 = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = o9
	eh = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = eh
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = eh
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = -4616189618054758400
	ei = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = ei
	eV = float64(0)
	iB = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	aj = H
	ak = I
	iC = iB
	hx = ei
	hy = 7
	hz = eh
	iD = float64(-1)
	iE = eV
	hA = E
	hB = F
	hC = ei
	iF = iB
	iG = eV
	iH = eV
bj:
	eW = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	eX = *(*float64)(unsafe.Add(a, uint32(b)+3168))
	hD = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	fN = base.I32_wrap_i64(hD)
	fO = -129
	fP = 67
	hE = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	fQ = base.I32_wrap_i64(hE)
	eY = iC
	ej = hx
	ek = hy
	el = hz
	eZ = iD
	e0 = iE
	em = hA
	en = hB
	eo = hC
	e1 = iF
	iI = eY
	aS = ej
	hF = ek
	hG = el
	iJ = eZ
	iK = e0
	cN = em
	cO = en
	hH = eo
	aK = e1
bk:
	kk = base.B2i32(aS != 1)
	if aS != 1 {
		goto bl
	}
	fR = base.B2i32(hE != 1) | base.F64_ne(aK, eX)
	if fR == 0 {
		goto s
	}
	aL = base.F64_convert_i32_u(fR)
d:
	*(*int64)(unsafe.Add(a, uint32(B))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = aL
	iO = float64(0)
	if base.F64_gt(aL, iO)|base.F64_lt(aL, iO) != 0 {
		cQ = hG
		da = iJ
		cR = cO
		goto N
	}
	c9 = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	cP = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	if cP&-129 != 67 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = E
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = B
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ac
	az = base.I32_trunc_sat_f64_u(c9)
	kn = *(*int32)(unsafe.Add(a, _consts[41]))
	if kn != az {
		goto bn
	}
	ko = 0
	*(*int32)(unsafe.Add(a, _consts[42])) = ko
bn:
	kp = *(*int32)(unsafe.Add(a, _consts[43]))
	if kp != az {
		goto bo
	}
	kq = 0
	*(*int32)(unsafe.Add(a, _consts[44])) = kq
bo:
	kr = *(*int32)(unsafe.Add(a, _consts[45]))
	if kr != az {
		goto bp
	}
	ks = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = ks
bp:
	kt = *(*int32)(unsafe.Add(a, _consts[47]))
	if kt != az {
		goto bq
	}
	ku = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = ku
bq:
	kv = *(*int32)(unsafe.Add(a, _consts[49]))
	if kv != az {
		goto br
	}
	kw = 0
	*(*int32)(unsafe.Add(a, _consts[50])) = kw
br:
	kx = *(*int32)(unsafe.Add(a, _consts[51]))
	if kx != az {
		goto bs
	}
	ky = 0
	*(*int32)(unsafe.Add(a, _consts[52])) = ky
bs:
	kz = *(*int32)(unsafe.Add(a, _consts[53]))
	if kz != az {
		goto bt
	}
	kA = 0
	*(*int32)(unsafe.Add(a, _consts[54])) = kA
bt:
	kB = *(*int32)(unsafe.Add(a, _consts[55]))
	if kB != az {
		goto bu
	}
	kC = 0
	*(*int32)(unsafe.Add(a, _consts[56])) = kC
bu:
	*(*int64)(unsafe.Add(a, uint32(A))) = cP
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = c9
	ep = cO
O:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = E
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = B
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ac
	pj = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = pj
	pk = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = pk
	pl = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = pl
	pm = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = pm
	Fn1532(m, b+2656, b+1272, b+1256)
	a = m.M
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	pn = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	tf = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	cQ = pn
	da = tf
	cR = ep
N:
	if aS != 1 {
		goto bv
	}
	fV = base.B2i32(hD != 1) | base.F64_ne(aK, eW)
	if fV == 0 {
		goto t
	}
	aM = base.F64_convert_i32_u(fV)
e:
	*(*int64)(unsafe.Add(a, uint32(B))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = aM
	iS = float64(0)
	if base.F64_gt(aM, iS)|base.F64_lt(aM, iS) != 0 {
		cT = cN
		goto P
	}
	db = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	cS = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	if cS&-129 != 67 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = E
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = B
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ac
	aA = base.I32_trunc_sat_f64_u(db)
	kG = *(*int32)(unsafe.Add(a, _consts[41]))
	if kG != aA {
		goto bx
	}
	kH = 0
	*(*int32)(unsafe.Add(a, _consts[42])) = kH
bx:
	kI = *(*int32)(unsafe.Add(a, _consts[43]))
	if kI != aA {
		goto by
	}
	kJ = 0
	*(*int32)(unsafe.Add(a, _consts[44])) = kJ
by:
	kK = *(*int32)(unsafe.Add(a, _consts[45]))
	if kK != aA {
		goto bz
	}
	kL = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = kL
bz:
	kM = *(*int32)(unsafe.Add(a, _consts[47]))
	if kM != aA {
		goto bA
	}
	kN = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = kN
bA:
	kO = *(*int32)(unsafe.Add(a, _consts[49]))
	if kO != aA {
		goto bB
	}
	kP = 0
	*(*int32)(unsafe.Add(a, _consts[50])) = kP
bB:
	kQ = *(*int32)(unsafe.Add(a, _consts[51]))
	if kQ != aA {
		goto bC
	}
	kR = 0
	*(*int32)(unsafe.Add(a, _consts[52])) = kR
bC:
	kS = *(*int32)(unsafe.Add(a, _consts[53]))
	if kS != aA {
		goto bD
	}
	kT = 0
	*(*int32)(unsafe.Add(a, _consts[54])) = kT
bD:
	kU = *(*int32)(unsafe.Add(a, _consts[55]))
	if kU != aA {
		goto bE
	}
	kV = 0
	*(*int32)(unsafe.Add(a, _consts[56])) = kV
bE:
	*(*int64)(unsafe.Add(a, uint32(A))) = cS
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = db
	eq = cN
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = E
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = B
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ac
	px = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = px
	py = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = py
	pz = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = pz
	pA = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = pA
	Fn1532(m, b+3056, b+1192, b+1176)
	a = m.M
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
	cT = eq
P:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = E
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = B
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ac
	pB = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = pB
	pC = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = pC
	Fn2643(m, b+2624, b+1160, 72672, 1334672)
	a = m.M
	kX = m.ExcPending
	if kX != 0 {
		goto a
	}
	th = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	pD = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(B))) = 2
	fZ = base.B2i32(pD == 1) & base.F64_eq(th, float64(3))
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = base.F64_convert_i32_u(fZ)
	if fZ != 1 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = E
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = B
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ac
	pE = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = pE
	pF = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = pF
	Fn2643(m, b+2608, b+1144, 93336, 1334744)
	a = m.M
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
	pG = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = pG
	pH = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = pH
	kZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if kZ != 72 {
		goto bG
	}
	hK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = hK
	ti = *(*float64)(unsafe.Add(a, uint32(b)+3184))
	k0 = *(*int32)(unsafe.Add(a, uint32(T+base.I32_trunc_sat_f64_u(ti))))
	*(*float64)(unsafe.Add(a, uint32(b)+3152)) = base.F64_convert_i32_u(k0)
	er = hK
bH:
	hL = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	if hL&4294967167 != 67 {
		goto bI
	}
	if er&4294967167 != 67 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = E
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = B
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ac
	pL = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = pL
	pM = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = pM
	pN = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = pN
	pO = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = pO
	Fn2618(m, b+2592, b+1080, b+1064)
	a = m.M
	pP = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = pP
	pQ = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = pQ
R:
	pX = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = pX
	pY = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = pY
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = E
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = B
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ac
	pZ = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = pZ
	p0 = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = p0
	Fn2643(m, b+2560, b+1048, 93304, 1334816)
	a = m.M
	k3 = m.ExcPending
	if k3 != 0 {
		goto a
	}
	dc = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	cU = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	if base.I32_wrap_i64(cU) != 7 {
		goto S
	}
	if base.I32_trunc_sat_f64_u(dc) != 0 {
		goto S
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	hM = bR & -129
	bY = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	al = base.I32_trunc_sat_f64_u(bY)
	iT = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	iU = *(*float64)(unsafe.Add(a, uint32(b)+3168))
	iV = *(*float64)(unsafe.Add(a, uint32(j)))
	p1 = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	tl = *(*float64)(unsafe.Add(a, uint32(b)+3056))
	hN = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	f0 = base.I32_wrap_i64(hN)
	dx = -129
	dy = 67
	hO = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	f1 = base.I32_wrap_i64(hO)
	hP = *(*int64)(unsafe.Add(a, uint32(j)+8))
	f2 = base.I32_wrap_i64(hP)
	dz = aj
	dA = ak
	et = aS
	eu = hF
	ev = cQ
	e2 = da
	e3 = iK
	ex = cT
	ez = cR
	e5 = aK
	e6 = iG
	e7 = iH
	e9 = tl
	eB = p1
	ao = dz
	ar = dA
	es = et
	aq = eu
	bS = ev
	bZ = e2
	av = e3
	ew = ex
	ey = ez
	e4 = e5
	dd = e6
	de = e7
	e8 = e9
	eA = eB
bJ:
	if es != 1 {
		goto bK
	}
	if hP != 1 {
		goto g
	}
	if base.F64_eq(e4, iV) != 0 {
		goto q
	}
g:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = av
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = aq
	k5 = base.B2i32(aq != 1)
	if aq != 1 {
		goto bL
	}
	cj = base.B2i32(hO == 1) & base.F64_eq(av, iU)
	ck = ar
T:
	if cj != 0 {
		goto bM
	}
	aw = ck
	b0 = base.F64_convert_i32_u(cj)
	cV = ey
	df = dd
U:
	*(*int64)(unsafe.Add(a, uint32(B))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = b0
	iX = float64(0)
	dB = base.F64_gt(b0, iX) | base.F64_lt(b0, iX)
	if dB != 0 {
		goto bN
	}
	fa = bZ
bO:
	if dB != 0 {
		goto bP
	}
	eC = bS
bQ:
	if dB == 0 {
		cW = eC
		dg = fa
		goto V
	}
	if hM != 67 {
		cW = eC
		dg = fa
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = E
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = B
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ac
	k6 = *(*int32)(unsafe.Add(a, _consts[41]))
	if k6 != al {
		goto bR
	}
	k7 = 0
	*(*int32)(unsafe.Add(a, _consts[42])) = k7
bR:
	k8 = *(*int32)(unsafe.Add(a, _consts[43]))
	if k8 != al {
		goto bS
	}
	k9 = 0
	*(*int32)(unsafe.Add(a, _consts[44])) = k9
bS:
	la = *(*int32)(unsafe.Add(a, _consts[45]))
	if la != al {
		goto bT
	}
	lb = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = lb
bT:
	lc = *(*int32)(unsafe.Add(a, _consts[47]))
	if lc != al {
		goto bU
	}
	ld = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = ld
bU:
	le = *(*int32)(unsafe.Add(a, _consts[49]))
	if le != al {
		goto bV
	}
	lf = 0
	*(*int32)(unsafe.Add(a, _consts[50])) = lf
bV:
	lg = *(*int32)(unsafe.Add(a, _consts[51]))
	if lg != al {
		goto bW
	}
	lh = 0
	*(*int32)(unsafe.Add(a, _consts[52])) = lh
bW:
	li = *(*int32)(unsafe.Add(a, _consts[53]))
	if li != al {
		goto bX
	}
	lj = 0
	*(*int32)(unsafe.Add(a, _consts[54])) = lj
bX:
	lk = *(*int32)(unsafe.Add(a, _consts[55]))
	if lk != al {
		goto bY
	}
	ll = 0
	*(*int32)(unsafe.Add(a, _consts[56])) = ll
bY:
	cW = bR
	dg = bY
V:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = av
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = aq
	if aq != 1 {
		goto bZ
	}
	cl = base.B2i32(hN == 1) & base.F64_eq(av, iT)
	cm = ao
W:
	if cl != 0 {
		goto b0
	}
	aN = cm
	b1 = base.F64_convert_i32_u(cl)
	cX = ew
	dh = de
X:
	*(*int64)(unsafe.Add(a, uint32(B))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = b1
	iZ = float64(0)
	dC = base.F64_gt(b1, iZ) | base.F64_lt(b1, iZ)
	if dC != 0 {
		goto b1
	}
	fb = e8
b2:
	if dC != 0 {
		goto b3
	}
	eD = eA
b4:
	if dC == 0 {
		di = fb
		cY = eD
		goto Y
	}
	if hM != 67 {
		di = fb
		cY = eD
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = E
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = B
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ac
	lm = *(*int32)(unsafe.Add(a, _consts[41]))
	if lm != al {
		goto b5
	}
	ln = 0
	*(*int32)(unsafe.Add(a, _consts[42])) = ln
b5:
	lo = *(*int32)(unsafe.Add(a, _consts[43]))
	if lo != al {
		goto b6
	}
	lp = 0
	*(*int32)(unsafe.Add(a, _consts[44])) = lp
b6:
	lq = *(*int32)(unsafe.Add(a, _consts[45]))
	if lq != al {
		goto b7
	}
	lr = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = lr
b7:
	ls = *(*int32)(unsafe.Add(a, _consts[47]))
	if ls != al {
		goto b8
	}
	lt = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = lt
b8:
	lu = *(*int32)(unsafe.Add(a, _consts[49]))
	if lu != al {
		goto b9
	}
	lv = 0
	*(*int32)(unsafe.Add(a, _consts[50])) = lv
b9:
	lw = *(*int32)(unsafe.Add(a, _consts[51]))
	if lw != al {
		goto ca
	}
	lx = 0
	*(*int32)(unsafe.Add(a, _consts[52])) = lx
ca:
	ly = *(*int32)(unsafe.Add(a, _consts[53]))
	if ly != al {
		goto cb
	}
	lz = 0
	*(*int32)(unsafe.Add(a, _consts[54])) = lz
cb:
	lA = *(*int32)(unsafe.Add(a, _consts[55]))
	if lA != al {
		goto cc
	}
	lB = 0
	*(*int32)(unsafe.Add(a, _consts[56])) = lB
cc:
	di = bY
	cY = bR
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = E
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = B
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ac
	qe = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = qe
	qf = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = qf
	Fn2643(m, b+2544, b+24, 97008, 1334888)
	a = m.M
	lC = m.ExcPending
	if lC != 0 {
		goto a
	}
	dj = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	if base.I32_wrap_i64(cZ) != 7 {
		goto Z
	}
	if base.I32_trunc_sat_f64_u(dj) != 0 {
		goto Z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = aq
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = E
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aq
	qg = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = qg
	Fn2643(m, b+2528, b+8, 91752, 1334960)
	a = m.M
	lD = m.ExcPending
	if lD != 0 {
		goto a
	}
	qh = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	tm = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	dz = aN
	dA = aw
	et = aq
	eu = qh
	ev = cW
	e2 = dg
	e3 = tm
	ex = cX
	ez = cV
	e5 = av
	e6 = df
	e7 = dh
	e9 = di
	eB = cY
	ao = dz
	ar = dA
	es = et
	aq = eu
	bS = ev
	bZ = e2
	av = e3
	ew = ex
	ey = ez
	e4 = e5
	dd = e6
	de = e7
	e8 = e9
	eA = eB
	goto bJ
E:
	hi = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = hi
	hj = 4681292251291189248
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = hj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = J
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = U
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = D
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = O
	oh = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = oh
	oi = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = oi
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = hj
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = hi
	Fn1121(m, b+2960, b+1704, b+1688)
	a = m.M
	jA = m.ExcPending
	if jA != 0 {
		goto a
	}
	s5 = *(*float64)(unsafe.Add(a, uint32(b)+2960))
	if base.F64_eq(s5, float64(0)) != 0 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = J
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = U
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = O
	oj = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = oj
	ok = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ok
	Fn2643(m, b+2928, b+1416, 95400, 1333592)
	a = m.M
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = hk
	is = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = is
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = J
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = U
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = O
	ol = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = ol
	om = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = om
	Fn2643(m, b+3184, b+1400, 95424, 1333664)
	a = m.M
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
	on = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = on
	oo = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = oo
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = J
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = U
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = O
	fu = b + 3136
	jD = 2
	fv = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	fw = int32(*(*uint16)(unsafe.Add(a, uint32(fv<<1)+uint32(_consts[27]))))
	dp = fv * 12
	cg = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[28])))
	jE = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[29])))
	if uint32(jE) <= uint32(cg) {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[28]))) = cg + fw
	jF = *(*int32)(unsafe.Add(a, _consts[30]))
	jG = 7
	*(*uint8)(unsafe.Add(a, uint32(jF+int32(uint32(cg)>>4)))) = uint8(jG)
	ch = cg
cf:
	*(*int64)(unsafe.Add(a, uint32(fu)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(fu))) = base.F64_convert_i32_u(ch)
	jI = 0
	jJ = *(*int32)(unsafe.Add(a, _consts[20]))
	ci = jJ + ch
	*(*uint16)(unsafe.Add(a, uint32(ci)+2)) = uint16(jD)
	*(*uint16)(unsafe.Add(a, uint32(ci))) = uint16(jI)
	*(*int64)(unsafe.Add(a, uint32(ci)+4)) = 65536
	fx = ch + 16
	fy = 2147483647
	if uint32(fx) < uint32(fy) {
		goto cg
	}
	fz = fy
ch:
	*(*int32)(unsafe.Add(a, uint32(ci)+12)) = fz
	s6 = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	aY = D + base.I32_trunc_sat_f64_u(s6)
	*(*uint8)(unsafe.Add(a, uint32(aY)+16)) = uint8(hk)
	*(*float64)(unsafe.Add(a, uint32(aY)+24)) = is
	s7 = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	*(*float64)(unsafe.Add(a, uint32(aY)+32)) = s7
	op = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*uint8)(unsafe.Add(a, uint32(aY)+17)) = uint8(op)
	jK = 2
	*(*uint16)(unsafe.Add(a, uint32(aY))) = uint16(jK)
	fA = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[61])))
	if fA != 0 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = J
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = U
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = O
	jL = 0
	jM = m.G0
	ay = jM - 32
	m.G0 = ay
	jN = *(*int32)(unsafe.Add(a, _consts[20]))
	bs = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[62])))
	dq = Fn2603(m, bs, bs)
	a = m.M
	fB = bs << 3
	if fB == jL {
		goto cj
	}
	dr = *(*int32)(unsafe.Add(a, _consts[20]))
	jO = *(*int32)(unsafe.Add(a, uint32(dr+dq)+4))
	base.MemoryCopy(m, dr+jO, dr+107440, fB)
cj:
	if bs < 1 {
		goto ck
	}
	jP = 0
	jQ = *(*int32)(unsafe.Add(a, _consts[20]))
	ds = 107440
	dt = jP
	du = jQ
cl:
	hl = *(*int64)(unsafe.Add(a, uint32(du+ds)))
	if hl&-8796093022208 != -1618481116086272 {
		fC = du
		goto cm
	}
	jR = Fn2612(m, base.I32_wrap_i64(hl))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(ay)+16)) = base.F64_convert_i32_u(jR)
	hm = 72
	*(*int64)(unsafe.Add(a, uint32(ay)+24)) = hm
	*(*int64)(unsafe.Add(a, uint32(ay)+8)) = hm
	oq = *(*int64)(unsafe.Add(a, uint32(ay)+16))
	*(*int64)(unsafe.Add(a, uint32(ay))) = oq
	Fn2609(m, dq, dt, ay)
	a = m.M
	jS = *(*int32)(unsafe.Add(a, _consts[20]))
	fC = jS
cm:
	fD = dt + 1
	if bs != fD {
		ds = ds + 8
		dt = fD
		du = fC
		goto cl
	}
ck:
	m.G0 = ay + 32
	hn = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = hn
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = base.F64_convert_i32_u(dq)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = J
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = U
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = D
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = O
	or = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = or
	os = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = os
	ot = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ot
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = hn
	Fn1487(m, b+2896, b+1384, 1069856, b+1368)
	a = m.M
	jT = m.ExcPending
	if jT != 0 {
		goto a
	}
cn:
	ou = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = ou
	ho = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = ho
	s8 = *(*float64)(unsafe.Add(a, uint32(b)+3168))
	bD = H
	bE = I
	bV = J
	b5 = K
	bW = U
	b6 = V
	bF = ai
	bG = R
	bH = P
	bI = Q
	bJ = z
	bK = D
	bL = S
	b7 = N
	bM = O
	bl = s8
	be = ho
	goto L
ap:
	if hh == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = J
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = U
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = O
	of = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = of
	og = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = og
	jz = Fn2518(m, b+1720)
	a = m.M
	if jz == 0 {
		goto F
	}
	goto E
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = J
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = U
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = O
	ov = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = ov
	ow = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = ow
	Fn2643(m, b+2880, b+1672, 94816, 1333736)
	a = m.M
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	s9 = *(*float64)(unsafe.Add(a, uint32(b)+2880))
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = s9
	cM = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = cM
	ox = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = ox
	ah = b + 3176
	if 1 < uint64(cM+-1) {
		goto co
	}
	it = *(*float64)(unsafe.Add(a, uint32(b)+3168))
	iu = float64(0)
	if base.F64_gt(it, iu)|base.F64_lt(it, iu) == 1 {
		goto aa
	}
v:
	ed = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = ed
	oC = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = oC
	if 1 < uint64(ed+-1) {
		goto cp
	}
	iv = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	iw = float64(0)
	if base.F64_gt(iv, iw)|base.F64_lt(iv, iw) != 1 {
		goto w
	}
ab:
	ht = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = hu
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = J
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = U
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = ht
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = hu
	Fn2643(m, b+2816, b+1592, 95480, 1333880)
	a = m.M
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	ee = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = ee
	ta = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = ta
	if 1 < uint64(ee+-1) {
		goto cq
	}
	ix = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	iy = float64(0)
	if base.F64_gt(ix, iy)|base.F64_lt(ix, iy) == 1 {
		goto ac
	}
x:
	ef = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = ef
	oN = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = oN
	if 1 < uint64(ef+-1) {
		goto cr
	}
	iz = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	iA = float64(0)
	if base.F64_gt(iz, iA)|base.F64_lt(iz, iA) == 1 {
		goto ad
	}
	bT = J
	b2 = K
	bU = U
	b3 = V
	aZ = ah
	bu = R
	bv = P
	bw = Q
	bx = z
	by = D
	bz = S
	b4 = N
	bA = O
	goto c
ce:
	jH = Fn2534(m, fw, 7)
	a = m.M
	ch = jH
	goto cf
cg:
	fz = fx
	goto ch
ci:
	*(*uint16)(unsafe.Add(a, uint32(aY)+6)) = uint16(fA)
	goto cn
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = J
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = U
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = O
	oA = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = oA
	oB = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = oB
	Fn2643(m, b+2864, b+1640, 94840, 1333808)
	a = m.M
	jW = m.ExcPending
	if jW != 0 {
		goto a
	}
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = hq
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = hq
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = hp
	goto v
co:
	if cM == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = J
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = U
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = O
	oy = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = oy
	oz = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = oz
	jV = Fn2518(m, b+1656)
	a = m.M
	if jV == 0 {
		goto v
	}
	goto aa
w:
	hr = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = hr
	hs = 4679405489337925632
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = hs
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = J
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = U
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = D
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = hr
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = hs
	Fn1541(m, b+2848, b+1608, -199021106)
	a = m.M
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	oF = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = oF
	oG = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = oG
	goto ab
cp:
	if ed == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = J
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = U
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = O
	oD = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = oD
	oE = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = oE
	jX = Fn2518(m, b+1624)
	a = m.M
	if jX != 0 {
		goto ab
	}
	goto w
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = J
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = U
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = O
	oJ = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = oJ
	oK = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = oK
	Fn2643(m, b+2800, b+1560, 95480, 1333952)
	a = m.M
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = hw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = J
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = U
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = hv
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = hw
	oL = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = oL
	oM = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = oM
	Fn1724(m, b+3200, b+1544, b+1528)
	a = m.M
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	goto x
cq:
	if ee == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = J
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = U
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = O
	oH = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = oH
	oI = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = oI
	j0 = Fn2518(m, b+1576)
	a = m.M
	if j0 == 0 {
		goto x
	}
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = J
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = U
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = O
	oQ = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = oQ
	oR = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = oR
	Fn2643(m, b+2784, b+1496, 98776, 1334024)
	a = m.M
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	oS = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	if oS != 1 {
		goto cs
	}
	tb = *(*float64)(unsafe.Add(a, uint32(b)+2784))
	if base.F64_eq(tb, float64(0)) != 0 {
		bT = J
		b2 = K
		bU = U
		b3 = V
		aZ = ah
		bu = R
		bv = P
		bw = Q
		bx = z
		by = D
		bz = S
		b4 = N
		bA = O
		goto c
	}
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = J
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = U
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = O
	oT = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = oT
	oU = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = oU
	Fn2643(m, b+2768, b+1480, 95496, 1334096)
	a = m.M
	j5 = m.ExcPending
	if j5 != 0 {
		goto a
	}
	oV = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = oV
	tc = *(*float64)(unsafe.Add(a, uint32(b)+2768))
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = tc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = J
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = U
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = O
	oW = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = oW
	oX = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = oX
	Fn2643(m, b+2752, b+1464, 95512, 1334168)
	a = m.M
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = bQ
	bX = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = J
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = bQ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = O
	oY = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = oY
	oZ = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = oZ
	Fn2643(m, b+2736, b+1448, 95528, 1334240)
	a = m.M
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	o0 = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = o0
	td = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = td
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = J
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = bQ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = O
	o1 = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = o1
	o2 = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = o2
	Fn2643(m, b+2720, b+1432, 95544, 1334312)
	a = m.M
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	j9 = 0
	fE = *(*int32)(unsafe.Add(a, _consts[40]))
	fF = fE + 1
	*(*int32)(unsafe.Add(a, _consts[40])) = fF
	eg = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = eg
	eU = *(*float64)(unsafe.Add(a, uint32(b)+2720))
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = eU
	ka = *(*int32)(unsafe.Add(a, _consts[63]))
	if fE < ka {
		fJ = fF
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = eg
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = eU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = bQ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = O
	kb = 0
	fG = *(*int32)(unsafe.Add(a, _consts[40]))
	dv = *(*int32)(unsafe.Add(a, _consts[63]))
	if fG <= dv {
		fH = dv
		goto ct
	}
	dw = dv
cu:
	if dw != 0 {
		goto cv
	}
	bt = 8
cw:
	if bt < fG {
		dw = bt
		goto cu
	}
	*(*int32)(unsafe.Add(a, _consts[63])) = bt
	fH = bt
ct:
	kc = 0
	kd = *(*int32)(unsafe.Add(a, _consts[64]))
	fI = Fn931(m, kd, fH*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[64])) = fI
	if fI != 0 {
		goto cx
	}
	Fn1334(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cr:
	if ef == 0 {
		bT = J
		b2 = K
		bU = U
		b3 = V
		aZ = ah
		bu = R
		bv = P
		bw = Q
		bx = z
		by = D
		bz = S
		b4 = N
		bA = O
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = J
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = U
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = O
	oO = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = oO
	oP = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = oP
	j3 = Fn2518(m, b+1512)
	a = m.M
	if j3 == 0 {
		bT = J
		b2 = K
		bU = U
		b3 = V
		aZ = ah
		bu = R
		bv = P
		bw = Q
		bx = z
		by = D
		bz = S
		b4 = N
		bA = O
		goto c
	}
	goto ad
ae:
	kf = *(*int32)(unsafe.Add(a, _consts[64]))
	fK = kf + fJ*164 + -164
	fL = b + 1788
	if fL == 0 {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(fK)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(fK))) = fL
	E = eg
	W = eU
	F = bQ
	X = bX
	Y = ah
	A = R
	Z = P
	aa = Q
	ab = z
	T = D
	B = S
	ad = N
	ac = O
	fM = 0
	goto C
cx:
	ke = *(*int32)(unsafe.Add(a, _consts[40]))
	fJ = ke
	goto ae
cv:
	bt = dw << 1
	goto cw
cy:
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	lE = 0
	lF = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, _consts[40])) = lF + -1
	bT = E
	b2 = W
	bU = F
	b3 = X
	aZ = Y
	bu = A
	bv = Z
	bw = aa
	bx = ab
	by = T
	bz = B
	b4 = ad
	bA = ac
	goto c
s:
	*(*int64)(unsafe.Add(a, uint32(B))) = 2
	fU = base.B2i32(cO != 1) | base.F64_ne(X, float64(0))
	iN = base.F64_convert_i32_u(fU)
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = iN
	if fU != 1 {
		aL = iN
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = E
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = B
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ac
	pe = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = pe
	pf = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = pf
	Fn2643(m, b+2672, b+1288, 72672, 1334528)
	a = m.M
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	pg = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = pg
	ph = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = ph
	pi = *(*int64)(unsafe.Add(a, uint32(A)))
	te = *(*float64)(unsafe.Add(a, uint32(b)+3184))
	aL = base.F64_convert_i32_u(base.B2i32(pi != 1) | base.F64_ne(te, float64(3)))
	goto d
bl:
	fS = base.I32_wrap_i64(aS)
	if fS&-129 != 67 {
		goto cz
	}
	if fQ&fO == fP {
		goto cA
	}
cz:
	if fS != fQ {
		aL = float64(1)
		goto d
	}
	kl = base.B2i32(base.I32_trunc_sat_f64_u(aK) != base.I32_trunc_sat_f64_u(eX))
	if kl == 0 {
		goto s
	}
	if base.I32_trunc_sat_f64_u(aK) != base.I32_trunc_sat_f64_u(eX) {
		goto cB
	}
	iL = float64(0)
cC:
	aL = iL
	goto d
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = E
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = B
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ac
	pa = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = pa
	pb = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = pb
	pc = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = pc
	pd = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = pd
	fT = Fn2625(m, b+1320, b+1304)
	a = m.M
	if fT != 0 {
		goto s
	}
	if fT != 0 {
		goto cD
	}
	iM = float64(1)
cE:
	aL = iM
	goto d
cB:
	iL = float64(1)
	goto cC
cD:
	iM = float64(0)
	goto cE
bm:
	*(*int64)(unsafe.Add(a, uint32(A))) = cP
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = c9
	if cP != 1 {
		ep = F
		goto O
	}
	if F != 1 {
		ep = F
		goto O
	}
	hI = 1
	cQ = hI
	da = base.F64_add(c9, X)
	cR = hI
	goto N
t:
	*(*int64)(unsafe.Add(a, uint32(B))) = 2
	fY = base.B2i32(cN != 1) | base.F64_ne(W, float64(0))
	iR = base.F64_convert_i32_u(fY)
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = iR
	if fY != 1 {
		aM = iR
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = E
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = B
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ac
	ps = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ps
	pt = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = pt
	Fn2643(m, b+2640, b+1208, 72672, 1334600)
	a = m.M
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	pu = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = pu
	pv = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = pv
	pw = *(*int64)(unsafe.Add(a, uint32(A)))
	tg = *(*float64)(unsafe.Add(a, uint32(b)+3184))
	aM = base.F64_convert_i32_u(base.B2i32(pw != 1) | base.F64_ne(tg, float64(3)))
	goto e
bv:
	fW = base.I32_wrap_i64(aS)
	if fW&-129 != 67 {
		goto cF
	}
	if fN&fO == fP {
		goto cG
	}
cF:
	if fW != fN {
		aM = float64(1)
		goto e
	}
	kE = base.B2i32(base.I32_trunc_sat_f64_u(aK) != base.I32_trunc_sat_f64_u(eW))
	if kE == 0 {
		goto t
	}
	if base.I32_trunc_sat_f64_u(aK) != base.I32_trunc_sat_f64_u(eW) {
		goto cH
	}
	iP = float64(0)
cI:
	aM = iP
	goto e
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = E
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = B
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ac
	po = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = po
	pp = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = pp
	pq = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = pq
	pr = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = pr
	fX = Fn2625(m, b+1240, b+1224)
	a = m.M
	if fX != 0 {
		goto t
	}
	if fX != 0 {
		goto cJ
	}
	iQ = float64(1)
cK:
	aM = iQ
	goto e
cH:
	iP = float64(1)
	goto cI
cJ:
	iQ = float64(0)
	goto cK
bw:
	*(*int64)(unsafe.Add(a, uint32(A))) = cS
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = db
	if cS != 1 {
		eq = E
		goto Q
	}
	if E != 1 {
		eq = E
		goto Q
	}
	hJ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = hJ
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = base.F64_add(db, W)
	cT = hJ
	goto P
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = E
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = B
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ac
	pI = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = pI
	pJ = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = pJ
	Fn1721(m, b+3152, b+1128)
	a = m.M
	k1 = m.ExcPending
	if k1 != 0 {
		goto a
	}
	pK = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	er = pK
	goto bH
u:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = E
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = B
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ac
	pR = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = pR
	pS = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = pS
	pT = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = pT
	pU = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = pU
	Fn1035(m, b+2576, b+1112, b+1096)
	a = m.M
	k2 = m.ExcPending
	if k2 != 0 {
		goto a
	}
	pV = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = pV
	pW = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = pW
	goto R
bI:
	if hL != 1 {
		goto u
	}
	if er != 1 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 1
	tj = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	tk = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = base.F64_add(tj, tk)
	goto R
S:
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = cU
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = dc
	eY = dc
	ej = cU
	ek = hH
	el = cQ
	eZ = da
	e0 = iI
	em = cT
	en = cR
	eo = cU
	e1 = dc
	iI = eY
	aS = ej
	hF = ek
	hG = el
	iJ = eZ
	iK = e0
	cN = em
	cO = en
	hH = eo
	aK = e1
	goto bk
cL:
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = cY
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = cZ
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = dj
	aj = aN
	ak = aw
	iC = dj
	hx = cZ
	hy = aq
	hz = cW
	iD = dg
	iE = av
	hA = cX
	hB = cV
	hC = cZ
	iF = dj
	iG = df
	iH = dh
	goto bj
bK:
	f3 = base.I32_wrap_i64(es)
	if f3&-129 != 67 {
		goto cM
	}
	if f2&dx == dy {
		goto cN
	}
cM:
	if f3 != f2 {
		goto g
	}
	if base.I32_trunc_sat_f64_u(e4) != base.I32_trunc_sat_f64_u(iV) {
		goto g
	}
	goto q
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = E
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = B
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ac
	p2 = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = p2
	p3 = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = p3
	p4 = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = p4
	p5 = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = p5
	k4 = Fn2625(m, b+1032, b+1016)
	a = m.M
	if k4 != 0 {
		goto q
	}
	goto g
bL:
	f4 = base.I32_wrap_i64(aq)
	if f4&-129 != 67 {
		goto cO
	}
	if f1&dx == dy {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ao
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ar
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = E
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = W
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = F
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = X
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Y
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = A
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = Z
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aa
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ab
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = B
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ad
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ac
		p6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
		*(*int64)(unsafe.Add(a, uint32(b)+96)) = p6
		p7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
		*(*int64)(unsafe.Add(a, uint32(b)+88)) = p7
		p8 = *(*int64)(unsafe.Add(a, uint32(b)+3168))
		*(*int64)(unsafe.Add(a, uint32(b)+72)) = p8
		p9 = *(*int64)(unsafe.Add(a, uint32(b)+3176))
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = p9
		f5 = Fn2625(m, b+88, b+72)
		a = m.M
		cj = f5
		ck = f5
		goto T
	}
cO:
	if f4 != f1 {
		aw = ar
		b0 = float64(0)
		cV = ey
		df = dd
		goto U
	}
	cj = base.B2i32(base.I32_trunc_sat_f64_u(av) == base.I32_trunc_sat_f64_u(iU))
	ck = ar
	goto T
bM:
	iW = base.F64_add(dd, float64(1))
	aw = ck
	b0 = base.F64_convert_i32_u(base.B2i32(F == 1) & base.F64_eq(iW, X))
	cV = F
	df = iW
	goto U
bN:
	fa = bY
	goto bO
bP:
	eC = bR
	goto bQ
bZ:
	f6 = base.I32_wrap_i64(aq)
	if f6&-129 != 67 {
		goto cP
	}
	if f0&dx == dy {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ao
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aw
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = E
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = W
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = F
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = X
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Y
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = A
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = Z
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aa
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ab
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = B
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ad
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ac
		qa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = qa
		qb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = qb
		qc = *(*int64)(unsafe.Add(a, uint32(b)+3088))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = qc
		qd = *(*int64)(unsafe.Add(a, uint32(b)+3096))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = qd
		f7 = Fn2625(m, b+56, b+40)
		a = m.M
		cl = f7
		cm = f7
		goto W
	}
cP:
	if f6 != f0 {
		aN = ao
		b1 = float64(0)
		cX = ew
		dh = de
		goto X
	}
	cl = base.B2i32(base.I32_trunc_sat_f64_u(av) == base.I32_trunc_sat_f64_u(iT))
	cm = ao
	goto W
b0:
	iY = base.F64_add(de, float64(1))
	aN = cm
	b1 = base.F64_convert_i32_u(base.B2i32(E == 1) & base.F64_eq(iY, W))
	cX = E
	dh = iY
	goto X
b1:
	fb = bY
	goto b2
b3:
	eD = bR
	goto b4
Z:
	goto cL
a7:
	f8 = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	f9 = base.I32_wrap_i64(hT)
	if f9&-129 != 67 {
		goto cQ
	}
	if f8&-129 == 67 {
		ql = *(*int64)(unsafe.Add(a, uint32(bB)+8))
		*(*int64)(unsafe.Add(a, uint32(aB)+24)) = ql
		qm = *(*int64)(unsafe.Add(a, uint32(bB)))
		*(*int64)(unsafe.Add(a, uint32(aB)+16)) = qm
		qn = *(*int64)(unsafe.Add(a, uint32(a0)))
		*(*int64)(unsafe.Add(a, uint32(aB))) = qn
		qo = *(*int64)(unsafe.Add(a, uint32(a0)+8))
		*(*int64)(unsafe.Add(a, uint32(aB)+8)) = qo
		lH = Fn2625(m, aB+16, aB)
		a = m.M
		cn = lH
		goto r
	}
cQ:
	if f9 != f8 {
		cn = 0
		goto r
	}
	tp = *(*float64)(unsafe.Add(a, uint32(bB)))
	tq = *(*float64)(unsafe.Add(a, uint32(a0)))
	cn = base.B2i32(base.I32_trunc_sat_f64_u(tp) == base.I32_trunc_sat_f64_u(tq))
	goto r
a8:
	lM = Fn2534(m, gc, 7)
	a = m.M
	cp = lM
	goto a9
ba:
	gf = gd
	goto bb
bc:
	*(*uint16)(unsafe.Add(a, uint32(a1)+6)) = uint16(gg)
	goto bh
a5:
	if be == 0 {
		a2 = bD
		a3 = bE
		bf = bV
		bm = b5
		bg = bW
		bn = b6
		a4 = bF
		a5 = bG
		a6 = bH
		a7 = bI
		a8 = bJ
		aD = bK
		aO = bL
		bo = b7
		a9 = bM
		goto p
	}
	cr = bD
	cs = bE
	c1 = bV
	dk = b5
	c2 = bW
	dl = b6
	ct = bF
	cu = bG
	cv = bH
	cw = bI
	cx = bJ
	cy = bK
	cz = bL
	dm = b7
	cA = bM
	i3 = bl
	hX = be
	goto K
aV:
	l9 = Fn2534(m, gm, 7)
	a = m.M
	cC = l9
	goto aW
aX:
	gq = gn
	goto aY
aZ:
	*(*uint16)(unsafe.Add(a, uint32(bN)+6)) = uint16(gr)
	goto a4
ar:
	mr = Fn2534(m, gx, 7)
	a = m.M
	cF = mr
	goto as
at:
	gA = gy
	goto au
av:
	*(*uint16)(unsafe.Add(a, uint32(ba)+6)) = uint16(gB)
	goto aA
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = o
	if 9218868437227405311 < base.I64_reinterpret_f64(bp)&9223372036854775807 {
		d5 = 0
		goto cR
	}
	i6 = float64(4.294967296e+09)
	fh = base.F64_copysign(base.F64_sub(bp, base.F64_mul(base.F64_trunc(base.F64_mul(bp, float64(2.3283064365386963e-10))), i6)), bp)
	if base.F64_lt(fh, float64(0)) != 0 {
		goto cS
	}
	i7 = fh
cT:
	d5 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i7))
cR:
	gK = d5
	x = d5
	goto aE
cS:
	i7 = base.F64_add(fh, i6)
	goto cT
aG:
	fi = float64(9270)
	goto aH
H:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = o
	q2 = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = q2
	q3 = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = q3
	Fn2643(m, b+2336, b+824, 87792, 1335032)
	a = m.M
	mQ = m.ExcPending
	if mQ != 0 {
		goto a
	}
	eK = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = eK
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = h9
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = h9
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = eK
	tw = *(*float64)(unsafe.Add(a, uint32(b)+3168))
	d6 = base.I32_trunc_sat_f64_u(tw)
	ia = eK & 4294967295
	if ia != 7 {
		goto cU
	}
	if d6 == 0 {
		C = ax
		ap = aT
		as = aG
		goto b
	}
cU:
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = 0
	cJ = i + d6
	ib = *(*int64)(unsafe.Add(a, uint32(G)+8))
	jb = *(*float64)(unsafe.Add(a, uint32(G)))
	cK = base.I32_wrap_i64(ia)
	an = ax
	aX = float64(0)
	bh = aG
	aU = aT
	aV = aG
cV:
	ic = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = ic
	q4 = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = q4
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = ic
	mR = base.B2i32(cK != 72)
	if cK != 72 {
		goto cW
	}
	*(*int64)(unsafe.Add(a, uint32(h))) = 1
	mS = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = base.F64_convert_i32_u(mS)
cX:
	q9 = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	if q9 != 1 {
		goto cY
	}
	tx = *(*float64)(unsafe.Add(a, uint32(b)+3184))
	if base.F64_lt(aX, tx) == 0 {
		C = an
		ap = aU
		as = aV
		goto b
	}
cZ:
	re = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = re
	rf = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = rf
	if 1 < uint64(ib+-1) {
		goto c0
	}
	jc = float64(0)
	if base.F64_gt(jb, jc)|base.F64_lt(jb, jc) == 1 {
		goto af
	}
	cL = an
	c4 = bh
	c5 = aU
	c6 = aV
y:
	rH = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = rH
	rI = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = rI
	tA = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	je = base.F64_add(tA, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = je
	an = cL
	aX = je
	bh = c4
	aU = c5
	aV = c6
	goto cV
aK:
	if h8 == 0 {
		C = ax
		ap = aT
		as = aG
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = o
	q0 = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = q0
	q1 = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = q1
	mP = Fn2518(m, b+840)
	a = m.M
	if mP == 0 {
		C = ax
		ap = aT
		as = aG
		goto b
	}
	goto H
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = o
	q5 = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = q5
	q6 = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = q6
	Fn1721(m, b+2320, b+808)
	a = m.M
	mT = m.ExcPending
	if mT != 0 {
		goto a
	}
	q7 = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = q7
	q8 = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = q8
	goto cX
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = o
	ra = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ra
	rb = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = rb
	rc = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = rc
	rd = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = rd
	mU = Fn2637(m, b+792, b+776)
	a = m.M
	mV = m.ExcPending
	if mV != 0 {
		goto a
	}
	if mU != -1 {
		C = an
		ap = aU
		as = aV
		goto b
	}
	goto cZ
af:
	if cK != 72 {
		goto c1
	}
	if base.F64_gt(aX, float64(-1)) == 0 {
		goto ag
	}
	if base.F64_lt(aX, float64(4.294967296e+09)) == 0 {
		goto ag
	}
	aP = base.I32_trunc_sat_f64_u(aX)
	bb = an
c2:
	if 2147483646 < uint32(aP) {
		goto ah
	}
	if base.F64_ne(aX, base.F64_convert_i32_u(aP)) != 0 {
		goto ah
	}
	mX = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if uint32(mX) <= uint32(aP) {
		goto h
	}
	mY = *(*int32)(unsafe.Add(a, uint32(cJ)+8))
	if uint32(mY) <= uint32(aP) {
		goto h
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	aW = *(*int64)(unsafe.Add(a, uint32(i+mZ+aP<<3)))
	if aW == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(aW) {
		goto c3
	}
	fk = base.F64_reinterpret_i64(aW)
	eM = 1
ai:
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = eM
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = fk
	bc = bb
z:
	if base.I32_wrap_i64(bh) == 6 {
		ie = bh
		ig = aU
		ih = aV
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = o
	m4 = 0
	gS = Fn2512(m, m4, 6)
	a = m.M
	m5 = *(*int32)(unsafe.Add(a, _consts[20]))
	gT = gS + m5
	*(*int32)(unsafe.Add(a, uint32(gT)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(gT))) = gQ
	c3 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = c3
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = base.F64_convert_i32_u(gS)
	ie = c3
	ig = c3
	ih = c3
c4:
	aH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = o
	rD = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = rD
	rE = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = rE
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aH
	rF = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = rF
	rG = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = rG
	Fn880(m, b+2176, b+632, L, b+616, b+600, b+584)
	a = m.M
	m6 = m.ExcPending
	if m6 != 0 {
		goto a
	}
	cL = bc
	c4 = ie
	c5 = ig
	c6 = ih
	goto y
c0:
	if ib == 0 {
		cL = an
		c4 = bh
		c5 = aU
		c6 = aV
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = o
	rg = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = rg
	rh = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = rh
	mW = Fn2518(m, b+760)
	a = m.M
	if mW == 0 {
		cL = an
		c4 = bh
		c5 = aU
		c6 = aV
		goto y
	}
	goto af
c1:
	if cK&-129 != 67 {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = o
	rr = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = rr
	rs = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = rs
	rt = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = rt
	ru = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ru
	Fn1117(m, b+2240, b+712, b+696)
	a = m.M
	m2 = m.ExcPending
	if m2 != 0 {
		goto a
	}
	rv = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = rv
	rw = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = rw
	bc = an
	goto z
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = o
	if base.F64_gt(aX, float64(0)) != 0 {
		goto c6
	}
	d7 = 0
c7:
	aP = d7
	bb = d7
	goto c2
c6:
	d7 = -1
	goto c7
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = o
	rl = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = rl
	rm = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = rm
	rn = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = rn
	ro = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ro
	Fn1714(m, b+2256, b+680, b+664)
	a = m.M
	m1 = m.ExcPending
	if m1 != 0 {
		goto a
	}
	rp = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = rp
	rq = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = rq
	bc = bb
	goto z
h:
	id = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = id
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = base.F64_convert_i32_u(d6)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = id
	rj = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = rj
	Fn1614(m, b+2288, b+648, aP)
	a = m.M
	m0 = m.ExcPending
	if m0 != 0 {
		goto a
	}
	rk = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	tz = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	fk = tz
	eM = rk
	goto ai
c3:
	if aW&4398046511104 == 0 {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = o
	gR = b + 2304
	*(*int64)(unsafe.Add(a, uint32(gR)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(gR))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aW)), float64(2.251799813685248e+15))
	ri = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	ty = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	jd = ty
	eL = ri
c9:
	if base.I32_wrap_i64(eL) != 0 {
		fk = jd
		eM = eL
		goto ai
	}
	goto h
c8:
	jd = base.F64_convert_i32_u(base.I32_wrap_i64(aW))
	eL = int64(uint64(aW)>>43) & 255
	goto c9
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = o
	rx = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = rx
	ry = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ry
	rz = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = rz
	rA = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = rA
	Fn1714(m, b+2224, b+744, b+728)
	a = m.M
	m3 = m.ExcPending
	if m3 != 0 {
		goto a
	}
	rB = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = rB
	rC = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = rC
	bc = an
	goto z
m:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = o
	r5 = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = r5
	r6 = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = r6
	Fn2643(m, b+2080, b+456, 87784, 1343672)
	a = m.M
	nf = m.ExcPending
	if nf != 0 {
		goto a
	}
	r7 = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = r7
	r8 = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = r8
	r9 = *(*int64)(unsafe.Add(a, uint32(h)))
	if r9 != 1 {
		goto i
	}
	tC = *(*float64)(unsafe.Add(a, uint32(b)+3184))
	if base.F64_ne(tC, float64(22)) != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = o
	sa = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = sa
	sb = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = sb
	Fn2643(m, b+2064, b+440, 87824, 1343744)
	a = m.M
	ng = m.ExcPending
	if ng != 0 {
		goto a
	}
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = ij
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = ij
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = ii
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = o
	sc = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = sc
	sd = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = sd
	Fn2643(m, b+2048, b+424, 87936, 1343816)
	a = m.M
	nh = m.ExcPending
	if nh != 0 {
		goto a
	}
	ik = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = ik
	se = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = se
	if base.I32_wrap_i64(ik) != 7 {
		goto da
	}
	tD = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	if base.I32_trunc_sat_f64_u(tD) == 0 {
		goto db
	}
da:
	ni = *(*int32)(unsafe.Add(a, uint32(b)+3176))
	if ni != 7 {
		goto dc
	}
	tE = *(*float64)(unsafe.Add(a, uint32(b)+3168))
	if base.I32_trunc_sat_f64_u(tE) == 0 {
		eP = ap
		eQ = as
		goto aj
	}
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = o
	sf = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = sf
	sg = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = sg
	Fn2643(m, b+2032, b+408, 87936, 1343888)
	a = m.M
	nj = m.ExcPending
	if nj != 0 {
		goto a
	}
	nk = *(*int32)(unsafe.Add(a, uint32(b)+2040))
	tF = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	if base.B2i32(nk == 7)&base.B2i32(base.I32_trunc_sat_f64_u(tF) == 0)&cH != 1 {
		eP = ap
		eQ = as
		goto aj
	}
	if base.I32_wrap_i64(ap) == 6 {
		eO = ap
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = o
	nl = 0
	gW = Fn2512(m, nl, 6)
	a = m.M
	nm = *(*int32)(unsafe.Add(a, _consts[20]))
	gX = gW + nm
	*(*int32)(unsafe.Add(a, uint32(gX)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(gX))) = gQ
	il = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = il
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = base.F64_convert_i32_u(gW)
	eO = il
dd:
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = o
	sh = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = sh
	si = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = si
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aI
	sj = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = sj
	sk = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = sk
	Fn880(m, b+1984, b+392, L, b+376, b+360, b+344)
	a = m.M
	nn = m.ExcPending
	if nn != 0 {
		goto a
	}
	eP = eO
	eQ = eO
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = o
	sl = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = sl
	sm = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = sm
	Fn886(m, b+1968, L, b+328)
	a = m.M
	no = m.ExcPending
	if no != 0 {
		goto a
	}
	aQ = ae
	aR = y
	bi = eP
	bj = eQ
	bk = au
	goto f
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = o
	rR = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = rR
	rS = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = rS
	Fn2643(m, b+2128, b+552, 32800, 1341152)
	a = m.M
	na = m.ExcPending
	if na != 0 {
		goto a
	}
	rT = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = rT
	rU = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = rU
	goto aM
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = o
	rW = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = rW
	rX = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = rX
	Fn1032(m, b+2112, b+520)
	a = m.M
	nb = m.ExcPending
	if nb != 0 {
		goto a
	}
	gU = b + 2112
	goto aO
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = o
	if 9218868437227405311 < base.I64_reinterpret_f64(bq)&9223372036854775807 {
		d8 = 0
		goto de
	}
	jf = float64(4.294967296e+09)
	fl = base.F64_copysign(base.F64_sub(bq, base.F64_mul(base.F64_trunc(base.F64_mul(bq, float64(2.3283064365386963e-10))), jf)), bq)
	if base.F64_lt(fl, float64(0)) != 0 {
		goto df
	}
	jg = fl
dg:
	d8 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(jg))
de:
	gV = d8
	bd = d8
	goto aQ
df:
	jg = base.F64_add(fl, jf)
	goto dg
I:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = o
	r1 = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = r1
	r2 = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = r2
	Fn149(m, b+3184, L, b+488)
	a = m.M
	nd = m.ExcPending
	if nd != 0 {
		goto a
	}
	goto n
aR:
	if eN == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = o
	rZ = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = rZ
	r0 = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = r0
	nc = Fn2518(m, b+504)
	a = m.M
	if nc == 0 {
		goto n
	}
	goto I
i:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = o
	st = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = st
	su = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = su
	Fn2643(m, b+1904, b+264, 87840, 1344032)
	a = m.M
	nu = m.ExcPending
	if nu != 0 {
		goto a
	}
	im = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = in
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = in
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = im
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = o
	sv = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = sv
	sw = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = sw
	Fn2643(m, b+1888, b+248, 88008, 1344104)
	a = m.M
	nv = m.ExcPending
	if nv != 0 {
		goto a
	}
	sx = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = sx
	sy = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = sy
	sz = *(*int64)(unsafe.Add(a, uint32(h)))
	if sz != 1 {
		goto dh
	}
	gY = b + 3184
di:
	br = *(*float64)(unsafe.Add(a, uint32(gY)))
	if base.F64_lt(base.F64_abs(br), float64(9.223372036854776e+18)) == 0 {
		goto dj
	}
	gZ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(br))
	at = y
dk:
	if gZ&base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fi)) == 0 {
		goto ak
	}
	jl = *(*float64)(unsafe.Add(a, uint32(b)+3168))
	eR = int64(*(*uint32)(unsafe.Add(a, uint32(b)+3176)))
	if eR != 7 {
		goto dl
	}
	if base.I32_trunc_sat_f64_u(jl) == 0 {
		goto ak
	}
dl:
	g0 = base.I32_wrap_i64(eR)
	if g0 != 0 {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = o
	Fn2532(m, 42, 67560)
	a = m.M
	nx = m.ExcPending
	if nx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
db:
	np = *(*int32)(unsafe.Add(a, uint32(b)+3176))
	if np != 7 {
		goto dn
	}
	tG = *(*float64)(unsafe.Add(a, uint32(b)+3168))
	if base.I32_trunc_sat_f64_u(tG) == 0 {
		goto i
	}
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = o
	sn = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = sn
	so = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = so
	Fn2643(m, b+1952, b+312, 87936, 1343960)
	a = m.M
	nq = m.ExcPending
	if nq != 0 {
		goto a
	}
	nr = *(*int32)(unsafe.Add(a, uint32(b)+1960))
	if nr != 7 {
		goto do
	}
	tH = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	if base.I32_trunc_sat_f64_u(tH) == 0 {
		goto i
	}
do:
	if cH == 0 {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = o
	sp = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = sp
	sq = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = sq
	Fn149(m, b+1936, L, b+296)
	a = m.M
	ns = m.ExcPending
	if ns != 0 {
		goto a
	}
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = o
	sr = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = sr
	ss = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ss
	Fn886(m, b+1920, L, b+280)
	a = m.M
	nt = m.ExcPending
	if nt != 0 {
		goto a
	}
	aQ = ae
	aR = y
	bi = ap
	bj = as
	bk = au
	goto f
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = o
	sA = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = sA
	sB = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = sB
	Fn1032(m, b+1872, b+232)
	a = m.M
	nw = m.ExcPending
	if nw != 0 {
		goto a
	}
	gY = b + 1872
	goto di
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = o
	if 9218868437227405311 < base.I64_reinterpret_f64(br)&9223372036854775807 {
		d9 = 0
		goto dq
	}
	jj = float64(4.294967296e+09)
	fm = base.F64_copysign(base.F64_sub(br, base.F64_mul(base.F64_trunc(base.F64_mul(br, float64(2.3283064365386963e-10))), jj)), br)
	if base.F64_lt(fm, float64(0)) != 0 {
		goto dr
	}
	jk = fm
ds:
	d9 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(jk))
dq:
	gZ = d9
	at = d9
	goto dk
dr:
	jk = base.F64_add(fm, jj)
	goto ds
ak:
	eS = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = eS
	sM = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = sM
	if 1 < uint64(eS+-1) {
		goto dt
	}
	jm = *(*float64)(unsafe.Add(a, uint32(G)))
	jn = float64(0)
	if base.F64_gt(jm, jn)|base.F64_lt(jm, jn) == 1 {
		goto al
	}
	c7 = au
A:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = o
	sV = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = sV
	sW = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = sW
	Fn886(m, b+1792, L, b+104)
	a = m.M
	nH = m.ExcPending
	if nH != 0 {
		goto a
	}
	sX = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = sX
	sY = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = sY
	aQ = ae
	aR = at
	bi = ap
	bj = as
	bk = c7
	goto f
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = o
	sC = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = sC
	sD = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = sD
	sE = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = sE
	sF = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = sF
	Fn1562(m, b+1856, b+216, 4488, b+200, 1344176, 1)
	a = m.M
	ny = m.ExcPending
	if ny != 0 {
		goto a
	}
	sG = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = sG
	sH = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = sH
	*(*uint8)(unsafe.Add(a, uint32(g)+3952)) = uint8(eR)
	*(*float64)(unsafe.Add(a, uint32(g)+3944)) = jl
	if uint32(g0) < 3 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = o
	nz = 0
	g1 = *(*int32)(unsafe.Add(a, _consts[21]))
	if g1 == nz {
		goto B
	}
	if uint32(L) < uint32(g1) {
		goto du
	}
	nA = *(*int32)(unsafe.Add(a, _consts[22]))
	g2 = int32(uint32(L) >> 5)
	g3 = nA + g2&134217472 + g2&224
	sI = *(*int64)(unsafe.Add(a, uint32(g3)))
	sJ = *(*int64)(unsafe.Add(a, uint32(g3)+16))
	if sI&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(L)>>4)))%64))&(sJ^-1) == 0 {
		goto B
	}
du:
	nB = *(*int32)(unsafe.Add(a, _consts[23]))
	nC = 1
	*(*uint8)(unsafe.Add(a, uint32(nB+int32(uint32(L)>>9)))) = uint8(nC)
B:
	sK = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = sK
	sL = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = sL
	aQ = ae
	aR = at
	bi = ap
	bj = as
	bk = au
	goto f
al:
	if au == 6 {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = o
	nE = 0
	g4 = Fn2512(m, nE, 6)
	a = m.M
	nF = *(*int32)(unsafe.Add(a, _consts[20]))
	g5 = g4 + nF
	*(*int32)(unsafe.Add(a, uint32(g5)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(g5))) = gP + 585
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = base.F64_convert_i32_u(g4)
dv:
	aJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aJ
	sP = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = sP
	sQ = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = sQ
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aJ
	sR = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = sR
	sS = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = sS
	Fn881(m, b+1840, b+168, L, b+152, b+136, b+120)
	a = m.M
	nG = m.ExcPending
	if nG != 0 {
		goto a
	}
	sT = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = sT
	sU = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = sU
	c7 = 6
	goto A
dt:
	if eS == 0 {
		c7 = au
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = o
	sN = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = sN
	sO = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = sO
	nD = Fn2518(m, b+184)
	a = m.M
	if nD == 0 {
		c7 = au
		goto A
	}
	goto al
aT:
	hc = int32(s1)
	m.G0 = b
	hd = *(*int32)(unsafe.Add(a, uint32(hc+4)))
	eb = *(*int32)(unsafe.Add(a, uint32(hc)))
	he = b + 1788
	hf = *(*int32)(unsafe.Add(a, uint32(eb)+4))
	if hf == 0 {
		goto am
	}
	if he == 0 {
		goto am
	}
	nO = *(*int32)(unsafe.Add(a, uint32(eb)))
	if nO == he {
		goto dw
	}
	ec = 0
dx:
	if ec != 0 {
		nP = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
		tI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
		nQ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
		nR = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
		nS = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
		nT = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
		nU = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
		nV = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
		nW = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
		tJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
		s2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
		tK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
		s3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
		nX = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
		nY = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
		nZ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
		n0 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
		n1 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
		n2 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
		fp = ec
		c = n1
		d = n2
		e = n0
		f = nZ
		H = nY
		I = nX
		J = s3
		K = tK
		U = s2
		V = tJ
		ai = nW
		b9 = nV
		ca = nU
		cb = nT
		cc = nS
		cd = nR
		ce = nQ
		c8 = tI
		cf = nP
		fq = hd
		goto an
	}
	Fn21(m, eb, hd)
	a = m.M
	n3 = m.ExcPending
	if n3 != 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
am:
	base.Wasm_trap_unreachable()
	for {
	}
dw:
	ec = hf
	goto dx
}
func Fn771(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var us, b, ut, uu, f, c, uv, fH, fI, cE, a7, uw, ux, uy, uz, aL int32
	var uA, fJ, a8, fK, fL, fM, fN, uB, a9, fO, fP, uC, fQ, fR, uD, uE int32
	var uF, uG, fS, fT, uH, uI, uJ, Q, R, uK, uL, uM, uN, uO, uP, uQ int32
	var uR, S, T, uS, uT, uU, uV, uW, uX, uY, uZ, ba, bb, u0, u1, u2 int32
	var u3, fU, fV, cF, cG, u4, U, fW, fX, u5, bc, fY, fZ, u6, V, f0 int32
	var f1, u7, bd, f2, f3, u8, W, f4, f5, u9, be, f6, f7, va, X, f8 int32
	var f9, vb, bf, ga, gb, vc, vd, ve, cH, cI, vf, vg, vh, Y, Z, vi int32
	var vj, vk, vl, vm, vn, vo, vp, vq, gc, gd, vr, vs, vt, ge, gf, vu int32
	var vv, aa, gg, gh, vw, bg, i, j, gi, gj, vx, gk, gl, gm, gn, vy int32
	var vz, cJ, vA, vB, gp, gq, cK, bh, vC, vD, vE, vF, aM, vG, gr, bi int32
	var gs, cL, bj, vH, vI, gt, vJ, vK, vL, vM, vN, gu, vO, vP, vQ, gv int32
	var gw, cM, bk, vR, vS, vT, vU, bl, vV, vW, bm, gx, gy, gz, ab, vX int32
	var gA, vY, vZ, ac, v0, aN, cN, gB, cO, v1, v2, v3, cP, cQ, cR, v4 int32
	var v5, gC, gD, v6, v7, v8, v9, gE, gF, cS, bn, wa, wb, wc, aO, bo int32
	var wd, gG, we, cT, gH, gI, wf, wg, gJ, wh, wi, wj, wk, wl, n, gK int32
	var wm, gL, cU, wn, wo, wp, wq, wr, ws, wt, wu, gM, gN, cV, bp, wv int32
	var ww, wx, wy, bq, wz, wA, br, gO, gP, gQ, wB, wC, wD, gR, wE, cW int32
	var gS, gT, wF, gU, wG, cX, gV, gW, wH, gX, wI, cY, gY, gZ, wJ, g0 int32
	var wK, cZ, g1, g2, wL, wM, wN, wO, g3, g4, c0, bs, wP, wQ, wR, wS int32
	var bt, wT, wU, bu, g5, g6, g7, av, wV, g8, wW, wX, ad, wY, aP, c1 int32
	var g9, c2, wZ, w0, w1, c3, c4, c5, w2, w3, ha, hb, w4, w5, w6, hc int32
	var hd, c6, bv, w7, w8, w9, xa, bw, xb, xc, bx, he, hf, hg, aw, xd int32
	var hh, xe, xf, ae, xg, aQ, c7, hi, c8, xh, xi, xj, c9, da, db, xk int32
	var xl, hj, hk, xm, hl, hm, dc, by, xn, xo, xp, aR, bz, xq, hn, xr int32
	var dd, ho, hp, xs, xt, hq, xu, xv, hr, hs, xw, xx, xy, xz, xA, ht int32
	var hu, bA, bB, xB, xC, xD, xE, xF, xG, xH, xI, hv, hw, xJ, xK, xL int32
	var xM, xN, hx, hy, xO, xP, xQ, xR, xS, xT, xU, ax, xV, xW, xX, xY int32
	var xZ, x0, x1, hz, x2, x3, hA, hB, x4, bC, hC, hD, x5, x6, hE, hF int32
	var x7, hG, hH, x8, x9, hI, hJ, ya, yb, yc, hK, de, yd, o, hL, ye int32
	var hM, df, yf, yg, yh, yi, yj, yk, yl, ym, hN, hO, dg, bD, yn, yo int32
	var yp, yq, bE, yr, ys, bF, hP, hQ, hR, yt, yu, yv, hS, yw, dh, hT int32
	var hU, yx, hV, yy, di, hW, hX, yz, hY, yA, dj, hZ, h0, yB, h1, yC int32
	var dk, h2, h3, yD, yE, yF, yG, yH, yI, h4, h5, yJ, bG, yK, h6, dl int32
	var yL, p, h7, yM, h8, dm, yN, yO, yP, yQ, yR, yS, yT, yU, h9, ia int32
	var dn, bH, yV, yW, yX, yY, bI, yZ, y0, bJ, ib, ic, id, y1, y2, y3 int32
	var ie, y4, do, ig, ih, y5, ii, y6, dp, ij, ik, y7, il, y8, dq, im int32
	var in, y9, io, za, dr, ip, iq, zb, zc, zd, ze, zf, ir, is, zg, zh int32
	var zi, it, zj, zk, iu, zl, zm, zn, zo, zp, zq, zr, zs, zt, zu, zv int32
	var zw, zx, zy, zz, iv, iw, zA, zB, zC, aS, ix, ds, zD, iy, dt, iz int32
	var bK, du, iA, zE, zF, zG, zH, zI, zJ, zK, zL, zM, zN, zO, zP, iB int32
	var iC, iD, iE, zQ, zR, zS, zT, zU, zV, zW, zX, zY, zZ, af, u, z0 int32
	var z1, z2, iF, z3, z4, z5, z6, iG, z7, t, ay, z8, z9, iH, Aa, iI int32
	var iJ, Ab, Ac, Ad, Ae, iK, Af, iL, iM, Ag, Ah, Ai, Aj, iN, Ak, iO int32
	var iP, Al, Am, An, Ao, iQ, Ap, iR, iS, Aq, Ar, As, iT, At, Au, Av int32
	var iU, Aw, iV, iW, dv, Ax, Ay, iX, Az, AA, AB, AC, AD, AE, AF, az int32
	var iY, AG, iZ, AH, i0, i1, AI, AJ, aA, i2, AK, i3, AL, i4, i5, AM int32
	var AN, aB, i6, AO, AP, i7, AQ, i8, i9, AR, AS, AT, AU, ja, AV, AW int32
	var AX, AY, AZ, A0, dw, jb, dx, A1, jc, jd, je, dy, A2, A3, A4, A5 int32
	var jf, A6, A7, A8, A9, Ba, Bb, jg, jh, dz, Bc, Bd, Be, Bf, ji, jj int32
	var dA, Bg, Bh, jk, jl, jm, Bi, Bj, Bk, aC, jn, Bl, jo, Bm, jp, jq int32
	var Bn, Bo, aD, bL, Bp, jr, js, Bq, Br, Bs, jt, Bt, ju, jv, Bu, Bv int32
	var jw, jx, Bw, Bx, By, Bz, BA, BB, jy, jz, BC, jA, jB, jC, jD, dB int32
	var BD, q, jE, BE, jF, dC, BF, BG, BH, BI, BJ, BK, BL, BM, jG, jH int32
	var dD, bM, BN, BO, BP, BQ, bN, BR, BS, bO, jI, jJ, jK, BT, BU, BV int32
	var jL, BW, dE, jM, jN, BX, jO, BY, dF, jP, jQ, BZ, jR, B0, dG, jS int32
	var jT, B1, jU, B2, dH, jV, jW, B3, B4, B5, B6, B7, jX, jY, dI, bP int32
	var B8, B9, Ca, Cb, bQ, Cc, Cd, bR, jZ, j0, j1, aE, Ce, j2, Cf, Cg int32
	var ag, Ch, aT, dJ, j3, dK, Ci, Cj, Ck, dL, dM, dN, Cl, Cm, j4, j5 int32
	var Cn, Co, Cp, j6, j7, dO, bS, Cq, Cr, Cs, Ct, bT, Cu, Cv, bU, j8 int32
	var j9, ka, aF, Cw, kb, Cx, Cy, ah, Cz, aU, dP, kc, dQ, CA, CB, CC int32
	var dR, dS, dT, CD, CE, kd, ke, CF, kf, kg, kh, dU, bV, CG, CH, CI int32
	var aV, bW, ki, CJ, kj, CK, dV, kk, kl, CL, CM, km, CN, CO, CP, kn int32
	var ko, dW, bX, CQ, CR, CS, CT, bY, CU, CV, bZ, kp, kq, kr, aG, CW int32
	var ks, CX, CY, ai, CZ, aW, dX, kt, dY, C0, C1, C2, dZ, d0, d1, C3 int32
	var C4, ku, kv, C5, C6, C7, C8, C9, Da, Db, Dc, kw, Dd, De, aX, kx int32
	var d2, Df, ky, kz, Dg, Dh, d3, Di, Dj, Dk, Dl, Dm, Dn, kA, kB, Do int32
	var kC, kD, kE, d4, Dp, r, kF, Dq, kG, d5, Dr, Ds, Dt, Du, Dv, Dw int32
	var Dx, Dy, kH, kI, d6, b0, Dz, DA, DB, DC, b1, DD, DE, b2, kJ, kK int32
	var kL, DF, DG, DH, kM, DI, d7, kN, kO, DJ, kP, DK, d8, kQ, kR, DL int32
	var DM, DN, DO, DP, kS, kT, d9, b3, DQ, DR, DS, DT, b4, DU, DV, b5 int32
	var kU, kV, kW, aH, DW, kX, DX, DY, aj, DZ, aY, ea, kY, eb, D0, D1 int32
	var D2, ec, ed, ee, D3, D4, kZ, k0, D5, D6, D7, k1, k2, ef, b6, D8 int32
	var D9, Ea, Eb, b7, Ec, Ed, b8, k3, k4, k5, aI, Ee, k6, Ef, Eg, ak int32
	var Eh, aZ, eg, k7, eh, Ei, Ej, Ek, ei, ej, ek, El, Em, k8, k9, En int32
	var la, lb, lc, el, b9, Eo, Ep, Eq, a0, ca, ld, Er, le, Es, em, lf int32
	var lg, Et, Eu, lh, Ev, Ew, Ex, li, lj, en, cb, Ey, Ez, EA, EB, cc int32
	var EC, ED, cd, lk, ll, lm, aJ, EE, ln, EF, EG, al, EH, a1, eo, lo int32
	var ep, EI, EJ, EK, eq, er, es, EL, EM, lp, lq, EN, EO, EP, EQ, ER int32
	var ES, ET, EU, EV, EW, EX, EY, EZ, E0, E1 int32
	var e, E2, lr, E3, ls, lt, lu, E4, E5, a2, lv, E6, g, E7, E8, E9 int64
	var Fa, Fb, Fc, Fd, Fe, Ff, lw, Fg, Fh, Fi, Fj, Fk, Fl, Fm, Fn, Fo int64
	var Fp, Fq, Fr, Fs, Ft, Fu, Fv, Fw, Fx, Fy, Fz, FA, FB, FC, FD, FE int64
	var FF, FG, FH, FI, FJ, FK, FL, FM, FN, FO, FP, FQ, FR, FS, FT, FU int64
	var FV, FW, FX, FY, FZ, lx, ly, F0, F1, F2, lz, F3, F4, F5, F6, F7 int64
	var lA, lB, F8, F9, Ga, lC, Gb, Gc, Gd, Ge, Gf, lD, lE, Gg, Gh, Gi int64
	var lF, Gj, Gk, Gl, Gm, Gn, lG, lH, Go, Gp, Gq, lI, Gr, Gs, Gt, Gu int64
	var Gv, Gw, Gx, Gy, Gz, GA, GB, GC, GD, GE, GF, GG, GH, GI, GJ, GK int64
	var GL, GM, GN, GO, GP, GQ, GR, GS, GT, GU, GV, GW, GX, GY, GZ, G1 int64
	var G2, G3, G4, lJ, G5, G6, lK, G7, lL, lM, lN, et, lO, G8, G9, Ha int64
	var Hb, Hc, k, lP, Hd, eu, lQ, He, Hf, lR, lS, Hg, lT, Hh, lU, Hi int64
	var ev, lV, lW, Hj, Hk, Hl, Hm, Hn, Ho, lX, Hp, Hq, lY, Hr, lZ, ce int64
	var Hs, l4, l5, l6, Ht, ew, cf, l7, l8, Hu, Hv, a3, ex, ey, Hw, Hx int64
	var Hy, ez, Hz, HA, HB, eA, HC, HD, HE, HF, HG, HH, HI, eB, l9, ma int64
	var mb, HJ, mc, HK, HL, HM, HN, HO, md, me, mf, mg, HP, HQ, HR, HS int64
	var HT, HU, mh, mi, mj, mk, ml, cg, mm, mn, HV, HW, HX, HY, HZ, mo int64
	var mp, eC, am, mq, H0, H1, H2, H3, ch, ci, cj, mr, ms, H4, mt, an int64
	var mu, mv, mw, mx, H5, H6, H7, H8, H9, Ia, Ib, Ic, my, mz, mA, mB int64
	var eD, mC, mD, mE, eE, mF, mG, mH, mI, mJ, eF, mK, mL, mM, mN, mO int64
	var eG, mP, mQ, Id, Ie, If, Ig, mR, mS, mT, mU, Ih, Ii, Ij, Ik, Il int64
	var Im, In, Io, mV, mW, Ip, mX, Iq, Ir, Is, It, Iu, Iv, Iw, Ix, Iy int64
	var Iz, IA, IB, IC, ID, IE, IF, IG, mY, mZ, IH, m0, II, IJ, IK, IL int64
	var IM, m1, m2, m3, m4, m5, ck, m6, m7, IN, IO, IP, IQ, IR, m8, IS int64
	var IT, m9, IU, na, IV, IW, IX, nb, IY, nc, IZ, I0, I1, nd, I2, I3 int64
	var eH, I4, I5, I6, I7, ne, I8, cl, nf, I9, Ja, ng, Jb, nh, ni, eI int64
	var Jc, Jd, Je, Jf, Jg, nj, Jh, Ji, nk, nl, Jj, Jk, Jl, nm, Jm, Jn int64
	var nn, Jo, Jp, no, Jq, Jr, Js, Jt, eJ, Ju, np, Jv, Jw, Jx, Jy, Jz int64
	var JA, cm, nq, JB, JC, JD, JE, cn, nr, JF, JG, JH, JI, ns, nt, JJ int64
	var JK, nu, nv, JL, JM, nw, nx, ny, JN, JO, nz, JP, co, nA, JQ, JR int64
	var nB, JS, nC, nD, JT, JU, nE, JV, JW, JX, JY, JZ, J0, nF, J1, J2 int64
	var J3, J4, J5, nG, nH, nI, nJ, J6, J7, J8, J9, nK, eK, Ka, Kb, Kc int64
	var Kd, Ke, Kf, Kg, nL, Kh, Ki, Kj, Kk, nM, nN, Kl, Km, Kn, Ko, eL int64
	var Kp, eM, nO, Kq, nP, Kr, nQ, eN, Ks, nR, nS, a4, Kt, Ku, Kv, Kw int64
	var Kx, Ky, Kz, KA, a5, KB, KC, KD, KE, KF, KG, KH, KI, KJ, KK, nT int64
	var nU, nV, nW, KL, KM, KN, KO, nX, nY, ao, nZ, n0, n1, n2, KP, KQ int64
	var KR, KS, n3, n4, KT, KU, n5, n6, n7, n8, n9, eO, oa, ob, oc, od int64
	var eP, oe, of, og, eQ, cp, oh, oi, oj, ok, eR, ol, om, KV, KW, KX int64
	var KY, KZ, K0, K1, K2, K3, K4, K5, K6, K7, K8, on, oo, K9, La, Lb int64
	var Lc, Ld, Le, op, oq, or, os, Lf, Lg, Lh, Li, ot, ou, ap, ov, ow int64
	var ox, oy, Lj, Lk, Ll, Lm, Ln, Lo, Lp, Lq, Lr, Ls, oz, oA, oB, oC int64
	var oD, eS, oE, oF, oG, oH, eT, oI, oJ, oK, eU, oL, oM, oN, oO, eV int64
	var oP, oQ, Lt, Lu, oR, Lv, Lw, Lx, Ly, Lz, LA, LB, LC, LD, LE, LF int64
	var LG, LH, LI, LJ, oS, LK, LL, oT, LM, LN, oU, oV, LO, LP, LQ, LR int64
	var LS, LT, LU, LV, LW, oW, oX, LX, LY, LZ, L0, L2, L3, L5, L6, eW int64
	var L7, L8, L9, oY, oZ, Ma, Mb, Mc, Md, Me, Mf, Mg, Mh, o0, Mi, Mj int64
	var Mk, Ml, Mm, Mn, o1, o2, Mo, Mp, o3, o4, cq, o5, Mq, Mr, Ms, Mt int64
	var o6, o7, Mu, Mv, o8, o9, Mw, Mx, My, Mz, pa, pb, pc, MA, MB, MC int64
	var pd, MD, ME, pe, MF, MG, cr, MH, MI, pf, MJ, MK, ML, cs, pg, MM int64
	var MN, MO, MP, MQ, MR, MS, MT, ph, pi, MU, MV, pj, pk, eX, MW, MX int64
	var MY, MZ, M0, pl, pm, eY, M1, M2, M3, pn, po, M4, M5, M6, pp, pq int64
	var M7, pr, M8, M9, ps, pt, pu, ct, Na, Nb, Nc, eZ, Nd, Ne, Nf, pv int64
	var pw, Ng, Nh, Ni, Nj, Nk, Nl, Nm, e0, Nn, No, Np, px, py, pz, cu int64
	var Nq, Nr, Ns, Nt, Nu, pA, Nv, Nw, Nx, Ny, Nz, NA, pB, pC, NB, NC int64
	var ND, NE, pD, NF, NG, pE, pF, NH, NI, pG, pH, NJ, NK, pI, aK, NL int64
	var NM, NN, NO, NP, NQ, pJ, NR, NS, pK, pL, pM, NT, NU, pN, pO, NV int64
	var NW, pP, pQ, pR, NX, NY, pS, pT, NZ, N0, pU, N1, N2, pV, N3, N4 int64
	var N5, N6, pW, pX, pY, pZ, N7, N8, p0, p1, N9, Oa, p2, Ob, Oc, p3 int64
	var Od, Oe, p4, p5, p6, Of, Og, Oh, Oi, Oj, Ok, Ol, p7, p8, Om, On int64
	var Oo, Op, Oq, p9, Or, Os, qa, Ot, Ou, e1, qb, qc, Ov, Ow, qd, Ox int64
	var Oy, qe, qf, Oz, OA, qg, OB, qh, OC, OD, qi, e2, OE, OF, OG, qj int64
	var qk, OH, OI, ql, OJ, OK, OL, OM, ON, qm, e3, OO, OP, OQ, qn, OR int64
	var OS, qo, OT, qp, qq, e4, OU, OV, OW, qr, OX, OY, OZ, O0, O1, O2 int64
	var qs, O3, e5, O4, O5, O6, O7, O8, O9, Pa, qt, qu, Pb, Pc, e6, qv int64
	var qw, qx, Pd, Pe, Pf, Pg, Ph, Pi, qy, qz, Pj, Pk, qA, qB, Pl, Pm int64
	var Pn, Po, Pp, Pq, Pr, Ps, Pt, Pu, qC, Pv, Pw, Px, Py, Pz, e7, qD int64
	var qE, PA, qF, aq, qG, qH, qI, qJ, PB, PC, PD, PE, PF, PG, PH, PI int64
	var qK, qL, qM, qN, qO, e8, qP, qQ, qR, e9, qS, qT, qU, fa, qV, qW int64
	var qX, qY, qZ, fb, q0, q1, PJ, PK, q2, q3, PL, PM, PN, PO, PP, PQ int64
	var q4, q5, PR, q6, PS, PT, PU, PV, PW, PX, PY, PZ, P0, P1, P2, P3 int64
	var P4, P5, P6, q7, q8, P7, q9, P8, P9, Qa, Qb, Qc, ra, rb, rc, rd int64
	var re, cv, rf, rg, Qd, Qe, Qf, Qg, rh, ri, Qh, Qi, Qj, Qk, Ql, rj int64
	var rk, Qm, rl, Qn, Qo, Qp, Qq, Qr, Qs, Qt, Qu, Qv, rm, Qw, Qx, Qy int64
	var Qz, QA, QB, QC, rn, QD, ro, QE, QF, QG, QH, rp, fc, rq, QI, QJ int64
	var fd, rr, rs, QK, QL, fe, rt, ru, QM, QN, QO, QP, ff, QQ, QR, QS int64
	var rv, rw, QT, QU, rx, QV, QW, QX, QY, ry, QZ, Q0, Q1, Q2, Q3, fg int64
	var rz, Q4, rA, rB, ar, rC, rD, rE, rF, Q5, Q6, Q7, Q8, Q9, Ra, Rb int64
	var Rc, rG, rH, rI, fh, rJ, rK, rL, rM, rN, fi, rO, rP, Rd, Re, rQ int64
	var rR, rS, rT, Rf, Rg, Rh, Ri, Rj, Rk, rU, rV, Rl, rW, Rm, Rn, Ro int64
	var Rp, Rq, Rr, Rs, Rt, Ru, Rv, Rw, Rx, Ry, Rz, RA, RB, RC, rX, rY int64
	var RD, rZ, RE, RF, RG, RH, RI, r0, r1, r2, r3, r4, cw, r5, r6, RJ int64
	var RK, RL, RM, RN, RO, RP, RQ, RR, RS, r7, r8, RT, r9, RU, RV, RW int64
	var RX, RY, RZ, R0, R1, R2, R3, R4, R5, R6, R7, fj, sa, sb, R8, R9 int64
	var Sa, Sb, Sc, Sd, Se, Sf, sc, Sg, Sh, Si, Sj, Sk, sd int64
	var Sl, Sm, Sn, d, So, w, h, Sp, fk, Sq, Sr, Ss, St, Su, Sv, Sw float64
	var Sx, Sy, Sz, SA, SB, SC, SD, SE, SF, SG, SH, SI, SJ, SK, SL, SM float64
	var SN, SO, SP, SQ, l, SR, x, se, SS, as, sf, fl, sg, fm, sh, si float64
	var ST, fn, sj, SU, SV, sk, fo, SW, cx, sl, sm, SX, fp, cy, a6, cz float64
	var sn, so, cA, sp, sq, sr, ss, st, su, sv, sw, SY, C, at, sx, sy float64
	var cB, cC, cD, SZ, S0, S1, sz, sA, D, E, S2, S3, S4, S5, S6, S7 float64
	var F, sB, S8, au, sC, fq, sD, S9, fr, sE, Ta, Tb, fs, sF, Tc, sG float64
	var sH, ft, fu, Td, sI, sJ, Te, sK, sL, sM, sN, Tf, sO, sP, sQ, sR float64
	var sS, sT, sU, sV, sW, sX, sY, sZ, s0, s1, Tg, s2, s3, Th, s4, s5 float64
	var Ti, s6, s7, s8, fv, s9, fw, ta, tb, tc, td, te, tf, Tj, Tk, Tl float64
	var Tm, v, Tn, y, To, Tp, tg, th, G, s, ti, tj, z, Tq, Tr, tk float64
	var tl, H, I, tm, tn, to, tp, Ts, tq, Tt, tr, Tu, ts, tt, tu, tv float64
	var tw, tx, Tv, ty, tz, tA, fx, tB, fy, Tw, Tx, Ty, tC, tD, tE, tF float64
	var tG, tH, Tz, TA, tI, tJ, TB, tK, tL, TC, tM, tN, TD, tO, tP, tQ float64
	var fz, fA, tR, tS, tT, TE, TF, TG, TH, tU, fB, tV, tW, fC, tX, TI float64
	var TJ, tY, tZ, TK, TL, TM, t0, t1, TN, t2, t3, TO, t4, t5, TP, t6 float64
	var t7, t8, fD, t9, TQ, ua, ub, TR, TS, TT, TU, TV, TW, TX, uc, ud float64
	var ue, TY, A, J, TZ, T0, uf, ug, K, L, T1, T2, T3, T4, T5, T6 float64
	var T7, N, T8, T9, Ua, Ub, Uc, uh, ui, Ud, Ue, Uf, fE, uj, fF, fG float64
	var uk, Ug, Uh, Ui, Uj, ul, um, Uk, Ul, un, uo, up, Um, B, Un, Uo float64
	var uq, ur, O, Up, Uq, Ur, Us, Ut, Uu, Uv, P, Uw, Ux, Uy, Uz, UA float64
	var UB, UC float64
	us = m.G0
	b = us - 12032
	m.G0 = b
	if 33030144 <= uint32(b+7904) {
		goto aC
	}
	ut = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ut-(b+7904)) < 131073 {
		goto aC
	}
	Fn935(m, b+7904)
	a = m.M
	uu = m.ExcPending
	if uu != 0 {
		goto a
	}
aC:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = e
	f = *(*int32)(unsafe.Add(a, _consts[20]))
	c = f + l1
	Sl = *(*float64)(unsafe.Add(a, uint32(c)+8))
	E2 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = E2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = Sl
	lr = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	Sm = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Sm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = lr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = lr
	E3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = E3
	Fn756(m, b+7872, b+6024)
	a = m.M
	uv = m.ExcPending
	if uv != 0 {
		goto a
	}
	fH = int32(*(*uint8)(unsafe.Add(a, _consts[148])))
	fI = int32(*(*uint16)(unsafe.Add(a, uint32(fH<<1)+uint32(_consts[27]))))
	cE = fH * 12
	a7 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[28])))
	uw = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[29])))
	if uint32(uw) <= uint32(a7) {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[28]))) = a7 + fI
	ux = *(*int32)(unsafe.Add(a, _consts[30]))
	uy = 72
	*(*uint8)(unsafe.Add(a, uint32(ux+int32(uint32(a7)>>4)))) = uint8(uy)
	aL = a7
cF:
	uA = 0
	fJ = *(*int32)(unsafe.Add(a, _consts[20]))
	a8 = fJ + aL
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = uA
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = 4
	fK = aL + 16
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = fK
	*(*int32)(unsafe.Add(a, uint32(a8))) = 0
	base.MemoryFill(m, fJ+fK, int32(0), int32(32))
	fL = f + aL
	*(*int32)(unsafe.Add(a, uint32(fL))) = 0
	ls = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = ls
	fM = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = base.F64_convert_i32_u(fM)
	fN = f + fM
	lt = int64(*(*uint8)(unsafe.Add(a, uint32(fN)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = ls
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = lt
	Sn = *(*float64)(unsafe.Add(a, uint32(fN)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = Sn
	d = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = d
	lu = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	So = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = So
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = base.F64_convert_i32_u(aL)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = lu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = lt
	E4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = E4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = lu
	E5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))) = E5
	Fn1711(m, b+7824, b+6008, b+5992)
	a = m.M
	uB = m.ExcPending
	if uB != 0 {
		goto a
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	a9 = base.I32_trunc_sat_f64_u(w)
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	lv = a2 & 4294967295
	if lv != 0 {
		goto cG
	}
	if a9 == 0 {
		goto f
	}
cG:
	fO = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = base.F64_convert_i32_u(fO)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = 37
	h = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = h
	fP = f + fO
	Sp = *(*float64)(unsafe.Add(a, uint32(fP)+1368))
	E6 = int64(*(*uint8)(unsafe.Add(a, uint32(fP)+1376)))
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = E6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = Sp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = g
	E7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = E7
	uC = Fn2624(m, b+5976, 84744, 8)
	a = m.M
	if uC != 0 {
		goto cH
	}
	E8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = E8
	E9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = E9
	fQ = 5280
	fR = 5272
	uD = Fn2624(m, b+5944, 84792, 7)
	a = m.M
	if uD != 0 {
		i = fQ
		j = fR
		l = h
		k = g
		goto b
	}
	Fa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = Fa
	Fb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = Fb
	uE = Fn2624(m, b+5928, 84808, 5)
	a = m.M
	if uE != 0 {
		i = fQ
		j = fR
		l = h
		k = g
		goto b
	}
	Fc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = Fc
	Fd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = Fd
	uF = Fn2624(m, b+5912, 89896, 7)
	a = m.M
	if uF == 0 {
		goto cI
	}
	fk = float64(89560)
cJ:
	lw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = lw
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = fk
	i = 5296
	j = 5288
	l = fk
	k = lw
b:
	lP = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = lP
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = lP
	gi = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = base.F64_convert_i32_u(gi)
	gj = f + gi
	Hd = int64(*(*uint8)(unsafe.Add(a, uint32(gj+i))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = Hd
	SR = *(*float64)(unsafe.Add(a, uint32(gj+j)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = SR
	x = l
	eu = k
cK:
	lQ = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = lQ
	se = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = se
	if lQ == 1 {
		as = se
		goto cL
	}
	He = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = He
	Hf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = Hf
	Fn1032(m, b+9968, b+5064)
	a = m.M
	vx = m.ExcPending
	if vx != 0 {
		goto a
	}
	SS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	as = SS
cL:
	if base.F64_lt(base.F64_abs(as), float64(9.223372036854776e+18)) == 0 {
		goto cM
	}
	gl = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(as))
cN:
	lR = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = lR
	gm = int32(uint32(gl)>>2) & 1
	fm = base.F64_convert_i32_u(gm)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = fm
	sh = float64(0)
	gn = base.F64_gt(fm, sh) | base.F64_lt(fm, sh)
	if gn == 0 {
		goto cO
	}
	if gn != 0 {
		goto cP
	}
	si = float64(1)
cQ:
	ev = lR
	fo = si
aD:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = ev
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = fo
	if gm == 0 {
		cx = w
		ce = a2
		goto aE
	}
	if lv != 7 {
		goto cR
	}
	if a9 == 0 {
		goto cS
	}
cR:
	cJ = base.I32_wrap_i64(a2)
	if cJ < 6 {
		goto z
	}
	if base.B2i32(cJ == 7)&base.B2i32(a9 == 0) != 0 {
		goto z
	}
	if cJ|128 == 195 {
		goto z
	}
	lV = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = lV
	lW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = lW
	Hj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = Hj
	Hk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = Hk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = lV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = lW
	Fn1158(m, b+9968, b+5016, b+5000)
	a = m.M
	vA = m.ExcPending
	if vA != 0 {
		goto a
	}
	Hl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = Hl
	Hm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = Hm
cT:
	lX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = lX
	Hp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = Hp
	Hq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = Hq
	lY = 4681227380105150464
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = lY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = lY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = lX
	Fn1199(m, b+7856, b+4984, b+4968)
	a = m.M
	vB = m.ExcPending
	if vB != 0 {
		goto a
	}
	SW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	Hr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	cx = SW
	ce = Hr
aE:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = ce
	gp = int32(*(*uint8)(unsafe.Add(a, _consts[148])))
	gq = int32(*(*uint16)(unsafe.Add(a, uint32(gp<<1)+uint32(_consts[27]))))
	cK = gp * 12
	bh = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[28])))
	vC = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[29])))
	if uint32(vC) <= uint32(bh) {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[28]))) = bh + gq
	vD = *(*int32)(unsafe.Add(a, _consts[30]))
	vE = 72
	*(*uint8)(unsafe.Add(a, uint32(vD+int32(uint32(bh)>>4)))) = uint8(vE)
	aM = bh
cV:
	vG = 0
	gr = *(*int32)(unsafe.Add(a, _consts[20]))
	bi = gr + aM
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = vG
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = 4
	gs = aM + 16
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = gs
	*(*int32)(unsafe.Add(a, uint32(bi))) = 0
	base.MemoryFill(m, gr+gs, int32(0), int32(32))
	cL = f + aM
	*(*int32)(unsafe.Add(a, uint32(cL))) = 0
	Hs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = Hs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = base.F64_convert_i32_u(aM)
	l4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = l4
	bj = int32(*(*uint8)(unsafe.Add(a, _consts[180])))
	sl = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	l5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	sm = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	l6 = l4 & 4294967295
	if l6 != 7 {
		goto aF
	}
	if base.I32_trunc_sat_f64_u(sl) != 0 {
		goto aF
	}
	Ht = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	SX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	ci = Ht
	cj = l5
	cC = sm
	cD = SX
A:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = cj
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = ci
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = cD
	wk = *(*int32)(unsafe.Add(a, uint32(cL)))
	if wk == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 37
	mr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = ms
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = d
	H4 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	SZ = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = SZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = ms
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = mr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = H4
	wl = m.G0
	n = wl - 48
	m.G0 = n
	gK = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[182])))
	if gK == 6 {
		goto cW
	}
	if gK != 33 {
		goto cX
	}
	wm = 0
	gL = *(*int32)(unsafe.Add(a, _consts[20]))
	S0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[181])))
	cU = gL + base.I32_trunc_sat_f64_u(S0)
	wn = *(*int32)(unsafe.Add(a, uint32(cU)))
	if wn == wm {
		goto cY
	}
	wo = *(*int32)(unsafe.Add(a, uint32(cU)+8))
	if wo != 0 {
		goto cZ
	}
cY:
	mt = 0
	*(*int64)(unsafe.Add(a, uint32(n)+40)) = mt
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = mt
p:
	mv = *(*int64)(unsafe.Add(a, uint32(n)+40))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = mv
	mw = *(*int64)(unsafe.Add(a, uint32(n)+32))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = mw
	*(*int64)(unsafe.Add(a, uint32(n))) = mw
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = mv
	Fn1252(m, b+7008, n)
	a = m.M
aG:
	m.G0 = n + 48
	mx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183])))
	if 1 < uint64(mx+-1) {
		goto c0
	}
	sz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[184])))
	sA = float64(0)
	if base.F64_gt(sz, sA)|base.F64_lt(sz, sA) == 1 {
		goto aH
	}
aI:
	Fn2532(m, 42, 68104)
	a = m.M
	E1 = m.ExcPending
	if E1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
cE:
	uz = Fn2534(m, fI, 72)
	a = m.M
	aL = uz
	goto cF
f:
	m8 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = m8
	sB = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = sB
	if m8 == 1 {
		au = sB
		goto c1
	}
	IS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = IS
	IT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = IT
	Fn1032(m, b+9968, b+4344)
	a = m.M
	xv = m.ExcPending
	if xv != 0 {
		goto a
	}
	S8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	au = S8
c1:
	if base.F64_lt(base.F64_abs(au), float64(9.223372036854776e+18)) == 0 {
		goto c2
	}
	hs = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(au))
c3:
	if hs&7 != 0 {
		goto c4
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 37
	S9 = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[187]))) = S9
	m9 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188]))) = m9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[189]))) = m9
	IU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[190]))) = IU
	xw = Fn2624(m, b+4328, 90056, 9)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 2
	fr = base.F64_convert_i32_s(xw)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = fr
	sE = float64(0)
	if base.F64_gt(fr, sE)|base.F64_lt(fr, sE) != 0 {
		goto c5
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = 37
	Ta = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[191]))) = Ta
	na = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192]))) = na
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193]))) = na
	IV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[194]))) = IV
	xx = Fn2624(m, b+4312, 89688, 11)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = base.F64_convert_i32_s(xx)
c5:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 37
	Tb = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[195]))) = Tb
	IW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = IW
	IX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = IX
	nb = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[196]))) = nb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[197]))) = nb
	IY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[195])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198]))) = IY
	xy = Fn2624(m, b+4296, 89864, 8)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 2
	fs = base.F64_convert_i32_s(xy)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = fs
	sF = float64(0)
	if base.F64_gt(fs, sF)|base.F64_lt(fs, sF) != 0 {
		goto c6
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = 37
	Tc = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))) = Tc
	nc = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200]))) = nc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[201]))) = nc
	IZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[202]))) = IZ
	xz = Fn2624(m, b+4280, 90176, 10)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = base.F64_convert_i32_s(xz)
c6:
	I0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = I0
	I1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = I1
	nd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	if 1 < uint64(nd+-1) {
		goto c7
	}
	sG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	sH = float64(0)
	if base.F64_gt(sG, sH)|base.F64_lt(sG, sH) == 1 {
		goto aJ
	}
e:
	nn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	if 1 < uint64(nn+-1) {
		goto c8
	}
	sQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	sR = float64(0)
	if base.F64_gt(sQ, sR)|base.F64_lt(sQ, sR) != 1 {
		goto B
	}
C:
	Js = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = Js
	Jt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204])))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = Jt
	Fn2643(m, b+9968, b+4040, 67944, 1167632)
	a = m.M
	xN = m.ExcPending
	if xN != 0 {
		goto a
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = eJ
	Ju = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = Ju
	np = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204])))
	sU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[203])))
	sV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	if eJ != 1 {
		goto c9
	}
	if np != 1 {
		goto h
	}
	if base.F64_ne(sV, sU) != 0 {
		goto h
	}
	ax = b + 7872
q:
	nw = *(*int64)(unsafe.Add(a, uint32(ax)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = nw
	nx = *(*int64)(unsafe.Add(a, uint32(ax)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = nx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = nx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = nw
	ny = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	if 1 < uint64(ny+-1) {
		goto da
	}
	s0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	s1 = float64(0)
	if base.F64_gt(s0, s1)|base.F64_lt(s0, s1) == 1 {
		goto aK
	}
aL:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = 0
	Kj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = Kj
	Kk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = Kk
r:
	te = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	nM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	tf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	nN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	if nN != 1 {
		goto db
	}
	if nM != 1 {
		goto i
	}
	if base.F64_ne(te, tf) != 0 {
		goto i
	}
d:
	o0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	if 1 < uint64(o0+-1) {
		goto dc
	}
	tu = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	tv = float64(0)
	if base.F64_gt(tu, tv)|base.F64_lt(tu, tv) == 1 {
		goto aM
	}
aN:
	o1 = 4679405489337925632
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = o1
	o2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = o2
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = o1
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = o2
	Fn1541(m, b+9968, b+2824, -199021106)
	a = m.M
	zr = m.ExcPending
	if zr != 0 {
		goto a
	}
	Mo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = Mo
	Mp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = Mp
dd:
	o3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = o3
	o4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = o4
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = o4
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = o3
	Fn2643(m, b+9968, b+2808, 94288, 1169576)
	a = m.M
	zs = m.ExcPending
	if zs != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = cq
	o5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = o5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = o5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = cq
	if 1 < uint64(cq+-1) {
		goto de
	}
	tw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	tx = float64(0)
	if base.F64_gt(tw, tx)|base.F64_lt(tw, tx) == 1 {
		goto aO
	}
D:
	o8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = o8
	o9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = o9
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = o9
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = o8
	zw = Fn2624(m, b+2744, 89432, 6)
	a = m.M
	if zw != 0 {
		goto df
	}
	Mw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = Mw
	Mx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = Mx
	zx = Fn2624(m, b+2728, 30872, 5)
	a = m.M
	if zx == 0 {
		goto aP
	}
	My = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = My
	Mz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = Mz
	Fn2643(m, b+9968, b+2712, 68448, 1169720)
	a = m.M
	zy = m.ExcPending
	if zy != 0 {
		goto a
	}
	pa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = pa
	pb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = pb
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = pb
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = pa
	zz = Fn2624(m, b+2696, 95064, 4)
	a = m.M
	if zz == 0 {
		goto aP
	}
df:
	pc = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = pc
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = pc
	iv = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = base.F64_convert_i32_u(iv)
	iw = f + iv
	MA = int64(*(*uint8)(unsafe.Add(a, uint32(iw)+uint32(_consts[207]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = MA
	Tv = *(*float64)(unsafe.Add(a, uint32(iw)+uint32(_consts[208])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = Tv
s:
	pr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	if 1 < uint64(pr+-1) {
		goto dg
	}
	tI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	tJ = float64(0)
	if base.F64_gt(tI, tJ)|base.F64_lt(tI, tJ) == 1 {
		goto aQ
	}
j:
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = e0
	Nn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = Nn
	if 1 < uint64(e0+-1) {
		goto dh
	}
	tM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	tN = float64(0)
	if base.F64_gt(tM, tN)|base.F64_lt(tM, tN) == 1 {
		goto aR
	}
t:
	pA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	if 1 < uint64(pA+-1) {
		goto di
	}
	tO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	tP = float64(0)
	if base.F64_gt(tO, tP)|base.F64_lt(tO, tP) == 1 {
		goto aS
	}
aT:
	pB = 4679405489337925632
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209]))) = pB
	pC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[210]))) = pC
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = pB
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = pC
	Fn1541(m, b+9968, b+2152, -199021106)
	a = m.M
	zZ = m.ExcPending
	if zZ != 0 {
		goto a
	}
	NB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = NB
	NC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = NC
dj:
	ND = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = ND
	NE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = NE
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 37
	tQ = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = tQ
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = base.I64_extend_i32_u(af)
	if af|128 != 195 {
		goto c
	}
	u = f + base.I32_trunc_sat_f64_u(tQ)
	z0 = *(*int32)(unsafe.Add(a, uint32(u)))
	switch z0 + -5 {
	case 0:
		goto dk
	default:
	case 2:
		goto dl
	case 3:
		goto dm
	case 4:
		goto dn
	case 6:
		goto do
	case 10:
		goto dp
	}
c:
	p9 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = p9
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = p9
	dw = *(*int32)(unsafe.Add(a, uint32(c)))
	tU = base.F64_convert_i32_u(dw)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = tU
	jb = f + dw
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(jb)+1328)))
	fB = *(*float64)(unsafe.Add(a, uint32(jb)+1320))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = fB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = base.I64_extend_i32_u(dx) & 255
	if 1 < uint32((dx+-1)&255) {
		goto dq
	}
	tV = float64(0)
	if base.F64_gt(fB, tV)|base.F64_lt(fB, tV) != 1 {
		goto aU
	}
dr:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = 37
	TN = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = TN
	ql = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = ql
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = ql
	OJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = OJ
	A8 = Fn2624(m, b+1656, 90272, 16)
	a = m.M
	if A8 != 0 {
		goto ds
	}
	OK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = OK
	OL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = OL
	A9 = Fn2624(m, b+1640, 90320, 14)
	a = m.M
	if A9 != 0 {
		goto dt
	}
	OM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = OM
	ON = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = ON
	Ba = Fn2624(m, b+1624, 90344, 17)
	a = m.M
	if Ba == 0 {
		goto du
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = 4681315341035372544
k:
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = e3
	OO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = OO
	if 1 < uint64(e3+-1) {
		goto dv
	}
	t2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	t3 = float64(0)
	if base.F64_gt(t2, t3)|base.F64_lt(t2, t3) == 1 {
		goto aV
	}
l:
	rq = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = rq
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = rq
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = base.F64_convert_i32_u(aX)
	kx = f + aX
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(kx)+uint32(_consts[211]))))
	fG = *(*float64)(unsafe.Add(a, uint32(kx)+uint32(_consts[212])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = fG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = base.I64_extend_i32_u(d2) & 255
	if 1 < uint32((d2+-1)&255) {
		goto dw
	}
	uk = float64(0)
	if base.F64_gt(fG, uk)|base.F64_lt(fG, uk) == 1 {
		kz = aX
		goto aW
	}
	d3 = aX
aX:
	fe = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = fe
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = fe
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = d
	rt = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = fe
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = rt
	Ui = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = Ui
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = d
	ru = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	Uj = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = Uj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = ru
	QM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = QM
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = rt
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ru
	QN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = QN
	Fn764(m, b+9968, d3, b+664, b+648)
	a = m.M
	Di = m.ExcPending
	if Di != 0 {
		goto a
	}
	QO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = QO
	QP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = QP
dx:
	ff = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = ff
	QQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = QQ
	if 1 < uint64(ff+-1) {
		goto dy
	}
	ul = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	um = float64(0)
	if base.F64_gt(ul, um)|base.F64_lt(ul, um) == 1 {
		goto aY
	}
m:
	fj = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = fj
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = d
	sa = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = sa
	UA = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = UA
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = d
	sb = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	UB = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = UB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = sb
	ER = *(*int32)(unsafe.Add(a, uint32(c)))
	R8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R8
	R9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R9
	Sa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Sa
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = sa
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = sb
	Sb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Sb
	Sc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Sc
	Sd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Sd
	Se = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Se
	Sf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Sf
	Fn868(m, b+9968, ER, b+104, b+88, b+72, b+56, b+40)
	a = m.M
	ES = m.ExcPending
	if ES != 0 {
		goto a
	}
c4:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = d
	sc = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	UC = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = UC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = sc
	ET = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = sc
	Sg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Sg
	Sh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Sh
	Si = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Si
	Fn510(m, b+9968, ET, b+24, b+8)
	a = m.M
	EU = m.ExcPending
	if EU != 0 {
		goto a
	}
	EV = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if EV == 0 {
		goto dz
	}
	Sj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Sj
	Sk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Sk
dA:
	m.G0 = b + 12032
	return
dB:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = d
	lK = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	SM = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = SM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = lK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[213]))) = lK
	G7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[214]))) = G7
	Fn2643(m, b+9968, b+5832, 82976, 1166840)
	a = m.M
	vu = m.ExcPending
	if vu != 0 {
		goto a
	}
	lL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = lM
	lN = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215]))) = lN
	et = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[216]))) = et
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[217]))) = lN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[218]))) = et
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[219]))) = lM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[220]))) = lL
	vv = m.G0
	aa = vv - 32
	m.G0 = aa
	lO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[218])))
	if lO != et {
		goto dC
	}
	G8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[220])))
	SN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[217])))
	SO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[219])))
	bg = base.B2i32(G8 == 1) & base.F64_eq(SN, SO)
E:
	m.G0 = aa + 32
	if bg != 0 {
		goto f
	}
	i = 5312
	j = 5304
	l = h
	k = g
	goto b
cH:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = d
	lJ = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	SK = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = SK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = lJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[221]))) = lJ
	G5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[222]))) = G5
	Fn757(m, b+7136, b+5960)
	a = m.M
	vt = m.ExcPending
	if vt != 0 {
		goto a
	}
	ge = 5280
	gf = 5272
	G6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223])))
	if G6 != 1 {
		i = ge
		j = gf
		l = h
		k = g
		goto b
	}
	SL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[224])))
	if base.F64_ne(SL, float64(0)) != 0 {
		i = ge
		j = gf
		l = h
		k = g
		goto b
	}
	goto f
dD:
	Fg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[225]))) = Fg
	Fh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[226]))) = Fh
	fS = 5296
	fT = 5288
	uH = Fn2624(m, b+5880, 90144, 10)
	a = m.M
	if uH != 0 {
		i = fS
		j = fT
		l = h
		k = g
		goto b
	}
	Fi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = Fi
	Fj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = Fj
	uI = Fn2624(m, b+5864, 90008, 9)
	a = m.M
	if uI != 0 {
		i = fS
		j = fT
		l = h
		k = g
		goto b
	}
	Fk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = Fk
	Fl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = Fl
	uJ = Fn2624(m, b+5848, 89480, 5)
	a = m.M
	if uJ != 0 {
		goto dB
	}
	Fm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = Fm
	Fn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = Fn
	Q = 5312
	R = 5304
	uK = Fn2624(m, b+5784, 89752, 8)
	a = m.M
	if uK != 0 {
		i = Q
		j = R
		l = h
		k = g
		goto b
	}
	Fo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = Fo
	Fp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = Fp
	uL = Fn2624(m, b+5768, 89768, 8)
	a = m.M
	if uL != 0 {
		i = Q
		j = R
		l = h
		k = g
		goto b
	}
	Fq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = Fq
	Fr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = Fr
	uM = Fn2624(m, b+5752, 89960, 9)
	a = m.M
	if uM != 0 {
		i = Q
		j = R
		l = h
		k = g
		goto b
	}
	Fs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = Fs
	Ft = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = Ft
	uN = Fn2624(m, b+5736, 82784, 9)
	a = m.M
	if uN != 0 {
		i = Q
		j = R
		l = h
		k = g
		goto b
	}
	Fu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = Fu
	Fv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = Fv
	uO = Fn2624(m, b+5720, 89928, 7)
	a = m.M
	if uO != 0 {
		i = Q
		j = R
		l = h
		k = g
		goto b
	}
	Fw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211]))) = Fw
	Fx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212]))) = Fx
	uP = Fn2624(m, b+5704, 89864, 8)
	a = m.M
	if uP != 0 {
		i = Q
		j = R
		l = h
		k = g
		goto b
	}
	Fy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = Fy
	Fz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[242]))) = Fz
	uQ = Fn2624(m, b+5688, 90056, 9)
	a = m.M
	if uQ != 0 {
		i = Q
		j = R
		l = h
		k = g
		goto b
	}
	FA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[243]))) = FA
	FB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244]))) = FB
	uR = Fn2624(m, b+5672, 89592, 11)
	a = m.M
	if uR != 0 {
		i = Q
		j = R
		l = h
		k = g
		goto b
	}
	FC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245]))) = FC
	FD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[246]))) = FD
	S = 5328
	T = 5320
	uS = Fn2624(m, b+5656, 89736, 4)
	a = m.M
	if uS != 0 {
		i = S
		j = T
		l = h
		k = g
		goto b
	}
	FE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247]))) = FE
	FF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248]))) = FF
	uT = Fn2624(m, b+5640, 89880, 7)
	a = m.M
	if uT != 0 {
		i = S
		j = T
		l = h
		k = g
		goto b
	}
	FG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249]))) = FG
	FH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[250]))) = FH
	uU = Fn2624(m, b+5624, 90024, 9)
	a = m.M
	if uU != 0 {
		i = S
		j = T
		l = h
		k = g
		goto b
	}
	FI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251]))) = FI
	FJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252]))) = FJ
	uV = Fn2624(m, b+5608, 89832, 8)
	a = m.M
	if uV != 0 {
		i = S
		j = T
		l = h
		k = g
		goto b
	}
	FK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253]))) = FK
	FL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254]))) = FL
	uW = Fn2624(m, b+5592, 90040, 9)
	a = m.M
	if uW != 0 {
		i = S
		j = T
		l = h
		k = g
		goto b
	}
	FM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[207]))) = FM
	FN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208]))) = FN
	uX = Fn2624(m, b+5576, 89848, 8)
	a = m.M
	if uX != 0 {
		i = S
		j = T
		l = h
		k = g
		goto b
	}
	FO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255]))) = FO
	FP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256]))) = FP
	uY = Fn2624(m, b+5560, 89944, 9)
	a = m.M
	if uY != 0 {
		i = S
		j = T
		l = h
		k = g
		goto b
	}
	FQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257]))) = FQ
	FR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = FR
	uZ = Fn2624(m, b+5544, 89712, 4)
	a = m.M
	if uZ != 0 {
		i = S
		j = T
		l = h
		k = g
		goto b
	}
	FS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = FS
	FT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260]))) = FT
	ba = 5344
	bb = 5336
	u0 = Fn2624(m, b+5528, 89624, 11)
	a = m.M
	if u0 != 0 {
		i = ba
		j = bb
		l = h
		k = g
		goto b
	}
	FU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261]))) = FU
	FV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = FV
	u1 = Fn2624(m, b+5512, 89800, 8)
	a = m.M
	if u1 != 0 {
		i = ba
		j = bb
		l = h
		k = g
		goto b
	}
	FW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263]))) = FW
	FX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[264]))) = FX
	u2 = Fn2624(m, b+5496, 90072, 9)
	a = m.M
	if u2 != 0 {
		i = ba
		j = bb
		l = h
		k = g
		goto b
	}
	FY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265]))) = FY
	FZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266]))) = FZ
	u3 = Fn2624(m, b+5480, 90128, 10)
	a = m.M
	if u3 != 0 {
		i = ba
		j = bb
		l = h
		k = g
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = d
	fU = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = base.F64_convert_i32_u(fU)
	lx = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = lx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = lx
	fV = f + fU
	Sq = *(*float64)(unsafe.Add(a, uint32(fV)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[267]))) = Sq
	ly = int64(*(*uint8)(unsafe.Add(a, uint32(fV)+uint32(_consts[7]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268]))) = ly
	F0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269]))) = F0
	F1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[270]))) = F1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[271]))) = ly
	F2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[272]))) = F2
	cF = 5392
	cG = 5384
	u4 = m.G0
	U = u4 - 32
	m.G0 = U
	lz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[270])))
	if lz != 1 {
		goto dE
	}
	F3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[271])))
	Sr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[269])))
	Ss = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[272])))
	bc = base.B2i32(F3 == 1) & base.F64_eq(Sr, Ss)
F:
	m.G0 = U + 32
	if bc != 0 {
		i = cF
		j = cG
		l = h
		k = g
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = d
	fY = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = base.F64_convert_i32_u(fY)
	lA = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = lA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = lA
	fZ = f + fY
	Sv = *(*float64)(unsafe.Add(a, uint32(fZ)+uint32(_consts[8])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[273]))) = Sv
	lB = int64(*(*uint8)(unsafe.Add(a, uint32(fZ)+uint32(_consts[9]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274]))) = lB
	F8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275]))) = F8
	F9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[276]))) = F9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = lB
	Ga = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[273])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = Ga
	u6 = m.G0
	V = u6 - 32
	m.G0 = V
	lC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[276])))
	if lC != 1 {
		goto dF
	}
	Gb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	Sw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[275])))
	Sx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	bd = base.B2i32(Gb == 1) & base.F64_eq(Sw, Sx)
G:
	m.G0 = V + 32
	if bd != 0 {
		i = cF
		j = cG
		l = h
		k = g
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = d
	f2 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = base.F64_convert_i32_u(f2)
	lD = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = lD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = lD
	f3 = f + f2
	SA = *(*float64)(unsafe.Add(a, uint32(f3)+uint32(_consts[12])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[277]))) = SA
	lE = int64(*(*uint8)(unsafe.Add(a, uint32(f3)+uint32(_consts[14]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[278]))) = lE
	Gg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = Gg
	Gh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = Gh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[279]))) = lE
	Gi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[277])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = Gi
	u8 = m.G0
	W = u8 - 32
	m.G0 = W
	lF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	if lF != 1 {
		goto dG
	}
	Gj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[279])))
	SB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	SC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	be = base.B2i32(Gj == 1) & base.F64_eq(SB, SC)
H:
	m.G0 = W + 32
	if be != 0 {
		i = cF
		j = cG
		l = h
		k = g
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = d
	f6 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = base.F64_convert_i32_u(f6)
	lG = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = lG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = lG
	f7 = f + f6
	SF = *(*float64)(unsafe.Add(a, uint32(f7)+uint32(_consts[275])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[280]))) = SF
	lH = int64(*(*uint8)(unsafe.Add(a, uint32(f7)+uint32(_consts[276]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281]))) = lH
	Go = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = Go
	Gp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = Gp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = lH
	Gq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Gq
	va = m.G0
	X = va - 32
	m.G0 = X
	lI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	if lI != 1 {
		goto dH
	}
	Gr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	SG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	SH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	bf = base.B2i32(Gr == 1) & base.F64_eq(SG, SH)
I:
	m.G0 = X + 32
	if bf == 0 {
		goto dI
	}
	i = 5424
	j = 5416
	l = h
	k = g
	goto b
cI:
	Fe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[282]))) = Fe
	Ff = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[283]))) = Ff
	uG = Fn2624(m, b+5896, 89784, 8)
	a = m.M
	if uG == 0 {
		goto dD
	}
	fk = float64(89728)
	goto cJ
dE:
	fW = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[271])))
	fX = base.I32_wrap_i64(lz)
	if fX&-129 != 67 {
		goto dJ
	}
	if fW&-129 == 67 {
		F4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[270])))
		*(*int64)(unsafe.Add(a, uint32(U)+24)) = F4
		F5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269])))
		*(*int64)(unsafe.Add(a, uint32(U)+16)) = F5
		F6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[272])))
		*(*int64)(unsafe.Add(a, uint32(U))) = F6
		F7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[271])))
		*(*int64)(unsafe.Add(a, uint32(U)+8)) = F7
		u5 = Fn2625(m, U+16, U)
		a = m.M
		bc = u5
		goto F
	}
dJ:
	if fX != fW {
		bc = 0
		goto F
	}
	St = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[269])))
	Su = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[272])))
	bc = base.B2i32(base.I32_trunc_sat_f64_u(St) == base.I32_trunc_sat_f64_u(Su))
	goto F
dF:
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	f1 = base.I32_wrap_i64(lC)
	if f1&-129 != 67 {
		goto dK
	}
	if f0&-129 == 67 {
		Gc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[276])))
		*(*int64)(unsafe.Add(a, uint32(V)+24)) = Gc
		Gd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275])))
		*(*int64)(unsafe.Add(a, uint32(V)+16)) = Gd
		Ge = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
		*(*int64)(unsafe.Add(a, uint32(V))) = Ge
		Gf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
		*(*int64)(unsafe.Add(a, uint32(V)+8)) = Gf
		u7 = Fn2625(m, V+16, V)
		a = m.M
		bd = u7
		goto G
	}
dK:
	if f1 != f0 {
		bd = 0
		goto G
	}
	Sy = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[275])))
	Sz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	bd = base.B2i32(base.I32_trunc_sat_f64_u(Sy) == base.I32_trunc_sat_f64_u(Sz))
	goto G
dG:
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[279])))
	f5 = base.I32_wrap_i64(lF)
	if f5&-129 != 67 {
		goto dL
	}
	if f4&-129 == 67 {
		Gk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
		*(*int64)(unsafe.Add(a, uint32(W)+24)) = Gk
		Gl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
		*(*int64)(unsafe.Add(a, uint32(W)+16)) = Gl
		Gm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
		*(*int64)(unsafe.Add(a, uint32(W))) = Gm
		Gn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[279])))
		*(*int64)(unsafe.Add(a, uint32(W)+8)) = Gn
		u9 = Fn2625(m, W+16, W)
		a = m.M
		be = u9
		goto H
	}
dL:
	if f5 != f4 {
		be = 0
		goto H
	}
	SD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	SE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	be = base.B2i32(base.I32_trunc_sat_f64_u(SD) == base.I32_trunc_sat_f64_u(SE))
	goto H
dI:
	Gw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = Gw
	Gx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = Gx
	ga = 5456
	gb = 5448
	vc = Fn2624(m, b+5336, 89464, 6)
	a = m.M
	if vc != 0 {
		i = ga
		j = gb
		l = h
		k = g
		goto b
	}
	Gy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = Gy
	Gz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = Gz
	vd = Fn2624(m, b+5320, 94392, 9)
	a = m.M
	if vd != 0 {
		i = ga
		j = gb
		l = h
		k = g
		goto b
	}
	GA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = GA
	GB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = GB
	ve = Fn2624(m, b+5304, 89576, 5)
	a = m.M
	if ve == 0 {
		goto dM
	}
	i = 5472
	j = 5464
	l = h
	k = g
	goto b
dH:
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	f9 = base.I32_wrap_i64(lI)
	if f9&-129 != 67 {
		goto dN
	}
	if f8&-129 == 67 {
		Gs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
		*(*int64)(unsafe.Add(a, uint32(X)+24)) = Gs
		Gt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
		*(*int64)(unsafe.Add(a, uint32(X)+16)) = Gt
		Gu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
		*(*int64)(unsafe.Add(a, uint32(X))) = Gu
		Gv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
		*(*int64)(unsafe.Add(a, uint32(X)+8)) = Gv
		vb = Fn2625(m, X+16, X)
		a = m.M
		bf = vb
		goto I
	}
dN:
	if f9 != f8 {
		bf = 0
		goto I
	}
	SI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	SJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	bf = base.B2i32(base.I32_trunc_sat_f64_u(SI) == base.I32_trunc_sat_f64_u(SJ))
	goto I
dM:
	GC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = GC
	GD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = GD
	cH = 5488
	cI = 5480
	vf = Fn2624(m, b+5288, 89704, 4)
	a = m.M
	if vf != 0 {
		i = cH
		j = cI
		l = h
		k = g
		goto b
	}
	GE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = GE
	GF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = GF
	vg = Fn2624(m, b+5272, 89744, 3)
	a = m.M
	if vg != 0 {
		i = cH
		j = cI
		l = h
		k = g
		goto b
	}
	GG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284]))) = GG
	GH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285]))) = GH
	vh = Fn2624(m, b+5256, 89512, 5)
	a = m.M
	if vh != 0 {
		i = cH
		j = cI
		l = h
		k = g
		goto b
	}
	GI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286]))) = GI
	GJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287]))) = GJ
	Y = 5504
	Z = 5496
	vi = Fn2624(m, b+5240, 94408, 17)
	a = m.M
	if vi != 0 {
		i = Y
		j = Z
		l = h
		k = g
		goto b
	}
	GK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[288]))) = GK
	GL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[289]))) = GL
	vj = Fn2624(m, b+5224, 94432, 18)
	a = m.M
	if vj != 0 {
		i = Y
		j = Z
		l = h
		k = g
		goto b
	}
	GM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[290]))) = GM
	GN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[291]))) = GN
	vk = Fn2624(m, b+5208, 90088, 13)
	a = m.M
	if vk != 0 {
		i = Y
		j = Z
		l = h
		k = g
		goto b
	}
	GO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[292]))) = GO
	GP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[293]))) = GP
	vl = Fn2624(m, b+5192, 89608, 11)
	a = m.M
	if vl != 0 {
		i = Y
		j = Z
		l = h
		k = g
		goto b
	}
	GQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[294]))) = GQ
	GR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[295]))) = GR
	vm = Fn2624(m, b+5176, 89672, 11)
	a = m.M
	if vm != 0 {
		i = Y
		j = Z
		l = h
		k = g
		goto b
	}
	GS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[296]))) = GS
	GT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[297]))) = GT
	vn = Fn2624(m, b+5160, 90176, 10)
	a = m.M
	if vn != 0 {
		i = Y
		j = Z
		l = h
		k = g
		goto b
	}
	GU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[298]))) = GU
	GV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[299]))) = GV
	vo = Fn2624(m, b+5144, 89688, 11)
	a = m.M
	if vo != 0 {
		i = Y
		j = Z
		l = h
		k = g
		goto b
	}
	GW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[300]))) = GW
	GX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[301]))) = GX
	vp = Fn2624(m, b+5128, 89976, 9)
	a = m.M
	if vp != 0 {
		i = Y
		j = Z
		l = h
		k = g
		goto b
	}
	GY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[302]))) = GY
	GZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[303]))) = GZ
	vq = Fn2624(m, b+5112, 89384, 6)
	a = m.M
	if vq != 0 {
		i = 5520
		j = 5512
		l = h
		k = g
		goto b
	}
	G1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[304]))) = G1
	G2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[305]))) = G2
	gc = 5536
	gd = 5528
	vr = Fn2624(m, b+5096, 89400, 6)
	a = m.M
	if vr != 0 {
		i = gc
		j = gd
		l = h
		k = g
		goto b
	}
	G3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[306]))) = G3
	G4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[307]))) = G4
	vs = Fn2624(m, b+5080, 89288, 12)
	a = m.M
	if vs != 0 {
		i = gc
		j = gd
		l = h
		k = g
		goto b
	}
	x = h
	eu = g
	goto cK
dC:
	gg = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[220])))
	gh = base.I32_wrap_i64(lO)
	if gh&-129 != 67 {
		goto dO
	}
	if gg&-129 == 67 {
		G9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[218])))
		*(*int64)(unsafe.Add(a, uint32(aa)+24)) = G9
		Ha = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[217])))
		*(*int64)(unsafe.Add(a, uint32(aa)+16)) = Ha
		Hb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[219])))
		*(*int64)(unsafe.Add(a, uint32(aa))) = Hb
		Hc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[220])))
		*(*int64)(unsafe.Add(a, uint32(aa)+8)) = Hc
		vw = Fn2625(m, aa+16, aa)
		a = m.M
		bg = vw
		goto E
	}
dO:
	if gh != gg {
		bg = 0
		goto E
	}
	SP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[217])))
	SQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[219])))
	bg = base.B2i32(base.I32_trunc_sat_f64_u(SP) == base.I32_trunc_sat_f64_u(SQ))
	goto E
cM:
	if 9218868437227405311 < base.I64_reinterpret_f64(as)&9223372036854775807 {
		gk = 0
		goto dP
	}
	sf = float64(4.294967296e+09)
	fl = base.F64_copysign(base.F64_sub(as, base.F64_mul(base.F64_trunc(base.F64_mul(as, float64(2.3283064365386963e-10))), sf)), as)
	if base.F64_lt(fl, float64(0)) != 0 {
		goto dQ
	}
	sg = fl
dR:
	gk = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(sg))
dP:
	gl = gk
	goto cN
dQ:
	sg = base.F64_add(fl, sf)
	goto dR
cO:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = 37
	ST = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[308]))) = ST
	lS = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[309]))) = lS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[310]))) = lS
	Hg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[308])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[311]))) = Hg
	lT = 2
	vy = Fn2624(m, b+5048, 89464, 6)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = lT
	fn = base.F64_convert_i32_s(vy)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = fn
	sj = float64(0)
	if base.F64_gt(fn, sj)|base.F64_lt(fn, sj) != 1 {
		goto dS
	}
	Hh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	SU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	ev = Hh
	fo = SU
	goto aD
cP:
	si = float64(0)
	goto cQ
dS:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 37
	SV = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[312]))) = SV
	lU = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[313]))) = lU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[314]))) = lU
	Hi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[312])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[315]))) = Hi
	vz = Fn2624(m, b+5032, 94392, 9)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 2
	sk = base.F64_convert_i32_s(vz)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = sk
	ev = lT
	fo = sk
	goto aD
cS:
	lZ = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = lZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = 0
	cx = float64(0)
	ce = lZ
	goto aE
z:
	Hn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = Hn
	Ho = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = Ho
	goto cT
cU:
	vF = Fn2534(m, gq, 72)
	a = m.M
	aM = vF
	goto cV
aF:
	ew = l6
	fp = sl
	cf = l5
	cy = sm
aZ:
	l7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = l7
	l8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = l8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[316]))) = l8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[317]))) = l7
	Fn2643(m, b+9968, b+4952, 87856, 1166912)
	a = m.M
	vH = m.ExcPending
	if vH != 0 {
		goto a
	}
	Hu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[318]))) = Hu
	Hv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319]))) = Hv
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	Fn2643(m, b+9968, b+4936, 87784, 1166984)
	a = m.M
	vI = m.ExcPending
	if vI != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = 2
	ex = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = ex
	cz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = cz
	gt = base.B2i32(ex != 1)
	sn = base.F64_convert_i32_u(gt | base.F64_ne(cz, float64(26)))
	if base.F64_ne(cz, float64(5)) != 0 {
		goto dT
	}
	so = float64(0)
dU:
	if ex != 1 {
		goto dV
	}
	cA = so
dW:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = cA
	sp = float64(0)
	if base.F64_gt(cA, sp)|base.F64_lt(cA, sp) != 1 {
		goto dX
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = base.F64_convert_i32_u(gt | base.F64_ne(cz, float64(27)))
dX:
	ey = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = ey
	Hw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = Hw
	if 1 < uint64(ey+-1) {
		goto dY
	}
	sq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	sr = float64(0)
	if base.F64_gt(sq, sr)|base.F64_lt(sq, sr) != 1 {
		goto J
	}
a0:
	ez = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = ez
	Hz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = Hz
	if 1 < uint64(ez+-1) {
		goto dZ
	}
	ss = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	st = float64(0)
	if base.F64_gt(ss, st)|base.F64_lt(ss, st) != 1 {
		goto K
	}
a1:
	eA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = eA
	HC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = HC
	if 1 < uint64(eA+-1) {
		goto d0
	}
	su = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	sv = float64(0)
	if base.F64_gt(su, sv)|base.F64_lt(su, sv) != 1 {
		goto L
	}
	am = cf
	at = cy
a2:
	mq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	if 1 < uint64(mq+-1) {
		goto d1
	}
	sx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	sy = float64(0)
	if base.F64_gt(sx, sy)|base.F64_lt(sx, sy) != 1 {
		goto M
	}
	ci = a3
	cj = am
	cC = at
	cD = a6
	goto A
d2:
	ci = a3
	cj = am
	cC = at
	cD = a6
	goto A
dT:
	so = sn
	goto dU
dV:
	cA = sn
	goto dW
J:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = base.F64_convert_i32_u(base.B2i32(base.I32_wrap_i64(a3) == 7) & base.B2i32(base.I32_trunc_sat_f64_u(a6) == 0))
	goto a0
dY:
	if ey == 0 {
		goto J
	}
	Hx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320]))) = Hx
	Hy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[321]))) = Hy
	vJ = Fn2518(m, b+4920)
	a = m.M
	if vJ != 0 {
		goto a0
	}
	goto J
K:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = base.F64_convert_i32_u(base.B2i32(base.I32_wrap_i64(ce) == 7) & base.B2i32(base.I32_trunc_sat_f64_u(cx) == 0))
	goto a1
dZ:
	if ez == 0 {
		goto K
	}
	HA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[322]))) = HA
	HB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[323]))) = HB
	vK = Fn2518(m, b+4904)
	a = m.M
	if vK != 0 {
		goto a1
	}
	goto K
L:
	vM = *(*int32)(unsafe.Add(a, uint32(c)))
	HF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[324]))) = HF
	HG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[325]))) = HG
	HH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[326]))) = HH
	HI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[327]))) = HI
	Fn463(m, b+7568, vM, b+4872, b+4856)
	a = m.M
	vN = m.ExcPending
	if vN != 0 {
		goto a
	}
	eB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	if eB != 0 {
		goto d3
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = 0
	eC = 37
a3:
	am = eC
	at = d
	goto a2
d0:
	if eA == 0 {
		goto L
	}
	HD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[328]))) = HD
	HE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329]))) = HE
	vL = Fn2518(m, b+4888)
	a = m.M
	if vL != 0 {
		am = cf
		at = cy
		goto a2
	}
	goto L
d3:
	sw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = 2
	gu = base.B2i32(eB != 7) | base.B2i32(base.I32_trunc_sat_f64_u(sw) != 0)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = base.F64_convert_i32_u(gu)
	l9 = 37
	if gu != 1 {
		eC = l9
		goto a3
	}
	if 33030144 <= uint32(b+9968) {
		goto a4
	}
	vO = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(vO-(b+9968)) < 131073 {
		goto a4
	}
	Fn935(m, b+9968)
	a = m.M
	vP = m.ExcPending
	if vP != 0 {
		goto a
	}
a4:
	vQ = 3
	gv = int32(*(*uint8)(unsafe.Add(a, _consts[148])))
	gw = int32(*(*uint16)(unsafe.Add(a, uint32(gv<<1)+uint32(_consts[27]))))
	cM = gv * 12
	bk = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[28])))
	vR = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[29])))
	if uint32(vR) <= uint32(bk) {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[28]))) = bk + gw
	vS = *(*int32)(unsafe.Add(a, _consts[30]))
	vT = 7
	*(*uint8)(unsafe.Add(a, uint32(vS+int32(uint32(bk)>>4)))) = uint8(vT)
	bl = bk
d5:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[331]))) = base.F64_convert_i32_u(bl)
	vV = 0
	vW = *(*int32)(unsafe.Add(a, _consts[20]))
	bm = vW + bl
	*(*uint16)(unsafe.Add(a, uint32(bm)+2)) = uint16(vQ)
	*(*uint16)(unsafe.Add(a, uint32(bm))) = uint16(vV)
	*(*int64)(unsafe.Add(a, uint32(bm)+4)) = 65536
	gx = bl + 16
	gy = 2147483647
	if uint32(gx) < uint32(gy) {
		goto d6
	}
	gz = gy
d7:
	*(*int32)(unsafe.Add(a, uint32(bm)+12)) = gz
	SY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[331])))
	ab = f + base.I32_trunc_sat_f64_u(SY)
	*(*uint8)(unsafe.Add(a, uint32(ab)+17)) = uint8(eB)
	*(*uint8)(unsafe.Add(a, uint32(ab)+16)) = uint8(ew)
	*(*uint8)(unsafe.Add(a, uint32(ab)+18)) = uint8(a3)
	*(*float64)(unsafe.Add(a, uint32(ab)+24)) = fp
	*(*float64)(unsafe.Add(a, uint32(ab)+32)) = sw
	*(*float64)(unsafe.Add(a, uint32(ab)+40)) = a6
	vX = 3
	*(*uint16)(unsafe.Add(a, uint32(ab))) = uint16(vX)
	gA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[332])))
	if gA != 0 {
		goto d8
	}
	vY = 0
	vZ = m.G0
	ac = vZ - 32
	m.G0 = ac
	v0 = *(*int32)(unsafe.Add(a, _consts[20]))
	aN = *(*int32)(unsafe.Add(a, uint32(v0)+uint32(_consts[333])))
	cN = Fn2603(m, aN, aN)
	a = m.M
	gB = aN << 3
	if gB == vY {
		goto d9
	}
	cO = *(*int32)(unsafe.Add(a, _consts[20]))
	v1 = *(*int32)(unsafe.Add(a, uint32(cO+cN)+4))
	base.MemoryCopy(m, cO+v1, cO+94712, gB)
d9:
	if aN < 1 {
		goto ea
	}
	v2 = 0
	v3 = *(*int32)(unsafe.Add(a, _consts[20]))
	cP = 94712
	cQ = v2
	cR = v3
eb:
	ma = *(*int64)(unsafe.Add(a, uint32(cR+cP)))
	if ma&-8796093022208 != -1618481116086272 {
		gC = cR
		goto ec
	}
	v4 = Fn2612(m, base.I32_wrap_i64(ma))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(ac)+16)) = base.F64_convert_i32_u(v4)
	mb = 72
	*(*int64)(unsafe.Add(a, uint32(ac)+24)) = mb
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = mb
	HJ = *(*int64)(unsafe.Add(a, uint32(ac)+16))
	*(*int64)(unsafe.Add(a, uint32(ac))) = HJ
	Fn2609(m, cN, cQ, ac)
	a = m.M
	v5 = *(*int32)(unsafe.Add(a, _consts[20]))
	gC = v5
ec:
	gD = cQ + 1
	if aN != gD {
		cP = cP + 8
		cQ = gD
		cR = gC
		goto eb
	}
ea:
	m.G0 = ac + 32
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[334]))) = base.F64_convert_i32_u(cN)
	mc = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[335]))) = mc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336]))) = mc
	HK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[331])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[337]))) = HK
	HL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[338]))) = HL
	HM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[334])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[339]))) = HM
	Fn1487(m, b+9952, b+4840, 1060568, b+4824)
	a = m.M
	v6 = m.ExcPending
	if v6 != 0 {
		goto a
	}
ed:
	HN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[331])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = HN
	HO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = HO
	v7 = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	if v7 == 0 {
		goto ee
	}
	md = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = md
	me = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = me
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[340]))) = me
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[341]))) = md
	Fn2643(m, b+7520, b+4808, 68512, 1167272)
	a = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		goto a
	}
	mf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = mf
	mg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = mg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[342]))) = mg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[343]))) = mf
	HP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[344]))) = HP
	HQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = HQ
	HR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = HR
	HS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[347]))) = HS
	Fn1713(m, b+7552, b+4792, b+4776, b+4760)
	a = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		goto a
	}
ef:
	mo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = mo
	mp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = mp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = mp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = mo
	eC = l9
	goto a3
d4:
	vU = Fn2534(m, gw, 7)
	a = m.M
	bl = vU
	goto d5
d6:
	gz = gx
	goto d7
d8:
	*(*uint16)(unsafe.Add(a, uint32(ab)+6)) = uint16(gA)
	goto ed
ee:
	gE = 72
	gF = int32(*(*uint16)(unsafe.Add(a, uint32(bj<<1)+uint32(_consts[27]))))
	cS = bj * 12
	bn = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[28])))
	wa = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[29])))
	if uint32(wa) <= uint32(bn) {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[28]))) = bn + gF
	wb = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*uint8)(unsafe.Add(a, uint32(wb+int32(uint32(bn)>>4)))) = uint8(gE)
	aO = bn
eh:
	bo = f + aO
	*(*int64)(unsafe.Add(a, uint32(bo)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = aO + 16
	*(*int32)(unsafe.Add(a, uint32(bo))) = 0
	HT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[348]))) = HT
	HU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349]))) = HU
	C = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	mh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[348])))
	mi = mh + -1
	if 3 < uint64(mi) {
		goto N
	}
	switch base.I32_wrap_i64(mi) {
	default:
	case 1, 2:
		goto N
	case 3:
		goto ei
	}
	mj = base.I64_reinterpret_f64(C)
	if 18444492273895866367 < uint64(mj) {
		goto ej
	}
	mk = mj
ek:
	cg = mk
a5:
	wf = 0
	wg = *(*int32)(unsafe.Add(a, _consts[20]))
	gJ = wg + aO
	*(*int32)(unsafe.Add(a, uint32(gJ))) = 1
	if cg == 0 {
		goto el
	}
	mm = cg
em:
	*(*int64)(unsafe.Add(a, uint32(gJ+wf)+16)) = mm
	*(*int32)(unsafe.Add(a, uint32(bo))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[350]))) = base.F64_convert_i32_u(aO)
	mn = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351]))) = mn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[352]))) = mn
	HV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[353]))) = HV
	HW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[354]))) = HW
	HX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[350])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[355]))) = HX
	Fn1167(m, b+9968, b+4728, b+4712)
	a = m.M
	wh = m.ExcPending
	if wh != 0 {
		goto a
	}
	HY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = HY
	HZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = HZ
	goto ef
eg:
	wc = Fn2534(m, gF, gE)
	a = m.M
	aO = wc
	goto eh
N:
	cg = mh<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(C)) | -2251799813685248
	goto a5
ei:
	if base.F64_ge(C, float64(0)) == 0 {
		goto en
	}
	if base.F64_lt(C, float64(4.294967296e+09)) != 0 {
		goto N
	}
en:
	if base.F64_ge(C, float64(2.251799813685248e+15)) == 0 {
		goto a6
	}
	if base.F64_lt(C, float64(2.251804108652544e+15)) == 0 {
		goto a6
	}
	gI = base.I32_trunc_sat_f64_u(base.F64_add(C, float64(-2.251799813685248e+15)))
eo:
	cg = base.I64_extend_i32_u(gI) | -2212217395085312
	goto a5
ej:
	mk = 9221120237041090560
	goto ek
a6:
	wd = 0
	gG = Fn2512(m, wd, 4)
	a = m.M
	we = *(*int32)(unsafe.Add(a, _consts[20]))
	cT = gG + we
	ml = base.I64_trunc_sat_f64_u(base.F64_abs(C))
	*(*int64)(unsafe.Add(a, uint32(cT)+8)) = ml
	*(*int32)(unsafe.Add(a, uint32(cT))) = base.F64_lt(C, float64(0))
	if uint64(ml) < 4294967296 {
		goto ep
	}
	gH = 2
eq:
	*(*int32)(unsafe.Add(a, uint32(cT)+4)) = gH
	gI = gG
	goto eo
ep:
	gH = 1
	goto eq
el:
	mm = -2243003720663040
	goto em
M:
	H2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[356]))) = H2
	H3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[357]))) = H3
	Fn2643(m, b+9968, b+4680, 4488, 1167344)
	a = m.M
	wj = m.ExcPending
	if wj != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = ch
	cB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = cB
	if base.I32_wrap_i64(ch) != 7 {
		ew = ch
		fp = cB
		cf = am
		cy = at
		goto aZ
	}
	if base.I32_trunc_sat_f64_u(cB) != 0 {
		ew = ch
		fp = cB
		cf = am
		cy = at
		goto aZ
	}
	goto d2
d1:
	if mq == 0 {
		goto M
	}
	H0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[358]))) = H0
	H1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[359]))) = H1
	wi = Fn2518(m, b+4696)
	a = m.M
	if wi != 0 {
		ci = a3
		cj = am
		cC = at
		cD = a6
		goto A
	}
	goto M
cW:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = 2
	wq = *(*int32)(unsafe.Add(a, _consts[20]))
	S1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[181])))
	wr = *(*int32)(unsafe.Add(a, uint32(wq+base.I32_trunc_sat_f64_u(S1))))
	ws = int32(*(*uint8)(unsafe.Add(a, uint32(wr)+uint32(_consts[360]))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = base.F64_convert_i32_u(int32(uint32(ws)>>4) & 1)
	goto aG
cX:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = 0
	goto aG
cZ:
	wp = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	an = *(*int64)(unsafe.Add(a, uint32(gL+wp)))
	if an == 0 {
		mu = 0
		*(*int64)(unsafe.Add(a, uint32(n)+40)) = mu
		*(*int64)(unsafe.Add(a, uint32(n)+32)) = mu
		goto p
	}
	if !(18444492273895866367 < uint64(an)) {
		*(*int64)(unsafe.Add(a, uint32(n)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(n)+32)) = an
		goto p
	}
	if an&4398046511104 != 0 {
		Fn2513(m, n+32, an)
		a = m.M
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(n)+40)) = int64(uint64(an)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(n)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(an))
	goto p
aH:
	wu = 4
	gM = int32(*(*uint8)(unsafe.Add(a, _consts[361])))
	gN = int32(*(*uint16)(unsafe.Add(a, uint32(gM<<1)+uint32(_consts[27]))))
	cV = gM * 12
	bp = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[28])))
	wv = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[29])))
	if uint32(wv) <= uint32(bp) {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[28]))) = bp + gN
	ww = *(*int32)(unsafe.Add(a, _consts[30]))
	wx = 7
	*(*uint8)(unsafe.Add(a, uint32(ww+int32(uint32(bp)>>4)))) = uint8(wx)
	bq = bp
es:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = base.F64_convert_i32_u(bq)
	wz = 0
	wA = *(*int32)(unsafe.Add(a, _consts[20]))
	br = wA + bq
	*(*uint16)(unsafe.Add(a, uint32(br)+2)) = uint16(wu)
	*(*uint16)(unsafe.Add(a, uint32(br))) = uint16(wz)
	*(*int64)(unsafe.Add(a, uint32(br)+4)) = 65536
	gO = bq + 16
	gP = 2147483647
	if uint32(gO) < uint32(gP) {
		goto et
	}
	gQ = gP
eu:
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = gQ
	H7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[362]))) = H7
	H8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = H8
	Fn2643(m, b+7712, b+4632, 328, 1167416)
	a = m.M
	wB = m.ExcPending
	if wB != 0 {
		goto a
	}
	H9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = H9
	Ia = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[365]))) = Ia
	Ib = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366]))) = Ib
	Ic = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[367]))) = Ic
	Fn1179(m, b+9968, b+4616, b+4600)
	a = m.M
	wC = m.ExcPending
	if wC != 0 {
		goto a
	}
	my = a2 + -1
	if 3 < uint64(my) {
		goto O
	}
	switch base.I32_wrap_i64(my) {
	default:
	case 1, 2:
		goto O
	case 3:
		goto ev
	}
	mz = base.I64_reinterpret_f64(w)
	if 18444492273895866367 < uint64(mz) {
		goto ew
	}
	mA = mz
ex:
	eD = mA
a7:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[368]))) = eD
	switch base.I32_wrap_i64(eu) + -1 {
	case 0:
		goto ey
	default:
	case 3:
		goto ez
	}
eA:
	eE = eu<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(x)) | -2251799813685248
a8:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[369]))) = -2190227162529792
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[370]))) = eE
	D = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	mF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	mG = mF + -1
	if 3 < uint64(mG) {
		goto P
	}
	switch base.I32_wrap_i64(mG) {
	default:
	case 1, 2:
		goto P
	case 3:
		goto eB
	}
	mH = base.I64_reinterpret_f64(D)
	if 18444492273895866367 < uint64(mH) {
		goto eC
	}
	mI = mH
eD:
	eF = mI
a9:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[371]))) = eF
	E = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[203])))
	mK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204])))
	mL = mK + -1
	if 3 < uint64(mL) {
		goto Q
	}
	switch base.I32_wrap_i64(mL) {
	default:
	case 1, 2:
		goto Q
	case 3:
		goto eE
	}
	mM = base.I64_reinterpret_f64(E)
	if 18444492273895866367 < uint64(mM) {
		goto eF
	}
	mN = mM
eG:
	eG = mN
ba:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[372]))) = eG
	mP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[373]))) = mP
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[374]))) = mQ
	Id = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[375]))) = Id
	Ie = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[376]))) = Ie
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[377]))) = mP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[378]))) = mQ
	Fn1749(m, b+9968, b+4584, b+4568, b+4552, 5, b+6968)
	a = m.M
	wL = m.ExcPending
	if wL != 0 {
		goto a
	}
	If = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = If
	Ig = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = Ig
	wM = *(*int32)(unsafe.Add(a, uint32(fL)+12))
	if wM == 0 {
		goto eH
	}
	mR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = mR
	mS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = mS
	mT = 4679444522000711680
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[379]))) = mT
	mU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[380]))) = mU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[381]))) = mS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[382]))) = mR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[383]))) = mT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[384]))) = mU
	Fn1170(m, b+7664, b+4536, b+4520, -378767545)
	a = m.M
	wN = m.ExcPending
	if wN != 0 {
		goto a
	}
	Ih = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = Ih
	Ii = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = Ii
	Ij = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = Ij
	Ik = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = Ik
	wO = 2
	g3 = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	g4 = int32(*(*uint16)(unsafe.Add(a, uint32(g3<<1)+uint32(_consts[27]))))
	c0 = g3 * 12
	bs = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[28])))
	wP = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[29])))
	if uint32(wP) <= uint32(bs) {
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[28]))) = bs + g4
	wQ = *(*int32)(unsafe.Add(a, _consts[30]))
	wR = 7
	*(*uint8)(unsafe.Add(a, uint32(wQ+int32(uint32(bs)>>4)))) = uint8(wR)
	bt = bs
eJ:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = base.F64_convert_i32_u(bt)
	wT = 0
	wU = *(*int32)(unsafe.Add(a, _consts[20]))
	bu = wU + bt
	*(*uint16)(unsafe.Add(a, uint32(bu)+2)) = uint16(wO)
	*(*uint16)(unsafe.Add(a, uint32(bu))) = uint16(wT)
	*(*int64)(unsafe.Add(a, uint32(bu)+4)) = 65536
	g5 = bt + 16
	g6 = 2147483647
	if uint32(g5) < uint32(g6) {
		goto eK
	}
	g7 = g6
eL:
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = g7
	Il = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = Il
	Im = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = Im
	S2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	av = f + base.I32_trunc_sat_f64_u(S2)
	S3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*float64)(unsafe.Add(a, uint32(av)+24)) = S3
	In = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*uint8)(unsafe.Add(a, uint32(av)+16)) = uint8(In)
	S4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*float64)(unsafe.Add(a, uint32(av)+32)) = S4
	Io = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*uint8)(unsafe.Add(a, uint32(av)+17)) = uint8(Io)
	wV = 2
	*(*uint16)(unsafe.Add(a, uint32(av))) = uint16(wV)
	g8 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[385])))
	if g8 != 0 {
		goto eM
	}
	wW = 0
	wX = m.G0
	ad = wX - 32
	m.G0 = ad
	wY = *(*int32)(unsafe.Add(a, _consts[20]))
	aP = *(*int32)(unsafe.Add(a, uint32(wY)+uint32(_consts[386])))
	c1 = Fn2603(m, aP, aP)
	a = m.M
	g9 = aP << 3
	if g9 == wW {
		goto eN
	}
	c2 = *(*int32)(unsafe.Add(a, _consts[20]))
	wZ = *(*int32)(unsafe.Add(a, uint32(c2+c1)+4))
	base.MemoryCopy(m, c2+wZ, c2+94768, g9)
eN:
	if aP < 1 {
		goto eO
	}
	w0 = 0
	w1 = *(*int32)(unsafe.Add(a, _consts[20]))
	c3 = 94768
	c4 = w0
	c5 = w1
eP:
	mV = *(*int64)(unsafe.Add(a, uint32(c5+c3)))
	if mV&-8796093022208 != -1618481116086272 {
		ha = c5
		goto eQ
	}
	w2 = Fn2612(m, base.I32_wrap_i64(mV))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(ad)+16)) = base.F64_convert_i32_u(w2)
	mW = 72
	*(*int64)(unsafe.Add(a, uint32(ad)+24)) = mW
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = mW
	Ip = *(*int64)(unsafe.Add(a, uint32(ad)+16))
	*(*int64)(unsafe.Add(a, uint32(ad))) = Ip
	Fn2609(m, c1, c4, ad)
	a = m.M
	w3 = *(*int32)(unsafe.Add(a, _consts[20]))
	ha = w3
eQ:
	hb = c4 + 1
	if aP != hb {
		c3 = c3 + 8
		c4 = hb
		c5 = ha
		goto eP
	}
eO:
	m.G0 = ad + 32
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[387]))) = base.F64_convert_i32_u(c1)
	mX = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[388]))) = mX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[389]))) = mX
	Iq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[390]))) = Iq
	Ir = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[391]))) = Ir
	Is = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[387])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[392]))) = Is
	Fn1487(m, b+9968, b+4504, 1060640, b+4488)
	a = m.M
	w4 = m.ExcPending
	if w4 != 0 {
		goto a
	}
eR:
	It = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[393]))) = It
	Iu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[394]))) = Iu
	Iv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[395]))) = Iv
	Iw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[396]))) = Iw
	Ix = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[397]))) = Ix
	Iy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[398]))) = Iy
	Fn1713(m, b+7696, b+4472, b+4456, b+4440)
	a = m.M
	w5 = m.ExcPending
	if w5 != 0 {
		goto a
	}
	goto f
c0:
	if mx == 0 {
		goto aI
	}
	H5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[399]))) = H5
	H6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[400]))) = H6
	wt = Fn2518(m, b+4648)
	a = m.M
	if wt == 0 {
		goto aI
	}
	goto aH
er:
	wy = Fn2534(m, gN, 7)
	a = m.M
	bq = wy
	goto es
et:
	gQ = gO
	goto eu
O:
	eD = a2<<43 | base.I64_extend_i32_u(a9) | -2251799813685248
	goto a7
ev:
	if base.F64_ge(w, float64(0)) == 0 {
		goto eS
	}
	if base.F64_lt(w, float64(4.294967296e+09)) != 0 {
		goto O
	}
eS:
	if base.F64_ge(w, float64(2.251799813685248e+15)) == 0 {
		goto bb
	}
	if base.F64_lt(w, float64(2.251804108652544e+15)) == 0 {
		goto bb
	}
	gT = base.I32_trunc_sat_f64_u(base.F64_add(w, float64(-2.251799813685248e+15)))
eT:
	eD = base.I64_extend_i32_u(gT) | -2212217395085312
	goto a7
ew:
	mA = 9221120237041090560
	goto ex
bb:
	wD = 0
	gR = Fn2512(m, wD, 4)
	a = m.M
	wE = *(*int32)(unsafe.Add(a, _consts[20]))
	cW = gR + wE
	mB = base.I64_trunc_sat_f64_u(base.F64_abs(w))
	*(*int64)(unsafe.Add(a, uint32(cW)+8)) = mB
	*(*int32)(unsafe.Add(a, uint32(cW))) = base.F64_lt(w, float64(0))
	if uint64(mB) < 4294967296 {
		goto eU
	}
	gS = 2
eV:
	*(*int32)(unsafe.Add(a, uint32(cW)+4)) = gS
	gT = gR
	goto eT
eU:
	gS = 1
	goto eV
ez:
	if base.F64_ge(x, float64(0)) == 0 {
		goto eW
	}
	if base.F64_lt(x, float64(4.294967296e+09)) != 0 {
		goto eA
	}
eW:
	if base.F64_ge(x, float64(2.251799813685248e+15)) == 0 {
		goto bc
	}
	if base.F64_lt(x, float64(2.251804108652544e+15)) == 0 {
		goto bc
	}
	gW = base.I32_trunc_sat_f64_u(base.F64_add(x, float64(-2.251799813685248e+15)))
eX:
	eE = base.I64_extend_i32_u(gW) | -2212217395085312
	goto a8
ey:
	mC = base.I64_reinterpret_f64(x)
	if 18444492273895866367 < uint64(mC) {
		goto eY
	}
	mD = mC
eZ:
	eE = mD
	goto a8
eY:
	mD = 9221120237041090560
	goto eZ
bc:
	wF = 0
	gU = Fn2512(m, wF, 4)
	a = m.M
	wG = *(*int32)(unsafe.Add(a, _consts[20]))
	cX = gU + wG
	mE = base.I64_trunc_sat_f64_u(base.F64_abs(x))
	*(*int64)(unsafe.Add(a, uint32(cX)+8)) = mE
	*(*int32)(unsafe.Add(a, uint32(cX))) = base.F64_lt(x, float64(0))
	if uint64(mE) < 4294967296 {
		goto e0
	}
	gV = 2
e1:
	*(*int32)(unsafe.Add(a, uint32(cX)+4)) = gV
	gW = gU
	goto eX
e0:
	gV = 1
	goto e1
P:
	eF = mF<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(D)) | -2251799813685248
	goto a9
eB:
	if base.F64_ge(D, float64(0)) == 0 {
		goto e2
	}
	if base.F64_lt(D, float64(4.294967296e+09)) != 0 {
		goto P
	}
e2:
	if base.F64_ge(D, float64(2.251799813685248e+15)) == 0 {
		goto bd
	}
	if base.F64_lt(D, float64(2.251804108652544e+15)) == 0 {
		goto bd
	}
	gZ = base.I32_trunc_sat_f64_u(base.F64_add(D, float64(-2.251799813685248e+15)))
e3:
	eF = base.I64_extend_i32_u(gZ) | -2212217395085312
	goto a9
eC:
	mI = 9221120237041090560
	goto eD
bd:
	wH = 0
	gX = Fn2512(m, wH, 4)
	a = m.M
	wI = *(*int32)(unsafe.Add(a, _consts[20]))
	cY = gX + wI
	mJ = base.I64_trunc_sat_f64_u(base.F64_abs(D))
	*(*int64)(unsafe.Add(a, uint32(cY)+8)) = mJ
	*(*int32)(unsafe.Add(a, uint32(cY))) = base.F64_lt(D, float64(0))
	if uint64(mJ) < 4294967296 {
		goto e4
	}
	gY = 2
e5:
	*(*int32)(unsafe.Add(a, uint32(cY)+4)) = gY
	gZ = gX
	goto e3
e4:
	gY = 1
	goto e5
Q:
	eG = mK<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(E)) | -2251799813685248
	goto ba
eE:
	if base.F64_ge(E, float64(0)) == 0 {
		goto e6
	}
	if base.F64_lt(E, float64(4.294967296e+09)) != 0 {
		goto Q
	}
e6:
	if base.F64_ge(E, float64(2.251799813685248e+15)) == 0 {
		goto be
	}
	if base.F64_lt(E, float64(2.251804108652544e+15)) == 0 {
		goto be
	}
	g2 = base.I32_trunc_sat_f64_u(base.F64_add(E, float64(-2.251799813685248e+15)))
e7:
	eG = base.I64_extend_i32_u(g2) | -2212217395085312
	goto ba
eF:
	mN = 9221120237041090560
	goto eG
be:
	wJ = 0
	g0 = Fn2512(m, wJ, 4)
	a = m.M
	wK = *(*int32)(unsafe.Add(a, _consts[20]))
	cZ = g0 + wK
	mO = base.I64_trunc_sat_f64_u(base.F64_abs(E))
	*(*int64)(unsafe.Add(a, uint32(cZ)+8)) = mO
	*(*int32)(unsafe.Add(a, uint32(cZ))) = base.F64_lt(E, float64(0))
	if uint64(mO) < 4294967296 {
		goto e8
	}
	g1 = 2
e9:
	*(*int32)(unsafe.Add(a, uint32(cZ)+4)) = g1
	g2 = g0
	goto e7
e8:
	g1 = 1
	goto e9
eH:
	Iz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = Iz
	IA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = IA
	IB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = IB
	IC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = IC
	w6 = 2
	hc = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	hd = int32(*(*uint16)(unsafe.Add(a, uint32(hc<<1)+uint32(_consts[27]))))
	c6 = hc * 12
	bv = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[28])))
	w7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[29])))
	if uint32(w7) <= uint32(bv) {
		goto fa
	}
	*(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[28]))) = bv + hd
	w8 = *(*int32)(unsafe.Add(a, _consts[30]))
	w9 = 7
	*(*uint8)(unsafe.Add(a, uint32(w8+int32(uint32(bv)>>4)))) = uint8(w9)
	bw = bv
fb:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = base.F64_convert_i32_u(bw)
	xb = 0
	xc = *(*int32)(unsafe.Add(a, _consts[20]))
	bx = xc + bw
	*(*uint16)(unsafe.Add(a, uint32(bx)+2)) = uint16(w6)
	*(*uint16)(unsafe.Add(a, uint32(bx))) = uint16(xb)
	*(*int64)(unsafe.Add(a, uint32(bx)+4)) = 65536
	he = bw + 16
	hf = 2147483647
	if uint32(he) < uint32(hf) {
		goto fc
	}
	hg = hf
fd:
	*(*int32)(unsafe.Add(a, uint32(bx)+12)) = hg
	ID = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = ID
	IE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = IE
	S5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	aw = f + base.I32_trunc_sat_f64_u(S5)
	S6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*float64)(unsafe.Add(a, uint32(aw)+24)) = S6
	IF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*uint8)(unsafe.Add(a, uint32(aw)+16)) = uint8(IF)
	S7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*float64)(unsafe.Add(a, uint32(aw)+32)) = S7
	IG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*uint8)(unsafe.Add(a, uint32(aw)+17)) = uint8(IG)
	xd = 2
	*(*uint16)(unsafe.Add(a, uint32(aw))) = uint16(xd)
	hh = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[401])))
	if hh != 0 {
		goto fe
	}
	xe = 0
	xf = m.G0
	ae = xf - 32
	m.G0 = ae
	xg = *(*int32)(unsafe.Add(a, _consts[20]))
	aQ = *(*int32)(unsafe.Add(a, uint32(xg)+uint32(_consts[402])))
	c7 = Fn2603(m, aQ, aQ)
	a = m.M
	hi = aQ << 3
	if hi == xe {
		goto ff
	}
	c8 = *(*int32)(unsafe.Add(a, _consts[20]))
	xh = *(*int32)(unsafe.Add(a, uint32(c8+c7)+4))
	base.MemoryCopy(m, c8+xh, c8+94800, hi)
ff:
	if aQ < 1 {
		goto fg
	}
	xi = 0
	xj = *(*int32)(unsafe.Add(a, _consts[20]))
	c9 = 94800
	da = xi
	db = xj
fh:
	mY = *(*int64)(unsafe.Add(a, uint32(db+c9)))
	if mY&-8796093022208 != -1618481116086272 {
		hj = db
		goto fi
	}
	xk = Fn2612(m, base.I32_wrap_i64(mY))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(ae)+16)) = base.F64_convert_i32_u(xk)
	mZ = 72
	*(*int64)(unsafe.Add(a, uint32(ae)+24)) = mZ
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = mZ
	IH = *(*int64)(unsafe.Add(a, uint32(ae)+16))
	*(*int64)(unsafe.Add(a, uint32(ae))) = IH
	Fn2609(m, c7, da, ae)
	a = m.M
	xl = *(*int32)(unsafe.Add(a, _consts[20]))
	hj = xl
fi:
	hk = da + 1
	if aQ != hk {
		c9 = c9 + 8
		da = hk
		db = hj
		goto fh
	}
fg:
	m.G0 = ae + 32
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[403]))) = base.F64_convert_i32_u(c7)
	m0 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[404]))) = m0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[405]))) = m0
	II = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[406]))) = II
	IJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[407]))) = IJ
	IK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[408]))) = IK
	Fn1487(m, b+9968, b+4424, 1060712, b+4408)
	a = m.M
	xm = m.ExcPending
	if xm != 0 {
		goto a
	}
fj:
	hl = 72
	hm = int32(*(*uint16)(unsafe.Add(a, uint32(bj<<1)+uint32(_consts[27]))))
	dc = bj * 12
	by = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[28])))
	xn = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[29])))
	if uint32(xn) <= uint32(by) {
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[28]))) = by + hm
	xo = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*uint8)(unsafe.Add(a, uint32(xo+int32(uint32(by)>>4)))) = uint8(hl)
	aR = by
fl:
	bz = f + aR
	*(*int64)(unsafe.Add(a, uint32(bz)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = aR + 16
	*(*int32)(unsafe.Add(a, uint32(bz))) = 0
	IL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[409]))) = IL
	IM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[410]))) = IM
	F = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[410])))
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[409])))
	m2 = m1 + -1
	if 3 < uint64(m2) {
		goto R
	}
	switch base.I32_wrap_i64(m2) {
	default:
	case 1, 2:
		goto R
	case 3:
		goto fm
	}
	m3 = base.I64_reinterpret_f64(F)
	if 18444492273895866367 < uint64(m3) {
		goto fn
	}
	m4 = m3
fo:
	ck = m4
bf:
	xs = 0
	xt = *(*int32)(unsafe.Add(a, _consts[20]))
	hq = xt + aR
	*(*int32)(unsafe.Add(a, uint32(hq))) = 1
	if ck == 0 {
		goto fp
	}
	m6 = ck
fq:
	*(*int64)(unsafe.Add(a, uint32(hq+xs)+16)) = m6
	*(*int32)(unsafe.Add(a, uint32(bz))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[411]))) = base.F64_convert_i32_u(aR)
	m7 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[412]))) = m7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[413]))) = m7
	IN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[414]))) = IN
	IO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[415]))) = IO
	IP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[411])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[416]))) = IP
	Fn1167(m, b+9968, b+4376, b+4360)
	a = m.M
	xu = m.ExcPending
	if xu != 0 {
		goto a
	}
	IQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = IQ
	IR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = IR
	goto f
eI:
	wS = Fn2534(m, g4, 7)
	a = m.M
	bt = wS
	goto eJ
eK:
	g7 = g5
	goto eL
eM:
	*(*uint16)(unsafe.Add(a, uint32(av)+6)) = uint16(g8)
	goto eR
fa:
	xa = Fn2534(m, hd, 7)
	a = m.M
	bw = xa
	goto fb
fc:
	hg = he
	goto fd
fe:
	*(*uint16)(unsafe.Add(a, uint32(aw)+6)) = uint16(hh)
	goto fj
fk:
	xp = Fn2534(m, hm, hl)
	a = m.M
	aR = xp
	goto fl
R:
	ck = m1<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(F)) | -2251799813685248
	goto bf
fm:
	if base.F64_ge(F, float64(0)) == 0 {
		goto fr
	}
	if base.F64_lt(F, float64(4.294967296e+09)) != 0 {
		goto R
	}
fr:
	if base.F64_ge(F, float64(2.251799813685248e+15)) == 0 {
		goto bg
	}
	if base.F64_lt(F, float64(2.251804108652544e+15)) == 0 {
		goto bg
	}
	hp = base.I32_trunc_sat_f64_u(base.F64_add(F, float64(-2.251799813685248e+15)))
fs:
	ck = base.I64_extend_i32_u(hp) | -2212217395085312
	goto bf
fn:
	m4 = 9221120237041090560
	goto fo
bg:
	xq = 0
	hn = Fn2512(m, xq, 4)
	a = m.M
	xr = *(*int32)(unsafe.Add(a, _consts[20]))
	dd = hn + xr
	m5 = base.I64_trunc_sat_f64_u(base.F64_abs(F))
	*(*int64)(unsafe.Add(a, uint32(dd)+8)) = m5
	*(*int32)(unsafe.Add(a, uint32(dd))) = base.F64_lt(F, float64(0))
	if uint64(m5) < 4294967296 {
		goto ft
	}
	ho = 2
fu:
	*(*int32)(unsafe.Add(a, uint32(dd)+4)) = ho
	hp = hn
	goto fs
ft:
	ho = 1
	goto fu
fp:
	m6 = -2243003720663040
	goto fq
c2:
	if 9218868437227405311 < base.I64_reinterpret_f64(au)&9223372036854775807 {
		hr = 0
		goto fv
	}
	sC = float64(4.294967296e+09)
	fq = base.F64_copysign(base.F64_sub(au, base.F64_mul(base.F64_trunc(base.F64_mul(au, float64(2.3283064365386963e-10))), sC)), au)
	if base.F64_lt(fq, float64(0)) != 0 {
		goto fw
	}
	sD = fq
fx:
	hr = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(sD))
fv:
	hs = hr
	goto c3
fw:
	sD = base.F64_add(fq, sC)
	goto fx
S:
	Fn2532(m, 42, 68104)
	a = m.M
	E0 = m.ExcPending
	if E0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Fn2532(m, 42, 68104)
	a = m.M
	EZ = m.ExcPending
	if EZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Fn2532(m, 42, 68104)
	a = m.M
	EY = m.ExcPending
	if EY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	Fn2532(m, 42, 68104)
	a = m.M
	EX = m.ExcPending
	if EX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
fy:
	Fn2532(m, 42, 67560)
	a = m.M
	EW = m.ExcPending
	if EW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = d
	ht = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = base.F64_convert_i32_u(ht)
	eH = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = eH
	hu = f + ht
	ft = *(*float64)(unsafe.Add(a, uint32(hu)+uint32(_consts[258])))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(hu)+uint32(_consts[257]))))
	fu = *(*float64)(unsafe.Add(a, uint32(c)+24))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[335]))) = base.I64_extend_i32_u(bB)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[334]))) = fu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = base.I64_extend_i32_u(bA) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = ft
	if bB != 1 {
		goto fz
	}
	if bA&255 != 1 {
		goto n
	}
	if base.F64_ne(fu, ft) != 0 {
		goto n
	}
	goto e
c7:
	if nd == 0 {
		goto e
	}
	I2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[417]))) = I2
	I3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[418]))) = I3
	xA = Fn2518(m, b+4264)
	a = m.M
	if xA == 0 {
		goto e
	}
	goto aJ
n:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = d
	ne = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	Td = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = Td
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = ne
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[419]))) = ne
	I8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[420]))) = I8
	Fn2643(m, b+9968, b+4216, 82696, 1167488)
	a = m.M
	xC = m.ExcPending
	if xC != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = cl
	nf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = nf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = nf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = cl
	if 1 < uint64(cl+-1) {
		goto fA
	}
	sI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	sJ = float64(0)
	if base.F64_gt(sI, sJ)|base.F64_lt(sI, sJ) != 1 {
		goto W
	}
bh:
	eI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = eI
	Jc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = Jc
	if 1 < uint64(eI+-1) {
		goto fB
	}
	sK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	sL = float64(0)
	if base.F64_gt(sK, sL)|base.F64_lt(sK, sL) == 1 {
		goto bi
	}
	goto e
fz:
	if bB&127 != 67 {
		goto fC
	}
	if bA&127 == 67 {
		goto fD
	}
fC:
	if bB != bA&255 {
		goto n
	}
	if base.I32_trunc_sat_f64_u(fu) != base.I32_trunc_sat_f64_u(ft) {
		goto n
	}
	goto e
fD:
	I4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[335])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[421]))) = I4
	I5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[334])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[422]))) = I5
	I6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[423]))) = I6
	I7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[424]))) = I7
	xB = Fn2625(m, b+4248, b+4232)
	a = m.M
	if xB != 0 {
		goto e
	}
	goto n
W:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = d
	ng = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	Te = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = Te
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = ng
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[425]))) = ng
	Jb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[426]))) = Jb
	Fn2643(m, b+9968, b+4184, 82720, 1167560)
	a = m.M
	xE = m.ExcPending
	if xE != 0 {
		goto a
	}
	nh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = nh
	ni = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = ni
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = ni
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = nh
	goto bh
fA:
	if cl == 0 {
		goto W
	}
	I9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[427]))) = I9
	Ja = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[428]))) = Ja
	xD = Fn2518(m, b+4200)
	a = m.M
	if xD != 0 {
		goto bh
	}
	goto W
bi:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = d
	xG = *(*int32)(unsafe.Add(a, uint32(c)))
	Jf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429]))) = Jf
	Jg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[430]))) = Jg
	Fn374(m, b+6824, xG, b+4152)
	a = m.M
	xH = m.ExcPending
	if xH != 0 {
		goto a
	}
	nj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[431])))
	if 1 < uint64(nj+-1) {
		goto fE
	}
	sM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	sN = float64(0)
	if base.F64_gt(sM, sN)|base.F64_lt(sM, sN) != 1 {
		goto X
	}
	goto d
fB:
	if eI == 0 {
		goto e
	}
	Jd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[433]))) = Jd
	Je = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434]))) = Je
	xF = Fn2518(m, b+4168)
	a = m.M
	if xF == 0 {
		goto e
	}
	goto bi
X:
	nk = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = nk
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = nk
	hv = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = base.F64_convert_i32_u(hv)
	hw = f + hv
	nl = int64(*(*uint8)(unsafe.Add(a, uint32(hw)+752)))
	Tf = *(*float64)(unsafe.Add(a, uint32(hw)+744))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = Tf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = nl
	Jj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435]))) = Jj
	Jk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[436]))) = Jk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[437]))) = nl
	Jl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[438]))) = Jl
	Fn1714(m, b+6808, b+4120, b+4104)
	a = m.M
	xJ = m.ExcPending
	if xJ != 0 {
		goto a
	}
	nm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[439])))
	if 1 < uint64(nm+-1) {
		goto fF
	}
	sO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[440])))
	sP = float64(0)
	if base.F64_gt(sO, sP)|base.F64_lt(sO, sP) != 1 {
		goto e
	}
	goto d
fE:
	if nj == 0 {
		goto X
	}
	Jh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[431])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[441]))) = Jh
	Ji = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[442]))) = Ji
	xI = Fn2518(m, b+4136)
	a = m.M
	if xI != 0 {
		goto d
	}
	goto X
fF:
	if nm == 0 {
		goto e
	}
	Jm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[439])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[443]))) = Jm
	Jn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[440])))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = Jn
	xK = Fn2518(m, b+4088)
	a = m.M
	if xK != 0 {
		goto d
	}
	goto e
B:
	no = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	if 1 < uint64(no+-1) {
		goto fG
	}
	sS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	sT = float64(0)
	if base.F64_gt(sS, sT)|base.F64_lt(sS, sT) == 1 {
		goto C
	}
	goto d
c8:
	if nn == 0 {
		goto B
	}
	Jo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = Jo
	Jp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = Jp
	xL = Fn2518(m, b+4072)
	a = m.M
	if xL != 0 {
		goto C
	}
	goto B
fG:
	if no == 0 {
		goto d
	}
	Jq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = Jq
	Jr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = Jr
	xM = Fn2518(m, b+4056)
	a = m.M
	if xM == 0 {
		goto d
	}
	goto C
h:
	Jz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = Jz
	JA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204])))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = JA
	Fn2643(m, b+9968, b+3992, 94816, 1167704)
	a = m.M
	xP = m.ExcPending
	if xP != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = cm
	nq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = nq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = nq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = cm
	if 1 < uint64(cm+-1) {
		goto fH
	}
	sW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	sX = float64(0)
	if base.F64_gt(sW, sX)|base.F64_lt(sW, sX) == 1 {
		goto bj
	}
bk:
	nu = 4679405489337925632
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[444]))) = nu
	nv = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[445]))) = nv
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = nu
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = nv
	Fn1541(m, b+9968, b+3912, -199021106)
	a = m.M
	xU = m.ExcPending
	if xU != 0 {
		goto a
	}
	JL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = JL
	JM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = JM
	ax = b + 7712
	goto q
c9:
	hx = base.I32_wrap_i64(np)
	hy = base.I32_wrap_i64(eJ)
	if hy&-129 != 67 {
		goto fI
	}
	if hx&-129 == 67 {
		goto fJ
	}
fI:
	if hy != hx {
		goto h
	}
	if base.I32_trunc_sat_f64_u(sV) != base.I32_trunc_sat_f64_u(sU) {
		goto h
	}
	ax = b + 7872
	goto q
fJ:
	Jv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = Jv
	Jw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = Jw
	Jx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = Jx
	Jy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204])))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = Jy
	xO = Fn2625(m, b+4024, b+4008)
	a = m.M
	if xO == 0 {
		goto h
	}
	ax = b + 7872
	goto q
bj:
	JD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = JD
	JE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = JE
	Fn2643(m, b+9968, b+3960, 94840, 1167776)
	a = m.M
	xR = m.ExcPending
	if xR != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = cn
	nr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = nr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = nr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = cn
	if 1 < uint64(cn+-1) {
		goto fK
	}
	sY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	sZ = float64(0)
	if base.F64_gt(sY, sZ)|base.F64_lt(sY, sZ) != 1 {
		goto Y
	}
bl:
	JJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = JJ
	JK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = JK
	ax = b + 7712
	goto q
fH:
	if cm == 0 {
		goto bk
	}
	JB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = JB
	JC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = JC
	xQ = Fn2518(m, b+3976)
	a = m.M
	if xQ == 0 {
		goto bk
	}
	goto bj
Y:
	JH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = JH
	JI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = JI
	Fn2643(m, b+9968, b+3928, 94856, 1167848)
	a = m.M
	xT = m.ExcPending
	if xT != 0 {
		goto a
	}
	ns = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = ns
	nt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = nt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = nt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = ns
	goto bl
fK:
	if cn == 0 {
		goto Y
	}
	JF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = JF
	JG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = JG
	xS = Fn2518(m, b+3944)
	a = m.M
	if xS != 0 {
		goto bl
	}
	goto Y
aK:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = d
	nz = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	Tg = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = Tg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = nz
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = nz
	JP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = JP
	Fn2643(m, b+9968, b+3880, 82696, 1167920)
	a = m.M
	xW = m.ExcPending
	if xW != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = co
	nA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = nA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = nA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = co
	if 1 < uint64(co+-1) {
		goto fL
	}
	s2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	s3 = float64(0)
	if base.F64_gt(s2, s3)|base.F64_lt(s2, s3) != 1 {
		goto Z
	}
bm:
	JT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = JT
	JU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = JU
	nE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	if 1 < uint64(nE+-1) {
		goto fM
	}
	s4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	s5 = float64(0)
	if base.F64_gt(s4, s5)|base.F64_lt(s4, s5) == 1 {
		goto bn
	}
bo:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = 0
fN:
	nF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = nF
	J1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = J1
	if base.I32_wrap_i64(nF) == 7 {
		goto fO
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = 4607182418800017408
fP:
	J2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = J2
	J3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = J3
	Fn739(m, b+7632, b+3800)
	a = m.M
	x2 = m.ExcPending
	if x2 != 0 {
		goto a
	}
	J4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = J4
	J5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = J5
	Fn2643(m, b+9968, b+3784, 87784, 1168064)
	a = m.M
	x3 = m.ExcPending
	if x3 != 0 {
		goto a
	}
	nG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = nG
	nH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = nH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = nH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = nG
	s7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	nI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	s8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	nJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	if nJ != 1 {
		goto fQ
	}
	bC = base.B2i32(nI != 1) | base.F64_ne(s7, s8)
aa:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = 2
	fv = base.F64_convert_i32_u(bC)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = fv
	s9 = float64(0)
	if base.F64_gt(fv, s9)|base.F64_lt(fv, s9) != 0 {
		goto fR
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = 2
	nK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	hC = base.B2i32(nK != 1)
	fw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	hD = hC | base.F64_ne(fw, float64(5))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = base.F64_convert_i32_u(hD)
	if hD != 1 {
		goto fS
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = base.F64_convert_i32_u(hC | base.F64_ne(fw, float64(27)))
fS:
	eK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = eK
	Ka = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = Ka
	if 1 < uint64(eK+-1) {
		goto fT
	}
	ta = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	tb = float64(0)
	if base.F64_gt(ta, tb)|base.F64_lt(ta, tb) == 1 {
		goto bp
	}
ab:
	Kd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = Kd
	Ke = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = Ke
fR:
	Kf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = Kf
	Kg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = Kg
fU:
	nL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	if 1 < uint64(nL+-1) {
		goto fV
	}
	tc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	td = float64(0)
	if base.F64_gt(tc, td)|base.F64_lt(tc, td) == 1 {
		goto bq
	}
	goto r
da:
	if ny == 0 {
		goto aL
	}
	JN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = JN
	JO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = JO
	xV = Fn2518(m, b+3896)
	a = m.M
	if xV == 0 {
		goto aL
	}
	goto aK
Z:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = d
	nB = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	Th = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = Th
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = nB
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = nB
	JS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = JS
	Fn2643(m, b+9968, b+3848, 82752, 1167992)
	a = m.M
	xY = m.ExcPending
	if xY != 0 {
		goto a
	}
	nC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = nC
	nD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = nD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = nD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = nC
	goto bm
fL:
	if co == 0 {
		goto Z
	}
	JQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = JQ
	JR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = JR
	xX = Fn2518(m, b+3864)
	a = m.M
	if xX != 0 {
		goto bm
	}
	goto Z
bn:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = d
	x0 = *(*int32)(unsafe.Add(a, uint32(c)))
	JX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = JX
	JY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = JY
	Fn374(m, b+9968, x0, b+3816)
	a = m.M
	x1 = m.ExcPending
	if x1 != 0 {
		goto a
	}
	JZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = JZ
	J0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = J0
	goto fN
fM:
	if nE == 0 {
		goto bo
	}
	JV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = JV
	JW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = JW
	xZ = Fn2518(m, b+3832)
	a = m.M
	if xZ == 0 {
		goto bo
	}
	goto bn
fO:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = 2
	Ti = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	hz = base.I32_trunc_sat_f64_u(Ti)
	if hz != 0 {
		goto fW
	}
	s6 = float64(0)
fX:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = s6
	if hz == 0 {
		goto fU
	}
	goto fP
fW:
	s6 = float64(1)
	goto fX
fQ:
	hA = base.I32_wrap_i64(nI)
	hB = base.I32_wrap_i64(nJ)
	if hB&-129 != 67 {
		goto fY
	}
	if hA&-129 == 67 {
		J6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
		*(*int64)(unsafe.Add(a, uint32(b)+3776)) = J6
		J7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
		*(*int64)(unsafe.Add(a, uint32(b)+3768)) = J7
		J8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
		*(*int64)(unsafe.Add(a, uint32(b)+3752)) = J8
		J9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
		*(*int64)(unsafe.Add(a, uint32(b)+3760)) = J9
		x4 = Fn2625(m, b+3768, b+3752)
		a = m.M
		bC = base.B2i32(x4 == 0)
		goto aa
	}
fY:
	if hB != hA {
		bC = 1
		goto aa
	}
	bC = base.B2i32(base.I32_trunc_sat_f64_u(s7) != base.I32_trunc_sat_f64_u(s8))
	goto aa
bp:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = base.F64_convert_i32_u(base.B2i32(nK != 1) | base.F64_ne(fw, float64(6)))
	goto ab
fT:
	if eK == 0 {
		goto ab
	}
	Kb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = Kb
	Kc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = Kc
	x5 = Fn2518(m, b+3736)
	a = m.M
	if x5 == 0 {
		goto ab
	}
	goto bp
bq:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = 0
	goto r
fV:
	if nL == 0 {
		goto r
	}
	Kh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = Kh
	Ki = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = Ki
	x6 = Fn2518(m, b+3720)
	a = m.M
	if x6 == 0 {
		goto r
	}
	goto bq
i:
	eL = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = eL
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = eL
	hG = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = base.F64_convert_i32_u(hG)
	hH = f + hG
	Kp = int64(*(*uint8)(unsafe.Add(a, uint32(hH)+uint32(_consts[60]))))
	eM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = eL
	Tj = *(*float64)(unsafe.Add(a, uint32(hH)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = 4681255967407472640
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = 4681241673756311552
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = 4681257066919100416
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = Kp
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = Tj
	nO = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	Tk = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[446]))) = Tk
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = nO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[447]))) = nO
	Kq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[446])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = Kq
	x8 = Fn2624(m, b+3672, 90176, 10)
	a = m.M
	if x8 != 0 {
		goto br
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 37
	Tl = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[448]))) = Tl
	nP = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[449]))) = nP
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = nP
	Kr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[448])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = Kr
	x9 = Fn2624(m, b+3656, 89688, 11)
	a = m.M
	if x9 != 0 {
		goto br
	}
	nR = -536561674260024
	nS = -536561674259816
fZ:
	v = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	if a4 == 0 {
		goto f0
	}
	if a4 != 7 {
		goto bs
	}
	if base.I32_trunc_sat_f64_u(v) != 0 {
		goto bs
	}
f0:
	Kt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = Kt
	Ku = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = Ku
f1:
	Kz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = Kz
	KA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = KA
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	if a5 == 0 {
		goto f2
	}
	if a5 != 7 {
		goto bt
	}
	Tn = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	if base.I32_trunc_sat_f64_u(Tn) != 0 {
		goto bt
	}
f2:
	KB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = KB
	KC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = KC
f3:
	KH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = KH
	KI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = KI
	KJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = KJ
	KK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = KK
	nT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = nT
	nU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = nU
	nV = 4681262564477239296
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[450]))) = nV
	nW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[451]))) = nW
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = nT
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = nU
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = nW
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = nV
	Fn1199(m, b+9968, b+3608, b+3592)
	a = m.M
	yc = m.ExcPending
	if yc != 0 {
		goto a
	}
	KL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = KL
	KM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = KM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = d
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	y = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = y
	KN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = KN
	KO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = KO
	nX = base.I64_extend_i32_u(hK)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = nX
	de = b + 3576
	yd = m.G0
	o = yd - 48
	m.G0 = o
	hL = *(*int32)(unsafe.Add(a, uint32(de)+8))
	if hL == 6 {
		goto f4
	}
	if hL != 33 {
		goto f5
	}
	ye = 0
	hM = *(*int32)(unsafe.Add(a, _consts[20]))
	To = *(*float64)(unsafe.Add(a, uint32(de)))
	df = hM + base.I32_trunc_sat_f64_u(To)
	yf = *(*int32)(unsafe.Add(a, uint32(df)))
	if yf == ye {
		goto f6
	}
	yg = *(*int32)(unsafe.Add(a, uint32(df)+8))
	if yg != 0 {
		goto f7
	}
f6:
	nY = 0
	*(*int64)(unsafe.Add(a, uint32(o)+40)) = nY
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = nY
u:
	n0 = *(*int64)(unsafe.Add(a, uint32(o)+40))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = n0
	n1 = *(*int64)(unsafe.Add(a, uint32(o)+32))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = n1
	*(*int64)(unsafe.Add(a, uint32(o))) = n1
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = n0
	Fn1252(m, b+6728, o)
	a = m.M
bu:
	m.G0 = o + 48
	n2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[452])))
	if 1 < uint64(n2+-1) {
		goto f8
	}
	tg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[453])))
	th = float64(0)
	if base.F64_gt(tg, th)|base.F64_lt(tg, th) == 1 {
		goto bv
	}
	goto S
db:
	hE = base.I32_wrap_i64(nM)
	hF = base.I32_wrap_i64(nN)
	if hF&-129 != 67 {
		goto f9
	}
	if hE&-129 == 67 {
		goto ga
	}
f9:
	if hF != hE {
		goto i
	}
	if base.I32_trunc_sat_f64_u(te) != base.I32_trunc_sat_f64_u(tf) {
		goto i
	}
	goto d
ga:
	Kl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = Kl
	Km = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = Km
	Kn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = Kn
	Ko = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = Ko
	x7 = Fn2625(m, b+3704, b+3688)
	a = m.M
	if x7 != 0 {
		goto d
	}
	goto i
br:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = d
	hI = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = base.F64_convert_i32_u(hI)
	nQ = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = nQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = nQ
	eN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = 4681259815698169856
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = 4681261464965611520
	hJ = f + hI
	Tm = *(*float64)(unsafe.Add(a, uint32(hJ)+uint32(_consts[264])))
	Ks = int64(*(*uint8)(unsafe.Add(a, uint32(hJ)+uint32(_consts[263]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = 4681258166430728192
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = Ks
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = Tm
	nR = -536561674259760
	nS = -536561674259784
	goto fZ
bs:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = d
	Kv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = Kv
	Kw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = Kw
	Fn745(m, b+9968, b, b+3640)
	a = m.M
	ya = m.ExcPending
	if ya != 0 {
		goto a
	}
	Kx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = Kx
	Ky = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = Ky
	goto f1
bt:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = d
	KD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = KD
	KE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = KE
	Fn745(m, b+9968, b, b+3624)
	a = m.M
	yb = m.ExcPending
	if yb != 0 {
		goto a
	}
	KF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = KF
	KG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = KG
	goto f3
f4:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[452]))) = 2
	yi = *(*int32)(unsafe.Add(a, _consts[20]))
	Tp = *(*float64)(unsafe.Add(a, uint32(de)))
	yj = *(*int32)(unsafe.Add(a, uint32(yi+base.I32_trunc_sat_f64_u(Tp))))
	yk = int32(*(*uint8)(unsafe.Add(a, uint32(yj)+uint32(_consts[360]))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[453]))) = base.F64_convert_i32_u(int32(uint32(yk)>>4) & 1)
	goto bu
f5:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[452]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[453]))) = 0
	goto bu
f7:
	yh = *(*int32)(unsafe.Add(a, uint32(df)+4))
	ao = *(*int64)(unsafe.Add(a, uint32(hM+yh)))
	if ao == 0 {
		nZ = 0
		*(*int64)(unsafe.Add(a, uint32(o)+40)) = nZ
		*(*int64)(unsafe.Add(a, uint32(o)+32)) = nZ
		goto u
	}
	if !(18444492273895866367 < uint64(ao)) {
		*(*int64)(unsafe.Add(a, uint32(o)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(o)+32)) = ao
		goto u
	}
	if ao&4398046511104 != 0 {
		Fn2513(m, o+32, ao)
		a = m.M
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(o)+40)) = int64(uint64(ao)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(o)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(ao))
	goto u
bv:
	ym = 4
	hN = int32(*(*uint8)(unsafe.Add(a, _consts[361])))
	hO = int32(*(*uint16)(unsafe.Add(a, uint32(hN<<1)+uint32(_consts[27]))))
	dg = hN * 12
	bD = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[28])))
	yn = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[29])))
	if uint32(yn) <= uint32(bD) {
		goto gb
	}
	*(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[28]))) = bD + hO
	yo = *(*int32)(unsafe.Add(a, _consts[30]))
	yp = 7
	*(*uint8)(unsafe.Add(a, uint32(yo+int32(uint32(bD)>>4)))) = uint8(yp)
	bE = bD
gc:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = base.F64_convert_i32_u(bE)
	yr = 0
	ys = *(*int32)(unsafe.Add(a, _consts[20]))
	bF = ys + bE
	*(*uint16)(unsafe.Add(a, uint32(bF)+2)) = uint16(ym)
	*(*uint16)(unsafe.Add(a, uint32(bF))) = uint16(yr)
	*(*int64)(unsafe.Add(a, uint32(bF)+4)) = 65536
	hP = bE + 16
	hQ = 2147483647
	if uint32(hP) < uint32(hQ) {
		goto gd
	}
	hR = hQ
ge:
	*(*int32)(unsafe.Add(a, uint32(bF)+12)) = hR
	KR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = KR
	KS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = KS
	Fn2643(m, b+9968, b+3544, 328, 1168280)
	a = m.M
	yt = m.ExcPending
	if yt != 0 {
		goto a
	}
	n3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = n3
	n4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = n4
	KT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = KT
	KU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = KU
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = n4
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = n3
	Fn1179(m, b+9968, b+3528, b+3512)
	a = m.M
	yu = m.ExcPending
	if yu != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[454]))) = nS
	G = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	n5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	n6 = n5 + -1
	if 3 < uint64(n6) {
		goto ac
	}
	switch base.I32_wrap_i64(n6) {
	default:
	case 1, 2:
		goto ac
	case 3:
		goto gf
	}
	n7 = base.I64_reinterpret_f64(G)
	if 18444492273895866367 < uint64(n7) {
		goto gg
	}
	n8 = n7
gh:
	eO = n8
bw:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[455]))) = eO
	oa = a4 + -1
	if 3 < uint64(oa) {
		goto ad
	}
	switch base.I32_wrap_i64(oa) {
	default:
	case 1, 2:
		goto ad
	case 3:
		goto gi
	}
	ob = base.I64_reinterpret_f64(v)
	if 18444492273895866367 < uint64(ob) {
		goto gj
	}
	oc = ob
gk:
	eP = oc
bx:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[456]))) = eP
	switch hK + -1 {
	case 0:
		goto gl
	default:
	case 3:
		goto gm
	}
gn:
	eQ = nX<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(y)) | -2251799813685248
by:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[457]))) = eQ
	s = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[203])))
	cp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204])))
	oh = cp + -1
	if 3 < uint64(oh) {
		goto ae
	}
	switch base.I32_wrap_i64(oh) {
	default:
	case 1, 2:
		goto ae
	case 3:
		goto gp
	}
	oi = base.I64_reinterpret_f64(s)
	if 18444492273895866367 < uint64(oi) {
		goto gq
	}
	oj = oi
gr:
	eR = oj
bz:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[458]))) = eR
	ol = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = ol
	om = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = om
	KV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = KV
	KW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = KW
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = ol
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = om
	Fn1749(m, b+7744, b+3496, b+3480, b+3464, 5, b+6688)
	a = m.M
	yD = m.ExcPending
	if yD != 0 {
		goto a
	}
	yE = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	if yE == 0 {
		goto gs
	}
	KX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = KX
	KY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = KY
	KZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = KZ
	K0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = K0
	Fn1562(m, b+9968, b+3448, 82352, b+3432, 1168352, 1)
	a = m.M
	yF = m.ExcPending
	if yF != 0 {
		goto a
	}
	K1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = K1
	K2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = K2
	K3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = K3
	K4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = K4
	K5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = K5
	K6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = K6
	Fn1562(m, b+9968, b+3416, 82696, b+3400, 1168424, 1)
	a = m.M
	yG = m.ExcPending
	if yG != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = d
	yH = *(*int32)(unsafe.Add(a, uint32(c)))
	K7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = K7
	K8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204])))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = K8
	Fn374(m, b+6672, yH, b+3384)
	a = m.M
	yI = m.ExcPending
	if yI != 0 {
		goto a
	}
	ti = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[459])))
	on = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	tj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	oo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[460])))
	if oo != 1 {
		goto gt
	}
	bG = base.B2i32(on == 1) & base.F64_eq(ti, tj)
bA:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = base.F64_convert_i32_s(bG)
	if bG == 0 {
		goto af
	}
	Ld = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = Ld
	Le = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = Le
	op = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = op
	oq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = oq
	or = 4681263663988867072
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[461]))) = or
	os = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[462]))) = os
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = op
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = oq
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = or
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = os
	Fn1199(m, b+9968, b+3336, b+3320)
	a = m.M
	yK = m.ExcPending
	if yK != 0 {
		goto a
	}
	Lf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = Lf
	Lg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = Lg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = d
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	z = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = z
	Lh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = Lh
	Li = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = Li
	ot = base.I64_extend_i32_u(h6)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = ot
	dl = b + 3304
	yL = m.G0
	p = yL - 48
	m.G0 = p
	h7 = *(*int32)(unsafe.Add(a, uint32(dl)+8))
	if h7 == 6 {
		goto gu
	}
	if h7 != 33 {
		goto gv
	}
	yM = 0
	h8 = *(*int32)(unsafe.Add(a, _consts[20]))
	Tq = *(*float64)(unsafe.Add(a, uint32(dl)))
	dm = h8 + base.I32_trunc_sat_f64_u(Tq)
	yN = *(*int32)(unsafe.Add(a, uint32(dm)))
	if yN == yM {
		goto gw
	}
	yO = *(*int32)(unsafe.Add(a, uint32(dm)+8))
	if yO != 0 {
		goto gx
	}
gw:
	ou = 0
	*(*int64)(unsafe.Add(a, uint32(p)+40)) = ou
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = ou
v:
	ow = *(*int64)(unsafe.Add(a, uint32(p)+40))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = ow
	ox = *(*int64)(unsafe.Add(a, uint32(p)+32))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = ox
	*(*int64)(unsafe.Add(a, uint32(p))) = ox
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = ow
	Fn1252(m, b+6640, p)
	a = m.M
bB:
	m.G0 = p + 48
	oy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[463])))
	if 1 < uint64(oy+-1) {
		goto gy
	}
	tk = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[464])))
	tl = float64(0)
	if base.F64_gt(tk, tl)|base.F64_lt(tk, tl) == 1 {
		goto bC
	}
	goto T
f8:
	if n2 == 0 {
		goto S
	}
	KP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[452])))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = KP
	KQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[453])))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = KQ
	yl = Fn2518(m, b+3560)
	a = m.M
	if yl == 0 {
		goto S
	}
	goto bv
gb:
	yq = Fn2534(m, hO, 7)
	a = m.M
	bE = yq
	goto gc
gd:
	hR = hP
	goto ge
ac:
	eO = n5<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(G)) | -2251799813685248
	goto bw
gf:
	if base.F64_ge(G, float64(0)) == 0 {
		goto gz
	}
	if base.F64_lt(G, float64(4.294967296e+09)) != 0 {
		goto ac
	}
gz:
	if base.F64_ge(G, float64(2.251799813685248e+15)) == 0 {
		goto bD
	}
	if base.F64_lt(G, float64(2.251804108652544e+15)) == 0 {
		goto bD
	}
	hU = base.I32_trunc_sat_f64_u(base.F64_add(G, float64(-2.251799813685248e+15)))
gA:
	eO = base.I64_extend_i32_u(hU) | -2212217395085312
	goto bw
gg:
	n8 = 9221120237041090560
	goto gh
bD:
	yv = 0
	hS = Fn2512(m, yv, 4)
	a = m.M
	yw = *(*int32)(unsafe.Add(a, _consts[20]))
	dh = hS + yw
	n9 = base.I64_trunc_sat_f64_u(base.F64_abs(G))
	*(*int64)(unsafe.Add(a, uint32(dh)+8)) = n9
	*(*int32)(unsafe.Add(a, uint32(dh))) = base.F64_lt(G, float64(0))
	if uint64(n9) < 4294967296 {
		goto gB
	}
	hT = 2
gC:
	*(*int32)(unsafe.Add(a, uint32(dh)+4)) = hT
	hU = hS
	goto gA
gB:
	hT = 1
	goto gC
ad:
	eP = a4<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(v)) | -2251799813685248
	goto bx
gi:
	if base.F64_ge(v, float64(0)) == 0 {
		goto gD
	}
	if base.F64_lt(v, float64(4.294967296e+09)) != 0 {
		goto ad
	}
gD:
	if base.F64_ge(v, float64(2.251799813685248e+15)) == 0 {
		goto bE
	}
	if base.F64_lt(v, float64(2.251804108652544e+15)) == 0 {
		goto bE
	}
	hX = base.I32_trunc_sat_f64_u(base.F64_add(v, float64(-2.251799813685248e+15)))
gE:
	eP = base.I64_extend_i32_u(hX) | -2212217395085312
	goto bx
gj:
	oc = 9221120237041090560
	goto gk
bE:
	yx = 0
	hV = Fn2512(m, yx, 4)
	a = m.M
	yy = *(*int32)(unsafe.Add(a, _consts[20]))
	di = hV + yy
	od = base.I64_trunc_sat_f64_u(base.F64_abs(v))
	*(*int64)(unsafe.Add(a, uint32(di)+8)) = od
	*(*int32)(unsafe.Add(a, uint32(di))) = base.F64_lt(v, float64(0))
	if uint64(od) < 4294967296 {
		goto gF
	}
	hW = 2
gG:
	*(*int32)(unsafe.Add(a, uint32(di)+4)) = hW
	hX = hV
	goto gE
gF:
	hW = 1
	goto gG
gm:
	if base.F64_ge(y, float64(0)) == 0 {
		goto gH
	}
	if base.F64_lt(y, float64(4.294967296e+09)) != 0 {
		goto gn
	}
gH:
	if base.F64_ge(y, float64(2.251799813685248e+15)) == 0 {
		goto bF
	}
	if base.F64_lt(y, float64(2.251804108652544e+15)) == 0 {
		goto bF
	}
	h0 = base.I32_trunc_sat_f64_u(base.F64_add(y, float64(-2.251799813685248e+15)))
gI:
	eQ = base.I64_extend_i32_u(h0) | -2212217395085312
	goto by
gl:
	oe = base.I64_reinterpret_f64(y)
	if 18444492273895866367 < uint64(oe) {
		goto gJ
	}
	of = oe
gK:
	eQ = of
	goto by
gJ:
	of = 9221120237041090560
	goto gK
bF:
	yz = 0
	hY = Fn2512(m, yz, 4)
	a = m.M
	yA = *(*int32)(unsafe.Add(a, _consts[20]))
	dj = hY + yA
	og = base.I64_trunc_sat_f64_u(base.F64_abs(y))
	*(*int64)(unsafe.Add(a, uint32(dj)+8)) = og
	*(*int32)(unsafe.Add(a, uint32(dj))) = base.F64_lt(y, float64(0))
	if uint64(og) < 4294967296 {
		goto gL
	}
	hZ = 2
gM:
	*(*int32)(unsafe.Add(a, uint32(dj)+4)) = hZ
	h0 = hY
	goto gI
gL:
	hZ = 1
	goto gM
ae:
	eR = cp<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(s)) | -2251799813685248
	goto bz
gp:
	if base.F64_ge(s, float64(0)) == 0 {
		goto gN
	}
	if base.F64_lt(s, float64(4.294967296e+09)) != 0 {
		goto ae
	}
gN:
	if base.F64_ge(s, float64(2.251799813685248e+15)) == 0 {
		goto bG
	}
	if base.F64_lt(s, float64(2.251804108652544e+15)) == 0 {
		goto bG
	}
	h3 = base.I32_trunc_sat_f64_u(base.F64_add(s, float64(-2.251799813685248e+15)))
gO:
	eR = base.I64_extend_i32_u(h3) | -2212217395085312
	goto bz
gq:
	oj = 9221120237041090560
	goto gr
bG:
	yB = 0
	h1 = Fn2512(m, yB, 4)
	a = m.M
	yC = *(*int32)(unsafe.Add(a, _consts[20]))
	dk = h1 + yC
	ok = base.I64_trunc_sat_f64_u(base.F64_abs(s))
	*(*int64)(unsafe.Add(a, uint32(dk)+8)) = ok
	*(*int32)(unsafe.Add(a, uint32(dk))) = base.F64_lt(s, float64(0))
	if uint64(ok) < 4294967296 {
		goto gP
	}
	h2 = 2
gQ:
	*(*int32)(unsafe.Add(a, uint32(dk)+4)) = h2
	h3 = h1
	goto gO
gP:
	h2 = 1
	goto gQ
bH:
	LV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = LV
	LW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = LW
	if base.I32_wrap_i64(a4) == 7 {
		goto gR
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = 4607182418800017408
gS:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = d
	oW = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[465]))) = oW
	oX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[466]))) = oX
	zj = *(*int32)(unsafe.Add(a, uint32(c)))
	LX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = LX
	LY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = LY
	LZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = LZ
	L0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = L0
	L2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = L2
	L3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = L3
	L5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = L5
	L6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = L6
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = oW
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = oX
	Fn772(m, b+9968, zj, b+3032, b+3016, b+3000, b+2984, b+2968)
	a = m.M
	zk = m.ExcPending
	if zk != 0 {
		goto a
	}
gT:
	if base.I32_wrap_i64(a5) != 7 {
		goto gU
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 2
	Tt = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	iu = base.I32_trunc_sat_f64_u(Tt)
	if iu != 0 {
		goto gV
	}
	tr = float64(0)
gW:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = tr
	if iu == 0 {
		goto gX
	}
gU:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 2
	zl = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	Tu = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = base.F64_convert_i32_u(base.B2i32(zl != 7) | base.B2i32(base.I32_trunc_sat_f64_u(Tu) != 0))
gX:
	eW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = eW
	L7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = L7
	if 1 < uint64(eW+-1) {
		goto gY
	}
	ts = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	tt = float64(0)
	if base.F64_gt(ts, tt)|base.F64_lt(ts, tt) == 1 {
		goto bI
	}
	goto d
g:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = 0
	goto bH
gZ:
	Fn2532(m, 42, 67560)
	a = m.M
	zi = m.ExcPending
	if zi != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
gs:
	Fn2532(m, 42, 67560)
	a = m.M
	zh = m.ExcPending
	if zh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
af:
	LI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = LI
	LJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = LJ
	oS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	if 1 < uint64(oS+-1) {
		goto g0
	}
	tm = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	tn = float64(0)
	if base.F64_gt(tm, tn)|base.F64_lt(tm, tn) == 1 {
		goto bJ
	}
	goto g
gt:
	h4 = base.I32_wrap_i64(on)
	h5 = base.I32_wrap_i64(oo)
	if h5&-129 != 67 {
		goto g1
	}
	if h4&-129 == 67 {
		K9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[460])))
		*(*int64)(unsafe.Add(a, uint32(b)+3376)) = K9
		La = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[459])))
		*(*int64)(unsafe.Add(a, uint32(b)+3368)) = La
		Lb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
		*(*int64)(unsafe.Add(a, uint32(b)+3352)) = Lb
		Lc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
		*(*int64)(unsafe.Add(a, uint32(b)+3360)) = Lc
		yJ = Fn2625(m, b+3368, b+3352)
		a = m.M
		bG = yJ
		goto bA
	}
g1:
	if h5 != h4 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 2
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = 0
		goto af
	}
	bG = base.B2i32(base.I32_trunc_sat_f64_u(ti) == base.I32_trunc_sat_f64_u(tj))
	goto bA
gu:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[463]))) = 2
	yQ = *(*int32)(unsafe.Add(a, _consts[20]))
	Tr = *(*float64)(unsafe.Add(a, uint32(dl)))
	yR = *(*int32)(unsafe.Add(a, uint32(yQ+base.I32_trunc_sat_f64_u(Tr))))
	yS = int32(*(*uint8)(unsafe.Add(a, uint32(yR)+uint32(_consts[360]))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[464]))) = base.F64_convert_i32_u(int32(uint32(yS)>>4) & 1)
	goto bB
gv:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[463]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[464]))) = 0
	goto bB
gx:
	yP = *(*int32)(unsafe.Add(a, uint32(dm)+4))
	ap = *(*int64)(unsafe.Add(a, uint32(h8+yP)))
	if ap == 0 {
		ov = 0
		*(*int64)(unsafe.Add(a, uint32(p)+40)) = ov
		*(*int64)(unsafe.Add(a, uint32(p)+32)) = ov
		goto v
	}
	if !(18444492273895866367 < uint64(ap)) {
		*(*int64)(unsafe.Add(a, uint32(p)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(p)+32)) = ap
		goto v
	}
	if ap&4398046511104 != 0 {
		Fn2513(m, p+32, ap)
		a = m.M
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(p)+40)) = int64(uint64(ap)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(p)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(ap))
	goto v
bC:
	yU = 4
	h9 = int32(*(*uint8)(unsafe.Add(a, _consts[361])))
	ia = int32(*(*uint16)(unsafe.Add(a, uint32(h9<<1)+uint32(_consts[27]))))
	dn = h9 * 12
	bH = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[28])))
	yV = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[29])))
	if uint32(yV) <= uint32(bH) {
		goto g2
	}
	*(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[28]))) = bH + ia
	yW = *(*int32)(unsafe.Add(a, _consts[30]))
	yX = 7
	*(*uint8)(unsafe.Add(a, uint32(yW+int32(uint32(bH)>>4)))) = uint8(yX)
	bI = bH
g3:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = base.F64_convert_i32_u(bI)
	yZ = 0
	y0 = *(*int32)(unsafe.Add(a, _consts[20]))
	bJ = y0 + bI
	*(*uint16)(unsafe.Add(a, uint32(bJ)+2)) = uint16(yU)
	*(*uint16)(unsafe.Add(a, uint32(bJ))) = uint16(yZ)
	*(*int64)(unsafe.Add(a, uint32(bJ)+4)) = 65536
	ib = bI + 16
	ic = 2147483647
	if uint32(ib) < uint32(ic) {
		goto g4
	}
	id = ic
g5:
	*(*int32)(unsafe.Add(a, uint32(bJ)+12)) = id
	Ll = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = Ll
	Lm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = Lm
	Ln = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = Ln
	Lo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = Lo
	Fn2643(m, b+7536, b+3272, 328, 1168496)
	a = m.M
	y1 = m.ExcPending
	if y1 != 0 {
		goto a
	}
	Lp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = Lp
	Lq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = Lq
	Lr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = Lr
	Ls = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = Ls
	Fn1179(m, b+9968, b+3256, b+3240)
	a = m.M
	y2 = m.ExcPending
	if y2 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[467]))) = nR
	H = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	oz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	oA = oz + -1
	if 3 < uint64(oA) {
		goto ag
	}
	switch base.I32_wrap_i64(oA) {
	default:
	case 1, 2:
		goto ag
	case 3:
		goto g6
	}
	oB = base.I64_reinterpret_f64(H)
	if 18444492273895866367 < uint64(oB) {
		goto g7
	}
	oC = oB
g8:
	eS = oC
bK:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[468]))) = eS
	I = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	oE = a5 + -1
	if 3 < uint64(oE) {
		goto ah
	}
	switch base.I32_wrap_i64(oE) {
	default:
	case 1, 2:
		goto ah
	case 3:
		goto g9
	}
	oF = base.I64_reinterpret_f64(I)
	if 18444492273895866367 < uint64(oF) {
		goto ha
	}
	oG = oF
hb:
	eT = oG
bL:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[469]))) = eT
	switch h6 + -1 {
	case 0:
		goto hc
	default:
	case 3:
		goto hd
	}
he:
	eU = ot<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(z)) | -2251799813685248
bM:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[470]))) = eU
	oL = cp + -1
	if 3 < uint64(oL) {
		goto ai
	}
	switch base.I32_wrap_i64(oL) {
	default:
	case 1, 2:
		goto ai
	case 3:
		goto hf
	}
	oM = base.I64_reinterpret_f64(s)
	if 18444492273895866367 < uint64(oM) {
		goto hg
	}
	oN = oM
hh:
	eV = oN
bN:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[471]))) = eV
	oP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = oP
	oQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = oQ
	Lt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = Lt
	Lu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = Lu
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = oP
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = oQ
	Fn1749(m, b+9968, b+3224, b+3208, b+3192, 5, b+6600)
	a = m.M
	zb = m.ExcPending
	if zb != 0 {
		goto a
	}
	oR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = oR
	Lv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = Lv
	if base.I32_wrap_i64(oR) == 0 {
		goto gZ
	}
	Lw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = Lw
	Lx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = Lx
	Ly = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = Ly
	Lz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = Lz
	Fn1562(m, b+9968, b+3176, 82352, b+3160, 1168568, 1)
	a = m.M
	zc = m.ExcPending
	if zc != 0 {
		goto a
	}
	LA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = LA
	LB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = LB
	LC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = LC
	LD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = LD
	LE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = LE
	LF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = LF
	Fn1562(m, b+7504, b+3144, 82696, b+3128, 1168640, 1)
	a = m.M
	zd = m.ExcPending
	if zd != 0 {
		goto a
	}
	LG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = LG
	LH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = LH
	goto af
gy:
	if oy == 0 {
		goto T
	}
	Lj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[463])))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = Lj
	Lk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[464])))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = Lk
	yT = Fn2518(m, b+3288)
	a = m.M
	if yT == 0 {
		goto T
	}
	goto bC
g2:
	yY = Fn2534(m, ia, 7)
	a = m.M
	bI = yY
	goto g3
g4:
	id = ib
	goto g5
ag:
	eS = oz<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(H)) | -2251799813685248
	goto bK
g6:
	if base.F64_ge(H, float64(0)) == 0 {
		goto hi
	}
	if base.F64_lt(H, float64(4.294967296e+09)) != 0 {
		goto ag
	}
hi:
	if base.F64_ge(H, float64(2.251799813685248e+15)) == 0 {
		goto bO
	}
	if base.F64_lt(H, float64(2.251804108652544e+15)) == 0 {
		goto bO
	}
	ih = base.I32_trunc_sat_f64_u(base.F64_add(H, float64(-2.251799813685248e+15)))
hj:
	eS = base.I64_extend_i32_u(ih) | -2212217395085312
	goto bK
g7:
	oC = 9221120237041090560
	goto g8
bO:
	y3 = 0
	ie = Fn2512(m, y3, 4)
	a = m.M
	y4 = *(*int32)(unsafe.Add(a, _consts[20]))
	do = ie + y4
	oD = base.I64_trunc_sat_f64_u(base.F64_abs(H))
	*(*int64)(unsafe.Add(a, uint32(do)+8)) = oD
	*(*int32)(unsafe.Add(a, uint32(do))) = base.F64_lt(H, float64(0))
	if uint64(oD) < 4294967296 {
		goto hk
	}
	ig = 2
hl:
	*(*int32)(unsafe.Add(a, uint32(do)+4)) = ig
	ih = ie
	goto hj
hk:
	ig = 1
	goto hl
ah:
	eT = a5<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(I)) | -2251799813685248
	goto bL
g9:
	if base.F64_ge(I, float64(0)) == 0 {
		goto hm
	}
	if base.F64_lt(I, float64(4.294967296e+09)) != 0 {
		goto ah
	}
hm:
	if base.F64_ge(I, float64(2.251799813685248e+15)) == 0 {
		goto bP
	}
	if base.F64_lt(I, float64(2.251804108652544e+15)) == 0 {
		goto bP
	}
	ik = base.I32_trunc_sat_f64_u(base.F64_add(I, float64(-2.251799813685248e+15)))
hn:
	eT = base.I64_extend_i32_u(ik) | -2212217395085312
	goto bL
ha:
	oG = 9221120237041090560
	goto hb
bP:
	y5 = 0
	ii = Fn2512(m, y5, 4)
	a = m.M
	y6 = *(*int32)(unsafe.Add(a, _consts[20]))
	dp = ii + y6
	oH = base.I64_trunc_sat_f64_u(base.F64_abs(I))
	*(*int64)(unsafe.Add(a, uint32(dp)+8)) = oH
	*(*int32)(unsafe.Add(a, uint32(dp))) = base.F64_lt(I, float64(0))
	if uint64(oH) < 4294967296 {
		goto ho
	}
	ij = 2
hp:
	*(*int32)(unsafe.Add(a, uint32(dp)+4)) = ij
	ik = ii
	goto hn
ho:
	ij = 1
	goto hp
hd:
	if base.F64_ge(z, float64(0)) == 0 {
		goto hq
	}
	if base.F64_lt(z, float64(4.294967296e+09)) != 0 {
		goto he
	}
hq:
	if base.F64_ge(z, float64(2.251799813685248e+15)) == 0 {
		goto bQ
	}
	if base.F64_lt(z, float64(2.251804108652544e+15)) == 0 {
		goto bQ
	}
	in = base.I32_trunc_sat_f64_u(base.F64_add(z, float64(-2.251799813685248e+15)))
hr:
	eU = base.I64_extend_i32_u(in) | -2212217395085312
	goto bM
hc:
	oI = base.I64_reinterpret_f64(z)
	if 18444492273895866367 < uint64(oI) {
		goto hs
	}
	oJ = oI
ht:
	eU = oJ
	goto bM
hs:
	oJ = 9221120237041090560
	goto ht
bQ:
	y7 = 0
	il = Fn2512(m, y7, 4)
	a = m.M
	y8 = *(*int32)(unsafe.Add(a, _consts[20]))
	dq = il + y8
	oK = base.I64_trunc_sat_f64_u(base.F64_abs(z))
	*(*int64)(unsafe.Add(a, uint32(dq)+8)) = oK
	*(*int32)(unsafe.Add(a, uint32(dq))) = base.F64_lt(z, float64(0))
	if uint64(oK) < 4294967296 {
		goto hu
	}
	im = 2
hv:
	*(*int32)(unsafe.Add(a, uint32(dq)+4)) = im
	in = il
	goto hr
hu:
	im = 1
	goto hv
ai:
	eV = cp<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(s)) | -2251799813685248
	goto bN
hf:
	if base.F64_ge(s, float64(0)) == 0 {
		goto hw
	}
	if base.F64_lt(s, float64(4.294967296e+09)) != 0 {
		goto ai
	}
hw:
	if base.F64_ge(s, float64(2.251799813685248e+15)) == 0 {
		goto bR
	}
	if base.F64_lt(s, float64(2.251804108652544e+15)) == 0 {
		goto bR
	}
	iq = base.I32_trunc_sat_f64_u(base.F64_add(s, float64(-2.251799813685248e+15)))
hx:
	eV = base.I64_extend_i32_u(iq) | -2212217395085312
	goto bN
hg:
	oN = 9221120237041090560
	goto hh
bR:
	y9 = 0
	io = Fn2512(m, y9, 4)
	a = m.M
	za = *(*int32)(unsafe.Add(a, _consts[20]))
	dr = io + za
	oO = base.I64_trunc_sat_f64_u(base.F64_abs(s))
	*(*int64)(unsafe.Add(a, uint32(dr)+8)) = oO
	*(*int32)(unsafe.Add(a, uint32(dr))) = base.F64_lt(s, float64(0))
	if uint64(oO) < 4294967296 {
		goto hy
	}
	ip = 2
hz:
	*(*int32)(unsafe.Add(a, uint32(dr)+4)) = ip
	iq = io
	goto hx
hy:
	ip = 1
	goto hz
bJ:
	oT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	if 1 < uint64(oT+-1) {
		goto hA
	}
	to = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	tp = float64(0)
	if base.F64_gt(to, tp)|base.F64_lt(to, tp) != 1 {
		goto g
	}
hB:
	oU = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = oU
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = oU
	ir = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = base.F64_convert_i32_u(ir)
	is = f + ir
	oV = int64(*(*uint8)(unsafe.Add(a, uint32(is)+uint32(_consts[255]))))
	Ts = *(*float64)(unsafe.Add(a, uint32(is)+uint32(_consts[256])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = Ts
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = oV
	LO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = LO
	LP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = LP
	LQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = LQ
	LR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = LR
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = oV
	LS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = LS
	Fn806(m, b+9968, b+3080, b+3064, b+3048)
	a = m.M
	zg = m.ExcPending
	if zg != 0 {
		goto a
	}
	LT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = LT
	LU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = LU
	goto bH
g0:
	if oS == 0 {
		goto g
	}
	LK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = LK
	LL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = LL
	ze = Fn2518(m, b+3112)
	a = m.M
	if ze == 0 {
		goto g
	}
	goto bJ
hA:
	if oT == 0 {
		goto g
	}
	LM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = LM
	LN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = LN
	zf = Fn2518(m, b+3096)
	a = m.M
	if zf == 0 {
		goto g
	}
	goto hB
gR:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 2
	it = base.I32_trunc_sat_f64_u(v)
	if it != 0 {
		goto hC
	}
	tq = float64(0)
hD:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = tq
	if it == 0 {
		goto gT
	}
	goto gS
hC:
	tq = float64(1)
	goto hD
gV:
	tr = float64(1)
	goto gW
bI:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = d
	oY = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[472]))) = oY
	oZ = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[473]))) = oZ
	zn = *(*int32)(unsafe.Add(a, uint32(c)))
	Ma = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = Ma
	Mb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = Mb
	Mc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = Mc
	Md = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = Md
	Me = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = Me
	Mf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = Mf
	Mg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = Mg
	Mh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = Mh
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = oY
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = oZ
	Fn772(m, b+9968, zn, b+2936, b+2920, b+2904, b+2888, b+2872)
	a = m.M
	zo = m.ExcPending
	if zo != 0 {
		goto a
	}
	goto d
gY:
	if eW == 0 {
		goto d
	}
	L8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = L8
	L9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = L9
	zm = Fn2518(m, b+2952)
	a = m.M
	if zm == 0 {
		goto d
	}
	goto bI
aM:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = d
	Mk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = Mk
	Ml = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = Ml
	Fn745(m, b+9968, b, b+2840)
	a = m.M
	zq = m.ExcPending
	if zq != 0 {
		goto a
	}
	Mm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = Mm
	Mn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = Mn
	goto dd
dc:
	if o0 == 0 {
		goto aN
	}
	Mi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = Mi
	Mj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = Mj
	zp = Fn2518(m, b+2856)
	a = m.M
	if zp == 0 {
		goto aN
	}
	goto aM
aO:
	Ms = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = Ms
	Mt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = Mt
	Fn2643(m, b+9968, b+2776, 94288, 1169648)
	a = m.M
	zu = m.ExcPending
	if zu != 0 {
		goto a
	}
	o6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = o6
	o7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = o7
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = o7
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = o6
	Fn1730(m, b+9968, b+2760)
	a = m.M
	zv = m.ExcPending
	if zv != 0 {
		goto a
	}
	Mu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = Mu
	Mv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = Mv
	goto D
de:
	if cq == 0 {
		goto D
	}
	Mq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = Mq
	Mr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = Mr
	zt = Fn2518(m, b+2792)
	a = m.M
	if zt == 0 {
		goto D
	}
	goto aO
aP:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = d
	zA = *(*int32)(unsafe.Add(a, uint32(c)))
	MB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = MB
	MC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = MC
	Fn765(m, b+9968, zA, b+2680)
	a = m.M
	zB = m.ExcPending
	if zB != 0 {
		goto a
	}
	pd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	if 1 < uint64(pd+-1) {
		goto hE
	}
	ty = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	tz = float64(0)
	if base.F64_gt(ty, tz)|base.F64_lt(ty, tz) == 1 {
		goto bS
	}
bT:
	MK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = MK
	ML = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = ML
	Fn2643(m, b+9968, b+2632, 94288, 1170512)
	a = m.M
	zE = m.ExcPending
	if zE != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = cs
	pg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = pg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = pg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = cs
	if 1 < uint64(cs+-1) {
		goto hF
	}
	tC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	tD = float64(0)
	if base.F64_gt(tC, tD)|base.F64_lt(tC, tD) == 1 {
		goto bU
	}
w:
	eX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = eX
	MW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = MW
	if 1 < uint64(eX+-1) {
		goto hG
	}
	tE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	tF = float64(0)
	if base.F64_gt(tE, tF)|base.F64_lt(tE, tF) == 1 {
		goto bV
	}
aj:
	eY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = eY
	M1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = M1
	if 1 < uint64(eY+-1) {
		goto hH
	}
	tG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	tH = float64(0)
	if base.F64_gt(tG, tH)|base.F64_lt(tG, tH) == 1 {
		goto bW
	}
ak:
	M5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = M5
	M6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = M6
	goto s
bS:
	pe = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = pe
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = pe
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	tA = base.F64_convert_i32_u(aS)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = tA
	ix = f + aS
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(ix)+uint32(_consts[253]))))
	fx = *(*float64)(unsafe.Add(a, uint32(ix)+uint32(_consts[254])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = fx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = base.I64_extend_i32_u(ds) & 255
	if 1 < uint32((ds+-1)&255) {
		goto hI
	}
	tB = float64(0)
	if base.F64_gt(fx, tB)|base.F64_lt(fx, tB) != 1 {
		dt = aS
		goto bX
	}
	du = aS
hJ:
	pf = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = pf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = pf
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = base.F64_convert_i32_u(du)
	iA = f + du
	MJ = int64(*(*uint8)(unsafe.Add(a, uint32(iA)+uint32(_consts[251]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = MJ
	Ty = *(*float64)(unsafe.Add(a, uint32(iA)+uint32(_consts[252])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = Ty
	goto s
hE:
	if pd == 0 {
		goto bT
	}
	MD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = MD
	ME = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = ME
	zC = Fn2518(m, b+2664)
	a = m.M
	if zC == 0 {
		goto bT
	}
	goto bS
bY:
	cr = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = cr
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = fy
	bK = f + iz
	MH = int64(*(*uint8)(unsafe.Add(a, uint32(bK)+uint32(_consts[249]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = cr
	Tw = *(*float64)(unsafe.Add(a, uint32(bK)+uint32(_consts[250])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = fy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = MH
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = Tw
	MI = int64(*(*uint8)(unsafe.Add(a, uint32(bK)+uint32(_consts[247]))))
	Tx = *(*float64)(unsafe.Add(a, uint32(bK)+uint32(_consts[248])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = Tx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = MI
	goto s
bX:
	iz = dt
	fy = base.F64_convert_i32_u(dt)
	goto bY
hI:
	if ds&255 == 0 {
		iz = aS
		fy = tA
		goto bY
	}
	MF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = MF
	MG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = MG
	zD = Fn2518(m, b+2648)
	a = m.M
	iy = *(*int32)(unsafe.Add(a, uint32(c)))
	if zD != 0 {
		du = iy
		goto hJ
	}
	dt = iy
	goto bX
bZ:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = d
	iD = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = base.F64_convert_i32_u(iD)
	pp = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = pp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = pp
	iE = f + iD
	TA = *(*float64)(unsafe.Add(a, uint32(iE)+uint32(_consts[246])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = TA
	pq = int64(*(*uint8)(unsafe.Add(a, uint32(iE)+uint32(_consts[245]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = pq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = pq
	M7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = M7
	goto s
bU:
	MO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = MO
	MP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = MP
	Fn1730(m, b+6536, b+2600)
	a = m.M
	zG = m.ExcPending
	if zG != 0 {
		goto a
	}
	MQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[474])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = MQ
	MR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[475])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = MR
	zH = Fn2624(m, b+2584, 30872, 5)
	a = m.M
	if zH == 0 {
		goto w
	}
	MS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = MS
	MT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = MT
	Fn2643(m, b+9968, b+2568, 68448, 1170584)
	a = m.M
	zI = m.ExcPending
	if zI != 0 {
		goto a
	}
	ph = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = ph
	pi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = pi
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = pi
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = ph
	zJ = Fn2624(m, b+2552, 94304, 8)
	a = m.M
	if zJ != 0 {
		goto bZ
	}
	MU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = MU
	MV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = MV
	Fn2643(m, b+9968, b+2536, 68448, 1170656)
	a = m.M
	zK = m.ExcPending
	if zK != 0 {
		goto a
	}
	pj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = pj
	pk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = pk
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = pk
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = pj
	zL = Fn2624(m, b+2520, 94152, 5)
	a = m.M
	if zL != 0 {
		goto bZ
	}
	goto w
hF:
	if cs == 0 {
		goto w
	}
	MM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = MM
	MN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = MN
	zF = Fn2518(m, b+2616)
	a = m.M
	if zF == 0 {
		goto w
	}
	goto bU
bV:
	MZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = MZ
	M0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = M0
	Fn2643(m, b+9968, b+2488, 87872, 1170728)
	a = m.M
	zN = m.ExcPending
	if zN != 0 {
		goto a
	}
	pl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = pl
	pm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = pm
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = pm
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = pl
	Fn755(m, b+7712, b+2472)
	a = m.M
	zO = m.ExcPending
	if zO != 0 {
		goto a
	}
	goto aj
hG:
	if eX == 0 {
		goto aj
	}
	MX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = MX
	MY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = MY
	zM = Fn2518(m, b+2504)
	a = m.M
	if zM == 0 {
		goto aj
	}
	goto bV
bW:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = d
	iB = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = base.F64_convert_i32_u(iB)
	pn = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = pn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = pn
	iC = f + iB
	Tz = *(*float64)(unsafe.Add(a, uint32(iC)+uint32(_consts[208])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = Tz
	po = int64(*(*uint8)(unsafe.Add(a, uint32(iC)+uint32(_consts[207]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = po
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = po
	M4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = M4
	goto ak
hH:
	if eY == 0 {
		goto ak
	}
	M2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = M2
	M3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = M3
	zP = Fn2518(m, b+2456)
	a = m.M
	if zP == 0 {
		goto ak
	}
	goto bW
aQ:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 37
	ps = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = ps
	pt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = pt
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = d
	pu = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	TB = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = TB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = pu
	ct = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[476]))) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[477]))) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = pt
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = ps
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = pu
	Na = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = Na
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = ct
	Nb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = Nb
	Nc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = Nc
	Fn1720(m, b+9968, b+2424, b+2408, b+2392, b+2376)
	a = m.M
	zR = m.ExcPending
	if zR != 0 {
		goto a
	}
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = eZ
	Nd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = Nd
	if 1 < uint64(eZ+-1) {
		goto hK
	}
	tK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	tL = float64(0)
	if base.F64_gt(tK, tL)|base.F64_lt(tK, tL) != 1 {
		goto j
	}
hL:
	pv = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = pv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = pv
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = d
	pw = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	TC = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = TC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = pw
	zT = *(*int32)(unsafe.Add(a, uint32(c)))
	Ng = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = Ng
	Nh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = Nh
	Ni = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = Ni
	Nj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = Nj
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = pw
	Nk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = Nk
	Nl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = Nl
	Nm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = Nm
	Fn508(m, b+9968, zT, b+2344, b+2328, b+2312, b+2296)
	a = m.M
	zU = m.ExcPending
	if zU != 0 {
		goto a
	}
	goto t
dg:
	if pr == 0 {
		goto j
	}
	M8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = M8
	M9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = M9
	zQ = Fn2518(m, b+2440)
	a = m.M
	if zQ == 0 {
		goto j
	}
	goto aQ
hK:
	if eZ == 0 {
		goto j
	}
	Ne = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = Ne
	Nf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = Nf
	zS = Fn2518(m, b+2360)
	a = m.M
	if zS == 0 {
		goto j
	}
	goto hL
aR:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = 37
	px = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = px
	py = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = py
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = d
	pz = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	TD = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = TD
	cu = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[478]))) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[479]))) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = pz
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = py
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = px
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = pz
	Nq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = Nq
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = cu
	Nr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = Nr
	Ns = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = Ns
	Nt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = Nt
	Nu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = Nu
	Fn2470(m, b+9968, b+2264, b+2248, b+2232, b+2216, b+2200)
	a = m.M
	zW = m.ExcPending
	if zW != 0 {
		goto a
	}
	goto t
dh:
	if e0 == 0 {
		goto t
	}
	No = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = No
	Np = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = Np
	zV = Fn2518(m, b+2280)
	a = m.M
	if zV == 0 {
		goto t
	}
	goto aR
aS:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = d
	Nx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = Nx
	Ny = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = Ny
	Fn745(m, b+9968, b, b+2168)
	a = m.M
	zY = m.ExcPending
	if zY != 0 {
		goto a
	}
	Nz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = Nz
	NA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = NA
	goto dj
di:
	if pA == 0 {
		goto aT
	}
	Nv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = Nv
	Nw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = Nw
	zX = Fn2518(m, b+2184)
	a = m.M
	if zX == 0 {
		goto aT
	}
	goto aS
o:
	p7 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = p7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = p7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = d
	p8 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	TH = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = TH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = p8
	AZ = *(*int32)(unsafe.Add(a, uint32(c)))
	Om = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = Om
	On = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = On
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = p8
	Oo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = Oo
	Op = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = Op
	Oq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204])))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = Oq
	Fn148(m, b+9968, AZ, b+1928, b+1912, b+1896)
	a = m.M
	A0 = m.ExcPending
	if A0 != 0 {
		goto a
	}
	goto c
hM:
	if dv&255 == 0 {
		goto o
	}
	Ok = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = Ok
	Ol = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = Ol
	AY = Fn2518(m, b+2072)
	a = m.M
	if AY != 0 {
		goto c
	}
	goto o
al:
	AU = *(*int32)(unsafe.Add(a, uint32(c)))
	ja = f + AU
	AV = 2
	*(*uint8)(unsafe.Add(a, uint32(ja)+1488)) = uint8(AV)
	*(*int64)(unsafe.Add(a, uint32(ja)+1480)) = 0
	p5 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = p5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = p5
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = d
	p6 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	TG = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = TG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = p6
	AW = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = p6
	Of = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = Of
	Og = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = Og
	Oh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = Oh
	Oi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204])))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = Oi
	Oj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = Oj
	Fn148(m, b+9968, AW, b+1816, b+1800, b+1784)
	a = m.M
	AX = m.ExcPending
	if AX != 0 {
		goto a
	}
	goto c
hN:
	p3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[480]))) = p3
	Od = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = Od
	Oe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = Oe
	p4 = 4680916218314489856
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[481]))) = p4
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = p4
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = p3
	AT = Fn2625(m, b+1848, b+1832)
	a = m.M
	if AT == 0 {
		goto c
	}
	goto al
hO:
	pT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[482]))) = pT
	NZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = NZ
	N0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = N0
	pU = 4680914019291234304
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[483]))) = pU
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = pU
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = pT
	AA = Fn2625(m, b+1768, b+1752)
	a = m.M
	if AA == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = d
	AB = *(*int32)(unsafe.Add(a, uint32(c)))
	N1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = N1
	N2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = N2
	Fn765(m, b+9968, AB, b+1736)
	a = m.M
	AC = m.ExcPending
	if AC != 0 {
		goto a
	}
	pV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	if 1 < uint64(pV+-1) {
		goto hP
	}
	tS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	tT = float64(0)
	if base.F64_gt(tS, tT)|base.F64_lt(tS, tT) != 1 {
		goto am
	}
b0:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = d
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = base.F64_convert_i32_u(az)
	iY = f + az
	TE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	*(*float64)(unsafe.Add(a, uint32(iY)+1496)) = TE
	pY = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = pY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = pY
	pZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	*(*uint8)(unsafe.Add(a, uint32(iY)+1504)) = uint8(pZ)
	if uint32(base.I32_wrap_i64(pZ)) < 3 {
		goto an
	}
	AG = 0
	iZ = *(*int32)(unsafe.Add(a, _consts[21]))
	if iZ == AG {
		goto an
	}
	if uint32(az) < uint32(iZ) {
		goto hQ
	}
	AH = *(*int32)(unsafe.Add(a, _consts[22]))
	i0 = int32(uint32(az) >> 5)
	i1 = AH + i0&134217472 + i0&224
	N7 = *(*int64)(unsafe.Add(a, uint32(i1)))
	N8 = *(*int64)(unsafe.Add(a, uint32(i1)+16))
	if N7&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(az)>>4)))%64))&(N8^-1) == 0 {
		goto an
	}
hQ:
	AI = *(*int32)(unsafe.Add(a, _consts[23]))
	AJ = 1
	*(*uint8)(unsafe.Add(a, uint32(AI+int32(uint32(az)>>9)))) = uint8(AJ)
an:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = d
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = base.F64_convert_i32_u(aA)
	i2 = f + aA
	TF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*float64)(unsafe.Add(a, uint32(i2)+1544)) = TF
	p0 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = p0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = p0
	p1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*uint8)(unsafe.Add(a, uint32(i2)+1552)) = uint8(p1)
	if uint32(base.I32_wrap_i64(p1)) < 3 {
		goto ao
	}
	AK = 0
	i3 = *(*int32)(unsafe.Add(a, _consts[21]))
	if i3 == AK {
		goto ao
	}
	if uint32(aA) < uint32(i3) {
		goto hR
	}
	AL = *(*int32)(unsafe.Add(a, _consts[22]))
	i4 = int32(uint32(aA) >> 5)
	i5 = AL + i4&134217472 + i4&224
	N9 = *(*int64)(unsafe.Add(a, uint32(i5)))
	Oa = *(*int64)(unsafe.Add(a, uint32(i5)+16))
	if N9&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(aA)>>4)))%64))&(Oa^-1) == 0 {
		goto ao
	}
hR:
	AM = *(*int32)(unsafe.Add(a, _consts[23]))
	AN = 1
	*(*uint8)(unsafe.Add(a, uint32(AM+int32(uint32(aA)>>9)))) = uint8(AN)
ao:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = d
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = base.F64_convert_i32_u(aB)
	i6 = f + aB
	*(*int64)(unsafe.Add(a, uint32(i6)+1512)) = 0
	p2 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = p2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = p2
	AO = 7
	*(*uint8)(unsafe.Add(a, uint32(i6)+1520)) = uint8(AO)
	AP = 0
	i7 = *(*int32)(unsafe.Add(a, _consts[21]))
	if i7 == AP {
		goto b1
	}
	if uint32(aB) < uint32(i7) {
		goto hS
	}
	AQ = *(*int32)(unsafe.Add(a, _consts[22]))
	i8 = int32(uint32(aB) >> 5)
	i9 = AQ + i8&134217472 + i8&224
	Ob = *(*int64)(unsafe.Add(a, uint32(i9)))
	Oc = *(*int64)(unsafe.Add(a, uint32(i9)+16))
	if Ob&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(aB)>>4)))%64))&(Oc^-1) == 0 {
		goto b1
	}
hS:
	AR = *(*int32)(unsafe.Add(a, _consts[23]))
	AS = 1
	*(*uint8)(unsafe.Add(a, uint32(AR+int32(uint32(aB)>>9)))) = uint8(AS)
b1:
	goto c
dk:
	if af != 195 {
		goto hT
	}
	Ax = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	iX = Ax
hU:
	if iX != 107 {
		goto c
	}
	pR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[484]))) = pR
	NX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = NX
	NY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = NY
	pS = 4680564374593601536
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[485]))) = pS
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = pS
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = pR
	Az = Fn2625(m, b+2136, b+2120)
	a = m.M
	if Az != 0 {
		goto o
	}
	goto c
dp:
	if af != 195 {
		goto hV
	}
	Au = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	iU = Au
hW:
	if iU != 115 {
		goto c
	}
	pO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[486]))) = pO
	NV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = NV
	NW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = NW
	pP = 4680936559279603712
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[487]))) = pP
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = pP
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = pO
	Aw = Fn2625(m, b+2104, b+2088)
	a = m.M
	if Aw == 0 {
		goto c
	}
	pQ = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = pQ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = pQ
	iV = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = base.F64_convert_i32_u(iV)
	iW = f + iV
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(iW)+uint32(_consts[243]))))
	fA = *(*float64)(unsafe.Add(a, uint32(iW)+uint32(_consts[244])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = fA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = base.I64_extend_i32_u(dv) & 255
	if 1 < uint32((dv+-1)&255) {
		goto hM
	}
	tR = float64(0)
	if base.F64_gt(fA, tR)|base.F64_lt(fA, tR) != 1 {
		goto o
	}
	goto c
do:
	if af != 195 {
		goto hX
	}
	Ar = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	iT = Ar
hY:
	if iT != 99 {
		goto c
	}
	pM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[488]))) = pM
	NT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = NT
	NU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = NU
	pN = 4680893128570306560
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[489]))) = pN
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = pN
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = pM
	At = Fn2625(m, b+2056, b+2040)
	a = m.M
	if At != 0 {
		goto al
	}
	goto c
dn:
	if af != 195 {
		goto hZ
	}
	An = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	iQ = An
h0:
	if iQ != 109 {
		goto c
	}
	pJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[490]))) = pJ
	NR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = NR
	NS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = NS
	pK = 4680918417337745408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[491]))) = pK
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = pK
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = pJ
	Ap = Fn2625(m, b+2024, b+2008)
	a = m.M
	if Ap == 0 {
		goto c
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = d
	iR = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = base.F64_convert_i32_u(iR)
	iS = f + iR
	*(*int64)(unsafe.Add(a, uint32(iS)+1480)) = 4607182418800017408
	pL = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = pL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = pL
	Aq = 2
	*(*uint8)(unsafe.Add(a, uint32(iS)+1488)) = uint8(Aq)
	goto c
dm:
	if af != 195 {
		goto h1
	}
	z5 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	iG = z5
h2:
	if iG != 102 {
		goto c
	}
	pH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[492]))) = pH
	NJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = NJ
	NK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = NK
	pI = 4680906322709839872
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[493]))) = pI
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = pI
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = pH
	z7 = Fn2625(m, b+1992, b+1976)
	a = m.M
	if z7 == 0 {
		goto c
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = d
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	fz = base.F64_convert_i32_u(t)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = fz
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = fz
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = fz
	ay = f + t
	*(*int64)(unsafe.Add(a, uint32(ay)+1496)) = 0
	aK = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = aK
	z8 = 7
	*(*uint8)(unsafe.Add(a, uint32(ay)+1504)) = uint8(z8)
	z9 = 0
	iH = *(*int32)(unsafe.Add(a, _consts[21]))
	if iH == z9 {
		goto b2
	}
	if uint32(t) < uint32(iH) {
		goto h3
	}
	Aa = *(*int32)(unsafe.Add(a, _consts[22]))
	iI = int32(uint32(t) >> 5)
	iJ = Aa + iI&134217472 + iI&224
	NL = *(*int64)(unsafe.Add(a, uint32(iJ)))
	NM = *(*int64)(unsafe.Add(a, uint32(iJ)+16))
	if NL&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(t)>>4)))%64))&(NM^-1) == 0 {
		goto b2
	}
h3:
	Ab = *(*int32)(unsafe.Add(a, _consts[23]))
	Ac = 1
	*(*uint8)(unsafe.Add(a, uint32(Ab+int32(uint32(t)>>9)))) = uint8(Ac)
b2:
	Ad = 7
	*(*uint8)(unsafe.Add(a, uint32(ay)+1552)) = uint8(Ad)
	*(*int64)(unsafe.Add(a, uint32(ay)+1544)) = 0
	Ae = 0
	iK = *(*int32)(unsafe.Add(a, _consts[21]))
	if iK == Ae {
		goto b3
	}
	if uint32(t) < uint32(iK) {
		goto h4
	}
	Af = *(*int32)(unsafe.Add(a, _consts[22]))
	iL = int32(uint32(t) >> 5)
	iM = Af + iL&134217472 + iL&224
	NN = *(*int64)(unsafe.Add(a, uint32(iM)))
	NO = *(*int64)(unsafe.Add(a, uint32(iM)+16))
	if NN&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(t)>>4)))%64))&(NO^-1) == 0 {
		goto b3
	}
h4:
	Ag = *(*int32)(unsafe.Add(a, _consts[23]))
	Ah = 1
	*(*uint8)(unsafe.Add(a, uint32(Ag+int32(uint32(t)>>9)))) = uint8(Ah)
b3:
	Ai = 7
	*(*uint8)(unsafe.Add(a, uint32(ay)+1520)) = uint8(Ai)
	*(*int64)(unsafe.Add(a, uint32(ay)+1512)) = 0
	Aj = 0
	iN = *(*int32)(unsafe.Add(a, _consts[21]))
	if iN == Aj {
		goto b4
	}
	if uint32(t) < uint32(iN) {
		goto h5
	}
	Ak = *(*int32)(unsafe.Add(a, _consts[22]))
	iO = int32(uint32(t) >> 5)
	iP = Ak + iO&134217472 + iO&224
	NP = *(*int64)(unsafe.Add(a, uint32(iP)))
	NQ = *(*int64)(unsafe.Add(a, uint32(iP)+16))
	if NP&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(t)>>4)))%64))&(NQ^-1) == 0 {
		goto b4
	}
h5:
	Al = *(*int32)(unsafe.Add(a, _consts[23]))
	Am = 1
	*(*uint8)(unsafe.Add(a, uint32(Al+int32(uint32(t)>>9)))) = uint8(Am)
b4:
	goto c
dl:
	if af != 195 {
		goto h6
	}
	z1 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	iF = z1
h7:
	switch iF&65535 + -100 {
	case 0:
		goto h8
	default:
		goto c
	case 2:
		goto hO
	case 7:
		goto h9
	case 9:
		goto hN
	}
h6:
	z2 = int32(*(*uint16)(unsafe.Add(a, uint32(u)+4)))
	iF = z2
	goto h7
h9:
	pF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[494]))) = pF
	NH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = NH
	NI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = NI
	pG = 4680563275081973760
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[495]))) = pG
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = pG
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = pF
	z4 = Fn2625(m, b+1960, b+1944)
	a = m.M
	if z4 != 0 {
		goto o
	}
	goto c
h8:
	pD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[496]))) = pD
	NF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = NF
	NG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = NG
	pE = 4680912919779606528
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[497]))) = pE
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = pE
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = pD
	z3 = Fn2625(m, b+1880, b+1864)
	a = m.M
	if z3 != 0 {
		goto al
	}
	goto c
h1:
	z6 = int32(*(*uint16)(unsafe.Add(a, uint32(u)+4)))
	iG = z6
	goto h2
hZ:
	Ao = int32(*(*uint16)(unsafe.Add(a, uint32(u)+4)))
	iQ = Ao
	goto h0
hX:
	As = int32(*(*uint16)(unsafe.Add(a, uint32(u)+4)))
	iT = As
	goto hY
hV:
	Av = int32(*(*uint16)(unsafe.Add(a, uint32(u)+4)))
	iU = Av
	goto hW
hT:
	Ay = int32(*(*uint16)(unsafe.Add(a, uint32(u)+4)))
	iX = Ay
	goto hU
am:
	N5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = N5
	N6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = N6
	Fn2643(m, b+9968, b+1704, 93144, 1170800)
	a = m.M
	AE = m.ExcPending
	if AE != 0 {
		goto a
	}
	pW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = pW
	pX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = pX
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = pX
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = pW
	AF = Fn2624(m, b+1688, 2608, 4)
	a = m.M
	if AF == 0 {
		goto c
	}
	goto b0
hP:
	if pV == 0 {
		goto am
	}
	N3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = N3
	N4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = N4
	AD = Fn2518(m, b+1720)
	a = m.M
	if AD != 0 {
		goto b0
	}
	goto am
b5:
	qa = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = qa
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = qa
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = tW
	je = f + jd
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(je)+1312)))
	fC = *(*float64)(unsafe.Add(a, uint32(je)+1304))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = fC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = base.I64_extend_i32_u(dy) & 255
	if 1 < uint32((dy+-1)&255) {
		goto ia
	}
	tX = float64(0)
	if base.F64_gt(fC, tX)|base.F64_lt(fC, tX) == 1 {
		goto b6
	}
b7:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = 37
	TK = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[498]))) = TK
	qg = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499]))) = qg
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = qg
	OB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[498])))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = OB
	jf = Fn2624(m, b+1544, 84792, 7)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = base.F64_convert_i32_s(jf)
	if jf == 0 {
		goto ib
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = d
	qh = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	TL = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = TL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = qh
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = qh
	OC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = OC
	Fn2643(m, b+9968, b+1528, 84760, 1173536)
	a = m.M
	A6 = m.ExcPending
	if A6 != 0 {
		goto a
	}
	OD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = OD
	qi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = qi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = 2
	TM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = base.F64_convert_i32_u(base.B2i32(qi == 1) & base.F64_eq(TM, float64(229)))
ib:
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e2
	OE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = OE
	if 1 < uint64(e2+-1) {
		goto ic
	}
	t0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	t1 = float64(0)
	if base.F64_gt(t0, t1)|base.F64_lt(t0, t1) == 1 {
		goto b8
	}
ap:
	OH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = OH
	OI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = OI
	goto k
aU:
	jc = *(*int32)(unsafe.Add(a, uint32(c)))
	jd = jc
	tW = base.F64_convert_i32_u(jc)
	goto b5
dq:
	if dx&255 == 0 {
		jd = dw
		tW = tU
		goto b5
	}
	Or = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = Or
	Os = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = Os
	A1 = Fn2518(m, b+1672)
	a = m.M
	if A1 != 0 {
		goto dr
	}
	goto aU
b6:
	e1 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = e1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = e1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = d
	qb = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = e1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = qb
	TI = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = TI
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = d
	qc = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	TJ = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = TJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = qc
	A3 = *(*int32)(unsafe.Add(a, uint32(c)))
	Ov = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = Ov
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = qb
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = qc
	Ow = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = Ow
	Fn761(m, b+7504, A3, b+1592, b+1576)
	a = m.M
	A4 = m.ExcPending
	if A4 != 0 {
		goto a
	}
	qd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	if 1 < uint64(qd+-1) {
		goto id
	}
	tY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	tZ = float64(0)
	if base.F64_gt(tY, tZ)|base.F64_lt(tY, tZ) == 1 {
		goto b9
	}
aq:
	Oz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = Oz
	OA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = OA
	goto k
ia:
	if dy&255 == 0 {
		goto b7
	}
	Ot = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = Ot
	Ou = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = Ou
	A2 = Fn2518(m, b+1608)
	a = m.M
	if A2 == 0 {
		goto b7
	}
	goto b6
b9:
	qe = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = qe
	qf = 4681313691767930880
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = qf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = qf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = qe
	goto aq
id:
	if qd == 0 {
		goto aq
	}
	Ox = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = Ox
	Oy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = Oy
	A5 = Fn2518(m, b+1560)
	a = m.M
	if A5 == 0 {
		goto aq
	}
	goto b9
b8:
	qj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = qj
	qk = 4681312042500489216
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = qk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = qk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = qj
	goto ap
ic:
	if e2 == 0 {
		goto ap
	}
	OF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = OF
	OG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = OG
	A7 = Fn2518(m, b+1512)
	a = m.M
	if A7 == 0 {
		goto ap
	}
	goto b8
du:
	qm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = qm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = qm
	goto k
dt:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = 4681313691767930880
	goto k
ds:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = 4681312042500489216
	goto k
ie:
	Fn2532(m, 42, 67560)
	a = m.M
	Dh = m.ExcPending
	if Dh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	qn = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = qn
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = qn
	jg = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = base.F64_convert_i32_u(jg)
	jh = f + jg
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(jh)+1344)))
	TO = *(*float64)(unsafe.Add(a, uint32(jh)+1336))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = TO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = base.I64_extend_i32_u(dz) & 255
	if 1 < uint32((dz+-1)&255) {
		goto ig
	}
	t4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	t5 = float64(0)
	if base.F64_gt(t4, t5)|base.F64_lt(t4, t5) == 1 {
		goto ca
	}
ar:
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = e4
	OU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = OU
	if 1 < uint64(e4+-1) {
		goto ih
	}
	t7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	t8 = float64(0)
	if base.F64_gt(t7, t8)|base.F64_lt(t7, t8) == 1 {
		goto cb
	}
as:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = d
	Bx = *(*int32)(unsafe.Add(a, uint32(c)))
	Pn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = Pn
	Po = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = Po
	Pp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = Pp
	Pq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = Pq
	Fn773(m, b+7472, Bx, b+1288, b+1272)
	a = m.M
	By = m.ExcPending
	if By != 0 {
		goto a
	}
	Bz = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	if Bz != 72 {
		goto ii
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = 1
	TW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	BA = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(TW))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = base.F64_convert_i32_u(BA)
ij:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = 0
	qC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = qC
	Pv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	if Pv != qC {
		goto ik
	}
	TX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = 2
	uc = float64(0)
	jy = base.F64_gt(TX, uc)
	if jy != 0 {
		goto il
	}
	ud = uc
im:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = ud
	if jy != 0 {
		goto cc
	}
	goto l
dv:
	if e3 == 0 {
		goto l
	}
	OP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = OP
	OQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = OQ
	Bb = Fn2518(m, b+1496)
	a = m.M
	if Bb == 0 {
		goto l
	}
	goto aV
ca:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = d
	qo = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	TP = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = TP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = qo
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = qo
	OT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = OT
	Fn2643(m, b+9968, b+1464, 84864, 1173608)
	a = m.M
	Bd = m.ExcPending
	if Bd != 0 {
		goto a
	}
	qp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = qp
	qq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = qq
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = qq
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = qp
	Be = Fn2624(m, b+1448, 95760, 2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = 2
	if Be != 0 {
		goto in
	}
	t6 = float64(1)
io:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = t6
	goto ar
ig:
	if dz&255 == 0 {
		goto ar
	}
	OR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = OR
	OS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = OS
	Bc = Fn2518(m, b+1480)
	a = m.M
	if Bc == 0 {
		goto ar
	}
	goto ca
in:
	t6 = float64(0)
	goto io
cb:
	qr = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = qr
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = qr
	ji = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = base.F64_convert_i32_u(ji)
	jj = f + ji
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(jj)+1312)))
	fD = *(*float64)(unsafe.Add(a, uint32(jj)+1304))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = fD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = base.I64_extend_i32_u(dA) & 255
	if 1 < uint32((dA+-1)&255) {
		goto ip
	}
	t9 = float64(0)
	if base.F64_gt(fD, t9)|base.F64_lt(fD, t9) != 1 {
		goto at
	}
cd:
	O1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = O1
	O2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = O2
	jk = Fn2624(m, b+1320, 95712, 16)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = base.F64_convert_i32_s(jk)
	if jk == 0 {
		goto iq
	}
	qs = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = qs
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = qs
	jl = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = base.F64_convert_i32_u(jl)
	jm = f + jl
	O3 = int64(*(*uint8)(unsafe.Add(a, uint32(jm)+1312)))
	TQ = *(*float64)(unsafe.Add(a, uint32(jm)+1304))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = TQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = O3
iq:
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = e5
	O4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = O4
	if 1 < uint64(e5+-1) {
		goto ir
	}
	ua = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	ub = float64(0)
	if base.F64_gt(ua, ub)|base.F64_lt(ua, ub) == 1 {
		goto ce
	}
au:
	O9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = O9
	Pa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = Pa
is:
	Pl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = Pl
	Pm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = Pm
	goto as
ih:
	if e4 == 0 {
		goto as
	}
	OV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = OV
	OW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = OW
	Bf = Fn2518(m, b+1432)
	a = m.M
	if Bf == 0 {
		goto as
	}
	goto cb
it:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = d
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = base.F64_convert_i32_u(aC)
	jn = f + aC
	TR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[203])))
	*(*float64)(unsafe.Add(a, uint32(jn)+1080)) = TR
	qt = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = qt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = qt
	qu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204])))
	*(*uint8)(unsafe.Add(a, uint32(jn)+1088)) = uint8(qu)
	if uint32(base.I32_wrap_i64(qu)) < 3 {
		goto av
	}
	Bl = 0
	jo = *(*int32)(unsafe.Add(a, _consts[21]))
	if jo == Bl {
		goto av
	}
	if uint32(aC) < uint32(jo) {
		goto iu
	}
	Bm = *(*int32)(unsafe.Add(a, _consts[22]))
	jp = int32(uint32(aC) >> 5)
	jq = Bm + jp&134217472 + jp&224
	Pb = *(*int64)(unsafe.Add(a, uint32(jq)))
	Pc = *(*int64)(unsafe.Add(a, uint32(jq)+16))
	if Pb&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(aC)>>4)))%64))&(Pc^-1) == 0 {
		goto av
	}
iu:
	Bn = *(*int32)(unsafe.Add(a, _consts[23]))
	Bo = 1
	*(*uint8)(unsafe.Add(a, uint32(Bn+int32(uint32(aC)>>9)))) = uint8(Bo)
av:
	e6 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = e6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = e6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = e6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = d
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = base.F64_convert_i32_u(aD)
	bL = f + aD
	TS = *(*float64)(unsafe.Add(a, uint32(bL)+1080))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[500]))) = TS
	qv = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[501]))) = qv
	qw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = qw
	qx = int64(*(*uint8)(unsafe.Add(a, uint32(bL)+1088)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = qx
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = qx
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = qv
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = qw
	Pd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[500])))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = Pd
	Fn1121(m, b+9968, b+1384, b+1368)
	a = m.M
	Bp = m.ExcPending
	if Bp != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = d
	TT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	jr = *(*int32)(unsafe.Add(a, uint32(c)))
	js = f + jr
	Pe = int64(*(*uint8)(unsafe.Add(a, uint32(js)+1088)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = Pe
	TU = *(*float64)(unsafe.Add(a, uint32(js)+1080))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = TU
	if base.F64_eq(TT, float64(0)) != 0 {
		goto iv
	}
	Pf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = Pf
	Pg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = Pg
	Fn2643(m, b+9968, b+1336, 4392, 1173824)
	a = m.M
	Bq = m.ExcPending
	if Bq != 0 {
		goto a
	}
iw:
	qy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	TV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = base.F64_convert_i32_u(jr)
	*(*float64)(unsafe.Add(a, uint32(bL)+1064)) = TV
	qz = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = qz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = qz
	*(*uint8)(unsafe.Add(a, uint32(bL)+1072)) = uint8(qy)
	if uint32(base.I32_wrap_i64(qy)) < 3 {
		goto aw
	}
	Bs = 0
	jt = *(*int32)(unsafe.Add(a, _consts[21]))
	if jt == Bs {
		goto aw
	}
	if uint32(aD) < uint32(jt) {
		goto ix
	}
	Bt = *(*int32)(unsafe.Add(a, _consts[22]))
	ju = int32(uint32(aD) >> 5)
	jv = Bt + ju&134217472 + ju&224
	Pj = *(*int64)(unsafe.Add(a, uint32(jv)))
	Pk = *(*int64)(unsafe.Add(a, uint32(jv)+16))
	if Pj&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(aD)>>4)))%64))&(Pk^-1) == 0 {
		goto aw
	}
ix:
	Bu = *(*int32)(unsafe.Add(a, _consts[23]))
	Bv = 1
	*(*uint8)(unsafe.Add(a, uint32(Bu+int32(uint32(aD)>>9)))) = uint8(Bv)
aw:
	qA = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = qA
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = qA
	jw = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = base.F64_convert_i32_u(jw)
	jx = f + jw
	Bw = 2
	*(*uint8)(unsafe.Add(a, uint32(jx)+1312)) = uint8(Bw)
	qB = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(jx)+1304)) = qB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = qB
	goto is
at:
	OZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = OZ
	O0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = O0
	Bh = Fn2624(m, b+1400, 95688, 18)
	a = m.M
	if Bh != 0 {
		goto it
	}
	goto cd
ip:
	if dA&255 == 0 {
		goto at
	}
	OX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = OX
	OY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = OY
	Bg = Fn2518(m, b+1416)
	a = m.M
	if Bg != 0 {
		goto cd
	}
	goto at
ce:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = d
	Bj = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn274(m, b+7440, Bj)
	a = m.M
	Bk = m.ExcPending
	if Bk != 0 {
		goto a
	}
	O7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = O7
	O8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = O8
	goto au
ir:
	if e5 == 0 {
		goto au
	}
	O5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = O5
	O6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = O6
	Bi = Fn2518(m, b+1304)
	a = m.M
	if Bi == 0 {
		goto au
	}
	goto ce
iv:
	Ph = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = Ph
	Pi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = Pi
	Fn2643(m, b+9968, b+1352, 92872, 1173896)
	a = m.M
	Br = m.ExcPending
	if Br != 0 {
		goto a
	}
	goto iw
ii:
	Pr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = Pr
	Ps = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = Ps
	Fn1721(m, b+9968, b+1256)
	a = m.M
	BB = m.ExcPending
	if BB != 0 {
		goto a
	}
	Pt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = Pt
	Pu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = Pu
	goto ij
cc:
	e7 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = e7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = e7
	jA = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = base.F64_convert_i32_u(jA)
	jB = f + jA
	qD = int64(*(*uint8)(unsafe.Add(a, uint32(jB)+uint32(_consts[241]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = qD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = e7
	TY = *(*float64)(unsafe.Add(a, uint32(jB)+uint32(_consts[242])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = TY
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = d
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	A = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = A
	qE = base.I64_extend_i32_u(jC)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = qE
	J = *(*float64)(unsafe.Add(a, uint32(c)+24))
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = qD
	PA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = PA
	dB = b + 1208
	BD = m.G0
	q = BD - 48
	m.G0 = q
	jE = *(*int32)(unsafe.Add(a, uint32(dB)+8))
	if jE == 6 {
		goto iy
	}
	if jE != 33 {
		goto iz
	}
	BE = 0
	jF = *(*int32)(unsafe.Add(a, _consts[20]))
	TZ = *(*float64)(unsafe.Add(a, uint32(dB)))
	dC = jF + base.I32_trunc_sat_f64_u(TZ)
	BF = *(*int32)(unsafe.Add(a, uint32(dC)))
	if BF == BE {
		goto iA
	}
	BG = *(*int32)(unsafe.Add(a, uint32(dC)+8))
	if BG != 0 {
		goto iB
	}
iA:
	qF = 0
	*(*int64)(unsafe.Add(a, uint32(q)+40)) = qF
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = qF
x:
	qH = *(*int64)(unsafe.Add(a, uint32(q)+40))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = qH
	qI = *(*int64)(unsafe.Add(a, uint32(q)+32))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = qI
	*(*int64)(unsafe.Add(a, uint32(q))) = qI
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = qH
	Fn1252(m, b+6280, q)
	a = m.M
cf:
	m.G0 = q + 48
	qJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[504])))
	if 1 < uint64(qJ+-1) {
		goto iC
	}
	uf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[505])))
	ug = float64(0)
	if base.F64_gt(uf, ug)|base.F64_lt(uf, ug) == 1 {
		goto cg
	}
	goto U
ik:
	Pw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = Pw
	Px = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = Px
	Py = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = Py
	Pz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = Pz
	jz = Fn2637(m, b+1240, b+1224)
	a = m.M
	BC = m.ExcPending
	if BC != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = 2
	if jz == -1 {
		goto iD
	}
	ue = float64(0)
iE:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = ue
	if jz != -1 {
		goto l
	}
	goto cc
il:
	ud = float64(1)
	goto im
iD:
	ue = float64(1)
	goto iE
iy:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = 2
	BI = *(*int32)(unsafe.Add(a, _consts[20]))
	T0 = *(*float64)(unsafe.Add(a, uint32(dB)))
	BJ = *(*int32)(unsafe.Add(a, uint32(BI+base.I32_trunc_sat_f64_u(T0))))
	BK = int32(*(*uint8)(unsafe.Add(a, uint32(BJ)+uint32(_consts[360]))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = base.F64_convert_i32_u(int32(uint32(BK)>>4) & 1)
	goto cf
iz:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = 0
	goto cf
iB:
	BH = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	aq = *(*int64)(unsafe.Add(a, uint32(jF+BH)))
	if aq == 0 {
		qG = 0
		*(*int64)(unsafe.Add(a, uint32(q)+40)) = qG
		*(*int64)(unsafe.Add(a, uint32(q)+32)) = qG
		goto x
	}
	if !(18444492273895866367 < uint64(aq)) {
		*(*int64)(unsafe.Add(a, uint32(q)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(q)+32)) = aq
		goto x
	}
	if aq&4398046511104 != 0 {
		Fn2513(m, q+32, aq)
		a = m.M
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(q)+40)) = int64(uint64(aq)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(q)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(aq))
	goto x
cg:
	BM = 4
	jG = int32(*(*uint8)(unsafe.Add(a, _consts[361])))
	jH = int32(*(*uint16)(unsafe.Add(a, uint32(jG<<1)+uint32(_consts[27]))))
	dD = jG * 12
	bM = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[28])))
	BN = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[29])))
	if uint32(BN) <= uint32(bM) {
		goto iF
	}
	*(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[28]))) = bM + jH
	BO = *(*int32)(unsafe.Add(a, _consts[30]))
	BP = 7
	*(*uint8)(unsafe.Add(a, uint32(BO+int32(uint32(bM)>>4)))) = uint8(BP)
	bN = bM
iG:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = base.F64_convert_i32_u(bN)
	BR = 0
	BS = *(*int32)(unsafe.Add(a, _consts[20]))
	bO = BS + bN
	*(*uint16)(unsafe.Add(a, uint32(bO)+2)) = uint16(BM)
	*(*uint16)(unsafe.Add(a, uint32(bO))) = uint16(BR)
	*(*int64)(unsafe.Add(a, uint32(bO)+4)) = 65536
	jI = bN + 16
	jJ = 2147483647
	if uint32(jI) < uint32(jJ) {
		goto iH
	}
	jK = jJ
iI:
	*(*int32)(unsafe.Add(a, uint32(bO)+12)) = jK
	PD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = PD
	PE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = PE
	Fn2643(m, b+7344, b+1176, 328, 1173968)
	a = m.M
	BT = m.ExcPending
	if BT != 0 {
		goto a
	}
	PF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = PF
	PG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = PG
	PH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = PH
	PI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = PI
	Fn1179(m, b+9968, b+1160, b+1144)
	a = m.M
	BU = m.ExcPending
	if BU != 0 {
		goto a
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	qK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	qL = qK + -1
	if 3 < uint64(qL) {
		goto ax
	}
	switch base.I32_wrap_i64(qL) {
	default:
	case 1, 2:
		goto ax
	case 3:
		goto iJ
	}
	qM = base.I64_reinterpret_f64(K)
	if 18444492273895866367 < uint64(qM) {
		goto iK
	}
	qN = qM
iL:
	e8 = qN
ch:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = e8
	switch jC + -1 {
	case 0:
		goto iM
	default:
	case 3:
		goto iN
	}
iO:
	e9 = qE<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(A)) | -2251799813685248
ci:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = -2190227162529792
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = e9
	switch jD + -1 {
	case 0:
		goto iP
	default:
	case 3:
		goto iQ
	}
iR:
	fa = base.I64_extend_i32_u(jD)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(J)) | -2251799813685248
cj:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = fa
	L = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[203])))
	qV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204])))
	qW = qV + -1
	if 3 < uint64(qW) {
		goto ay
	}
	switch base.I32_wrap_i64(qW) {
	default:
	case 1, 2:
		goto ay
	case 3:
		goto iS
	}
	qX = base.I64_reinterpret_f64(L)
	if 18444492273895866367 < uint64(qX) {
		goto iT
	}
	qY = qX
iU:
	fb = qY
ck:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = fb
	q0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = q0
	q1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = q1
	PJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = PJ
	PK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = PK
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = q0
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = q1
	Fn1749(m, b+7408, b+1128, b+1112, b+1096, 5, b+6240)
	a = m.M
	B3 = m.ExcPending
	if B3 != 0 {
		goto a
	}
	B4 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	if B4 != 72 {
		goto iV
	}
	T1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	B5 = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(T1))+12))
	if B5 == 0 {
		goto iW
	}
	q2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = q2
	q3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = q3
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = q3
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = q2
	Fn2643(m, b+7296, b+984, 68512, 1174040)
	a = m.M
	B6 = m.ExcPending
	if B6 != 0 {
		goto a
	}
	PL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = PL
	PM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = PM
	PN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = PN
	PO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = PO
	T2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	PP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	B7 = 2
	jX = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	jY = int32(*(*uint16)(unsafe.Add(a, uint32(jX<<1)+uint32(_consts[27]))))
	dI = jX * 12
	bP = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[28])))
	B8 = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[29])))
	if uint32(B8) <= uint32(bP) {
		goto iX
	}
	*(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[28]))) = bP + jY
	B9 = *(*int32)(unsafe.Add(a, _consts[30]))
	Ca = 7
	*(*uint8)(unsafe.Add(a, uint32(B9+int32(uint32(bP)>>4)))) = uint8(Ca)
	bQ = bP
iY:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = base.F64_convert_i32_u(bQ)
	Cc = 0
	Cd = *(*int32)(unsafe.Add(a, _consts[20]))
	bR = Cd + bQ
	*(*uint16)(unsafe.Add(a, uint32(bR)+2)) = uint16(B7)
	*(*uint16)(unsafe.Add(a, uint32(bR))) = uint16(Cc)
	*(*int64)(unsafe.Add(a, uint32(bR)+4)) = 65536
	jZ = bQ + 16
	j0 = 2147483647
	if uint32(jZ) < uint32(j0) {
		goto iZ
	}
	j1 = j0
i0:
	*(*int32)(unsafe.Add(a, uint32(bR)+12)) = j1
	T3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[139])))
	aE = f + base.I32_trunc_sat_f64_u(T3)
	*(*uint8)(unsafe.Add(a, uint32(aE)+16)) = uint8(PP)
	PQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*uint8)(unsafe.Add(a, uint32(aE)+17)) = uint8(PQ)
	*(*float64)(unsafe.Add(a, uint32(aE)+24)) = T2
	T4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*float64)(unsafe.Add(a, uint32(aE)+32)) = T4
	Ce = 2
	*(*uint16)(unsafe.Add(a, uint32(aE))) = uint16(Ce)
	j2 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[511])))
	if j2 != 0 {
		goto i1
	}
	Cf = 0
	Cg = m.G0
	ag = Cg - 32
	m.G0 = ag
	Ch = *(*int32)(unsafe.Add(a, _consts[20]))
	aT = *(*int32)(unsafe.Add(a, uint32(Ch)+uint32(_consts[512])))
	dJ = Fn2603(m, aT, aT)
	a = m.M
	j3 = aT << 3
	if j3 == Cf {
		goto i2
	}
	dK = *(*int32)(unsafe.Add(a, _consts[20]))
	Ci = *(*int32)(unsafe.Add(a, uint32(dK+dJ)+4))
	base.MemoryCopy(m, dK+Ci, dK+95784, j3)
i2:
	if aT < 1 {
		goto i3
	}
	Cj = 0
	Ck = *(*int32)(unsafe.Add(a, _consts[20]))
	dL = 95784
	dM = Cj
	dN = Ck
i4:
	q4 = *(*int64)(unsafe.Add(a, uint32(dN+dL)))
	if q4&-8796093022208 != -1618481116086272 {
		j4 = dN
		goto i5
	}
	Cl = Fn2612(m, base.I32_wrap_i64(q4))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(ag)+16)) = base.F64_convert_i32_u(Cl)
	q5 = 72
	*(*int64)(unsafe.Add(a, uint32(ag)+24)) = q5
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = q5
	PR = *(*int64)(unsafe.Add(a, uint32(ag)+16))
	*(*int64)(unsafe.Add(a, uint32(ag))) = PR
	Fn2609(m, dJ, dM, ag)
	a = m.M
	Cm = *(*int32)(unsafe.Add(a, _consts[20]))
	j4 = Cm
i5:
	j5 = dM + 1
	if aT != j5 {
		dL = dL + 8
		dM = j5
		dN = j4
		goto i4
	}
i3:
	m.G0 = ag + 32
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[513]))) = base.F64_convert_i32_u(dJ)
	q6 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[514]))) = q6
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = q6
	PS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = PS
	PT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = PT
	PU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[513])))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = PU
	Fn1487(m, b+9968, b+968, 1061432, b+952)
	a = m.M
	Cn = m.ExcPending
	if Cn != 0 {
		goto a
	}
i6:
	PV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = PV
	PW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = PW
	PX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = PX
	PY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = PY
	PZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = PZ
	P0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = P0
	Fn1713(m, b+9968, b+936, b+920, b+904)
	a = m.M
	Co = m.ExcPending
	if Co != 0 {
		goto a
	}
i7:
	T8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	Qg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = Qg
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = T8
i8:
	rm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	if 1 < uint64(rm+-1) {
		goto i9
	}
	uh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	ui = float64(0)
	if base.F64_gt(uh, ui)|base.F64_lt(uh, ui) == 1 {
		goto cl
	}
cm:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = d
	rn = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	Ue = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = Ue
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = rn
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = rn
	QD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = QD
	Fn762(m, b+7440, b+760)
	a = m.M
	Db = m.ExcPending
	if Db != 0 {
		goto a
	}
	Dc = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	if Dc == 7 {
		goto ja
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = 4607182418800017408
jb:
	Dd = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	if Dd == 0 {
		goto ie
	}
	QE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = QE
	QF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = QF
	QG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = QG
	QH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = QH
	Fn1562(m, b+9968, b+744, 73896, b+728, 1174400, 1)
	a = m.M
	De = m.ExcPending
	if De != 0 {
		goto a
	}
	rp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = rp
	uj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = uj
	fc = rp
	fF = uj
cn:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = fc
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = fF
	goto l
iC:
	if qJ == 0 {
		goto U
	}
	PB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[504])))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = PB
	PC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[505])))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = PC
	BL = Fn2518(m, b+1192)
	a = m.M
	if BL == 0 {
		goto U
	}
	goto cg
iF:
	BQ = Fn2534(m, jH, 7)
	a = m.M
	bN = BQ
	goto iG
iH:
	jK = jI
	goto iI
ax:
	e8 = qK<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(K)) | -2251799813685248
	goto ch
iJ:
	if base.F64_ge(K, float64(0)) == 0 {
		goto jc
	}
	if base.F64_lt(K, float64(4.294967296e+09)) != 0 {
		goto ax
	}
jc:
	if base.F64_ge(K, float64(2.251799813685248e+15)) == 0 {
		goto co
	}
	if base.F64_lt(K, float64(2.251804108652544e+15)) == 0 {
		goto co
	}
	jN = base.I32_trunc_sat_f64_u(base.F64_add(K, float64(-2.251799813685248e+15)))
jd:
	e8 = base.I64_extend_i32_u(jN) | -2212217395085312
	goto ch
iK:
	qN = 9221120237041090560
	goto iL
co:
	BV = 0
	jL = Fn2512(m, BV, 4)
	a = m.M
	BW = *(*int32)(unsafe.Add(a, _consts[20]))
	dE = jL + BW
	qO = base.I64_trunc_sat_f64_u(base.F64_abs(K))
	*(*int64)(unsafe.Add(a, uint32(dE)+8)) = qO
	*(*int32)(unsafe.Add(a, uint32(dE))) = base.F64_lt(K, float64(0))
	if uint64(qO) < 4294967296 {
		goto je
	}
	jM = 2
jf:
	*(*int32)(unsafe.Add(a, uint32(dE)+4)) = jM
	jN = jL
	goto jd
je:
	jM = 1
	goto jf
iN:
	if base.F64_ge(A, float64(0)) == 0 {
		goto jg
	}
	if base.F64_lt(A, float64(4.294967296e+09)) != 0 {
		goto iO
	}
jg:
	if base.F64_ge(A, float64(2.251799813685248e+15)) == 0 {
		goto cp
	}
	if base.F64_lt(A, float64(2.251804108652544e+15)) == 0 {
		goto cp
	}
	jQ = base.I32_trunc_sat_f64_u(base.F64_add(A, float64(-2.251799813685248e+15)))
jh:
	e9 = base.I64_extend_i32_u(jQ) | -2212217395085312
	goto ci
iM:
	qP = base.I64_reinterpret_f64(A)
	if 18444492273895866367 < uint64(qP) {
		goto ji
	}
	qQ = qP
jj:
	e9 = qQ
	goto ci
ji:
	qQ = 9221120237041090560
	goto jj
cp:
	BX = 0
	jO = Fn2512(m, BX, 4)
	a = m.M
	BY = *(*int32)(unsafe.Add(a, _consts[20]))
	dF = jO + BY
	qR = base.I64_trunc_sat_f64_u(base.F64_abs(A))
	*(*int64)(unsafe.Add(a, uint32(dF)+8)) = qR
	*(*int32)(unsafe.Add(a, uint32(dF))) = base.F64_lt(A, float64(0))
	if uint64(qR) < 4294967296 {
		goto jk
	}
	jP = 2
jl:
	*(*int32)(unsafe.Add(a, uint32(dF)+4)) = jP
	jQ = jO
	goto jh
jk:
	jP = 1
	goto jl
iQ:
	if base.F64_ge(J, float64(0)) == 0 {
		goto jm
	}
	if base.F64_lt(J, float64(4.294967296e+09)) != 0 {
		goto iR
	}
jm:
	if base.F64_ge(J, float64(2.251799813685248e+15)) == 0 {
		goto cq
	}
	if base.F64_lt(J, float64(2.251804108652544e+15)) == 0 {
		goto cq
	}
	jT = base.I32_trunc_sat_f64_u(base.F64_add(J, float64(-2.251799813685248e+15)))
jn:
	fa = base.I64_extend_i32_u(jT) | -2212217395085312
	goto cj
iP:
	qS = base.I64_reinterpret_f64(J)
	if 18444492273895866367 < uint64(qS) {
		goto jo
	}
	qT = qS
jp:
	fa = qT
	goto cj
jo:
	qT = 9221120237041090560
	goto jp
cq:
	BZ = 0
	jR = Fn2512(m, BZ, 4)
	a = m.M
	B0 = *(*int32)(unsafe.Add(a, _consts[20]))
	dG = jR + B0
	qU = base.I64_trunc_sat_f64_u(base.F64_abs(J))
	*(*int64)(unsafe.Add(a, uint32(dG)+8)) = qU
	*(*int32)(unsafe.Add(a, uint32(dG))) = base.F64_lt(J, float64(0))
	if uint64(qU) < 4294967296 {
		goto jq
	}
	jS = 2
jr:
	*(*int32)(unsafe.Add(a, uint32(dG)+4)) = jS
	jT = jR
	goto jn
jq:
	jS = 1
	goto jr
ay:
	fb = qV<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(L)) | -2251799813685248
	goto ck
iS:
	if base.F64_ge(L, float64(0)) == 0 {
		goto js
	}
	if base.F64_lt(L, float64(4.294967296e+09)) != 0 {
		goto ay
	}
js:
	if base.F64_ge(L, float64(2.251799813685248e+15)) == 0 {
		goto cr
	}
	if base.F64_lt(L, float64(2.251804108652544e+15)) == 0 {
		goto cr
	}
	jW = base.I32_trunc_sat_f64_u(base.F64_add(L, float64(-2.251799813685248e+15)))
jt:
	fb = base.I64_extend_i32_u(jW) | -2212217395085312
	goto ck
iT:
	qY = 9221120237041090560
	goto iU
cr:
	B1 = 0
	jU = Fn2512(m, B1, 4)
	a = m.M
	B2 = *(*int32)(unsafe.Add(a, _consts[20]))
	dH = jU + B2
	qZ = base.I64_trunc_sat_f64_u(base.F64_abs(L))
	*(*int64)(unsafe.Add(a, uint32(dH)+8)) = qZ
	*(*int32)(unsafe.Add(a, uint32(dH))) = base.F64_lt(L, float64(0))
	if uint64(qZ) < 4294967296 {
		goto ju
	}
	jV = 2
jv:
	*(*int32)(unsafe.Add(a, uint32(dH)+4)) = jV
	jW = jU
	goto jt
ju:
	jV = 1
	goto jv
iV:
	rh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = rh
	ri = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = ri
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ri
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = rh
	Fn2643(m, b+9968, b+1080, 68512, 1470536)
	a = m.M
	CO = m.ExcPending
	if CO != 0 {
		goto a
	}
	Qh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = Qh
	T9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = T9
	Qi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = Qi
	Qj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = Qj
	Ua = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	Qk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	CP = 2
	kn = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	ko = int32(*(*uint16)(unsafe.Add(a, uint32(kn<<1)+uint32(_consts[27]))))
	dW = kn * 12
	bX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[28])))
	CQ = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[29])))
	if uint32(CQ) <= uint32(bX) {
		goto jw
	}
	*(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[28]))) = bX + ko
	CR = *(*int32)(unsafe.Add(a, _consts[30]))
	CS = 7
	*(*uint8)(unsafe.Add(a, uint32(CR+int32(uint32(bX)>>4)))) = uint8(CS)
	bY = bX
jx:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))) = base.F64_convert_i32_u(bY)
	CU = 0
	CV = *(*int32)(unsafe.Add(a, _consts[20]))
	bZ = CV + bY
	*(*uint16)(unsafe.Add(a, uint32(bZ)+2)) = uint16(CP)
	*(*uint16)(unsafe.Add(a, uint32(bZ))) = uint16(CU)
	*(*int64)(unsafe.Add(a, uint32(bZ)+4)) = 65536
	kp = bY + 16
	kq = 2147483647
	if uint32(kp) < uint32(kq) {
		goto jy
	}
	kr = kq
jz:
	*(*int32)(unsafe.Add(a, uint32(bZ)+12)) = kr
	Ub = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[141])))
	aG = f + base.I32_trunc_sat_f64_u(Ub)
	Uc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[139])))
	*(*float64)(unsafe.Add(a, uint32(aG)+24)) = Uc
	Ql = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	*(*uint8)(unsafe.Add(a, uint32(aG)+16)) = uint8(Ql)
	*(*uint8)(unsafe.Add(a, uint32(aG)+17)) = uint8(Qk)
	*(*float64)(unsafe.Add(a, uint32(aG)+32)) = Ua
	CW = 2
	*(*uint16)(unsafe.Add(a, uint32(aG))) = uint16(CW)
	ks = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[515])))
	if ks != 0 {
		goto jA
	}
	CX = 0
	CY = m.G0
	ai = CY - 32
	m.G0 = ai
	CZ = *(*int32)(unsafe.Add(a, _consts[20]))
	aW = *(*int32)(unsafe.Add(a, uint32(CZ)+uint32(_consts[516])))
	dX = Fn2603(m, aW, aW)
	a = m.M
	kt = aW << 3
	if kt == CX {
		goto jB
	}
	dY = *(*int32)(unsafe.Add(a, _consts[20]))
	C0 = *(*int32)(unsafe.Add(a, uint32(dY+dX)+4))
	base.MemoryCopy(m, dY+C0, dY+112136, kt)
jB:
	if aW < 1 {
		goto jC
	}
	C1 = 0
	C2 = *(*int32)(unsafe.Add(a, _consts[20]))
	dZ = 112136
	d0 = C1
	d1 = C2
jD:
	rj = *(*int64)(unsafe.Add(a, uint32(d1+dZ)))
	if rj&-8796093022208 != -1618481116086272 {
		ku = d1
		goto jE
	}
	C3 = Fn2612(m, base.I32_wrap_i64(rj))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(ai)+16)) = base.F64_convert_i32_u(C3)
	rk = 72
	*(*int64)(unsafe.Add(a, uint32(ai)+24)) = rk
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = rk
	Qm = *(*int64)(unsafe.Add(a, uint32(ai)+16))
	*(*int64)(unsafe.Add(a, uint32(ai))) = Qm
	Fn2609(m, dX, d0, ai)
	a = m.M
	C4 = *(*int32)(unsafe.Add(a, _consts[20]))
	ku = C4
jE:
	kv = d0 + 1
	if aW != kv {
		dZ = dZ + 8
		d0 = kv
		d1 = ku
		goto jD
	}
jC:
	m.G0 = ai + 32
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[517]))) = base.F64_convert_i32_u(dX)
	rl = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518]))) = rl
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = rl
	Qn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = Qn
	Qo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = Qo
	Qp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517])))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = Qp
	Fn1487(m, b+9968, b+1064, 1174112, b+1048)
	a = m.M
	C5 = m.ExcPending
	if C5 != 0 {
		goto a
	}
jF:
	Qq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = Qq
	Qr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = Qr
	Qs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = Qs
	Qt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = Qt
	Qu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = Qu
	Qv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = Qv
	Fn1713(m, b+7328, b+1032, b+1016, b+1000)
	a = m.M
	C6 = m.ExcPending
	if C6 != 0 {
		goto a
	}
	goto i8
iW:
	P1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = P1
	P2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = P2
	P3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = P3
	P4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = P4
	Cp = 2
	j6 = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	j7 = int32(*(*uint16)(unsafe.Add(a, uint32(j6<<1)+uint32(_consts[27]))))
	dO = j6 * 12
	bS = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[28])))
	Cq = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[29])))
	if uint32(Cq) <= uint32(bS) {
		goto jG
	}
	*(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[28]))) = bS + j7
	Cr = *(*int32)(unsafe.Add(a, _consts[30]))
	Cs = 7
	*(*uint8)(unsafe.Add(a, uint32(Cr+int32(uint32(bS)>>4)))) = uint8(Cs)
	bT = bS
jH:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = base.F64_convert_i32_u(bT)
	Cu = 0
	Cv = *(*int32)(unsafe.Add(a, _consts[20]))
	bU = Cv + bT
	*(*uint16)(unsafe.Add(a, uint32(bU)+2)) = uint16(Cp)
	*(*uint16)(unsafe.Add(a, uint32(bU))) = uint16(Cu)
	*(*int64)(unsafe.Add(a, uint32(bU)+4)) = 65536
	j8 = bT + 16
	j9 = 2147483647
	if uint32(j8) < uint32(j9) {
		goto jI
	}
	ka = j9
jJ:
	*(*int32)(unsafe.Add(a, uint32(bU)+12)) = ka
	T5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	aF = f + base.I32_trunc_sat_f64_u(T5)
	T6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*float64)(unsafe.Add(a, uint32(aF)+24)) = T6
	P5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*uint8)(unsafe.Add(a, uint32(aF)+16)) = uint8(P5)
	T7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*float64)(unsafe.Add(a, uint32(aF)+32)) = T7
	P6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*uint8)(unsafe.Add(a, uint32(aF)+17)) = uint8(P6)
	Cw = 2
	*(*uint16)(unsafe.Add(a, uint32(aF))) = uint16(Cw)
	kb = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[519])))
	if kb != 0 {
		goto jK
	}
	Cx = 0
	Cy = m.G0
	ah = Cy - 32
	m.G0 = ah
	Cz = *(*int32)(unsafe.Add(a, _consts[20]))
	aU = *(*int32)(unsafe.Add(a, uint32(Cz)+uint32(_consts[520])))
	dP = Fn2603(m, aU, aU)
	a = m.M
	kc = aU << 3
	if kc == Cx {
		goto jL
	}
	dQ = *(*int32)(unsafe.Add(a, _consts[20]))
	CA = *(*int32)(unsafe.Add(a, uint32(dQ+dP)+4))
	base.MemoryCopy(m, dQ+CA, dQ+95816, kc)
jL:
	if aU < 1 {
		goto jM
	}
	CB = 0
	CC = *(*int32)(unsafe.Add(a, _consts[20]))
	dR = 95816
	dS = CB
	dT = CC
jN:
	q7 = *(*int64)(unsafe.Add(a, uint32(dT+dR)))
	if q7&-8796093022208 != -1618481116086272 {
		kd = dT
		goto jO
	}
	CD = Fn2612(m, base.I32_wrap_i64(q7))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(ah)+16)) = base.F64_convert_i32_u(CD)
	q8 = 72
	*(*int64)(unsafe.Add(a, uint32(ah)+24)) = q8
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = q8
	P7 = *(*int64)(unsafe.Add(a, uint32(ah)+16))
	*(*int64)(unsafe.Add(a, uint32(ah))) = P7
	Fn2609(m, dP, dS, ah)
	a = m.M
	CE = *(*int32)(unsafe.Add(a, _consts[20]))
	kd = CE
jO:
	ke = dS + 1
	if aU != ke {
		dR = dR + 8
		dS = ke
		dT = kd
		goto jN
	}
jM:
	m.G0 = ah + 32
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[521]))) = base.F64_convert_i32_u(dP)
	q9 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[522]))) = q9
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = q9
	P8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = P8
	P9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = P9
	Qa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[521])))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = Qa
	Fn1487(m, b+9968, b+888, 1061504, b+872)
	a = m.M
	CF = m.ExcPending
	if CF != 0 {
		goto a
	}
jP:
	kf = int32(*(*uint8)(unsafe.Add(a, _consts[180])))
	kg = 72
	kh = int32(*(*uint16)(unsafe.Add(a, uint32(kf<<1)+uint32(_consts[27]))))
	dU = kf * 12
	bV = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[28])))
	CG = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[29])))
	if uint32(CG) <= uint32(bV) {
		goto jQ
	}
	*(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[28]))) = bV + kh
	CH = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*uint8)(unsafe.Add(a, uint32(CH+int32(uint32(bV)>>4)))) = uint8(kg)
	aV = bV
jR:
	bW = f + aV
	*(*int64)(unsafe.Add(a, uint32(bW)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = aV + 16
	*(*int32)(unsafe.Add(a, uint32(bW))) = 0
	Qb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = Qb
	Qc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = Qc
	ki = b + 856
	N = *(*float64)(unsafe.Add(a, uint32(ki)))
	ra = *(*int64)(unsafe.Add(a, uint32(ki)+8))
	rb = ra + -1
	if 3 < uint64(rb) {
		goto az
	}
	switch base.I32_wrap_i64(rb) {
	default:
	case 1, 2:
		goto az
	case 3:
		goto jS
	}
	rc = base.I64_reinterpret_f64(N)
	if 18444492273895866367 < uint64(rc) {
		goto jT
	}
	rd = rc
jU:
	cv = rd
cs:
	CL = 0
	CM = *(*int32)(unsafe.Add(a, _consts[20]))
	km = CM + aV
	*(*int32)(unsafe.Add(a, uint32(km))) = 1
	if cv == 0 {
		goto jV
	}
	rf = cv
jW:
	*(*int64)(unsafe.Add(a, uint32(km+CL)+16)) = rf
	*(*int32)(unsafe.Add(a, uint32(bW))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[523]))) = base.F64_convert_i32_u(aV)
	rg = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[524]))) = rg
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = rg
	Qd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = Qd
	Qe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = Qe
	Qf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[523])))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = Qf
	Fn1167(m, b+9968, b+840, b+824)
	a = m.M
	CN = m.ExcPending
	if CN != 0 {
		goto a
	}
	goto i7
iX:
	Cb = Fn2534(m, jY, 7)
	a = m.M
	bQ = Cb
	goto iY
iZ:
	j1 = jZ
	goto i0
i1:
	*(*uint16)(unsafe.Add(a, uint32(aE)+6)) = uint16(j2)
	goto i6
jG:
	Ct = Fn2534(m, j7, 7)
	a = m.M
	bT = Ct
	goto jH
jI:
	ka = j8
	goto jJ
jK:
	*(*uint16)(unsafe.Add(a, uint32(aF)+6)) = uint16(kb)
	goto jP
jQ:
	CI = Fn2534(m, kh, kg)
	a = m.M
	aV = CI
	goto jR
az:
	cv = ra<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(N)) | -2251799813685248
	goto cs
jS:
	if base.F64_ge(N, float64(0)) == 0 {
		goto jX
	}
	if base.F64_lt(N, float64(4.294967296e+09)) != 0 {
		goto az
	}
jX:
	if base.F64_ge(N, float64(2.251799813685248e+15)) == 0 {
		goto ct
	}
	if base.F64_lt(N, float64(2.251804108652544e+15)) == 0 {
		goto ct
	}
	kl = base.I32_trunc_sat_f64_u(base.F64_add(N, float64(-2.251799813685248e+15)))
jY:
	cv = base.I64_extend_i32_u(kl) | -2212217395085312
	goto cs
jT:
	rd = 9221120237041090560
	goto jU
ct:
	CJ = 0
	kj = Fn2512(m, CJ, 4)
	a = m.M
	CK = *(*int32)(unsafe.Add(a, _consts[20]))
	dV = kj + CK
	re = base.I64_trunc_sat_f64_u(base.F64_abs(N))
	*(*int64)(unsafe.Add(a, uint32(dV)+8)) = re
	*(*int32)(unsafe.Add(a, uint32(dV))) = base.F64_lt(N, float64(0))
	if uint64(re) < 4294967296 {
		goto jZ
	}
	kk = 2
j0:
	*(*int32)(unsafe.Add(a, uint32(dV)+4)) = kk
	kl = kj
	goto jY
jZ:
	kk = 1
	goto j0
jV:
	rf = -2243003720663040
	goto jW
jw:
	CT = Fn2534(m, ko, 7)
	a = m.M
	bY = CT
	goto jx
jy:
	kr = kp
	goto jz
jA:
	*(*uint16)(unsafe.Add(a, uint32(aG)+6)) = uint16(ks)
	goto jF
cl:
	C8 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	if C8 == 0 {
		goto j1
	}
	Qy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = Qy
	Qz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = Qz
	QA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = QA
	QB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = QB
	Fn1562(m, b+7312, b+792, 73896, b+776, 1174184, 1)
	a = m.M
	C9 = m.ExcPending
	if C9 != 0 {
		goto a
	}
	Ud = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	QC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	fc = QC
	fF = Ud
	goto cn
i9:
	if rm == 0 {
		goto cm
	}
	Qw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = Qw
	Qx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = Qx
	C7 = Fn2518(m, b+808)
	a = m.M
	if C7 == 0 {
		goto cm
	}
	goto cl
j1:
	Fn2532(m, 42, 67560)
	a = m.M
	Da = m.ExcPending
	if Da != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ja:
	ro = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = ro
	Uf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	kw = base.I32_trunc_sat_f64_u(Uf)
	if kw != 0 {
		goto j2
	}
	fE = float64(0)
j3:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = fE
	if kw == 0 {
		fc = ro
		fF = fE
		goto cn
	}
	goto jb
j2:
	fE = float64(1)
	goto j3
aW:
	fd = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = fd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = fd
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = d
	rr = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = fd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = rr
	Ug = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = Ug
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = d
	rs = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	Uh = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = Uh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = rs
	QK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = QK
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = rr
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = rs
	QL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = QL
	Fn763(m, b+7776, kz, b+696, b+680)
	a = m.M
	Dg = m.ExcPending
	if Dg != 0 {
		goto a
	}
	goto dx
dw:
	if d2&255 == 0 {
		d3 = aX
		goto aX
	}
	QI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = QI
	QJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = QJ
	Df = Fn2518(m, b+712)
	a = m.M
	ky = *(*int32)(unsafe.Add(a, uint32(c)))
	if Df == 0 {
		d3 = ky
		goto aX
	}
	kz = ky
	goto aW
aY:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = d
	rv = 4681322487860953088
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[525]))) = rv
	rw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[526]))) = rw
	Dk = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = rw
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = rv
	QT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = QT
	QU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = QU
	Fn773(m, b+7408, Dk, b+616, b+600)
	a = m.M
	Dl = m.ExcPending
	if Dl != 0 {
		goto a
	}
	rx = int64(*(*uint32)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))))
	if rx != 72 {
		goto j4
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = 1
	Uk = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	Dm = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(Uk))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = base.F64_convert_i32_u(Dm)
j5:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = 0
	ry = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = ry
	QZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	if QZ != ry {
		goto j6
	}
	Ul = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = 2
	un = float64(0)
	kA = base.F64_gt(Ul, un)
	if kA != 0 {
		goto j7
	}
	uo = un
j8:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = uo
	if kA != 0 {
		goto cu
	}
	goto m
dy:
	if ff == 0 {
		goto m
	}
	QR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = QR
	QS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = QS
	Dj = Fn2518(m, b+632)
	a = m.M
	if Dj == 0 {
		goto m
	}
	goto aY
j4:
	QV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = QV
	QW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = QW
	Fn1721(m, b+9968, b+584)
	a = m.M
	Dn = m.ExcPending
	if Dn != 0 {
		goto a
	}
	QX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = QX
	QY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = QY
	goto j5
cu:
	fg = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = fg
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = fg
	kC = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = base.F64_convert_i32_u(kC)
	kD = f + kC
	rz = int64(*(*uint8)(unsafe.Add(a, uint32(kD)+uint32(_consts[241]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = rz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = fg
	Um = *(*float64)(unsafe.Add(a, uint32(kD)+uint32(_consts[242])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = Um
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = d
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	B = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = B
	Q4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = Q4
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = rz
	rA = base.I64_extend_i32_u(kE)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = rA
	d4 = b + 536
	Dp = m.G0
	r = Dp - 48
	m.G0 = r
	kF = *(*int32)(unsafe.Add(a, uint32(d4)+8))
	if kF == 6 {
		goto j9
	}
	if kF != 33 {
		goto ka
	}
	Dq = 0
	kG = *(*int32)(unsafe.Add(a, _consts[20]))
	Un = *(*float64)(unsafe.Add(a, uint32(d4)))
	d5 = kG + base.I32_trunc_sat_f64_u(Un)
	Dr = *(*int32)(unsafe.Add(a, uint32(d5)))
	if Dr == Dq {
		goto kb
	}
	Ds = *(*int32)(unsafe.Add(a, uint32(d5)+8))
	if Ds != 0 {
		goto kc
	}
kb:
	rB = 0
	*(*int64)(unsafe.Add(a, uint32(r)+40)) = rB
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = rB
y:
	rD = *(*int64)(unsafe.Add(a, uint32(r)+40))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = rD
	rE = *(*int64)(unsafe.Add(a, uint32(r)+32))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = rE
	*(*int64)(unsafe.Add(a, uint32(r))) = rE
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = rD
	Fn1252(m, b+6144, r)
	a = m.M
cv:
	m.G0 = r + 48
	rF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[527])))
	if 1 < uint64(rF+-1) {
		goto kd
	}
	uq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[528])))
	ur = float64(0)
	if base.F64_gt(uq, ur)|base.F64_lt(uq, ur) == 1 {
		goto cw
	}
	goto V
j6:
	Q0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = Q0
	Q1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = Q1
	Q2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = Q2
	Q3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = Q3
	kB = Fn2637(m, b+568, b+552)
	a = m.M
	Do = m.ExcPending
	if Do != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = 2
	if kB == -1 {
		goto ke
	}
	up = float64(0)
kf:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = up
	if kB != -1 {
		goto m
	}
	goto cu
j7:
	uo = float64(1)
	goto j8
ke:
	up = float64(1)
	goto kf
j9:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[527]))) = 2
	Du = *(*int32)(unsafe.Add(a, _consts[20]))
	Uo = *(*float64)(unsafe.Add(a, uint32(d4)))
	Dv = *(*int32)(unsafe.Add(a, uint32(Du+base.I32_trunc_sat_f64_u(Uo))))
	Dw = int32(*(*uint8)(unsafe.Add(a, uint32(Dv)+uint32(_consts[360]))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[528]))) = base.F64_convert_i32_u(int32(uint32(Dw)>>4) & 1)
	goto cv
ka:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[527]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[528]))) = 0
	goto cv
kc:
	Dt = *(*int32)(unsafe.Add(a, uint32(d5)+4))
	ar = *(*int64)(unsafe.Add(a, uint32(kG+Dt)))
	if ar == 0 {
		rC = 0
		*(*int64)(unsafe.Add(a, uint32(r)+40)) = rC
		*(*int64)(unsafe.Add(a, uint32(r)+32)) = rC
		goto y
	}
	if !(18444492273895866367 < uint64(ar)) {
		*(*int64)(unsafe.Add(a, uint32(r)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(r)+32)) = ar
		goto y
	}
	if ar&4398046511104 != 0 {
		Fn2513(m, r+32, ar)
		a = m.M
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(r)+40)) = int64(uint64(ar)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(r)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(ar))
	goto y
cw:
	Dy = 4
	kH = int32(*(*uint8)(unsafe.Add(a, _consts[361])))
	kI = int32(*(*uint16)(unsafe.Add(a, uint32(kH<<1)+uint32(_consts[27]))))
	d6 = kH * 12
	b0 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[28])))
	Dz = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[29])))
	if uint32(Dz) <= uint32(b0) {
		goto kg
	}
	*(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[28]))) = b0 + kI
	DA = *(*int32)(unsafe.Add(a, _consts[30]))
	DB = 7
	*(*uint8)(unsafe.Add(a, uint32(DA+int32(uint32(b0)>>4)))) = uint8(DB)
	b1 = b0
kh:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = base.F64_convert_i32_u(b1)
	DD = 0
	DE = *(*int32)(unsafe.Add(a, _consts[20]))
	b2 = DE + b1
	*(*uint16)(unsafe.Add(a, uint32(b2)+2)) = uint16(Dy)
	*(*uint16)(unsafe.Add(a, uint32(b2))) = uint16(DD)
	*(*int64)(unsafe.Add(a, uint32(b2)+4)) = 65536
	kJ = b1 + 16
	kK = 2147483647
	if uint32(kJ) < uint32(kK) {
		goto ki
	}
	kL = kK
kj:
	*(*int32)(unsafe.Add(a, uint32(b2)+12)) = kL
	Q7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = Q7
	Q8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = Q8
	Fn2643(m, b+7376, b+504, 328, 1175480)
	a = m.M
	DF = m.ExcPending
	if DF != 0 {
		goto a
	}
	Q9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = Q9
	Ra = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = Ra
	Rb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = Rb
	Rc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = Rc
	Fn1179(m, b+9968, b+488, b+472)
	a = m.M
	DG = m.ExcPending
	if DG != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[529]))) = -2190227162529792
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[530]))) = -536561674265048
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[531]))) = -536561674258848
	switch kE + -1 {
	case 0:
		goto kk
	default:
	case 3:
		goto kl
	}
km:
	fh = rA<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(B)) | -2251799813685248
cx:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[532]))) = fh
	O = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[203])))
	rJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204])))
	rK = rJ + -1
	if 3 < uint64(rK) {
		goto aA
	}
	switch base.I32_wrap_i64(rK) {
	default:
	case 1, 2:
		goto aA
	case 3:
		goto kn
	}
	rL = base.I64_reinterpret_f64(O)
	if 18444492273895866367 < uint64(rL) {
		goto ko
	}
	rM = rL
kp:
	fi = rM
cy:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[533]))) = fi
	rO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = rO
	rP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = rP
	Rd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Rd
	Re = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = Re
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = rO
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = rP
	Fn1749(m, b+7472, b+456, b+440, b+424, 5, b+6104)
	a = m.M
	DL = m.ExcPending
	if DL != 0 {
		goto a
	}
	DM = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	if DM != 72 {
		goto kq
	}
	Up = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	DN = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(Up))+12))
	if DN == 0 {
		goto kr
	}
	rQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = rQ
	rR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = rR
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = rR
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = rQ
	Fn2643(m, b+9968, b+312, 68512, 1175552)
	a = m.M
	DO = m.ExcPending
	if DO != 0 {
		goto a
	}
	rS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = rS
	rT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = rT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = rT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = rS
	Rf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = Rf
	Rg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = Rg
	Uq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	Rh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	DP = 2
	kS = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	kT = int32(*(*uint16)(unsafe.Add(a, uint32(kS<<1)+uint32(_consts[27]))))
	d9 = kS * 12
	b3 = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[28])))
	DQ = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[29])))
	if uint32(DQ) <= uint32(b3) {
		goto ks
	}
	*(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[28]))) = b3 + kT
	DR = *(*int32)(unsafe.Add(a, _consts[30]))
	DS = 7
	*(*uint8)(unsafe.Add(a, uint32(DR+int32(uint32(b3)>>4)))) = uint8(DS)
	b4 = b3
kt:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = base.F64_convert_i32_u(b4)
	DU = 0
	DV = *(*int32)(unsafe.Add(a, _consts[20]))
	b5 = DV + b4
	*(*uint16)(unsafe.Add(a, uint32(b5)+2)) = uint16(DP)
	*(*uint16)(unsafe.Add(a, uint32(b5))) = uint16(DU)
	*(*int64)(unsafe.Add(a, uint32(b5)+4)) = 65536
	kU = b4 + 16
	kV = 2147483647
	if uint32(kU) < uint32(kV) {
		goto ku
	}
	kW = kV
kv:
	*(*int32)(unsafe.Add(a, uint32(b5)+12)) = kW
	Ri = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = Ri
	Rj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = Rj
	Ur = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	aH = f + base.I32_trunc_sat_f64_u(Ur)
	*(*uint8)(unsafe.Add(a, uint32(aH)+16)) = uint8(Rh)
	*(*float64)(unsafe.Add(a, uint32(aH)+24)) = Uq
	Us = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*float64)(unsafe.Add(a, uint32(aH)+32)) = Us
	Rk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*uint8)(unsafe.Add(a, uint32(aH)+17)) = uint8(Rk)
	DW = 2
	*(*uint16)(unsafe.Add(a, uint32(aH))) = uint16(DW)
	kX = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[534])))
	if kX != 0 {
		goto kw
	}
	DX = 0
	DY = m.G0
	aj = DY - 32
	m.G0 = aj
	DZ = *(*int32)(unsafe.Add(a, _consts[20]))
	aY = *(*int32)(unsafe.Add(a, uint32(DZ)+uint32(_consts[535])))
	ea = Fn2603(m, aY, aY)
	a = m.M
	kY = aY << 3
	if kY == DX {
		goto kx
	}
	eb = *(*int32)(unsafe.Add(a, _consts[20]))
	D0 = *(*int32)(unsafe.Add(a, uint32(eb+ea)+4))
	base.MemoryCopy(m, eb+D0, eb+95880, kY)
kx:
	if aY < 1 {
		goto ky
	}
	D1 = 0
	D2 = *(*int32)(unsafe.Add(a, _consts[20]))
	ec = 95880
	ed = D1
	ee = D2
kz:
	rU = *(*int64)(unsafe.Add(a, uint32(ee+ec)))
	if rU&-8796093022208 != -1618481116086272 {
		kZ = ee
		goto kA
	}
	D3 = Fn2612(m, base.I32_wrap_i64(rU))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(aj)+16)) = base.F64_convert_i32_u(D3)
	rV = 72
	*(*int64)(unsafe.Add(a, uint32(aj)+24)) = rV
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = rV
	Rl = *(*int64)(unsafe.Add(a, uint32(aj)+16))
	*(*int64)(unsafe.Add(a, uint32(aj))) = Rl
	Fn2609(m, ea, ed, aj)
	a = m.M
	D4 = *(*int32)(unsafe.Add(a, _consts[20]))
	kZ = D4
kA:
	k0 = ed + 1
	if aY != k0 {
		ec = ec + 8
		ed = k0
		ee = kZ
		goto kz
	}
ky:
	m.G0 = aj + 32
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[536]))) = base.F64_convert_i32_u(ea)
	rW = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[537]))) = rW
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = rW
	Rm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Rm
	Rn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Rn
	Ro = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[536])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Ro
	Fn1487(m, b+9968, b+296, 1061576, b+280)
	a = m.M
	D5 = m.ExcPending
	if D5 != 0 {
		goto a
	}
kB:
	Rp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Rp
	Rq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Rq
	Rr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Rr
	Rs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Rs
	Rt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Rt
	Ru = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Ru
	Fn1713(m, b+9968, b+264, b+248, b+232)
	a = m.M
	D6 = m.ExcPending
	if D6 != 0 {
		goto a
	}
cz:
	EP = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	if EP == 0 {
		goto fy
	}
	R3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = R3
	R4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R4
	R5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = R5
	R6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = R6
	Fn1562(m, b+9968, b+136, 73896, b+120, 1175696, 1)
	a = m.M
	EQ = m.ExcPending
	if EQ != 0 {
		goto a
	}
	R7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = R7
	Uz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = Uz
	goto m
kd:
	if rF == 0 {
		goto V
	}
	Q5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[527])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = Q5
	Q6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[528])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = Q6
	Dx = Fn2518(m, b+520)
	a = m.M
	if Dx == 0 {
		goto V
	}
	goto cw
kg:
	DC = Fn2534(m, kI, 7)
	a = m.M
	b1 = DC
	goto kh
ki:
	kL = kJ
	goto kj
kl:
	if base.F64_ge(B, float64(0)) == 0 {
		goto kC
	}
	if base.F64_lt(B, float64(4.294967296e+09)) != 0 {
		goto km
	}
kC:
	if base.F64_ge(B, float64(2.251799813685248e+15)) == 0 {
		goto cA
	}
	if base.F64_lt(B, float64(2.251804108652544e+15)) == 0 {
		goto cA
	}
	kO = base.I32_trunc_sat_f64_u(base.F64_add(B, float64(-2.251799813685248e+15)))
kD:
	fh = base.I64_extend_i32_u(kO) | -2212217395085312
	goto cx
kk:
	rG = base.I64_reinterpret_f64(B)
	if 18444492273895866367 < uint64(rG) {
		goto kE
	}
	rH = rG
kF:
	fh = rH
	goto cx
kE:
	rH = 9221120237041090560
	goto kF
cA:
	DH = 0
	kM = Fn2512(m, DH, 4)
	a = m.M
	DI = *(*int32)(unsafe.Add(a, _consts[20]))
	d7 = kM + DI
	rI = base.I64_trunc_sat_f64_u(base.F64_abs(B))
	*(*int64)(unsafe.Add(a, uint32(d7)+8)) = rI
	*(*int32)(unsafe.Add(a, uint32(d7))) = base.F64_lt(B, float64(0))
	if uint64(rI) < 4294967296 {
		goto kG
	}
	kN = 2
kH:
	*(*int32)(unsafe.Add(a, uint32(d7)+4)) = kN
	kO = kM
	goto kD
kG:
	kN = 1
	goto kH
aA:
	fi = rJ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(O)) | -2251799813685248
	goto cy
kn:
	if base.F64_ge(O, float64(0)) == 0 {
		goto kI
	}
	if base.F64_lt(O, float64(4.294967296e+09)) != 0 {
		goto aA
	}
kI:
	if base.F64_ge(O, float64(2.251799813685248e+15)) == 0 {
		goto cB
	}
	if base.F64_lt(O, float64(2.251804108652544e+15)) == 0 {
		goto cB
	}
	kR = base.I32_trunc_sat_f64_u(base.F64_add(O, float64(-2.251799813685248e+15)))
kJ:
	fi = base.I64_extend_i32_u(kR) | -2212217395085312
	goto cy
ko:
	rM = 9221120237041090560
	goto kp
cB:
	DJ = 0
	kP = Fn2512(m, DJ, 4)
	a = m.M
	DK = *(*int32)(unsafe.Add(a, _consts[20]))
	d8 = kP + DK
	rN = base.I64_trunc_sat_f64_u(base.F64_abs(O))
	*(*int64)(unsafe.Add(a, uint32(d8)+8)) = rN
	*(*int32)(unsafe.Add(a, uint32(d8))) = base.F64_lt(O, float64(0))
	if uint64(rN) < 4294967296 {
		goto kK
	}
	kQ = 2
kL:
	*(*int32)(unsafe.Add(a, uint32(d8)+4)) = kQ
	kR = kP
	goto kJ
kK:
	kQ = 1
	goto kL
kq:
	RM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = RM
	RN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = RN
	Fn2643(m, b+9968, b+408, 68512, 1470608)
	a = m.M
	Ew = m.ExcPending
	if Ew != 0 {
		goto a
	}
	RO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = RO
	RP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = RP
	RQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))) = RQ
	RR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = RR
	Uw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	Ex = 2
	li = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	lj = int32(*(*uint16)(unsafe.Add(a, uint32(li<<1)+uint32(_consts[27]))))
	en = li * 12
	cb = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[28])))
	Ey = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[29])))
	if uint32(Ey) <= uint32(cb) {
		goto kM
	}
	*(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[28]))) = cb + lj
	Ez = *(*int32)(unsafe.Add(a, _consts[30]))
	EA = 7
	*(*uint8)(unsafe.Add(a, uint32(Ez+int32(uint32(cb)>>4)))) = uint8(EA)
	cc = cb
kN:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = base.F64_convert_i32_u(cc)
	EC = 0
	ED = *(*int32)(unsafe.Add(a, _consts[20]))
	cd = ED + cc
	*(*uint16)(unsafe.Add(a, uint32(cd)+2)) = uint16(Ex)
	*(*uint16)(unsafe.Add(a, uint32(cd))) = uint16(EC)
	*(*int64)(unsafe.Add(a, uint32(cd)+4)) = 65536
	lk = cc + 16
	ll = 2147483647
	if uint32(lk) < uint32(ll) {
		goto kO
	}
	lm = ll
kP:
	*(*int32)(unsafe.Add(a, uint32(cd)+12)) = lm
	Ux = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	aJ = f + base.I32_trunc_sat_f64_u(Ux)
	Uy = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[141])))
	*(*float64)(unsafe.Add(a, uint32(aJ)+24)) = Uy
	RS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140])))
	*(*uint8)(unsafe.Add(a, uint32(aJ)+16)) = uint8(RS)
	*(*uint8)(unsafe.Add(a, uint32(aJ)+17)) = uint8(rx)
	*(*float64)(unsafe.Add(a, uint32(aJ)+32)) = Uw
	EE = 2
	*(*uint16)(unsafe.Add(a, uint32(aJ))) = uint16(EE)
	ln = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[538])))
	if ln != 0 {
		goto kQ
	}
	EF = 0
	EG = m.G0
	al = EG - 32
	m.G0 = al
	EH = *(*int32)(unsafe.Add(a, _consts[20]))
	a1 = *(*int32)(unsafe.Add(a, uint32(EH)+uint32(_consts[539])))
	eo = Fn2603(m, a1, a1)
	a = m.M
	lo = a1 << 3
	if lo == EF {
		goto kR
	}
	ep = *(*int32)(unsafe.Add(a, _consts[20]))
	EI = *(*int32)(unsafe.Add(a, uint32(ep+eo)+4))
	base.MemoryCopy(m, ep+EI, ep+112168, lo)
kR:
	if a1 < 1 {
		goto kS
	}
	EJ = 0
	EK = *(*int32)(unsafe.Add(a, _consts[20]))
	eq = 112168
	er = EJ
	es = EK
kT:
	r7 = *(*int64)(unsafe.Add(a, uint32(es+eq)))
	if r7&-8796093022208 != -1618481116086272 {
		lp = es
		goto kU
	}
	EL = Fn2612(m, base.I32_wrap_i64(r7))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(al)+16)) = base.F64_convert_i32_u(EL)
	r8 = 72
	*(*int64)(unsafe.Add(a, uint32(al)+24)) = r8
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = r8
	RT = *(*int64)(unsafe.Add(a, uint32(al)+16))
	*(*int64)(unsafe.Add(a, uint32(al))) = RT
	Fn2609(m, eo, er, al)
	a = m.M
	EM = *(*int32)(unsafe.Add(a, _consts[20]))
	lp = EM
kU:
	lq = er + 1
	if a1 != lq {
		eq = eq + 8
		er = lq
		es = lp
		goto kT
	}
kS:
	m.G0 = al + 32
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[540]))) = base.F64_convert_i32_u(eo)
	r9 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[541]))) = r9
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = r9
	RU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = RU
	RV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = RV
	RW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[540])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = RW
	Fn1487(m, b+9968, b+392, 1175624, b+376)
	a = m.M
	EN = m.ExcPending
	if EN != 0 {
		goto a
	}
kV:
	RX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = RX
	RY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = RY
	RZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = RZ
	R0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = R0
	R1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = R1
	R2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = R2
	Fn1713(m, b+9968, b+360, b+344, b+328)
	a = m.M
	EO = m.ExcPending
	if EO != 0 {
		goto a
	}
	goto cz
kr:
	Rv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = Rv
	Rw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = Rw
	Rx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = Rx
	Ry = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = Ry
	D7 = 2
	k1 = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	k2 = int32(*(*uint16)(unsafe.Add(a, uint32(k1<<1)+uint32(_consts[27]))))
	ef = k1 * 12
	b6 = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[28])))
	D8 = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[29])))
	if uint32(D8) <= uint32(b6) {
		goto kW
	}
	*(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[28]))) = b6 + k2
	D9 = *(*int32)(unsafe.Add(a, _consts[30]))
	Ea = 7
	*(*uint8)(unsafe.Add(a, uint32(D9+int32(uint32(b6)>>4)))) = uint8(Ea)
	b7 = b6
kX:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = base.F64_convert_i32_u(b7)
	Ec = 0
	Ed = *(*int32)(unsafe.Add(a, _consts[20]))
	b8 = Ed + b7
	*(*uint16)(unsafe.Add(a, uint32(b8)+2)) = uint16(D7)
	*(*uint16)(unsafe.Add(a, uint32(b8))) = uint16(Ec)
	*(*int64)(unsafe.Add(a, uint32(b8)+4)) = 65536
	k3 = b7 + 16
	k4 = 2147483647
	if uint32(k3) < uint32(k4) {
		goto kY
	}
	k5 = k4
kZ:
	*(*int32)(unsafe.Add(a, uint32(b8)+12)) = k5
	Rz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = Rz
	RA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = RA
	Ut = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	aI = f + base.I32_trunc_sat_f64_u(Ut)
	Uu = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*float64)(unsafe.Add(a, uint32(aI)+24)) = Uu
	RB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*uint8)(unsafe.Add(a, uint32(aI)+16)) = uint8(RB)
	Uv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	*(*float64)(unsafe.Add(a, uint32(aI)+32)) = Uv
	RC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	*(*uint8)(unsafe.Add(a, uint32(aI)+17)) = uint8(RC)
	Ee = 2
	*(*uint16)(unsafe.Add(a, uint32(aI))) = uint16(Ee)
	k6 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[542])))
	if k6 != 0 {
		goto k0
	}
	Ef = 0
	Eg = m.G0
	ak = Eg - 32
	m.G0 = ak
	Eh = *(*int32)(unsafe.Add(a, _consts[20]))
	aZ = *(*int32)(unsafe.Add(a, uint32(Eh)+uint32(_consts[543])))
	eg = Fn2603(m, aZ, aZ)
	a = m.M
	k7 = aZ << 3
	if k7 == Ef {
		goto k1
	}
	eh = *(*int32)(unsafe.Add(a, _consts[20]))
	Ei = *(*int32)(unsafe.Add(a, uint32(eh+eg)+4))
	base.MemoryCopy(m, eh+Ei, eh+95912, k7)
k1:
	if aZ < 1 {
		goto k2
	}
	Ej = 0
	Ek = *(*int32)(unsafe.Add(a, _consts[20]))
	ei = 95912
	ej = Ej
	ek = Ek
k3:
	rX = *(*int64)(unsafe.Add(a, uint32(ek+ei)))
	if rX&-8796093022208 != -1618481116086272 {
		k8 = ek
		goto k4
	}
	El = Fn2612(m, base.I32_wrap_i64(rX))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(ak)+16)) = base.F64_convert_i32_u(El)
	rY = 72
	*(*int64)(unsafe.Add(a, uint32(ak)+24)) = rY
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = rY
	RD = *(*int64)(unsafe.Add(a, uint32(ak)+16))
	*(*int64)(unsafe.Add(a, uint32(ak))) = RD
	Fn2609(m, eg, ej, ak)
	a = m.M
	Em = *(*int32)(unsafe.Add(a, _consts[20]))
	k8 = Em
k4:
	k9 = ej + 1
	if aZ != k9 {
		ei = ei + 8
		ej = k9
		ek = k8
		goto k3
	}
k2:
	m.G0 = ak + 32
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = base.F64_convert_i32_u(eg)
	rZ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[545]))) = rZ
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = rZ
	RE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = RE
	RF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = RF
	RG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[544])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = RG
	Fn1487(m, b+9968, b+216, 1061648, b+200)
	a = m.M
	En = m.ExcPending
	if En != 0 {
		goto a
	}
k5:
	la = int32(*(*uint8)(unsafe.Add(a, _consts[180])))
	lb = 72
	lc = int32(*(*uint16)(unsafe.Add(a, uint32(la<<1)+uint32(_consts[27]))))
	el = la * 12
	b9 = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[28])))
	Eo = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[29])))
	if uint32(Eo) <= uint32(b9) {
		goto k6
	}
	*(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[28]))) = b9 + lc
	Ep = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*uint8)(unsafe.Add(a, uint32(Ep+int32(uint32(b9)>>4)))) = uint8(lb)
	a0 = b9
k7:
	ca = f + a0
	*(*int64)(unsafe.Add(a, uint32(ca)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ca)+4)) = a0 + 16
	*(*int32)(unsafe.Add(a, uint32(ca))) = 0
	RH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = RH
	RI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = RI
	ld = b + 184
	P = *(*float64)(unsafe.Add(a, uint32(ld)))
	r0 = *(*int64)(unsafe.Add(a, uint32(ld)+8))
	r1 = r0 + -1
	if 3 < uint64(r1) {
		goto aB
	}
	switch base.I32_wrap_i64(r1) {
	default:
	case 1, 2:
		goto aB
	case 3:
		goto k8
	}
	r2 = base.I64_reinterpret_f64(P)
	if 18444492273895866367 < uint64(r2) {
		goto k9
	}
	r3 = r2
la:
	cw = r3
cC:
	Et = 0
	Eu = *(*int32)(unsafe.Add(a, _consts[20]))
	lh = Eu + a0
	*(*int32)(unsafe.Add(a, uint32(lh))) = 1
	if cw == 0 {
		goto lb
	}
	r5 = cw
lc:
	*(*int64)(unsafe.Add(a, uint32(lh+Et)+16)) = r5
	*(*int32)(unsafe.Add(a, uint32(ca))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[546]))) = base.F64_convert_i32_u(a0)
	r6 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[547]))) = r6
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = r6
	RJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = RJ
	RK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = RK
	RL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[546])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = RL
	Fn1167(m, b+9968, b+168, b+152)
	a = m.M
	Ev = m.ExcPending
	if Ev != 0 {
		goto a
	}
	goto cz
ks:
	DT = Fn2534(m, kT, 7)
	a = m.M
	b4 = DT
	goto kt
ku:
	kW = kU
	goto kv
kw:
	*(*uint16)(unsafe.Add(a, uint32(aH)+6)) = uint16(kX)
	goto kB
kW:
	Eb = Fn2534(m, k2, 7)
	a = m.M
	b7 = Eb
	goto kX
kY:
	k5 = k3
	goto kZ
k0:
	*(*uint16)(unsafe.Add(a, uint32(aI)+6)) = uint16(k6)
	goto k5
k6:
	Eq = Fn2534(m, lc, lb)
	a = m.M
	a0 = Eq
	goto k7
aB:
	cw = r0<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(P)) | -2251799813685248
	goto cC
k8:
	if base.F64_ge(P, float64(0)) == 0 {
		goto ld
	}
	if base.F64_lt(P, float64(4.294967296e+09)) != 0 {
		goto aB
	}
ld:
	if base.F64_ge(P, float64(2.251799813685248e+15)) == 0 {
		goto cD
	}
	if base.F64_lt(P, float64(2.251804108652544e+15)) == 0 {
		goto cD
	}
	lg = base.I32_trunc_sat_f64_u(base.F64_add(P, float64(-2.251799813685248e+15)))
le:
	cw = base.I64_extend_i32_u(lg) | -2212217395085312
	goto cC
k9:
	r3 = 9221120237041090560
	goto la
cD:
	Er = 0
	le = Fn2512(m, Er, 4)
	a = m.M
	Es = *(*int32)(unsafe.Add(a, _consts[20]))
	em = le + Es
	r4 = base.I64_trunc_sat_f64_u(base.F64_abs(P))
	*(*int64)(unsafe.Add(a, uint32(em)+8)) = r4
	*(*int32)(unsafe.Add(a, uint32(em))) = base.F64_lt(P, float64(0))
	if uint64(r4) < 4294967296 {
		goto lf
	}
	lf = 2
lg:
	*(*int32)(unsafe.Add(a, uint32(em)+4)) = lf
	lg = le
	goto le
lf:
	lf = 1
	goto lg
lb:
	r5 = -2243003720663040
	goto lc
kM:
	EB = Fn2534(m, lj, 7)
	a = m.M
	cc = EB
	goto kN
kO:
	lm = lk
	goto kP
kQ:
	*(*uint16)(unsafe.Add(a, uint32(aJ)+6)) = uint16(ln)
	goto kV
dz:
	sd = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = sd
	*(*int64)(unsafe.Add(a, uint32(l0))) = sd
	goto dA
}
func Fn909(m *base.Module, l0 int32, l1 int32) int32 {
	h := m.M
	var b, d, a, i, c, e, j, f, g int32
	b = -1
a:
	d = 1
	a = b + d
	i = int32(*(*uint8)(unsafe.Add(h, uint32(l0+b+d))))
	if i != 0 {
		b = a
		goto a
	}
	if l1 != 0 {
		goto b
	}
	g = l0 + a
c:
	return g
b:
	if a == 0 {
		return 0
	}
	c = 0
d:
	e = l0 + c
	j = int32(*(*uint8)(unsafe.Add(h, uint32(e))))
	if j == l1&255 {
		g = e
		goto c
	}
	f = c + 1
	if a != f {
		c = f
		goto d
	}
	return 0
}
